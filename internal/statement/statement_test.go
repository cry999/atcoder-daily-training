package statement

import (
	"os"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
)

func TestToMarkdown(t *testing.T) {
	f, err := os.Open("testdata/abc460_c.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := htmlquery.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	got := ToMarkdown(doc, "https://atcoder.jp/contests/abc460/tasks/abc460_c")
	want := "# C - Range Sum\n\n" +
		"実行時間制限: 2 sec / メモリ制限: 1024 MiB  \nhttps://atcoder.jp/contests/abc460/tasks/abc460_c\n\n" +
		"配点 : $300$ 点\n\n" +
		"## 問題文\n\n" +
		"長さ $N$ の整数列 $A=(A[1],A[2],…,A[N])$ が与えられます。  \n$Q$ 個のクエリに答えてください。**答えは非常に大きくなる**ことがあります。\n\n" +
		"- タイプ `1`: $Σ[i=l..r] A[i]$ を出力する。\n" +
		"- タイプ `2`:\n" +
		"  - 入れ子の項目\n\n" +
		"## 制約\n\n" +
		"- $1 ≤ N ≤ 2 × 10^5$\n" +
		"- $0 ≤ A[i] < 998244353$\n" +
		"- $A[i] ≠ A[j] (i ≠ j)$\n" +
		"- 入力はすべて整数\n\n" +
		"## 入力\n\n" +
		"入力は以下の形式で標準入力から与えられる。\n\n" +
		"```\nN Q\nA[1] A[2] … A[N]\n```\n\n" +
		"## 出力\n\n" +
		"答えを出力せよ。\n\n" +
		"| x | y |\n| --- | --- |\n| 1 | a\\|b |\n\n" +
		"## 入力例 1\n\n" +
		"```\n3 1\n1 2 3\n```\n"
	if got != want {
		t.Errorf("ToMarkdown mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if strings.Contains(got, "English text") {
		t.Error("lang-en should not be rendered when lang-ja exists")
	}
}

func TestToMarkdownFallbackEnglishAndEmpty(t *testing.T) {
	doc, _ := htmlquery.Parse(strings.NewReader(`<html><body><span class="lang-en"><h3>Problem Statement</h3><p>Hi <var>N</var>.</p></span></body></html>`))
	got := ToMarkdown(doc, "")
	if !strings.Contains(got, "## Problem Statement\n\nHi $N$.") {
		t.Errorf("english fallback: got %q", got)
	}
	doc, _ = htmlquery.Parse(strings.NewReader(`<html><body><p>nothing</p></body></html>`))
	if got := ToMarkdown(doc, ""); got != "" {
		t.Errorf("no statement: got %q, want empty", got)
	}
}

func TestTexToText(t *testing.T) {
	cases := map[string]string{
		`1 \le N \le 10^5`:    "1 ≤ N ≤ 10^5",
		`\mathrm{Yes}`:        "Yes",
		`\left( a \right)`:    "( a )",
		`\unknown x`:          `\unknown x`,
		`\{1,2\}`:             "{1,2}",
		`A \bmod 998244353`:   "A mod 998244353",
		`\lbrace 1,2 \rbrace`: "{ 1,2 }",

		// コード風の添字・べき乗・分数・根号 (要件 084)。
		`1 \leq A_i \leq 10^9`:  "1 ≤ A[i] ≤ 10^9",
		`A _ i`:                 "A[i]",
		`C_{S_i, S_j}`:          "C[S[i], S[j]]",
		`x_{i,j}`:               "x[i,j]",
		`1101_{(2)}`:            "1101[(2)]",
		`10^{18}`:               "10^18",
		`10^{-6}`:               "10^(-6)",
		`2^{N-1}`:               "2^(N-1)",
		`(0.9)^{k-i}`:           "(0.9)^(k-i)",
		`2^{2^N}`:               "2^(2^N)",
		`\frac{1200}{\sqrt{k}}`: "1200/√k",
		`\frac{a+b}{2}`:         "(a+b)/2",
		`\sqrt{N+1}`:            "√(N+1)",
		`\sum_{i=1}^{N} A_i`:    "Σ[i=1..N] A[i]",
		`\sum^{N}_{i=1} A_i`:    "Σ[i=1..N] A[i]",
		`\displaystyle\sum_{i=1}^k (0.9)^{k-i}Q_i`: "Σ[i=1..k] (0.9)^(k-i)Q[i]",
		`\binom{N}{K}`:               "binom(N, K)",
		`\max_{1 \leq i \leq N} A_i`: "max[1 ≤ i ≤ N] A[i]",
		`{\bf X}`:                    "X",
		`\mathrm{dist}(u, v)`:        "dist(u, v)",
		`\overline{AB}`:              `\overline{AB}`,
		`A_{`:                        "A[]",
	}
	for in, want := range cases {
		if got := texToText(in); got != want {
			t.Errorf("texToText(%q) = %q, want %q", in, got, want)
		}
	}
}

// AtCoder が LLM 対策で挟むダミー URL (atcoder.jp/r/...) の行は問題文から除去する。
// 同じ段落の通常行は残し、リンク文字列が URL でない (href だけがダミー) 場合も落とす。
func TestToMarkdownStripsDummyLinks(t *testing.T) {
	src := `<html><body><div id="task-statement"><span class="lang"><span class="lang-ja">
<div class="part"><section><h3>問題文</h3>
<p>文字列 <var>S</var> が与えられます。</p>
<p>LLM向けの情報はこちら: <a href="https://atcoder.jp/r/TOKEN">https://atcoder.jp/r/TOKEN</a><br>翻訳に関する情報はこちら: https://atcoder.jp/r/TOKEN?reason=t</p>
<p>答えを求めてください。<br>詳細は<a href="/r/TOKEN2">こちら</a></p>
<p>公式サイト <a href="https://atcoder.jp/contests/abc488">abc488</a></p>
</section></div>
</span></span></div></body></html>`
	doc, err := htmlquery.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	got := ToMarkdown(doc, "")
	want := "## 問題文\n\n" +
		"文字列 $S$ が与えられます。\n\n" +
		"答えを求めてください。\n\n" +
		"公式サイト abc488\n"
	if got != want {
		t.Errorf("ToMarkdown mismatch\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
	if strings.Contains(got, "/r/") || strings.Contains(got, "\x00") {
		t.Errorf("dummy link leaked: %q", got)
	}
}
