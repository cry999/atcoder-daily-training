package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/term"

	"github.com/cry999/atcoder-daily-training/internal/cliargs"
	"github.com/cry999/atcoder-daily-training/internal/testexec"
	"github.com/cry999/atcoder-daily-training/internal/ui"
)

// cmdProblem は `atcoder problem <contest> --task <task>` (または task URL) で問題文を
// 簡易 Markdown としてターミナルに表示する (要件 079)。statement.md が未キャッシュなら
// 問題ページを 1 回取得する (login 済みなら開催中の問題も取れる。要件 078)。
func cmdProblem(args []string) (int, error) {
	flagArgs, positionals := cliargs.Split(args)
	fs := flag.NewFlagSet("problem", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	taskFlag := addTaskFlag(fs)
	refresh := fs.Bool("refresh", false, "Re-fetch the problem page instead of using the cached statement.md")
	noPager := fs.Bool("no-pager", false, "Print to stdout without a pager")
	if err := fs.Parse(flagArgs); err != nil {
		return 2, err
	}
	contest, task, err := resolveMetaTarget(positionals, *taskFlag)
	if err != nil {
		return 2, err
	}

	path, err := ensureStatementQuiet(contest, task, *refresh)
	if err != nil {
		return 1, err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return 1, err
	}

	// パイプ先や --no-pager では素の Markdown を出す (他ツールへ流しやすくする)。
	if *noPager || !ui.IsStdoutTerminal() {
		os.Stdout.Write(body)
		return 0, nil
	}
	// 端末では glamour で描画してからページャに流す (要件 081)。描画に失敗したら素の Markdown。
	out := body
	if lines, err := ui.RenderMarkdown(string(body), terminalWidth(), ui.MarkdownStyle("auto")); err == nil {
		out = []byte(strings.Join(lines, "\n") + "\n")
	}
	if argv := pagerArgv(os.Getenv("PAGER"), exec.LookPath); argv != nil {
		c := exec.Command(argv[0], argv[1:]...)
		c.Stdin, c.Stdout, c.Stderr = bytes.NewReader(out), os.Stdout, os.Stderr
		if err := c.Run(); err == nil {
			return 0, nil
		}
		// ページャが起動できない / 異常終了 → stdout に直接出す。
	}
	os.Stdout.Write(out)
	return 0, nil
}

// terminalWidth は stdout の端末幅 (取れなければ 80)。読みやすさのため 100 桁で頭打ちにする。
func terminalWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 80
	}
	if w > 100 {
		return 100
	}
	return w
}

// ensureStatementQuiet は statement.md を用意する。取得進捗は stdout を汚さないよう
// stderr に出す (stdout は Markdown 本文だけにしてパイプしやすくする)。
func ensureStatementQuiet(contest, task string, refresh bool) (string, error) {
	if !refresh {
		if fi, err := os.Stat(testexec.StatementPath(contest, task)); err == nil && fi.Size() > 0 {
			return testexec.StatementPath(contest, task), nil
		}
	}
	fmt.Fprintf(os.Stderr, "Fetching %s/%s from AtCoder...\n", contest, task)
	return testexec.EnsureStatement(testexec.NewSummaryReporter(), contest, task, refresh)
}

// pagerArgv はページャの argv を決める純粋関数 (描画済みの本文を stdin で渡す)。$PAGER (空白区切り) を優先し、未設定なら
// less -R (PATH にあれば)。どちらも無ければ nil (= ページャ無しで直接出す)。
func pagerArgv(pagerEnv string, lookPath func(string) (string, error)) []string {
	if f := strings.Fields(pagerEnv); len(f) > 0 {
		return f
	}
	if _, err := lookPath("less"); err == nil {
		return []string{"less", "-R"}
	}
	return nil
}

// chatProblemFunc は chat の :problem フック (要件 079 / 080)。statement.md を用意し (未キャッシュ
// なら取得。chat から非同期に呼ばれるので進捗は出さない)、本文行を返す。chat はそれを内蔵
// ビューアで開き、入力例を選んで実行できる。
func chatProblemFunc(contest, task string) ui.ProblemFunc {
	return func() ui.ProblemPlan {
		path, err := testexec.EnsureStatement(testexec.NewSummaryReporter(), contest, task, false)
		if err != nil {
			return ui.ProblemPlan{Err: err}
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return ui.ProblemPlan{Err: err}
		}
		return ui.ProblemPlan{Lines: strings.Split(strings.TrimRight(string(body), "\n"), "\n")}
	}
}
