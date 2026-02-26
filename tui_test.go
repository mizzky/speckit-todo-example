package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func sendKey(m *tuiModel, key tea.KeyMsg) {
	updated, _ := m.Update(key)
	next, ok := updated.(*tuiModel)
	if ok {
		*m = *next
	}
}

func TestTUI_CreateTaskAndValidation(t *testing.T) {
	m := newTUIModel(NewStore())

	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.errorMessage == "" {
		t.Fatalf("expected validation error for empty title")
	}

	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("買い物")})
	sendKey(m, tea.KeyMsg{Type: tea.KeySpace})
	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("メモ")})
	sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("牛乳")})
	sendKey(m, tea.KeyMsg{Type: tea.KeySpace})
	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2本")})
	sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	if m.mode != modeList {
		t.Fatalf("expected modeList after create, got %v", m.mode)
	}
	if len(m.tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(m.tasks))
	}
	if m.tasks[0].Title != "買い物 メモ" {
		t.Fatalf("unexpected title: %s", m.tasks[0].Title)
	}
	if m.tasks[0].Description != "牛乳 2本" {
		t.Fatalf("unexpected description: %s", m.tasks[0].Description)
	}
	if !strings.Contains(m.message, "作成") {
		t.Fatalf("expected success message, got %q", m.message)
	}
}

func TestTUI_ToggleAndDelete(t *testing.T) {
	store := NewStore()
	store.Create(&Task{Title: "a"})
	m := newTUIModel(store)

	sendKey(m, tea.KeyMsg{Type: tea.KeySpace})
	if !m.tasks[0].Completed {
		t.Fatalf("expected task completed after toggle")
	}

	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if m.mode != modeConfirmDelete {
		t.Fatalf("expected confirm delete mode, got %v", m.mode)
	}
	sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	if len(m.tasks) != 0 {
		t.Fatalf("expected task deleted")
	}
	if m.mode != modeList {
		t.Fatalf("expected list mode after delete")
	}
}

func TestTUI_EditTask(t *testing.T) {
	store := NewStore()
	store.Create(&Task{Title: "before", Description: "x"})
	m := newTUIModel(store)

	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	if m.mode != modeEdit {
		t.Fatalf("expected edit mode")
	}

	for range []rune("before") {
		sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("after")})
	sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
	for range []rune("x") {
		sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("new")})
	sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	if m.tasks[0].Title != "after" || m.tasks[0].Description != "new" {
		t.Fatalf("expected edited task, got %+v", m.tasks[0])
	}
}

func TestTUI_HelpToggle(t *testing.T) {
	m := newTUIModel(NewStore())

	sendKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if m.mode != modeHelp {
		t.Fatalf("expected help mode")
	}

	sendKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != modeList {
		t.Fatalf("expected back to list mode")
	}
}
