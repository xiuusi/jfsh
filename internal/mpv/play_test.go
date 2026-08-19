package mpv

import "testing"

func TestIsLastToFirstWrap(t *testing.T) {
	tests := []struct {
		name         string
		currentIndex int
		nextIndex    int
		lastIndex    int
		expected     bool
	}{
		{name: "multi-item wrap", currentIndex: 2, nextIndex: 0, lastIndex: 2, expected: true},
		{name: "single item is not wrap", currentIndex: 0, nextIndex: 0, lastIndex: 0, expected: false},
		{name: "normal forward transition", currentIndex: 1, nextIndex: 2, lastIndex: 3, expected: false},
		{name: "first to second is not wrap", currentIndex: 0, nextIndex: 1, lastIndex: 3, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isLastToFirstWrap(tt.currentIndex, tt.nextIndex, tt.lastIndex); got != tt.expected {
				t.Fatalf("isLastToFirstWrap(%d, %d, %d) = %v, want %v", tt.currentIndex, tt.nextIndex, tt.lastIndex, got, tt.expected)
			}
		})
	}
}
