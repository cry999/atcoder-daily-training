package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// problemView は chat の :problem で開く問題文の全画面ビューア (要件 080)。Markdown の
// 本文を glamour で描画し (要件 081)、幅に合わせて折り返してスクロール表示する。
// 子プロセスは裏で生かしたまま (:record edit と同じく画面だけ占有する)。
type problemView struct {
	src   []string // statement.md の行
	style string   // glamour のスタイル (要件 081)
	width int      // rows を組んだ幅 (変わったら組み直す)
	rows  []string // 描画済み (ANSI 付き) の表示行
	top   int      // 表示先頭の row
}

func newProblemView(lines []string, style string) *problemView {
	return &problemView{src: lines, style: style}
}

// layout は幅 width で表示行を組み直す (同じ幅なら何もしない)。本文は glamour で描画し
// (要件 081)、描画に失敗したら素の Markdown を折り返して出す。
func (v *problemView) layout(width int) {
	if width < 10 {
		width = 10
	}
	if width == v.width && v.rows != nil {
		return
	}
	v.width = width
	lines, err := RenderMarkdown(strings.Join(v.src, "\n"), width, v.style)
	if err != nil {
		lines = nil
		for _, l := range v.src {
			if chunks := hardWrap(l, width); len(chunks) > 0 {
				lines = append(lines, chunks...)
			} else {
				lines = append(lines, "")
			}
		}
	}
	v.rows = lines
	v.clamp(0)
}

func (v *problemView) clamp(height int) {
	maxTop := len(v.rows) - height
	if maxTop < 0 {
		maxTop = 0
	}
	if v.top > maxTop {
		v.top = maxTop
	}
	if v.top < 0 {
		v.top = 0
	}
}

// handleKey はビューアのキー処理 (height は本文の表示行数)。閉じるなら true。
func (v *problemView) handleKey(msg tea.KeyMsg, height int) (close bool) {
	half := height / 2
	if half < 1 {
		half = 1
	}
	switch msg.String() {
	case "q", "esc", "ctrl+c":
		return true
	case "j", "down":
		v.top++
	case "k", "up":
		v.top--
	case "d", "ctrl+d":
		v.top += half
	case "u", "ctrl+u":
		v.top -= half
	case "f", " ", "pgdown", "ctrl+f":
		v.top += height
	case "b", "pgup", "ctrl+b":
		v.top -= height
	case "g", "home":
		v.top = 0
	case "G", "end":
		v.top = len(v.rows)
	}
	v.clamp(height)
	return false
}

// view は本文 height 行 + フッタ 1 行を描画する。
func (v *problemView) view(width, height int) string {
	v.layout(width)
	v.clamp(height)
	out := make([]string, 0, height+1)
	for i := v.top; i < len(v.rows) && len(out) < height; i++ {
		out = append(out, v.rows[i])
	}
	for len(out) < height {
		out = append(out, "")
	}
	pos := "All"
	if len(v.rows) > height {
		pos = fmt.Sprintf("%d%%", (v.top+height)*100/len(v.rows))
		if v.top+height >= len(v.rows) {
			pos = "Bot"
		}
	}
	out = append(out, keyStyle.Render("j/k d/u f/b g/G: scroll  q: 閉じる  ["+pos+"]"))
	return strings.Join(out, "\n")
}
