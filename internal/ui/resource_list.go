package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Action is the user's decision for a resource candidate.
type Action int

const (
	ActionDelete Action = iota
	ActionKeep
	ActionWhitelist
)

func (a Action) String() string {
	switch a {
	case ActionDelete:
		return "Delete"
	case ActionKeep:
		return "Keep"
	case ActionWhitelist:
		return "Keep + Whitelist"
	default:
		return "Delete"
	}
}

func cycleAction(a Action) Action {
	return Action((int(a) + 1) % 3)
}

// ResourceEntry is the data shown for one list row.
type ResourceEntry struct {
	Title       string
	Description string
	Action      Action
}

// NextMsg signals the user finished reviewing this resource step.
type NextMsg struct{}

// QuitMsg signals the user wants to exit without executing changes.
type QuitMsg struct{}

const helpHeight = 2

var (
	deleteStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555")).Bold(true)
	keepStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F1FA8C")).Bold(true)
	whitelistStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B")).Bold(true)
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#888888"})
)

type resourceItem struct {
	entry ResourceEntry
}

func (r *resourceItem) Title() string       { return r.entry.Title }
func (r *resourceItem) Description() string { return r.entry.Description }
func (r *resourceItem) FilterValue() string {
	return r.entry.Title + " " + r.entry.Description
}
func (r *resourceItem) setAction(a Action) { r.entry.Action = a }

type actionDelegate struct {
	showDescription bool
	styles          list.DefaultItemStyles
	height          int
	spacing         int
}

func newActionDelegate() actionDelegate {
	d := actionDelegate{
		showDescription: true,
		styles:          list.NewDefaultItemStyles(),
		height:          2,
		spacing:         1,
	}
	d.styles.NormalTitle = d.styles.NormalTitle.PaddingLeft(0)
	d.styles.SelectedTitle = d.styles.SelectedTitle.PaddingLeft(0)
	d.styles.DimmedTitle = d.styles.DimmedTitle.PaddingLeft(0)
	return d
}

func (d actionDelegate) Height() int {
	if d.showDescription {
		return d.height
	}
	return 1
}

func (d actionDelegate) Spacing() int { return d.spacing }

func (d actionDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func actionBadge(a Action) string {
	switch a {
	case ActionKeep:
		return keepStyle.Render("[K]")
	case ActionWhitelist:
		return whitelistStyle.Render("[W]")
	default:
		return deleteStyle.Render("[D]")
	}
}

func (d actionDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	ri, ok := item.(*resourceItem)
	if !ok {
		return
	}

	title := ri.Title()
	desc := ri.Description()
	s := &d.styles

	if m.Width() <= 0 {
		return
	}

	badge := actionBadge(ri.entry.Action) + " "
	textwidth := m.Width() - lipgloss.Width(badge) - s.NormalTitle.GetPaddingLeft() - s.NormalTitle.GetPaddingRight()
	title = badge + ansi.Truncate(title, textwidth, "…")

	if d.showDescription {
		var lines []string
		for i, line := range strings.Split(desc, "\n") {
			if i >= d.height-1 {
				break
			}
			lines = append(lines, ansi.Truncate(line, m.Width()-2, "…"))
		}
		desc = strings.Join(lines, "\n")
	}

	isSelected := index == m.Index()
	emptyFilter := m.FilterState() == list.Filtering && m.FilterValue() == ""
	isFiltered := m.FilterState() == list.Filtering || m.FilterState() == list.FilterApplied

	var matchedRunes []int
	if isFiltered && index < len(m.VisibleItems()) {
		matchedRunes = m.MatchesForItem(index)
	}

	if emptyFilter {
		title = s.DimmedTitle.Render(title)
		desc = s.DimmedDesc.Render(desc)
	} else if isSelected && m.FilterState() != list.Filtering {
		if isFiltered {
			unmatched := s.SelectedTitle.Inline(true)
			matched := unmatched.Inherit(s.FilterMatch)
			title = lipgloss.StyleRunes(title, matchedRunes, matched, unmatched)
		}
		title = s.SelectedTitle.Render(title)
		desc = s.SelectedDesc.Render(desc)
	} else {
		if isFiltered {
			unmatched := s.NormalTitle.Inline(true)
			matched := unmatched.Inherit(s.FilterMatch)
			title = lipgloss.StyleRunes(title, matchedRunes, matched, unmatched)
		}
		title = s.NormalTitle.Render(title)
		desc = s.NormalDesc.Render(desc)
	}

	if d.showDescription {
		fmt.Fprintf(w, "%s\n%s", title, desc) //nolint:errcheck
		return
	}
	fmt.Fprintf(w, "%s", title) //nolint:errcheck
}

// ResourceList is a reusable three-state review list for Docker resources.
type ResourceList struct {
	list  list.Model
	items []*resourceItem
}

// NewResourceList builds a list with Delete as the default action for every entry.
func NewResourceList(title string, entries []ResourceEntry, width, height int) ResourceList {
	rawItems := make([]*resourceItem, len(entries))
	listItems := make([]list.Item, len(entries))
	for i, entry := range entries {
		if entry.Action != ActionKeep && entry.Action != ActionWhitelist {
			entry.Action = ActionDelete
		}
		rawItems[i] = &resourceItem{entry: entry}
		listItems[i] = rawItems[i]
	}

	delegate := newActionDelegate()
	l := list.New(listItems, delegate, width, max(height-helpHeight, 1))
	l.Title = title
	l.SetShowStatusBar(true)
	l.SetStatusBarItemName("resource", "resources")
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	l.KeyMap.CursorUp = key.NewBinding(key.WithKeys("up"))
	l.KeyMap.CursorDown = key.NewBinding(key.WithKeys("down"))
	l.KeyMap.NextPage = key.NewBinding(key.WithKeys("right", "l", "pgdown", "f"))
	l.KeyMap.PrevPage = key.NewBinding(key.WithKeys("left", "h", "pgup", "b", "u"))
	l.KeyMap.GoToStart = key.NewBinding(key.WithKeys("home", "g"))
	l.KeyMap.GoToEnd = key.NewBinding(key.WithKeys("end", "G"))

	return ResourceList{
		list:  l,
		items: rawItems,
	}
}

// Init implements tea.Model.
func (m ResourceList) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m ResourceList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		listHeight := max(msg.Height-helpHeight, 1)
		m.list.SetSize(msg.Width, listHeight)
	case tea.KeyMsg:
		if !m.list.SettingFilter() {
			switch msg.String() {
			case "d":
				m.setSelectedAction(ActionDelete)
				return m, nil
			case "k":
				m.setSelectedAction(ActionKeep)
				return m, nil
			case "w":
				m.setSelectedAction(ActionWhitelist)
				return m, nil
			case "tab":
				m.cycleSelectedAction()
				return m, nil
			case "a":
				m.setAllVisibleDelete()
				return m, nil
			case "n":
				return m, func() tea.Msg { return NextMsg{} }
			case "q":
				return m, func() tea.Msg { return QuitMsg{} }
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m ResourceList) View() string {
	return lipgloss.JoinVertical(lipgloss.Left, m.list.View(), m.helpView())
}

// Entries returns a copy of all entries with their current actions.
func (m ResourceList) Entries() []ResourceEntry {
	out := make([]ResourceEntry, len(m.items))
	for i, item := range m.items {
		out[i] = item.entry
	}
	return out
}

// SetSize updates list dimensions, reserving space for the help footer.
func (m *ResourceList) SetSize(width, height int) {
	m.list.SetSize(width, max(height-helpHeight, 1))
}

func (m *ResourceList) setSelectedAction(action Action) {
	idx := m.list.GlobalIndex()
	if idx < 0 || idx >= len(m.items) {
		return
	}
	m.items[idx].setAction(action)
}

func (m *ResourceList) cycleSelectedAction() {
	idx := m.list.GlobalIndex()
	if idx < 0 || idx >= len(m.items) {
		return
	}
	m.items[idx].setAction(cycleAction(m.items[idx].entry.Action))
}

func (m *ResourceList) setAllVisibleDelete() {
	for _, item := range m.list.VisibleItems() {
		if ri, ok := item.(*resourceItem); ok {
			ri.setAction(ActionDelete)
		}
	}
}

func (m ResourceList) helpView() string {
	line1 := helpStyle.Render("↑/↓ navigate  / filter  d delete  k keep  w whitelist  tab cycle")
	line2 := helpStyle.Render("a delete all visible  n next  q quit")
	return lipgloss.JoinVertical(lipgloss.Left, line1, line2)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
