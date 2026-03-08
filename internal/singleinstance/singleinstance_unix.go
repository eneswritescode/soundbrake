//go:build linux || darwin

package singleinstance

import (
	"os"
	"path/filepath"
	"syscall"
)

var lockFile *os.File

// Acquire tries to place an exclusive advisory lock on a per-user lock file.
// Returns false if another instance already holds the lock.
func Acquire() bool {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "SoundBrake")
	_ = os.MkdirAll(dir, 0755)

	path := filepath.Join(dir, "soundbrake.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return true // can't check — allow startup
	}

	// Non-blocking exclusive lock
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		f.Close()
		return false
	}
	lockFile = f
	return true
}
