package main

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tuiMode int

const (
	modeList tuiMode = iota
	modeCreate
	modeEdit
	modeConfirmDelete
	modeHelp
)

type tuiModel struct {
	store          StoreInterface
	tasks          []*Task
	selected       int
	mode           tuiMode
	formTitle      string
	formDesc       string
	editingField   int
	message        string
	errorMessage   string
	helpReturnMode tuiMode
}

func newTUIModel(store StoreInterface) *tuiModel {
	m := &tuiModel{store: store, mode: modeList}
	m.refreshTasks(0)
	return m
}

func (m *tuiModel) Init() tea.Cmd {
	return nil
}

func (m *tuiModel) selectedTask() (*Task, bool) {
	if len(m.tasks) == 0 || m.selected < 0 || m.selected >= len(m.tasks) {
		return nil, false
	}
	return m.tasks[m.selected], true
}

func (m *tuiModel) refreshTasks(keepID int64) {
	m.tasks = m.store.List()
	sort.Slice(m.tasks, func(i, j int) bool {
		return m.tasks[i].ID < m.tasks[j].ID
	})

	if len(m.tasks) == 0 {
		m.selected = 0
		return
	}

	if keepID > 0 {
		for i, task := range m.tasks {
			if task.ID == keepID {
				m.selected = i
				return
			}
		}
	}

	if m.selected >= len(m.tasks) {
		m.selected = len(m.tasks) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m *tuiModel) resetMessages() {
	m.message = ""
	m.errorMessage = ""
}

func (m *tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(typed)
	}
	return m, nil
}

func (m *tuiModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeList:
		return m.handleListKey(msg)
	case modeCreate, modeEdit:
		return m.handleFormKey(msg)
	case modeConfirmDelete:
		return m.handleConfirmDeleteKey(msg)
	case modeHelp:
		return m.handleHelpKey(msg)
	default:
		return m, nil
	}
}

func (m *tuiModel) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyUp:
		if m.selected > 0 {
			m.selected--
		}
		return m, nil
	case tea.KeyDown:
		if m.selected < len(m.tasks)-1 {
			m.selected++
		}
		return m, nil
	case tea.KeySpace:
		task, ok := m.selectedTask()
		if !ok {
			m.errorMessage = "切替対象のタスクがありません"
			return m, nil
		}
		m.resetMessages()
		updated, err := m.store.Toggle(task.ID)
		if err != nil {
			m.errorMessage = "完了切替に失敗しました"
			m.refreshTasks(task.ID)
			return m, nil
		}
		m.message = fmt.Sprintf("タスク #%d を %s にしました", updated.ID, completionLabel(updated.Completed))
		m.refreshTasks(updated.ID)
		return m, nil
	case tea.KeyRunes:
		if len(msg.Runes) == 0 {
			return m, nil
		}
		switch msg.Runes[0] {
		case 'q':
			return m, tea.Quit
		case 'n':
			m.mode = modeCreate
			m.formTitle = ""
			m.formDesc = ""
			m.editingField = 0
			m.resetMessages()
		case 'e':
			task, ok := m.selectedTask()
			if !ok {
				m.errorMessage = "編集対象のタスクがありません"
				return m, nil
			}
			m.mode = modeEdit
			m.formTitle = task.Title
			m.formDesc = task.Description
			m.editingField = 0
			m.resetMessages()
		case 'd':
			if _, ok := m.selectedTask(); !ok {
				m.errorMessage = "削除対象のタスクがありません"
				return m, nil
			}
			m.mode = modeConfirmDelete
			m.resetMessages()
		case '?':
			m.helpReturnMode = modeList
			m.mode = modeHelp
		}
		return m, nil
	}
	return m, nil
}

func (m *tuiModel) handleFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.mode = modeList
		m.resetMessages()
		return m, nil
	case tea.KeyTab:
		m.editingField = (m.editingField + 1) % 2
		return m, nil
	case tea.KeyShiftTab:
		m.editingField = (m.editingField + 1) % 2
		return m, nil
	case tea.KeyBackspace, tea.KeyDelete:
		m.applyBackspace()
		return m, nil
	case tea.KeySpace:
		m.appendRunes([]rune{' '})
		return m, nil
	case tea.KeyEnter:
		if m.editingField == 0 {
			m.editingField = 1
			return m, nil
		}
		return m.saveForm()
	case tea.KeyRunes:
		m.appendRunes(msg.Runes)
		return m, nil
	}
	return m, nil
}

func (m *tuiModel) saveForm() (tea.Model, tea.Cmd) {
	m.resetMessages()
	if !isValidTitle(m.formTitle) {
		m.errorMessage = "タイトルは必須です"
		m.editingField = 0
		return m, nil
	}

	if m.mode == modeCreate {
		created := m.store.Create(&Task{Title: m.formTitle, Description: m.formDesc})
		m.refreshTasks(created.ID)
		m.mode = modeList
		m.message = fmt.Sprintf("タスク #%d を作成しました", created.ID)
		return m, nil
	}

	selectedTask, ok := m.selectedTask()
	if !ok {
		m.mode = modeList
		m.errorMessage = "編集対象のタスクが見つかりません"
		m.refreshTasks(0)
		return m, nil
	}

	updated, err := m.store.Update(selectedTask.ID, &Task{Title: m.formTitle, Description: m.formDesc, DueDate: selectedTask.DueDate, Completed: selectedTask.Completed})
	if err != nil {
		m.mode = modeList
		m.errorMessage = "更新に失敗しました"
		m.refreshTasks(selectedTask.ID)
		return m, nil
	}

	m.mode = modeList
	m.message = fmt.Sprintf("タスク #%d を更新しました", updated.ID)
	m.refreshTasks(updated.ID)
	return m, nil
}

func (m *tuiModel) applyBackspace() {
	if m.editingField == 0 {
		titleRunes := []rune(m.formTitle)
		if len(titleRunes) > 0 {
			m.formTitle = string(titleRunes[:len(titleRunes)-1])
		}
		return
	}
	descRunes := []rune(m.formDesc)
	if len(descRunes) > 0 {
		m.formDesc = string(descRunes[:len(descRunes)-1])
	}
}

func (m *tuiModel) appendRunes(runes []rune) {
	if len(runes) == 0 {
		return
	}
	if m.editingField == 0 {
		m.formTitle += string(runes)
		return
	}
	m.formDesc += string(runes)
}

func (m *tuiModel) handleConfirmDeleteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.mode = modeList
		return m, nil
	case tea.KeyEnter:
		task, ok := m.selectedTask()
		if !ok {
			m.mode = modeList
			m.errorMessage = "削除対象のタスクが見つかりません"
			return m, nil
		}
		deleted := m.store.Delete(task.ID)
		m.mode = modeList
		if !deleted {
			m.errorMessage = "削除に失敗しました"
			m.refreshTasks(0)
			return m, nil
		}
		m.message = fmt.Sprintf("タスク #%d を削除しました", task.ID)
		m.refreshTasks(0)
		return m, nil
	}
	return m, nil
}

func (m *tuiModel) handleHelpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.mode = m.helpReturnMode
		return m, nil
	case tea.KeyRunes:
		if len(msg.Runes) > 0 && msg.Runes[0] == '?' {
			m.mode = m.helpReturnMode
		}
		return m, nil
	}
	return m, nil
}

func (m *tuiModel) View() string {
	if m.mode == modeHelp {
		return m.renderHelpView()
	}

	header := lipgloss.NewStyle().Bold(true).Render("TODO TUI")
	lines := []string{header, ""}

	if len(m.tasks) == 0 {
		lines = append(lines, "タスクはまだありません")
	} else {
		for i, task := range m.tasks {
			prefix := "  "
			if i == m.selected {
				prefix = "> "
			}
			status := "[ ]"
			if task.Completed {
				status = "[x]"
			}
			line := fmt.Sprintf("%s%s #%d %s", prefix, status, task.ID, task.Title)
			if i == m.selected {
				line = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Render(line)
			}
			lines = append(lines, line)
		}
	}

	lines = append(lines, "")
	switch m.mode {
	case modeCreate:
		lines = append(lines, m.renderForm("新規作成"))
	case modeEdit:
		lines = append(lines, m.renderForm("編集"))
	case modeConfirmDelete:
		if task, ok := m.selectedTask(); ok {
			lines = append(lines, fmt.Sprintf("削除確認: #%d %s", task.ID, task.Title))
		} else {
			lines = append(lines, "削除確認: 対象なし")
		}
		lines = append(lines, "enter:削除確定  esc:キャンセル")
	default:
		lines = append(lines, "↑/↓:移動  n:新規  e:編集  space:完了切替  d:削除  ?:ヘルプ  q:終了")
	}

	if m.errorMessage != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("エラー: "+m.errorMessage))
	}
	if m.message != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render(m.message))
	}

	return strings.Join(lines, "\n")
}

func (m *tuiModel) renderForm(title string) string {
	titleMarker := " "
	descMarker := " "
	if m.editingField == 0 {
		titleMarker = ">"
	} else {
		descMarker = ">"
	}

	return strings.Join([]string{
		fmt.Sprintf("%s", title),
		fmt.Sprintf("%s title: %s", titleMarker, m.formTitle),
		fmt.Sprintf("%s desc : %s", descMarker, m.formDesc),
		"tab:項目移動  enter:確定  esc:キャンセル",
	}, "\n")
}

func (m *tuiModel) renderHelpView() string {
	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("ヘルプ"),
		"",
		"一覧画面:",
		"  ↑/↓      選択を移動",
		"  n         新規作成",
		"  e         選択タスクを編集",
		"  space     完了/未完了を切替",
		"  d         削除確認",
		"  ?         ヘルプを開閉",
		"  q         終了",
		"",
		"入力画面:",
		"  tab       入力項目を移動",
		"  enter     確定（title欄ではdescription欄へ移動）",
		"  esc       キャンセル",
		"",
		"esc または ? で戻る",
	}
	return strings.Join(lines, "\n")
}

func completionLabel(completed bool) string {
	if completed {
		return "完了"
	}
	return "未完了"
}

func RunTUI(store StoreInterface) error {
	program := tea.NewProgram(newTUIModel(store), tea.WithAltScreen())
	_, err := program.Run()
	return err
}
