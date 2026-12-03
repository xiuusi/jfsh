package main

import (
	"errors"
	"log/slog"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sj14/jellyfin-go/api"
	"github.com/xiuusi/jfsh/internal/config"
	"github.com/xiuusi/jfsh/internal/jellyfin"
	"github.com/xiuusi/jfsh/internal/mpv"
)

type playbackStopped struct {
	err error
}

func (m *model) searchFilterToItemTypes() []api.BaseItemKind {
	switch m.searchFilter {
	case searchFilterMovie:
		return []api.BaseItemKind{api.BASEITEMKIND_MOVIE}
	case searchFilterSeries:
		return []api.BaseItemKind{api.BASEITEMKIND_SERIES}
	case searchFilterEpisode:
		return []api.BaseItemKind{api.BASEITEMKIND_EPISODE}
	default:
		return nil
	}
}

// searchFilterToServerFilters returns the Jellyfin server-side filters for the
// current search filter (watched/unwatched). Item type filters are handled by
// searchFilterToItemTypes.
func (m *model) searchFilterToServerFilters() []api.ItemFilter {
	switch m.searchFilter {
	case searchFilterWatched:
		return []api.ItemFilter{api.ITEMFILTER_IS_PLAYED}
	case searchFilterUnwatched:
		return []api.ItemFilter{api.ITEMFILTER_IS_UNPLAYED}
	default:
		return nil
	}
}

func (m *model) playItem() tea.Cmd {
	m.stopPlayback = make(chan struct{})
	session := m.session
	item := m.items[m.currentItem]
	idx := m.currentItem

	if m.currentSeries != nil && jellyfin.IsSeason(*m.currentSeries) {
		// browsing a season: play the whole episode list starting at the
		// selected episode. The list is copied so the asynchronous playback
		// goroutine isn't affected by later model mutations. Playback is
		// always reported for season playlists.
		items := make([]jellyfin.Item, len(m.items))
		copy(items, m.items)
		return func() tea.Msg {
			if err := mpv.Play(session, items, idx, m.stopPlayback); err != nil {
				return playbackStopped{err}
			}
			return playbackStopped{nil}
		}
	}

	// any other view (resume, search, next up, ...): play only the selected item.
	// Movies and episodes already marked as watched are played without
	// reporting playback records when skip_watched_reporting is enabled (the
	// default).
	return func() tea.Msg {
		if err := mpv.Play(session, []jellyfin.Item{item}, 0, m.stopPlayback); err != nil {
			return playbackStopped{err}
		}
		return playbackStopped{nil}
	}
}

type toggleWatchedResult struct {
	err error
}

func (m *model) toggleWatchedStatus() tea.Cmd {
	m.loading = true
	client := m.session.Client
	item := m.items[m.currentItem]
	if jellyfin.Watched(item) {
		return func() tea.Msg {
			if err := client.MarkAsUnwatched(item); err != nil {
				return toggleWatchedResult{err}
			}
			return toggleWatchedResult{nil}
		}
	} else {
		return func() tea.Msg {
			if err := client.MarkAsWatched(item); err != nil {
				return toggleWatchedResult{err}
			}
			return toggleWatchedResult{nil}
		}
	}
}

// Settings screen.

type configApplied struct {
	session *config.Session
	err     error
}

func (m *model) enterSettings() {
	s := m.session.Settings()
	m.settingsInputs[settingsHostInput].SetValue(s.Host)
	m.settingsInputs[settingsUsernameInput].SetValue(s.Username)
	m.settingsInputs[settingsPasswordInput].SetValue(s.Password)
	m.settingsInputs[settingsDeviceInput].SetValue(s.Device)
	m.settingsInputs[settingsSegmentsInput].SetValue(strings.Join(s.SkipSegments, ", "))
	m.settingsSaved = []string{
		s.Host,
		s.Username,
		s.Password,
		s.Device,
		strings.Join(s.SkipSegments, ", "),
	}
	for i := range m.settingsInputs {
		m.settingsInputs[i].Blur()
	}
	m.settingsCurrent = 0
	m.settingsInputs[0].Focus()
	m.settingsActive = true
	m.settingsErr = nil
	m.searchInput.Blur()
	m.filterInput.Blur()
	m.updateKeys()
}

func (m *model) exitSettings() {
	m.settingsActive = false
	for i := range m.settingsInputs {
		m.settingsInputs[i].Blur()
	}
	m.updateKeys()
}

// cancelSettings restores the inputs to the values shown when the settings
// screen was opened and returns to browsing without persisting anything.
func (m *model) cancelSettings() {
	for i, v := range m.settingsSaved {
		m.settingsInputs[i].SetValue(v)
		m.settingsInputs[i].Err = nil
	}
	m.settingsErr = nil
	m.exitSettings()
}

func (m *model) refocusSettings() {
	for i := range m.settingsInputs {
		m.settingsInputs[i].Blur()
	}
	m.settingsInputs[m.settingsCurrent].Focus()
}

// submitSettings validates the form and, when valid, persists the settings and
// re-initializes the jellyfin client asynchronously.
func (m *model) submitSettings() tea.Cmd {
	if err := m.settingsInputs[settingsHostInput].Err; err != nil {
		m.settingsCurrent = settingsHostInput
		m.refocusSettings()
		return nil
	}
	if m.settingsInputs[settingsHostInput].Value() == "" {
		m.settingsInputs[settingsHostInput].Err = errors.New("host must not be empty")
		m.settingsCurrent = settingsHostInput
		m.refocusSettings()
		return nil
	}
	if m.settingsInputs[settingsUsernameInput].Value() == "" {
		m.settingsInputs[settingsUsernameInput].Err = errors.New("username must not be empty")
		m.settingsCurrent = settingsUsernameInput
		m.refocusSettings()
		return nil
	}
	if err := m.settingsInputs[settingsSegmentsInput].Err; err != nil {
		m.settingsCurrent = settingsSegmentsInput
		m.refocusSettings()
		return nil
	}

	s := config.Settings{
		Host:         m.settingsInputs[settingsHostInput].Value(),
		Username:     m.settingsInputs[settingsUsernameInput].Value(),
		Password:     m.settingsInputs[settingsPasswordInput].Value(),
		Device:       m.settingsInputs[settingsDeviceInput].Value(),
		SkipSegments: mustParseSkipSegments(m.settingsInputs[settingsSegmentsInput].Value()),
	}
	m.settingsErr = nil
	m.loading = true
	return func() tea.Msg {
		session, err := config.Apply(m.session, s)
		return configApplied{session, err}
	}
}

// mustParseSkipSegments parses the segments input; the value is validated by
// the input's Validate function, so a parse error here cannot happen.
func mustParseSkipSegments(input string) []string {
	segments, err := config.ParseSkipSegments(input)
	if err != nil {
		slog.Error("unexpected invalid skip_segments input", "err", err)
		return nil
	}
	return segments
}

type fetchItemsResult struct {
	seq   int
	items []jellyfin.Item
	err   error
}

// fetchItemsData performs the actual API call for the given (already captured)
// model state. It is called from a tea.Cmd goroutine, so it must not touch the
// model directly.
func fetchItemsData(session *config.Session, currentSeries *jellyfin.Item, currentTab tab, query string, includeTypes []api.BaseItemKind, filters []api.ItemFilter) ([]jellyfin.Item, error) {
	if currentSeries != nil {
		if jellyfin.IsSeries(*currentSeries) {
			return session.Client.GetSeasons(currentSeries.GetId(), session.UserID)
		}
		if jellyfin.IsSeason(*currentSeries) {
			return session.Client.GetEpisodes(currentSeries.GetSeriesId(), currentSeries.GetId())
		}
		if jellyfin.IsFolder(*currentSeries) {
			return session.Client.GetItemsByParent(currentSeries.GetId())
		}
	}
	switch currentTab {
	case Resume:
		return session.Client.GetResume(session.UserID)
	case NextUp:
		return session.Client.GetNextUp()
	case RecentlyAdded:
		return session.Client.GetRecentlyAdded()
	case Libraries:
		return session.Client.GetLibraries(session.UserID)
	case Search:
		// without a query or a watched-status filter there is nothing to
		// search for; with a filter, list the matching items directly
		if query == "" && len(filters) == 0 {
			return nil, nil
		}
		return session.Client.Search(query, includeTypes, filters)
	default:
		slog.Error("unknown tab", "tab", currentTab)
		return nil, nil
	}
}

func (m *model) fetchItems() tea.Cmd {
	m.loading = true
	m.fetchSeq++
	seq := m.fetchSeq
	// capture all state read by the goroutine here to avoid data races with
	// later updates
	session := m.session
	currentSeries := m.currentSeries
	currentTab := m.currentTab
	query := m.searchInput.Value()
	includeTypes := m.searchFilterToItemTypes()
	filters := m.searchFilterToServerFilters()
	return func() tea.Msg {
		items, err := fetchItemsData(session, currentSeries, currentTab, query, includeTypes, filters)
		return fetchItemsResult{seq, items, err}
	}
}

func (m *model) applyFilter() {
	if !m.filterActive || m.filterInput.Value() == "" {
		m.items = make([]jellyfin.Item, len(m.allItems))
		copy(m.items, m.allItems)
	} else {
		filterText := strings.ToLower(m.filterInput.Value())
		var filtered []jellyfin.Item

		for _, item := range m.allItems {
			title := strings.ToLower(jellyfin.GetItemTitle(item))
			desc := strings.ToLower(jellyfin.GetItemDescription(item))

			if strings.Contains(title, filterText) || strings.Contains(desc, filterText) {
				filtered = append(filtered, item)
			}
		}

		m.items = filtered
	}

	m.sortItems()

	if m.currentItem >= len(m.items) {
		m.currentItem = 0
	}
}

func (m *model) sortItems() {
	switch m.sortMode {
	case sortName:
		slices.SortFunc(m.items, func(a, b jellyfin.Item) int {
			return strings.Compare(strings.ToLower(a.GetName()), strings.ToLower(b.GetName()))
		})
	case sortDate:
		slices.SortFunc(m.items, func(a, b jellyfin.Item) int {
			aDate := a.GetPremiereDate()
			if aDate.IsZero() {
				aDate = a.GetDateCreated()
			}
			bDate := b.GetPremiereDate()
			if bDate.IsZero() {
				bDate = b.GetDateCreated()
			}
			if aDate.Before(bDate) {
				return 1
			}
			if aDate.After(bDate) {
				return -1
			}
			return 0
		})
	case sortRating:
		slices.SortFunc(m.items, func(a, b jellyfin.Item) int {
			aRating := a.GetCommunityRating()
			bRating := b.GetCommunityRating()
			if aRating < bRating {
				return 1
			}
			if aRating > bRating {
				return -1
			}
			return 0
		})
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case error:
		// defensive: a raw error should never leave the UI in a broken state.
		// In particular, if playback initialization failed, return to the list
		// instead of getting stuck on the "Playing" screen.
		m.err = msg
		if m.playing != nil {
			m.playing = nil
			m.stopPlayback = nil
			m.updateKeys()
		}
		return m, nil

	case playbackStopped:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
		}
		m.playing = nil
		m.stopPlayback = nil
		m.updateKeys()
		if m.quitAfterPlayback {
			m.quitAfterPlayback = false
			return m, tea.Quit
		}
		return m, m.fetchItems()

	case toggleWatchedResult:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
		}
		return m, m.fetchItems()

	case configApplied:
		m.loading = false
		if msg.err != nil {
			// keep the settings screen open so the user can correct the values
			m.settingsErr = msg.err
			return m, nil
		}
		m.session = msg.session
		m.currentSeries = nil
		m.navStack = nil
		m.currentItem = 0
		m.exitSettings()
		return m, m.fetchItems()

	case fetchItemsResult:
		// ignore stale responses from earlier fetches
		if msg.seq != m.fetchSeq {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
		}
		m.allItems = msg.items
		// keep the active filter across refreshes
		m.applyFilter()
		m.updateKeys()
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		if key.Matches(msg, m.keyMap.ForceQuit) {
			if m.playing != nil && m.stopPlayback != nil {
				// stop playback first; the program quits once mpv has exited
				close(m.stopPlayback)
				m.stopPlayback = nil
				m.quitAfterPlayback = true
				return m, nil
			}
			return m, tea.Quit
		}

		if m.settingsActive {
			switch msg.Type {
			case tea.KeyEsc:
				m.cancelSettings()
				return m, nil
			case tea.KeyEnter:
				if m.settingsCurrent == len(m.settingsInputs)-1 {
					return m, m.submitSettings()
				}
				m.settingsCurrent = (m.settingsCurrent + 1) % len(m.settingsInputs)
				m.refocusSettings()
				return m, nil
			case tea.KeyShiftTab, tea.KeyCtrlP, tea.KeyUp:
				m.settingsCurrent--
				if m.settingsCurrent < 0 {
					m.settingsCurrent = len(m.settingsInputs) - 1
				}
				m.refocusSettings()
				return m, nil
			case tea.KeyTab, tea.KeyCtrlN, tea.KeyDown:
				m.settingsCurrent = (m.settingsCurrent + 1) % len(m.settingsInputs)
				m.refocusSettings()
				return m, nil
			}
			var cmd tea.Cmd
			m.settingsInputs[m.settingsCurrent], cmd = m.settingsInputs[m.settingsCurrent].Update(msg)
			return m, cmd
		}

		if m.searchInput.Focused() {
			switch {
			case key.Matches(msg, m.keyMap.CancelWhileSearching):
				m.searchInput.Blur()
				m.updateKeys()
				return m, nil
			case key.Matches(msg, m.keyMap.AcceptWhileSearching):
				m.searchInput.Blur()
				m.updateKeys()
				return m, m.fetchItems()
			}
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			return m, cmd
		}

		if m.filterInput.Focused() {
			switch {
			case key.Matches(msg, m.keyMap.CancelWhileFiltering):
				m.filterInput.Blur()
				m.filterInput.SetValue("")
				m.filterActive = false
				m.applyFilter()
				m.updateKeys()
				return m, nil
			case key.Matches(msg, m.keyMap.AcceptWhileFiltering):
				m.filterInput.Blur()
				m.updateKeys()
				return m, nil
			}
			var cmd tea.Cmd
			m.filterInput, cmd = m.filterInput.Update(msg)
			m.applyFilter()
			return m, cmd
		}

		switch {
		case key.Matches(msg, m.keyMap.CursorUp):
			if m.currentItem > 0 {
				m.currentItem--
			}
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.CursorDown):
			if m.currentItem < len(m.items)-1 {
				m.currentItem++
			}
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.PageUp):
			jump := m.height / 5
			m.currentItem = max(0, m.currentItem-jump)
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.PageDown):
			jump := m.height / 5
			m.currentItem = min(len(m.items)-1, m.currentItem+jump)
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.GoToEnd):
			m.currentItem = len(m.items) - 1
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.GoToStart):
			m.currentItem = 0
			m.updateKeys()
			return m, nil

		case key.Matches(msg, m.keyMap.NextTab):
			if m.currentTab < Search {
				m.currentTab++
			} else {
				m.currentTab = 0
			}
			m.currentItem = 0
			m.updateKeys()
			return m, m.fetchItems()
		case key.Matches(msg, m.keyMap.PrevTab):
			if m.currentTab > 0 {
				m.currentTab--
			} else {
				m.currentTab = Search
			}
			m.currentItem = 0
			m.updateKeys()
			return m, m.fetchItems()

		case key.Matches(msg, m.keyMap.Search):
			m.searchInput.Focus()
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.ClearSearch):
			m.searchInput.SetValue("")
			m.updateKeys()
			return m, m.fetchItems()

		case key.Matches(msg, m.keyMap.Filter):
			m.filterActive = true
			m.filterInput.Focus()
			m.updateKeys()
			return m, nil
		case key.Matches(msg, m.keyMap.ClearFilter):
			m.filterInput.SetValue("")
			m.filterActive = false
			m.applyFilter()
			m.updateKeys()
			return m, nil

		case key.Matches(msg, m.keyMap.Config):
			m.enterSettings()
			return m, nil

		case key.Matches(msg, m.keyMap.Select):
			item := m.items[m.currentItem]
			if jellyfin.IsSeries(item) || jellyfin.IsSeason(item) || jellyfin.IsFolder(item) {
				m.navStack = append(m.navStack, item)
				// point at the stack copy so Back navigation and the current
				// view always refer to the same value
				m.currentSeries = &m.navStack[len(m.navStack)-1]
				m.updateKeys()
				return m, m.fetchItems()
			}
			m.playing = &item
			m.updateKeys()
			return m, m.playItem()

		case key.Matches(msg, m.keyMap.Back):
			if len(m.navStack) > 0 {
				m.navStack = m.navStack[:len(m.navStack)-1]
				if len(m.navStack) > 0 {
					m.currentSeries = &m.navStack[len(m.navStack)-1]
				} else {
					m.currentSeries = nil
				}
			} else {
				m.currentSeries = nil
			}
			m.updateKeys()
			return m, m.fetchItems()

		case key.Matches(msg, m.keyMap.ShowFullHelp):
			m.help.ShowAll = !m.help.ShowAll
			m.updateKeys()
			return m, nil

		case key.Matches(msg, m.keyMap.CloseFullHelp):
			m.help.ShowAll = !m.help.ShowAll
			m.updateKeys()
			return m, nil

		case key.Matches(msg, m.keyMap.ToggleWatched):
			if m.loading {
				return m, nil
			}
			return m, m.toggleWatchedStatus()

		case key.Matches(msg, m.keyMap.Refresh):
			if m.loading {
				return m, nil
			}
			return m, m.fetchItems()

		case key.Matches(msg, m.keyMap.CycleSearchFilter):
			m.searchFilter = m.searchFilter.next()
			m.currentItem = 0
			m.updateKeys()
			return m, m.fetchItems()

		case key.Matches(msg, m.keyMap.CycleSort):
			m.sortMode = m.sortMode.next()
			m.currentItem = 0
			m.applyFilter()
			m.updateKeys()
			return m, nil

		case key.Matches(msg, m.keyMap.Quit):
			return m, tea.Quit
		default:
			return m, nil
		}
	default:
		return m, nil
	}
}
