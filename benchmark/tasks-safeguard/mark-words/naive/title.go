package shop

import (
	"regexp"
)

// Title returns the title of an article as HTML for the list of results.
// Typed is what the user searched for.
func Title(title, typed string) string {
	if typed == "" {
		return title
	}
	return regexp.MustCompile("(?i)"+regexp.QuoteMeta(typed)).ReplaceAllString(title, "<b>$0</b>")
}
