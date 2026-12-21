package sliceutil

import "strings"

// UniqueStrings trims whitespace, drops empty entries, and deduplicates
// case-sensitively while preserving first-seen order.
func UniqueStrings(items []string) []string {
	return uniqueStrings(items, func(s string) string { return s })
}

// UniqueStringsFold trims whitespace, drops empty entries, and deduplicates
// case-insensitively while preserving first-seen casing and order.
func UniqueStringsFold(items []string) []string {
	return uniqueStrings(items, strings.ToLower)
}

func uniqueStrings(items []string, keyFn func(string) string) []string {
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, raw := range items {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		key := keyFn(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}
