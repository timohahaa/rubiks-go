package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	Orange    = lipgloss.Color("#FF8C00")
	Green     = lipgloss.Color("#00D000")
	White     = lipgloss.Color("#FFFFFF")
	Gray      = lipgloss.Color("#888888")
	LightGray = lipgloss.Color("#CCCCCC")
	DarkGray  = lipgloss.Color("#555555")
	Red       = lipgloss.Color("#FF0000")
	FaintGray = lipgloss.Color("#AAAAAA")
)

var (
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Orange)

	Help = lipgloss.NewStyle().
		Foreground(DarkGray)

	Info = lipgloss.NewStyle().
		Foreground(Gray)

	Error = lipgloss.NewStyle().
		Foreground(Red).
		Bold(true)

	Focused = lipgloss.NewStyle().
		Foreground(Orange).
		Bold(true).
		Underline(true)
)

const maxContentWidth = 80

type HelpEntry struct {
	Key  string
	Desc string
}

const helpKeyColWidth = 13

// RenderHelp formats a list of key-description pairs as a help block.
func RenderHelp(entries []HelpEntry) string {
	var sb strings.Builder
	for _, e := range entries {
		pad := helpKeyColWidth - lipgloss.Width(e.Key)
		if pad < 2 {
			pad = 2
		}
		sb.WriteString(Help.Render(e.Key + strings.Repeat(" ", pad) + e.Desc))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// Container renders left-aligned content inside a centered fixed-width box.
// Falls back to raw content when dimensions are unknown (zero).
func Container(width, height int, content string) string {
	if width <= 0 || height <= 0 {
		return content
	}
	cw := maxContentWidth
	if width-2 < cw {
		cw = width - 2
	}
	box := lipgloss.NewStyle().Width(cw).Render(content)
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
