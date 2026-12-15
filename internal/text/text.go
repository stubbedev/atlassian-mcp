package text

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"

	anyascii "github.com/anyascii/go"
)

// Page returns the window [offset, offset+limit) of text, and — when there
// is more — a hint naming the exact argument that fetches the rest. A truncated
// response that does not say how to continue is a dead end: the caller either
// guesses an argument or silently works from half the content.
func Page(text string, offset, limit int, offsetArg, limitArg string) string {
	if limit <= 0 {
		limit = 8000
	}
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	end := min(offset+limit, len(text))
	chunk := text[offset:end]
	remaining := len(text) - end
	if remaining == 0 {
		if offset == 0 {
			return text
		}
		return chunk
	}
	return chunk + fmt.Sprintf("\n\n... (truncated, %d more chars — pass %s=%d for the next chunk, or raise %s)", remaining, offsetArg, end, limitArg)
}

// ToASCII transliterates text to printable ASCII for endpoints that reject or
// crash on non-ASCII payloads. Typography and emoji map to ASCII equivalents
// (emoji to shortcodes), accents and non-Latin scripts are romanized, and
// characters with no ASCII mapping are dropped.
func ToASCII(s string) string {
	return anyascii.Transliterate(s)
}

// MarshalASCIIJSON encodes a JSON request payload with every string value
// folded to ASCII, so an API that rejects or crashes on non-ASCII text never
// sees it. Numbers and non-string fields pass through unchanged.
func MarshalASCIIJSON(body any) ([]byte, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encoding JSON request body: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var payload any
	if err := dec.Decode(&payload); err != nil {
		return nil, fmt.Errorf("re-reading JSON request body: %w", err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(asciiJSONValue(payload)); err != nil {
		return nil, fmt.Errorf("encoding ASCII JSON request body: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func asciiJSONValue(v any) any {
	switch x := v.(type) {
	case string:
		return ToASCII(x)
	case []any:
		for i := range x {
			x[i] = asciiJSONValue(x[i])
		}
		return x
	case map[string]any:
		for k, val := range x {
			x[k] = asciiJSONValue(val)
		}
		return x
	default:
		return v
	}
}

func Unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// ── helpers ──────────────────────────────────────────────────────────────────

func Or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// Pluralize renders "1 file" / "2 files".
func Pluralize(n int, one, many string) string {
	if n == 1 {
		return strconv.Itoa(n) + " " + one
	}
	return strconv.Itoa(n) + " " + many
}
