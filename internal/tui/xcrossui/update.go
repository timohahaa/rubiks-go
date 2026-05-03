package xcrossui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/timohahaa/rubiks-go/internal/trainer/xcross"
)

// BackToMenuMsg signals the app shell to return to the main menu.
type BackToMenuMsg struct{}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tablesReadyMsg:
		m.state = stateReady
		m.trainer = msg.trainer
		return m, m.generateScramble()

	case scrambleReadyMsg:
		m.scramble = msg.scramble
		m.solutions = msg.solutions
		m.showSols = false
		return m, nil

	case errMsg:
		m.state = stateError
		m.err = msg.err
		return m, nil

	default:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc":
		return m, func() tea.Msg { return BackToMenuMsg{} }

	case "enter", " ":
		if m.state == stateReady && m.trainer != nil {
			return m, m.generateScramble()
		}

	case "s":
		m.showSols = !m.showSols

	case "r":
		m.rotation = (m.rotation + 1) % 6
		return m, m.rebuildTrainer()

	case "h":
		m.showSlotHint = !m.showSlotHint

	case "tab":
		m.focused = (m.focused + 1) % focusCount

	case "left":
		return m.adjustFocused(-1)
	case "right":
		return m.adjustFocused(1)
	}

	return m, nil
}

// slotValues enumerates the slot cycle: nil (All), FR, FL, BL, BR.
var slotValues = [5]*xcross.Slot{
	nil,
	ptrSlot(xcross.SlotFR),
	ptrSlot(xcross.SlotFL),
	ptrSlot(xcross.SlotBL),
	ptrSlot(xcross.SlotBR),
}

func ptrSlot(s xcross.Slot) *xcross.Slot { return &s }

func slotIndex(s *xcross.Slot) int {
	if s == nil {
		return 0
	}
	return int(*s) + 1
}

func (m Model) adjustFocused(dir int) (Model, tea.Cmd) {
	switch m.focused {
	case focusSlot:
		idx := slotIndex(m.slot)
		idx = (idx + dir + len(slotValues)) % len(slotValues)
		m.slot = slotValues[idx]
		return m, m.rebuildTrainer()
	case focusMinLen:
		v := m.minLen + dir
		if v >= 1 && v <= m.maxLen {
			m.minLen = v
			return m, m.rebuildTrainer()
		}
	case focusMaxLen:
		v := m.maxLen + dir
		if v >= m.minLen && v <= 10 {
			m.maxLen = v
			return m, m.rebuildTrainer()
		}
	}
	return m, nil
}

func (m Model) rebuildTrainer() tea.Cmd {
	opts := m.buildTrainerOpts()
	return func() tea.Msg {
		t, err := xcross.New(opts...)
		if err != nil {
			return errMsg{err}
		}
		return tablesReadyMsg{trainer: t}
	}
}
