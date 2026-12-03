package mpv

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/xiuusi/jfsh/internal/config"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

func secondsToTicks(seconds float64) int64 {
	return int64(seconds * 10_000_000)
}

func ticksToSeconds(ticks int64) float64 {
	return float64(ticks) / 10_000_000
}

// isInsideSkippableSegment returns the end position of the segment that pos is inside of. Returns 0 if pos is not inside any segment.
func isInsideSkippableSegment(segments map[float64]float64, pos float64) float64 {
	for start, end := range segments {
		if pos >= start && pos < end {
			return end
		}
	}
	return 0
}

// isLastToFirstWrap reports whether mpv has wrapped from the final item to the
// first item in a multi-item playlist.
func isLastToFirstWrap(currentIndex, nextIndex, lastIndex int) bool {
	return lastIndex > 0 && currentIndex == lastIndex && nextIndex == 0
}

// shouldSkipReporting reports whether playback of item should not be reported
// to the Jellyfin server. When enabled, movies and episodes that are already
// marked as watched are played without recording any playback activity, so
// replaying them doesn't change their watched status, play count, last played
// date, or resume position.
func shouldSkipReporting(item jellyfin.Item, enabled bool) bool {
	return enabled &&
		(jellyfin.IsMovie(item) || jellyfin.IsEpisode(item)) &&
		jellyfin.Watched(item)
}

// Play streams the given items (starting at index) to mpv and tracks playback
// progress. If stop is closed while mpv is running, mpv is quit gracefully and
// Play returns once playback has stopped.
//
// When the session is configured to skip watched reporting, movies and
// episodes that are already marked as watched play normally but no playback
// start/progress/stop events are reported to the server.
func Play(session *config.Session, items []jellyfin.Item, index int, stop <-chan struct{}) error {
	client := session.Client
	mpv, err := createMpv()
	if err != nil {
		return fmt.Errorf("failed to create mpv client: %w", err)
	}
	defer mpv.close()

	// makes mpv report position in file
	if err := mpv.observeProperty("time-pos"); err != nil {
		// NOTE: is this a fatal error?
		return fmt.Errorf("failed to observe time-pos: %w", err)
	}

	// register Ctrl+s in mpv to trigger manual segment skip
	if err := mpv.keybind("Ctrl+s", "jfsh-skip-segment"); err != nil {
		slog.Error("failed to register skip-segment keybinding", "err", err)
	}

	// abort playback (e.g. user pressed Ctrl+C in the TUI)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-stop:
			slog.Info("stop requested; quitting mpv")
			if err := mpv.quit(); err != nil {
				slog.Error("failed to quit mpv", "err", err)
			}
		case <-done:
		}
	}()

	// keeps track of the playlist index of items as they get loaded into mpv
	playlistIDs := make([]int, 0, len(items))

	// load file specified by index
	url, err := jellyfin.GetStreamingURL(session.Host, session.Token, items[index])
	if err != nil {
		return fmt.Errorf("failed to build streaming url: %w", err)
	}
	start := ticksToSeconds(jellyfin.GetResumePosition(items[index]))
	title := jellyfin.GetMediaTitle(items[index])
	if err := mpv.playFile(url, title, start); err != nil {
		return fmt.Errorf("failed to play file: %w", err)
	}
	playlistIDs = append(playlistIDs, index)

	// append to playlist the files after the index
	for i := index + 1; i < len(items); i++ {
		url, err := jellyfin.GetStreamingURL(session.Host, session.Token, items[i])
		if err != nil {
			slog.Error("failed to build streaming url", "err", err, "item", items[i].GetName())
			continue
		}
		title := jellyfin.GetMediaTitle(items[i])
		if err := mpv.appendFile(url, title); err != nil {
			slog.Error("failed to append file to playlist", "err", err)
		}
		playlistIDs = append(playlistIDs, i)
	}

	// prepend to playlist the files before the index
	for i := index - 1; i >= 0; i-- {
		url, err := jellyfin.GetStreamingURL(session.Host, session.Token, items[i])
		if err != nil {
			slog.Error("failed to build streaming url", "err", err, "item", items[i].GetName())
			continue
		}
		title := jellyfin.GetMediaTitle(items[i])
		if err := mpv.prependFile(url, title); err != nil {
			slog.Error("failed to prepend file to playlist", "err", err)
		}
		playlistIDs = append(playlistIDs, i)
	}

	pos := float64(0)
	lastProgressUpdate := time.Now()
	item := items[index]
	currentOriginalIndex := index
	lastOriginalIndex := len(items) - 1
	finalStopReported := false
	suppressProgress := false
	skipReporting := false
	skippableSegmentTypes := session.SkipSegments
	skippableSegments := make(map[float64]float64)
	allSegments := make(map[float64]float64) // all segment types, for manual skip
	reportStopped := func() {
		if finalStopReported {
			return
		}
		finalStopReported = true
		if skipReporting {
			slog.Info("skipped playback stopped report (watched item replay)", "item", item.GetName(), "pos", pos)
			return
		}
		if err := client.ReportPlaybackStopped(item, secondsToTicks(pos)); err != nil {
			slog.Error("failed to report playback stopped", "err", err, "item", item.GetName())
		} else {
			slog.Info("reported playback stopped", "item", item.GetName(), "pos", pos)
		}
	}

	for mpv.scanner.Scan() {
		line := mpv.scanner.Text()
		if line == "" {
			continue
		}
		var msg message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			slog.Error("failed to unmarshal mpv msg", "line", line, "err", err)
			continue
		}
		logger := slog.With("msg", msg)

		switch msg.Event {
		case "property-change":
			switch msg.Name {
			case "time-pos":
				if msg.Data == nil {
					continue
				}
				if suppressProgress {
					continue
				}
				data, ok := msg.Data.(float64)
				if !ok {
					logger.Error("failed to parse time-pos data as float64")
					continue
				}
				pos = data

				if end := isInsideSkippableSegment(skippableSegments, pos); end != 0 {
					if err := mpv.seekTo(end); err != nil {
						logger.Error("failed to seek to end of skippable segment", "err", err)
					} else {
						logger.Info("seeked to end of skippable segment", "pos", end)
					}
				}

				// debounced progress reporting
				if time.Since(lastProgressUpdate) > 3*time.Second {
					lastProgressUpdate = time.Now()
					if skipReporting {
						logger.Debug("skipped playback progress report (watched item replay)", "item", item.GetName(), "pos", pos)
						continue
					}
					if err := client.ReportPlaybackProgress(item, secondsToTicks(pos)); err != nil {
						logger.Error("failed to report playback progress", "err", err)
						continue
					}
					logger.Info("reported progress", "item", item.GetName(), "pos", pos)
				}
			}

		case "client-message":
			if len(msg.Args) > 0 && msg.Args[0] == "jfsh-skip-segment" {
				if end := isInsideSkippableSegment(allSegments, pos); end != 0 {
					if err := mpv.seekTo(end); err != nil {
						logger.Error("failed to seek to end of segment (manual skip)", "err", err)
					} else {
						logger.Info("manual skip: seeked to end of segment", "pos", end)
					}
				} else {
					logger.Debug("manual skip: not inside any segment", "pos", pos)
				}
			}

		case "start-file":
			if msg.PlaylistID < 1 || msg.PlaylistID-1 >= len(playlistIDs) {
				logger.Error("start-file event for unknown playlist id", "playlist_id", msg.PlaylistID)
				return fmt.Errorf("start-file event for unknown playlist id: %d, did you load something manually?", msg.PlaylistID)
			}
			entryIndex := playlistIDs[msg.PlaylistID-1]
			if isLastToFirstWrap(currentOriginalIndex, entryIndex, lastOriginalIndex) {
				logger.Info("detected last-to-first wrap; stopping playback", "item", item.GetName())
				suppressProgress = true
				reportStopped()
				if err := mpv.quit(); err != nil {
					logger.Error("failed to quit mpv after last episode", "err", err)
				}
				continue
			}

			item = items[entryIndex]
			currentOriginalIndex = entryIndex
			finalStopReported = false
			skipReporting = shouldSkipReporting(item, session.SkipWatchedReporting)
			if skipReporting {
				logger.Info("watched item replay: playback will not be reported to the server", "item", item.GetName())
			}
			logger.Info("received", "index", entryIndex, "item", item.GetName())

			// reset position tracking for the new item: the first item resumes
			// at its saved position, subsequent playlist entries start at 0.
			// Without this, the start report would use the previous item's
			// position (or 0 instead of the resume position for the first).
			if entryIndex == index {
				pos = start
			} else {
				pos = 0
			}

			// report playback start
			if skipReporting {
				logger.Info("skipped playback start report (watched item replay)", "item", item.GetName(), "pos", pos)
			} else if err := client.ReportPlaybackStart(item, secondsToTicks(pos)); err != nil {
				logger.Error("failed to report playback progress", "err", err)
			} else {
				logger.Info("reported playback start", "item", item.GetName(), "pos", pos)
			}

			// get skippable segments (auto-skip, filtered by config)
			skippableSegments = make(map[float64]float64)
			logger.Debug("requesting skippable segments", "types", skippableSegmentTypes)
			segments, err := client.GetMediaSegments(item, skippableSegmentTypes)
			if err != nil {
				logger.Error("failed to get skippable segments", "err", err)
			}
			if len(segments) == 0 {
				logger.Info("no skippable segments found")
			}
			for start, end := range segments {
				startSeconds, endSeconds := ticksToSeconds(start), ticksToSeconds(end)
				skippableSegments[startSeconds] = endSeconds
				logger.Info("added skippable segment", "start", start, "end", end)
			}

			// get all segments (for manual skip)
			allSegments = make(map[float64]float64)
			allSegs, err := client.GetAllMediaSegments(item)
			if err != nil {
				logger.Error("failed to get all media segments", "err", err)
			}
			for start, end := range allSegs {
				startSeconds, endSeconds := ticksToSeconds(start), ticksToSeconds(end)
				allSegments[startSeconds] = endSeconds
			}
			if len(allSegments) > 0 {
				logger.Info("loaded all segments for manual skip", "count", len(allSegments))
			}

			// load external subtitles
			subtitles := jellyfin.GetExternalSubtitleStreams(item)
			for _, subtitle := range subtitles {
				subtitleURL := session.Host + subtitle.Path + "?api_key=" + session.Token
				if err := mpv.addSubtitle(subtitleURL, subtitle.Title, subtitle.Language); err != nil {
					logger.Error("failed to add subtitle", "err", err, "title", subtitle.Title, "language", subtitle.Language)
				} else {
					logger.Info("added subtitle", "title", subtitle.Title, "language", subtitle.Language)
				}
			}

		case "seek":
			logger.Info("received", "item", item.GetName())
			lastProgressUpdate = time.Time{}

		case "end-file":
			// report every finished item so Jellyfin can mark it watched (or
			// save its stop position); quit explicitly after the final item
			if currentOriginalIndex == lastOriginalIndex {
				logger.Info("end of playlist reached; stopping after final item", "item", item.GetName())
				suppressProgress = true
				reportStopped()
				if err := mpv.quit(); err != nil {
					logger.Error("failed to quit mpv after last episode", "err", err)
				}
			} else {
				logger.Info("received", "item", item.GetName())
				reportStopped()
			}
		case "shutdown":
			logger.Info("received", "item", item.GetName())
			reportStopped()
		default:
			logger.Debug("ignored")
		}
	}
	if err := mpv.scanner.Err(); err != nil {
		return fmt.Errorf("failed to read mpv output: %w", err)
	}
	return nil
}
