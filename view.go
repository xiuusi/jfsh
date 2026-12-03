package main

import (
	"fmt"
	"math"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/xiuusi/jfsh/internal/jellyfin"
)

var (
	blueColor       = lipgloss.Color("#000B25")
	pinkColor       = lipgloss.Color("#923FAD")
	brightPinkColor = lipgloss.Color("#B266D4")
	errColor        = lipgloss.Color("#aa0000")
	textColor       = lipgloss.AdaptiveColor{Light: "#1a1a1a", Dark: "#ddd"}
	dimTextColor    = lipgloss.AdaptiveColor{Light: "#A49FA5", Dark: "#777"}

	tabStyle        = lipgloss.NewStyle().Margin(1, 1, 1, 1).Padding(0, 2).Foreground(lipgloss.Color("#ddd")).Background(blueColor)
	currentTabStyle = tabStyle.Background(pinkColor)

	searchInputStyle = lipgloss.NewStyle().Margin(0, 0, 1, 2).Foreground(textColor)

	titleStyle = lipgloss.NewStyle().Margin(0, 0, 0, 1).Padding(0, 0, 0, 2).Foreground(textColor)
	descStyle  = titleStyle.Margin(0, 0, 1, 1).Foreground(dimTextColor)

	currentTitleStyle = lipgloss.NewStyle().
				Margin(0, 0, 0, 1).
				Padding(0, 0, 0, 1).
				Foreground(brightPinkColor).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(brightPinkColor).
				Bold(true)
	currentDescStyle = currentTitleStyle.Margin(0, 0, 1, 1).Foreground(pinkColor).UnsetBold()

	scrollbarStyle      = lipgloss.NewStyle().Foreground(dimTextColor)
	scrollbarThumbStyle = lipgloss.NewStyle().Foreground(pinkColor)

	errStyle     = lipgloss.NewStyle().Foreground(errColor)
	spinnerStyle = tabStyle.UnsetBackground().Foreground(brightPinkColor)

	settingsTitleStyle = lipgloss.NewStyle().Margin(1, 0, 1, 1).Padding(0, 2).Background(pinkColor)
	settingsLabelStyle = lipgloss.NewStyle().Margin(0, 1, 0, 1).Foreground(brightPinkColor)
	settingsInputStyle = lipgloss.NewStyle().Foreground(textColor)
	settingsErrStyle   = lipgloss.NewStyle().Margin(0, 0, 0, 1).Foreground(errColor)
	settingsHintStyle  = lipgloss.NewStyle().Margin(1, 0, 0, 1).Foreground(dimTextColor)
)

// settingsView renders the settings screen for editing the configuration
// (host, username, password, device, skip segments) from within the TUI.
func (m model) settingsView() string {
	sections := make([]string, 0, 14)
	sections = append(sections, settingsTitleStyle.Render("Settings"))

	if m.loading {
		sections = append(sections, settingsLabelStyle.Render(m.spinner.View()+" applying..."))
	}

	labels := []string{"Host", "Username", "Password", "Device", "Skip segments"}
	for i, label := range labels {
		input := settingsInputStyle.Render(m.settingsInputs[i].View())
		errText := ""
		if e := m.settingsInputs[i].Err; e != nil {
			errText = e.Error()
		}
		sections = append(sections,
			lipgloss.JoinHorizontal(lipgloss.Top, settingsLabelStyle.Render(label), input),
			settingsErrStyle.Render(errText),
		)
	}

	if m.settingsErr != nil {
		sections = append(sections, settingsErrStyle.Render("Error: "+m.settingsErr.Error()))
	}

	sections = append(sections, settingsHintStyle.Render("Password is only used to authenticate and is never saved; leave it blank to keep the current session."))
	sections = append(sections, settingsHintStyle.Render("Enter: apply · Esc: cancel · Tab/Shift+Tab: next/prev field"))

	content := lipgloss.JoinVertical(lipgloss.Left, sections...)
	content = lipgloss.NewStyle().Width(m.width/2 + 12).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m model) View() string {
	if m.playing != nil {
		messageView := lipgloss.NewStyle().Foreground(textColor).Render("Playing")
		title := jellyfin.GetItemTitle(*m.playing)
		titleView := lipgloss.NewStyle().Foreground(pinkColor).Render(title)
		exitView := lipgloss.NewStyle().Foreground(dimTextColor).Render("\nExit mpv to return")
		v := lipgloss.NewStyle().Padding(1, 2).BorderForeground(brightPinkColor).Render(
			lipgloss.JoinVertical(lipgloss.Top, messageView, titleView, exitView),
		)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, v)
	}

	if m.settingsActive {
		return m.settingsView()
	}

	var sections []string
	availHeight := m.height

	{
		if m.err != nil {
			v := errStyle.Render("Error: " + m.err.Error())
			v = ansi.Wordwrap(v, m.width, "")
			sections = append(sections, v)
			availHeight -= lipgloss.Height(v)
		}
	}

	{
		var tabsView string
		if m.currentSeries == nil {
			var tabs []string
			for i, name := range []string{ResumeTabName, NextUpTabName, RecentlyAddedTabName, LibrariesTabName, SearchTabName} {
				if tab(i) == m.currentTab {
					tabs = append(tabs, currentTabStyle.Render(name))
					continue
				}
				tabs = append(tabs, tabStyle.Render(name))
			}
			tabsView = lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
		} else {
			tabsView = jellyfin.GetItemTitle(*m.currentSeries)
			tabsView = currentTabStyle.Render(tabsView)
		}
		var spinnerView string
		if m.loading {
			spinnerView = spinnerStyle.Render(m.spinner.View())
		}
		var sortView string
		if m.sortMode != sortDefault {
			sortView = lipgloss.NewStyle().Foreground(pinkColor).Render(fmt.Sprintf(" Sort:%s", m.sortMode))
		}
		v := lipgloss.JoinHorizontal(lipgloss.Top, tabsView, spinnerView, sortView)
		sections = append(sections, v)
		availHeight -= lipgloss.Height(v)
	}

	{
		if m.currentTab == Search {
			searchView := m.searchInput.View()
			if m.searchFilter != searchFilterAll {
				searchView += lipgloss.NewStyle().Foreground(pinkColor).Render(fmt.Sprintf(" [%s]", m.searchFilter))
			}
			v := searchInputStyle.Render(searchView)
			sections = append(sections, v)
			availHeight -= lipgloss.Height(v)
		}
	}

	{
		if m.filterActive {
			v := searchInputStyle.Render(m.filterInput.View())
			sections = append(sections, v)
			availHeight -= lipgloss.Height(v)
		}
	}

	var helpView string
	{
		helpView = m.help.View(m.keyMap)
		helpView = lipgloss.NewStyle().Margin(0, 0, 0, 2).Render(helpView)
		availHeight -= lipgloss.Height(helpView)
	}

	// clamp before rendering the list: on very short terminals (or before the
	// first WindowSizeMsg, where height is 0) availHeight can go negative,
	// which would panic in make()/range below
	availHeight = max(availHeight, 0)

	{
		if len(m.items) > 0 {
			itemsPerPage := max(availHeight/3, 1)
			firstItem := max(m.currentItem-itemsPerPage/2, 0)
			if firstItem > len(m.items)-itemsPerPage {
				firstItem = max(len(m.items)-itemsPerPage, 0)
			}
			lastItem := min(firstItem+itemsPerPage, len(m.items))
			var itemViews []string
			for i := firstItem; i < lastItem; i++ {
				item := m.items[i]
				title := jellyfin.GetItemTitle(item)
				desc := jellyfin.GetItemDescription(item)

				// Prevent text from exceeding list width. The list container is
				// m.width-2 wide and items carry ~2 cells of padding, so
				// truncate to m.width-4 to avoid right-side overflow.
				textwidth := m.width - 4
				title = ansi.Truncate(title, textwidth, "…")
				desc = ansi.Truncate(desc, textwidth, "…")
				if i == m.currentItem {
					title = currentTitleStyle.Render(title)
					desc = currentDescStyle.Render(desc)
				} else {
					if jellyfin.Watched(item) {
						title = titleStyle.Foreground(dimTextColor).Render(title)
					} else {
						title = titleStyle.Render(title)
					}
					desc = descStyle.Render(desc)
				}
				itemViews = append(itemViews, title, desc)
			}
			listContent := lipgloss.JoinVertical(lipgloss.Left, itemViews...)
			listContent = lipgloss.NewStyle().Width(m.width - 2).Render(listContent)

			scrollbarLines := make([]string, availHeight)
			if len(m.items) > itemsPerPage {
				thumbPosition := int(math.Round(float64(m.currentItem) / float64(len(m.items)-1) * float64(availHeight-1)))
				for i := range availHeight {
					if i == thumbPosition {
						scrollbarLines[i] = scrollbarThumbStyle.Render("█")
					} else {
						scrollbarLines[i] = scrollbarStyle.Render("│")
					}
				}
			}
			scrollbarView := lipgloss.JoinVertical(lipgloss.Left, scrollbarLines...)
			sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, listContent, scrollbarView))
		} else {
			sections = append(sections, descStyle.Height(availHeight-1).Render("No items."))
		}
	}

	sections = append(sections, helpView)
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}
