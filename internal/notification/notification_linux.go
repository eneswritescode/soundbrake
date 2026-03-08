//go:build linux

package notification

import (
	"fmt"
	"log"
	"os/exec"
	"strings"

	"soundbrake/internal/i18n"
	"soundbrake/internal/types"
)

func sendWarning(level types.Level, vol int, elapsed int, d Dismisser) {
	var title, body string
	switch level {
	case types.Level1:
		title = i18n.T.WarnL1Title
		body = fmt.Sprintf(i18n.T.WarnL1Body, vol, elapsed)
	case types.Level2:
		title = i18n.T.WarnL2Title
		body = fmt.Sprintf(i18n.T.WarnL2Body, vol, elapsed)
	default:
		return
	}
	go showNotification(title, body, d)
}

func sendCritical(d Dismisser) {
	go showNotification(i18n.T.CritTitle, i18n.T.CritBody, d)
}

func sendLongListening(d Dismisser) {
	go showNotification(i18n.T.WarnLowTitle, i18n.T.WarnLowBody, d)
}

// showNotification uses gdbus / notify-send to show a notification with action
// buttons over the D-Bus session bus (requires libnotify ≥ 0.7.9 or gdbus).
func showNotification(title, body string, d Dismisser) {
	// Try gdbus approach first — it supports action callbacks
	const busName = "org.freedesktop.Notifications"
	const objPath = "/org/freedesktop/Notifications"
	const iface = "org.freedesktop.Notifications"

	gdbusCmd := fmt.Sprintf(
		`gdbus call --session --dest %s --object-path %s --method %s.Notify `+
			`SoundBrake 0 audio-volume-high %q %q `+
			`['string:%s','string:dismiss','string:%s','string:silence'] `+
			`{'urgency': <byte 2>} 15000`,
		busName, objPath, iface, title, body,
		i18n.T.BtnDismiss, i18n.T.BtnSilence,
	)
	out, err := exec.Command("bash", "-c", gdbusCmd).Output()
	if err != nil {
		// Fallback to notify-send (no action button support, but still shows a notification)
		_ = exec.Command("notify-send", "-u", "critical",
			"-a", "SoundBrake",
			"-t", "15000",
			title, body).Run()
		log.Printf("notification(linux): gdbus error, used notify-send fallback: %v", err)
		return
	}

	// Parse the notification ID from the gdbus output: format is "(uint32 NN,)"
	notifIDStr := strings.Trim(strings.TrimSpace(string(out)), "(,)")
	notifIDStr = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(notifIDStr), "uint32 "))
	if notifIDStr == "" {
		return
	}

	// Wait for ActionInvoked for THIS notification only (match the ID to avoid
	// catching signals from other applications on the same session bus).
	waitCmd := fmt.Sprintf(
		`gdbus monitor --session --dest %s --object-path %s 2>&1 | `+
			`grep --line-buffered -m1 'ActionInvoked.*\b%s\b'`,
		busName, objPath, notifIDStr,
	)
	sigOut, err := exec.Command("bash", "-c", waitCmd).Output()
	if err != nil {
		return
	}
	sigStr := string(sigOut)
	switch {
	case strings.Contains(sigStr, "dismiss"):
		d.OnDismiss()
	case strings.Contains(sigStr, "silence"):
		d.SilenceFor24Hours()
	}
}
