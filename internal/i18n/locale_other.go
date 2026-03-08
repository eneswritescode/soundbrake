//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// langMap maps BCP-47 / POSIX language prefixes to our Inno Setup language
// names. Only 2-letter prefixes are used; region codes are ignored.
var langMap = map[string]string{
	"tr": "turkish",
	"de": "german",
	"fr": "french",
	"es": "spanish",
	"it": "italian",
	"ru": "russian",
	"pt": "portuguese",
	"nl": "dutch",
	"pl": "polish",
	"ja": "japanese",
	"ko": "korean",
	"zh": "chinese",
	"en": "english",
}

// detectLocale reads LANG (or LANGUAGE / LC_ALL) and returns an Inno Setup
// language name. Falls back to "english" if nothing matches.
func detectLocale() string {
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LANG"} {
		val := os.Getenv(env)
		if val == "" {
			continue
		}
		// LANG is typically "de_DE.UTF-8"; take the 2-letter prefix.
		prefix := strings.ToLower(val)
		prefix = strings.Split(prefix, ".")[0] // strip encoding
		prefix = strings.Split(prefix, "_")[0] // strip region
		if code, ok := langMap[prefix]; ok {
			return code
		}
	}
	return "english"
}
