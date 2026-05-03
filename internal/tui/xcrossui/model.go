package xcrossui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/trainer/xcross"
	"github.com/timohahaa/rubiks-go/pkg/cube"
)

type state int

const (
	stateLoading state = iota
	stateReady
	stateError
)

type focusedSetting int

const (
	focusSlot   focusedSetting = iota
	focusMinLen
	focusMaxLen
	focusCount
)

type Model struct {
	state        state
	trainer      *xcross.Trainer
	scramble     xcross.Scramble
	solutions    []cube.Solution
	showSols     bool
	showSlotHint bool
	slot         *xcross.Slot // nil = random (all 4 slots)
	rotation     xcross.Rotation
	minLen       int
	maxLen       int
	focused      focusedSetting
	err          error
	spinner      spinner.Model
	width        int
	height       int
}

type tablesReadyMsg struct {
	trainer *xcross.Trainer
}

type scrambleReadyMsg struct {
	scramble  xcross.Scramble
	solutions []cube.Solution
}

type errMsg struct{ err error }

func New() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF8C00"))

	return Model{
		state:        stateLoading,
		slot:         nil,
		rotation:     xcross.RotZ2,
		minLen:       3,
		maxLen:       10,
		showSlotHint: true,
		spinner:      s,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadTables())
}

func (m Model) buildTrainerOpts() []xcross.Option {
	opts := []xcross.Option{
		xcross.WithRotation(m.rotation),
		xcross.WithMinLength(m.minLen),
		xcross.WithMaxLength(m.maxLen),
	}
	if m.slot != nil {
		opts = append(opts, xcross.WithSlot(*m.slot))
	}
	return opts
}

func (m Model) loadTables() tea.Cmd {
	opts := m.buildTrainerOpts()
	return func() tea.Msg {
		t, err := xcross.New(opts...)
		if err != nil {
			return errMsg{err}
		}
		return tablesReadyMsg{trainer: t}
	}
}

func (m Model) generateScramble() tea.Cmd {
	trainer := m.trainer
	return func() tea.Msg {
		scramble, err := trainer.GenerateScramble()
		if err != nil {
			return errMsg{err}
		}
		sols, err := trainer.Solve(scramble)
		if err != nil {
			return errMsg{err}
		}
		return scrambleReadyMsg{scramble: scramble, solutions: sols}
	}
}
