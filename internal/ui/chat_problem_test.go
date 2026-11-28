package ui

import (
	"bytes"
	"errors"
	"path/filepath"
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

// n で入力例を選び、Enter で :test NN として実行する。数字キーは直接実行。
func TestProblemViewerRunsSample(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []string
		want string
	}{
		{"n n enter → 入力例 2", []string{"n", "n", "enter"}, "100 100\n"},
		{"N from unselected then enter", []string{"G", "N", "enter"}, "100 100\n"},
		{"digit 1", []string{"1"}, "2 3\n"},
		{"t runs first visible", []string{"t"}, "2 3\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			taskDir := t.TempDir()
			writeCase(t, filepath.Join(taskDir, "tests"), "01", "2 3\n", "5\n")
			writeCase(t, filepath.Join(taskDir, "tests"), "02", "100 100\n", "200\n")
			var stdin bytes.Buffer
			calls := 0
			m := initialChatModel(ChatHeader{
				TaskDir: taskDir,
				Problem: func() ProblemPlan { return ProblemPlan{Lines: sampleStatement} },
			}, spawnToBuf(&stdin, &calls))
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
			_, cmd := m.execCommand(parseCommand("problem"))
			m.Update(cmd())
			m.View() // 幅で行を組む (実際の描画と同じ順序)
			for _, k := range tc.keys {
				m.Update(pvKey(k))
			}
			if m.mode != modeInsert || m.problem != nil {
				t.Fatalf("running a sample should close the viewer (mode=%d)", m.mode)
			}
			if calls != 1 || stdin.String() != tc.want {
				t.Fatalf("spawn calls=%d stdin=%q, want 1 / %q", calls, stdin.String(), tc.want)
			}
		})
	}
}

func TestProblemViewerNoSample(t *testing.T) {
	m := openProblem(t, ChatHeader{
		Problem: func() ProblemPlan { return ProblemPlan{Lines: []string{"# X", "本文"}} },
	})
	m.View()
	m.Update(pvKey("enter"))
	if m.mode != modeProblem {
		t.Fatal("enter without samples should stay in the viewer")
	}
	if !strings.Contains(ansi.Strip(m.View()), "入力例がありません") {
		t.Fatalf("expected note in footer:\n%s", m.View())
	}
	m.Update(pvKey("9"))
	if !strings.Contains(ansi.Strip(m.View()), "入力例 9 はありません") {
		t.Fatal("expected missing-sample note")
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

// glamour 描画後の行から入力例の見出しを拾い、全行を表示幅以下に折り返す (要件 081)。
// 本文中の「入力例 1 では」のような言及は見出しとして拾わない。
func TestProblemViewLayoutWraps(t *testing.T) {
	v := newProblemView([]string{strings.Repeat("あ", 30), "", "入力例 1 では 2 を出力します。", "", "## 入力例 3", "", "```", "1", "```"}, "notty")
	v.layout(20)
	if len(v.sample) != 1 || v.sample[0].num != 3 {
		t.Fatalf("samples = %+v", v.sample)
	}
	if v.sample[0].row < 3 { // 30 全角 = 60 桁は幅 20 で複数行に折り返される
		t.Fatalf("sample row = %d, want >= 3", v.sample[0].row)
	}
	for _, r := range v.rows {
		if w := ansi.StringWidth(r.text); w > 20 {
			t.Fatalf("row %q is %d wide, want <= 20", r.plain, w)
		}
	}
}
