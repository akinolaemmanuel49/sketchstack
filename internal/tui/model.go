package tui

import (
	"github.com/akinolaemmanuel49/sketchstack/internal/generator"
	"github.com/akinolaemmanuel49/sketchstack/internal/registry"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type step int

const (
	stepWelcome step = iota
	stepLang
	stepFramework
	stepInput
	stepDatabase
	stepDriver
	stepFeatures
	stepConfirm
	stepGenerating
	stepDone
)

type listItem struct {
	id   string
	name string
	desc string
}

func (i listItem) Title() string       { return i.name }
func (i listItem) Description() string { return i.desc }
func (i listItem) FilterValue() string { return i.name + " " + i.id }

type toggleItem struct {
	id       string
	label    string
	isOption bool // stack option (async/pydantic/drf) vs feature (auth/user/docker)
}

// Model holds the state of the TUI wizard.
type Model struct {
	step step

	languages []registry.LanguageSpec
	langSpec  registry.LanguageSpec
	fwSpec    registry.FrameworkSpec

	langList   list.Model
	fwList     list.Model
	dbList     list.Model
	driverList list.Model

	project string
	module  string
	db      string
	driver  string

	inputs        []textinput.Model
	focusIdx      int
	validationErr string

	toggles     []toggleItem
	toggleState map[string]bool
	toggleIdx   int

	err error
}

// NewModel creates the initial TUI wizard model.
func NewModel() Model {
	langs := registry.AllLanguages()
	langItems := make([]list.Item, 0, len(langs))
	for _, l := range langs {
		langItems = append(langItems, listItem{id: l.ID, name: l.Name, desc: l.Description})
	}
	langList := list.New(langItems, list.NewDefaultDelegate(), 54, 10)
	langList.Title = "Select a Language"
	langList.SetShowStatusBar(false)

	dbItems := []list.Item{
		listItem{id: registry.DBNone, name: "None", desc: "No external database (in-memory store if User module enabled)"},
		listItem{id: registry.DBPostgres, name: "PostgreSQL", desc: "Relational SQL database"},
		listItem{id: registry.DBMongo, name: "MongoDB", desc: "Document NoSQL database"},
	}
	dbList := list.New(dbItems, list.NewDefaultDelegate(), 54, 10)
	dbList.Title = "Select a Database"
	dbList.SetShowStatusBar(false)

	projectInput := textinput.New()
	projectInput.Placeholder = "my-backend-app"
	projectInput.Focus()
	projectInput.CharLimit = 64
	projectInput.Width = 40

	moduleInput := textinput.New()
	moduleInput.Placeholder = "github.com/username/my-backend-app"
	moduleInput.CharLimit = 100
	moduleInput.Width = 45

	return Model{
		step:        stepWelcome,
		languages:   langs,
		langList:    langList,
		dbList:      dbList,
		db:          registry.DBNone,
		inputs:      []textinput.Model{projectInput, moduleInput},
		toggleState: make(map[string]bool),
	}
}

type generationResultMsg struct {
	err error
}

// Init is the Bubble Tea init function.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles key presses and state transitions.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case generationResultMsg:
		m.step = stepDone
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.step != stepInput {
				return m, tea.Quit
			}

		case "enter":
			switch m.step {
			case stepWelcome:
				m.step = stepLang
				return m, nil

			case stepLang:
				if it, ok := m.langList.SelectedItem().(listItem); ok {
					lang, _ := registry.GetLanguage(it.id)
					m.langSpec = lang
					fwItems := make([]list.Item, 0, len(lang.Frameworks))
					for _, fw := range lang.Frameworks {
						fwItems = append(fwItems, listItem{id: fw.ID, name: fw.Name, desc: fw.Description})
					}
					fwList := list.New(fwItems, list.NewDefaultDelegate(), 54, 12)
					fwList.Title = "Select a " + lang.Name + " Framework"
					fwList.SetShowStatusBar(false)
					m.fwList = fwList
					m.step = stepFramework
				}
				return m, nil

			case stepFramework:
				if it, ok := m.fwList.SelectedItem().(listItem); ok {
					fw, _ := registry.GetFramework(m.langSpec.ID, it.id)
					m.fwSpec = fw
					m.focusIdx = 0
					m.inputs[0].Focus()
					m.inputs[1].Blur()
					m.validationErr = ""
					m.step = stepInput
				}
				return m, nil

			case stepInput:
				m.project = m.inputs[0].Value()
				m.module = m.inputs[1].Value()
				if m.project == "" {
					m.validationErr = "Project name is required"
					return m, nil
				}
				if m.langSpec.NeedsModulePath && m.module == "" {
					m.validationErr = "Module path is required for Go projects"
					return m, nil
				}
				m.validationErr = ""
				m.step = stepDatabase
				return m, nil

			case stepDatabase:
				if it, ok := m.dbList.SelectedItem().(listItem); ok {
					m.db = it.id
					if m.db == registry.DBNone {
						m.driver = ""
						m.initToggles()
						m.step = stepFeatures
					} else {
						drivers := registry.ValidDrivers(m.langSpec.ID, m.fwSpec.ID, m.db)
						dItems := make([]list.Item, 0, len(drivers))
						for _, d := range drivers {
							dItems = append(dItems, listItem{id: d.ID, name: d.Name, desc: d.Description})
						}
						dList := list.New(dItems, list.NewDefaultDelegate(), 58, 10)
						dList.Title = "Select Driver / ORM"
						dList.SetShowStatusBar(false)
						m.driverList = dList
						m.step = stepDriver
					}
				}
				return m, nil

			case stepDriver:
				if it, ok := m.driverList.SelectedItem().(listItem); ok {
					m.driver = it.id
					m.initToggles()
					m.step = stepFeatures
				}
				return m, nil

			case stepFeatures:
				m.step = stepConfirm
				return m, nil

			case stepConfirm:
				m.step = stepGenerating
				cfg := m.buildProjectConfig()
				return m, func() tea.Msg {
					_, err := generator.Generate(cfg)
					return generationResultMsg{err: err}
				}
			}
		}

		if m.step == stepFeatures {
			switch msg.String() {
			case "up":
				if m.toggleIdx > 0 {
					m.toggleIdx--
				}
			case "down":
				if m.toggleIdx < len(m.toggles)-1 {
					m.toggleIdx++
				}
			case " ":
				if len(m.toggles) > 0 {
					t := m.toggles[m.toggleIdx]
					m.toggleState[t.id] = !m.toggleState[t.id]
					if t.id == registry.FeatureAuth && m.toggleState[t.id] {
						m.toggleState[registry.FeatureUser] = true
					}
				}
			}
			return m, nil
		}

		if m.step == stepInput {
			inputCount := 1
			if m.langSpec.NeedsModulePath {
				inputCount = 2
			}
			switch msg.String() {
			case "tab", "shift+tab", "up", "down":
				if inputCount > 1 {
					if msg.String() == "up" || msg.String() == "shift+tab" {
						m.focusIdx--
					} else {
						m.focusIdx++
					}
					if m.focusIdx >= inputCount {
						m.focusIdx = 0
					} else if m.focusIdx < 0 {
						m.focusIdx = inputCount - 1
					}
					for i := 0; i < inputCount; i++ {
						if i == m.focusIdx {
							m.inputs[i].Focus()
							m.inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
							m.inputs[i].TextStyle = lipgloss.NewStyle().Bold(true)
						} else {
							m.inputs[i].Blur()
						}
					}
				}
				return m, nil
			}
		}
	}

	switch m.step {
	case stepLang:
		var cmd tea.Cmd
		m.langList, cmd = m.langList.Update(msg)
		return m, cmd
	case stepFramework:
		var cmd tea.Cmd
		m.fwList, cmd = m.fwList.Update(msg)
		return m, cmd
	case stepDatabase:
		var cmd tea.Cmd
		m.dbList, cmd = m.dbList.Update(msg)
		return m, cmd
	case stepDriver:
		var cmd tea.Cmd
		m.driverList, cmd = m.driverList.Update(msg)
		return m, cmd
	case stepInput:
		inputCount := 1
		if m.langSpec.NeedsModulePath {
			inputCount = 2
		}
		cmds := make([]tea.Cmd, inputCount)
		for i := 0; i < inputCount; i++ {
			m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
		}
		return m, tea.Batch(cmds...)
	}

	return m, nil
}

func (m *Model) initToggles() {
	m.toggles = nil
	m.toggleState = make(map[string]bool)
	m.toggleIdx = 0

	for _, f := range registry.AllFeatures() {
		m.toggles = append(m.toggles, toggleItem{
			id:       f.ID,
			label:    f.Name + " — " + f.Description,
			isOption: false,
		})
		m.toggleState[f.ID] = false
	}
	for _, opt := range m.fwSpec.Options {
		m.toggles = append(m.toggles, toggleItem{
			id:       opt.ID,
			label:    opt.Name + " — " + opt.Description,
			isOption: true,
		})
		m.toggleState[opt.ID] = opt.Default
	}
}

func (m Model) buildProjectConfig() *generator.ProjectConfig {
	features := make(map[string]bool)
	for _, t := range m.toggles {
		if !t.isOption && m.toggleState[t.id] {
			features[t.id] = true
		}
	}
	return &generator.ProjectConfig{
		ProjectName: m.project,
		ModulePath:  m.module,
		Language:    m.langSpec.ID,
		Framework:   m.fwSpec.ID,
		Database:    m.db,
		Driver:      m.driver,
		Async:       m.toggleState["async"],
		Pydantic:    m.toggleState["pydantic"],
		DRF:         m.toggleState["drf"],
		Features:    features,
	}
}
