package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the current wizard step.
func (m Model) View() string {
	switch m.step {
	case stepWelcome:
		return welcomeView()
	case stepLang:
		return lipgloss.NewStyle().Margin(1, 2).Render(m.langList.View() + "\nPress Enter to continue")
	case stepFramework:
		return lipgloss.NewStyle().Margin(1, 2).Render(m.fwList.View() + "\nPress Enter to continue")
	case stepInput:
		return inputView(m)
	case stepDatabase:
		return lipgloss.NewStyle().Margin(1, 2).Render(m.dbList.View() + "\nPress Enter to continue")
	case stepDriver:
		return lipgloss.NewStyle().Margin(1, 2).Render(m.driverList.View() + "\nPress Enter to continue")
	case stepFeatures:
		return featuresView(m)
	case stepConfirm:
		return confirmView(m)
	case stepGenerating:
		return generatingView()
	case stepDone:
		return doneView(m)
	default:
		return "\nUnknown step. Press q to quit."
	}
}

func welcomeView() string {
	style := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("63"))
	return style.Render("Welcome to SketchStack CLI!\nMulti-language backend scaffolder\n\nPress Enter to begin...")
}

func inputView(m Model) string {
	style := lipgloss.NewStyle().Margin(1, 2).Foreground(lipgloss.Color("69"))
	inputs := "Project Name:\n" + m.inputs[0].View() + "\n"
	if m.langSpec.NeedsModulePath {
		inputs += "\nGo Module Path:\n" + m.inputs[1].View() + "\n"
	}
	footer := "\nTab to switch • Enter to continue"
	errorMsg := ""
	if m.validationErr != "" {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
		errorMsg = "\n" + errorStyle.Render(m.validationErr)
	}
	return style.Render("Enter project details:\n\n" + inputs + footer + errorMsg)
}

func featuresView(m Model) string {
	var b strings.Builder
	style := lipgloss.NewStyle().Margin(1, 2).Foreground(lipgloss.Color("33"))

	b.WriteString("Select features & stack options (Space to toggle, Enter to continue):\n\n")
	for i, t := range m.toggles {
		checked := "[ ]"
		if m.toggleState[t.id] {
			checked = "[x]"
		}
		cursor := "  "
		if i == m.toggleIdx {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%s %s\n", cursor, checked, t.label))
	}
	return style.Render(b.String())
}

func confirmView(m Model) string {
	style := lipgloss.NewStyle().Margin(1, 2)
	var b strings.Builder
	b.WriteString("Review your configuration:\n\n")
	b.WriteString(fmt.Sprintf("Language:  %s\n", m.langSpec.Name))
	b.WriteString(fmt.Sprintf("Framework: %s\n", m.fwSpec.Name))
	b.WriteString(fmt.Sprintf("Project:   %s\n", m.project))
	if m.langSpec.NeedsModulePath {
		b.WriteString(fmt.Sprintf("Module:    %s\n", m.module))
	}
	b.WriteString(fmt.Sprintf("Database:  %s", m.db))
	if m.driver != "" {
		b.WriteString(fmt.Sprintf(" (%s)", m.driver))
	}
	b.WriteString("\n\nEnabled:\n")
	anyEnabled := false
	for _, t := range m.toggles {
		if m.toggleState[t.id] {
			b.WriteString("  - " + t.id + "\n")
			anyEnabled = true
		}
	}
	if !anyEnabled {
		b.WriteString("  (none)\n")
	}
	b.WriteString("\nPress Enter to generate, or q to quit.")
	return style.Render(b.String())
}

func generatingView() string {
	style := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("63"))
	return style.Render("\nGenerating project structure...\n")
}

func doneView(m Model) string {
	successStyle := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("34"))
	errorStyle := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("9"))

	if m.err != nil {
		return errorStyle.Render("❌ Project generation failed: " + m.err.Error() + "\nPress q to exit.")
	}
	return successStyle.Render("✅ Project generated successfully!\nPress q to exit.")
}
