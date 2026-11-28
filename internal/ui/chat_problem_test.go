package ui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

var sampleStatement = []string{
	"# A - Sum Two", "", "## 問題文", "", "本文", "",
	"## 入力例 1", "", "```", "2 3", "```", "",
	"## 出力例 1", "", "```", "5", "```", "",
	"## 入力例 2", "", "```", "100 100", "```", "",
	"## 出力例 2", "", "```", "200", "```",
}

func pvKey(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// openProblem は :problem → 準備完了まで進めてビューアを開いた chat を返す。
func openProblem(t *testing.T, h ChatHeader) *chatModel {
	t.Helper()
	m := initialChatModel(h, fakeSpawn())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	_, cmd := m.execCommand(parseCommand("problem"))
	if cmd == nil {
		t.Fatal(":problem should return an async tea.Cmd")
	}
	m.Update(cmd())
	return m
}

// :problem は非同期に本文を取り、chat 内の全画面ビューアを開く (要件 080)。
func TestProblemCommandOpensViewer(t *testing.T) {
	m := openProblem(t, ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Lines: sampleStatement} },
	})
	if m.mode != modeProblem || m.problem == nil {
		t.Fatalf("expected problem viewer, mode=%d", m.mode)
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "A - Sum Two") || !strings.Contains(v, "入力例 1") {
		t.Fatalf("viewer should render the statement:\n%s", v)
	}
	m.Update(pvKey("q"))
	if m.mode != modeInsert || m.problem != nil {
		t.Fatal("q should close the viewer")
	}
}

// ビューアはスクロールでき、閉じると insert に戻る。Enter / 数字キーでは何も実行しない。
func TestProblemViewerScrollAndClose(t *testing.T) {
	lines := []string{"# Long"}
	for i := 0; i < 100; i++ {
		lines = append(lines, "", "段落")
	}
	calls := 0
	var stdin bytes.Buffer
	m := initialChatModel(ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Lines: lines} },
	}, spawnToBuf(&stdin, &calls))
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	_, cmd := m.execCommand(parseCommand("problem"))
	m.Update(cmd())
	m.View()
	for _, k := range []string{"j", "d", "G"} {
		m.Update(pvKey(k))
	}
	if m.problem.top == 0 || !strings.Contains(ansi.Strip(m.View()), "[Bot]") {
		t.Fatalf("G should scroll to the bottom (top=%d)", m.problem.top)
	}
	m.Update(pvKey("g"))
	if m.problem.top != 0 {
		t.Fatalf("g should scroll to the top (top=%d)", m.problem.top)
	}
	before := calls
	m.Update(pvKey("enter"))
	m.Update(pvKey("1"))
	if m.mode != modeProblem || calls != before {
		t.Fatalf("enter / digits must not run anything (mode=%d calls=%d)", m.mode, calls)
	}
	m.Update(pvKey("esc"))
	if m.mode != modeInsert || m.problem != nil {
		t.Fatal("esc should close the viewer")
	}
}

func TestProblemCommandError(t *testing.T) {
	m := openProblem(t, ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Err: errors.New("login required")} },
	})
	found := false
	for _, l := range m.msgs {
		if l.kind == kindErr && l.text == "(login required)" {
			found = true
		}
	}
	if !found || m.mode == modeProblem {
		t.Fatalf("expected err line and no viewer; msgs=%v", m.msgs)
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

// glamour 描画後の全行を表示幅以下に折り返す (要件 081)。
func TestProblemViewLayoutWraps(t *testing.T) {
	v := newProblemView([]string{strings.Repeat("あ", 30), "", "## 入力例 1", "", "```", "1", "```"}, "notty")
	v.layout(20)
	if len(v.rows) < 3 {
		t.Fatalf("rows = %d, want the 60-column paragraph wrapped", len(v.rows))
	}
	for _, r := range v.rows {
		if w := ansi.StringWidth(r); w > 20 {
			t.Fatalf("row %q is %d wide, want <= 20", ansi.Strip(r), w)
		}
	}
}
