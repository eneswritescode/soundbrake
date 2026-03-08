// Package types defines shared types used across soundbrake sub-packages
// to avoid circular imports.
package types

// Level represents one of the monitoring danger zones.
type Level int

const (
	LevelSafe     Level = 0 // < 75%
	Level1        Level = 1 // 75–84% — warn after 60 min
	Level2        Level = 2 // 85–94% — warn after 20 min
	LevelCritical Level = 3 // ≥ 95% — immediate action
)
