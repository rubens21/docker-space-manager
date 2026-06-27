package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfirmMsg signals the user confirmed execution on the summary step.
type ConfirmMsg struct{}

// BackMsg signals the user wants to return to the previous review step.
type BackMsg struct{}

type summaryCounts struct {
	deleteCount     int
	keepCount       int
	whitelistCount  int
}

type Summary struct {
	width  int
	height int

	images     summaryCounts
	containers summaryCounts
	volumes    summaryCounts
	networks   summaryCounts
}

func NewSummary(
	images []decidedImage,
	containers []decidedContainer,
	volumes []decidedVolume,
	networks []decidedNetwork,
	width, height int,
) Summary {
	return Summary{
		width:      width,
		height:     height,
		images:     countImageDecisions(images),
		containers: countContainerDecisions(containers),
		volumes:    countVolumeDecisions(volumes),
		networks:   countNetworkDecisions(networks),
	}
}

func (m Summary) Init() tea.Cmd { return nil }

func (m Summary) Update(msg tea.Msg) (Summary, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "y":
			return m, func() tea.Msg { return ConfirmMsg{} }
		case "n":
			return m, func() tea.Msg { return BackMsg{} }
		case "q":
			return m, func() tea.Msg { return QuitMsg{} }
		}
	}
	return m, nil
}

func (m Summary) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true)
	sectionStyle := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#444444", Dark: "#BBBBBB"})
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#888888"})

	var b strings.Builder
	b.WriteString(titleStyle.Render("Summary"))
	b.WriteString("\n\n")
	b.WriteString("Review your choices before anything is deleted.\n\n")

	writeSummarySection(&b, sectionStyle, "Images", m.images)
	writeSummarySection(&b, sectionStyle, "Containers", m.containers)
	writeSummarySection(&b, sectionStyle, "Volumes", m.volumes)
	writeSummarySection(&b, sectionStyle, "Networks", m.networks)

	totalDelete := m.images.deleteCount + m.containers.deleteCount +
		m.volumes.deleteCount + m.networks.deleteCount
	totalWhitelist := m.images.whitelistCount + m.containers.whitelistCount +
		m.volumes.whitelistCount + m.networks.whitelistCount

	b.WriteString("\n")
	if totalDelete == 0 && totalWhitelist == 0 {
		b.WriteString("Nothing will be deleted or added to the whitelist.\n")
	} else {
		if totalDelete > 0 {
			b.WriteString(fmt.Sprintf("%d resource(s) will be deleted.\n", totalDelete))
		}
		if totalWhitelist > 0 {
			b.WriteString(fmt.Sprintf("%d resource(s) will be added to the whitelist.\n", totalWhitelist))
		}
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("y confirm  n back  q quit"))

	return b.String()
}

func writeSummarySection(b *strings.Builder, style lipgloss.Style, name string, c summaryCounts) {
	total := c.deleteCount + c.keepCount + c.whitelistCount
	if total == 0 {
		fmt.Fprintf(b, "%s: none reviewed\n", style.Render(name))
		return
	}
	fmt.Fprintf(b, "%s: delete=%d  keep=%d  whitelist=%d\n",
		style.Render(name), c.deleteCount, c.keepCount, c.whitelistCount)
}

func countActions(actions []Action) summaryCounts {
	var c summaryCounts
	for _, a := range actions {
		switch a {
		case ActionDelete:
			c.deleteCount++
		case ActionKeep:
			c.keepCount++
		case ActionWhitelist:
			c.whitelistCount++
		}
	}
	return c
}

func countImageDecisions(items []decidedImage) summaryCounts {
	actions := make([]Action, len(items))
	for i, item := range items {
		actions[i] = item.action
	}
	return countActions(actions)
}

func countContainerDecisions(items []decidedContainer) summaryCounts {
	actions := make([]Action, len(items))
	for i, item := range items {
		actions[i] = item.action
	}
	return countActions(actions)
}

func countVolumeDecisions(items []decidedVolume) summaryCounts {
	actions := make([]Action, len(items))
	for i, item := range items {
		actions[i] = item.action
	}
	return countActions(actions)
}

func countNetworkDecisions(items []decidedNetwork) summaryCounts {
	actions := make([]Action, len(items))
	for i, item := range items {
		actions[i] = item.action
	}
	return countActions(actions)
}
