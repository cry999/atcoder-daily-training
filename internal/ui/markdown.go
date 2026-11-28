package ui

import (
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
)

// MarkdownStyle は glamour のスタイル名を決める (要件 081)。$GLAMOUR_STYLE (dark / light /
// dracula / tokyo-night / notty / スタイル JSON のパス) を優先し、未設定なら fallback。
// chat (TUI 実行中) では端末への背景色問い合わせが入力と干渉しうるため fallback に "dark" を、
// 単体コマンド (TUI 外) では "auto" を渡す。
func MarkdownStyle(fallback string) string {
	if s := strings.TrimSpace(os.Getenv("GLAMOUR_STYLE")); s != "" {
		return s
	}
	return fallback
}

// RenderMarkdown は md を glamour で端末向けに描画し、表示幅 width 以下の行に分けて返す。
// glamour の折り返しは空白区切りの語単位で、空白の無い日本語の段落を折り返せないため、
// glamour 側の折り返しは切り、ANSI を保ったまま表示幅で hard wrap する (続きの行は元の行の
// 字下げ・箇条書き記号の分だけ下げる)。数式 ($...$) はインラインコードにして強調し、
// 中身 (C[i][j] や * など) が Markdown として解釈されないようにする。
func RenderMarkdown(md string, width int, style string) ([]string, error) {
	r, err := glamour.NewTermRenderer(
		glamour.WithStylePath(style),
		glamour.WithWordWrap(0),
		glamour.WithEmoji(),
	)
	if err != nil {
		return nil, err
	}
	out, err := r.Render(mathToCode(md))
	if err != nil {
		return nil, err
	}
	out = strings.Trim(out, "\n")
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		lines = append(lines, wrapRendered(l, width)...)
	}
	return lines, nil
}

// wrapRendered は描画済みの 1 行 (ANSI 付き) を表示幅 width で折り返す。
func wrapRendered(l string, width int) []string {
	if width < 10 || ansi.StringWidth(l) <= width {
		return []string{l}
	}
	plain := ansi.Strip(l)
	rest := strings.TrimLeft(plain, " ")
	ind := len(plain) - len(rest)
	if m := listMarkRe.FindString(rest); m != "" {
		ind += ansi.StringWidth(m)
	}
	if ind > width/2 {
		ind = 0
	}
	chunks := strings.Split(ansi.Hardwrap(l, width-ind, true), "\n")
	pad := strings.Repeat(" ", ind)
	for i := 1; i < len(chunks); i++ {
		chunks[i] = pad + chunks[i]
	}
	return chunks
}

// listMarkRe は glamour が描画する箇条書きの記号 ("• " / "1. ")。
var listMarkRe = regexp.MustCompile(`^(?:• |\d+\. )`)

var mathRe = regexp.MustCompile(`\$([^$\n]+)\$`)

// mathToCode はフェンスの外にある $...$ をインラインコード `...` にする (中身にバッククォートを
// 含むものはそのまま)。
func mathToCode(md string) string {
	lines := strings.Split(md, "\n")
	inFence := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		lines[i] = mathRe.ReplaceAllStringFunc(l, func(m string) string {
			inner := m[1 : len(m)-1]
			if strings.Contains(inner, "`") {
				return m
			}
			return "`" + inner + "`"
		})
	}
	return strings.Join(lines, "\n")
}
