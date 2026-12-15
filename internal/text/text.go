package text

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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

var asciiReplacements = map[rune]string{
	'\u00a0': " ", '\u2007': " ", '\u202f': " ", '\u2009': " ", '\u200b': "",
	'\u2018': "'", '\u2019': "'", '\u201a': "'", '\u201b': "'",
	'\u201c': "\"", '\u201d': "\"", '\u201e': "\"", '\u201f': "\"",
	'\u2010': "-", '\u2011': "-", '\u2012': "-", '\u2013': "-", '\u2014': "-", '\u2015': "-", '\u2212': "-",
	'\u2026': "...",
	'\u2022': "*", '\u00b7': "*", '\u2023': "*", '\u2043': "*",
	'\u2190': "<-", '\u2192': "->", '\u2194': "<->", '\u21d0': "<=", '\u21d2': "=>",
	'\u2713': "v", '\u2714': "v", '\u2717': "x", '\u2718': "x",
	'\u00d7': "x", '\u00a9': "(c)", '\u00ae': "(r)", '\u2122': "(tm)", '\u2139': ":information_source:",
	'\u200d': "", '\u20e3': "", '\ufe0e': "", '\ufe0f': "",
	'\U0001f3fb': "", '\U0001f3fc': "", '\U0001f3fd': "", '\U0001f3fe': "", '\U0001f3ff': "",
	'\u2028': "\n", '\u2029': "\n",
	'🚀': ":rocket:", '✅': ":white_check_mark:", '❌': ":x:", '❎': ":negative_squared_cross_mark:",
	'☑': ":ballot_box_with_check:", '⚠': ":warning:", '❗': ":exclamation:", '❓': ":question:",
	'👍': ":thumbsup:", '👎': ":thumbsdown:", '👏': ":clap:", '🙏': ":pray:", '👀': ":eyes:", '🤔': ":thinking:",
	'😀': ":grinning:", '😄': ":smile:", '😊': ":blush:", '😅': ":sweat_smile:", '😂': ":joy:", '😉': ":wink:",
	'🙂': ":slightly_smiling_face:", '🙃': ":upside_down_face:", '😎': ":sunglasses:", '😢': ":cry:", '😭': ":sob:", '😡': ":rage:",
	'❤': ":heart:", '💔': ":broken_heart:", '🎉': ":tada:", '🔥': ":fire:", '✨': ":sparkles:", '💡': ":bulb:",
	'🐛': ":bug:", '🐞': ":beetle:", '🔧': ":wrench:", '🔨': ":hammer:", '🛠': ":hammer_and_wrench:", '⚙': ":gear:",
	'🧪': ":test_tube:", '📝': ":memo:", '📌': ":pushpin:", '📎': ":paperclip:", '🔗': ":link:", '📦': ":package:",
	'📊': ":bar_chart:", '📈': ":chart_with_upwards_trend:", '📉': ":chart_with_downwards_trend:",
	'📅': ":calendar:", '🗓': ":spiral_calendar:", '⏰': ":alarm_clock:", '⏳': ":hourglass:", '⏱': ":stopwatch:",
	'🔍': ":mag:", '🔎': ":mag_right:", '🧹': ":broom:", '🚧': ":construction:", '🏗': ":building_construction:",
	'💥': ":boom:", '🎯': ":dart:", '📣': ":loudspeaker:", '💬': ":speech_balloon:", '💯': ":100:",
	'⭐': ":star:", '🌟': ":star2:", '🔴': ":red_circle:", '🟠': ":orange_circle:", '🟡': ":yellow_circle:",
	'🟢': ":green_circle:", '🔵': ":blue_circle:", '🟣': ":purple_circle:", '⚫': ":black_circle:", '⚪': ":white_circle:",
	'🚫': ":no_entry_sign:", '⛔': ":no_entry:", '🛑': ":octagonal_sign:", '🔒': ":lock:", '🔓': ":unlock:",
	'🔑': ":key:", '🛡': ":shield:", '👤': ":bust_in_silhouette:", '🔁': ":repeat:", '🔄': ":arrows_counterclockwise:",
	'➕': ":heavy_plus_sign:", '➖': ":heavy_minus_sign:", '⬆': ":arrow_up:", '⬇': ":arrow_down:",
	'⬅': ":arrow_left:", '➡': ":arrow_right:", '🆘': ":sos:", '💻': ":computer:", '🖥': ":desktop_computer:",
	'📱': ":iphone:", '☕': ":coffee:", '🍕': ":pizza:", '🎈': ":balloon:", '🏆': ":trophy:",
	'🥇': ":first_place_medal:", '🚨': ":rotating_light:",
}

// ToASCII folds text to plain ASCII for endpoints that reject or crash on
// non-ASCII payloads. Common typography and emoji map to ASCII equivalents
// (emoji to GitHub-style shortcodes); any other non-ASCII rune becomes '?' so
// the loss stays visible.
func ToASCII(s string) string {
	if isASCII(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x80 {
			b.WriteRune(r)
			continue
		}
		if repl, ok := asciiReplacements[r]; ok {
			b.WriteString(repl)
			continue
		}
		b.WriteRune('?')
	}
	return b.String()
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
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
