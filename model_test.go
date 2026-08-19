package main

import "testing"

func TestSearchFilterNext(t *testing.T) {
	want := []searchFilter{
		searchFilterAll,
		searchFilterMovie,
		searchFilterSeries,
		searchFilterEpisode,
		searchFilterWatched,
		searchFilterUnwatched,
	}
	f := searchFilterAll
	for i := range want {
		if f != want[i] {
			t.Fatalf("filter at position %d = %v, want %v", i, f, want[i])
		}
		f = f.next()
	}
	// after the last filter it must wrap back to All
	if f != searchFilterAll {
		t.Fatalf("next() after last filter = %v, want All", f)
	}
}

func TestSearchFilterString(t *testing.T) {
	want := map[searchFilter]string{
		searchFilterAll:       "All",
		searchFilterMovie:     "Movie",
		searchFilterSeries:    "Series",
		searchFilterEpisode:   "Episode",
		searchFilterWatched:   "Watched",
		searchFilterUnwatched: "Unwatched",
	}
	for f, s := range want {
		if f.String() != s {
			t.Fatalf("filter %d String() = %q, want %q", f, f.String(), s)
		}
	}
}
