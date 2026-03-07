package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/govind/swoosh/internal/aws"
)

// --- Styles ---
var (
	// Pallete
	primaryColor   = lipgloss.Color("63")  // Purple-ish blue
	secondaryColor = lipgloss.Color("86")  // Cyan/Aqua
	subtleColor    = lipgloss.Color("241") // Grey
	accentColor    = lipgloss.Color("205") // Pink
	textColor      = lipgloss.Color("252") // White-ish

	// Layout
	docStyle = lipgloss.NewStyle().Margin(1, 2)

	// List Styles
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			MarginBottom(1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2).
			Foreground(textColor)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(secondaryColor).
				Bold(true).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(accentColor)

	footerStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			MarginTop(1)

	// Form Styles
	focusedStyle = lipgloss.NewStyle().Foreground(secondaryColor)
	blurredStyle = lipgloss.NewStyle().Foreground(subtleColor)
	cursorStyle  = focusedStyle.Copy()
	noStyle      = lipgloss.NewStyle()

	focusedButton = focusedStyle.Copy().Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurredStyle.Render("Submit"))
)

type State int

const (
	StateList State = iota
	StateForm
)

type Model struct {
	state    State
	list     []aws.Profile
	cursor   int
	Selected *aws.Profile
	quitting bool
	err      error

	// Form specific
	inputs     []textinput.Model
	focusIndex int
}

func initialInputs() []textinput.Model {
	inputs := make([]textinput.Model, 11)

	var t textinput.Model

	for i := range inputs {
		t = textinput.New()
		t.Cursor.Style = cursorStyle
		t.CharLimit = 64

		switch i {
		case 0:
			t.Placeholder = "Profile Name"
			t.Focus()
			t.PromptStyle = focusedStyle
			t.TextStyle = focusedStyle
		case 1:
			t.Placeholder = "Access Key ID"
			t.CharLimit = 20
		case 2:
			t.Placeholder = "Secret Access Key"
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '•'
		case 3:
			t.Placeholder = "Region (default: us-east-1)"
		case 4:
			t.Placeholder = "Output Format (default: json)"
		case 5:
			t.Placeholder = "MFA Serial/ARN (optional)"
		case 6:
			t.Placeholder = "SSO Start URL (optional)"
		case 7:
			t.Placeholder = "SSO Region (optional)"
		case 8:
			t.Placeholder = "SSO Account ID (optional)"
		case 9:
			t.Placeholder = "SSO Role Name (optional)"
		case 10:
			t.Placeholder = "SSO Session (optional)"
		}

		inputs[i] = t
	}

	return inputs
}

func initialInputsWithProfile(p *aws.Profile) []textinput.Model {
	inputs := initialInputs()
	inputs[0].SetValue(p.Name)
	inputs[1].SetValue(p.AccessKeyID)
	inputs[2].SetValue(p.SecretAccessKey)
	inputs[3].SetValue(p.Region)
	inputs[4].SetValue(p.Output)
	inputs[5].SetValue(p.MFASerial)
	inputs[6].SetValue(p.SSOStartURL)
	inputs[7].SetValue(p.SSORegion)
	inputs[8].SetValue(p.SSOAccountID)
	inputs[9].SetValue(p.SSORoleName)
	inputs[10].SetValue(p.SSOSession)
	return inputs
}

func NewModel(profiles []aws.Profile) Model {
	m := Model{
		state:  StateList,
		list:   profiles,
		inputs: initialInputs(),
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}

	if m.state == StateList {
		return m.updateList(msg)
	}
	return m.updateForm(msg)
}

func (m Model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.list) {
				m.cursor++
			}
		case "enter", " ":
			if m.cursor == len(m.list) {
				m.state = StateForm
				return m, nil
			}
			m.Selected = &m.list[m.cursor]
			return m, tea.Quit
		case "e":
			if m.cursor < len(m.list) {
				m.inputs = initialInputsWithProfile(&m.list[m.cursor])
				m.state = StateForm
				return m, nil
			}
		}
	}
	return m, nil
}

func (m Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.state = StateList
			m.inputs = initialInputs()
			return m, nil
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			if s == "enter" && m.focusIndex == len(m.inputs) {
				// Submit form
				p := aws.Profile{
					Name:            m.inputs[0].Value(),
					AccessKeyID:     m.inputs[1].Value(),
					SecretAccessKey: m.inputs[2].Value(),
					Region:          m.inputs[3].Value(),
					Output:          m.inputs[4].Value(),
					MFASerial:       m.inputs[5].Value(),
					SSOStartURL:     m.inputs[6].Value(),
					SSORegion:       m.inputs[7].Value(),
					SSOAccountID:    m.inputs[8].Value(),
					SSORoleName:     m.inputs[9].Value(),
					SSOSession:      m.inputs[10].Value(),
				}
				if p.Region == "" {
					p.Region = "us-east-1"
				}
				if p.Output == "" {
					p.Output = "json"
				}

				if err := aws.SaveProfile(&p); err != nil {
					m.err = err
					return m, tea.Quit
				}

				profiles, _ := aws.LoadProfiles()
				m.list = profiles
				m.state = StateList
				m.inputs = initialInputs()
				return m, nil
			}

			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			if m.focusIndex > len(m.inputs) {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = len(m.inputs)
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := 0; i <= len(m.inputs)-1; i++ {
				if i == m.focusIndex {
					cmds[i] = m.inputs[i].Focus()
					m.inputs[i].PromptStyle = focusedStyle
					m.inputs[i].TextStyle = focusedStyle
				} else {
					m.inputs[i].Blur()
					m.inputs[i].PromptStyle = noStyle
					m.inputs[i].TextStyle = noStyle
				}
			}

			return m, tea.Batch(cmds...)
		}
	}

	cmd := m.updateInputs(msg)

	return m, cmd
}

func (m *Model) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	var content string
	if m.state == StateForm {
		content = m.formView()
	} else {
		content = m.listView()
	}
	return docStyle.Render(content)
}

func (m Model) listView() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("AWS Profiles"))
	s.WriteString("\n")

	for i, choice := range m.list {
		txt := fmt.Sprintf("%s", choice.Name)
		if choice.Region != "" {
			txt += fmt.Sprintf(" (%s)", choice.Region)
		}

		if m.cursor == i {
			s.WriteString(selectedItemStyle.Render(txt))
		} else {
			s.WriteString(itemStyle.Render(txt))
		}
		s.WriteString("\n")
	}

	// Add "Add Profile" option
	txt := "+ Add New Profile"
	if m.cursor == len(m.list) {
		s.WriteString(selectedItemStyle.Render(txt))
	} else {
		s.WriteString(itemStyle.Render(txt))
	}
	s.WriteString("\n")

	s.WriteString(footerStyle.Render("↑/↓: navigate • e: edit • enter: select • q: quit"))
	return s.String()
}

func (m Model) formView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Add/Edit Profile"))
	b.WriteString("\n\n")

	b.WriteString(lipgloss.NewStyle().Foreground(subtleColor).Render("--- IAM/MFA Settings ---"))
	b.WriteString("\n")
	for i := 0; i < 6; i++ {
		b.WriteString(m.inputs[i].View())
		b.WriteRune('\n')
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(subtleColor).Render("--- SSO Settings ---"))
	b.WriteString("\n")
	for i := 6; i < len(m.inputs); i++ {
		b.WriteString(m.inputs[i].View())
		b.WriteRune('\n')
	}

	button := &blurredButton
	if m.focusIndex == len(m.inputs) {
		button = &focusedButton
	}
	fmt.Fprintf(&b, "\n%s\n\n", *button)

	b.WriteString(footerStyle.Render("esc: cancel • tab: next • enter: submit"))

	return b.String()
}
