package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// RealSubmitPlan は :submit (要件 082) の提出計画。composition root の RealSubmitFunc が
// 提出前チェックと提出フォームの取得を済ませて返す。chat は Reasons と Summary を示して y/N を
// 問い、承認されたら Submit を (非同期に) 1 回だけ呼ぶ。
type RealSubmitPlan struct {
	Summary string                  // 確認行に出す提出内容 (例 "abc460_c / Python (CPython 3.13.7) / 1234 bytes")
	Reasons []string                // 提出前チェックで見つかったリスク (空ならクリーン)
	Submit  func() RealSubmitResult // 実際に POST する。承認後に 1 回だけ呼ぶ
}

// RealSubmitResult は実提出の結果。
type RealSubmitResult struct {
	Lines         []string // 成功時に積む行 (例 "提出しました: #123 <url>")
	Err           error
	SubmissionID  string // 取れたら結果の追跡を始める (要件 083)
	SubmissionURL string
}

// RealSubmitFunc は chat の :submit で呼ばれる提出準備フック。サンプル実行とネットワークを
// 伴うため chat は tea.Cmd で非同期に呼ぶ。internal/ui は atcoder / testexec を知らないため
// composition root が注入する (start のみ)。
type RealSubmitFunc func() (RealSubmitPlan, error)

type realSubmitPlanMsg struct {
	plan RealSubmitPlan
	err  error
}

type realSubmitDoneMsg struct{ res RealSubmitResult }

// realSubmitState は :submit の進行状態。idle 以外の間は :submit を受け付けない (二重提出防止)。
type realSubmitState int

const (
	realSubmitIdle realSubmitState = iota
	realSubmitPreparing
	realSubmitConfirming
	realSubmitSending
)

// execRealSubmit は :submit を処理する。準備 (チェック + フォーム取得) を非同期に始める。
func (m *chatModel) execRealSubmit() tea.Cmd {
	m.returnFromCommand()
	if m.header.RealSubmit == nil {
		m.addInfoLine("(AtCoder への提出はこの画面では使えません)")
		m.refreshViewport()
		return nil
	}
	if m.realSubmit != realSubmitIdle {
		m.addInfoLine("(提出処理中です)")
		m.refreshViewport()
		return nil
	}
	m.realSubmit = realSubmitPreparing
	m.addInfoLine("(提出の準備中… サンプル確認 + 提出フォーム取得)")
	m.refreshViewport()
	fn := m.header.RealSubmit
	return func() tea.Msg {
		plan, err := fn()
		return realSubmitPlanMsg{plan: plan, err: err}
	}
}

// applyRealSubmitPlan は準備完了を反映する。成功なら理由と提出内容を出して y/N 確認へ。
func (m *chatModel) applyRealSubmitPlan(msg realSubmitPlanMsg) {
	if msg.err != nil {
		m.realSubmit = realSubmitIdle
		m.addErrLine("(提出できません: " + msg.err.Error() + ")")
		return
	}
	for _, r := range msg.plan.Reasons {
		m.addErrLine("提出前チェック: " + r)
	}
	m.addInfoLine("提出: " + msg.plan.Summary)
	m.addInfoLine("AtCoder に提出しますか? [y/N]")
	m.realSubmitPlan = msg.plan
	m.realSubmit = realSubmitConfirming
}

// answerRealSubmit は確認待ちの打鍵を y/N の回答として消費する。y なら非同期に送信する。
func (m *chatModel) answerRealSubmit(msg tea.KeyMsg) tea.Cmd {
	plan := m.realSubmitPlan
	m.realSubmitPlan = RealSubmitPlan{}
	switch msg.String() {
	case "y", "Y":
		m.realSubmit = realSubmitSending
		m.addInfoLine("(提出中…)")
		return func() tea.Msg { return realSubmitDoneMsg{res: plan.Submit()} }
	default:
		m.realSubmit = realSubmitIdle
		m.addInfoLine("(提出を中止しました)")
		return nil
	}
}

// applyRealSubmitDone は送信結果を反映し、提出 ID が取れていれば結果の追跡を始める (要件 083)。
func (m *chatModel) applyRealSubmitDone(msg realSubmitDoneMsg) tea.Cmd {
	m.realSubmit = realSubmitIdle
	if msg.res.Err != nil {
		m.addErrLine("(提出に失敗しました: " + msg.res.Err.Error() + ")")
		return nil
	}
	for _, l := range msg.res.Lines {
		m.addInfoLine(l)
	}
	return m.startStatusWatch(msg.res.SubmissionID, msg.res.SubmissionURL)
}
