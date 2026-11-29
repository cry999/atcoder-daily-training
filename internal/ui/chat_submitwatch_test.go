package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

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

// watchHooks は :submit が使うフック一式のテスト用実装。latest は呼ばれるたびに ids を順に返す
// (尽きたら最後を繰り返す)。errs[i] が非 nil ならその回はエラー。
type watchHooks struct {
	check     SubmitCheck
	prepErr   bool
	ids       []string
	errs      []error
	submitted int
	latestN   int
}

func (h *watchHooks) header() ChatHeader {
	status, _ := seqStatus([]SubmissionStatus{{Label: "WJ"}}, nil)
	return ChatHeader{
		Submit: func() SubmitResult {
			h.submitted++
			if h.prepErr {
				return SubmitResult{Message: "クリップボードにコピーできませんでした", IsError: true}
			}
			return SubmitResult{Message: "クリップボードにコピー / 提出ページを開きました"}
		},
		SubmitCheck: func() SubmitCheck { return h.check },
		LatestSubmission: func() (string, string, error) {
			i := h.latestN
			h.latestN++
			if i < len(h.errs) && h.errs[i] != nil {
				return "", "", h.errs[i]
			}
			if i >= len(h.ids) {
				i = len(h.ids) - 1
			}
			id := h.ids[i]
			return id, "https://atcoder.jp/contests/abc460/submissions/" + id, nil
		},
		SubmissionStatus: status,
	}
}

func newWatchChat(h *watchHooks) *chatModel {
	m := initialChatModel(h.header(), fakeSpawn())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

// pollUntilIdle は提出待ちの tick を時間待ちせずに流し、待機が終わるまで回す。
func pollUntilIdle(t *testing.T, m *chatModel) tea.Cmd {
	t.Helper()
	for i := 0; i < 20 && m.submitWatch == submitWatchWaiting; i++ {
		cmd := m.applySubmitWatchTick(submitWatchTickMsg{token: m.submitWatchToken})
		if cmd == nil {
			t.Fatal("tick must issue a poll while waiting")
		}
		_, next := m.Update(cmd())
		if m.submitWatch != submitWatchWaiting {
			return next
		}
	}
	return nil
}

// サンプルがクリーンなら確認なしで提出準備し、提出が増えたら新しい提出の判定追跡に移る。
func TestSubmitWatchCleanFlow(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100", "100", "100", "101"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	_, cmd = m.Update(cmd())
	if h.submitted != 1 || m.submitWatch != submitWatchWaiting || cmd == nil {
		t.Fatalf("submitted=%d state=%d cmd=%v msgs=%v", h.submitted, m.submitWatch, cmd != nil, m.msgs)
	}
	if hasInfo(m, "[y/N]") || !hasInfo(m, "ブラウザで提出してください") {
		t.Fatalf("clean check must not ask y/N; msgs=%v", m.msgs)
	}
	next := pollUntilIdle(t, m)
	if h.latestN != 4 { // 基準 1 回 + 待機 3 回 (100, 100, 101)
		t.Fatalf("latest calls = %d, want 4", h.latestN)
	}
	if !hasInfo(m, "新しい提出: https://atcoder.jp/contests/abc460/submissions/101") || next == nil {
		t.Fatalf("expected tracking of #101; msgs=%v", m.msgs)
	}
	if _, ok := lastLineWith(m, "#101 判定待ち"); !ok || len(m.statusWatches) != 1 {
		t.Fatalf("status watch should start; msgs=%v", m.msgs)
	}
}

// まだ提出が 1 件もない問題でも、最初の提出を検知して追跡する。
func TestSubmitWatchFirstSubmission(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"", "", "7"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	pollUntilIdle(t, m)
	if !hasInfo(m, "新しい提出: https://atcoder.jp/contests/abc460/submissions/7") {
		t.Fatalf("msgs=%v", m.msgs)
	}
}

// リスクがあれば理由を出して y/N。Enter は中止 (提出準備しない)、y なら提出準備して待機。
func TestSubmitWatchConfirm(t *testing.T) {
	risky := SubmitCheck{Reasons: []string{"サンプルが全通過していません"}}
	h := &watchHooks{check: risky, ids: []string{"100"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	if m.submitWatch != submitWatchConfirming || !hasErr(m, "サンプルが全通過していません") || !hasInfo(m, "[y/N]") {
		t.Fatalf("expected confirm; state=%d msgs=%v", m.submitWatch, m.msgs)
	}
	// 確認待ち中の :submit は弾く。
	if c := m.execSubmitWatch(); c != nil || m.submitWatch != submitWatchConfirming {
		t.Fatal(":submit during confirm must be rejected")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if h.submitted != 0 || m.submitWatch != submitWatchIdle || !hasInfo(m, "提出準備を中止しました") {
		t.Fatalf("enter must cancel; submitted=%d state=%d", h.submitted, m.submitWatch)
	}

	h = &watchHooks{check: risky, ids: []string{"100"}}
	m = newWatchChat(h)
	_, cmd = m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if h.submitted != 1 || m.submitWatch != submitWatchWaiting || cmd == nil {
		t.Fatalf("y should prep and wait; submitted=%d state=%d", h.submitted, m.submitWatch)
	}
}

// 基準の最新提出が取れなければ (未ログイン等)、提出準備だけして追跡はしない。
func TestSubmitWatchBaselineError(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{""}, errs: []error{errors.New("ログインしていません")}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	_, cmd = m.Update(cmd())
	if h.submitted != 1 || cmd != nil || m.submitWatch != submitWatchIdle || !hasErr(m, "結果の追跡はできません: ログインしていません") {
		t.Fatalf("submitted=%d state=%d msgs=%v", h.submitted, m.submitWatch, m.msgs)
	}
}

// 提出準備 (コピー / ブラウザ) に失敗したら待機しない。
func TestSubmitWatchPrepError(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, prepErr: true, ids: []string{"100"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	_, cmd = m.Update(cmd())
	if cmd != nil || m.submitWatch != submitWatchIdle || !hasErr(m, "コピーできませんでした") {
		t.Fatalf("state=%d msgs=%v", m.submitWatch, m.msgs)
	}
}

// 問い合わせが続けて失敗したら待つのをやめる。1 回の失敗では続ける。
func TestSubmitWatchPollFails(t *testing.T) {
	e := errors.New("HTTP 500")
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100"}, errs: []error{nil, e, e, e}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	pollUntilIdle(t, m)
	if h.latestN != 4 || !hasErr(m, "新しい提出を確認できませんでした: HTTP 500") {
		t.Fatalf("latest=%d msgs=%v", h.latestN, m.msgs)
	}
}

// 10 分待っても提出が増えなければ打ち切り、:status を案内する。
func TestSubmitWatchGivesUp(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	m.submitWatchStarted = time.Now().Add(-submitWatchGiveUp - time.Second)
	pollUntilIdle(t, m)
	if m.submitWatch != submitWatchIdle || !hasInfo(m, "待つのをやめました") || !hasInfo(m, ":status") {
		t.Fatalf("state=%d msgs=%v", m.submitWatch, m.msgs)
	}
}

// 別 chat / 打ち直し前の古い token の tick・結果は捨てる。
func TestSubmitWatchIgnoresStaleToken(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100", "101"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	stale := m.submitWatchToken - 1
	if c := m.applySubmitWatchTick(submitWatchTickMsg{token: stale}); c != nil {
		t.Fatal("stale tick must be ignored")
	}
	m.Update(submitWatchPollMsg{token: stale, id: "101", url: "u"})
	if m.submitWatch != submitWatchWaiting || hasInfo(m, "新しい提出: ") {
		t.Fatalf("stale poll must be ignored; msgs=%v", m.msgs)
	}
}

// 準備中に解答が保存されて再起動したら (epoch 変化)、古いチェック結果では提出準備しない。
func TestSubmitWatchEpochChange(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	msg := cmd().(submitWatchPlanMsg)
	m.sessionN++
	m.Update(msg)
	if h.submitted != 0 || m.submitWatch != submitWatchIdle || !hasInfo(m, "解答が更新された") {
		t.Fatalf("submitted=%d msgs=%v", h.submitted, m.msgs)
	}
}

func TestSubmitWatchUnavailable(t *testing.T) {
	m := initialChatModel(ChatHeader{Submit: func() SubmitResult { return SubmitResult{} }}, fakeSpawn())
	_, cmd := m.execCommand(parseCommand("submit"))
	if cmd != nil || !hasInfo(m, "この画面では使えません") {
		t.Fatalf("msgs=%v", m.msgs)
	}
}

// 待機中に :submit を打ち直しても基準は前のものを使う。取り直すと、ブラウザで提出済みで
// まだ検知していない提出 (#101) が基準になって追跡されなくなる。
func TestSubmitWatchRetryKeepsBaseline(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100", "101"}}
	m := newWatchChat(h)
	_, cmd := m.execCommand(parseCommand("submit"))
	m.Update(cmd()) // 基準 100 で待機
	// ブラウザで #101 を提出した直後、検知前に打ち直す (2 回目の基準取得は 101 を返す)。
	_, cmd = m.execCommand(parseCommand("submit"))
	m.Update(cmd())
	if m.submitWatch != submitWatchWaiting || m.submitWatchPlan.baseline != "100" {
		t.Fatalf("baseline = %q, want 100 (kept); state=%d", m.submitWatchPlan.baseline, m.submitWatch)
	}
	pollUntilIdle(t, m)
	if !hasInfo(m, "新しい提出: https://atcoder.jp/contests/abc460/submissions/101") {
		t.Fatalf("#101 must be tracked; msgs=%v", m.msgs)
	}
}

// Ctrl+S と :submit の準備は重ならない (準備の二重実行・y/N の重なりを防ぐ)。
func TestSubmitWatchExclusiveWithCtrlS(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100"}}
	m := newWatchChat(h)
	m.execCommand(parseCommand("submit")) // preparing
	if c := m.submitPrep(); c != nil || !hasInfo(m, ":submit の提出準備中です") {
		t.Fatalf("Ctrl+S during :submit prep must be refused; msgs=%v", m.msgs)
	}

	m = newWatchChat(h)
	m.submitChecking = true // Ctrl+S のチェック中
	if c := m.execSubmitWatch(); c != nil || m.submitWatch != submitWatchIdle {
		t.Fatal(":submit during Ctrl+S check must be refused")
	}
	m.submitChecking, m.submitConfirm = false, true // Ctrl+S の y/N 待ち
	if c := m.execSubmitWatch(); c != nil || m.submitWatch != submitWatchIdle {
		t.Fatal(":submit during Ctrl+S confirm must be refused")
	}
}

// 同じ提出を 2 本追跡しない (:submit の検知のあと :status しても 1 行)。
func TestStatusWatchNoDuplicate(t *testing.T) {
	h := &watchHooks{ids: []string{"7"}}
	m := newWatchChat(h)
	if m.startStatusWatch("7", "u") == nil {
		t.Fatal("first watch should start")
	}
	if m.startStatusWatch("7", "u") != nil || len(m.statusWatches) != 1 {
		t.Fatalf("duplicate watch: %d", len(m.statusWatches))
	}
}

// 追跡フックが揃っていれば Ctrl+S も :submit と同じく提出を待って判定を追跡する (要件 085)。
func TestCtrlSTracksLikeSubmit(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100", "100", "101"}}
	m := newWatchChat(h)
	if !strings.Contains(m.input.Placeholder, "Ctrl+S で提出 (判定を追跡)") {
		t.Fatalf("placeholder=%q", m.input.Placeholder)
	}
	m, cmd := ctrlS(m)
	if cmd == nil || m.submitWatch != submitWatchPreparing || m.submitChecking {
		t.Fatalf("Ctrl+S must start the :submit flow; state=%d checking=%v", m.submitWatch, m.submitChecking)
	}
	m.Update(cmd())
	if h.submitted != 1 || m.submitWatch != submitWatchWaiting {
		t.Fatalf("submitted=%d state=%d", h.submitted, m.submitWatch)
	}
	pollUntilIdle(t, m)
	if !hasInfo(m, "新しい提出: https://atcoder.jp/contests/abc460/submissions/101") {
		t.Fatalf("#101 must be tracked; msgs=%v", m.msgs)
	}
}

// Ctrl+S でも準備中の再入は弾き、待機中の打ち直しは基準を引き継ぐ。
func TestCtrlSRefusedWhilePreparing(t *testing.T) {
	h := &watchHooks{check: SubmitCheck{Clean: true}, ids: []string{"100"}}
	m := newWatchChat(h)
	m, _ = ctrlS(m)
	if m, c := ctrlS(m); c != nil || !hasInfo(m, "(提出準備中です)") {
		t.Fatalf("second Ctrl+S during prep must be refused; msgs=%v", m.msgs)
	}
}
