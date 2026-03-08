// Package notification provides cross-platform desktop notifications
// for SoundBrake, including action buttons.
package notification

import "soundbrake/internal/types"

// Dismisser is implemented by *monitor.Monitor and is accepted by
// notification send functions to avoid circular imports.
type Dismisser interface {
	OnDismiss()
	SilenceFor24Hours()
}

// SendWarning sends a desktop notification for Level1 or Level2 volume warnings.
// elapsed is the total accumulated danger-time in minutes, shown in the message body.
// Implemented per-platform in notification_<os>.go files.
func SendWarning(level types.Level, vol int, elapsed int, d Dismisser) {
	sendWarning(level, vol, elapsed, d)
}

// SendCritical sends an urgent notification after the volume was force-lowered
// to 70% because it exceeded the critical threshold.
func SendCritical(d Dismisser) {
	sendCritical(d)
}

// SendLongListening sends a gentle reminder that the user has been listening
// for an extended period at moderate volume (40–74%). Does not change volume.
func SendLongListening(d Dismisser) {
	sendLongListening(d)
}
