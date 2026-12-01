package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hantsaniala/backlog/model"
)

type dashboardModel struct {
	backlog *model.Backlog
	prog    progress.Model
	width   int
	height  int
}

func newScreenDashboard(b *model.Backlog) *dashboardModel {
	return &dashboardModel{
		backlog: b,
		prog:    newProgressBar(40),
	}
}

func (s *dashboardModel) Init() tea.Cmd { return nil }

func (s *dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width = msg.Width
		s.height = msg.Height
		contentWidth := s.width - 2
		barW := contentWidth - 8
		if barW < 10 {
			barW = 10
		}
		s.prog = newProgressBar(barW)
	case reloadMsg:
		s.refresh()
	}
	return s, nil
}

func (s *dashboardModel) View() string {
	var b strings.Builder
	contentWidth := s.width - 2
	if contentWidth < 40 {
		contentWidth = 80
	}
	barWidth := contentWidth - 22
	if barWidth < 10 {
		barWidth = 10
	}

	dim := lipgloss.NewStyle().Foreground(colorTextDim)
	bright := lipgloss.NewStyle().Foreground(colorTextBright).Bold(true)

	b.WriteString(headerStyle.Render("Dashboard"))
	b.WriteString("\n\n")

	// Stats line
	totalTasks := len(s.backlog.AllTasks)
	doneCount := 0
	wipCount := 0
	for _, t := range s.backlog.AllTasks {
		if t.Status == model.StatusDone {
			doneCount++
		}
		if t.Status == model.StatusInProgress {
			wipCount++
		}
	}
	sprintCount := len(s.backlog.Current.Sprints)
	epicCount := len(s.backlog.AllEpics)

	stats := []string{
		dim.Render("Tasks") + ": " + bright.Render(fmt.Sprintf("%d", totalTasks)),
		dim.Render("Done") + ": " + bright.Render(fmt.Sprintf("%d", doneCount)),
		dim.Render("WIP") + ": " + bright.Render(fmt.Sprintf("%d", wipCount)),
		dim.Render("Sprints") + ": " + bright.Render(fmt.Sprintf("%d", sprintCount)),
		dim.Render("Epics") + ": " + bright.Render(fmt.Sprintf("%d", epicCount)),
	}
	b.WriteString(lipgloss.NewStyle().Padding(0, 2).Render(strings.Join(stats, "    ")))
	b.WriteString("\n\n")

	// Status bar chart
	statusColors := map[model.Status]lipgloss.Color{
		model.StatusTodo:       colorInfo,
		model.StatusInProgress: colorWarning,
		model.StatusReview:     colorPrimary,
		model.StatusOnHold:     colorTextDim,
		model.StatusDone:       colorSuccess,
		model.StatusCancelled:  colorError,
	}
	statusOrder := []model.Status{
		model.StatusTodo, model.StatusInProgress, model.StatusReview,
		model.StatusDone, model.StatusCancelled,
	}
	counts := s.backlog.StatusCounts("")
	statusMax := 0
	for _, st := range statusOrder {
		if counts[st] > statusMax {
			statusMax = counts[st]
		}
	}

	b.WriteString(lipgloss.NewStyle().Foreground(colorTextBright).Bold(true).Padding(0, 2).Render("Status"))
	b.WriteString("\n")
	for _, st := range statusOrder {
		c := statusColors[st]
		label := string(st)
		if counts[st] > 0 || st == model.StatusTodo {
			b.WriteString(renderBarChart(label, counts[st], totalTasks, statusMax, barWidth, c))
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")

	// Priority bar chart
	prioColors := map[model.Priority]lipgloss.Color{
		model.PriorityCritical: colorError,
		model.PriorityHigh:     colorWarning,
		model.PriorityMedium:   colorInfo,
		model.PriorityLow:      colorTextDim,
	}
	prioOrder := []model.Priority{model.PriorityCritical, model.PriorityHigh, model.PriorityMedium, model.PriorityLow}
	prioMax := 0
	for _, p := range prioOrder {
		count := 0
		for _, t := range s.backlog.AllTasks {
			if t.Priority == p {
				count++
			}
		}
		if count > prioMax {
			prioMax = count
		}
	}

	b.WriteString(lipgloss.NewStyle().Foreground(colorTextBright).Bold(true).Padding(0, 2).Render("Priority"))
	b.WriteString("\n")
	for _, p := range prioOrder {
		count := 0
		for _, t := range s.backlog.AllTasks {
			if t.Priority == p {
				count++
			}
		}
		b.WriteString(renderBarChart(string(p), count, totalTasks, prioMax, barWidth, prioColors[p]))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Type bar chart
	typeOrder := []model.TaskType{model.TypeBug, model.TypeStory, model.TypeTask, model.TypeSpike, model.TypeChore}
	typeColors := map[model.TaskType]lipgloss.Color{
		model.TypeBug:   colorError,
		model.TypeStory: colorPrimary,
		model.TypeTask:  colorText,
		model.TypeSpike: colorWarning,
		model.TypeChore: colorTextDim,
	}
	typeGlyphs := map[model.TaskType]string{
		model.TypeBug:   "✖",
		model.TypeStory: "▶",
		model.TypeTask:  "●",
		model.TypeSpike: "▲",
		model.TypeChore: "○",
	}
	typeMax := 0
	for _, tp := range typeOrder {
		count := 0
		for _, t := range s.backlog.AllTasks {
			if t.Type == tp {
				count++
			}
		}
		if count > typeMax {
			typeMax = count
		}
	}

	b.WriteString(lipgloss.NewStyle().Foreground(colorTextBright).Bold(true).Padding(0, 2).Render("Type"))
	b.WriteString("\n")
	for _, tp := range typeOrder {
		count := 0
		for _, t := range s.backlog.AllTasks {
			if t.Type == tp {
				count++
			}
		}
		g := typeGlyphs[tp]
		label := fmt.Sprintf("%s %s", g, string(tp))
		b.WriteString(renderBarChart(label, count, totalTasks, typeMax, barWidth, typeColors[tp]))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Sprint card
	if len(s.backlog.Current.Sprints) > 0 {
		sp := s.backlog.Current.Sprints[0]
		sp.Tasks = s.backlog.TasksBySprint(sp.Name)
		total := sp.TotalPoints()
		done := sp.CompletedPoints()
		var pct float64
		if total > 0 {
			pct = float64(done) / float64(total)
		}

		sprintCard := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorBorder).
			Background(colorSurface).
			Padding(0, 1).
			Width(contentWidth)

		var sprintContent strings.Builder
		sprintContent.WriteString(
			lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render(sp.Name))
		if sp.Goal != "" {
			sprintContent.WriteString(lipgloss.NewStyle().Foreground(colorTextDim).Render(" — " + sp.Goal))
		}
		sprintContent.WriteString("\n")

		bar := s.prog.ViewAs(pct)
		sprintContent.WriteString(fmt.Sprintf("%s  %d/%d (%.0f%%)", bar, done, total, pct*100))

		b.WriteString(sprintCard.Render(sprintContent.String()))
		b.WriteString("\n\n")
	}

	// Health
	report := s.backlog.CheckHealth()
	errCount := 0
	warnCount := 0
	for _, issue := range report.Issues {
		switch issue.Severity {
		case "error":
			errCount++
		case "warning":
			warnCount++
		}
	}

	if errCount == 0 && warnCount == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(colorSuccess).Render("● Healthy"))
	} else {
		parts := []string{}
		if errCount > 0 {
			parts = append(parts, lipgloss.NewStyle().Foreground(colorError).Render(fmt.Sprintf("%d errors", errCount)))
		}
		if warnCount > 0 {
			parts = append(parts, lipgloss.NewStyle().Foreground(colorWarning).Render(fmt.Sprintf("%d warnings", warnCount)))
		}
		healthLine := lipgloss.NewStyle().Foreground(colorError).Render("● ") + strings.Join(parts, "  ")
		b.WriteString(healthLine)
		b.WriteString("\n")

		// Errors first, then only as many lines as fit under the content above.
		lines := make([]string, 0, errCount+warnCount)
		for _, sev := range []string{"error", "warning"} {
			icon, sevColor := "  ✖", colorError
			if sev == "warning" {
				icon, sevColor = "  ⚠", colorWarning
			}
			for _, issue := range report.Issues {
				if issue.Severity != sev {
					continue
				}
				msg := fmt.Sprintf("%s %s", icon, issue.Message)
				if issue.TaskID != "" {
					msg += fmt.Sprintf(" [%s]", issue.TaskID)
				}
				lines = append(lines, lipgloss.NewStyle().Padding(0, 2).MaxWidth(contentWidth).Foreground(sevColor).Render(msg))
			}
		}
		b.WriteString(strings.Join(capLines(lines, s.height-strings.Count(b.String(), "\n")-1), "\n"))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	content := lipgloss.NewStyle().Padding(0, 2).Render(b.String())
	return content
}

func (s *dashboardModel) footerHint() string {
	return " 2:tasks | 3:sprints | ::cmd | ?:help"
}

func (s *dashboardModel) footerPos() string { return "" }

func (s *dashboardModel) refresh() {}

// capLines keeps at most max lines (at least 3), replacing the overflow with a "… N more" line.
func capLines(lines []string, max int) []string {
	if max < 3 {
		max = 3
	}
	if len(lines) <= max {
		return lines
	}
	more := lipgloss.NewStyle().Padding(0, 2).Foreground(colorTextDim).
		Render(fmt.Sprintf("    … %d more", len(lines)-max+1))
	return append(lines[:max-1:max-1], more)
}
