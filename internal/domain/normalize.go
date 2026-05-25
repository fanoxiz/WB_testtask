package domain

import "strings"

func NormalizeQuery(query string) string {
	parts := strings.Fields(strings.ToLower(query))
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ")
}
