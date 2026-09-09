package model

import "strings"

// SearchExcerpt keeps highlighting as text so templates always escape user content.
type SearchExcerpt struct {
	Before string
	Match  string
	After  string
}

func (n *Note) SearchExcerpt(query string) SearchExcerpt {
	query = strings.TrimSpace(query)
	if query == "" {
		return SearchExcerpt{}
	}
	text := []rune(strings.Join(strings.Fields(n.ContentMD), " "))
	needle := []rune(strings.ToLower(query))
	lower := []rune(strings.ToLower(string(text)))
	pos := -1
	for i := 0; i+len(needle) <= len(lower); i++ {
		if string(lower[i:i+len(needle)]) == string(needle) {
			pos = i
			break
		}
	}
	if pos < 0 {
		end := min(len(text), 120)
		suffix := ""
		if end < len(text) {
			suffix = "…"
		}
		return SearchExcerpt{Before: string(text[:end]) + suffix}
	}
	start := max(0, pos-40)
	end := min(len(text), pos+len(needle)+80)
	before, after := string(text[start:pos]), string(text[pos+len(needle):end])
	if start > 0 {
		before = "…" + before
	}
	if end < len(text) {
		after += "…"
	}
	return SearchExcerpt{before, string(text[pos : pos+len(needle)]), after}
}
