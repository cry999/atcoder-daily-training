package main

import (
	"errors"
	"sync"

	"github.com/cry999/atcoder-daily-training/internal/atcoder"
	"github.com/cry999/atcoder-daily-training/internal/testexec"
	"github.com/cry999/atcoder-daily-training/internal/ui"
)

// loadSession は保存済みセッションを読む。未ログインは login を案内するエラーにする。
func loadSession() (*atcoder.Session, error) {
	sess, err := atcoder.Load()
	if errors.Is(err, atcoder.ErrNoSession) {
		return nil, errors.New("ログインしていません。`atcoder login` でブラウザの REVEL_SESSION を取り込んでください")
	}
	return sess, err
}

// submitScreenName は提出先 / 提出一覧の task screen name。meta.toml の url override を
// 尊重する (Ctrl+S と同じ。例: abc107 D → arc101_b)。
func submitScreenName(contest, task string) string {
	if m, err := testexec.LoadMeta(contest, task); err == nil {
		return effectiveScreenName(task, m.URL)
	}
	return task
}

// chatStatusFunc は提出結果の追跡で 1 回分の状態を取るフック (要件 083)。セッションは最初の
// 呼び出しで読み、以降のポーリングでは同じ接続 (cookie jar) を使い回す。
func chatStatusFunc(contest string) ui.SubmissionStatusFunc {
	var (
		mu   sync.Mutex
		sess *atcoder.Session
	)
	return func(id string) (ui.SubmissionStatus, error) {
		mu.Lock()
		if sess == nil {
			s, err := loadSession()
			if err != nil {
				mu.Unlock()
				return ui.SubmissionStatus{}, err
			}
			sess = s
		}
		cur := sess
		mu.Unlock()
		st, err := cur.Status(contest, id)
		if err != nil {
			return ui.SubmissionStatus{}, err
		}
		return ui.SubmissionStatus{
			Label: st.Label, Done: st.Done, Score: st.Score,
			Time: st.Time, Memory: st.Memory, Interval: st.Interval,
		}, nil
	}
}

// chatLatestFunc は現在の問題への最新の自分の提出を探すフック。:status の追跡対象 (要件 083) と、
// :submit がブラウザ提出を検知する基準・ポーリング (要件 082) に使う。
//
// :submit は 3 秒ごとに呼ぶので、セッションは最初の呼び出しで読んで使い回す (chatStatusFunc と同じ)。
func chatLatestFunc(contest, task string) ui.LatestSubmissionFunc {
	var (
		mu   sync.Mutex
		sess *atcoder.Session
	)
	return func() (string, string, error) {
		mu.Lock()
		if sess == nil {
			s, err := loadSession()
			if err != nil {
				mu.Unlock()
				return "", "", err
			}
			sess = s
		}
		cur := sess
		mu.Unlock()
		id, err := cur.LatestSubmissionID(contest, submitScreenName(contest, task))
		if errors.Is(err, atcoder.ErrNoSubmission) {
			return "", "", nil // 提出なし (:submit はこれを「提出前の基準」にする)
		}
		if err != nil {
			return "", "", err
		}
		return id, atcoder.SubmissionURL(contest, id), nil
	}
}
