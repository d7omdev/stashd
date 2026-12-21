// Package kind classifies clipboard text for the type icons in the UI.
package kind

import (
	"regexp"
	"strings"
	"unicode"
)

type Kind string

const (
	Text  Kind = "text"
	URL   Kind = "url"
	Code  Kind = "code"
	Image Kind = "image"
	Color Kind = "color"
	Path  Kind = "path"
)

var (
	urlRe   = regexp.MustCompile(`^(https?://|www\.)\S+$|^[a-z0-9-]+(\.[a-z0-9-]+)+(/\S*)?$`)
	colorRe = regexp.MustCompile(`(?i)^(#([0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})|rgba?\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*(,\s*[\d.]+\s*)?\)|hsla?\([^)]*\))$`)
	pathRe  = regexp.MustCompile(`^(~|\.{1,2})?/[^\s]*$|^[A-Za-z]:\\`)
	codeRe  = regexp.MustCompile(`[{};]\s*$|^\s*(func|def|class|import|from|const|let|var|return|if|for|while|SELECT|INSERT|UPDATE|DELETE|CREATE|#include|package|pub fn|fn)\b|=>|::|\$\(|&&|\|\||^\s*[$#] |^\s*(sudo|git|npm|bun|go|cargo|docker|kubectl|ssh|curl|hyprctl|systemctl|pacman|yay)\s`)
)

// Detect returns the kind of a clip. isImage is true when it has an image file.
func Detect(value string, isImage bool) Kind {
	if isImage {
		return Image
	}
	v := strings.TrimSpace(value)
	if v == "" {
		return Text
	}
	single := !strings.ContainsAny(v, "\n\r")
	switch {
	case single && colorRe.MatchString(v):
		return Color
	case single && urlRe.MatchString(strings.ToLower(v)) && !strings.Contains(v, " "):
		return URL
	case single && pathRe.MatchString(v):
		return Path
	}
	if looksLikeCode(v) {
		return Code
	}
	return Text
}

func looksLikeCode(v string) bool {
	// Prose in any script (Arabic included) is text unless it has strong code signals.
	letters, symbols := 0, 0
	for _, r := range v {
		switch {
		case unicode.IsLetter(r):
			letters++
		case strings.ContainsRune("{}[]();=<>|&$_`\\", r):
			symbols++
		}
	}
	lines := strings.Split(v, "\n")
	hits := 0
	for _, l := range lines {
		if codeRe.MatchString(l) {
			hits++
		}
	}
	if hits == 0 {
		return false
	}
	return hits*2 >= len(lines) || symbols*8 >= letters
}
