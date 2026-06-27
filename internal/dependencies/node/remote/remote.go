package remote

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tvm/internal/dependencies"
)

const IndexURL = "https://nodejs.org/dist/index.json"

// FetchReleases to domyślna funkcja pobierająca listę wydań Node.js.
var FetchReleases = FetchReleasesFromDist

// Release reprezentuje wydanie Node.js z indeksu dystrybucji.
type Release struct {
	// Version to pełna wersja Node.js (np. "v20.20.1").
	Version string `json:"version"`
	// Files to lista dostępnych platform dla tego wydania.
	Files []string `json:"files"`
	// LTS to nazwa kodowa wydania LTS (pusta jeśli nie LTS).
	LTS string `json:"-"`
}

// UnmarshalJSON implementuje interfejs json.Unmarshaler dla Release.
// Pole LTS może być łańcuchem (nazwa kodowa) lub false (gdy nie LTS).
func (r *Release) UnmarshalJSON(data []byte) error {
	var raw struct {
		Version string          `json:"version"`
		Files   []string        `json:"files"`
		LTS     json.RawMessage `json:"lts"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Version = raw.Version
	r.Files = raw.Files
	var codename string
	if err := json.Unmarshal(raw.LTS, &codename); err == nil {
		r.LTS = codename
	}
	return nil
}

// List filtruje listę wydań Node.js według selektora i platformy.
// Oznacza wersje LTS notatką "lts/<codename>". Prefiks "v" jest pomijany.
//
// Parametry:
//   - releases: lista wydań Node.js
//   - selector: selektor ("", "latest", "lts" lub prefiks wersji)
//   - platform: platforma docelowa (np. "linux-x64")
//
// Zwraca:
//   - lista RemoteVersion z notatkami
func List(releases []Release, selector string, platform string) []dependencies.RemoteVersion {
	var versions []dependencies.RemoteVersion
	selector = strings.TrimPrefix(strings.TrimSpace(selector), "v")
	for _, release := range releases {
		version := strings.TrimPrefix(release.Version, "v")
		if !MatchesSelector(release, version, selector) || !HasFile(release, platform) {
			continue
		}
		remote := dependencies.RemoteVersion{Version: version}
		if release.LTS != "" {
			remote.Note = "lts/" + strings.ToLower(release.LTS)
		}
		versions = append(versions, remote)
	}
	return versions
}

// ResolveVersion rozwiązuje żądaną wersję Node.js do konkretnej wersji do pobrania.
// Obsługuje "latest", "lts", prefiksy numeryczne i dokładne wersje.
//
// Parametry:
//   - requested: żądana wersja lub alias
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func ResolveVersion(requested string, osName string, arch string) (string, error) {
	requested = strings.TrimPrefix(strings.TrimSpace(requested), "v")
	if err := ValidateRequest(requested); err != nil {
		return "", err
	}
	if VersionIsExact(requested) {
		return requested, nil
	}
	releases, err := FetchReleases(IndexURL)
	if err != nil {
		return "", err
	}
	platform := Platform(osName, arch)
	for _, release := range releases {
		version := strings.TrimPrefix(release.Version, "v")
		if MatchesSelector(release, version, requested) && HasFile(release, platform) {
			return version, nil
		}
	}
	return "", fmt.Errorf("node version %q for platform %s not found in %s", requested, platform, IndexURL)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Node.js do listy już zainstalowanych wersji.
//
// Parametry:
//   - requested: żądana wersja lub alias
//   - installedVersions: lista zainstalowanych wersji
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func ResolveInstalledVersion(requested string, installedVersions []string) (string, bool) {
	requested = strings.TrimPrefix(strings.TrimSpace(requested), "v")
	if err := ValidateRequest(requested); err != nil {
		return "", false
	}
	if VersionIsExact(requested) {
		for _, version := range installedVersions {
			if version == requested {
				return version, true
			}
		}
		return "", false
	}
	if requested == "lts" {
		return "", false
	}
	for _, version := range sortVersionsDescending(installedVersions) {
		if requested == "" || requested == "latest" || dependencies.VersionMatchesPrefix(version, requested) {
			return version, true
		}
	}
	return "", false
}

// ResolveInstalledVersionWithMetadata dopasowuje lokalną wersję Node.js z użyciem metadanych instalacji.
func ResolveInstalledVersionWithMetadata(requested string, installed []dependencies.InstalledVersion) (string, bool) {
	requested = strings.TrimPrefix(strings.TrimSpace(requested), "v")
	if err := ValidateRequest(requested); err != nil {
		return "", false
	}
	if requested == "lts" {
		ltsVersions := make([]string, 0, len(installed))
		for _, item := range installed {
			if strings.EqualFold(item.Channel, "lts") {
				ltsVersions = append(ltsVersions, item.Version)
			}
		}
		if len(ltsVersions) == 0 {
			return "", false
		}
		return dependencies.SortVersionsDescending(ltsVersions)[0], true
	}
	versions := make([]string, 0, len(installed))
	for _, item := range installed {
		versions = append(versions, item.Version)
	}
	return ResolveInstalledVersion(requested, versions)
}

// RemoteNoteForVersion zwraca notatkę upstream dla konkretnej wersji Node.js, jeśli jest dostępna.
func RemoteNoteForVersion(version string, osName string, arch string) (string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return "", nil
	}
	versions, err := RemoteVersions(version, osName, arch)
	if err != nil {
		return "", err
	}
	for _, candidate := range versions {
		if candidate.Version == version {
			return candidate.Note, nil
		}
	}
	return "", nil
}

// RemoteVersions pobiera zdalną listę wersji Node.js z nodejs.org i filtruje według selektora i platformy.
//
// Parametry:
//   - selector: selektor wersji
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać danych
func RemoteVersions(selector string, osName string, arch string) ([]dependencies.RemoteVersion, error) {
	if err := ValidateRequest(selector); err != nil {
		return nil, err
	}
	releases, err := FetchReleases(IndexURL)
	if err != nil {
		return nil, err
	}
	return List(releases, selector, Platform(osName, arch)), nil
}

// MatchesSelector sprawdza, czy wydanie Node.js pasuje do selektora.
//
// Parametry:
//   - release: wydanie Node.js
//   - version: wersja (bez prefiksu "v")
//   - requested: selektor ("", "latest", "lts" lub prefiks)
//
// Zwraca:
//   - true gdy wydanie pasuje
func MatchesSelector(release Release, version string, requested string) bool {
	if requested == "" || requested == "latest" {
		return true
	}
	if requested == "lts" {
		return release.LTS != ""
	}
	return dependencies.VersionMatchesPrefix(version, requested)
}

// HasFile sprawdza, czy wydanie Node.js ma plik dla podanej platformy.
//
// Parametry:
//   - release: wydanie Node.js
//   - platform: platforma (np. "linux-x64")
//
// Zwraca:
//   - true gdy platforma jest dostępna
func HasFile(release Release, platform string) bool {
	for _, file := range release.Files {
		if file == platform {
			return true
		}
	}
	return false
}

// Platform mapuje nazwę systemu i architekturę na platformę Node.js (np. "linux-x64", "win-x64").
//
// Parametry:
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - nazwa platformy dla Node.js
func Platform(osName, arch string) string {
	nodeArch := arch
	switch arch {
	case "amd64":
		nodeArch = "x64"
	case "386":
		nodeArch = "x86"
	}
	if osName == "windows" {
		return "win-" + nodeArch
	}
	if osName == "darwin" {
		return "darwin-" + nodeArch
	}
	return "linux-" + nodeArch
}

// VersionIsExact sprawdza, czy wersja zawiera co najmniej 3 segmenty (np. "20.20.1").
//
// Parametry:
//   - version: wersja do sprawdzenia
//
// Zwraca:
//   - true gdy to dokładna wersja (3+ segmenty)
func VersionIsExact(version string) bool {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	return dependencies.IsPlainExactVersion(version) && strings.Count(version, ".") >= 2
}

// ValidateRequest waliduje format żądanej wersji Node.js.
// Dozwolone: "", "latest", "lts", prefiks numeryczny (np. "24") lub dokładna wersja (np. "20.20.1").
//
// Parametry:
//   - requested: żądana wersja do walidacji
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func ValidateRequest(requested string) error {
	requested = strings.TrimPrefix(strings.TrimSpace(requested), "v")
	if requested == "" || requested == "latest" || requested == "lts" || dependencies.IsNumericVersionPrefix(requested) {
		return nil
	}
	return fmt.Errorf("unsupported node selector %q: use latest, lts, a numeric major like 24, or an exact version", requested)
}

// FetchReleasesFromDist pobiera listę wydań Node.js z nodejs.org.
//
// Parametry:
//   - url: URL do indeksu dystrybucji
//
// Zwraca:
//   - lista wydań
//   - błąd gdy pobieranie lub parsowanie JSON się nie powiodło
func FetchReleasesFromDist(url string) ([]Release, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("download %s: unexpected status %s", url, res.Status)
	}
	var releases []Release
	if err := json.NewDecoder(res.Body).Decode(&releases); err != nil {
		return nil, err
	}
	return releases, nil
}

func sortVersionsDescending(versions []string) []string {
	sorted := append([]string(nil), versions...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if compareVersions(sorted[j], sorted[i]) > 0 {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

func compareVersions(a string, b string) int {
	a = strings.TrimPrefix(a, "v")
	b = strings.TrimPrefix(b, "v")
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var ai, bi int
		if i < len(aParts) {
			fmt.Sscanf(aParts[i], "%d", &ai)
		}
		if i < len(bParts) {
			fmt.Sscanf(bParts[i], "%d", &bi)
		}
		if ai > bi {
			return 1
		}
		if ai < bi {
			return -1
		}
	}
	return 0
}
