package ui

import (
	"encoding/json"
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

		// Show failure diff
		if !r.Passed {
			if r.Error != "" {
				b.WriteString(failDetailStyle.Render(
					fmt.Sprintf("         error: %s", r.Error)) + "\n")
			}
			for _, a := range r.Assertions {
				if !a.Passed {
					b.WriteString(failDetailStyle.Render(
						fmt.Sprintf("         %s mismatch:", a.Path)) + "\n")
					b.WriteString(renderDiff(a.Expected, a.Actual))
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

// renderDiff produces a colorized diff between expected and actual.
// For JSON values, it pretty-prints and shows only differing lines.
func renderDiff(expected, actual string) string {
	expLines := toPrettyLines(expected)
	actLines := toPrettyLines(actual)

	addStyle := lipgloss.NewStyle().Foreground(Success)    // green = expected
	removeStyle := lipgloss.NewStyle().Foreground(Failure) // red = actual
	sameStyle := DimStyle

	var b strings.Builder
	pad := "           "

	maxLines := len(expLines)
	if len(actLines) > maxLines {
		maxLines = len(actLines)
	}

	// Build maps for quick lookup
	expSet := make(map[string]bool, len(expLines))
	actSet := make(map[string]bool, len(actLines))
	for _, l := range expLines {
		expSet[l] = true
	}
	for _, l := range actLines {
		actSet[l] = true
	}

	// Show expected lines, marking those not in actual
	shown := 0
	for _, line := range expLines {
		if !actSet[line] {
			b.WriteString(addStyle.Render(fmt.Sprintf("%s- %s", pad, line)) + "\n")
			shown++
		} else if shown > 0 && shown < 3 {
			// Show some context around diffs
			b.WriteString(sameStyle.Render(fmt.Sprintf("%s  %s", pad, line)) + "\n")
		}
	}

	// Show actual lines that differ from expected
	for _, line := range actLines {
		if !expSet[line] {
			b.WriteString(removeStyle.Render(fmt.Sprintf("%s+ %s", pad, line)) + "\n")
		}
	}

	// If no line-level diff found (e.g. non-JSON), fall back to inline
	if shown == 0 {
		b.WriteString(addStyle.Render(fmt.Sprintf("%s- %s", pad, expected)) + "\n")
		b.WriteString(removeStyle.Render(fmt.Sprintf("%s+ %s", pad, actual)) + "\n")
	}

	return b.String()
}

// toPrettyLines tries to format s as indented JSON lines.
// Falls back to the raw string split by newlines.
func toPrettyLines(s string) []string {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err == nil {
		pretty, err := json.MarshalIndent(v, "", "  ")
		if err == nil {
			return strings.Split(string(pretty), "\n")
		}
	}
	return strings.Split(s, "\n")
}
