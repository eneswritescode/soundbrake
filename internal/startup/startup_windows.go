//go:build windows

package startup

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const regKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const appName = "SoundBrake"

// Register adds SoundBrake to the Windows startup registry key
// HKCU\Software\Microsoft\Windows\CurrentVersion\Run so it launches
// automatically when the current user logs in.
// If the key already exists with the correct path, it is a no-op.
func Register() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	k, _, err := registry.CreateKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	// Only write if not already set to the right value
	existing, _, _ := k.GetStringValue(appName)
	if existing == exePath {
		return nil
	}
	return k.SetStringValue(appName, exePath)
}

// Unregister removes SoundBrake from the startup registry key.
func Unregister() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return nil // key doesn't exist — nothing to do
	}
	defer k.Close()
	return k.DeleteValue(appName)
}
