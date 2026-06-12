package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RealFelixWang/gemini-patcher/internal/backup"
	"github.com/RealFelixWang/gemini-patcher/internal/chrome"
	"github.com/RealFelixWang/gemini-patcher/internal/config"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 2)

	statusOK = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Bold(true)

	statusWarn = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD43B")).
			Bold(true)

	statusErr = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B6B")).
			Bold(true)

	menuStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2)

	confirmStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD43B")).
			Bold(true)
)

type model struct {
	paths       config.PlatformPaths
	chromeState chrome.ChromeState
	backups     []backup.BackupInfo
	cursor      int
	choice      string
	confirm     bool
	confirmY    bool
	message     string
	messageType string
	width       int
	height      int
}

type tickMsg time.Time

func NewModel() model {
	paths := config.GetPlatformPaths()
	state := chrome.DetectChromeState(paths.LocalStatePath)
	backups, _ := backup.ListBackups(paths.BackupDir)

	return model{
		paths:       paths,
		chromeState: state,
		backups:     backups,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.confirm {
			return m.handleConfirm(msg)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < 3 {
				m.cursor++
			}
		case "enter", " ":
			return m.handleChoice()
		case "1":
			m.cursor = 0
			return m.handleChoice()
		case "2":
			m.cursor = 1
			return m.handleChoice()
		case "3":
			m.cursor = 2
			return m.handleChoice()
		case "4":
			m.cursor = 3
			return m.handleChoice()
		}
	}

	return m, nil
}

func (m model) handleChoice() (tea.Model, tea.Cmd) {
	choices := []string{"patch", "restore", "list", "quit"}
	if m.cursor >= len(choices) {
		return m, nil
	}

	m.choice = choices[m.cursor]

	switch m.choice {
	case "patch":
		if m.chromeState.IsRunning {
			m.message = "Chrome is running! Please close Chrome first."
			m.messageType = "error"
			return m, nil
		}
		if !m.chromeState.ConfigExists {
			m.message = "Chrome Local State not found!"
			m.messageType = "error"
			return m, nil
		}
		m.confirm = true
		return m, nil

	case "restore":
		if len(m.backups) == 0 {
			m.message = "No backups found!"
			m.messageType = "error"
			return m, nil
		}
		m.confirm = true
		return m, nil

	case "list":
		return m, tea.Quit

	case "quit":
		return m, tea.Quit
	}

	return m, nil
}

func (m model) handleConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		m.confirmY = true
		m.confirm = false
		return m.executeAction()
	case "n", "N", "esc":
		m.confirm = false
		m.message = ""
		return m, nil
	}
	return m, nil
}

func (m model) executeAction() (tea.Model, tea.Cmd) {
	switch m.choice {
	case "patch":
		bakPath, err := backup.CreateBackup(m.paths.LocalStatePath, m.paths.BackupDir)
		if err != nil {
			m.message = fmt.Sprintf("Backup failed: %v", err)
			m.messageType = "error"
			return m, nil
		}

		if err := chrome.EnableGemini(m.paths.LocalStatePath); err != nil {
			m.message = fmt.Sprintf("Patch failed: %v", err)
			m.messageType = "error"
			return m, nil
		}

		m.chromeState = chrome.DetectChromeState(m.paths.LocalStatePath)
		m.backups, _ = backup.ListBackups(m.paths.BackupDir)
		m.message = fmt.Sprintf("Gemini enabled! Backup saved: %s", filepath.Base(bakPath))
		m.messageType = "success"

	case "restore":
		if len(m.backups) == 0 {
			m.message = "No backups available!"
			m.messageType = "error"
			return m, nil
		}

		latest := m.backups[0]
		if err := backup.RestoreBackup(latest.Path, m.paths.LocalStatePath); err != nil {
			m.message = fmt.Sprintf("Restore failed: %v", err)
			m.messageType = "error"
			return m, nil
		}

		m.chromeState = chrome.DetectChromeState(m.paths.LocalStatePath)
		m.message = fmt.Sprintf("Restored from: %s", latest.Name)
		m.messageType = "success"

	case "list":
		m.message = m.formatBackupList()
		m.messageType = "info"
	}

	return m, nil
}

func (m model) formatBackupList() string {
	if len(m.backups) == 0 {
		return "No backups found."
	}

	var sb strings.Builder
	sb.WriteString("Backup list:\n")
	for i, bak := range m.backups {
		age := time.Since(bak.Timestamp).Truncate(time.Second)
		sb.WriteString(fmt.Sprintf("  %d. %s (age: %s)\n", i+1, bak.Name, age))
	}
	return sb.String()
}

func (m model) View() string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render(fmt.Sprintf("  Gemini Patcher v%s  ", config.Version)))
	sb.WriteString("\n\n")

	sb.WriteString(m.renderStatus())
	sb.WriteString("\n")
	sb.WriteString(m.renderMenu())
	sb.WriteString("\n")

	if m.confirm {
		sb.WriteString(confirmStyle.Render("  Confirm? (y/n)"))
		sb.WriteString("\n")
	}

	if m.message != "" {
		sb.WriteString("\n")
		switch m.messageType {
		case "success":
			sb.WriteString(statusOK.Render("  ✓ " + m.message))
		case "error":
			sb.WriteString(statusErr.Render("  ✗ " + m.message))
		case "info":
			sb.WriteString(statusWarn.Render("  ℹ " + m.message))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	return sb.String()
}

func (m model) renderStatus() string {
	var sb strings.Builder

	sb.WriteString("  Chrome: ")
	if m.chromeState.ConfigExists {
		if m.chromeState.IsRunning {
			sb.WriteString(statusWarn.Render("running (close Chrome first)"))
		} else {
			sb.WriteString(statusOK.Render("closed"))
		}
	} else {
		sb.WriteString(statusErr.Render("not found"))
	}
	sb.WriteString("\n")

	sb.WriteString("  Gemini: ")
	if m.chromeState.GeminiEnabled {
		sb.WriteString(statusOK.Render("enabled"))
	} else {
		sb.WriteString(statusWarn.Render("not enabled"))
	}
	sb.WriteString("\n")

	sb.WriteString("  Backups: ")
	if len(m.backups) > 0 {
		age := time.Since(m.backups[0].Timestamp).Truncate(time.Second)
		sb.WriteString(statusOK.Render(fmt.Sprintf("%d (latest: %s ago)", len(m.backups), age)))
	} else {
		sb.WriteString(statusWarn.Render("none"))
	}
	sb.WriteString("\n")

	return sb.String()
}

func (m model) renderMenu() string {
	items := []string{
		"Enable Gemini",
		"Restore from backup",
		"List backups",
		"Quit",
	}

	var sb strings.Builder
	for i, item := range items {
		cursor := "  "
		if m.cursor == i {
			cursor = statusOK.Render("▸ ")
		}
		num := fmt.Sprintf("[%d] ", i+1)
		sb.WriteString(fmt.Sprintf("  %s%s%s\n", cursor, num, item))
	}

	return sb.String()
}

func Run() error {
	m := NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	return nil
}
