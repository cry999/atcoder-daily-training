package statement

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// コード風の TeX 変換 (要件 084)。texToText が記号の置換 (\le → ≤ など) を済ませた後、
// 添字・べき乗・分数・根号を、競プロの解答コードに近い書き方にする:
//
//	A_i          → A[i]          C_{S_i, S_j} → C[S[i], S[j]]
//	10^9         → 10^9          10^{-6}      → 10^(-6)
//	\frac{a}{b}  → a/b           \frac{a+b}{c} → (a+b)/c
//	\sqrt{k}     → √k            \sqrt{N+1}   → √(N+1)
//	Σ_{i=1}^{N}  → Σ[i=1..N]     \binom{n}{k} → binom(n, k)
//
// 波括弧は TeX のグループとして中身だけを残す。対応が取れない入力は、読めた分だけ変換して
// 残りはそのまま出す (best-effort。問題文の表示を止めない)。

// texCode は s をコード風に書き換える。
func texCode(s string) string {
	p := &texParser{src: s}
	return p.parse(false)
}

type texParser struct {
	src string
	pos int
}

func (p *texParser) eof() bool { return p.pos >= len(p.src) }

func (p *texParser) peek() rune {
	r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
	return r
}

func (p *texParser) next() rune {
	r, n := utf8.DecodeRuneInString(p.src[p.pos:])
	p.pos += n
	return r
}

func (p *texParser) skipSpace() {
	for !p.eof() && unicode.IsSpace(p.peek()) {
		p.next()
	}
}

// parse は '}' (inGroup のとき) か入力の終わりまでを変換して返す。
func (p *texParser) parse(inGroup bool) string {
	var out strings.Builder
	for !p.eof() {
		r := p.peek()
		switch {
		case r == '}' && inGroup:
			p.next()
			return out.String()
		case r == '{':
			p.next()
			out.WriteString(p.parse(true))
		case r == '_' || r == '^':
			p.next()
			base := trimTrailingSpace(&out)
			out.WriteString(p.script(base, r))
		case r == '\\':
			out.WriteString(p.command())
		default:
			out.WriteRune(p.next())
		}
	}
	return out.String()
}

// arg は _ / ^ / コマンドの引数を 1 つ読む。{...} はグループ全体、それ以外は TeX と同じく 1 文字。
func (p *texParser) arg() string {
	p.skipSpace()
	if p.eof() {
		return ""
	}
	switch p.peek() {
	case '{':
		p.next()
		return strings.TrimSpace(p.parse(true))
	case '\\':
		return p.command()
	}
	return string(p.next())
}

// script は base に続く添字 (_) / べき乗 (^) を書く。base は既に出力済みの直前の文字列。
func (p *texParser) script(base string, op rune) string {
	a := p.arg()
	// Σ / Π の範囲は Σ[i=1..N] にまとめる (_ と ^ はどちらの順でも)。
	if strings.HasSuffix(base, "Σ") || strings.HasSuffix(base, "Π") {
		save := p.pos
		p.skipSpace()
		if !p.eof() && (p.peek() == '_' || p.peek() == '^') && p.peek() != op {
			p.next()
			b := p.arg()
			lo, hi := a, b
			if op == '^' {
				lo, hi = b, a
			}
			return "[" + lo + ".." + hi + "]"
		}
		p.pos = save
	}
	if op == '_' {
		return "[" + a + "]"
	}
	if isAtom(a) {
		return "^" + a
	}
	return "^(" + a + ")"
}

// command は \ で始まるものを読む。\le などの記号は texWords で置換し、\mathrm{…} などの書体は
// 中身だけを残し、\frac / \sqrt / \binom は引数ごと変換する。\{ などはその文字に、知らない
// コマンドはそのまま残す。
func (p *texParser) command() string {
	p.next() // '\'
	if p.eof() {
		return `\`
	}
	r := p.peek()
	if !isASCIILetter(r) {
		p.next()
		switch r {
		case ',', ';', ':', ' ':
			return " "
		case '!':
			return ""
		}
		return string(r)
	}
	start := p.pos
	for !p.eof() && isASCIILetter(p.peek()) {
		p.next()
	}
	name := p.src[start:p.pos]
	if r, ok := texWords[name]; ok {
		return r
	}
	switch name {
	case "mathrm", "text", "textrm", "mathtt", "texttt", "mathbf", "textbf", "mathit", "operatorname":
		return p.arg()
	case "frac", "dfrac", "tfrac":
		num, den := p.arg(), p.arg()
		return paren(num) + "/" + paren(den)
	case "sqrt":
		return "√" + paren(p.arg())
	case "binom":
		n, k := p.arg(), p.arg()
		return "binom(" + n + ", " + k + ")"
	}
	// 知らないコマンドはそのまま残す。直後の {…} も括弧ごと残す (\overline{AB} が \overlineAB に
	// ならないように)。
	if !p.eof() && p.peek() == '{' {
		return `\` + name + "{" + p.arg() + "}"
	}
	return `\` + name
}

// paren は a が 1 つの塊 (isAtom) ならそのまま、そうでなければ (...) で囲む。
func paren(a string) string {
	if isAtom(a) {
		return a
	}
	return "(" + a + ")"
}

// isAtom は a を括弧なしで ^ や / に続けても読み違えない 1 つの塊かを返す。英数字・小数点・
// 添字 ([...]) と √ だけでできているか、全体が 1 組の括弧で囲まれていれば塊とみなす。
func isAtom(a string) bool {
	if a == "" {
		return true
	}
	if strings.HasPrefix(a, "(") && strings.HasSuffix(a, ")") && matchedOuter(a) {
		return true
	}
	depth := 0
	for _, r := range a {
		switch {
		case r == '[':
			depth++
		case r == ']':
			depth--
		case depth > 0:
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '√':
		default:
			return false
		}
	}
	return true
}

// matchedOuter は先頭の '(' が末尾の ')' と対応しているか (「(a)+(b)」は false)。
func matchedOuter(a string) bool {
	depth := 0
	for i, r := range a {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(a)-1 {
				return false
			}
		}
	}
	return depth == 0
}

// trimTrailingSpace は出力の末尾の空白を取り除き、取り除いた後の出力を返す
// ("A _ i" の "A " を "A" にして A[i] とするため)。
func trimTrailingSpace(b *strings.Builder) string {
	s := strings.TrimRightFunc(b.String(), unicode.IsSpace)
	b.Reset()
	b.WriteString(s)
	return s
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
