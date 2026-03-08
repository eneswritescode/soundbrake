//go:build darwin

package startup

import (
	"fmt"
	"os"
	"path/filepath"
)

// plistPath returns the path to the LaunchAgent plist file.
func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.soundbrake.xyz.plist")
}

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>             <string>com.soundbrake.xyz</string>
    <key>ProgramArguments</key>  <array><string>%s</string></array>
    <key>RunAtLoad</key>         <true/>
    <key>KeepAlive</key>         <false/>
    <key>StandardOutPath</key>   <string>/tmp/soundbrake.log</string>
    <key>StandardErrorPath</key> <string>/tmp/soundbrake.log</string>
</dict>
</plist>
`

// Register installs a LaunchAgent plist so SoundBrake starts on user login.
func Register() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	plist := fmt.Sprintf(plistTemplate, exePath)
	path := plistPath()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(plist), 0644)
}

// Unregister removes the LaunchAgent plist.
func Unregister() error {
	return os.Remove(plistPath())
}
