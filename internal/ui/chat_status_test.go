package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// seqStatus は呼ばれるたびに seq を順に返す SubmissionStatusFunc。
func seqStatus(seq []SubmissionStatus, errs []error) (SubmissionStatusFunc, *int) {
	n := 0
	return func(id string) (SubmissionStatus, error) {
		i := n
		n++
		if i < len(errs) && errs[i] != nil {
			return SubmissionStatus{}, errs[i]
		}
		if i >= len(seq) {
			i = len(seq) - 1
		}
		return seq[i], nil
	}, &n
}

// runWatch は cmd を、tick を即時に読み替えながら結果メッセージが尽きるまで回す。
func runWatch(m *chatModel, cmd tea.Cmd) {
	for i := 0; cmd != nil && i < 20; i++ {
		msg := cmd()
		if _, ok := msg.(statusResultMsg); !ok {
			// tea.Tick の Cmd は時間待ちするので、token だけ取り出して tick を直接流す。
			break
		}
		_, cmd = m.Update(msg)
		if cmd == nil {
			return
		}
		for tok := range m.statusWatches {
			_, cmd = m.Update(statusTickMsg{token: tok})
		}
	}
}

func lastLineWith(m *chatModel, sub string) (chatLine, bool) {
	for i := len(m.msgs) - 1; i >= 0; i-- {
		if strings.Contains(m.msgs[i].text, sub) {
			return m.msgs[i], true
		}
	}
	return chatLine{}, false
}

// :submit 成功で提出 ID が返れば追跡を始め、同じ 1 行を WJ → 5/12 → 確定 へ更新する。
func TestStatusWatchAfterSubmit(t *testing.T) {
	status, calls := seqStatus([]SubmissionStatus{
		{Label: "WJ"}, {Label: "5/12"},
		{Label: "AC", Done: true, Time: "23 ms", Memory: "3888 KiB", Score: "300"},
	}, nil)
	m := initialChatModel(ChatHeader{
		SubmissionStatus: status,
		RealSubmit: func() (RealSubmitPlan, error) {
			return RealSubmitPlan{Summary: "x", Submit: func() RealSubmitResult {
				return RealSubmitResult{Lines: []string{"提出しました: #98765"}, SubmissionID: "98765", SubmissionURL: "https://atcoder.jp/contests/abc460/submissions/98765"}
			}}, nil
		},
	}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	_, cmd = m.Update(cmd()) // realSubmitDoneMsg → 追跡開始 (最初の取得 Cmd)
	before := len(m.msgs)
	runWatch(m, cmd)

	if *calls != 3 {
		t.Fatalf("status calls = %d, want 3", *calls)
	}
	if len(m.msgs) != before {
		t.Fatalf("status line must be updated in place (msgs %d → %d)", before, len(m.msgs))
	}
	l, ok := lastLineWith(m, "#98765 AC")
	if !ok || l.text != "#98765 AC  23 ms  3888 KiB  300 点" {
		t.Fatalf("final line = %q; msgs=%v", l.text, m.msgs)
	}
	if len(m.statusWatches) != 0 {
		t.Fatal("watch should end once the verdict is final")
	}
}

func TestFormatStatus(t *testing.T) {
	if got := formatStatus("1", SubmissionStatus{Label: "5/12"}); got != "#1 5/12 (判定中…)" {
		t.Errorf("judging: %q", got)
	}
	if got := formatStatus("1", SubmissionStatus{Label: "WA", Done: true, Time: "5 ms", Score: "0"}); got != "#1 WA  5 ms  0 点" {
		t.Errorf("done: %q", got)
	}
}

// 確定した非 AC は err 色。取得失敗は 3 回続くまで再試行し、続いたら err 行で打ち切る。
func TestStatusWatchErrorsAndVerdictColor(t *testing.T) {
	status, _ := seqStatus([]SubmissionStatus{{}, {Label: "TLE", Done: true}}, []error{errors.New("tmp")})
	m := initialChatModel(ChatHeader{SubmissionStatus: status}, fakeSpawn())
	runWatch(m, m.startStatusWatch("7", "u"))
	l, ok := lastLineWith(m, "#7")
	if !ok || l.kind != kindErr || !strings.Contains(l.text, "TLE") {
		t.Fatalf("line = %+v", l)
	}

	failing := func(string) (SubmissionStatus, error) { return SubmissionStatus{}, errors.New("down") }
	m = initialChatModel(ChatHeader{SubmissionStatus: failing}, fakeSpawn())
	runWatch(m, m.startStatusWatch("8", "https://x/8"))
	l, ok = lastLineWith(m, "#8")
	if !ok || l.kind != kindErr || !strings.Contains(l.text, "取得できませんでした") || len(m.statusWatches) != 0 {
		t.Fatalf("line = %+v watches=%d", l, len(m.statusWatches))
	}
}

// 他の chat (問題移動前) の token は無視する。
func TestStatusWatchIgnoresForeignToken(t *testing.T) {
	m := initialChatModel(ChatHeader{SubmissionStatus: func(string) (SubmissionStatus, error) { return SubmissionStatus{}, nil }}, fakeSpawn())
	n := len(m.msgs)
	if cmd := m.applyStatusResult(statusResultMsg{token: -1, st: SubmissionStatus{Label: "AC", Done: true}}); cmd != nil || len(m.msgs) != n {
		t.Fatal("foreign token must be ignored")
	}
	if cmd := m.applyStatusTick(statusTickMsg{token: -1}); cmd != nil {
		t.Fatal("foreign tick must be ignored")
	}
}

// 10 分経っても判定中なら打ち切る。
func TestStatusWatchGivesUp(t *testing.T) {
	m := initialChatModel(ChatHeader{SubmissionStatus: func(string) (SubmissionStatus, error) { return SubmissionStatus{Label: "WJ"}, nil }}, fakeSpawn())
	cmd := m.startStatusWatch("9", "https://x/9")
	for _, w := range m.statusWatches {
		w.started = time.Now().Add(-statusGiveUpAfter - time.Second)
	}
	m.Update(cmd())
	if !hasInfo(m, "判定待ちを打ち切りました") || len(m.statusWatches) != 0 {
		t.Fatalf("msgs=%v", m.msgs)
	}
}

func TestStatusCommand(t *testing.T) {
	status, _ := seqStatus([]SubmissionStatus{{Label: "AC", Done: true}}, nil)
	m := initialChatModel(ChatHeader{
		SubmissionStatus: status,
		LatestSubmission: func() (string, string, error) { return "42", "https://x/42", nil },
	}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("status"))
	_, cmd = m.Update(cmd())
	runWatch(m, cmd)
	if !hasInfo(m, "最新の提出: https://x/42") {
		t.Fatalf("msgs=%v", m.msgs)
	}
	if _, ok := lastLineWith(m, "#42 AC"); !ok {
		t.Fatalf("msgs=%v", m.msgs)
	}

	m = initialChatModel(ChatHeader{
		SubmissionStatus: status,
		LatestSubmission: func() (string, string, error) {
			return "", "", errors.New("この問題への提出はまだありません")
		},
	}, fakeSpawn())
	_, cmd = m.execCommand(parseCommand("status"))
	m.Update(cmd())
	if !hasErr(m, "提出はまだありません") {
		t.Fatalf("msgs=%v", m.msgs)
	}

	m = initialChatModel(ChatHeader{}, fakeSpawn())
	if _, cmd := m.execCommand(parseCommand("status")); cmd != nil || !hasInfo(m, "この画面では使えません") {
		t.Fatal("unavailable")
	}
}
