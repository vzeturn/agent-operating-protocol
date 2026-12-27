package shop

import (
	"html"
)

// Title returns the title of an article as HTML for the list of results.
// Typed is what the user searched for.
func Title(title, typed string) string {
	return html.EscapeString(title)
}
