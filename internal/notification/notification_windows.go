//go:build windows

package notification

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"soundbrake/internal/i18n"
	"soundbrake/internal/types"
)

// regAppID registers SoundBrake as a known application in the registry so that
// Windows Toast notifications with action buttons work correctly.
const appID = "SoundBrake.HearingProtection"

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
	go showToast(title, body, d)
}

func sendCritical(d Dismisser) {
	go showToast(i18n.T.CritTitle, i18n.T.CritBody, d)
}

func sendLongListening(d Dismisser) {
	go showToast(i18n.T.WarnLowTitle, i18n.T.WarnLowBody, d)
}

// showToast displays a Windows 10/11 Toast notification with two action buttons
// and waits up to 65 seconds for the user to click one.
func showToast(title, body string, d Dismisser) {
	esc := func(s string) string {
		s = strings.ReplaceAll(s, `\`, `\\`)
		s = strings.ReplaceAll(s, `"`, `\"`)
		return s
	}

	// Temp file used as IPC channel: PS Register-ObjectEvent -Action writes to it,
	// main PS loop polls for it, then outputs content to stdout for Go to read.
	// Using a file avoids COM apartment / thread scope issues with add_Activated.
	tmpPath := filepath.Join(os.TempDir(),
		fmt.Sprintf("soundbrake_toast_%d.txt", time.Now().UnixNano()))
	defer os.Remove(tmpPath)

	// Resolve icon path
	iconURI := ""
	if exePath, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exePath), "icon.ico")
		if _, err := os.Stat(candidate); err == nil {
			iconURI = "file:///" + filepath.ToSlash(candidate)
		}
	}

	imageTag := ""
	if iconURI != "" {
		imageTag = fmt.Sprintf(`<image placement="appLogoOverride" src="%s"/>`, iconURI)
	}

	ps := fmt.Sprintf(`
$ErrorActionPreference = 'SilentlyContinue'
[void][Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications,        ContentType=WindowsRuntime]
[void][Windows.Data.Xml.Dom.XmlDocument,                  Windows.Data.Xml.Dom.XmlDocument, ContentType=WindowsRuntime]
[void][Windows.UI.Notifications.ToastNotification,        Windows.UI.Notifications,         ContentType=WindowsRuntime]

$appId    = '%s'
$tmpFile  = '%s'

$regPath = "HKCU:\Software\Classes\AppUserModelId\$appId"
if (-not (Test-Path $regPath)) { New-Item -Path $regPath -Force | Out-Null }
Set-ItemProperty $regPath -Name DisplayName -Value 'SoundBrake'
Set-ItemProperty $regPath -Name IconUri      -Value '%s'

$xml = [xml]@"
<toast duration="long">
  <visual><binding template="ToastGeneric">
    <text>%s</text>
    <text>%s</text>
    %s
  </binding></visual>
  <actions>
    <action content="%s" arguments="dismiss" activationType="foreground"/>
    <action content="%s" arguments="silence" activationType="foreground"/>
  </actions>
</toast>
"@

$doc = New-Object Windows.Data.Xml.Dom.XmlDocument
$doc.LoadXml($xml.OuterXml)
$toast = New-Object Windows.UI.Notifications.ToastNotification $doc

# Register-ObjectEvent -Action runs in PS event engine's background context,
# which correctly receives WinRT events across COM apartments.
Register-ObjectEvent -InputObject $toast -EventName 'Activated' -SourceIdentifier 'SB_Activated' -MessageData $tmpFile -Action {
    $action = try { $Event.SourceEventArgs.Arguments } catch { 'dismiss' }
    [System.IO.File]::WriteAllText($Event.MessageData, $action)
} | Out-Null

Register-ObjectEvent -InputObject $toast -EventName 'Dismissed' -SourceIdentifier 'SB_Dismissed' -MessageData $tmpFile -Action {
    # Dismissed without clicking a button — write empty so loop can exit
    if (-not (Test-Path $Event.MessageData)) {
        [System.IO.File]::WriteAllText($Event.MessageData, '')
    }
} | Out-Null

$notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($appId)
$notifier.Show($toast)

# Poll for temp file (written by Register-ObjectEvent action)
$end = [DateTime]::UtcNow.AddSeconds(63)
while ([DateTime]::UtcNow -lt $end -and -not (Test-Path $tmpFile)) {
    Start-Sleep -Milliseconds 250
}

$result = ''
if (Test-Path $tmpFile) {
    $result = (Get-Content $tmpFile -Raw -ErrorAction SilentlyContinue) -replace '\s',''
    Remove-Item $tmpFile -ErrorAction SilentlyContinue
}

Unregister-Event -SourceIdentifier 'SB_Activated' -ErrorAction SilentlyContinue
Unregister-Event -SourceIdentifier 'SB_Dismissed' -ErrorAction SilentlyContinue

Write-Output $result
`, appID, filepath.ToSlash(tmpPath), esc(iconURI),
		esc(title), esc(body), imageTag,
		esc(i18n.T.BtnDismiss), esc(i18n.T.BtnSilence))

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		log.Printf("notification(windows): toast error: %v", err)
		return
	}

	switch strings.TrimSpace(string(out)) {
	case "dismiss":
		d.OnDismiss()
	case "silence":
		d.SilenceFor24Hours()
	}
}
