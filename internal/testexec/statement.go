package testexec

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cry999/atcoder-daily-training/internal/cachepath"
	"github.com/cry999/atcoder-daily-training/internal/statement"
)

// StatementFileName は問題文の Markdown を置くキャッシュファイル名 (要件 079)。
const StatementFileName = "statement.md"

// statementFormatFileName は statement.md を書いたときの出力形式の版 (statement.FormatVersion)
// を記録するファイル。無ければ版 1 (記録を始める前に書かれたもの) とみなす (要件 084)。
const statementFormatFileName = "statement.format"

// StatementPath は contest/task の statement.md のパスを返す (存在するとは限らない)。
func StatementPath(contest, task string) string {
	return filepath.Join(cachepath.Task(contest, task), StatementFileName)
}

// ErrNoStatement は問題ページから問題文を抽出できなかったことを表す。
var ErrNoStatement = errors.New("問題文を抽出できませんでした")

// writeStatement は statement.md と、その出力形式の版を書く。
func writeStatement(taskDir, body string) error {
	if err := os.WriteFile(filepath.Join(taskDir, StatementFileName), []byte(body), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(taskDir, statementFormatFileName), []byte(strconv.Itoa(statement.FormatVersion)+"\n"), 0o644)
}

// saveStatement は fetch した problem の問題文を statement.md に書く (ベストエフォート。
// taskDir は存在している前提)。空なら書かない。
func saveStatement(taskDir string, prob *problem) {
	if prob == nil || prob.Statement == "" {
		return
	}
	_ = writeStatement(taskDir, prob.Statement)
}

// statementCache は statement.md のキャッシュ状態。
type statementCache int

const (
	statementMissing statementCache = iota // 無い / 空
	statementStale                         // あるが古い出力形式で書かれている
	statementFresh                         // 今の出力形式で書かれている
)

func statementState(contest, task string) statementCache {
	path := StatementPath(contest, task)
	if fi, err := os.Stat(path); err != nil || fi.Size() == 0 {
		return statementMissing
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(path), statementFormatFileName))
	if err != nil {
		return statementStale
	}
	if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err != nil || v < statement.FormatVersion {
		return statementStale
	}
	return statementFresh
}

// StatementFresh は statement.md が今の出力形式でキャッシュ済みか (取り直し不要か) を返す。
func StatementFresh(contest, task string) bool {
	return statementState(contest, task) == statementFresh
}

// EnsureStatement は contest/task の問題文 Markdown を用意してパスを返す (要件 079)。
// 今の出力形式でキャッシュ済みで refresh でなければそれを使い、無ければ問題ページを fetch して
// statement.md に保存する。古い出力形式のキャッシュは取り直し、取り直せなければ (オフライン等)
// 古いキャッシュをそのまま使う (要件 084)。サンプル・meta.toml はこのパスでは触らない。
func EnsureStatement(reporter Reporter, contest, task string, refresh bool) (string, error) {
	path := StatementPath(contest, task)
	state := statementState(contest, task)
	if !refresh && state == statementFresh {
		return path, nil
	}

	override := ""
	if m, err := loadMeta(metaPathFor(contest, task)); err == nil {
		override = m.URL
	}
	if reporter != nil {
		reporter.Fetching(contest, task)
	}
	prob, err := resolveAndFetch(contest, task, override)
	if err == nil && prob.Statement == "" {
		err = ErrNoStatement
	}
	if err != nil {
		if !refresh && state == statementStale {
			return path, nil // 取り直せなくても、古い表記で読めればよい
		}
		if errors.Is(err, ErrNoStatement) {
			return "", err
		}
		return "", fmt.Errorf("AtCoder から取得できませんでした: %w", err)
	}
	taskDir := cachepath.Task(contest, task)
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		return "", err
	}
	if err := writeStatement(taskDir, prob.Statement); err != nil {
		return "", err
	}
	return path, nil
}
