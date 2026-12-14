// Package util holds small shared helpers used across the backend and CLI.
package util

import (
	"strconv"
	"strings"
)

// VersionGreater reports whether semantic-version string a is strictly
// greater than b. Non-numeric parts are compared as strings; missing parts
// count as zero. "1.0.10" > "1.0.9" > "1.0.3" and "1.0.5" > "1.0".
func VersionGreater(a, b string) bool {
	pa := splitVersion(a)
	pb := splitVersion(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		av := part(pa, i)
		bv := part(pb, i)
		if av != bv {
			return av > bv
		}
	}
	return false
}

func splitVersion(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	fields := strings.FieldsFunc(v, func(r rune) bool {
		return r == '.' || r == '-' || r == '+'
	})
	out := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			// stop at first non-numeric segment (e.g. "1.0.5-beta" handled by
			// the FieldsFunc split, anything else stops comparison here)
			break
		}
		out = append(out, n)
	}
	return out
}

func part(parts []int, i int) int {
	if i < len(parts) {
		return parts[i]
	}
	return 0
}
