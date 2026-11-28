package ui

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// SubmissionStatus は提出 1 件のジャッジ状態 (要件 083)。composition root が atcoder の結果を写す。
type SubmissionStatus struct {
	Label    string        // "WJ" / "5/12" / "AC" など
	Done     bool          // 確定したか
	Score    string        // 得点
	Time     string        // 実行時間 (確定後)
	Memory   string        // メモリ (確定後)
	Interval time.Duration // 次のポーリングまでの目安 (0 なら既定)
}

// SubmissionStatusFunc は提出 id の状態を 1 回取得するフック (ネットワーク。chat が非同期に呼ぶ)。
type SubmissionStatusFunc func(id string) (SubmissionStatus, error)

// LatestSubmissionFunc は現在の問題への自分の最新の提出 (id, URL) を返すフック (:status / :submit)。
// 提出がまだなければ id は "" (エラーではない)。
type LatestSubmissionFunc func() (id, url string, err error)

const (
	statusDefaultInterval = 1500 * time.Millisecond
	statusGiveUpAfter     = 10 * time.Minute
	statusMaxFails        = 3
)

// statusWatchSeq は追跡ごとの一意な token。問題移動で chat が作り直されたとき、旧 chat の
// 追跡結果を新 chat が token 不一致で捨てられるよう、chat を跨いで一意にする。
var statusWatchSeq atomic.Int64

// statusWatch は追跡中の提出 1 件。line は更新する chat 行の index (msgs は削られない)。
type statusWatch struct {
	id      string
	url     string
	line    int
	started time.Time
	fails   int
}

type statusResultMsg struct {
	token int64
	st    SubmissionStatus
	err   error
}

type statusTickMsg struct{ token int64 }

type latestSubmissionMsg struct {
	id, url string
	err     error
}

// startStatusWatch は提出 id の追跡を始める: 状態行を 1 本積み、最初の取得を発行する。
func (m *chatModel) startStatusWatch(id, url string) tea.Cmd {
	if m.header.SubmissionStatus == nil || id == "" {
		return nil
	}
	for _, w := range m.statusWatches {
		if w.id == id {
			return nil // 既に追跡中 (:submit の検知と :status が重なった) なら 2 行にしない
		}
	}
	token := statusWatchSeq.Add(1)
	if m.statusWatches == nil {
		m.statusWatches = map[int64]*statusWatch{}
	}
	m.addInfoLine(fmt.Sprintf("#%s 判定待ち…", id))
	m.statusWatches[token] = &statusWatch{id: id, url: url, line: len(m.msgs) - 1, started: time.Now()}
	return m.fetchStatusCmd(token, id)
}

func (m *chatModel) fetchStatusCmd(token int64, id string) tea.Cmd {
	fn := m.header.SubmissionStatus
	return func() tea.Msg {
		st, err := fn(id)
		return statusResultMsg{token: token, st: st, err: err}
	}
}

// formatStatus は状態行の文言を組む純粋関数。
func formatStatus(id string, st SubmissionStatus) string {
	if !st.Done {
		return fmt.Sprintf("#%s %s (判定中…)", id, st.Label)
	}
	parts := []string{"#" + id + " " + st.Label}
	for _, p := range []string{st.Time, st.Memory} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if st.Score != "" {
		parts = append(parts, st.Score+" 点")
	}
	return strings.Join(parts, "  ")
}

// applyStatusResult は 1 回分の取得結果を反映し、判定中なら次の tick を発行する。
func (m *chatModel) applyStatusResult(msg statusResultMsg) tea.Cmd {
	w, ok := m.statusWatches[msg.token]
	if !ok {
		return nil // 別 chat の追跡 / 打ち切り済み
	}
	interval := statusDefaultInterval
	if msg.err != nil {
		w.fails++
		if w.fails >= statusMaxFails {
			m.msgs[w.line] = chatLine{kind: kindErr, text: fmt.Sprintf("#%s 結果を取得できませんでした: %v (%s)", w.id, msg.err, w.url)}
			delete(m.statusWatches, msg.token)
			return nil
		}
	} else {
		w.fails = 0
		kind := kindInfo
		if msg.st.Done && msg.st.Label != "AC" {
			kind = kindErr
		}
		m.msgs[w.line] = chatLine{kind: kind, text: formatStatus(w.id, msg.st)}
		if msg.st.Done {
			delete(m.statusWatches, msg.token)
			return nil
		}
		if msg.st.Interval > interval {
			interval = msg.st.Interval
		}
	}
	if time.Since(w.started) > statusGiveUpAfter {
		m.addInfoLine(fmt.Sprintf("(#%s の判定待ちを打ち切りました: %s)", w.id, w.url))
		delete(m.statusWatches, msg.token)
		return nil
	}
	token := msg.token
	return tea.Tick(interval, func(time.Time) tea.Msg { return statusTickMsg{token: token} })
}

// applyStatusTick は次の取得を発行する (打ち切り済みなら何もしない)。
func (m *chatModel) applyStatusTick(msg statusTickMsg) tea.Cmd {
	w, ok := m.statusWatches[msg.token]
	if !ok {
		return nil
	}
	return m.fetchStatusCmd(msg.token, w.id)
}

// execStatus は :status — 現在の問題への最新の自分の提出を探して追跡する (要件 083)。
func (m *chatModel) execStatus() tea.Cmd {
	m.returnFromCommand()
	if m.header.LatestSubmission == nil || m.header.SubmissionStatus == nil {
		m.addInfoLine("(提出結果の確認はこの画面では使えません)")
		m.refreshViewport()
		return nil
	}
	m.addInfoLine("(最新の提出を確認中…)")
	m.refreshViewport()
	fn := m.header.LatestSubmission
	return func() tea.Msg {
		id, url, err := fn()
		return latestSubmissionMsg{id: id, url: url, err: err}
	}
}

func (m *chatModel) applyLatestSubmission(msg latestSubmissionMsg) tea.Cmd {
	if msg.err != nil {
		m.addErrLine("(" + msg.err.Error() + ")")
		return nil
	}
	if msg.id == "" {
		m.addInfoLine("(この問題への提出はまだありません)")
		return nil
	}
	m.addInfoLine("最新の提出: " + msg.url)
	return m.startStatusWatch(msg.id, msg.url)
}
