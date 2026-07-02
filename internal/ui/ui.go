package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle	= lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4")).MarginBottom(1)
	agentStyle	= lipgloss.NewStyle().Foreground(lipgloss.Color("#2EE2A6")).Bold(true)
	toolStyle	= lipgloss.NewStyle().Foreground(lipgloss.Color("#F472B6")).Italic(true)
	errorStyle	= lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444"))
	promptStyle	= lipgloss.NewStyle().Foreground(lipgloss.Color("#EAB308")).Bold(true)
	asciiStyle	= lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Bold(true)
)

const asciiArt = `
   ____      _               _                    _   
  / ___|   _| |__   ___ _ __/ \   __ _  ___ _ __ | |_ 
 | |  | | | | '_ \ / _ \ '__/ _ \ / _` + "`" + ` |/ _ \ '_ \| __|
 | |__| |_| | |_) |  __/ | / ___ \ (_| |  __/ | | | |_ 
  \____\__, |_.__/ \___|_|/_/   \_\__, |\___|_| |_|\__|
       |___/                      |___/               
`

type ConfirmationReqMsg struct {
	ToolName	string
	Args		map[string]any
	ReplyChan	chan bool
}

type Model struct {
	Bridge		*RunnerBridge
	Input		string
	Log		[]string
	Viewport	viewport.Model
	Thinking	bool
	Confirming	bool
	PendingConfirm	*ConfirmationReqMsg
	Done		bool
	width		int
	height		int
	ready		bool
}

func NewModel(bridge *RunnerBridge) Model {
	return Model{
		Bridge:	bridge,
		Log:	[]string{},
	}
}

func (m *Model) updateViewportContent() {
	var b strings.Builder
	b.WriteString(asciiStyle.Render(asciiArt))
	b.WriteString("\n")

	w := m.width
	if w <= 0 {
		w = 80
	}

	wrapStyle := lipgloss.NewStyle().Width(w)

	for _, l := range m.Log {
		b.WriteString(wrapStyle.Render(l) + "\n")
	}
	m.Viewport.SetContent(b.String())
	m.Viewport.GotoBottom()
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		inputHeight := 2
		if !m.ready {
			m.Viewport = viewport.New(msg.Width, msg.Height-inputHeight)
			m.ready = true
		} else {
			m.Viewport.Width = msg.Width
			m.Viewport.Height = msg.Height - inputHeight
		}
		m.updateViewportContent()

	case tea.MouseMsg:

	case tea.KeyMsg:
		if m.Confirming {
			switch msg.String() {
			case "y", "Y":
				m.Log = append(m.Log, promptStyle.Render("User approved tool execution."))
				m.updateViewportContent()
				m.PendingConfirm.ReplyChan <- true
				m.Confirming = false
				m.PendingConfirm = nil
			case "n", "N":
				m.Log = append(m.Log, errorStyle.Render("User denied tool execution."))
				m.updateViewportContent()
				m.PendingConfirm.ReplyChan <- false
				m.Confirming = false
				m.PendingConfirm = nil
			case "ctrl+c":
				return m, tea.Quit
			}

		} else if m.Thinking {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}

		} else {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "enter":
				if strings.TrimSpace(m.Input) == "exit" {
					return m, tea.Quit
				}
				if strings.TrimSpace(m.Input) != "" {
					m.Log = append(m.Log, lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Render("> "+m.Input))
					m.updateViewportContent()
					m.Bridge.RunAgent(m.Input, "cli-session")
					m.Input = ""
					m.Thinking = true
				}
			case "backspace":
				if len(m.Input) > 0 {
					m.Input = m.Input[:len(m.Input)-1]
				}
			case "up", "down", "pgup", "pgdown":

			default:

				if len(msg.String()) == 1 {
					m.Input += msg.String()
				}
			}
		}

	case EventMsg:
		ev := msg.Event

		if ev.Author != "" && ev.Content != nil && len(ev.Content.Parts) > 0 {
			updated := false
			for _, p := range ev.Content.Parts {
				if p.Text != "" {
					m.Log = append(m.Log, agentStyle.Render(fmt.Sprintf("[%s] ", ev.Author))+p.Text)
					updated = true
				}
				if p.FunctionCall != nil {
					m.Log = append(m.Log, toolStyle.Render(fmt.Sprintf("[Tool Invocation] Agent wants to call %s", p.FunctionCall.Name)))
					updated = true
				}
			}
			if updated {
				m.updateViewportContent()
			}
		}

	case RunFinishedMsg:
		m.Thinking = false

	case ConfirmationReqMsg:
		m.Confirming = true
		m.PendingConfirm = &msg
		argsStr := fmt.Sprintf("%v", msg.Args)
		m.Log = append(m.Log, promptStyle.Render(fmt.Sprintf("[CONFIRMATION REQUIRED] Agent wants to execute: '%s' with args %s. Allow? (y/n):", msg.ToolName, argsStr)))
		m.updateViewportContent()

	case ErrorMsg:
		m.Log = append(m.Log, errorStyle.Render(fmt.Sprintf("Error: %v", msg.Err)))
		m.Thinking = false
		m.updateViewportContent()
	}

	var cmd tea.Cmd
	m.Viewport, cmd = m.Viewport.Update(msg)
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	var b strings.Builder
	b.WriteString(m.Viewport.View())
	b.WriteString("\n")

	if m.Confirming {
		b.WriteString(promptStyle.Render("Waiting for approval (y/n)..."))
	} else if m.Thinking {
		b.WriteString(agentStyle.Render("Agent is thinking..."))
	} else {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#A3A3A3")).Render("Enter prompt: ") + m.Input)
		b.WriteString(lipgloss.NewStyle().Blink(true).Render("█"))
	}

	return b.String()
}
