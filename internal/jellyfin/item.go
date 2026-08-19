package jellyfin

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/sj14/jellyfin-go/api"
)

// Helpers to try to contain BaseItemDto implementation from leaking out of the package without casting it to something else
// NOTE: just cast it to something else?

// Item is a type alias just because it looks nicer
type Item = api.BaseItemDto

func getItemRuntime(ticks int64) string {
	minutes := ticks / 600_000_000
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	hours := minutes / 60
	minutes -= hours * 60
	return fmt.Sprintf("%dh%dm", hours, minutes)
}

type VideoInfo struct {
	Width      int32
	Height     int32
	VideoRange string
	Codec      string
	BitDepth   int32
	FrameRate  float32
}

func GetVideoInfo(item Item) VideoInfo {
	info := VideoInfo{}
	streams := item.GetMediaStreams()
	for _, stream := range streams {
		if stream.GetType() == api.MEDIASTREAMTYPE_VIDEO {
			info.Width = stream.GetWidth()
			info.Height = stream.GetHeight()
			info.Codec = stream.GetCodec()
			info.BitDepth = stream.GetBitDepth()
			if stream.HasAverageFrameRate() {
				info.FrameRate = stream.GetAverageFrameRate()
			} else if stream.HasRealFrameRate() {
				info.FrameRate = stream.GetRealFrameRate()
			}
			if vrt := stream.GetVideoRangeType(); vrt != "" {
				info.VideoRange = string(vrt)
			}
			break
		}
	}
	return info
}

func GetVideoResolution(item Item) string {
	info := GetVideoInfo(item)
	if info.Width > 0 && info.Height > 0 {
		return fmt.Sprintf("%dx%d", info.Width, info.Height)
	}
	return ""
}

func GetVideoCodec(item Item) string {
	info := GetVideoInfo(item)
	if info.Codec != "" {
		return strings.ToUpper(info.Codec)
	}
	return ""
}

func GetVideoHDR(item Item) string {
	info := GetVideoInfo(item)
	if info.VideoRange == "" || info.VideoRange == "SDR" || info.VideoRange == "Unknown" {
		return ""
	}
	if info.VideoRange == "DOVI" && info.Codec != "" {
		return fmt.Sprintf("DOVI (%s)", strings.ToUpper(info.Codec))
	}
	return info.VideoRange
}

func GetResumePosition(item Item) (ticks int64) {
	if data, ok := item.GetUserDataOk(); ok {
		ticks = data.GetPlaybackPositionTicks()
	}
	return
}

// GetStreamingURL builds the mpv stream URL for an item. The API token is
// included as a query parameter because mpv can't send an Authorization header
// (the same approach is used for external subtitle URLs).
func GetStreamingURL(host, token string, item Item) (string, error) {
	host, err := normalizeHost(host)
	if err != nil {
		return "", err
	}
	id := item.GetId()
	if id == "" {
		return "", fmt.Errorf("item id is empty")
	}
	q := url.Values{}
	q.Set("static", "true")
	q.Set("api_key", token)
	return fmt.Sprintf("%s/videos/%s/stream?%s", host, id, q.Encode()), nil
}

func GetMediaTitle(item Item) string {
	title := item.GetPath()
	switch item.GetType() {
	case api.BASEITEMKIND_MOVIE:
		title = fmt.Sprintf("%s (%d)", item.GetName(), item.GetProductionYear())
	case api.BASEITEMKIND_EPISODE:
		title = fmt.Sprintf("%s - S%d:E%d - %s (%d)", item.GetSeriesName(), item.GetParentIndexNumber(), item.GetIndexNumber(), item.GetName(), item.GetProductionYear())
	}
	return title
}

func GetItemTitle(item Item) string {
	str := &strings.Builder{}
	switch item.GetType() {
	case api.BASEITEMKIND_MOVIE:
		name := item.GetName()
		year := item.GetProductionYear()
		if year > 0 {
			fmt.Fprintf(str, "%s (%d)", name, year)
		} else {
			fmt.Fprintf(str, "%s", name)
		}
		if data, ok := item.GetUserDataOk(); ok && data.GetPlayedPercentage() > 0 {
			fmt.Fprintf(str, " [%.f%%]", data.GetPlayedPercentage())
		}
	case api.BASEITEMKIND_EPISODE:
		fmt.Fprintf(str, "%s S%.2dE%.2d (%d)", item.GetSeriesName(), item.GetParentIndexNumber(), item.GetIndexNumber(), item.GetProductionYear())
		if data, ok := item.GetUserDataOk(); ok && data.GetPlayedPercentage() > 0 {
			fmt.Fprintf(str, " [%.f%%]", data.GetPlayedPercentage())
		}
	case api.BASEITEMKIND_SERIES:
		name := item.GetName()
		year := item.GetProductionYear()
		if year > 0 {
			fmt.Fprintf(str, "%s (%d)", name, year)
		} else {
			fmt.Fprintf(str, "%s", name)
		}
		if data, ok := item.GetUserDataOk(); ok {
			fmt.Fprintf(str, " [%d]", data.GetUnplayedItemCount())
		}
	case api.BASEITEMKIND_VIDEO:
		fmt.Fprintf(str, "%s (%d)", item.GetName(), item.GetProductionYear())
	case api.BASEITEMKIND_SEASON:
		fmt.Fprintf(str, "%s", item.GetName())
	case api.BASEITEMKIND_USER_VIEW, api.BASEITEMKIND_COLLECTION_FOLDER, api.BASEITEMKIND_AGGREGATE_FOLDER, api.BASEITEMKIND_FOLDER:
		fmt.Fprintf(str, "%s", item.GetName())
		if data, ok := item.GetUserDataOk(); ok {
			unplayed := data.GetUnplayedItemCount()
			if unplayed > 0 {
				fmt.Fprintf(str, " [%d]", unplayed)
			}
		}
	}
	return str.String()
}

func GetItemDescription(item Item) string {
	str := &strings.Builder{}
	appendVideoInfo := func() {
		res := GetVideoResolution(item)
		codec := GetVideoCodec(item)
		hdr := GetVideoHDR(item)
		info := GetVideoInfo(item)

		parts := []string{}
		if res != "" {
			parts = append(parts, res)
		}
		if codec != "" {
			parts = append(parts, codec)
		}
		if hdr != "" {
			parts = append(parts, hdr)
		} else if info.BitDepth > 0 {
			parts = append(parts, fmt.Sprintf("%d-bit", info.BitDepth))
		}
		if len(parts) > 0 {
			fmt.Fprintf(str, " | %s", strings.Join(parts, " "))
		}
	}
	appendGenres := func() {
		genres := item.GetGenres()
		if len(genres) > 0 {
			n := min(3, len(genres))
			fmt.Fprintf(str, " | %s", strings.Join(genres[:n], ", "))
		}
	}
	switch item.GetType() {
	case api.BASEITEMKIND_MOVIE:
		rating := item.GetCommunityRating()
		runtime := getItemRuntime(item.GetRunTimeTicks())
		if rating > 0 {
			fmt.Fprintf(str, "Movie | Rating: %.1f | %s", rating, runtime)
		} else {
			fmt.Fprintf(str, "Movie | %s", runtime)
		}
		appendVideoInfo()
		appendGenres()
	case api.BASEITEMKIND_SERIES:
		childCount := item.GetChildCount()
		epCount := item.GetRecursiveItemCount()
		if epCount > 0 {
			fmt.Fprintf(str, "%d Seasons | %d Episodes", childCount, epCount)
		} else {
			fmt.Fprintf(str, "%d Seasons", childCount)
		}
		if status := item.GetStatus(); status != "" {
			fmt.Fprintf(str, " | %s", status)
		}
		appendGenres()
	case api.BASEITEMKIND_SEASON:
		childCount := item.GetChildCount()
		if childCount > 0 {
			fmt.Fprintf(str, "%d Episodes", childCount)
		}
	case api.BASEITEMKIND_EPISODE:
		fmt.Fprintf(str, "%s", item.GetName())
		appendVideoInfo()
	case api.BASEITEMKIND_VIDEO:
		rating := item.GetCommunityRating()
		runtime := getItemRuntime(item.GetRunTimeTicks())
		if rating > 0 {
			fmt.Fprintf(str, "Video | Rating: %.1f | %s", rating, runtime)
		} else {
			fmt.Fprintf(str, "Video | %s", runtime)
		}
		appendVideoInfo()
		appendGenres()
	case api.BASEITEMKIND_USER_VIEW, api.BASEITEMKIND_COLLECTION_FOLDER, api.BASEITEMKIND_AGGREGATE_FOLDER, api.BASEITEMKIND_FOLDER:
		fmt.Fprintf(str, "Library")
	}
	return str.String()
}

func IsMovie(item Item) bool {
	return item.GetType() == api.BASEITEMKIND_MOVIE
}

func IsSeries(item Item) bool {
	return item.GetType() == api.BASEITEMKIND_SERIES
}

func IsEpisode(item Item) bool {
	return item.GetType() == api.BASEITEMKIND_EPISODE
}

func IsVideo(item Item) bool {
	return item.GetType() == api.BASEITEMKIND_VIDEO
}

func IsSeason(item Item) bool {
	return item.GetType() == api.BASEITEMKIND_SEASON
}

func IsFolder(item Item) bool {
	kind := item.GetType()
	return kind == api.BASEITEMKIND_FOLDER ||
		kind == api.BASEITEMKIND_USER_VIEW ||
		kind == api.BASEITEMKIND_COLLECTION_FOLDER ||
		kind == api.BASEITEMKIND_AGGREGATE_FOLDER ||
		kind == api.BASEITEMKIND_SEASON
}

func CanToggleWatched(item Item) bool {
	return IsMovie(item) || IsEpisode(item) || IsVideo(item)
}

func Watched(item Item) bool {
	if data, ok := item.GetUserDataOk(); ok {
		return data.GetPlayed()
	}
	return false
}

// ExternalSubtitleStream represents an external subtitle stream
type ExternalSubtitleStream struct {
	Language string
	Title    string
	Path     string
}

// GetExternalSubtitleStreams returns all external subtitle streams for an item
func GetExternalSubtitleStreams(item Item) []ExternalSubtitleStream {
	var subtitles []ExternalSubtitleStream
	streams := item.GetMediaStreams()
	for _, stream := range streams {
		if stream.GetType() == api.MEDIASTREAMTYPE_SUBTITLE && stream.GetIsExternal() {
			index := stream.GetIndex()
			subtitle := ExternalSubtitleStream{}
			if lang, ok := stream.GetLanguageOk(); ok && lang != nil {
				subtitle.Language = *lang
			}
			if title, ok := stream.GetDisplayTitleOk(); ok && title != nil {
				subtitle.Title = *title
			} else {
				subtitle.Title = fmt.Sprintf("External %d", index)
			}
			subtitle.Path = fmt.Sprintf("/Videos/%s/%s/Subtitles/%d/0/Stream.srt", item.GetId(), item.GetId(), index)
			subtitles = append(subtitles, subtitle)
		}
	}
	return subtitles
}
