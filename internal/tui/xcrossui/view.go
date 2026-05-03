package xcrossui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/tui/cubenet"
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
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF8C00")).
			MarginBottom(1)

	scrambleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	focusedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF8C00")).
			Bold(true).
			Underline(true)

	slotHintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA")).
			Italic(true)

	solutionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#00D000")).
				MarginTop(1)

	solutionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555")).
			MarginTop(1)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)
)

func (m Model) View() string {
	switch m.state {
	case stateLoading:
		return fmt.Sprintf("\n  %s Generating move tables (this may take a moment)...\n", m.spinner.View())
	case stateError:
		return errorStyle.Render(fmt.Sprintf("\n  Error: %v\n", m.err))
	}

	var sb strings.Builder

	sb.WriteString(titleStyle.Render("XCross Trainer"))
	sb.WriteByte('\n')

	if len(m.scramble.Moves) > 0 {
		sb.WriteString(scrambleStyle.Render(m.scramble.String()))
		sb.WriteByte('\n')

		if m.showSlotHint {
			sb.WriteString(slotHintStyle.Render(fmt.Sprintf("Target: %s", m.scramble.Slot)))
			sb.WriteByte('\n')
		}

		sb.WriteByte('\n')

		cc := cube.IdentityCube().ApplyMoves(m.scramble.Moves).Multiply(rotationCubes[m.scramble.Rotation])
		net := cubenet.RenderFromCube(cc)
		sb.WriteString(net)
	}

	sb.WriteString(m.renderSettings())
	sb.WriteByte('\n')

	if m.showSols && len(m.solutions) > 0 {
		sb.WriteString(solutionHeaderStyle.Render(fmt.Sprintf("Solutions (%d):", len(m.solutions))))
		sb.WriteByte('\n')
		for i, sol := range m.solutions {
			line := fmt.Sprintf("  %d. (%d moves) %s", i+1, sol.Len(), sol)
			sb.WriteString(solutionStyle.Render(line))
			sb.WriteByte('\n')
		}
	} else if !m.showSols && len(m.solutions) > 0 {
		sb.WriteString(infoStyle.Render("[press 's' to show solutions]"))
		sb.WriteByte('\n')
	}

	help := "space/enter: new | s: solutions | r: rotation | tab: switch setting | ←/→: adjust | h: slot hint | esc: menu | q: quit"
	sb.WriteString(helpStyle.Render(help))
	sb.WriteByte('\n')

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

	renderField := func(label, value string, focus focusedSetting) string {
		if m.focused == focus {
			return focusedStyle.Render(fmt.Sprintf("%s: ◂ %s ▸", label, value))
		}
		return infoStyle.Render(fmt.Sprintf("%s: %s", label, value))
	}

	parts := []string{
		renderField("Slot", slotDisplay, focusSlot),
		infoStyle.Render("Rotation: " + rotName),
		renderField("Min", fmt.Sprintf("%d", m.minLen), focusMinLen),
		renderField("Max", fmt.Sprintf("%d", m.maxLen), focusMaxLen),
	}

	return strings.Join(parts, infoStyle.Render("  |  "))
}
