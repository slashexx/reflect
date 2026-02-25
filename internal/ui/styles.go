package ui

import "github.com/charmbracelet/lipgloss"

// Color palette
var (
	Primary   = lipgloss.Color("#00D4FF") // Cyan
	Secondary = lipgloss.Color("#7B61FF") // Purple
	Accent    = lipgloss.Color("#FF006E") // Magenta/Pink
	Success   = lipgloss.Color("#00FF88") // Green
	Failure   = lipgloss.Color("#FF3366") // Red
	Warning   = lipgloss.Color("#FFB800") // Amber
	Muted     = lipgloss.Color("#666666") // Gray
	Dim       = lipgloss.Color("#444444") // Dark gray
	White     = lipgloss.Color("#FAFAFA")
	BgDark    = lipgloss.Color("#1A1A2E") // Deep navy
)

// Gradient colors for the banner (left to right)
var BannerGradient = []lipgloss.Color{
	"#00D4FF", "#1AB8FF", "#3D9CFF", "#5E80FF",
	"#7B61FF", "#9B4DFF", "#BB39FF", "#D824FF",
	"#FF006E",
}

// Text styles
var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Primary)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Secondary).
			Italic(true)

	TaglineStyle = lipgloss.NewStyle().
			Foreground(Accent).
			Bold(true)

	MutedStyle = lipgloss.NewStyle().
			Foreground(Muted)

	DimStyle = lipgloss.NewStyle().
			Foreground(Dim)
)

// Badge styles
var (
	SuccessBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(Success).
			Padding(0, 1)

	FailBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(White).
			Background(Failure).
			Padding(0, 1)

	InfoBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(Primary).
			Padding(0, 1)

	WarnBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(Warning).
			Padding(0, 1)
)

// Box styles
var (
	BorderBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Secondary).
			Padding(1, 2)

	ErrorBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Failure).
			Padding(1, 2).
			Foreground(Failure)

	SuccessBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Success).
			Padding(1, 2)
)

// Table styles
var (
	TableHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(Primary).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(Dim).
			Padding(0, 1)

	TableRow = lipgloss.NewStyle().
			Foreground(White).
			Padding(0, 1)

	TableRowAlt = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			Padding(0, 1)
)

// Method color mapping
func MethodStyle(method string) lipgloss.Style {
	switch method {
	case "GET":
		return lipgloss.NewStyle().Bold(true).Foreground(Success)
	case "POST":
		return lipgloss.NewStyle().Bold(true).Foreground(Primary)
	case "PUT":
		return lipgloss.NewStyle().Bold(true).Foreground(Warning)
	case "PATCH":
		return lipgloss.NewStyle().Bold(true).Foreground(Secondary)
	case "DELETE":
		return lipgloss.NewStyle().Bold(true).Foreground(Failure)
	default:
		return lipgloss.NewStyle().Bold(true).Foreground(Muted)
	}
}

// Status code color
func StatusStyle(code int) lipgloss.Style {
	switch {
	case code >= 200 && code < 300:
		return lipgloss.NewStyle().Bold(true).Foreground(Success)
	case code >= 300 && code < 400:
		return lipgloss.NewStyle().Bold(true).Foreground(Warning)
	case code >= 400 && code < 500:
		return lipgloss.NewStyle().Bold(true).Foreground(Failure)
	case code >= 500:
		return lipgloss.NewStyle().Bold(true).Foreground(Accent)
	default:
		return lipgloss.NewStyle().Foreground(Muted)
	}
}
