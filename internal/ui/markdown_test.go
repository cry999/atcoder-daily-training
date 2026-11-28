package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestMathToCode(t *testing.T) {
	in := "長さ $N$ の列 $A=(A_1,\\ldots)$\n```\n$keep$\n```\n$a`b$"
	want := "長さ `N` の列 `A=(A_1,\\ldots)`\n```\n$keep$\n```\n$a`b$"
	if got := mathToCode(in); got != want {
		t.Fatalf("mathToCode = %q, want %q", got, want)
	}
}

// 空白の無い日本語の段落も表示幅で折り返し、続きの行は字下げ・箇条書き記号の分だけ下げる。
func TestRenderMarkdownWrapsJapanese(t *testing.T) {
	md := "## 問題文\n\n" + strings.Repeat("あ", 40) + "\n\n- " + strings.Repeat("い", 40) + "\n"
	lines, err := RenderMarkdown(md, 30, "notty")
	if err != nil {
		t.Fatal(err)
	}
	var plain []string
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 30 {
			t.Fatalf("line %q is %d wide, want <= 30", ansi.Strip(l), w)
		}
		plain = append(plain, ansi.Strip(l))
	}
	joined := strings.Join(plain, "\n")
	if strings.Count(joined, "あ") != 40 || strings.Count(joined, "い") != 40 {
		t.Fatalf("text lost while wrapping:\n%s", joined)
	}
	// 箇条書きの続きの行は記号の後ろに揃う (先頭が空白で始まる)。
	for i, l := range plain {
		if strings.Contains(l, "• ") && i+1 < len(plain) && strings.Contains(plain[i+1], "い") {
			if !strings.HasPrefix(plain[i+1], "    ") {
				t.Fatalf("list continuation not indented: %q", plain[i+1])
			}
		}
	}
}
