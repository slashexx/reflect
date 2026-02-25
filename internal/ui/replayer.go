package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/pkg/models"
)

// ReplayerModel is the Bubbletea model for the replay TUI.
type ReplayerModel struct {
	Target   string
	Total    int
	Results  []models.TestResult
	spinner  spinner.Model
	progress progress.Model
	done     bool
	quitting bool
	width    int
}

// TestResultMsg is sent when a test result is available.
type TestResultMsg models.TestResult

// ReplayDoneMsg signals all tests are complete.
type ReplayDoneMsg struct{}

// NewReplayerModel creates a new replay TUI model.
func NewReplayerModel(target string, totalTests int) ReplayerModel {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(Primary)

	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(50),
	)

	return ReplayerModel{
		Target:   target,
		Total:    totalTests,
		spinner:  s,
		progress: p,
		width:    80,
	}
}

func (m ReplayerModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m ReplayerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.progress.Width = min(msg.Width-10, 60)
	case TestResultMsg:
		m.Results = append(m.Results, models.TestResult(msg))
		if len(m.Results) >= m.Total {
			m.done = true
			return m, tea.Quit
		}
		return m, nil
	case ReplayDoneMsg:
		m.done = true
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}
	return m, nil
}

func (m ReplayerModel) View() string {
	if m.quitting && !m.done {
		return ""
	}

	var b strings.Builder

	passed := 0
	failed := 0
	for _, r := range m.Results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}

	// Header
	if !m.done {
		header := lipgloss.NewStyle().Bold(true).Foreground(Primary).
			Render(fmt.Sprintf(" %s Replaying tests against %s", m.spinner.View(), m.Target))
		b.WriteString(header + "\n\n")
	} else {
		header := lipgloss.NewStyle().Bold(true).Foreground(Primary).
			Render(" Replay Complete")
		b.WriteString(header + "\n\n")
	}

	// Progress bar — colored by pass rate
	total := max(m.Total, 1)
	pct := float64(len(m.Results)) / float64(total)
	passRate := float64(passed) / float64(max(len(m.Results), 1)) * 100

	var rateLabel string
	if len(m.Results) > 0 {
		rateStyle := lipgloss.NewStyle().Bold(true)
		if failed == 0 {
			rateStyle = rateStyle.Foreground(Success)
		} else {
			rateStyle = rateStyle.Foreground(Failure)
		}
		rateLabel = rateStyle.Render(fmt.Sprintf("%.0f%% passing", passRate))
	}

	b.WriteString(fmt.Sprintf("  %s  %d/%d  %s\n\n",
		m.progress.ViewAs(pct),
		len(m.Results), m.Total, rateLabel))

	// Results
	passStr := lipgloss.NewStyle().Bold(true).Foreground(Success).Render("PASS")
	failStr := lipgloss.NewStyle().Bold(true).Foreground(Failure).Render("FAIL")

	visibleResults := m.Results
	if len(visibleResults) > 20 {
		visibleResults = visibleResults[len(visibleResults)-20:]
	}

	failDetailStyle := lipgloss.NewStyle().Foreground(Failure)
	expectedStyle := lipgloss.NewStyle().Foreground(Success)
	actualStyle := lipgloss.NewStyle().Foreground(Failure)
	maxValWidth := max(m.width-20, 60)

	for _, r := range visibleResults {
		icon := passStr
		if !r.Passed {
			icon = failStr
		}

		name := r.TestName
		if len(name) > 45 {
			name = name[:42] + "..."
		}
		nameStyled := lipgloss.NewStyle().Width(48).Render(name)
		duration := MutedStyle.Render(fmt.Sprintf("%dms", r.DurationMs))

		b.WriteString(fmt.Sprintf("  %s  %s  %s\n", icon, nameStyled, duration))

		// Show failure details with full expected/actual
		if !r.Passed {
			if r.Error != "" {
				b.WriteString(failDetailStyle.Render(
					fmt.Sprintf("         error: %s", r.Error)) + "\n")
			}
			for _, a := range r.Assertions {
				if !a.Passed {
					b.WriteString(failDetailStyle.Render(
						fmt.Sprintf("         %s mismatch:", a.Path)) + "\n")
					b.WriteString(expectedStyle.Render(
						fmt.Sprintf("           expected: %s", truncate(a.Expected, maxValWidth))) + "\n")
					b.WriteString(actualStyle.Render(
						fmt.Sprintf("           actual:   %s", truncate(a.Actual, maxValWidth))) + "\n")
					b.WriteString("\n")
				}
			}
		}
	}

	// Summary
	b.WriteString("\n")
	passedStr := lipgloss.NewStyle().Bold(true).Foreground(Success).
		Render(fmt.Sprintf(" %d passed", passed))
	failedStr := lipgloss.NewStyle().Bold(true).Foreground(Failure).
		Render(fmt.Sprintf(" %d failed", failed))
	b.WriteString(fmt.Sprintf("  %s  %s\n", passedStr, failedStr))

	if !m.done {
		b.WriteString("\n" + DimStyle.Render("  Press q to abort") + "\n")
	}

	return b.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
