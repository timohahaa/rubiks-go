package xcrossui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/tui/cubenet"
	"github.com/timohahaa/rubiks-go/internal/tui/theme"
	"github.com/timohahaa/rubiks-go/pkg/cube"
)

var rotationCubes = [6]cube.CubieCube{
	cube.IdentityCube(), // RotNone
	cube.RotZ2,          // RotZ2
	cube.RotX,           // RotX
	cube.RotXPrime,      // RotXPrime
	cube.RotZ,           // RotZ
	cube.RotZPrime,      // RotZPrime
}

var (
	scrambleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.White)

	slotHintStyle = lipgloss.NewStyle().
			Foreground(theme.FaintGray).
			Italic(true)

	solutionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(theme.Green).
				MarginTop(1)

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

		cc := cube.IdentityCube().ApplyMoves(m.scramble.Moves).Multiply(rotationCubes[m.scramble.Rotation])
		sb.WriteString(cubenet.RenderFromCube(cc))
		sb.WriteByte('\n')
	}

	sb.WriteString(m.renderSettings())
	sb.WriteString("\n\n")

	if m.showSols && len(m.solutions) > 0 {
		sb.WriteString(solutionHeaderStyle.Render(fmt.Sprintf("Solutions (%d):", len(m.solutions))))
		sb.WriteByte('\n')
		for i, sol := range m.solutions {
			line := fmt.Sprintf("  %2d. (%d moves) %s", i+1, sol.Len(), sol)
			sb.WriteString(solutionStyle.Render(line))
			sb.WriteByte('\n')
		}
	}

	sb.WriteByte('\n')
	type helpEntry struct {
		key  string
		desc string
	}
	entries := []helpEntry{
		{"space/enter", "new scramble"},
		{"tab / ←/→", "adjust settings"},
		{"s", "solutions"},
		{"r", "rotation"},
		{"h", "slot hint"},
		{"esc", "menu"},
		{"q", "quit"},
	}
	const keyColWidth = 13
	for _, e := range entries {
		pad := keyColWidth - lipgloss.Width(e.key)
		if pad < 2 {
			pad = 2
		}
		sb.WriteString(theme.Help.Render(e.key + strings.Repeat(" ", pad) + e.desc))
		sb.WriteByte('\n')
	}

	return sb.String()
}

func (m Model) viewLoading() string {
	var sb strings.Builder
	sb.WriteString(theme.Title.Render("XCross Trainer"))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("%s Generating move tables (this may take a moment)...", m.spinner.View()))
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
