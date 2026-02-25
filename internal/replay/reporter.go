package replay

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/internal/ui"
	"github.com/slashexx/reflect/pkg/models"
)

// FormatReport renders a styled text report.
func FormatReport(report *models.ReplayReport) string {
	var b strings.Builder

	b.WriteString("\n")

	// Header
	title := ui.TitleStyle.Render("  Replay Results")
	b.WriteString(title + "\n")
	b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Target: %s", report.Target)) + "\n")
	b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Duration: %dms", report.DurationMs)) + "\n\n")

	// Results table
	passIcon := lipgloss.NewStyle().Foreground(ui.Success).Bold(true).Render("PASS")
	failIcon := lipgloss.NewStyle().Foreground(ui.Failure).Bold(true).Render("FAIL")

	for _, r := range report.Results {
		icon := passIcon
		if !r.Passed {
			icon = failIcon
		}

		name := lipgloss.NewStyle().Width(50).Render(r.TestName)
		duration := ui.MutedStyle.Render(fmt.Sprintf("%dms", r.DurationMs))

		b.WriteString(fmt.Sprintf("  %s  %s  %s\n", icon, name, duration))

		// Show failures inline
		if !r.Passed {
			for _, a := range r.Assertions {
				if !a.Passed {
					b.WriteString(ui.DimStyle.Render(fmt.Sprintf("         %s: expected %s, got %s\n",
						a.Path, a.Expected, a.Actual)))
				}
			}
			if r.Error != "" {
				b.WriteString(ui.DimStyle.Render(fmt.Sprintf("         error: %s\n", r.Error)))
			}
		}
	}

	// Summary bar
	b.WriteString("\n")
	summaryStyle := lipgloss.NewStyle().Bold(true)

	passedStr := lipgloss.NewStyle().Foreground(ui.Success).Bold(true).
		Render(fmt.Sprintf("%d passed", report.Passed))
	failedStr := lipgloss.NewStyle().Foreground(ui.Failure).Bold(true).
		Render(fmt.Sprintf("%d failed", report.Failed))
	totalStr := summaryStyle.Render(fmt.Sprintf("%d total", report.Total))

	b.WriteString(fmt.Sprintf("  %s  |  %s  |  %s\n\n", passedStr, failedStr, totalStr))

	return b.String()
}

// FormatJSON renders a machine-readable JSON report.
func FormatJSON(report *models.ReplayReport) (string, error) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshaling report: %w", err)
	}
	return string(data), nil
}
