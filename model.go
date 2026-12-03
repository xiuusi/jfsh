package main

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/xiuusi/jfsh/internal/config"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

type tab int

const (
	Resume tab = iota
	NextUp
	RecentlyAdded
	Libraries
	Search
	ResumeTabName        = "Resume"
	NextUpTabName        = "Next Up"
	RecentlyAddedTabName = "Recently Added"
	LibrariesTabName     = "Libraries"
	SearchTabName        = "Search"
)

type searchFilter int

const (
	searchFilterAll searchFilter = iota
	searchFilterMovie
	searchFilterSeries
	searchFilterEpisode
	searchFilterWatched
	searchFilterUnwatched
)

func (f searchFilter) String() string {
	switch f {
	case searchFilterAll:
		return "All"
	case searchFilterMovie:
		return "Movie"
	case searchFilterSeries:
		return "Series"
	case searchFilterEpisode:
		return "Episode"
	case searchFilterWatched:
		return "Watched"
	case searchFilterUnwatched:
		return "Unwatched"
	default:
		return "All"
	}
}

func (f searchFilter) next() searchFilter {
	return (f + 1) % (searchFilterUnwatched + 1)
}

type sortMode int

const (
	sortDefault sortMode = iota
	sortName
	sortDate
	sortRating
)

func (s sortMode) String() string {
	switch s {
	case sortDefault:
		return "Default"
	case sortName:
		return "Name"
	case sortDate:
		return "Date"
	case sortRating:
		return "Rating"
	default:
		return "Default"
	}
}

func (s sortMode) next() sortMode {
	return (s + 1) % (sortRating + 1)
}

// settings form fields
const (
	settingsHostInput = iota
	settingsUsernameInput
	settingsPasswordInput
	settingsDeviceInput
	settingsSegmentsInput
	settingsInputCount
)

type model struct {
	keyMap KeyMap
	help   help.Model

	width  int
	height int

	session *config.Session

	currentTab   tab
	searchInput  textinput.Model
	searchFilter searchFilter
	sortMode     sortMode

	items       []jellyfin.Item
	allItems    []jellyfin.Item
	currentItem int

	filterActive bool
	filterInput  textinput.Model

	currentSeries *jellyfin.Item

	navStack []jellyfin.Item

	playing *jellyfin.Item

	// settings screen state
	settingsActive  bool
	settingsInputs  []textinput.Model
	settingsCurrent int
	settingsSaved   []string // input values when the settings screen was opened
	settingsErr     error

	// stopPlayback, when non-nil, is closed to ask the running mpv playback to
	// quit (used when the user presses Ctrl+C while playing).
	stopPlayback chan struct{}
	// quitAfterPlayback is set when the user pressed Ctrl+C while playing; once
	// playback has stopped, the program quits instead of returning to the list.
	quitAfterPlayback bool

	err     error
	spinner spinner.Model
	loading bool

	// fetchSeq is incremented on every fetch; responses with an older sequence
	// number are discarded so a stale response can't overwrite newer data.
	fetchSeq int
}

func initialModel(session *config.Session) model {
	searchInput := textinput.New()
	searchInput.Prompt = "Search: "
	searchInput.Width = 40

	filterInput := textinput.New()
	filterInput.Prompt = "Filter: "
	filterInput.Width = 40

	settingsInputs := make([]textinput.Model, settingsInputCount)
	settingsInputs[settingsHostInput] = textinput.New()
	settingsInputs[settingsHostInput].Prompt = ""
	settingsInputs[settingsHostInput].Validate = config.ValidateHost
	settingsInputs[settingsUsernameInput] = textinput.New()
	settingsInputs[settingsUsernameInput].Prompt = ""
	settingsInputs[settingsPasswordInput] = textinput.New()
	settingsInputs[settingsPasswordInput].Prompt = ""
	settingsInputs[settingsPasswordInput].EchoMode = textinput.EchoPassword
	settingsInputs[settingsDeviceInput] = textinput.New()
	settingsInputs[settingsDeviceInput].Prompt = ""
	settingsInputs[settingsSegmentsInput] = textinput.New()
	settingsInputs[settingsSegmentsInput].Prompt = ""
	settingsInputs[settingsSegmentsInput].Validate = func(s string) error {
		_, err := config.ParseSkipSegments(s)
		return err
	}

	m := model{
		keyMap:         defaultKeyMap(),
		help:           help.New(),
		session:        session,
		searchInput:    searchInput,
		filterInput:    filterInput,
		settingsInputs: settingsInputs,
		spinner:        spinner.New(spinner.WithSpinner(spinner.Dot)),
		loading:        true,
	}
	m.updateKeys()
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.fetchItems(),
		m.spinner.Tick,
	)
}
