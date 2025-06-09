package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the UI
func (m Model) View() string {
	switch m.step {
	case stepWelcome:
		return welcomeView()
	case stepInput:
		return inputView(m)
	case stepSelect:
		return selectView(m)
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

// Simple welcome screen
func welcomeView() string {
	style := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("63"))
	return style.Render("Welcome to SketchStack CLI!\nPress Enter to begin...")
}

func inputView(m Model) string {
	style := lipgloss.NewStyle().Margin(1, 2).Foreground(lipgloss.Color("69"))
	inputs := ""
	for _, input := range m.inputs {
		inputs += input.View() + "\n"
	}
	footer := "\nTab/Shift+Tab to switch • Enter to continue"
	errorMsg := ""
	if m.validationErr != "" {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
		errorMsg = "\n" + errorStyle.Render(m.validationErr)
	}
	return style.Render("Enter project details:\n\n" + inputs + footer + errorMsg)
}

func selectView(m Model) string {
	style := lipgloss.NewStyle().Margin(1, 2)
	return style.Render("Choose your Golang stack:\n\n" + m.stackList.View() + "\nPress Enter to confirm")
}

func featuresView(m Model) string {
	var b strings.Builder
	style := lipgloss.NewStyle().Margin(1, 2).Foreground(lipgloss.Color("33")).Bold(true)

	b.WriteString("Select features (press Space to toggle, Enter to continue):\n\n")

	for i, key := range m.featureKeys {
		checked := "[ ]"
		if m.features[key] {
			checked = "[x]"
		}

		cursor := "  "
		if i == m.featureIdx {
			cursor = "➤ "
		}

		line := fmt.Sprintf("%s%s %s\n", cursor, checked, key)
		b.WriteString(line)
	}

	return style.Render(b.String())
}

func confirmView(m Model) string {
	style := lipgloss.NewStyle().Margin(1, 2)

	out := "Review your configuration:\n\n"
	out += "Project: " + m.project + "\n"
	out += "Module: " + m.module + "\n"
	out += "Stack: " + m.stack + "\n\n"
	out += "Features:\n"
	for _, key := range m.featureKeys {
		if m.features[key] {
			out += "  • " + key + "\n"
		}
	}

	out += "\nPress Enter to generate, or q to quit."
	return style.Render(out)
}

func generatingView() string {
	style := lipgloss.NewStyle().Margin(1, 2).Bold(true).Foreground(lipgloss.Color("63"))
	return style.Render("\nGenerating project structure...\n")
}

func doneView(m Model) string {
	successStyle := lipgloss.NewStyle().
		Margin(1, 2).
		Bold(true).
		Foreground(lipgloss.Color("34")) // Green-blue

	errorStyle := lipgloss.NewStyle().
		Margin(1, 2).
		Bold(true).
		Foreground(lipgloss.Color("9")) // Bright red

	if m.err != nil {
		out := "❌ Project generation failed: "
		out += m.err.Error()
		out += ".\nPress q to exit."
		return errorStyle.Render(out)
	}

	return successStyle.Render("✅ Project generated successfully!\nPress q to exit.")
}
