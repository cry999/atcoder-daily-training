package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/cry999/atcoder-daily-training/internal/config"
	"github.com/cry999/atcoder-daily-training/internal/mode"
	"github.com/cry999/atcoder-daily-training/internal/solvestat"
)

func completeStat() solvestat.Stat {
	jst := time.FixedZone("JST", 9*3600)
	st := solvestat.Empty()
	st.StartedAt = time.Date(2026, 12, 18, 10, 22, 0, 0, jst)
	st.SolvedAt = time.Date(2026, 12, 18, 11, 25, 0, 0, jst)
	st.DurationMs = int64(63 * time.Minute / time.Millisecond)
	st.TargetMs = int64(50 * time.Minute / time.Millisecond)
	st.AC = solvestat.BoolPtr(true)
	st.Editorial = solvestat.BoolPtr(false)
	st.Score = solvestat.Score{Knowledge: 3, Translation: 2, Complexity: 3, Impl: 1, Verify: 0}
	return st
}

func TestRecordCommitMessage(t *testing.T) {
	rt := recordTarget{path: "exercise/2026/12/18/abc410_g.py", contest: "abc410", task: "g", letter: "g"}
	st := completeStat()
	subj, body := recordCommitMessage(rt, st)
	if want := "exercise: abc410_g AC 1h3m (目標 50m, +13m)"; subj != want {
		t.Errorf("subject = %q, want %q", subj, want)
	}
	for _, want := range []string{
		"task:      abc410_g", "file:      exercise/2026/12/18/abc410_g.py", "editorial: false",
		"time:      1h3m / 目標 50m (+13m, 超過)", "score:     k=3 t=2 c=3 i=1 v=0",
		"started:   2026-12-18T10:22:00+09:00", "solved:    2026-12-18T11:25:00+09:00",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body に %q が無い:\n%s", want, body)
		}
	}

	// noAC・目標なし・時間なし。
	st.AC = solvestat.BoolPtr(false)
	st.TargetMs = 0
	if subj, _ := recordCommitMessage(rt, st); subj != "exercise: abc410_g noAC 1h3m" {
		t.Errorf("subject (目標なし) = %q", subj)
	}
	st.DurationMs = 0
	if subj, _ := recordCommitMessage(rt, st); subj != "exercise: abc410_g noAC" {
		t.Errorf("subject (時間なし) = %q", subj)
	}
}

// git repo を一時ディレクトリに作り、chat の :record edit 保存で解答ファイルだけが commit されるか。
func TestChatRecordEditSave_AutoCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	chatRecordEnv(t)
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")
	mustGit(t, "init", "-q")
	mustGit(t, "commit", "-q", "--allow-empty", "-m", "init")

	rec := chatRecordFunc(chatRecContest, chatRecTask, mode.Contest{})
	if _, err := rec([]string{"start"}); err != nil {
		t.Fatal(err)
	}
	save := chatRecordEditSaveFunc(chatRecContest, chatRecTask, mode.Contest{})
	load := chatRecordEditLoadFunc(chatRecContest, chatRecTask, mode.Contest{})

	// autocommit off (既定) では完了状態でも commit しない。
	st := completeStat()
	if _, err := save(st); err != nil {
		t.Fatal(err)
	}
	if n := gitOut(t, "rev-list", "--count", "HEAD"); n != "1" {
		t.Fatalf("autocommit off なのに commit された (count=%s)", n)
	}

	if err := config.Set("record.autocommit", "true"); err != nil {
		t.Fatal(err)
	}
	// 未完了 (score 欠落) は commit しない。
	inc := completeStat()
	inc.Score.Verify = -1
	if _, err := save(inc); err != nil {
		t.Fatal(err)
	}
	if n := gitOut(t, "rev-list", "--count", "HEAD"); n != "1" {
		t.Fatalf("未完了なのに commit された (count=%s)", n)
	}

	// 無関係な staged 変更は commit に含めない。
	if err := os.WriteFile("other.txt", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, "add", "other.txt")

	st, _, _, _ = load()
	st.AC, st.Editorial = solvestat.BoolPtr(true), solvestat.BoolPtr(false)
	st.Score = completeStat().Score
	lines, err := save(st)
	if err != nil {
		t.Fatal(err)
	}
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "commit しました: ") || !strings.Contains(last, "exercise: abc457_d AC") {
		t.Fatalf("lines=%v", lines)
	}
	if files := gitOut(t, "show", "--name-only", "--format=", "HEAD"); files != chatRecPath {
		t.Errorf("commit 対象 = %q, want %q", files, chatRecPath)
	}
	if staged := gitOut(t, "diff", "--cached", "--name-only"); staged != "other.txt" {
		t.Errorf("other.txt が index に残っていない: %q", staged)
	}

	// 同内容で再保存 → 差分なし。
	lines, _ = save(st)
	if last := lines[len(lines)-1]; last != "(commit する変更がありません)" {
		t.Errorf("再保存 lines=%v", lines)
	}
}

func mustGit(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func gitOut(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}
