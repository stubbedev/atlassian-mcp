package text

import (
	"strings"
	"testing"
)

func TestToASCII(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"plain ASCII", "plain ASCII"},
		{"a → b — “quoted” …", "a > b - \"quoted\" ..."},
		{"café ✓", "cafe v"},
		{"emoji 🚀 end", "emoji :rocket: end"},
		{"1️⃣ 👍🏽 ✅", "1 :thumbsup: :white_check_mark:"},
		{"日本語 Ελληνικά", "RiBenYu Ellinika"},
	}
	for _, tc := range cases {
		if got := ToASCII(tc.in); got != tc.want {
			t.Errorf("ToASCII(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, s := range []string{"a → b — “quoted” …", "emoji 🚀 end", "1️⃣ 👍🏽 ✅"} {
		if got := ToASCII(ToASCII(s)); got != ToASCII(s) {
			t.Errorf("ToASCII is not idempotent for %q: %q", s, got)
		}
	}
	for _, b := range []byte(ToASCII("x—y")) {
		if b >= 0x80 {
			t.Errorf("ToASCII left non-ASCII byte %#x", b)
		}
	}
}

func TestMarshalASCIIJSON(t *testing.T) {
	got, err := MarshalASCIIJSON(map[string]any{
		"text":   "a → b — “quoted” … 🚀",
		"nested": map[string]any{"title": "café", "count": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range got {
		if b >= 0x80 {
			t.Fatalf("MarshalASCIIJSON emitted non-ASCII byte %#x: %s", b, got)
		}
	}
	want := `{"nested":{"count":2,"title":"cafe"},"text":"a > b - \"quoted\" ... :rocket:"}`
	if string(got) != want {
		t.Errorf("MarshalASCIIJSON = %s, want %s", got, want)
	}
}

func TestPageText(t *testing.T) {
	text := strings.Repeat("x", 100)
	if got := Page(text, 0, 200, "charOffset", "maxChars"); got != text {
		t.Error("short text should come back whole")
	}
	got := Page(text, 0, 40, "charOffset", "maxChars")
	if !strings.HasPrefix(got, strings.Repeat("x", 40)) {
		t.Error("wrong window")
	}
	// A truncated response must name the argument that continues it.
	if !strings.Contains(got, "charOffset=40") || !strings.Contains(got, "maxChars") {
		t.Errorf("no continuation hint: %q", got)
	}
	if tail := Page(text, 40, 60, "charOffset", "maxChars"); tail != strings.Repeat("x", 60) {
		t.Errorf("tail = %q", tail)
	}
}
