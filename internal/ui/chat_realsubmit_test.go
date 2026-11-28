package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func hasErr(m *chatModel, sub string) bool {
	for _, l := range m.msgs {
		if l.kind == kindErr && strings.Contains(l.text, sub) {
			return true
		}
	}
	return false
}

// newSubmitChat は :submit フック付きの chat を返す。submitted は Submit が呼ばれた回数。
func newSubmitChat(t *testing.T, reasons []string, prepErr error, submitted *int) *chatModel {
	t.Helper()
	m := initialChatModel(ChatHeader{
		RealSubmit: func() (RealSubmitPlan, error) {
			if prepErr != nil {
				return RealSubmitPlan{}, prepErr
			}
			return RealSubmitPlan{
				Summary: "abc460_a / Python (CPython 3.13.7) / 9 bytes",
				Reasons: reasons,
				Submit: func() RealSubmitResult {
					*submitted++
					return RealSubmitResult{Lines: []string{"提出しました: #98765"}}
				},
			}, nil
		},
	}, fakeSpawn())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

// :submit → 準備 → 確認 y → 送信 (1 回) → 結果行 (要件 082)。
func TestRealSubmitConfirmYes(t *testing.T) {
	n := 0
	m := newSubmitChat(t, nil, nil, &n)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	if m.realSubmit != realSubmitConfirming || !hasInfo(m, "abc460_a / Python (CPython 3.13.7)") || !hasInfo(m, "[y/N]") {
		t.Fatalf("expected confirm prompt; state=%d msgs=%v", m.realSubmit, m.msgs)
	}
	// 確認待ち中の :submit は弾く (二重提出防止)。
	if c := m.execRealSubmit(); c != nil {
		t.Fatal(":submit during confirm must be rejected")
	}
	m.realSubmit = realSubmitConfirming // execRealSubmit は状態を変えない
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if cmd == nil || m.realSubmit != realSubmitSending {
		t.Fatalf("y should start sending; state=%d", m.realSubmit)
	}
	m.Update(cmd())
	if n != 1 || !hasInfo(m, "提出しました: #98765") || m.realSubmit != realSubmitIdle {
		t.Fatalf("submitted=%d state=%d msgs=%v", n, m.realSubmit, m.msgs)
	}
}

// y 以外 (Enter 含む) は中止し、送信しない。理由は err 行で示す。
func TestRealSubmitConfirmNo(t *testing.T) {
	n := 0
	m := newSubmitChat(t, []string{"サンプルが全通過していません"}, nil, &n)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	if !hasErr(m, "サンプルが全通過していません") {
		t.Fatalf("reasons should be shown; msgs=%v", m.msgs)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if n != 0 || !hasInfo(m, "提出を中止しました") || m.realSubmit != realSubmitIdle {
		t.Fatalf("enter must cancel; submitted=%d state=%d", n, m.realSubmit)
	}
}

func TestRealSubmitPrepareError(t *testing.T) {
	n := 0
	m := newSubmitChat(t, nil, errors.New("`atcoder login` が必要です"), &n)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	if !hasErr(m, "atcoder login") || m.realSubmit != realSubmitIdle {
		t.Fatalf("expected err line and idle; msgs=%v", m.msgs)
	}
}

func TestRealSubmitSendError(t *testing.T) {
	m := initialChatModel(ChatHeader{RealSubmit: func() (RealSubmitPlan, error) {
		return RealSubmitPlan{Summary: "x", Submit: func() RealSubmitResult {
			return RealSubmitResult{Err: errors.New("提出が受け付けられませんでした")}
		}}, nil
	}}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y")})
	m.Update(cmd())
	if !hasErr(m, "提出に失敗しました") || m.realSubmit != realSubmitIdle {
		t.Fatalf("msgs=%v", m.msgs)
	}
}

func TestRealSubmitUnavailable(t *testing.T) {
	m := initialChatModel(ChatHeader{}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("submit"))
	if cmd != nil || !hasInfo(m, "AtCoder への提出はこの画面では使えません") {
		t.Fatalf("msgs=%v", m.msgs)
	}
}
