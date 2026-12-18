package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/cry999/atcoder-daily-training/internal/config"
	"github.com/cry999/atcoder-daily-training/internal/solvestat"
)

// recordAutoCommitEnabled は config record.autocommit を返す (要件 086)。読込失敗は無効扱い。
func recordAutoCommitEnabled() bool {
	cfg, err := config.Load()
	return err == nil && cfg.Record.AutoCommit
}

// recordAutoCommit は完了状態の記録について解答ファイル 1 本を git commit し、chat に積む
// 結果行を返す (要件 086)。完了状態でなければ何もしない (nil)。git の出力は TUI を乱さない
// よう捕捉する。commit 失敗は記録保存の失敗にしない (行で伝えるだけ)。
func recordAutoCommit(rt recordTarget, st solvestat.Stat) []string {
	if !st.Complete() {
		return nil
	}
	if out, err := gitQuiet("add", "--", rt.path); err != nil {
		return []string{autoCommitFailLine(err, out)}
	}
	// 差分なし (= 同内容で commit 済み) なら commit しない。exit 0 = 差分なし。
	if _, err := gitQuiet("diff", "--cached", "--quiet", "--", rt.path); err == nil {
		return []string{"(commit する変更がありません)"}
	}
	subject, body := recordCommitMessage(rt, st)
	if out, err := gitQuiet("commit", "-m", subject, "-m", body, "--", rt.path); err != nil {
		return []string{autoCommitFailLine(err, out)}
	}
	hash, _ := gitQuiet("rev-parse", "--short", "HEAD")
	return []string{"commit しました: " + strings.TrimSpace(hash) + " " + subject}
}

// gitQuiet は git を出力捕捉で実行し、stdout+stderr を返す。
func gitQuiet(args ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

// autoCommitFailLine は git 失敗の案内行を作る。出力の最終行 (多くはエラー本文) を添える。
func autoCommitFailLine(err error, out string) string {
	msg := err.Error()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		msg = last
	}
	return "(auto commit に失敗しました: " + msg + ")"
}

// recordCommitMessage は完了記録から commit の件名と本文を組む (要件 086)。
// 件名: "exercise: <task_id> <AC|noAC> <実装> (目標 <目標>, <±差>)"。時間/目標が無ければ省く。
func recordCommitMessage(rt recordTarget, st solvestat.Stat) (subject, body string) {
	taskID := rt.contest + "_" + rt.letter
	verdict := "noAC"
	if st.AC != nil && *st.AC {
		verdict = "AC"
	}
	subject = fmt.Sprintf("exercise: %s %s", taskID, verdict)
	if st.DurationMs != 0 {
		subject += " " + fmtDurMs(st.DurationMs)
		if st.TargetMs > 0 {
			subject += fmt.Sprintf(" (目標 %s, %s)", fmtDurMs(st.TargetMs), signedDurMs(st.DurationMs-st.TargetMs))
		}
	}

	timeLine := "-"
	if st.DurationMs != 0 {
		timeLine = fmtDurMs(st.DurationMs)
		if st.TargetMs > 0 {
			diff := st.DurationMs - st.TargetMs
			label := "達成"
			if diff > 0 {
				label = "超過"
			}
			timeLine += fmt.Sprintf(" / 目標 %s (%s, %s)", fmtDurMs(st.TargetMs), signedDurMs(diff), label)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "contest:   %s\n", rt.contest)
	fmt.Fprintf(&b, "task:      %s\n", taskID)
	fmt.Fprintf(&b, "file:      %s\n", rt.path)
	fmt.Fprintf(&b, "ac:        %s\n", boolStr(st.AC))
	fmt.Fprintf(&b, "editorial: %s\n", boolStr(st.Editorial))
	fmt.Fprintf(&b, "time:      %s\n", timeLine)
	fmt.Fprintf(&b, "score:     k=%s t=%s c=%s i=%s v=%s\n",
		scoreStr(st.Score.Knowledge), scoreStr(st.Score.Translation), scoreStr(st.Score.Complexity),
		scoreStr(st.Score.Impl), scoreStr(st.Score.Verify))
	if !st.StartedAt.IsZero() {
		fmt.Fprintf(&b, "started:   %s\n", st.StartedAt.Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "solved:    %s", st.SolvedAt.Format(time.RFC3339))
	return subject, b.String()
}

// signedDurMs は差分を "+13m" / "-5m" で返す (0 は "+0m")。
func signedDurMs(ms int64) string {
	if ms < 0 {
		return fmtDurMs(ms)
	}
	return "+" + fmtDurMs(ms)
}
