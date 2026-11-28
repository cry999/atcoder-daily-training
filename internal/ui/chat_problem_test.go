package ui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// :problem は非同期にフックを呼び、本文 (ページャ無しのフォールバック) を chat に積む (要件 079)。
func TestProblemCommandLinesFallback(t *testing.T) {
	m := initialChatModel(ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Lines: []string{"# A - Sum Two", "本文"}} },
	}, fakeSpawn())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	_, cmd := m.execCommand(parseCommand("problem"))
	if m.mode != modeInsert {
		t.Fatalf(":problem should return to insert mode, got %d", m.mode)
	}
	if cmd == nil {
		t.Fatal(":problem should return an async tea.Cmd")
	}
	m.Update(cmd())
	if !hasInfo(m, "# A - Sum Two") || !hasInfo(m, "本文") {
		t.Fatalf("expected statement lines; msgs=%v", m.msgs)
	}
}

func TestProblemCommandError(t *testing.T) {
	m := initialChatModel(ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Err: errors.New("login required")} },
	}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("problem"))
	m.Update(cmd())
	found := false
	for _, l := range m.msgs {
		if l.kind == kindErr && l.text == "(login required)" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected err line; msgs=%v", m.msgs)
	}
}

func TestProblemCommandUnavailable(t *testing.T) {
	m := initialChatModel(ChatHeader{}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("problem"))
	if cmd != nil {
		t.Fatal("no hook: should not schedule a command")
	}
	if !hasInfo(m, "問題文の表示はこの画面では使えません") {
		t.Fatalf("expected unavailable message; msgs=%v", m.msgs)
	}
}
