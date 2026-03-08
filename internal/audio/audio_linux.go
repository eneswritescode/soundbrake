//go:build linux

package audio

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// GetVolume returns the current PulseAudio/PipeWire default sink volume as a percentage (0–100).
// Falls back to amixer (ALSA) if pactl is unavailable.
func GetVolume() (int, error) {
	// Try pactl first (PulseAudio / PipeWire)
	out, err := exec.Command("pactl", "get-sink-volume", "@DEFAULT_SINK@").Output()
	if err == nil {
		return parsePactl(string(out))
	}
	// Fallback: amixer
	out, err = exec.Command("amixer", "get", "Master").Output()
	if err != nil {
		return 50, fmt.Errorf("audio.GetVolume: %w", err)
	}
	return parseAmixer(string(out))
}

// SetVolume sets the default sink volume to percent (0–100).
func SetVolume(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	err := exec.Command("pactl", "set-sink-volume", "@DEFAULT_SINK@",
		fmt.Sprintf("%d%%", percent)).Run()
	if err != nil {
		// Fallback: amixer
		return exec.Command("amixer", "set", "Master",
			fmt.Sprintf("%d%%", percent), "--", "quiet").Run()
	}
	return nil
}

// GetOutputDevice returns the name of the current default audio output sink.
// Used by the monitor to detect headphone plug/unplug events.
func GetOutputDevice() (string, error) {
	// pactl get-default-sink is instant on PulseAudio/PipeWire
	out, err := exec.Command("pactl", "get-default-sink").Output()
	if err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	// Fallback: parse 'pactl info'
	info, err2 := exec.Command("pactl", "info").Output()
	if err2 != nil {
		return "", fmt.Errorf("audio.GetOutputDevice: %w", err)
	}
	for _, line := range strings.Split(string(info), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "Default Sink:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}
	return "", nil
}

// GetAudioInfo returns the current volume and whether audio is actively playing.
// Uses pactl list short sink-inputs to check for active PulseAudio/PipeWire streams.
func GetAudioInfo() (vol int, active bool, err error) {
	vol, err = GetVolume()
	if err != nil {
		return vol, true, err
	}
	// One line per active stream; empty output means nothing is playing.
	out, e := exec.Command("pactl", "list", "short", "sink-inputs").Output()
	if e != nil {
		return vol, true, nil // assume active if pactl fails
	}
	return vol, strings.TrimSpace(string(out)) != "", nil
}

var pactlRe = regexp.MustCompile(`(\d+)%`)

func parsePactl(s string) (int, error) {
	m := pactlRe.FindStringSubmatch(s)
	if m == nil {
		return 50, nil
	}
	return strconv.Atoi(m[1])
}

func parseAmixer(s string) (int, error) {
	// Look for [XX%]
	re := regexp.MustCompile(`\[(\d+)%\]`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 50, nil
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 50, nil
	}
	_ = strings.TrimSpace // keep import
	return v, nil
}
