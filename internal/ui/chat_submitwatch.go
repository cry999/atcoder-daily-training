package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// :submit (要件 082) — ブラウザで提出してもらい、その提出の判定を chat で追跡する。
//
// AtCoder の提出フォームは Cloudflare Turnstile (人間確認) で保護されており、CLI からは
// 提出できない (突破はしない)。そこで :submit は Ctrl+S と同じ提出準備 (サンプル確認 →
// コピー + 提出ページをブラウザで開く) を行い、開く前に控えた「最新の自分の提出」から
// 提出が増えるのを待って、新しい提出の判定追跡 (要件 083) に繋ぐ。
// 使うフックは Submit / SubmitCheck (Ctrl+S と共有) と LatestSubmission / SubmissionStatus
// (:status と共有) で、:submit 専用のフックは持たない。

const (
	submitWatchInterval = 3 * time.Second  // 新しい提出が現れるまでの問い合わせ間隔
	submitWatchGiveUp   = 10 * time.Minute // これを過ぎたら待つのをやめる (:status で確認できる)
)

// submitWatchState は :submit の進行状態。preparing / confirming の間は :submit を弾く。
type submitWatchState int

const (
	submitWatchIdle       submitWatchState = iota
	submitWatchPreparing                   // サンプル確認 + 提出前の最新提出を取得中
	submitWatchConfirming                  // サンプルにリスクがあり y/N 待ち
	submitWatchWaiting                     // ブラウザでの提出待ち (最新提出をポーリング中)
)

// submitWatchPlanMsg は準備 (サンプル確認 + 基準となる最新提出の取得) の完了を運ぶ。
type submitWatchPlanMsg struct {
	epoch       int
	check       SubmitCheck
	baseline    string // 提出前の最新の自分の提出 id ("" なら提出なし)
	baselineErr error  // 取れなければ追跡はせず、提出準備だけ行う
}

type submitWatchTickMsg struct{ token int64 }

type submitWatchPollMsg struct {
	token   int64
	id, url string
	err     error
}

// canSubmitWatch は提出 + 判定追跡のフックが揃っているか。揃っていれば Ctrl+S も
// :submit と同じ動き (提出準備 → ブラウザ提出待ち → 判定追跡) になる。
func (m *chatModel) canSubmitWatch() bool {
	return m.header.Submit != nil && m.header.LatestSubmission != nil && m.header.SubmissionStatus != nil
}

// execSubmitWatch は :submit を処理する。command モードから戻って準備を始める。
func (m *chatModel) execSubmitWatch() tea.Cmd {
	m.returnFromCommand()
	if !m.canSubmitWatch() {
		m.addInfoLine("(提出と結果の追跡はこの画面では使えません。Ctrl+S で提出準備できます)")
		m.refreshViewport()
		return nil
	}
	return m.startSubmitWatch()
}

// startSubmitWatch は提出準備 + 追跡を非同期に始める (:submit と Ctrl+S の共通入口)。
// 呼び出し側で canSubmitWatch を確認しておくこと。
func (m *chatModel) startSubmitWatch() tea.Cmd {
	if m.submitWatch == submitWatchPreparing || m.submitWatch == submitWatchConfirming || m.submitChecking || m.submitConfirm {
		// Ctrl+S の提出準備中も弾く (準備が二重に走り、y/N が重なるのを防ぐ)。
		m.addInfoLine("(提出準備中です)")
		m.refreshViewport()
		return nil
	}
	// 待機中に打ち直したら前の待機を捨てる。ただし基準は前のものを引き継ぐ: 取り直すと、
	// ブラウザで提出済みでまだ検知していない提出が基準になり、追跡されなくなる。
	m.submitWatchKeepBaseline = m.submitWatch == submitWatchWaiting
	m.submitWatchToken = 0
	m.submitWatch = submitWatchPreparing
	m.addInfoLine("(提出準備中… サンプル確認)")
	m.refreshViewport()
	check, latest, epoch := m.header.SubmitCheck, m.header.LatestSubmission, m.sessionN
	return func() tea.Msg {
		msg := submitWatchPlanMsg{epoch: epoch, check: SubmitCheck{Clean: true}}
		if check != nil {
			msg.check = check()
		}
		msg.baseline, _, msg.baselineErr = latest()
		return msg
	}
}

// applySubmitWatchPlan は準備完了を反映する。リスクがあれば y/N、なければそのまま提出準備へ。
func (m *chatModel) applySubmitWatchPlan(msg submitWatchPlanMsg) tea.Cmd {
	if m.submitWatch != submitWatchPreparing {
		return nil
	}
	if m.submitWatchKeepBaseline {
		msg.baseline, msg.baselineErr = m.submitWatchPlan.baseline, nil
		m.submitWatchKeepBaseline = false // 中止でも次の :submit に持ち越さない
	}
	if msg.epoch != m.sessionN {
		// 準備中に解答が保存されて再起動した: チェック結果が古いので出し直してもらう。
		m.submitWatch = submitWatchIdle
		m.addInfoLine("(解答が更新されたので提出準備をやめました。もう一度 :submit してください)")
		return nil
	}
	m.submitWatchPlan = msg
	if !msg.check.Clean {
		for _, r := range msg.check.Reasons {
			m.addErrLine("提出前チェック: " + r)
		}
		m.addInfoLine("このまま提出準備しますか? [y/N]")
		m.submitWatch = submitWatchConfirming
		return nil
	}
	return m.beginSubmitWatch()
}

// answerSubmitWatch は確認待ちの打鍵を y/N の回答として消費する。
func (m *chatModel) answerSubmitWatch(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		return m.beginSubmitWatch()
	default:
		m.submitWatch = submitWatchIdle
		m.addInfoLine("(提出準備を中止しました)")
		return nil
	}
}

// beginSubmitWatch は提出準備 (コピー + ブラウザ) を行い、新しい提出の待機を始める。
func (m *chatModel) beginSubmitWatch() tea.Cmd {
	plan := m.submitWatchPlan
	m.submitWatch = submitWatchIdle
	if !m.doSubmit() {
		return nil
	}
	if plan.baselineErr != nil {
		m.addErrLine("(結果の追跡はできません: " + plan.baselineErr.Error() + ")")
		return nil
	}
	m.submitWatch = submitWatchWaiting
	m.submitWatchToken = statusWatchSeq.Add(1)
	m.submitWatchStarted = time.Now()
	m.submitWatchFails = 0
	m.addInfoLine("ブラウザで提出してください。新しい提出が現れたら判定を追跡します")
	return submitWatchTick(m.submitWatchToken)
}

func submitWatchTick(token int64) tea.Cmd {
	return tea.Tick(submitWatchInterval, func(time.Time) tea.Msg { return submitWatchTickMsg{token: token} })
}

// applySubmitWatchTick は最新提出の問い合わせを 1 回発行する (打ち切り / 別 chat なら何もしない)。
func (m *chatModel) applySubmitWatchTick(msg submitWatchTickMsg) tea.Cmd {
	if m.submitWatch != submitWatchWaiting || msg.token != m.submitWatchToken {
		return nil
	}
	fn, token := m.header.LatestSubmission, msg.token
	return func() tea.Msg {
		id, url, err := fn()
		return submitWatchPollMsg{token: token, id: id, url: url, err: err}
	}
}

// applySubmitWatchPoll は問い合わせ結果を反映する。提出が増えていれば判定の追跡に移る。
func (m *chatModel) applySubmitWatchPoll(msg submitWatchPollMsg) tea.Cmd {
	if m.submitWatch != submitWatchWaiting || msg.token != m.submitWatchToken {
		return nil
	}
	if msg.err != nil {
		m.submitWatchFails++
		if m.submitWatchFails >= statusMaxFails {
			m.submitWatch = submitWatchIdle
			m.addErrLine("(新しい提出を確認できませんでした: " + msg.err.Error() + "。提出後に :status で確認できます)")
			return nil
		}
	} else {
		m.submitWatchFails = 0
		if msg.id != "" && msg.id != m.submitWatchPlan.baseline {
			m.submitWatch = submitWatchIdle
			m.addInfoLine("新しい提出: " + msg.url)
			return m.startStatusWatch(msg.id, msg.url)
		}
	}
	if time.Since(m.submitWatchStarted) > submitWatchGiveUp {
		m.submitWatch = submitWatchIdle
		m.addInfoLine(fmt.Sprintf("(%d 分待っても新しい提出が見つからないので待つのをやめました。提出後に :status で確認できます)", int(submitWatchGiveUp/time.Minute)))
		return nil
	}
	return submitWatchTick(msg.token)
}
