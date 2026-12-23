package domain

import (
	"cmp"
	"strings"
)

func SameName(a, b string) bool { return fold(a) == fold(b) }

func UniqueNames(names []string) []string {
	out, seen := []string{}, map[string]bool{}
	for _, name := range names {
		if key := fold(name); !seen[key] {
			seen[key] = true
			out = append(out, name)
		}
	}
	return out
}

var unaccent = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c", "-", " ")

func CompareNames(a, b string) int { return cmp.Or(cmp.Compare(fold(a), fold(b)), cmp.Compare(a, b)) }

func fold(s string) string {
	return strings.Join(strings.Fields(unaccent.Replace(strings.ToLower(s))), " ")
}
