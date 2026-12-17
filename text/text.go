// Package text holds small string helpers for the demo project.
package text

import "strings"

// Title upper-cases the first letter of each word in s.
func Title(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if w == "" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
