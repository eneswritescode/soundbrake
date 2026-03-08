//go:build windows

package audio

// GetOutputDevice is not implemented on Windows.
// Returns empty string so the monitor's device-change logic is a no-op.
func GetOutputDevice() (string, error) {
	return "", nil
}
