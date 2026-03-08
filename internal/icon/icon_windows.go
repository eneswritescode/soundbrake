//go:build windows

package icon

// PNG returns the tray icon as ICO bytes on Windows.
// getlantern/systray on Windows requires ICO format, not PNG.
func PNG() []byte {
	return icoData
}
