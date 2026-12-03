package config

import (
	"fmt"
	"strings"
)

// Settings holds the editable jfsh configuration values shown in the TUI
// settings screen. Password is only used for authentication and is never
// persisted.
type Settings struct {
	Host         string
	Username     string
	Password     string
	Device       string
	SkipSegments []string
}

// knownSegmentTypes are the media segment types accepted by Jellyfin.
var knownSegmentTypes = []string{"Unknown", "Commercial", "Preview", "Recap", "Outro", "Intro"}

func isKnownSegmentType(s string) bool {
	for _, t := range knownSegmentTypes {
		if s == t {
			return true
		}
	}
	return false
}

// ParseSkipSegments parses a comma-separated list of media segment types,
// trimming whitespace and dropping empty entries. Unknown segment types are an
// error.
func ParseSkipSegments(input string) ([]string, error) {
	if strings.TrimSpace(input) == "" {
		return []string{}, nil
	}
	var segments []string
	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !isKnownSegmentType(part) {
			return nil, fmt.Errorf("unknown segment type %q (valid: %s)", part, strings.Join(knownSegmentTypes, ", "))
		}
		segments = append(segments, part)
	}
	return segments, nil
}
