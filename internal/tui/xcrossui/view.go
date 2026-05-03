package xcrossui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/tui/cubenet"
	"github.com/timohahaa/rubiks-go/internal/tui/theme"
)

var (
	scrambleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.White)

	slotHintStyle = lipgloss.NewStyle().
			Foreground(theme.FaintGray).
			Italic(true)

	solutionHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Green)

	solutionStyle = lipgloss.NewStyle().
			Foreground(theme.LightGray)

	rotationStyle = lipgloss.NewStyle().
			Foreground(theme.FaintGray)
)

func (m Model) View() string {
	switch m.state {
	case stateLoading:
		return m.viewLoading()
	case stateError:
		return theme.Error.Render(fmt.Sprintf("Error: %v", m.err))
	}

	var sb strings.Builder

	sb.WriteString(theme.Title.Render("XCross Trainer"))
	sb.WriteString("\n\n")

	if len(m.scramble.Moves) > 0 {
		sb.WriteString(scrambleStyle.Render(m.scramble.String()))
		sb.WriteByte('\n')

		if m.showSlotHint {
			sb.WriteString(slotHintStyle.Render(fmt.Sprintf("Target: %s", m.scramble.Slot)))
			sb.WriteByte('\n')
		}

		sb.WriteByte('\n')

		netStr := cubenet.Render(m.scramble.RotatedFaceCube())

		if m.showSols && len(m.solutions) > 0 {
			solsStr := m.renderSolutions()
			solsBlock := lipgloss.NewStyle().MarginLeft(3).Render(solsStr)
			sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, netStr, solsBlock))
		} else {
			sb.WriteString(netStr)
		}
		sb.WriteByte('\n')
	}

	sb.WriteString(m.renderSettings())
	sb.WriteString("\n\n")

	sb.WriteByte('\n')
	sb.WriteString(theme.RenderHelp([]theme.HelpEntry{
		{Key: "space/enter", Desc: "new scramble"},
		{Key: "tab / ←/→", Desc: "adjust settings"},
		{Key: "s", Desc: "solutions"},
		{Key: "r", Desc: "rotation"},
		{Key: "h", Desc: "slot hint"},
		{Key: "esc", Desc: "menu"},
		{Key: "q", Desc: "quit"},
	}))

	return sb.String()
}

func (m Model) viewLoading() string {
	var sb strings.Builder
	sb.WriteString(theme.Title.Render("XCross Trainer"))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("%s Generating move tables (this may take a moment)...", m.spinner.View()))
	return sb.String()
}

func (m Model) renderSolutions() string {
	var sb strings.Builder
	sb.WriteString(solutionHeaderStyle.Render(fmt.Sprintf("Solutions (%d):", len(m.solutions))))
	sb.WriteByte('\n')
	for i, sol := range m.solutions {
		line := fmt.Sprintf("  %2d. (%d moves) %s", i+1, sol.Len(), sol)
		sb.WriteString(solutionStyle.Render(line))
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (m Model) renderSettings() string {
	slotDisplay := "All"
	if m.slot != nil {
		slotDisplay = m.slot.String()
	}

	rotName := m.rotation.String()
	if rotName == "" {
		rotName = "none (D-cross)"
	}

	renderValue := func(value string, active bool) string {
		if active {
			return theme.Focused.Render(fmt.Sprintf("◂ %s ▸", value))
		}
		return theme.Info.Render(value)
	}

	slotLine := theme.Info.Render("Slot: ") + renderValue(slotDisplay, m.focused == focusSlot)

	minVal := renderValue(fmt.Sprintf("%d", m.minLen), m.focused == focusMinLen)
	maxVal := renderValue(fmt.Sprintf("%d", m.maxLen), m.focused == focusMaxLen)
	lengthLine := theme.Info.Render("Length: ") + minVal + theme.Info.Render(" – ") + maxVal

	parts := []string{
		slotLine,
		lengthLine,
		rotationStyle.Render("Rotation: " + rotName),
	}

	return strings.Join(parts, "\n")
}
