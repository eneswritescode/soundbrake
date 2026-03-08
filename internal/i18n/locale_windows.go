//go:build windows

package i18n

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// detectLocale reads the language code written by the Inno Setup installer
// under HKCU\Software\SoundBrake → Language.
// Falls back to "english" if the key is absent or empty.
func detectLocale() string {
	k, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\SoundBrake`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return "english"
	}
	defer k.Close()

	val, _, err := k.GetStringValue("Language")
	if err != nil || val == "" {
		return "english"
	}
	return strings.ToLower(strings.TrimSpace(val))
}
