package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/yourusername/charm-demo/internal/notes"
)

type model struct {
	name        string
	viewport    viewport.Model
	ready       bool
	spinner     spinner.Model
	progress    progress.Model
	textInput   textinput.Model
	noteTitle   textinput.Model
	noteInput   textinput.Model
	table       table.Model
	currentTab  int
	tabs        []string
	quitting    bool
	noteMgr     *notes.NoteManager
	notes       []*notes.Note
	selectedNote int
	showNoteForm bool
	showExportMenu bool
	noteError    string
	exportStatus string
}

var (
	// Colors
	primaryColor   = lipgloss.Color("#7D56F4")
	secondaryColor = lipgloss.Color("#2E8B57")
	successColor   = lipgloss.Color("#2E8B57")
	warningColor   = lipgloss.Color("#FFA500")
	errorColor     = lipgloss.Color("#FF0000")

	// Styles
	errorStyle   = lipgloss.NewStyle().Foreground(errorColor)
	successStyle = lipgloss.NewStyle().Foreground(successColor)

	headerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(primaryColor).
		MarginBottom(1)

	appStyle = lipgloss.NewStyle().
		Padding(2, 4)

	tabStyle = lipgloss.NewStyle().
		Padding(0, 1, 0, 1).
		MarginRight(2)

	activeTabStyle = tabStyle.Copy().
		Background(primaryColor).
		Foreground(lipgloss.Color("#FFFFFF"))

	inactiveTabStyle = tabStyle.Copy().
		Foreground(lipgloss.Color("#666666"))
)

func createTable() table.Model {
	columns := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Task", Width: 20},
		{Title: "Status", Width: 12},
		{Title: "Priority", Width: 10},
	}

	rows := []table.Row{
		{"1", "Implement authentication", "✅ Done", "High"},
		{"2", "Design UI components", "🔄 In Progress", "High"},
		{"3", "Write tests", "📝 Todo", "Medium"},
		{"4", "Documentation", "📝 Todo", "Low"},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(7),
	)

	// Styles
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(primaryColor).
		BorderBottom(true).
		Bold(false)

	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(primaryColor).
		Bold(false)

	t.SetStyles(s)

	return t
}

func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(primaryColor)

	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(40),
		progress.WithoutPercentage(),
	)

	ti := textinput.New()
	ti.Placeholder = "Enter your name..."
	ti.Focus()
	ti.CharLimit = 30
	ti.Width = 30
	ti.TextStyle = lipgloss.NewStyle().Foreground(primaryColor)
	ti.Prompt = "👋 "

	// Initialize note title input
	nt := textinput.New()
	nt.Placeholder = "Note Title"
	nt.CharLimit = 100
	nt.Width = 50

	// Initialize note content input
	ni := textinput.New()
	ni.Placeholder = "Enter your note here..."
	ni.CharLimit = 1000
	ni.Width = 50
	ni.Prompt = "│ "

	tabs := []string{"Dashboard", "Tasks", "Notes", "Settings"}

	// Initialize note manager
	noteMgr, err := notes.NewNoteManager()
	if err != nil {
		fmt.Printf("Error initializing note manager: %v\n", err)
		os.Exit(1)
	}

	// Load existing notes
	noteList, err := noteMgr.List()
	if err != nil {
		fmt.Printf("Error loading notes: %v\n", err)
	}

	return model{
		spinner:    s,
		progress:   p,
		textInput:  ti,
		noteTitle:  nt,
		noteInput:  ni,
		table:      createTable(),
		tabs:       tabs,
		currentTab: 0,
		noteMgr:    noteMgr,
		notes:      noteList,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			time.Sleep(1 * time.Second)
			return nil
		},
		tickCmd(),
	)
}

type tickMsg time.Time

type errMsg error

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case msg.Type == tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit

		case msg.Type == tea.KeyEsc:
			if m.showExportMenu {
				m.showExportMenu = false
				m.exportStatus = ""
			} else if m.showNoteForm {
				m.showNoteForm = false
				m.noteError = ""
			} else {
				m.quitting = true
				return m, tea.Quit
			}

		case msg.Type == tea.KeyEnter && m.currentTab == 0 && m.name == "":
			m.name = m.textInput.Value()
			m.textInput.Reset()

		case msg.Type == tea.KeyEnter && m.currentTab == 2 && m.showNoteForm:
			// Save note
			if m.noteTitle.Value() == "" {
				m.noteError = "Title cannot be empty"
				return m, nil
			}

			note := &notes.Note{
				Title:   m.noteTitle.Value(),
				Content: m.noteInput.Value(),
				Tags:    []string{"golang", "study"},
			}

			if err := m.noteMgr.Save(note); err != nil {
				m.noteError = err.Error()
				return m, nil
			}

			// Refresh notes list
			noteList, err := m.noteMgr.List()
			if err == nil {
				m.notes = noteList
			}

			// Reset form
			m.showNoteForm = false
			m.noteTitle.Reset()
			m.noteInput.Reset()

		case msg.Type == tea.KeyRunes && m.currentTab == 2 && !m.showNoteForm && !m.showExportMenu:
			switch string(msg.Runes) {
			case "n": // New note
				m.showNoteForm = true
				m.noteTitle.Focus()
			case "e": // Export note
				if len(m.notes) > 0 {
					m.showExportMenu = true
					m.exportStatus = ""
				}
			case "d": // Delete note
				if len(m.notes) > 0 && m.selectedNote >= 0 && m.selectedNote < len(m.notes) {
					note := m.notes[m.selectedNote]
					if err := m.noteMgr.Delete(note.ID); err != nil {
						m.noteError = "Failed to delete note: " + err.Error()
					} else {
						// Refresh notes list
						noteList, err := m.noteMgr.List()
						if err == nil {
							m.notes = noteList
							if m.selectedNote >= len(m.notes) {
								m.selectedNote = len(m.notes) - 1
							}
						}
					}
				}
			}

		case !m.showNoteForm && !m.showExportMenu && (msg.Type == tea.KeyRight || msg.Type == tea.KeyLeft || msg.Type == tea.KeyTab):
			// Only allow tab switching when not in forms
			if msg.Type == tea.KeyRight || msg.Type == tea.KeyTab {
				m.currentTab = (m.currentTab + 1) % len(m.tabs)
			} else if msg.Type == tea.KeyLeft {
				m.currentTab = (m.currentTab - 1 + len(m.tabs)) % len(m.tabs)
			}

	case msg.Type == tea.KeyDown && m.currentTab == 2 && !m.showNoteForm && !m.showExportMenu:
		if len(m.notes) > 0 {
			m.selectedNote = (m.selectedNote + 1) % len(m.notes)
		}

	case msg.Type == tea.KeyUp && m.currentTab == 2 && !m.showNoteForm && !m.showExportMenu:
		if len(m.notes) > 0 {
			m.selectedNote = (m.selectedNote - 1 + len(m.notes)) % len(m.notes)
		}

	case msg.Type == tea.KeyRunes && m.currentTab == 2 && m.showExportMenu:
		if len(m.notes) == 0 || m.selectedNote < 0 || m.selectedNote >= len(m.notes) {
			m.showExportMenu = false
			m.exportStatus = "No note selected"
			break
		}

		note := m.notes[m.selectedNote]
		homeDir, _ := os.UserHomeDir()
		downloadsDir := filepath.Join(homeDir, "Downloads")
		baseName := strings.ReplaceAll(strings.ToLower(note.Title), " ", "_")

		switch string(msg.Runes) {
		case "1": // Export as TXT
			outputPath := filepath.Join(downloadsDir, baseName+".txt")
			if err := m.noteMgr.ExportToTXT(note, outputPath); err == nil {
				m.exportStatus = fmt.Sprintf("✓ Exported to %s", outputPath)
			} else {
				m.exportStatus = errorStyle.Render(fmt.Sprintf("Export failed: %v", err))
			}

		case "2": // Export as MD
			outputPath := filepath.Join(downloadsDir, baseName+".md")
			if err := m.noteMgr.ExportToMD(note, outputPath); err == nil {
				m.exportStatus = fmt.Sprintf("✓ Exported to %s", outputPath)
			} else {
				m.exportStatus = errorStyle.Render(fmt.Sprintf("Export failed: %v", err))
			}

		case "3": // Export as PDF
			outputPath := filepath.Join(downloadsDir, baseName+".pdf")
			if err := m.noteMgr.ExportToPDF(note, outputPath); err == nil {
				m.exportStatus = fmt.Sprintf("✓ Exported to %s", outputPath)
			} else {
				m.exportStatus = errorStyle.Render(fmt.Sprintf("Export failed: %v", err))
			}
		}
		}

	case tickMsg:
		if m.progress.Percent() < 1.0 {
			cmd := m.progress.IncrPercent(0.05)
			return m, tea.Batch(tickCmd(), cmd)
		}
		return m, nil

	// Handle window size changes
	case tea.WindowSizeMsg:
		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-10)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 10
		}

	// We handle errors just like any other message
	case errMsg:
		m.quitting = true
		return m, tea.Quit
	}

	// Update all components
	m.spinner, cmd = m.spinner.Update(msg)
	cmds = append(cmds, cmd)

	m.textInput, cmd = m.textInput.Update(msg)
	cmds = append(cmds, cmd)

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func renderTabs(tabs []string, current int) string {
	var renderedTabs []string
	for i, t := range tabs {
		style := inactiveTabStyle
		if i == current {
			style = activeTabStyle
		}
		renderedTabs = append(renderedTabs, style.Render(t))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
}

func (m model) renderDashboard() string {
	var sb strings.Builder

	// Greeting
	if m.name != "" {
		sb.WriteString(fmt.Sprintf("👋 Welcome back, %s!\n\n", m.name))
	} else {
		sb.WriteString("👋 Welcome! Please enter your name below\n\n")
		sb.WriteString(m.textInput.View() + "\n\n")
	}

	// Stats
	stats := []struct {
		label string
		value string
		color lipgloss.Color
	}{
		{"Projects", "12", primaryColor},
		{"Tasks", "24", secondaryColor},
		{"Completed", "18", successColor},
		{"Pending", "6", warningColor},
	}

	for _, stat := range stats {
		style := lipgloss.NewStyle().
			Bold(true).
			Foreground(stat.color).
			Padding(0, 1)

		sb.WriteString(style.Render(stat.value) + " " + stat.label + "  ")
	}
	sb.WriteString("\n\n")

	// Progress
	sb.WriteString("📊 System Status\n")
	sb.WriteString(fmt.Sprintf("%s %s\n\n", m.spinner.View(), m.progress.View()))

	return sb.String()
}

func (m *model) renderExportMenu() string {
	var sb strings.Builder
	sb.WriteString("📤 Export Note\n\n")
	sb.WriteString("Select export format:\n\n")

	formats := []struct {
		key  string
		name string
		desc string
	}{
		{"1", "1. Text (.txt)", "Plain text format"},
		{"2", "2. Markdown (.md)", "Markdown format"},
		{"3", "3. PDF (.pdf)", "PDF document"},
	}

	for _, f := range formats {
		sb.WriteString(fmt.Sprintf("  %-15s %s\n", f.name, f.desc))
	}

	sb.WriteString("\n")
	sb.WriteString("1-3: Select format • Esc: Cancel")

	if m.exportStatus != "" {
		sb.WriteString("\n\n" + successStyle.Render(m.exportStatus))
	}

	return sb.String()
}

func (m *model) renderNotesView() string {
	var sb strings.Builder

	if m.showExportMenu {
		return m.renderExportMenu()
	}

	if m.showNoteForm {
		sb.WriteString("📝 New Go Study Note\n\n")
		sb.WriteString("Title:\n")
		sb.WriteString(m.noteTitle.View() + "\n\n")
		sb.WriteString("Content (Markdown supported):\n")
		sb.WriteString(m.noteInput.View() + "\n\n")

		if m.noteError != "" {
			sb.WriteString(errorStyle.Render("Error: " + m.noteError + "\n\n"))
		}

		sb.WriteString("\n")
		sb.WriteString("Enter: Save • Esc: Cancel")
		return sb.String()
	}

	sb.WriteString("📚 My Go Study Notes\n\n")

	if len(m.notes) == 0 {
		sb.WriteString("No notes yet. Press 'n' to create a new note.\n")
	} else {
		for i, note := range m.notes {
			cursor := "  "
			if i == m.selectedNote {
				cursor = "→ "
			}
			sb.WriteString(fmt.Sprintf("%s📌 %s\n", cursor, note.Title))
			sb.WriteString(fmt.Sprintf("   %s\n", note.UpdatedAt.Format("2006-01-02 15:04")))
			sb.WriteString("\n")
		}
	}

	helpText := "n: New • e: Export • d: Delete • ↑/↓: Select • Esc: Back"
	if m.exportStatus != "" {
		helpText = helpText + "\n" + successStyle.Render(m.exportStatus)
	}

	sb.WriteString("\n" + helpText)

	return sb.String()
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var sb strings.Builder

	// Header
	sb.WriteString(headerStyle.Render("✨ Go Study Notes"))
	sb.WriteString("\n\n")

	// Tabs
	sb.WriteString(renderTabs(m.tabs, m.currentTab))
	sb.WriteString("\n\n")

	// Content based on current tab
	switch m.currentTab {
	case 0: // Dashboard
		sb.WriteString(m.renderDashboard())

	case 1: // Tasks
		sb.WriteString("📋 Task List\n\n")
		sb.WriteString(m.table.View())
		sb.WriteString("\n\n")
		sb.WriteString("↑/↓: Navigate • Enter: Select • Esc: Quit\n")

	case 2: // Notes
		sb.WriteString(m.renderNotesView())

	case 3: // Settings
		sb.WriteString("⚙️ Settings\n\n")
		sb.WriteString("  • Theme: Dark\n")
		sb.WriteString("  • Notifications: Enabled\n")
		sb.WriteString("  • Auto-update: Enabled\n\n")
	}

	// Footer
	sb.WriteString("\n")
	sb.WriteString("←/→: Switch Tabs • Ctrl+C: Quit\n")

	return appStyle.Render(sb.String())
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running application: %v\n", err)
		os.Exit(1)
	}
}
