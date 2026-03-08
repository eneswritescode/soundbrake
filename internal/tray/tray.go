package tray

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"time"

	"github.com/getlantern/systray"

	"soundbrake/internal/i18n"
	"soundbrake/internal/icon"
	"soundbrake/internal/monitor"
	"soundbrake/internal/startup"
)

// Run initialises the system tray and blocks until the user quits.
func Run(mon *monitor.Monitor) {
	systray.Run(
		func() { onReady(mon) },
		func() { onExit(mon) },
	)
}

func onReady(mon *monitor.Monitor) {
	systray.SetIcon(icon.PNG())
	systray.SetTitle("SoundBrake")
	systray.SetTooltip(i18n.T.Tooltip)

	// Start the background volume monitor
	mon.Start()

	// ── Menu ─────────────────────────────────────────────────────────────
	mStatus := systray.AddMenuItem(i18n.T.StatusActive, "Current monitoring status")
	mStatus.Disable()

	systray.AddSeparator()

	mSilence := systray.AddMenuItem(i18n.T.MenuSilence, "Suspend all notifications for 24 hours")
	mResume := systray.AddMenuItem(i18n.T.MenuResume, "Cancel silence mode")
	mResume.Hide()

	systray.AddSeparator()

	mStartup := systray.AddMenuItemCheckbox(
		i18n.T.MenuLaunchLogin,
		i18n.T.MenuLaunchLogin,
		true,
	)

	systray.AddSeparator()

	mAbout := systray.AddMenuItem(i18n.T.MenuAbout, "https://github.com/eneswritescode/soundbrake")

	mQuit := systray.AddMenuItem(i18n.T.MenuQuit, i18n.T.MenuQuit)

	// ── Status refresh goroutine ─────────────────────────────────────────
	go func() {
		for range time.Tick(2 * time.Second) {
			if mon.IsSilenced() {
				mStatus.SetTitle(i18n.T.StatusSilenced)
				mSilence.Hide()
				mResume.Show()
			} else {
				mStatus.SetTitle(i18n.T.StatusActive)
				mResume.Hide()
				mSilence.Show()
			}
		}
	}()

	// ── Event loop ────────────────────────────────────────────────────────
	for {
		select {
		case <-mSilence.ClickedCh:
			mon.SilenceFor24Hours()
			mStatus.SetTitle(fmt.Sprintf(i18n.T.StatusSilencedUntil,
				time.Now().Add(24*time.Hour).Format("02 Jan 15:04")))
			mSilence.Hide()
			mResume.Show()
			log.Println("Tray: 24h silence activated")

		case <-mResume.ClickedCh:
			mon.CancelSilence()
			mStatus.SetTitle(i18n.T.StatusActive)
			mResume.Hide()
			mSilence.Show()
			log.Println("Tray: silence cancelled")

		case <-mStartup.ClickedCh:
			if mStartup.Checked() {
				mStartup.Uncheck()
				if err := startup.Unregister(); err != nil {
					log.Printf("Tray: startup.Unregister error: %v", err)
				}
			} else {
				mStartup.Check()
				if err := startup.Register(); err != nil {
					log.Printf("Tray: startup.Register error: %v", err)
				}
			}

		case <-mAbout.ClickedCh:
			openURL("https://github.com/eneswritescode/soundbrake")

		case <-mQuit.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func onExit(mon *monitor.Monitor) {
	mon.Stop()
	log.Println("SoundBrake: exiting cleanly.")
}

// openURL opens the given URL in the default browser.
func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Tray: failed to open URL: %v", err)
	}
}
