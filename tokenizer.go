package gofish

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

type token struct {
	value   string
	claimed bool
}

func tokenize(name string) []*token {
	groups := splitPreservingGroups(name)
	var tokens []*token
	for _, g := range groups {
		if g != "" {
			tokens = append(tokens, &token{value: g})
		}
	}
	return tokens
}

var groupedPatterns = []struct {
	pattern     string
	replacement string
}{
	{"dts-hd.ma", "DTS-HD MA"},
	{"dts-hd", "DTS-HD"},
	{"ddp5.1", "DDP5.1"},
	{"ddp7.1", "DDP7.1"},
	{"ddp2.0", "DDP2.0"},
	{"dd5.1", "DD5.1"},
	{"web-dl", "WEB-DL"},
	{"web-rip", "WEBRip"},
	{"blu-ray", "BluRay"},
	{"dvd-rip", "DVDRip"},
	{"h.264", "H.264"},
	{"h.265", "H.265"},
	{"director's.cut", "Directors Cut"},
	{"directors.cut", "Directors Cut"},
	{"director's cut", "Directors Cut"},
}

var fpsPattern = regexp.MustCompile(`(?i)(\d{2}\.\d{1,3}fps)`)

func splitPreservingGroups(s string) []string {
	s = stripBrackets(s)

	placeholders := map[string]string{}
	lower := strings.ToLower(s)
	for i, gp := range groupedPatterns {
		idx := strings.Index(lower, gp.pattern)
		if idx >= 0 {
			ph := fmt.Sprintf("\x00PH%d\x00", i)
			placeholders[ph] = gp.replacement
			s = s[:idx] + ph + s[idx+len(gp.pattern):]
			lower = strings.ToLower(s)
		}
	}

	if m := fpsPattern.FindStringIndex(s); m != nil {
		ph := "\x00PHFPS\x00"
		placeholders[ph] = strings.ToLower(s[m[0]:m[1]])
		s = s[:m[0]] + ph + s[m[1]:]
	}

	parts := splitOnDelimiters(s)

	for i, p := range parts {
		if replacement, ok := placeholders[p]; ok {
			parts[i] = replacement
		}
	}

	return parts
}

func stripBrackets(s string) string {
	var result strings.Builder
	depth := 0
	var bracketContent strings.Builder
	var opener rune

	for _, ch := range s {
		switch {
		case ch == '[' || ch == '(':
			if depth == 0 {
				opener = ch
			}
			depth++
			bracketContent.WriteRune(ch)
		case (ch == ']' && opener == '[') || (ch == ')' && opener == '('):
			bracketContent.WriteRune(ch)
			depth--
			if depth == 0 {
				content := bracketContent.String()
				inner := content[1 : len(content)-1]
				if looksLikeGroup(inner) {
					// skip bracket groups that look like release groups
				} else {
					result.WriteString(inner)
				}
				bracketContent.Reset()
			}
		case depth > 0:
			bracketContent.WriteRune(ch)
		default:
			result.WriteRune(ch)
		}
	}

	if bracketContent.Len() > 0 {
		result.WriteString(bracketContent.String())
	}

	return result.String()
}

func looksLikeGroup(s string) bool {
	if len(s) == 0 {
		return false
	}
	if screenSizeRe.MatchString(s) || yearRe.MatchString(s) {
		return false
	}
	for _, ch := range s {
		if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && ch != '-' && ch != '_' {
			return false
		}
	}
	return true
}

func splitOnDelimiters(s string) []string {
	var parts []string
	var current strings.Builder

	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '.' || ch == '_' || ch == ' ' || ch == '-':
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}
