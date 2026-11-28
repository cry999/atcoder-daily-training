package main

import (
	"errors"
	"fmt"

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
		sess, err := atcoder.Load()
		if errors.Is(err, atcoder.ErrNoSession) {
			return ui.RealSubmitPlan{}, errors.New("ログインしていません。`atcoder login` でブラウザの REVEL_SESSION を取り込んでください")
		}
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

		// 提出先 screen name は meta.toml の url override を尊重する (Ctrl+S と同じ)。
		screen := task
		if m, err := testexec.LoadMeta(contest, task); err == nil {
			screen = effectiveScreenName(task, m.URL)
		}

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
				return ui.RealSubmitResult{Lines: []string{line}}
			},
		}, nil
	}
}
