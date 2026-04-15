package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
	branchesuc "github.com/gitnix/gitnix/internal/usecase/branches"
	doctoruc "github.com/gitnix/gitnix/internal/usecase/doctor"
	focusuc "github.com/gitnix/gitnix/internal/usecase/focus"
	inituc "github.com/gitnix/gitnix/internal/usecase/init"
	migrateuc "github.com/gitnix/gitnix/internal/usecase/migrate"
)

// DashboardDeps carries runtime dependencies needed by the interactive dashboard.
type DashboardDeps struct {
	Version      string
	RepoRoot     string
	Flags        options.Global
	GitRunner    ports.GitRunner
	LockManager  ports.LockManager
	JournalStore ports.JournalStore
}

type dashboardActionID string

const (
	actionInit          dashboardActionID = "init"
	actionMigrate       dashboardActionID = "migrate"
	actionFocus         dashboardActionID = "focus"
	actionDoctor        dashboardActionID = "doctor"
	actionBranchFetch   dashboardActionID = "branches-fetch"
	actionQuit          dashboardActionID = "quit"
	dashboardStateMenu  string            = "menu"
	dashboardStateInput string            = "input"
	dashboardStateDone  string            = "done"
)

type inputField struct {
	Key         string
	Label       string
	Placeholder string
	Default     string
	Required    bool
}

type dashboardAction struct {
	ID          dashboardActionID
	Title       string
	Description string
	Preview     string
	Safety      string
	Inputs      []inputField
}

type actionResultMsg struct {
	title   string
	elapsed time.Duration
	payload map[string]any
	err     error
}

type dashboardModel struct {
	deps        DashboardDeps
	actions     []dashboardAction
	selected    int
	width       int
	height      int
	state       string
	busy        bool
	dryRun      bool
	resultTitle string
	resultBody  string
	inputAction dashboardAction
	inputIndex  int
	inputValues map[string]string
	inputBuffer string
	inputError  string
}

func newDashboardModel(deps DashboardDeps) dashboardModel {
	return dashboardModel{
		deps:   deps,
		state:  dashboardStateMenu,
		dryRun: true,
		actions: []dashboardAction{
			{
				ID:          actionInit,
				Title:       "Initialize Lean Clone",
				Description: "Clone a repo with branch + sparse selection.",
				Preview:     "gitnix init --repo <url> --branch <name> --paths <a,b>",
				Safety:      "Runs native git clone/sparse commands with your inputs.",
				Inputs: []inputField{
					{Key: "repo_url", Label: "GitHub Repository URL", Placeholder: "https://github.com/org/repo.git", Required: true},
					{Key: "branch", Label: "Branch", Placeholder: "main", Default: "main", Required: true},
					{Key: "destination", Label: "Destination Directory", Placeholder: "repo-lean-copy", Default: "", Required: false},
					{Key: "sparse_paths", Label: "Folders/Files to keep (comma-separated)", Placeholder: "packages/mobile-app,packages/nexus-dashboard,packages/sdk", Default: "", Required: false},
					{Key: "single_branch", Label: "Single branch only? (true/false)", Placeholder: "true", Default: "true", Required: true},
				},
			},
			{
				ID:          actionMigrate,
				Title:       "Migrate Existing Repo",
				Description: "Apply Gitnix migration flow with transaction safety.",
				Preview:     "gitnix migrate --narrow-fetch",
				Safety:      "Writes journal entries when dry-run is OFF.",
				Inputs: []inputField{
					{Key: "narrow_fetch", Label: "Enable narrow fetch? (true/false)", Placeholder: "true", Default: "true", Required: true},
				},
			},
			{
				ID:          actionFocus,
				Title:       "Focus Packages/Paths",
				Description: "Set or verify focused sparse paths with dependency scope.",
				Preview:     "gitnix focus --paths <a,b> --dep-scope build --verify",
				Safety:      "Verify mode can be used for no-change validation.",
				Inputs: []inputField{
					{Key: "paths", Label: "Folders/Files to focus (comma-separated)", Placeholder: "packages/mobile-app,packages/nexus-dashboard", Required: true},
					{Key: "dep_scope", Label: "Dependency scope (runtime/build)", Placeholder: "build", Default: "build", Required: true},
					{Key: "verify", Label: "Verify only? (true/false)", Placeholder: "true", Default: "true", Required: true},
				},
			},
			{
				ID:          actionDoctor,
				Title:       "Doctor",
				Description: "Inspect git health, lock status, and transactions.",
				Preview:     "gitnix doctor",
				Safety:      "Read-only unless fix mode is enabled later.",
				Inputs: []inputField{
					{Key: "fix", Label: "Attempt fix mode? (true/false)", Placeholder: "false", Default: "false", Required: true},
				},
			},
			{
				ID:          actionBranchFetch,
				Title:       "Fetch Specific Branch",
				Description: "Fetch only one branch from thousands when needed.",
				Preview:     "gitnix branches fetch --branch mobile-app/main --remote origin",
				Safety:      "Network write only when dry-run is OFF.",
				Inputs: []inputField{
					{Key: "branch", Label: "Branch to fetch", Placeholder: "mobile-app/main", Required: true},
					{Key: "remote", Label: "Remote name", Placeholder: "origin", Default: "origin", Required: true},
					{Key: "track", Label: "Create local tracking branch? (true/false)", Placeholder: "false", Default: "false", Required: true},
					{Key: "local", Label: "Local branch name (optional)", Placeholder: "mobile-app/main", Default: "", Required: false},
				},
			},
			{
				ID:          actionQuit,
				Title:       "Quit",
				Description: "Exit Gitnix interactive dashboard.",
				Preview:     "",
				Safety:      "No operations executed.",
			},
		},
	}
}

func (m dashboardModel) Init() tea.Cmd {
	return nil
}

func (m dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = typed.Width
		m.height = typed.Height
		return m, nil
	case actionResultMsg:
		m.busy = false
		m.state = dashboardStateDone
		m.resultTitle = typed.title
		m.resultBody = renderActionResult(typed)
		return m, nil
	case tea.KeyMsg:
		key := typed.String()
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		}

		if m.busy {
			return m, nil
		}

		if m.state == dashboardStateInput {
			return m.updateInputState(typed)
		}

		if m.state == dashboardStateDone {
			switch key {
			case "b", "esc", "enter":
				m.state = dashboardStateMenu
				return m, nil
			}
		}

		switch key {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.actions)-1 {
				m.selected++
			}
		case "d":
			m.dryRun = !m.dryRun
		case "1", "2", "3", "4", "5", "6":
			idx, err := strconv.Atoi(key)
			if err == nil {
				pos := idx - 1
				if pos >= 0 && pos < len(m.actions) {
					m.selected = pos
				}
			}
		case "enter", "r", " ":
			action := m.actions[m.selected]
			if action.ID == actionQuit {
				return m, tea.Quit
			}
			if len(action.Inputs) > 0 {
				return m.beginInput(action), nil
			}
			m.busy = true
			m.state = dashboardStateMenu
			return m, runActionCmd(m.deps, action, m.dryRun, map[string]string{})
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m dashboardModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading Gitnix UI..."
	}

	paletteTitle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#22D3EE"))
	paletteSubtle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	badgeBase := lipgloss.NewStyle().Padding(0, 1).Bold(true)
	badgeDryRun := badgeBase.Foreground(lipgloss.Color("#081018")).Background(lipgloss.Color("#34D399"))
	badgeLive := badgeBase.Foreground(lipgloss.Color("#FFF7ED")).Background(lipgloss.Color("#F97316"))
	badgeVersion := badgeBase.Foreground(lipgloss.Color("#0F172A")).Background(lipgloss.Color("#E2E8F0"))

	repoName := filepath.Base(m.deps.RepoRoot)
	if repoName == "" {
		repoName = m.deps.RepoRoot
	}

	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		paletteTitle.Render("Gitnix Interactive Dashboard"),
		"  ",
		badgeVersion.Render("v"+m.deps.Version),
		"  ",
		badgeVersion.Render(repoName),
		"  ",
		func() string {
			if m.dryRun {
				return badgeDryRun.Render("DRY-RUN ON")
			}
			return badgeLive.Render("LIVE MODE")
		}(),
	)

	leftWidth := clampInt(m.width/3, 34, 44)
	rightWidth := m.width - leftWidth - 6
	if rightWidth < 28 {
		rightWidth = 28
	}

	menuPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#334155")).
		Padding(1, 1).
		Width(leftWidth).
		Render(m.renderMenu())

	detailPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#334155")).
		Padding(1, 1).
		Width(rightWidth).
		Render(m.renderDetails())

	body := lipgloss.JoinHorizontal(lipgloss.Top, menuPanel, detailPanel)
	footer := paletteSubtle.Render("Keys: j/k or arrows move  enter run  d toggle dry-run  1-6 quick select  b back  q quit")

	root := lipgloss.NewStyle().
		Padding(1, 2).
		Render(lipgloss.JoinVertical(lipgloss.Left, header, "", body, "", footer))

	return root
}

func (m dashboardModel) renderMenu() string {
	rows := []string{"Actions"}
	for index, action := range m.actions {
		prefix := "  "
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
		if m.selected == index {
			prefix = "▶ "
			style = style.Bold(true).Foreground(lipgloss.Color("#F8FAFC"))
		}
		rows = append(rows, style.Render(fmt.Sprintf("%s%d. %s", prefix, index+1, action.Title)))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func (m dashboardModel) renderDetails() string {
	action := m.actions[m.selected]
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E2E8F0")).Render(action.Title)
	description := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1")).Render(action.Description)
	preview := lipgloss.NewStyle().Foreground(lipgloss.Color("#93C5FD")).Render(action.Preview)
	safety := lipgloss.NewStyle().Foreground(lipgloss.Color("#A7F3D0")).Render(action.Safety)

	if m.busy {
		return lipgloss.JoinVertical(lipgloss.Left,
			title,
			"",
			description,
			"",
			lipgloss.NewStyle().Foreground(lipgloss.Color("#FDE68A")).Render("Running action..."),
		)
	}

	if m.state == dashboardStateInput {
		return m.renderInputPrompt()
	}

	if m.state == dashboardStateDone {
		resultTitle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F8FAFC")).Render("Last Result: " + m.resultTitle)
		resultBody := lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0")).Render(m.resultBody)
		return lipgloss.JoinVertical(lipgloss.Left,
			title,
			"",
			description,
			"",
			resultTitle,
			"",
			resultBody,
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		description,
		"",
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#CBD5E1")).Render("Command Preview"),
		preview,
		"",
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#CBD5E1")).Render("Safety Notes"),
		safety,
	)
}

func runActionCmd(deps DashboardDeps, action dashboardAction, dryRun bool, values map[string]string) tea.Cmd {
	return func() tea.Msg {
		started := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		flags := deps.Flags
		flags.DryRun = dryRun
		var (
			data map[string]any
			err  error
		)

		switch action.ID {
		case actionInit:
			service := inituc.NewService(deps.GitRunner)
			data, err = service.Execute(ctx, deps.RepoRoot, flags, inituc.Request{
				RepoURL:      strings.TrimSpace(values["repo_url"]),
				Branch:       defaultString(values["branch"], "main"),
				Filter:       "blob:none",
				SingleBranch: parseBool(values["single_branch"], true),
				Directory:    strings.TrimSpace(values["destination"]),
				SparsePaths:  parseCSV(values["sparse_paths"]),
			})
		case actionMigrate:
			service := migrateuc.NewService(deps.GitRunner, deps.LockManager, deps.JournalStore)
			data, err = service.Execute(ctx, deps.RepoRoot, flags, migrateuc.Request{EnableNarrowFetch: parseBool(values["narrow_fetch"], true)})
		case actionFocus:
			service := focusuc.NewService()
			data, err = service.Execute(ctx, deps.RepoRoot, flags, focusuc.Request{
				Paths:  parseCSV(values["paths"]),
				Scope:  defaultString(values["dep_scope"], "build"),
				Verify: parseBool(values["verify"], true),
			})
		case actionDoctor:
			service := doctoruc.NewService(deps.GitRunner, deps.LockManager, deps.JournalStore)
			data, err = service.Execute(ctx, deps.RepoRoot, flags, doctoruc.Request{Fix: parseBool(values["fix"], false)})
		case actionBranchFetch:
			service := branchesuc.NewService(deps.GitRunner, deps.LockManager, deps.JournalStore)
			data, err = service.Fetch(ctx, deps.RepoRoot, flags, branchesuc.FetchRequest{
				Branch:         strings.TrimSpace(values["branch"]),
				Remote:         defaultString(values["remote"], "origin"),
				CreateTracking: parseBool(values["track"], false),
				LocalBranch:    strings.TrimSpace(values["local"]),
			})
		default:
			err = fmt.Errorf("unknown action: %s", action.ID)
		}

		return actionResultMsg{
			title:   action.Title,
			elapsed: time.Since(started),
			payload: data,
			err:     err,
		}
	}
}

func (m dashboardModel) beginInput(action dashboardAction) dashboardModel {
	m.state = dashboardStateInput
	m.inputAction = action
	m.inputIndex = 0
	m.inputValues = map[string]string{}
	m.inputError = ""
	if len(action.Inputs) > 0 {
		m.inputBuffer = action.Inputs[0].Default
	}
	return m
}

func (m dashboardModel) updateInputState(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if len(m.inputAction.Inputs) == 0 {
		m.state = dashboardStateMenu
		return m, nil
	}

	field := m.inputAction.Inputs[m.inputIndex]
	switch msg.String() {
	case "esc", "b":
		m.state = dashboardStateMenu
		m.inputError = ""
		return m, nil
	case "backspace", "ctrl+h":
		if len(m.inputBuffer) > 0 {
			m.inputBuffer = m.inputBuffer[:len(m.inputBuffer)-1]
		}
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.inputBuffer)
		if value == "" {
			value = strings.TrimSpace(field.Default)
		}
		if field.Required && value == "" {
			m.inputError = field.Label + " is required"
			return m, nil
		}
		m.inputValues[field.Key] = value
		m.inputError = ""

		if m.inputIndex == len(m.inputAction.Inputs)-1 {
			collected := map[string]string{}
			for key, val := range m.inputValues {
				collected[key] = val
			}
			action := m.inputAction
			m.state = dashboardStateMenu
			m.busy = true
			m.inputBuffer = ""
			return m, runActionCmd(m.deps, action, m.dryRun, collected)
		}

		m.inputIndex++
		nextField := m.inputAction.Inputs[m.inputIndex]
		m.inputBuffer = nextField.Default
		return m, nil
	default:
		runes := msg.Runes
		if len(runes) > 0 {
			m.inputBuffer += string(runes)
		}
		return m, nil
	}
}

func (m dashboardModel) renderInputPrompt() string {
	field := m.inputAction.Inputs[m.inputIndex]
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E2E8F0")).Render("Input Required")
	actionLine := lipgloss.NewStyle().Foreground(lipgloss.Color("#93C5FD")).Render("Action: " + m.inputAction.Title)
	prompt := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F8FAFC")).Render(field.Label)
	hintText := field.Placeholder
	if strings.TrimSpace(field.Default) != "" {
		hintText = hintText + " (default: " + field.Default + ")"
	}
	hint := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Render(hintText)
	input := lipgloss.NewStyle().Foreground(lipgloss.Color("#F8FAFC")).Render("> " + m.inputBuffer)
	progress := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1")).Render(
		fmt.Sprintf("Field %d/%d", m.inputIndex+1, len(m.inputAction.Inputs)),
	)
	keys := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Render("Enter: next/run  Backspace: edit  Esc/B: cancel")

	rows := []string{header, "", actionLine, "", prompt, hint, input, "", progress, keys}
	if m.inputError != "" {
		errLine := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5")).Render("Error: " + m.inputError)
		rows = append(rows, "", errLine)
	}

	if len(m.inputValues) > 0 {
		rows = append(rows, "", lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#CBD5E1")).Render("Collected Values"))
		for _, f := range m.inputAction.Inputs {
			if val, exists := m.inputValues[f.Key]; exists {
				rows = append(rows, lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0")).Render("- "+f.Label+": "+val))
			}
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	parsed := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			parsed = append(parsed, trimmed)
		}
	}
	return parsed
}

func parseBool(raw string, defaultValue bool) bool {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return defaultValue
	}
	if trimmed == "true" || trimmed == "t" || trimmed == "yes" || trimmed == "y" || trimmed == "1" {
		return true
	}
	if trimmed == "false" || trimmed == "f" || trimmed == "no" || trimmed == "n" || trimmed == "0" {
		return false
	}
	return defaultValue
}

func defaultString(value string, fallback string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func renderActionResult(result actionResultMsg) string {
	header := fmt.Sprintf("Duration: %dms", result.elapsed.Milliseconds())
	if result.err != nil {
		return header + "\n\nError: " + result.err.Error()
	}

	encoded, err := json.MarshalIndent(result.payload, "", "  ")
	if err != nil {
		return header + "\n\nFailed to render payload: " + err.Error()
	}

	return header + "\n\n" + strings.TrimSpace(string(encoded))
}

func clampInt(value int, min int, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// RunDashboard opens the interactive Gitnix dashboard.
func RunDashboard(deps DashboardDeps) error {
	model := newDashboardModel(deps)
	program := tea.NewProgram(model, tea.WithAltScreen())
	_, err := program.Run()
	return err
}
