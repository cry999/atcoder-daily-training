package ui

import (
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// ProblemPlan は :problem (要件 079) の表示計画。composition root の ProblemFunc が返す。
//   - Exec 非 nil: ページャを前面起動する (Ctrl+E のエディタと同じく tea.ExecProcess で回す)。
//   - Exec nil:    ページャが無いときのフォールバック。Lines を chat に info 行で積む。
//   - Err 非 nil:  取得失敗。err 行 1 本を出して chat は継続する。
type ProblemPlan struct {
	Exec  *exec.Cmd
	Lines []string
	Err   error
}

// ProblemFunc は chat の :problem で呼ばれる問題文表示フック。未キャッシュなら fetch を伴う
// ため chat は tea.Cmd で非同期に呼ぶ。internal/ui は testexec / ページャを知らないため
// composition root が注入する。
type ProblemFunc func() ProblemPlan

// problemReadyMsg は :problem の準備 (問題文の用意 + ページャ計画) の完了通知。
type problemReadyMsg struct{ plan ProblemPlan }

// problemDoneMsg はページャ (tea.ExecProcess) の終了通知。
type problemDoneMsg struct{ err error }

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

// applyProblemReady は準備完了を反映する。ページャを起動するなら tea.Cmd を返す。
func (m *chatModel) applyProblemReady(msg problemReadyMsg) tea.Cmd {
	p := msg.plan
	if p.Err != nil {
		m.addErrLine("(" + p.Err.Error() + ")")
		return nil
	}
	if p.Exec != nil {
		return tea.ExecProcess(p.Exec, func(err error) tea.Msg { return problemDoneMsg{err: err} })
	}
	for _, l := range p.Lines {
		m.addInfoLine(l)
	}
	return nil
}

// applyProblemDone はページャ終了を反映する。
func (m *chatModel) applyProblemDone(msg problemDoneMsg) {
	if msg.err != nil {
		m.addErrLine("(ページャ終了: " + msg.err.Error() + ")")
		return
	}
	m.addInfoLine("(問題文を閉じました)")
}
