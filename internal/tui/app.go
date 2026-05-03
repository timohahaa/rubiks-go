package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/internal/tui/theme"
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
	menuBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Gray).
			Padding(1, 3)

	menuItemStyle = lipgloss.NewStyle().
			Foreground(theme.LightGray)

	menuSelectedStyle = lipgloss.NewStyle().
				Foreground(theme.Green).
				Bold(true)
)

type App struct {
	screen       screen
	cursor       int
	xcross       xcrossui.Model
	xcrossInited bool
	width        int
	height       int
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
	var content string
	switch a.screen {
	case screenMenu:
		content = a.viewMenu()
	case screenXCross:
		content = a.xcross.View()
	}
	return theme.Container(a.width, a.height, content)
}

func (a App) viewMenu() string {
	var sb strings.Builder

	sb.WriteString(theme.Title.Render("Rubik's Cube Trainers"))
	sb.WriteByte('\n')

	for i, item := range menuItems {
		if i == a.cursor {
			sb.WriteString(menuSelectedStyle.Render(fmt.Sprintf("▸ %s", item)))
		} else {
			sb.WriteString(menuItemStyle.Render(fmt.Sprintf("  %s", item)))
		}
		sb.WriteByte('\n')
	}

	boxed := menuBoxStyle.Render(sb.String())

	help := theme.Help.Render("j/k or arrows: navigate | enter: select | q: quit")

	return lipgloss.JoinVertical(lipgloss.Center, boxed, help)
}
