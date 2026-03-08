//go:build windows

package singleinstance

import (
	"syscall"
	"unsafe"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var createMutex = kernel32.NewProc("CreateMutexW")

var mutexHandle uintptr

// Acquire tries to claim the global named mutex.
// Returns false if another instance is already running.
func Acquire() bool {
	name, _ := syscall.UTF16PtrFromString("Global\\SoundBrake.SingleInstance")
	h, _, err := createMutex.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return false
	}
	// ERROR_ALREADY_EXISTS = 183
	if err.(syscall.Errno) == 183 {
		return false
	}
	mutexHandle = h
	return true
}
