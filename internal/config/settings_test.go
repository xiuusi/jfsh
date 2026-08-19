package config

import (
	"reflect"
	"testing"
)

func TestParseSkipSegments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
		wantErr  bool
	}{
		{
			name:     "empty input",
			input:    "",
			expected: []string{},
			wantErr:  false,
		},
		{
			name:     "whitespace only",
			input:    "   ",
			expected: []string{},
			wantErr:  false,
		},
		{
			name:     "single type",
			input:    "Intro",
			expected: []string{"Intro"},
			wantErr:  false,
		},
		{
			name:     "multiple types with whitespace",
			input:    " Recap, Intro , Outro ",
			expected: []string{"Recap", "Intro", "Outro"},
			wantErr:  false,
		},
		{
			name:     "empty entries are dropped",
			input:    "Recap,,Intro,",
			expected: []string{"Recap", "Intro"},
			wantErr:  false,
		},
		{
			name:    "unknown type",
			input:   "Intro, Filler",
			wantErr: true,
		},
		{
			name:    "case sensitive",
			input:   "intro",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSkipSegments(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseSkipSegments(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseSkipSegments(%q) unexpected error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("ParseSkipSegments(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}
