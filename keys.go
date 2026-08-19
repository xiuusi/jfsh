package main

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

// KeyMap defines keybindings. It satisfies to the help.KeyMap interface, which is used to render the menu.
type KeyMap struct {
	// Keybindings used when browsing the list.
	CursorUp          key.Binding
	CursorDown        key.Binding
	PageUp            key.Binding
	PageDown          key.Binding
	NextTab           key.Binding
	PrevTab           key.Binding
	GoToStart         key.Binding
	GoToEnd           key.Binding
	Search            key.Binding
	ClearSearch       key.Binding
	Filter            key.Binding
	ClearFilter       key.Binding
	Select            key.Binding
	Back              key.Binding
	ToggleWatched     key.Binding
	Refresh           key.Binding
	CycleSearchFilter key.Binding
	CycleSort         key.Binding
	Config            key.Binding

	// Keybindings used when searching.
	CancelWhileSearching key.Binding
	AcceptWhileSearching key.Binding

	// Keybindings used when filtering.
	CancelWhileFiltering key.Binding
	AcceptWhileFiltering key.Binding

	// Help toggle keybindings.
	ShowFullHelp  key.Binding
	CloseFullHelp key.Binding

	// The quit keybinding. This won't be caught when searching.
	Quit key.Binding

	// The quit-no-matter-what keybinding. This will be caught when searching.
	ForceQuit key.Binding
}

func defaultKeyMap() KeyMap {
	return KeyMap{
		// Browsing.
		CursorUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		CursorDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "b", "u"),
			key.WithHelp("pgup/b/u", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdn", "f", "d"),
			key.WithHelp("pgdn/f/d", "page down"),
		),
		PrevTab: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "prev tab"),
		),
		NextTab: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "next tab"),
		),
		GoToStart: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("g/home", "go to start"),
		),
		GoToEnd: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("G/end", "go to end"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		ClearSearch: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear"),
		),
		Filter: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "filter"),
		),
		ClearFilter: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter", "space"),
			key.WithHelp("enter", "select"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc", "backspace"),
			key.WithHelp("esc", "back"),
			key.WithDisabled(),
		),
		ToggleWatched: key.NewBinding(
			key.WithKeys("w"),
			key.WithHelp("w", "toggle watched"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		CycleSearchFilter: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "filter type"),
		),
		CycleSort: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "sort"),
		),
		Config: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "settings"),
		),

		// Searching.
		CancelWhileSearching: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		AcceptWhileSearching: key.NewBinding(
			key.WithKeys("enter", "tab", "shift+tab", "ctrl+k", "up", "ctrl+j", "down"),
			key.WithHelp("enter", "apply"),
		),

		// Filtering.
		CancelWhileFiltering: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		AcceptWhileFiltering: key.NewBinding(
			key.WithKeys("enter", "tab", "shift+tab", "ctrl+k", "up", "ctrl+j", "down"),
			key.WithHelp("enter", "apply"),
		),

		// Toggle help.
		ShowFullHelp: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		CloseFullHelp: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "close help"),
		),

		// Quitting.
		Quit: key.NewBinding(
			key.WithKeys("q"),
			key.WithHelp("q", "quit"),
		),
		ForceQuit: key.NewBinding(key.WithKeys("ctrl+c")),
	}
}

// FullHelp satisifies the help.KeyMap interface.
func (k KeyMap) FullHelp() [][]key.Binding {
	return append(
		[][]key.Binding{},
		[]key.Binding{
			k.CursorUp,
			k.CursorDown,
			k.PageUp,
			k.PageDown,
			k.GoToStart,
			k.GoToEnd,
		},
		[]key.Binding{
			k.NextTab,
			k.PrevTab,
			k.Refresh,
			k.Select,
			k.Search,
			k.ClearSearch,
			k.Filter,
			k.ClearFilter,
		},
		[]key.Binding{
			k.ToggleWatched,
			k.CycleSearchFilter,
			k.CycleSort,
			k.Config,
			k.Back,
			k.Quit,
			k.CloseFullHelp,
		})
}

// ShortHelp satisifies the help.KeyMap interface.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Back,
		k.ToggleWatched,
		k.CycleSearchFilter,
		k.CycleSort,
		k.Config,

		k.Search,
		k.ClearSearch,
		k.CancelWhileSearching,
		k.AcceptWhileSearching,

		k.Filter,
		k.ClearFilter,
		k.CancelWhileFiltering,
		k.AcceptWhileFiltering,

		k.ShowFullHelp,
		k.Quit,
	}
}

// updateKeys handles enabling and disabling of all keybinds based on UI state.
// Every binding is disabled first, then the ones relevant for the current
// state are re-enabled. This avoids the previous approach where each state
// duplicated the full list of bindings and easily forgot one (e.g. PageUp).
func (m *model) updateKeys() {
	set := func(enabled bool, bindings ...*key.Binding) {
		for _, b := range bindings {
			b.SetEnabled(enabled)
		}
	}

	// disable everything first
	set(false,
		&m.keyMap.CursorUp, &m.keyMap.CursorDown,
		&m.keyMap.PageUp, &m.keyMap.PageDown,
		&m.keyMap.NextTab, &m.keyMap.PrevTab,
		&m.keyMap.GoToStart, &m.keyMap.GoToEnd,
		&m.keyMap.Search, &m.keyMap.ClearSearch,
		&m.keyMap.Filter, &m.keyMap.ClearFilter,
		&m.keyMap.Select, &m.keyMap.Back,
		&m.keyMap.ToggleWatched, &m.keyMap.Refresh,
		&m.keyMap.CycleSearchFilter, &m.keyMap.CycleSort,
		&m.keyMap.Config,
		&m.keyMap.CancelWhileSearching, &m.keyMap.AcceptWhileSearching,
		&m.keyMap.CancelWhileFiltering, &m.keyMap.AcceptWhileFiltering,
		&m.keyMap.ShowFullHelp, &m.keyMap.CloseFullHelp,
		&m.keyMap.Quit, &m.keyMap.ForceQuit,
	)

	canSelect := len(m.items) > 0 && m.currentItem < len(m.items)
	canToggleWatched := canSelect && jellyfin.CanToggleWatched(m.items[m.currentItem])
	showHelp := !m.help.ShowAll

	// bindings shared by every "browsing" state (not focused, not playing)
	browse := func(includeTabs bool, includeSearch bool, includeFilter bool, includeCycleFilter bool) {
		set(true,
			&m.keyMap.CursorUp, &m.keyMap.CursorDown,
			&m.keyMap.PageUp, &m.keyMap.PageDown,
			&m.keyMap.GoToStart, &m.keyMap.GoToEnd,
			&m.keyMap.CycleSort,
			&m.keyMap.Refresh,
			&m.keyMap.Config,
			&m.keyMap.Quit, &m.keyMap.ForceQuit,
		)
		if includeTabs {
			set(true, &m.keyMap.NextTab, &m.keyMap.PrevTab)
		}
		if includeSearch {
			m.keyMap.Search.SetEnabled(true)
			if m.searchInput.Value() != "" {
				m.keyMap.ClearSearch.SetEnabled(true)
			}
		}
		if includeFilter {
			m.keyMap.Filter.SetEnabled(true)
			if m.filterActive {
				m.keyMap.ClearFilter.SetEnabled(true)
			}
		}
		if includeCycleFilter {
			m.keyMap.CycleSearchFilter.SetEnabled(true)
		}
		if canSelect {
			m.keyMap.Select.SetEnabled(true)
		}
		if canToggleWatched {
			m.keyMap.ToggleWatched.SetEnabled(true)
		}
		if showHelp {
			m.keyMap.ShowFullHelp.SetEnabled(true)
		} else {
			m.keyMap.CloseFullHelp.SetEnabled(true)
		}
	}

	switch {
	case m.settingsActive:
		// the settings screen handles its own keys (enter/esc/tab); only the
		// force quit stays active
		set(true, &m.keyMap.ForceQuit)

	case m.filterInput.Focused():
		// only cancel/accept + force quit work while typing a filter
		set(true,
			&m.keyMap.CancelWhileFiltering,
			&m.keyMap.AcceptWhileFiltering,
			&m.keyMap.ForceQuit,
		)

	case m.playing != nil:
		// while playing, the only thing that should work is Ctrl+C: it stops
		// playback and then quits the program
		set(true, &m.keyMap.ForceQuit)

	case m.currentSeries != nil:
		// browsing inside a series/season/folder: no tabs or search
		browse(false, false, true, false)
		m.keyMap.Back.SetEnabled(true)

	case m.currentTab != Search:
		browse(true, false, true, false)

	case m.searchInput.Focused():
		// typing a search query
		set(true,
			&m.keyMap.CancelWhileSearching,
			&m.keyMap.AcceptWhileSearching,
			&m.keyMap.ForceQuit,
		)

	default:
		// search tab, not focused
		browse(true, true, false, true)
	}
}
