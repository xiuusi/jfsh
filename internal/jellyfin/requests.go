package jellyfin

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sj14/jellyfin-go/api"
)

// itemFields are the fields requested for items in list views.
// Genres is needed for genre tags in descriptions; MediaStreams for video info;
// the count fields are needed for correct season/episode display.
var itemFields = []api.ItemFields{api.ITEMFIELDS_MEDIA_STREAMS, api.ITEMFIELDS_GENRES, api.ITEMFIELDS_CHILD_COUNT, api.ITEMFIELDS_RECURSIVE_ITEM_COUNT}

// itemQueryResult normalizes a generated item query result and logs its
// outcome. Errors and responses are logged without their (potentially
// sensitive) contents.
func itemQueryResult(operation string, res *api.BaseItemDtoQueryResult, response *http.Response, err error) ([]Item, error) {
	if err != nil {
		attrs := []any{"operation", operation, "error_type", fmt.Sprintf("%T", err)}
		if response != nil {
			attrs = append(attrs, "status_code", response.StatusCode)
		}
		slog.Error("item query failed", attrs...)
		return nil, err
	}
	if res == nil {
		return []Item{}, nil
	}
	slog.Debug("item query completed", "operation", operation, "item_count", len(res.Items))
	if res.Items == nil {
		return []Item{}, nil
	}
	return res.Items, nil
}

func (c *Client) GetResume(userID string) ([]Item, error) {
	res, response, err := c.ItemsAPI.GetResumeItems(context.Background()).
		UserId(userID).
		IncludeItemTypes([]api.BaseItemKind{api.BASEITEMKIND_MOVIE, api.BASEITEMKIND_EPISODE, api.BASEITEMKIND_VIDEO}).
		Fields(itemFields).
		Execute()
	return itemQueryResult("resume", res, response, err)
}

func (c *Client) GetNextUp() ([]Item, error) {
	res, response, err := c.TvShowsAPI.GetNextUp(context.Background()).
		Fields(itemFields).
		EnableTotalRecordCount(false).
		DisableFirstEpisode(false).
		EnableResumable(false).
		EnableRewatching(false).
		Execute()
	return itemQueryResult("next_up", res, response, err)
}

func (c *Client) GetRecentlyAdded() ([]Item, error) {
	res, response, err := c.ItemsAPI.GetItems(context.Background()).
		Recursive(true).
		IncludeItemTypes([]api.BaseItemKind{api.BASEITEMKIND_MOVIE, api.BASEITEMKIND_SERIES, api.BASEITEMKIND_EPISODE, api.BASEITEMKIND_VIDEO}).
		Fields(itemFields).
		Limit(100).
		SortBy([]api.ItemSortBy{api.ITEMSORTBY_DATE_CREATED}).
		SortOrder([]api.SortOrder{api.SORTORDER_DESCENDING}).
		Execute()
	return itemQueryResult("recently_added", res, response, err)
}

func (c *Client) GetLibraries(userID string) ([]Item, error) {
	res, response, err := c.UserViewsAPI.GetUserViews(context.Background()).
		UserId(userID).
		Execute()
	return itemQueryResult("libraries", res, response, err)
}

func (c *Client) GetSeasons(seriesID, userID string) ([]Item, error) {
	res, response, err := c.TvShowsAPI.GetSeasons(context.Background(), seriesID).
		UserId(userID).
		Fields(itemFields).
		Execute()
	return itemQueryResult("seasons", res, response, err)
}

func (c *Client) GetEpisodes(seriesID, seasonID string) ([]Item, error) {
	req := c.TvShowsAPI.GetEpisodes(context.Background(), seriesID).
		Fields(itemFields)
	if seasonID != "" {
		req = req.SeasonId(seasonID)
	}
	res, response, err := req.Execute()
	return itemQueryResult("episodes", res, response, err)
}

func (c *Client) GetItemsByParent(parentID string) ([]Item, error) {
	res, response, err := c.ItemsAPI.GetItems(context.Background()).
		ParentId(parentID).
		Fields(itemFields).
		Execute()
	return itemQueryResult("items_by_parent", res, response, err)
}

func (c *Client) Search(query string, includeTypes []api.BaseItemKind, filters []api.ItemFilter) ([]Item, error) {
	if len(includeTypes) == 0 {
		includeTypes = []api.BaseItemKind{api.BASEITEMKIND_MOVIE, api.BASEITEMKIND_SERIES, api.BASEITEMKIND_EPISODE, api.BASEITEMKIND_VIDEO}
	}
	req := c.ItemsAPI.GetItems(context.Background()).
		Recursive(true).
		IncludeItemTypes(includeTypes).
		Fields(itemFields).
		Limit(100)
	if query != "" {
		req = req.SearchTerm(query)
	}
	if len(filters) > 0 {
		req = req.Filters(filters)
	}
	res, response, err := req.Execute()
	return itemQueryResult("search", res, response, err)
}

func (c *Client) ReportPlaybackStart(item Item, ticks int64) error {
	_, err := c.PlaystateAPI.ReportPlaybackStart(context.Background()).PlaybackStartInfo(api.PlaybackStartInfo{
		ItemId:        item.Id,
		PositionTicks: *api.NewNullableInt64(&ticks),
	}).Execute()
	return err
}

func (c *Client) ReportPlaybackStopped(item Item, ticks int64) error {
	_, err := c.PlaystateAPI.ReportPlaybackStopped(context.Background()).PlaybackStopInfo(api.PlaybackStopInfo{
		ItemId:        item.Id,
		PositionTicks: *api.NewNullableInt64(&ticks),
	}).Execute()
	return err
}

func (c *Client) ReportPlaybackProgress(item Item, ticks int64) error {
	_, err := c.PlaystateAPI.ReportPlaybackProgress(context.Background()).PlaybackProgressInfo(api.PlaybackProgressInfo{
		ItemId:        item.Id,
		PositionTicks: *api.NewNullableInt64(&ticks),
	}).Execute()
	return err
}

// GetMediaSegments returns a map of start ticks to end ticks of media segments
//
//   - item: the item to get media segments for
//   - types: array of media segment types to include. If empty, returns nil.
func (c *Client) GetMediaSegments(item Item, types []string) (map[int64]int64, error) {
	if len(types) == 0 {
		return nil, nil
	}
	// cast []string to []api.MediaSegmentType
	mediaSegmentTypes := make([]api.MediaSegmentType, len(types))
	for i, t := range types {
		mediaSegmentTypes[i] = api.MediaSegmentType(t)
	}
	res, _, err := c.MediaSegmentsAPI.GetItemSegments(context.Background(), item.GetId()).IncludeSegmentTypes(mediaSegmentTypes).Execute()
	if err != nil {
		return nil, err
	}
	segments := make(map[int64]int64, len(res.Items))
	for _, segment := range res.Items {
		segments[segment.GetStartTicks()] = segment.GetEndTicks()
	}
	return segments, nil
}

// GetAllMediaSegments returns a map of start ticks to end ticks of all media segments for the given item.
func (c *Client) GetAllMediaSegments(item Item) (map[int64]int64, error) {
	res, _, err := c.MediaSegmentsAPI.GetItemSegments(context.Background(), item.GetId()).Execute()
	if err != nil {
		return nil, err
	}
	segments := make(map[int64]int64, len(res.Items))
	for _, segment := range res.Items {
		segments[segment.GetStartTicks()] = segment.GetEndTicks()
	}
	return segments, nil
}

func (c *Client) MarkAsWatched(item Item) error {
	_, _, err := c.PlaystateAPI.MarkPlayedItem(context.Background(), item.GetId()).Execute()
	return err
}

func (c *Client) MarkAsUnwatched(item Item) error {
	_, _, err := c.PlaystateAPI.MarkUnplayedItem(context.Background(), item.GetId()).Execute()
	return err
}
