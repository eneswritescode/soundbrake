# Changelog

All notable changes to SoundBrake are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).  
SoundBrake uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [1.0.0] — 2025-01-01

### Added

- **Cross-platform system tray application** — Windows, macOS, and Linux support in a single Go codebase.
- **Real-time volume monitoring** — polls the active audio output device every 5 seconds via platform-native APIs (WASAPI on Windows, `osascript` on macOS, `pactl`/PipeWire on Linux).
- **Three warning levels** with configurable trigger durations:
  - Level 1 (75–84%): notification after 60 minutes of sustained exposure.
  - Level 2 (85–94%): notification after 20 minutes of sustained exposure.
  - Critical (≥ 95%): notification + automatic volume reduction after a 4-minute grace period.
- **Cumulative exposure tracking** — exposure time accumulates across level changes; resets only when volume returns to Safe or the output device changes.
- **Dismiss backoff** — cooldown after each dismiss doubles with each consecutive dismissal (capped at 2 hours), preventing notification spam.
- **Silence 24 h** — one-click tray option to suppress all warnings for 24 hours; persisted across reboots.
- **Long listening reminder** — gentle nudge after extended listening at moderate volumes (40–74%).
- **Active device detection** — detects headphone plug/unplug every 30 seconds and resets exposure timers accordingly.
- **Single-instance guard** — prevents duplicate processes via a named mutex (Windows) or lock-file (macOS/Linux).
- **Launch on login** — optional auto-start registration on all three platforms.
- **13-language UI** — auto-detected from the OS locale: English, Turkish, German, French, Spanish, Italian, Russian, Portuguese (Brazil), Dutch, Polish, Japanese, Korean, Chinese (Simplified).
- **Log rotation** — log file at `%AppData%\SoundBrake\soundbrake.log` (Windows) / `~/.config/SoundBrake/soundbrake.log` (macOS/Linux) is rotated at 5 MB.
- **Windows installer** (Inno Setup 6) with 12-language wizard, optional desktop shortcut, optional startup entry, standard uninstall via Control Panel.
- **macOS disk image** — universal binary `.dmg` built with `create-dmg`, supports code signing and notarization.
- **Linux packages** — `.deb` (Debian/Ubuntu) and `.rpm` (Fedora/RHEL) built with `fpm`.
- **CI pipeline** — GitHub Actions workflow builds and vets the project on Windows, macOS, and Linux on every push/PR.

[Unreleased]: https://github.com/eneswritescode/soundbrake/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/eneswritescode/soundbrake/releases/tag/v1.0.0
