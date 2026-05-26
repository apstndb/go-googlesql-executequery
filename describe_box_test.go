package executequery

import (
	"strings"
	"testing"
)

func TestBoxSingleColumnAscii(t *testing.T) {
	t.Parallel()
	got := boxSingleColumn("Describe", "a\nbb", false)
	want := strings.TrimSpace(`
+----------+
| Describe |
+----------+
| a        |
| bb       |
+----------+`)
	if strings.TrimSpace(got) != want {
		t.Fatalf("ASCII box mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestBoxSingleColumnUnicode(t *testing.T) {
	t.Parallel()
	got := boxSingleColumn("Describe", "a\nbb", true)
	want := strings.TrimSpace(`
┌──────────┐
│ Describe │
├──────────┤
│ a        │
│ bb       │
└──────────┘`)
	if strings.TrimSpace(got) != want {
		t.Fatalf("Unicode box mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestDescribeUseUnicodeBoxGlyphs(t *testing.T) {
	t.Parallel()
	uni := true
	ascii := false
	if !describeUseUnicodeBoxGlyphs(&Config{}) {
		t.Fatal("nil UseBoxGlyphs should default to Unicode")
	}
	if !describeUseUnicodeBoxGlyphs(&Config{UseBoxGlyphs: &uni}) {
		t.Fatal("true -> Unicode")
	}
	if describeUseUnicodeBoxGlyphs(&Config{UseBoxGlyphs: &ascii}) {
		t.Fatal("false -> ASCII")
	}
}
