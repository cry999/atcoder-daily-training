// Package statement は AtCoder 問題ページの HTML から問題文を取り出し、ターミナルで
// 読める簡易 Markdown に変換する (要件 079)。ネットワークもファイルも触らない純粋変換で、
// 取得とキャッシュは testexec が持つ。
//
// 変換は「読める」ことを優先した best-effort:
//   - h3 / h4 → `##` / `###`、p → 段落、ul / ol → リスト、pre → フェンスコードブロック
//   - <var> の TeX は `$...$` で囲み、頻出コマンド (\le \times \ldots 等) を Unicode 記号に、
//     添字・べき乗・分数などをコード風 (A[i] / 10^(-6) / (a+b)/2) にする (texcode.go、要件 084)
//   - strong / em / code / a / img / table は対応する Markdown 記法
//   - AtCoder が LLM 対策で問題文に挟むダミー URL (https://atcoder.jp/r/...) を含む行は除去する
//     (問題の内容とは無関係な誘導リンクなので、表示やキャッシュに持ち込まない)
package statement

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ToMarkdown は問題ページの DOM から問題文の Markdown を組み立てる。本文は lang-ja を
// 優先し、無ければ lang-en、それも無ければ #task-statement (無ければ空)。url は空でなければ
// ヘッダに載せる。本文が抽出できなければ空文字を返す (呼び出し側がエラー扱いする)。
func ToMarkdown(doc *html.Node, url string) string {
	root := htmlquery.FindOne(doc, `//span[@class="lang-ja"]`)
	if root == nil {
		root = htmlquery.FindOne(doc, `//span[@class="lang-en"]`)
	}
	if root == nil {
		root = htmlquery.FindOne(doc, `//*[@id="task-statement"]`)
	}
	if root == nil {
		return ""
	}
	body := strings.Join(StripDummyLinks(renderBlocks(root)), "\n\n")
	if strings.TrimSpace(body) == "" {
		return ""
	}

	var head []string
	if t := extractTitle(doc); t != "" {
		head = append(head, "# "+t)
	}
	var meta []string
	if l := extractLimits(doc); l != "" {
		meta = append(meta, l)
	}
	if url != "" {
		meta = append(meta, url)
	}
	if len(meta) > 0 {
		head = append(head, strings.Join(meta, "  \n"))
	}
	head = append(head, body)
	return strings.Join(head, "\n\n") + "\n"
}

// extractTitle は問題名 (例 "A - Sum Two") を取る。span.h2 (解説リンク等を除く) を優先し、
// 無ければ <title> から " - AtCoder" を剥がす。
func extractTitle(doc *html.Node) string {
	if h := htmlquery.FindOne(doc, `//span[contains(concat(" ",normalize-space(@class)," ")," h2 ")]`); h != nil {
		var sb strings.Builder
		for c := h.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				sb.WriteString(c.Data)
			}
		}
		if t := collapseSpace(sb.String()); t != "" {
			return t
		}
	}
	if t := htmlquery.FindOne(doc, `//title`); t != nil {
		s := strings.TrimSpace(htmlquery.InnerText(t))
		if i := strings.LastIndex(s, " - "); i > 0 {
			s = s[:i]
		}
		return strings.TrimSpace(s)
	}
	return ""
}

var limitsRe = regexp.MustCompile(`(?:実行時間制限|Time\s*Limit)[^\n]*`)

// extractLimits は「実行時間制限: 2 sec / メモリ制限: 1024 MiB」の行を取る。
func extractLimits(doc *html.Node) string {
	for _, p := range htmlquery.Find(doc, `//p`) {
		t := collapseSpace(htmlquery.InnerText(p))
		if m := limitsRe.FindString(t); m != "" {
			return strings.TrimSpace(m)
		}
	}
	return ""
}

// isBlock は Markdown 上で独立したブロックとして扱う要素か。
func isBlock(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.DataAtom {
	case atom.P, atom.Div, atom.Section, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6,
		atom.Ul, atom.Ol, atom.Pre, atom.Table, atom.Hr, atom.Blockquote, atom.Details, atom.Summary, atom.Figure:
		return true
	case atom.Span:
		// lang 切替のラッパ (span.lang / lang-ja) はブロック容器として潜る。
		return hasBlockChild(n)
	}
	return false
}

func hasBlockChild(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if isBlock(c) {
			return true
		}
	}
	return false
}

// renderBlocks は n の子を Markdown ブロック列にする。連続するインライン要素は 1 段落にまとめる。
func renderBlocks(n *html.Node) []string {
	var out []string
	var inline strings.Builder
	flush := func() {
		if s := strings.TrimSpace(collapseInline(inline.String())); s != "" {
			out = append(out, s)
		}
		inline.Reset()
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.DataAtom == atom.Script || c.DataAtom == atom.Style) {
			continue
		}
		if !isBlock(c) {
			inline.WriteString(renderInline(c))
			continue
		}
		flush()
		out = append(out, renderBlock(c)...)
	}
	flush()
	return out
}

// renderBlock は 1 つのブロック要素を Markdown ブロック (複数可) にする。
func renderBlock(n *html.Node) []string {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		level := map[atom.Atom]string{atom.H1: "#", atom.H2: "#", atom.H3: "##", atom.H4: "###", atom.H5: "####", atom.H6: "####"}[n.DataAtom]
		t := strings.TrimSpace(collapseInline(inlineChildren(n)))
		if t == "" {
			return nil
		}
		return []string{level + " " + t}
	case atom.P, atom.Summary:
		if t := strings.TrimSpace(collapseInline(inlineChildren(n))); t != "" {
			return []string{t}
		}
		return nil
	case atom.Pre:
		return []string{renderPre(n)}
	case atom.Ul, atom.Ol:
		if s := renderList(n, 0); s != "" {
			return []string{s}
		}
		return nil
	case atom.Table:
		if s := renderTable(n); s != "" {
			return []string{s}
		}
		return nil
	case atom.Hr:
		return nil // セクション区切りは見出しで十分
	case atom.Blockquote:
		var lines []string
		for _, b := range renderBlocks(n) {
			for _, l := range strings.Split(b, "\n") {
				lines = append(lines, "> "+l)
			}
		}
		if len(lines) == 0 {
			return nil
		}
		return []string{strings.Join(lines, "\n")}
	default: // div / section / span ラッパ / details / figure
		return renderBlocks(n)
	}
}

// renderPre は <pre> をフェンスコードブロックにする。<var> 内の TeX は記号化するが $ で囲まない。
func renderPre(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(c *html.Node) {
		switch {
		case c.Type == html.TextNode:
			sb.WriteString(c.Data)
		case c.Type == html.ElementNode && c.DataAtom == atom.Var:
			sb.WriteString(texToText(htmlquery.InnerText(c)))
		case c.Type == html.ElementNode && c.DataAtom == atom.Br:
			sb.WriteString("\n")
		default:
			for cc := c.FirstChild; cc != nil; cc = cc.NextSibling {
				walk(cc)
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c)
	}
	body := strings.ReplaceAll(sb.String(), "\r\n", "\n")
	body = strings.TrimRight(strings.TrimLeft(body, "\n"), "\n ")
	fence := "```"
	if strings.Contains(body, "```") {
		fence = "~~~"
	}
	return fence + "\n" + body + "\n" + fence
}

// renderList は ul / ol をインデント付きのリストにする (入れ子はスペース 2 つ下げ)。
func renderList(n *html.Node, depth int) string {
	var lines []string
	idx := 0
	indent := strings.Repeat("  ", depth)
	for li := n.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.DataAtom != atom.Li {
			continue
		}
		idx++
		marker := "- "
		if n.DataAtom == atom.Ol {
			marker = strconv.Itoa(idx) + ". "
		}
		var text strings.Builder
		var nested []string
		for c := li.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && (c.DataAtom == atom.Ul || c.DataAtom == atom.Ol) {
				if s := renderList(c, depth+1); s != "" {
					nested = append(nested, s)
				}
				continue
			}
			if c.Type == html.ElementNode && c.DataAtom == atom.Pre {
				nested = append(nested, indentLines(renderPre(c), indent+"  "))
				continue
			}
			text.WriteString(renderInline(c))
		}
		lines = append(lines, indent+marker+strings.TrimSpace(collapseInline(text.String())))
		lines = append(lines, nested...)
	}
	return strings.Join(lines, "\n")
}

func indentLines(s, indent string) string {
	ls := strings.Split(s, "\n")
	for i := range ls {
		ls[i] = indent + ls[i]
	}
	return strings.Join(ls, "\n")
}

// renderTable は table を Markdown の表にする。1 行目をヘッダとして扱う。
func renderTable(n *html.Node) string {
	var rows [][]string
	for _, tr := range htmlquery.Find(n, `.//tr`) {
		var cells []string
		for c := tr.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && (c.DataAtom == atom.Td || c.DataAtom == atom.Th) {
				cell := strings.TrimSpace(collapseInline(inlineChildren(c)))
				cells = append(cells, strings.ReplaceAll(cell, "|", `\|`))
			}
		}
		if len(cells) > 0 {
			rows = append(rows, cells)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	width := 0
	for _, r := range rows {
		if len(r) > width {
			width = len(r)
		}
	}
	var lines []string
	for i, r := range rows {
		for len(r) < width {
			r = append(r, "")
		}
		lines = append(lines, "| "+strings.Join(r, " | ")+" |")
		if i == 0 {
			lines = append(lines, "|"+strings.Repeat(" --- |", width))
		}
	}
	return strings.Join(lines, "\n")
}

func inlineChildren(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(renderInline(c))
	}
	return sb.String()
}

// brMark は <br> を段落内改行として残すための目印 (空白の畳み込みで消されないようにする)。
const brMark = "\x00BR\x00"

// renderInline はインライン要素を Markdown 片にする。
func renderInline(n *html.Node) string {
	switch n.Type {
	case html.TextNode:
		return n.Data
	case html.ElementNode:
	default:
		return ""
	}
	switch n.DataAtom {
	case atom.Var:
		return "$" + texToText(htmlquery.InnerText(n)) + "$"
	case atom.Br:
		return brMark
	case atom.Strong, atom.B:
		if t := strings.TrimSpace(inlineChildren(n)); t != "" {
			return "**" + t + "**"
		}
		return ""
	case atom.Em, atom.I:
		if t := strings.TrimSpace(inlineChildren(n)); t != "" {
			return "*" + t + "*"
		}
		return ""
	case atom.Code, atom.Kbd, atom.Samp, atom.Tt:
		return "`" + htmlquery.InnerText(n) + "`"
	case atom.Img:
		return "![" + htmlquery.SelectAttr(n, "alt") + "](" + htmlquery.SelectAttr(n, "src") + ")"
	case atom.Script, atom.Style:
		return ""
	case atom.A:
		// ダミー URL へのリンクは、リンク文字列が URL でなくても行ごと落とせるよう目印にする。
		if isDummyURL(htmlquery.SelectAttr(n, "href")) {
			return dummyMark
		}
		if strings.Contains(" "+htmlquery.SelectAttr(n, "class")+" ", " btn ") {
			return ""
		}
		return inlineChildren(n)
	case atom.Span, atom.Button:
		// 見出し横の Copy ボタン等 (class に btn を含む UI 部品) は本文ではない。
		if strings.Contains(" "+htmlquery.SelectAttr(n, "class")+" ", " btn ") {
			return ""
		}
		return inlineChildren(n)
	case atom.Pre:
		return "\n" + renderPre(n) + "\n"
	default:
		// a / span / sub / sup 等は中身だけ。ブロック要素がインライン文脈に来たら空白で区切る。
		s := inlineChildren(n)
		if isBlock(n) {
			return " " + s + " "
		}
		return s
	}
}

// dummyMark はダミー URL へのリンク (<a href="/r/...">) を置いた目印。StripDummyLinks が行ごと落とす。
const dummyMark = "\x00DUMMY\x00"

// dummyHrefRe / dummyTextRe は AtCoder の LLM 対策ダミー URL (https://atcoder.jp/r/<token>)。
// href は相対 (/r/...) もあり得る。本文中は絶対 URL のテキストとして現れる。
var (
	dummyHrefRe = regexp.MustCompile(`^(?:https?://(?:www\.)?atcoder\.jp)?/r/`)
	dummyTextRe = regexp.MustCompile(`(?:https?://)?(?:www\.)?atcoder\.jp/r/`)
)

func isDummyURL(href string) bool { return dummyHrefRe.MatchString(strings.TrimSpace(href)) }

// StripDummyLinks は各ブロックから、ダミー URL (atcoder.jp/r/...) を含む行を取り除く。
// 行がすべて消えたブロックは捨てる。Markdown 化した問題文と、入力生成用の生セクションの両方で使う。
func StripDummyLinks(blocks []string) []string {
	var out []string
	for _, b := range blocks {
		if !strings.Contains(b, dummyMark) && !dummyTextRe.MatchString(b) {
			out = append(out, b)
			continue
		}
		var keep []string
		for _, l := range strings.Split(b, "\n") {
			if strings.Contains(l, dummyMark) || dummyTextRe.MatchString(l) {
				continue
			}
			keep = append(keep, l)
		}
		// 段落内改行 (行末スペース 2 つ) で終わる最終行が残ったら末尾を整える。
		if t := strings.TrimRight(strings.Join(keep, "\n"), " \n"); strings.TrimSpace(t) != "" {
			out = append(out, t)
		}
	}
	return out
}

var spaceRe = regexp.MustCompile(`[ \t\r\n]+`)

func collapseSpace(s string) string {
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// collapseInline は段落内の空白を畳み、<br> の目印を Markdown の改行 (行末スペース 2 つ) にする。
func collapseInline(s string) string {
	s = spaceRe.ReplaceAllString(s, " ")
	parts := strings.Split(s, brMark)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, "  \n")
}

// FormatVersion は ToMarkdown の出力形式の版。変換規則を変えて見た目が変わるときに上げる。
// キャッシュ (statement.md) はこの版を記録しておき、古い版なら取り直す (要件 084)。
//
//	1: 記号の置換のみ (要件 079)
//	2: 添字・べき乗・分数などをコード風に (要件 084)
//	3: LLM 対策のダミー URL (atcoder.jp/r/...) を含む行を除去
const FormatVersion = 3

// texWords は TeX コマンド → 端末向けの置換。未知のコマンドはそのまま残す。
var texWords = map[string]string{
	"le": "≤", "leq": "≤", "leqq": "≤", "ge": "≥", "geq": "≥", "geqq": "≥",
	"lt": "<", "gt": ">", "ne": "≠", "neq": "≠", "times": "×", "div": "÷", "pm": "±",
	"cdot": "·", "ldots": "…", "dots": "…", "cdots": "⋯", "vdots": "⋮", "ddots": "⋱",
	"infty": "∞", "to": "→", "rightarrow": "→", "leftarrow": "←", "Rightarrow": "⇒",
	"in": "∈", "notin": "∉", "subset": "⊂", "subseteq": "⊆", "cup": "∪", "cap": "∩",
	"mid": "|", "equiv": "≡", "approx": "≈", "sum": "Σ", "prod": "Π",
	"lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈", "rceil": "⌉",
	"bmod": "mod", "pmod": "mod", "max": "max", "min": "min", "gcd": "gcd", "log": "log",
	"lvert": "|", "rvert": "|", "vert": "|", "lbrace": "{", "rbrace": "}",
	"quad": "  ", "qquad": "    ", "left": "", "right": "", "displaystyle": "",
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ε", "lambda": "λ",
	"mu": "μ", "pi": "π", "sigma": "σ", "theta": "θ", "phi": "φ", "omega": "ω",
	"oplus": "⊕", "land": "∧", "lor": "∨", "neg": "¬", "forall": "∀", "exists": "∃",
	"bf": "", "rm": "", "it": "", "tt": "", "limits": "", "nolimits": "",
}

// texToText は <var> 内の TeX を端末で読みやすいテキストにする (best-effort)。記号は Unicode に、
// 添字・べき乗・分数などはコード風 (A[i] / 10^(-6) / (a+b)/c) にする (texcode.go、要件 084)。
func texToText(s string) string {
	return strings.TrimSpace(spaceRe.ReplaceAllString(texCode(s), " "))
}
