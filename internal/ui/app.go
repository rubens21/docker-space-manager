package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rubens/docker-space-manager/internal/config"
	"github.com/rubens/docker-space-manager/internal/docker"
)

type appStep int

const (
	stepImages appStep = iota
	stepContainers
	stepVolumes
	stepNetworks
	stepSummary
	stepExecute
	stepDone
)

type executeDoneMsg struct {
	result   docker.ExecuteResult
	saveErr  error
}

// App is the top-level Bubble Tea model routing the multi-step review flow.
type App struct {
	cfgPath string
	cfg     *config.Config
	docker  *docker.Client

	step   appStep
	width  int
	height int

	images     []decidedImage
	containers []decidedContainer
	volumes    []decidedVolume
	networks   []decidedNetwork

	list    ResourceList
	summary Summary

	executing bool
	execLines []string
	execErrs  []string
	saveErr   error
}

// NewApp builds the application model after config and resources are loaded.
func NewApp(cfgPath string, cfg *config.Config, client *docker.Client, res *docker.Resources) App {
	a := App{
		cfgPath:    cfgPath,
		cfg:        cfg,
		docker:     client,
		step:       stepImages,
		images:     initImageDecisions(res.Images),
		containers: initContainerDecisions(res.Containers),
		volumes:    initVolumeDecisions(res.Volumes),
		networks:   initNetworkDecisions(res.Networks),
	}
	a.list = imageList(a.images, 80, 24)
	a.summary = NewSummary(a.images, a.containers, a.volumes, a.networks, 80, 24)
	return a
}

// Init implements tea.Model.
func (a App) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.resizeActiveStep()
		return a, nil

	case NextMsg:
		return a.advanceStep()

	case QuitMsg:
		return a, tea.Quit

	case BackMsg:
		if a.step == stepSummary {
			a.step = stepNetworks
			a.list = networkList(a.networks, a.width, a.height)
			return a, nil
		}
		return a, nil

	case ConfirmMsg:
		a.step = stepExecute
		a.executing = true
		return a, a.runExecuteCmd()

	case executeDoneMsg:
		a.executing = false
		a.execLines = msg.result.Lines
		a.execErrs = msg.result.Errors
		a.saveErr = msg.saveErr
		a.step = stepDone
		return a, nil

	case tea.KeyMsg:
		if a.step == stepDone && msg.String() == "q" {
			return a, tea.Quit
		}
	}

	return a.updateActiveStep(msg)
}

// View implements tea.Model.
func (a App) View() string {
	switch a.step {
	case stepImages, stepContainers, stepVolumes, stepNetworks:
		return a.list.View()
	case stepSummary:
		return a.summary.View()
	case stepExecute:
		return a.executeView()
	case stepDone:
		return a.doneView()
	default:
		return ""
	}
}

func (a App) updateActiveStep(msg tea.Msg) (App, tea.Cmd) {
	switch a.step {
	case stepImages, stepContainers, stepVolumes, stepNetworks:
		var cmd tea.Cmd
		var model tea.Model
		model, cmd = a.list.Update(msg)
		a.list = model.(ResourceList)
		return a, cmd
	case stepSummary:
		var cmd tea.Cmd
		a.summary, cmd = a.summary.Update(msg)
		return a, cmd
	default:
		return a, nil
	}
}

func (a *App) resizeActiveStep() {
	switch a.step {
	case stepImages, stepContainers, stepVolumes, stepNetworks:
		a.list.SetSize(a.width, a.height)
	case stepSummary:
		a.summary.width = a.width
		a.summary.height = a.height
	}
}

func (a App) advanceStep() (App, tea.Cmd) {
	switch a.step {
	case stepImages:
		syncImageDecisions(a.images, a.list.Entries())
		a.step = stepContainers
		a.list = containerList(a.containers, a.width, a.height)
	case stepContainers:
		syncContainerDecisions(a.containers, a.list.Entries())
		a.step = stepVolumes
		a.list = volumeList(a.volumes, a.width, a.height)
	case stepVolumes:
		syncVolumeDecisions(a.volumes, a.list.Entries())
		a.step = stepNetworks
		a.list = networkList(a.networks, a.width, a.height)
	case stepNetworks:
		syncNetworkDecisions(a.networks, a.list.Entries())
		a.step = stepSummary
		a.summary = NewSummary(a.images, a.containers, a.volumes, a.networks, a.width, a.height)
	}
	return a, nil
}

func (a App) buildDeletionPlan() docker.DeletionPlan {
	plan := docker.DeletionPlan{}
	for _, d := range a.images {
		if d.action == ActionDelete {
			plan.Images = append(plan.Images, d.Image)
		}
	}
	for _, d := range a.containers {
		if d.action == ActionDelete {
			plan.Containers = append(plan.Containers, d.Container)
		}
	}
	for _, d := range a.volumes {
		if d.action == ActionDelete {
			plan.Volumes = append(plan.Volumes, d.Volume)
		}
	}
	for _, d := range a.networks {
		if d.action == ActionDelete {
			plan.Networks = append(plan.Networks, d.Network)
		}
	}
	return plan
}

func (a App) applyWhitelist(cfg *config.Config) {
	for _, d := range a.images {
		if d.action == ActionWhitelist {
			if d.Repository == "<none>" {
				cfg.AddWhitelistedImage(d.ID)
			} else {
				cfg.AddWhitelistedImage(d.Ref())
			}
		}
	}
	for _, d := range a.containers {
		if d.action == ActionWhitelist {
			cfg.AddWhitelistedContainer(d.Name)
		}
	}
	for _, d := range a.volumes {
		if d.action == ActionWhitelist {
			cfg.AddWhitelistedVolume(d.Name)
		}
	}
	for _, d := range a.networks {
		if d.action == ActionWhitelist {
			cfg.AddWhitelistedNetwork(d.Name)
		}
	}
}

func (a App) runExecuteCmd() tea.Cmd {
	return func() tea.Msg {
		plan := a.buildDeletionPlan()
		result := a.docker.ExecuteDeletions(context.Background(), plan)

		cfgCopy := *a.cfg
		a.applyWhitelist(&cfgCopy)
		saveErr := config.Save(a.cfgPath, &cfgCopy)

		return executeDoneMsg{
			result:  result,
			saveErr: saveErr,
		}
	}
}

func (a App) executeView() string {
	title := lipgloss.NewStyle().Bold(true).Render("Executing...")
	if a.executing {
		return title + "\n\nRemoving selected resources..."
	}
	return title
}

func (a App) doneView() string {
	titleStyle := lipgloss.NewStyle().Bold(true)
	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555"))
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#888888"})

	var b strings.Builder
	b.WriteString(titleStyle.Render("Done"))
	b.WriteString("\n\n")

	if len(a.execLines) == 0 && len(a.execErrs) == 0 {
		b.WriteString("No deletions were requested.\n")
	} else {
		for _, line := range a.execLines {
			if strings.HasPrefix(line, "✓") {
				b.WriteString(okStyle.Render(line))
			} else {
				b.WriteString(errStyle.Render(line))
			}
			b.WriteString("\n")
		}
	}

	if a.saveErr != nil {
		b.WriteString("\n")
		b.WriteString(errStyle.Render(fmt.Sprintf("Failed to save config: %v", a.saveErr)))
		b.WriteString("\n")
	} else if a.hasWhitelistUpdates() {
		b.WriteString("\n")
		b.WriteString(okStyle.Render(fmt.Sprintf("Saved whitelist updates to %s", a.cfgPath)))
		b.WriteString("\n")
	}

	if len(a.execErrs) > 0 {
		b.WriteString("\n")
		b.WriteString(errStyle.Render(fmt.Sprintf("%d error(s) occurred.", len(a.execErrs))))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("q quit"))
	return b.String()
}

func (a App) hasWhitelistUpdates() bool {
	for _, d := range a.images {
		if d.action == ActionWhitelist {
			return true
		}
	}
	for _, d := range a.containers {
		if d.action == ActionWhitelist {
			return true
		}
	}
	for _, d := range a.volumes {
		if d.action == ActionWhitelist {
			return true
		}
	}
	for _, d := range a.networks {
		if d.action == ActionWhitelist {
			return true
		}
	}
	return false
}
