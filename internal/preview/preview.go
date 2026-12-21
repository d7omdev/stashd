// Package preview prepares a clip for the full preview: stats and formatting.
package preview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/dustin/go-humanize"
)

// Format pretty-prints JSON (clipse-gui's Ctrl+B). It returns the text
// unchanged and false when there is nothing to format.
func Format(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if t == "" || (t[0] != '{' && t[0] != '[') {
		return text, false
	}
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(t), "", "  "); err != nil {
		return text, false
	}
	out := b.String()
	return out, out != text
}

// Stats is the one-line summary under the preview title,
// e.g. "3 lines · 42 words · 210 characters".
func Stats(text string) string {
	if text == "" {
		return "empty"
	}
	lines := strings.Count(strings.TrimRight(text, "\n"), "\n") + 1
	words := len(strings.Fields(text))
	chars := utf8.RuneCountInString(text)
	parts := []string{}
	if lines > 1 {
		parts = append(parts, plural(lines, "line"))
	}
	parts = append(parts, plural(words, "word"), plural(chars, "character"))
	if len(text) >= 10_000 {
		parts = append(parts, humanize.Bytes(uint64(len(text))))
	}
	return strings.Join(parts, " · ")
}

func plural(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return fmt.Sprintf("%s %ss", humanize.Comma(int64(n)), w)
}
