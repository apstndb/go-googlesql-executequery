package executequery

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// boxSingleColumn renders inner text as one boxed column titled columnTitle,
// matching upstream execute_query --output_mode=box for DESCRIBE
// (googlesql/tools/execute_query/output_query_result.cc: kUnicodeBoxGlyphs vs
// kAsciiBoxGlyphs when --use_box_glyphs is false; kUnicodeBoxGlyphs when true).
func boxSingleColumn(columnTitle, inner string, useUnicodeGlyphs bool) string {
	inner = strings.TrimRight(inner, "\r\n")
	lines := strings.Split(inner, "\n")
	all := append([]string{columnTitle}, lines...)
	mw := 0
	for _, s := range all {
		if n := utf8.RuneCountInString(s); n > mw {
			mw = n
		}
	}

	var horiz, vert, topLeft, topRight, sepLeft, sepRight, botLeft, botRight string
	if useUnicodeGlyphs {
		horiz = "─"
		vert = "│"
		topLeft, topRight = "┌", "┐"
		sepLeft, sepRight = "├", "┤"
		botLeft, botRight = "└", "┘"
	} else {
		horiz = "-"
		vert = "|"
		topLeft, topRight = "+", "+"
		sepLeft, sepRight = "+", "+"
		botLeft, botRight = "+", "+"
	}

	hBar := strings.Repeat(horiz, mw+2)
	var b strings.Builder
	b.WriteString(topLeft)
	b.WriteString(hBar)
	b.WriteString(topRight)
	b.WriteByte('\n')
	writeRow := func(line string) {
		b.WriteString(vert)
		b.WriteString(" ")
		fmt.Fprintf(&b, "%-*s", mw, line)
		b.WriteString(" ")
		b.WriteString(vert)
		b.WriteByte('\n')
	}
	writeRow(columnTitle)
	if len(lines) > 0 {
		b.WriteString(sepLeft)
		b.WriteString(hBar)
		b.WriteString(sepRight)
		b.WriteByte('\n')
		for _, line := range lines {
			writeRow(line)
		}
	}
	b.WriteString(botLeft)
	b.WriteString(hBar)
	b.WriteString(botRight)
	return b.String()
}

func describeUseUnicodeBoxGlyphs(cfg *Config) bool {
	if cfg.UseBoxGlyphs == nil {
		return true
	}
	return *cfg.UseBoxGlyphs
}
