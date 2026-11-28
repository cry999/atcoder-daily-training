package testexec

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cry999/atcoder-daily-training/internal/cachepath"
)

// StatementFileName は問題文の Markdown を置くキャッシュファイル名 (要件 079)。
const StatementFileName = "statement.md"

// StatementPath は contest/task の statement.md のパスを返す (存在するとは限らない)。
func StatementPath(contest, task string) string {
	return filepath.Join(cachepath.Task(contest, task), StatementFileName)
}

// ErrNoStatement は問題ページから問題文を抽出できなかったことを表す。
var ErrNoStatement = errors.New("問題文を抽出できませんでした")

// saveStatement は fetch した problem の問題文を statement.md に書く (ベストエフォート。
// taskDir は存在している前提)。空なら書かない。
func saveStatement(taskDir string, prob *problem) {
	if prob == nil || prob.Statement == "" {
		return
	}
	_ = os.WriteFile(filepath.Join(taskDir, StatementFileName), []byte(prob.Statement), 0o644)
}

// EnsureStatement は contest/task の問題文 Markdown を用意してパスを返す (要件 079)。
// キャッシュ済みで refresh でなければそれを使い、無ければ問題ページを fetch して
// statement.md に保存する。サンプル・meta.toml はこのパスでは触らない。
func EnsureStatement(reporter Reporter, contest, task string, refresh bool) (string, error) {
	path := StatementPath(contest, task)
	if !refresh {
		if fi, err := os.Stat(path); err == nil && fi.Size() > 0 {
			return path, nil
		}
	}

	override := ""
	if m, err := loadMeta(metaPathFor(contest, task)); err == nil {
		override = m.URL
	}
	if reporter != nil {
		reporter.Fetching(contest, task)
	}
	prob, err := resolveAndFetch(contest, task, override)
	if err != nil {
		return "", fmt.Errorf("AtCoder から取得できませんでした: %w", err)
	}
	if prob.Statement == "" {
		return "", ErrNoStatement
	}
	taskDir := cachepath.Task(contest, task)
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(prob.Statement), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
