package tui

import (
	"time"

	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Define the different views (steps) in the wizard
type step int

const (
	stepWelcome step = iota
	stepInput
	stepSelect
	stepFeatures
	stepConfirm
	stepGenerating
	stepDone
)

// Model holds the state of the app
type Model struct {
	step          step
	cursor        int
	project       string
	module        string
	stack         string
	err           error
	inputs        []textinput.Model
	focusIdx      int
	stackList     list.Model
	featureKeys   []string
	features      map[string]bool
	featureIdx    int // current selection index
	validationErr string
}

type item string

func (i item) Title() string       { return string(i) }
func (i item) Description() string { return "" }
func (i item) FilterValue() string { return string(i) }

var stacks = []list.Item{
	item("Fiber"),
	item("Gin"),
}

// InitialModel creates the base model
func NewModel() Model {
	projectInput := textinput.New()
	projectInput.Placeholder = "Project Name"
	projectInput.Focus()
	projectInput.CharLimit = 64
	projectInput.Width = 30

	moduleInput := textinput.New()
	moduleInput.Placeholder = "Module Path (e.g. github.com/user/repo)"
	moduleInput.CharLimit = 100
	moduleInput.Width = 40

	l := list.New(stacks, list.NewDefaultDelegate(), 40, 6)
	l.Title = "Choose a Go stack"

	features := map[string]bool{
		"JWT Auth":    false,
		"User Module": false,
		"PostgreSQL":  false,
		"MongoDB":     false,
	}
	featureKeys := []string{"JWT Auth", "User Module", "PostgreSQL", "MongoDB"}

	return Model{
		step:          stepWelcome,
		inputs:        []textinput.Model{projectInput, moduleInput},
		stackList:     l,
		features:      features,
		featureKeys:   featureKeys,
		validationErr: "",
	}
}

// Init is the Bubble Tea init function
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles key presses and state transitions
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case string:
		if msg == "generation-done" && m.step == stepGenerating {
			m.step = stepDone
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			switch m.step {
			case stepWelcome:
				m.step = stepInput

			case stepInput:
				m.project = m.inputs[0].Value()
				m.module = m.inputs[1].Value()

				if m.project == "" || m.module == "" {
					m.validationErr = "Project name and Module path are required"
					return m, nil
				}

				m.validationErr = ""
				m.step = stepSelect

			case stepSelect:
				if i, ok := m.stackList.SelectedItem().(item); ok {
					m.stack = string(i)
					m.step = stepFeatures
				}

			case stepFeatures:
				m.step = stepConfirm // or stepGenerating

			case stepConfirm:
				m.step = stepGenerating
				// Pass all the collected data to the generator
				// Now includes stack selection and feature flags
				go func() {
					err := generator.Generate(m.module, m.project, m.stack, m.features)
					if err != nil {
						// Handle error - you might want to add error handling to your model
						// For now, we'll just log it or add it to the model's err field
						m.err = err
					}
				}()

				// Return a command that will trigger completion after some time
				return m, tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
					return "generation-done"
				})
			}
		}

		// Handle navigation and toggling in stepFeatures
		if m.step == stepFeatures {
			switch msg.String() {
			case "up":
				if m.featureIdx > 0 {
					m.featureIdx--
				}
			case "down":
				if m.featureIdx < len(m.featureKeys)-1 {
					m.featureIdx++
				}
			case " ":
				key := m.featureKeys[m.featureIdx]
				// If user toggles PostgreSQL or MongoDB, disable the other
				if key == "PostgreSQL" {
					m.features["PostgreSQL"] = true
					m.features["MongoDB"] = false
				} else if key == "MongoDB" {
					m.features["MongoDB"] = true
					m.features["PostgreSQL"] = false
				} else {
					m.features[key] = !m.features[key]
				}
			}
			return m, nil
		}

		// Navigation logic for input view
		if m.step == stepInput {
			switch msg.String() {
			case "tab", "shift+tab", "up", "down":
				if msg.String() == "up" || msg.String() == "shift+tab" {
					m.focusIdx--
				} else {
					m.focusIdx++
				}

				if m.focusIdx >= len(m.inputs) {
					m.focusIdx = 0
				} else if m.focusIdx < 0 {
					m.focusIdx = len(m.inputs) - 1
				}

				cmds := make([]tea.Cmd, len(m.inputs))
				for i := range m.inputs {
					if i == m.focusIdx {
						m.inputs[i].Focus()
						m.inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
						m.inputs[i].TextStyle = lipgloss.NewStyle().Bold(true)
					} else {
						m.inputs[i].Blur()
					}
				}
				return m, tea.Batch(cmds...)
			}
		}
	}

	// Update focused inputs
	if m.step == stepInput {
		cmds := make([]tea.Cmd, len(m.inputs))
		for i := range m.inputs {
			m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
		}
		return m, tea.Batch(cmds...)
	}

	// Update stack list
	if m.step == stepSelect {
		var cmd tea.Cmd
		m.stackList, cmd = m.stackList.Update(msg)
		return m, cmd
	}

	return m, nil
}
