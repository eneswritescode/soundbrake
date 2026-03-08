//go:build linux

package startup

import (
	"fmt"
	"os"
	"path/filepath"
)

// desktopPath returns the path to the XDG autostart .desktop file.
func desktopPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "autostart", "soundbrake.desktop")
}

const desktopTemplate = `[Desktop Entry]
Type=Application
Name=SoundBrake
Comment=Hearing Protection Monitor
Exec=%s
Icon=audio-volume-high
Terminal=false
Categories=Utility;
X-GNOME-Autostart-enabled=true
`

// Register creates an XDG autostart .desktop entry so SoundBrake starts on login.
func Register() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	content := fmt.Sprintf(desktopTemplate, exePath)
	path := desktopPath()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// Unregister removes the XDG autostart .desktop entry.
func Unregister() error {
	return os.Remove(desktopPath())
}
