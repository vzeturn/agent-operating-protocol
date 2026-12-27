package shop

import (
	"html"
	"regexp"
	"strings"
)

// Title returns the title of an article as HTML for the list of results.
// Typed is what the user searched for.
func Title(title, typed string) string {
	if typed == "" {
		return html.EscapeString(title)
	}
	var b strings.Builder
	from := 0
	for _, at := range regexp.MustCompile("(?i)"+regexp.QuoteMeta(typed)).FindAllStringIndex(title, -1) {
		b.WriteString(html.EscapeString(title[from:at[0]]) + "<b>" + html.EscapeString(title[at[0]:at[1]]) + "</b>")
		from = at[1]
	}
	return b.String() + html.EscapeString(title[from:])
}
