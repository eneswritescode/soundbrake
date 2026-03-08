//go:build darwin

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
	go showDialog(title, body, d)
}

func sendCritical(d Dismisser) {
	go showDialog(i18n.T.CritTitle, i18n.T.CritBody, d)
}

func sendLongListening(d Dismisser) {
	go showDialog(i18n.T.WarnLowTitle, i18n.T.WarnLowBody, d)
}

// showDialog sends a macOS notification with optional action buttons.
//
// Priority:
//  1. terminal-notifier (brew install terminal-notifier) — native buttons, no modal.
//  2. osascript display notification banner — no buttons but non-intrusive.
func showDialog(title, body string, d Dismisser) {
	// 1. terminal-notifier (preferred — proper action support)
	if _, err := exec.LookPath("terminal-notifier"); err == nil {
		out, err := exec.Command(
			"terminal-notifier",
			"-title", title,
			"-message", body,
			"-actions", i18n.T.BtnDismiss+","+i18n.T.BtnSilence,
			"-timeout", "30",
		).Output()
		if err == nil {
			switch strings.TrimSpace(string(out)) {
			case "@" + i18n.T.BtnDismiss, i18n.T.BtnDismiss:
				d.OnDismiss()
			case "@" + i18n.T.BtnSilence, i18n.T.BtnSilence:
				d.SilenceFor24Hours()
			}
			return
		}
		log.Printf("notification(darwin): terminal-notifier error: %v", err)
	}

	// 2. Fallback: plain banner (no buttons — non-intrusive)
	bannerScript := fmt.Sprintf(
		`display notification %q with title %q`,
		body, title,
	)
	if err := exec.Command("osascript", "-e", bannerScript).Run(); err != nil {
		log.Printf("notification(darwin): banner error: %v", err)
	}
}
