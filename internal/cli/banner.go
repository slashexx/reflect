package cli

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/slashexx/reflect/internal/ui"
)

// ASCII art for REFLECT — large block letters
var bannerLines = []string{
	`██████╗ ███████╗███████╗██╗     ███████╗ ██████╗████████╗`,
	`██╔══██╗██╔════╝██╔════╝██║     ██╔════╝██╔════╝╚══██╔══╝`,
	`██████╔╝█████╗  █████╗  ██║     █████╗  ██║        ██║   `,
	`██╔══██╗██╔══╝  ██╔══╝  ██║     ██╔══╝  ██║        ██║   `,
	`██║  ██║███████╗██║     ███████╗███████╗╚██████╗   ██║   `,
	`╚═╝  ╚═╝╚══════╝╚═╝     ╚══════╝╚══════╝ ╚═════╝   ╚═╝   `,
}

var tagline = "Record.  Replay.  Reflect."
var description = "Automated Integration Testing Framework"

type tickMsg time.Time

type bannerModel struct {
	revealIdx int    // how many chars of banner revealed so far
	totalLen  int    // total chars across all banner lines
	done      bool
	width     int
}

func newBannerModel() bannerModel {
	total := 0
	for _, line := range bannerLines {
		total += len([]rune(line))
	}
	return bannerModel{
		revealIdx: 0,
		totalLen:  total,
		width:     80,
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*8, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m bannerModel) Init() tea.Cmd {
	return tickCmd()
}

func (m bannerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "enter", " ":
			m.revealIdx = m.totalLen
			m.done = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tickMsg:
		if m.revealIdx < m.totalLen {
			// Reveal 6 chars per tick for speed
			m.revealIdx += 6
			if m.revealIdx >= m.totalLen {
				m.revealIdx = m.totalLen
			}
			return m, tickCmd()
		}
		m.done = true
		return m, tea.Quit
	}
	return m, nil
}

func (m bannerModel) View() string {
	var b strings.Builder

	b.WriteString("\n")

	// Render banner lines with gradient and reveal effect
	charsSoFar := 0
	for lineIdx, line := range bannerLines {
		runes := []rune(line)
		var lineBuilder strings.Builder

		for i, r := range runes {
			globalIdx := charsSoFar + i
			if globalIdx >= m.revealIdx {
				lineBuilder.WriteRune(' ')
				continue
			}

			// Pick gradient color based on column position
			gradIdx := i * len(ui.BannerGradient) / max(len(runes), 1)
			if gradIdx >= len(ui.BannerGradient) {
				gradIdx = len(ui.BannerGradient) - 1
			}

			// Shift gradient slightly per row for a diagonal effect
			gradIdx = (gradIdx + lineIdx) % len(ui.BannerGradient)

			style := lipgloss.NewStyle().
				Bold(true).
				Foreground(ui.BannerGradient[gradIdx])
			lineBuilder.WriteString(style.Render(string(r)))
		}

		charsSoFar += len(runes)
		b.WriteString(lineBuilder.String())
		b.WriteString("\n")
	}

	// Tagline and description (appear after banner is fully revealed)
	if m.revealIdx >= m.totalLen {
		b.WriteString("\n")
		b.WriteString(ui.TaglineStyle.Render("  "+tagline) + "\n")
		b.WriteString(ui.MutedStyle.Render("  "+description) + "\n")
		b.WriteString("\n")

		// Version line
		versionLine := fmt.Sprintf("  v%s", buildVersion)
		b.WriteString(ui.DimStyle.Render(versionLine) + "\n")
		b.WriteString("\n")
	}

	return b.String()
}

// ShowBanner runs the animated banner in-line (no alt screen — stays visible).
func ShowBanner() {
	p := tea.NewProgram(newBannerModel())
	if _, err := p.Run(); err != nil {
		printStaticBanner()
	}
}

// printStaticBanner prints a non-animated version for non-TTY environments.
func printStaticBanner() {
	fmt.Println()
	for i, line := range bannerLines {
		gradIdx := i % len(ui.BannerGradient)
		style := lipgloss.NewStyle().Bold(true).Foreground(ui.BannerGradient[gradIdx])
		fmt.Println(style.Render(line))
	}
	fmt.Println()
	fmt.Println(ui.TaglineStyle.Render("  " + tagline))
	fmt.Println(ui.MutedStyle.Render("  " + description))
	fmt.Printf("\n  v%s\n\n", buildVersion)
}
