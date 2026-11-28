package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// problemView は chat の :problem で開く問題文の全画面ビューア (要件 080)。Markdown の
// 本文行を幅に合わせて折り返して表示し、入力例の見出しを選んで :test NN として実行できる。
// 子プロセスは裏で生かしたまま (:record edit と同じく画面だけ占有する)。
type problemView struct {
	src    []string // statement.md の行
	style  string   // glamour のスタイル (要件 081)
	width  int      // rows を組んだ幅 (変わったら組み直す)
	rows   []pvRow
	sample []pvSample // 入力例の見出し (出現順)
	top    int        // 表示先頭の row
	sel    int        // 選択中の入力例 (sample の index)。-1 = 未選択
	note   string     // フッタに一時表示する案内
}

type pvRow struct {
	text   string // 描画済み (ANSI 付き)
	plain  string // ANSI を除いた文字列 (入力例見出しの判定・選択表示用)
	sample int    // 入力例見出しなら sample の index、それ以外 -1
}

type pvSample struct {
	num int // 入力例 N
	row int // 見出しの row
}

// pvSampleRe は入力例の見出し行 (`## 入力例 1` / `## Sample Input 1`)。glamour 描画後の
// ANSI を除いた行に当てるので、先頭の字下げと見出し記号の有無を許す。本文中の「入力例 1 では」
// のような言及に当たらないよう、行全体が見出しであることを要求する。
var pvSampleRe = regexp.MustCompile(`^\s*#{0,4}\s*(?:入力例|Sample\s*Input)\s*(\d+)\s*$`)

func newProblemView(lines []string, style string) *problemView {
	return &problemView{src: lines, style: style, sel: -1}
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
	v.rows = v.rows[:0]
	v.sample = v.sample[:0]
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
	for _, l := range lines {
		r := pvRow{text: l, plain: ansi.Strip(l), sample: -1}
		if m := pvSampleRe.FindStringSubmatch(r.plain); m != nil {
			n, _ := strconv.Atoi(m[1])
			r.sample = len(v.sample)
			v.sample = append(v.sample, pvSample{num: n, row: len(v.rows)})
		}
		v.rows = append(v.rows, r)
	}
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

// pvAction はキー処理の結果。run > 0 なら入力例 run を実行してビューアを閉じる。
type pvAction struct {
	close bool
	run   int
}

// handleKey はビューアのキー処理 (height は本文の表示行数)。
func (v *problemView) handleKey(msg tea.KeyMsg, height int) pvAction {
	v.note = ""
	half := height / 2
	if half < 1 {
		half = 1
	}
	switch msg.String() {
	case "q", "esc", "ctrl+c":
		return pvAction{close: true}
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
	case "n":
		v.moveSel(1, height)
	case "N":
		v.moveSel(-1, height)
	case "enter", "t":
		if n, ok := v.current(height); ok {
			return pvAction{close: true, run: n}
		}
		v.note = "入力例がありません"
	default:
		if s := msg.String(); len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
			n := int(s[0] - '0')
			for _, sm := range v.sample {
				if sm.num == n {
					return pvAction{close: true, run: n}
				}
			}
			v.note = fmt.Sprintf("入力例 %d はありません", n)
		}
	}
	v.clamp(height)
	return pvAction{}
}

// moveSel は次 / 前の入力例を選択し、その見出しを画面先頭へスクロールする。
func (v *problemView) moveSel(delta, height int) {
	if len(v.sample) == 0 {
		v.note = "入力例がありません"
		return
	}
	switch {
	case v.sel < 0 && delta > 0:
		// 未選択: 画面先頭以降で最初の入力例。
		v.sel = len(v.sample) - 1
		for i, s := range v.sample {
			if s.row >= v.top {
				v.sel = i
				break
			}
		}
	case v.sel < 0:
		// 未選択で後ろ向き: 画面下端より上で最後の入力例。
		v.sel = 0
		for i, s := range v.sample {
			if s.row < v.top+height {
				v.sel = i
			}
		}
	default:
		v.sel += delta
		if v.sel < 0 {
			v.sel = 0
		}
		if v.sel >= len(v.sample) {
			v.sel = len(v.sample) - 1
		}
	}
	v.top = v.sample[v.sel].row
}

// current は実行対象の入力例番号。選択中ならそれ、未選択なら画面内の最初の入力例。
func (v *problemView) current(height int) (int, bool) {
	if v.sel >= 0 && v.sel < len(v.sample) {
		return v.sample[v.sel].num, true
	}
	for _, s := range v.sample {
		if s.row >= v.top && s.row < v.top+height {
			return s.num, true
		}
	}
	return 0, false
}

var pvSelStyle = lipgloss.NewStyle().Reverse(true).Bold(true)

// view は本文 height 行 + フッタ 1 行を描画する。
func (v *problemView) view(width, height int) string {
	v.layout(width)
	v.clamp(height)
	out := make([]string, 0, height+1)
	for i := v.top; i < len(v.rows) && len(out) < height; i++ {
		r := v.rows[i]
		if r.sample >= 0 && r.sample == v.sel {
			body := strings.TrimLeft(r.plain, " ")
			indent := r.plain[:len(r.plain)-len(body)]
			out = append(out, indent+pvSelStyle.Render(strings.TrimRight(body, " "))+infoStyle.Render("  ← Enter で実行"))
			continue
		}
		out = append(out, r.text)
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
	help := "j/k d/u g/G: scroll  n/N: 入力例を選択  Enter/1-9: 実行  q: 閉じる  [" + pos + "]"
	if v.note != "" {
		help = v.note + "  —  " + help
	}
	out = append(out, keyStyle.Render(help))
	return strings.Join(out, "\n")
}
