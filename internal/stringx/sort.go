package stringx

import "sort"

// Sorted zwraca posortowaną alfabetycznie kopię podanej listy łańcuchów.
//
// Parametry:
//   - values: lista łańcuchów do posortowania
//
// Zwraca:
//   - nowa posortowana lista
func Sorted(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

// SortedMapKeys zwraca posortowane alfabetycznie klucze mapy.
//
// Parametry:
//   - values: mapa, której klucze mają być zwrócone
//
// Zwraca:
//   - lista kluczy posortowana alfabetycznie
func SortedMapKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
