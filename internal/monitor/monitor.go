package monitor

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"soundbrake/internal/audio"
	"soundbrake/internal/notification"
	"soundbrake/internal/types"
)

// triggerDuration is how long each level must be sustained before warning fires.
var triggerDuration = [4]time.Duration{
	0,                // LevelSafe — never
	60 * time.Minute, // Level1 — warn after 1 hour at 75-84%
	20 * time.Minute, // Level2 — warn after 20 min at 85-94%
	0,                // LevelCritical — immediate (after grace period)
}

// dismissCooldown is the base wait after the user clicks "Dismiss" (backoff doubles each time).
var dismissCooldown = [4]time.Duration{
	0,
	15 * time.Minute, // Level1
	15 * time.Minute, // Level2
	10 * time.Minute, // LevelCritical
}

const pollInterval = 5 * time.Second

// criticalGracePeriod is how long the volume must stay at ≥95% before
// the critical warning fires and volume is lowered. This prevents the
// warning from triggering when the user briefly scrubs through 100%.
const criticalGracePeriod = 4 * time.Minute

// deviceCheckInterval is how often the active output device is re-queried.
// Detects headphone plug/unplug and resets sustain timers accordingly.
const deviceCheckInterval = 30 * time.Second

// Monitor watches the system volume and enforces hearing-protection rules.
type Monitor struct {
	mu sync.Mutex

	running     bool
	stopCh      chan struct{}
	silentUntil time.Time
	silenceFile string // path to the persisted silence state file

	currentLevel types.Level

	// dismissCount tracks successive dismissals without a safe-zone reset.
	// Each dismiss doubles the cooldown (backoff), capped at 2 hours.
	dismissCount int

	// postCriticalUntil is set after the critical action lowers the volume.
	// While active, the next Level1/2 warning fires immediately.
	postCriticalUntil time.Time

	// totalDangerTime accumulates all time spent at Level1+ across level changes.
	// It resets only when volume drops to Safe or the output device changes.
	// This ensures past exposure carries over (e.g. 5 min at Critical + 10 min
	// at Level2 = 15 min total → Level2 warning fires immediately).
	totalDangerTime  time.Duration
	dangerTimeAtWarn time.Duration // totalDangerTime when last warning fired

	// lowListenTime accumulates continuous listening at 40–74% volume.
	// Resets when volume drops below 40%, rises to Level1+, or device changes.
	lowListenTime     time.Duration
	lowListenWarnedAt time.Duration // lowListenTime when last long-listening reminder fired

	// criticalHoldTime tracks how long the volume has been continuously at ≥95%.
	// The critical warning only fires after criticalGracePeriod (30 s).
	// Resets immediately when volume drops below 95%.
	criticalHoldTime time.Duration

	warnedAt          time.Time
	inDismissCooldown bool
	cooldownUntil     time.Time

	currentDevice string // last known output device name
}

// New creates a new Monitor (call Start to begin polling).
func New() *Monitor {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	silenceFile := filepath.Join(dir, "SoundBrake", "silence.dat")
	_ = os.MkdirAll(filepath.Dir(silenceFile), 0755)
	return &Monitor{
		stopCh:      make(chan struct{}),
		silenceFile: silenceFile,
	}
}

// Start begins the background polling goroutine.
func (m *Monitor) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	// Restore persisted silence from previous session.
	if data, err := os.ReadFile(m.silenceFile); err == nil {
		if ts, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64); err == nil {
			if t := time.Unix(ts, 0); time.Now().Before(t) {
				m.mu.Lock()
				m.silentUntil = t
				m.mu.Unlock()
				log.Printf("SoundBrake: restored silence until %s", t.Format("02 Jan 15:04"))
			} else {
				_ = os.Remove(m.silenceFile) // expired
			}
		}
	}

	go m.loop()
	go m.deviceLoop()
}

// Stop halts polling.
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		close(m.stopCh)
		m.running = false
	}
}

// SilenceFor24Hours puts the monitor in sleep mode for 24 h.
func (m *Monitor) SilenceFor24Hours() {
	until := time.Now().Add(24 * time.Hour)
	m.mu.Lock()
	m.silentUntil = until
	m.mu.Unlock()
	_ = os.WriteFile(m.silenceFile, []byte(strconv.FormatInt(until.Unix(), 10)), 0644)
	log.Println("SoundBrake: silenced for 24 hours")
}

// IsSilenced reports whether the 24 h sleep mode is active.
func (m *Monitor) IsSilenced() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return time.Now().Before(m.silentUntil)
}

// CancelSilence immediately ends any active 24 h sleep mode.
func (m *Monitor) CancelSilence() {
	m.mu.Lock()
	m.silentUntil = time.Time{}
	m.mu.Unlock()
	_ = os.Remove(m.silenceFile)
	log.Println("SoundBrake: silence cancelled")
}

// OnDismiss is called when the user clicks "Dismiss" in a notification.
// Each successive dismiss doubles the cooldown (backoff), capped at 2 hours.
func (m *Monitor) OnDismiss() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dismissCount++
	base := dismissCooldown[m.currentLevel]
	if base == 0 {
		base = 10 * time.Minute
	}
	multiplier := 1 << (m.dismissCount - 1) // 1, 2, 4, 8, …
	cooldown := base * time.Duration(multiplier)
	if cooldown > 2*time.Hour {
		cooldown = 2 * time.Hour
	}
	m.inDismissCooldown = true
	m.cooldownUntil = time.Now().Add(cooldown)
	log.Printf("SoundBrake: Dismiss #%d — cooldown %.0f min", m.dismissCount, cooldown.Minutes())
}

// --- helpers ---

func classifyVolume(vol int) types.Level {
	switch {
	case vol >= 95:
		return types.LevelCritical
	case vol >= 85:
		return types.Level2
	case vol >= 75:
		return types.Level1
	default:
		return types.LevelSafe
	}
}

// deviceLoop polls the active output device every deviceCheckInterval and
// resets all sustain timers when the device changes (e.g. headphones plugged in).
func (m *Monitor) deviceLoop() {
	// Initialise current device without waiting for the first tick.
	if dev, err := audio.GetOutputDevice(); err == nil && dev != "" {
		m.mu.Lock()
		m.currentDevice = dev
		m.mu.Unlock()
		log.Printf("SoundBrake: initial output device: %q", dev)
	}

	ticker := time.NewTicker(deviceCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			dev, err := audio.GetOutputDevice()
			if err != nil || dev == "" {
				continue
			}
			m.mu.Lock()
			if m.currentDevice != "" && m.currentDevice != dev {
				log.Printf("SoundBrake: output device changed (%q → %q), resetting timers",
					m.currentDevice, dev)
				// New device gets a clean slate — accumulated exposure resets.
				m.totalDangerTime = 0
				m.dangerTimeAtWarn = 0
				m.warnedAt = time.Time{}
				m.inDismissCooldown = false
				m.lowListenTime = 0
				m.lowListenWarnedAt = 0
				m.criticalHoldTime = 0
			}
			m.currentDevice = dev
			m.mu.Unlock()
		}
	}
}

func (m *Monitor) loop() {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.tick()
		}
	}
}

func (m *Monitor) tick() {
	if m.IsSilenced() {
		return
	}

	vol, active, err := audio.GetAudioInfo()
	if err != nil {
		log.Printf("SoundBrake tick: GetAudioInfo error: %v", err)
		return
	}
	if !active {
		// Volume may be high but nothing is actually playing — skip accumulation.
		// Reset criticalHoldTime so the 30 s grace period restarts when playback resumes.
		m.mu.Lock()
		m.criticalHoldTime = 0
		m.mu.Unlock()
		log.Printf("SoundBrake tick: volume=%d%% but no audio playing — skip", vol)
		return
	}
	log.Printf("SoundBrake tick: volume=%d%%", vol)

	newLevel := classifyVolume(vol)

	m.mu.Lock()
	defer m.mu.Unlock()

	// ── Critical (≥95%) ─────────────────────────────────────────────────
	if newLevel == types.LevelCritical {
		// Accumulate danger time even at Critical so it carries into next level.
		m.totalDangerTime += pollInterval
		// Accumulate how long we've been continuously at ≥95%.
		m.criticalHoldTime += pollInterval
		// Clear low-listen timer — user is now in the danger zone.
		m.lowListenTime = 0
		m.lowListenWarnedAt = 0
		log.Printf("SoundBrake: accumulated danger time: %.1f min, critical hold: %.0f s",
			m.totalDangerTime.Minutes(), m.criticalHoldTime.Seconds())

		// Wait for the grace period before acting — prevents firing when the
		// user briefly scrubs through 100%.
		if m.criticalHoldTime < criticalGracePeriod {
			return
		}

		// Respect cooldown window (notification pending or dismiss clicked).
		if m.inDismissCooldown {
			if time.Now().Before(m.cooldownUntil) {
				return
			}
			m.inDismissCooldown = false
		}
		m.currentLevel = types.LevelCritical
		// Block re-firing for 65 s (notification display window).
		m.inDismissCooldown = true
		m.cooldownUntil = time.Now().Add(65 * time.Second)
		// Mark post-critical window: if the user raises volume again within 10 min,
		// the next Level1/2 warning fires immediately without waiting for threshold.
		m.postCriticalUntil = time.Now().Add(10 * time.Minute)
		m.mu.Unlock()
		_ = audio.SetVolume(70)
		notification.SendCritical(m)
		m.mu.Lock()
		m.warnedAt = time.Now()
		return
	}

	// ── Safe (<75%) ──────────────────────────────────────────────────────
	if newLevel == types.LevelSafe {
		m.currentLevel = types.LevelSafe
		m.criticalHoldTime = 0

		if time.Now().Before(m.postCriticalUntil) {
			// Volume was just forcibly lowered by the critical action.
			// Preserve totalDangerTime so that raising volume again triggers
			// an immediate re-warning — don't let the user bypass protection.
			m.warnedAt = time.Time{}
			m.inDismissCooldown = false
			m.lowListenTime = 0
			m.lowListenWarnedAt = 0
		} else {
			// Normal voluntary safe zone — full reset.
			m.totalDangerTime = 0
			m.dangerTimeAtWarn = 0
			m.warnedAt = time.Time{}
			m.inDismissCooldown = false
			m.dismissCount = 0
			m.postCriticalUntil = time.Time{}

			// Track moderate listening (40–74%): accumulate continuously.
			const lowThreshold = 60 * time.Minute
			if vol >= 40 {
				m.lowListenTime += pollInterval
				log.Printf("SoundBrake: low listen time: %.1f min", m.lowListenTime.Minutes())
				if m.lowListenTime >= lowThreshold &&
					m.lowListenTime-m.lowListenWarnedAt >= lowThreshold {
					warnedAt := m.lowListenTime
					m.lowListenWarnedAt = warnedAt
					m.mu.Unlock()
					notification.SendLongListening(m)
					m.mu.Lock()
				}
			} else {
				// Below 40% — reset low-listen timer.
				m.lowListenTime = 0
				m.lowListenWarnedAt = 0
			}
		}
		return
	}

	// ── Level1 / Level2 ─────────────────────────────────────────────────
	// Accumulate danger exposure every tick regardless of level transitions.
	// Clear low-listen and critical-hold timers — no longer in those zones.
	m.lowListenTime = 0
	m.lowListenWarnedAt = 0
	m.criticalHoldTime = 0
	m.totalDangerTime += pollInterval
	log.Printf("SoundBrake: accumulated danger time: %.1f min", m.totalDangerTime.Minutes())

	m.currentLevel = newLevel

	// In dismiss cooldown?
	if m.inDismissCooldown {
		if time.Now().Before(m.cooldownUntil) {
			return
		}
		m.inDismissCooldown = false
	}

	elapsed := int(m.totalDangerTime.Minutes())

	// Post-critical: user raised volume after the forced reduction → warn immediately.
	postCrit := time.Now().Before(m.postCriticalUntil)
	if postCrit {
		m.postCriticalUntil = time.Time{} // consume the flag
	} else {
		threshold := triggerDuration[newLevel]
		if m.totalDangerTime < threshold {
			return // not enough accumulated exposure yet
		}
		// Prevent re-warning until another full threshold of danger time accumulates.
		if m.totalDangerTime-m.dangerTimeAtWarn < threshold {
			return
		}
	}

	// Fire warning
	m.mu.Unlock()
	notification.SendWarning(newLevel, vol, elapsed, m)
	m.mu.Lock()
	m.warnedAt = time.Now()
	m.dangerTimeAtWarn = m.totalDangerTime // mark where we warned
}
