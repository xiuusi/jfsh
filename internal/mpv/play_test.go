package mpv

import (
	"testing"

	"github.com/sj14/jellyfin-go/api"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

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

func TestShouldSkipReporting(t *testing.T) {
	watched := true
	unwatched := false

	item := func(kind api.BaseItemKind, played *bool) jellyfin.Item {
		dto := jellyfin.Item{Type: &kind}
		if played != nil {
			dto.UserData.Set(&api.UserItemDataDto{Played: played})
		}
		return dto
	}

	tests := []struct {
		name    string
		item    jellyfin.Item
		enabled bool
		want    bool
	}{
		{name: "disabled never skips", item: item(api.BASEITEMKIND_MOVIE, &watched), enabled: false, want: false},
		{name: "watched movie skips", item: item(api.BASEITEMKIND_MOVIE, &watched), enabled: true, want: true},
		{name: "unwatched movie reports", item: item(api.BASEITEMKIND_MOVIE, &unwatched), enabled: true, want: false},
		{name: "watched episode skips", item: item(api.BASEITEMKIND_EPISODE, &watched), enabled: true, want: true},
		{name: "unwatched episode reports", item: item(api.BASEITEMKIND_EPISODE, &unwatched), enabled: true, want: false},
		{name: "watched series is not skipped", item: item(api.BASEITEMKIND_SERIES, &watched), enabled: true, want: false},
		{name: "watched video is not skipped", item: item(api.BASEITEMKIND_VIDEO, &watched), enabled: true, want: false},
		{name: "movie without user data reports", item: item(api.BASEITEMKIND_MOVIE, nil), enabled: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldSkipReporting(tt.item, tt.enabled); got != tt.want {
				t.Fatalf("shouldSkipReporting(%v, %v) = %v, want %v", tt.item.GetType(), tt.enabled, got, tt.want)
			}
		})
	}
}
