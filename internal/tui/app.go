package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/tui/xcrossui"
)

type screen int

const (
	screenMenu screen = iota
	screenXCross
)

var menuItems = []string{
	"XCross Trainer",
}

var (
	menuTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF8C00")).
			MarginBottom(1)

	menuItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			PaddingLeft(2)

	menuSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00D000")).
				Bold(true).
				PaddingLeft(2)

	menuHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555")).
			MarginTop(1)
)

type App struct {
	screen      screen
	cursor      int
	xcross      xcrossui.Model
	xcrossInited bool
	width       int
	height      int
}

func NewApp() App {
	return App{
		screen: screenMenu,
		cursor: 0,
	}
}

func (a App) Init() tea.Cmd {
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
	}

	switch a.screen {
	case screenMenu:
		return a.updateMenu(msg)
	case screenXCross:
		return a.updateXCross(msg)
	}

	return a, nil
}

func (a App) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		case "up", "k":
			if a.cursor > 0 {
				a.cursor--
			}
		case "down", "j":
			if a.cursor < len(menuItems)-1 {
				a.cursor++
			}
		case "enter":
			return a.selectMenuItem()
		}
	}
	return a, nil
}

func (a App) selectMenuItem() (tea.Model, tea.Cmd) {
	switch a.cursor {
	case 0:
		a.screen = screenXCross
		if !a.xcrossInited {
			a.xcross = xcrossui.New()
			a.xcrossInited = true
			return a, a.xcross.Init()
		}
		return a, nil
	}
	return a, nil
}

func (a App) updateXCross(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(xcrossui.BackToMenuMsg); ok {
		a.screen = screenMenu
		return a, nil
	}

	var cmd tea.Cmd
	a.xcross, cmd = a.xcross.Update(msg)
	return a, cmd
}

func (a App) View() string {
	switch a.screen {
	case screenMenu:
		return a.viewMenu()
	case screenXCross:
		return a.xcross.View()
	}
	return ""
}

func (a App) viewMenu() string {
	var sb strings.Builder

	sb.WriteString(menuTitleStyle.Render("Rubik's Cube Trainers"))
	sb.WriteByte('\n')
	sb.WriteByte('\n')

	for i, item := range menuItems {
		if i == a.cursor {
			sb.WriteString(menuSelectedStyle.Render(fmt.Sprintf("> %s", item)))
		} else {
			sb.WriteString(menuItemStyle.Render(fmt.Sprintf("  %s", item)))
		}
		sb.WriteByte('\n')
	}

	sb.WriteByte('\n')
	sb.WriteString(menuHelpStyle.Render("j/k or arrows: navigate | enter: select | q: quit"))
	sb.WriteByte('\n')

	return sb.String()
}
