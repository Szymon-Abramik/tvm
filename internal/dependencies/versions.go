package dependencies

import (
	"regexp"
	"strconv"
	"strings"
)

var numericVersionPrefixRe = regexp.MustCompile(`^v?\d+(?:\.\d+)*$`)
var plainExactVersionRe = regexp.MustCompile(`^v?\d+(?:\.\d+){1,4}(?:[-+][A-Za-z0-9][A-Za-z0-9._+-]*)?$`)

// SortVersionsDescending sortuje listę wersji malejąco (od najnowszej do najstarszej).
//
// Parametry:
//   - versions: lista wersji do posortowania
//
// Zwraca:
//   - nowa lista posortowana malejąco
func SortVersionsDescending(versions []string) []string {
	sorted := append([]string(nil), versions...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && CompareVersions(sorted[j], sorted[j-1]) > 0; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	return sorted
}

// CompareVersions porównuje dwa łańcuchy wersji semantycznych.
// Zwraca liczbę ujemną gdy lewa < prawa, 0 gdy równe, dodatnią gdy lewa > prawa.
//
// Parametry:
//   - left: pierwsza wersja
//   - right: druga wersja
//
// Zwraca:
//   - -1 gdy left < right, 0 gdy równe, 1 gdy left > right
func CompareVersions(left string, right string) int {
	leftParts := versionTokens(left)
	rightParts := versionTokens(right)
	limit := len(leftParts)
	if len(rightParts) > limit {
		limit = len(rightParts)
	}
	for i := 0; i < limit; i++ {
		leftPart := versionPart{}
		rightPart := versionPart{}
		if i < len(leftParts) {
			leftPart = leftParts[i]
		}
		if i < len(rightParts) {
			rightPart = rightParts[i]
		}
		if cmp := leftPart.compare(rightPart); cmp != 0 {
			return cmp
		}
	}
	return 0
}

// VersionMatchesPrefix sprawdza, czy wersja zaczyna się od podanego prefiksu.
// Prefiks "v" jest pomijany przy porównaniu. Np. VersionMatchesPrefix("20.20.1", "20") → true.
//
// Parametry:
//   - version: pełna wersja
//   - requested: żądany prefiks
//
// Zwraca:
//   - true gdy wersja pasuje do prefiksu
func VersionMatchesPrefix(version string, requested string) bool {
	requested = strings.TrimSpace(strings.TrimPrefix(requested, "v"))
	version = strings.TrimSpace(strings.TrimPrefix(version, "v"))
	if requested == "" {
		return true
	}
	requestedParts := strings.Split(requested, ".")
	versionParts := strings.Split(version, ".")
	if len(requestedParts) > len(versionParts) {
		return false
	}
	for i, part := range requestedParts {
		if part != versionParts[i] {
			return false
		}
	}
	return true
}

// MajorVersion zwraca główny numer wersji (przed pierwszym kropką, myślnikiem lub plusem).
//
// Parametry:
//   - version: pełna wersja
//
// Zwraca:
//   - główny numer wersji
func MajorVersion(version string) string {
	version = strings.TrimSpace(strings.TrimPrefix(version, "v"))
	for i, r := range version {
		if r == '.' || r == '-' || r == '+' {
			if i > 0 {
				return version[:i]
			}
			return version
		}
	}
	return version
}

// IsNumericVersionPrefix sprawdza, czy wersja składa się wyłącznie z cyfr i kropek (jest numerycznym prefiksem).
//
// Parametry:
//   - version: wersja do sprawdzenia
//
// Zwraca:
//   - true gdy wersja jest numerycznym prefiksem
func IsNumericVersionPrefix(version string) bool {
	return numericVersionPrefixRe.MatchString(strings.TrimSpace(version))
}

func IsPlainExactVersion(version string) bool {
	return plainExactVersionRe.MatchString(strings.TrimSpace(version))
}

// IsStableVersion sprawdza, czy wersja jest stabilna (nie zawiera "-" ani "+").
//
// Parametry:
//   - version: wersja do sprawdzenia
//
// Zwraca:
//   - true gdy wersja jest stabilna
func IsStableVersion(version string) bool {
	return !strings.ContainsAny(version, "-+")
}

type versionPart struct {
	text   string
	number int
	isNum  bool
}

func (p versionPart) compare(other versionPart) int {
	if p.isNum && other.isNum {
		switch {
		case p.number > other.number:
			return 1
		case p.number < other.number:
			return -1
		default:
			return 0
		}
	}
	if p.isNum != other.isNum {
		if p.isNum {
			return 1
		}
		return -1
	}
	return strings.Compare(p.text, other.text)
}

func versionTokens(version string) []versionPart {
	version = strings.TrimSpace(strings.TrimPrefix(version, "v"))
	var parts []versionPart
	for _, raw := range strings.FieldsFunc(version, func(r rune) bool {
		return r == '.' || r == '-' || r == '_' || r == '+'
	}) {
		if raw == "" {
			continue
		}
		if n, err := strconv.Atoi(raw); err == nil {
			parts = append(parts, versionPart{number: n, isNum: true})
			continue
		}
		parts = append(parts, versionPart{text: raw})
	}
	return parts
}
