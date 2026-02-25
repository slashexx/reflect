package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/pkg/models"
)

const maxVisibleRows = 15

// RecorderModel is the Bubbletea model for the recording TUI.
type RecorderModel struct {
	SessionName  string
	Target       string
	ProxyAddr    string
	StartedAt    time.Time
	Interactions []models.Interaction
	spinner      spinner.Model
	quitting     bool
	width        int
	height       int
	totalBytes   int64
}

// NewRecorderModel creates a new recording TUI model.
func NewRecorderModel(sessionName, target, proxyAddr string) RecorderModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(Primary)

	return RecorderModel{
		SessionName: sessionName,
		Target:      target,
		ProxyAddr:   proxyAddr,
		StartedAt:   time.Now(),
		spinner:     s,
		width:       80,
		height:      24,
	}
}

// InteractionMsg is sent when a new interaction is captured.
type InteractionMsg models.Interaction

// StopMsg signals the recorder to stop.
type StopMsg struct{}

func (m RecorderModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m RecorderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case InteractionMsg:
		interaction := models.Interaction(msg)
		m.Interactions = append(m.Interactions, interaction)
		m.totalBytes += int64(len(interaction.Response.Body))
		return m, nil
	case StopMsg:
		m.quitting = true
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m RecorderModel) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Header
	elapsed := time.Since(m.StartedAt).Round(time.Second)
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(Primary).
		Render(fmt.Sprintf(" %s Recording: %s", m.spinner.View(), m.SessionName))

	b.WriteString(header + "\n")
	b.WriteString(MutedStyle.Render(fmt.Sprintf("  Target: %s  |  Proxy: %s  |  Elapsed: %s",
		m.Target, m.ProxyAddr, elapsed)) + "\n")

	// Divider
	divider := lipgloss.NewStyle().Foreground(Dim).Render(strings.Repeat("─", min(m.width, 90)))
	b.WriteString(divider + "\n")

	// Stats bar
	reqCount := lipgloss.NewStyle().Bold(true).Foreground(Primary).
		Render(fmt.Sprintf("%d", len(m.Interactions)))
	avgLatency := int64(0)
	if len(m.Interactions) > 0 {
		var total int64
		for _, i := range m.Interactions {
			total += i.Response.LatencyMs
		}
		avgLatency = total / int64(len(m.Interactions))
	}
	latencyStr := lipgloss.NewStyle().Foreground(Warning).
		Render(fmt.Sprintf("%dms", avgLatency))
	bytesStr := lipgloss.NewStyle().Foreground(Secondary).
		Render(formatBytes(m.totalBytes))

	b.WriteString(fmt.Sprintf("  Requests: %s  |  Avg Latency: %s  |  Data: %s\n",
		reqCount, latencyStr, bytesStr))
	b.WriteString(divider + "\n")

	// Traffic table header
	methodCol := lipgloss.NewStyle().Bold(true).Foreground(Primary).Width(8).Render("METHOD")
	pathCol := lipgloss.NewStyle().Bold(true).Foreground(Primary).Width(35).Render("PATH")
	statusCol := lipgloss.NewStyle().Bold(true).Foreground(Primary).Width(8).Render("STATUS")
	latCol := lipgloss.NewStyle().Bold(true).Foreground(Primary).Width(10).Render("LATENCY")

	b.WriteString(fmt.Sprintf("  %s%s%s%s\n", methodCol, pathCol, statusCol, latCol))

	// Traffic table rows (last N interactions)
	start := 0
	if len(m.Interactions) > maxVisibleRows {
		start = len(m.Interactions) - maxVisibleRows
	}

	for idx, i := range m.Interactions[start:] {
		method := MethodStyle(i.Request.Method).Width(8).Render(i.Request.Method)

		path := i.Request.Path
		if len(path) > 33 {
			path = path[:30] + "..."
		}
		pathStyled := lipgloss.NewStyle().Width(35).Render(path)

		status := StatusStyle(i.Response.StatusCode).Width(8).
			Render(fmt.Sprintf("%d", i.Response.StatusCode))
		latency := lipgloss.NewStyle().Foreground(Muted).Width(10).
			Render(fmt.Sprintf("%dms", i.Response.LatencyMs))

		rowStyle := lipgloss.NewStyle()
		if idx%2 == 1 {
			rowStyle = rowStyle.Faint(true)
		}

		b.WriteString(rowStyle.Render(fmt.Sprintf("  %s%s%s%s", method, pathStyled, status, latency)) + "\n")
	}

	if len(m.Interactions) == 0 {
		b.WriteString(MutedStyle.Render("\n  Waiting for requests... Send traffic to the proxy.\n"))
	}

	// Footer
	b.WriteString("\n")
	b.WriteString(DimStyle.Render("  Press q to stop recording") + "\n")

	return b.String()
}

func formatBytes(b int64) string {
	switch {
	case b >= 1024*1024:
		return fmt.Sprintf("%.1fMB", float64(b)/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.1fKB", float64(b)/1024)
	default:
		return fmt.Sprintf("%dB", b)
	}
}
