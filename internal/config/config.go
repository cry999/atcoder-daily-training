// Package config は `atcoder` のユーザ設定ファイル (config.toml) を解決・読み込む。
//
// キャッシュ (internal/cachepath, XDG_CACHE_HOME) と対をなす「個人の既定値」の層。
// XDG Base Directory Specification に従い、設定は XDG_CONFIG_HOME 配下に置く:
//
//  1. 環境変数 $XDG_CONFIG_HOME
//  2. ~/.config (ホームディレクトリが分かるとき)
//  3. ./.config (最終 fallback。普通到達しない)
//
// 最終的な配置:
//
//	<base>/atcoder-daily-training/config.toml
//
// 優先順位は flag > config > default。各サブコマンドは flag のデフォルト値に
// config 値を流し込むことで、明示フラグ > config > 組み込み既定値 を実現する。
// mode 既定値だけは flag > env (ATCODER_MODE) > config > exercise で、解決は
// internal/mode.Resolve に集約する (env 層が挟まる点が他の既定値と異なる)。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

// AppName は設定階層における本リポジトリの名前。キャッシュ側の中立名
// (atcoder-tools) とは別で、こちらは「このツール個人設定」であることを示す。
const AppName = "atcoder-daily-training"

// FileName は設定ファイル名。
const FileName = "config.toml"

// Config は config.toml のスキーマ。サブコマンドごとにセクションを切る。
// 未知のキー/セクションは toml デコード時に無視され、前方/後方互換を保つ。
//
// Mode は test/start/record を横断する既定配置なので、特定セクションに
// 属さないトップレベルキーとして持つ。TOML はトップレベルキーをテーブルより
// 先に書く必要があるため、struct でも Test セクションより前に declare する。
// 空 ("") は未設定で、mode.Resolve が exercise にフォールバックする。
type Config struct {
	Mode             string            `toml:"mode,omitempty"`
	Editor           string            `toml:"editor,omitempty"`             // start の Ctrl+E (nvim 外) で使うエディタコマンド (要件 038)
	EditorNvimRemote string            `toml:"editor_nvim_remote,omitempty"` // start の Ctrl+E (nvim 内 remote) のターゲット current/tab (要件 041)
	SubmitLanguage   string            `toml:"submit_language,omitempty"`    // start の :submit で選ぶ提出言語 (部分一致。要件 082)
	Test             TestConfig        `toml:"test"`
	Review           ReviewConfig      `toml:"review"`
	Alias            map[string]string `toml:"alias"` // [alias] 名前→コマンド列 (git 風 alias)
	// Target は [target.<category>] テーブル: category (abc/arc/…) × letter (a/b/…) →
	// 目標実装時間の duration 文字列 ("35m")。record/start が (category,letter) から引く (要件 061)。
	Target map[string]map[string]string `toml:"target"`
}

// DefaultSubmitLanguage は submit_language 未設定時の提出言語 (部分一致。要件 082)。
const DefaultSubmitLanguage = "CPython"

// EffectiveSubmitLanguage は :submit で使う提出言語 (未設定なら DefaultSubmitLanguage)。
func (c *Config) EffectiveSubmitLanguage() string {
	if c.SubmitLanguage == "" {
		return DefaultSubmitLanguage
	}
	return c.SubmitLanguage
}

// TargetDuration は (category, letter) に設定された目標実装時間を返す。
// 未設定・値がパース不能なら ok=false (目標なし扱い)。
func (c *Config) TargetDuration(category, letter string) (time.Duration, bool) {
	if c.Target == nil {
		return 0, false
	}
	sub, ok := c.Target[category]
	if !ok {
		return 0, false
	}
	raw, ok := sub[letter]
	if !ok {
		return 0, false
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, false
	}
	return d, true
}

// TestConfig は [test] セクション。atcoder test の既定値。
type TestConfig struct {
	// SideBySide は FAIL 時の diff を side-by-side でレンダリングする既定値 (-s 相当)。
	SideBySide bool `toml:"side_by_side"`
}

// ReviewConfig は [review] セクション。review コマンドの既定値。
type ReviewConfig struct {
	Missed MissedReviewConfig `toml:"missed"`
}

// MissedReviewConfig は [review.missed] セクション。
type MissedReviewConfig struct {
	Mode       string   `toml:"mode"`
	Conditions []string `toml:"conditions"`
}

// Base は設定の base directory ($XDG_CONFIG_HOME or fallback) を返す。
func Base() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return v
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config")
	}
	return ".config"
}

// Path は config.toml の絶対パスを返す。存在するとは限らない。
func Path() string {
	return filepath.Join(Base(), AppName, FileName)
}

// Load は config.toml を読む。ファイルが無いのは正常で、ゼロ値 Config と nil を
// 返す (全項目デフォルト)。パースに失敗したときだけ error を返す。
func Load() (*Config, error) {
	path := Path()
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		if os.IsNotExist(err) {
			return &cfg, nil
		}
		return nil, fmt.Errorf("%w: %s: %v", ErrParse, path, err)
	}
	return &cfg, nil
}
