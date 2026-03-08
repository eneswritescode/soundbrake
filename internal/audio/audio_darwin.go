//go:build darwin

package audio

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// GetVolume returns the current system output volume as a percentage (0–100).
func GetVolume() (int, error) {
	out, err := exec.Command("osascript", "-e", "output volume of (get volume settings)").Output()
	if err != nil {
		return 50, fmt.Errorf("audio.GetVolume: %w", err)
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 50, nil
	}
	return v, nil
}

// GetOutputDevice returns the name of the current default audio output device.
// Used by the monitor to detect headphone plug/unplug events.
// Uses system_profiler which is always available; runs on a 30 s interval so
// the ~0.5 s latency is acceptable.
func GetOutputDevice() (string, error) {
	out, err := exec.Command("system_profiler", "SPAudioDataType").Output()
	if err != nil {
		return "", fmt.Errorf("audio.GetOutputDevice: %w", err)
	}
	lines := strings.Split(string(out), "\n")
	for i, line := range lines {
		if strings.Contains(line, "Default Output Device: Yes") {
			// Device name is the section header immediately above its properties.
			for j := i - 1; j >= 0; j-- {
				trimmed := strings.TrimSpace(lines[j])
				if strings.HasSuffix(trimmed, ":") {
					return strings.TrimSuffix(trimmed, ":"), nil
				}
			}
		}
	}
	return "", nil
}

// GetAudioInfo returns the current volume and whether audio is actively rendering.
// macOS doesn't expose a simple built-in API to check peak/stream activity
// without third-party tools, so active is always true to avoid false negatives.
func GetAudioInfo() (vol int, active bool, err error) {
	vol, err = GetVolume()
	return vol, true, err
}

// SetVolume sets the system output volume to percent (0–100).
func SetVolume(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	script := fmt.Sprintf("set volume output volume %d", percent)
	return exec.Command("osascript", "-e", script).Run()
}
