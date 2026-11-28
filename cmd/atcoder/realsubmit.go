package main

import (
	"errors"
	"fmt"
	"sync"

	"github.com/cry999/atcoder-daily-training/internal/atcoder"
	"github.com/cry999/atcoder-daily-training/internal/config"
	"github.com/cry999/atcoder-daily-training/internal/mode"
	"github.com/cry999/atcoder-daily-training/internal/testexec"
	"github.com/cry999/atcoder-daily-training/internal/ui"
)

// chatRealSubmitFunc は start の chat の :submit フック (要件 082)。セッションを読み、提出される
// 中身 (Ctrl+S と同じ: solve-stat 除去 + [DEBUG] print コメントアウト) を組み、提出前チェック
// (サンプル実行) と提出フォームの取得・言語選択までを済ませた提出計画を返す。実際の POST は
// chat が y/N 確認を取った後に plan.Submit で 1 回だけ行う。
func chatRealSubmitFunc(contest, task string, lay mode.Mode, tolerance float64) ui.RealSubmitFunc {
	return func() (ui.RealSubmitPlan, error) {
		sess, err := loadSession()
		if err != nil {
			return ui.RealSubmitPlan{}, err
		}
		cfg, err := config.Load()
		if err != nil {
			return ui.RealSubmitPlan{}, err
		}

		src, err := buildSubmitSource(contest, task, lay, false)
		if err != nil {
			return ui.RealSubmitPlan{}, err
		}
		check := chatSubmitCheckFunc(contest, task, lay, tolerance)()

		screen := submitScreenName(contest, task)

		form, err := sess.FetchSubmitForm(contest)
		if err != nil {
			return ui.RealSubmitPlan{}, err
		}
		lang, err := atcoder.PickLanguage(form.Languages, cfg.EffectiveSubmitLanguage())
		if err != nil {
			return ui.RealSubmitPlan{}, err
		}

		summary := fmt.Sprintf("%s / %s / %d bytes", screen, lang.Name, len(src.Body))
		if src.DebugCommented > 0 {
			summary += fmt.Sprintf(" (DEBUG %d 行コメントアウト)", src.DebugCommented)
		}
		csrf := form.CSRF
		return ui.RealSubmitPlan{
			Summary: summary,
			Reasons: check.Reasons,
			Submit: func() ui.RealSubmitResult {
				sub, err := sess.Submit(contest, screen, lang, src.Body, csrf)
				if err != nil {
					return ui.RealSubmitResult{Err: err}
				}
				line := "提出しました: " + sub.URL
				if sub.ID != "" {
					line = fmt.Sprintf("提出しました: #%s %s", sub.ID, sub.URL)
				}
				return ui.RealSubmitResult{Lines: []string{line}, SubmissionID: sub.ID, SubmissionURL: sub.URL}
			},
		}, nil
	}
}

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

// chatLatestFunc は :status で現在の問題への最新の自分の提出を探すフック (要件 083)。
func chatLatestFunc(contest, task string) ui.LatestSubmissionFunc {
	return func() (string, string, error) {
		sess, err := loadSession()
		if err != nil {
			return "", "", err
		}
		id, err := sess.LatestSubmissionID(contest, submitScreenName(contest, task))
		if err != nil {
			return "", "", err
		}
		return id, atcoder.SubmissionURL(contest, id), nil
	}
}
