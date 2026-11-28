package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ProblemPlan は :problem (要件 079 / 080) の結果。composition root の ProblemFunc が返す。
//   - Lines: 問題文 (Markdown) の行。chat 内の全画面ビューアで開く。
//   - Err:   取得失敗。err 行 1 本を出して chat は継続する。
type ProblemPlan struct {
	Lines []string
	Err   error
}

// ProblemFunc は chat の :problem で呼ばれる問題文取得フック。未キャッシュなら fetch を伴う
// ため chat は tea.Cmd で非同期に呼ぶ。internal/ui は testexec を知らないため composition
// root が注入する。
type ProblemFunc func() ProblemPlan

// problemReadyMsg は :problem の準備 (問題文の用意) の完了通知。
type problemReadyMsg struct{ plan ProblemPlan }

// execProblem は :problem を処理する。フック未注入なら案内のみ。準備は非同期に回す。
func (m *chatModel) execProblem() tea.Cmd {
	m.returnFromCommand()
	if m.header.Problem == nil {
		m.addInfoLine("(問題文の表示はこの画面では使えません)")
		m.refreshViewport()
		return nil
	}
	m.addInfoLine("(問題文を開きます…)")
	m.refreshViewport()
	fn := m.header.Problem
	return func() tea.Msg { return problemReadyMsg{plan: fn()} }
}

// applyProblemReady は準備完了を反映する。成功ならビューアを開いて modeProblem へ。
func (m *chatModel) applyProblemReady(msg problemReadyMsg) {
	p := msg.plan
	if p.Err != nil {
		m.addErrLine("(" + p.Err.Error() + ")")
		return
	}
	if len(p.Lines) == 0 {
		m.addErrLine("(問題文が空です)")
		return
	}
	m.problem = newProblemView(p.Lines, MarkdownStyle("dark"))
	m.mode = modeProblem
}

// problemBodyHeight はビューアの本文に使える行数 (ヘッダとフッタ 1 行を除く)。
func (m *chatModel) problemBodyHeight() int {
	h := m.height - lipgloss.Height(m.renderHeader()) - 1
	if h < 3 {
		h = 3
	}
	return h
}

// updateProblem は modeProblem のキー処理。閉じる / 入力例の実行 (:test NN) を捌く (要件 080)。
func (m *chatModel) updateProblem(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	act := m.problem.handleKey(msg, m.problemBodyHeight())
	if !act.close {
		return m, nil
	}
	m.problem = nil
	m.mode = modeInsert
	if act.run > 0 {
		// 入力例 N は tests/NN.in と同じ順序で保存されている (同じ HTML から抽出)。
		return m.execTest(fmt.Sprintf("%02d", act.run))
	}
	m.addInfoLine("(問題文を閉じました)")
	m.refreshViewport()
	return m, nil
}
