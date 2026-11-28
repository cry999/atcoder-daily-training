package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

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

	if !*noPager && ui.IsStdoutTerminal() {
		if argv := pagerArgv(os.Getenv("PAGER"), exec.LookPath); argv != nil {
			c := exec.Command(argv[0], append(argv[1:], path)...)
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := c.Run(); err == nil {
				return 0, nil
			}
			// ページャが起動できない / 異常終了 → stdout に直接出す。
		}
	}
	os.Stdout.Write(body)
	return 0, nil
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

// pagerArgv はページャの argv を決める純粋関数。$PAGER (空白区切り) を優先し、未設定なら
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

// chatProblemFunc は chat の :problem フック (要件 079)。statement.md を用意し (未キャッシュ
// なら取得。chat から非同期に呼ばれるので進捗は出さない)、ページャ計画を返す。ページャが
// 無ければ本文行を chat に積むフォールバックにする。
func chatProblemFunc(contest, task string) ui.ProblemFunc {
	return func() ui.ProblemPlan {
		path, err := testexec.EnsureStatement(testexec.NewSummaryReporter(), contest, task, false)
		if err != nil {
			return ui.ProblemPlan{Err: err}
		}
		if argv := pagerArgv(os.Getenv("PAGER"), exec.LookPath); argv != nil {
			return ui.ProblemPlan{Exec: exec.Command(argv[0], append(argv[1:], path)...)}
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return ui.ProblemPlan{Err: err}
		}
		return ui.ProblemPlan{Lines: strings.Split(strings.TrimRight(string(body), "\n"), "\n")}
	}
}
