package remote

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tvm/internal/dependencies"
)

const VersionsURL = "https://services.gradle.org/versions/all"

// FetchVersions to domyślna funkcja pobierająca listę wersji Gradle.
var FetchVersions = FetchVersionsFromService

// Release reprezentuje wydanie Gradle z API services.gradle.org.
// Release reprezentuje wydanie Gradle z API services.gradle.org.
type Release struct {
	// Version to numer wersji.
	Version string `json:"version"`
	// Current oznacza, czy to aktualne (bieżące) wydanie.
	Current bool `json:"current"`
	// Final oznacza, czy to wydanie finalne (nie nightly/rc).
	Final bool `json:"final"`
	// Broken oznacza, czy wydanie jest uszkodzone.
	Broken bool `json:"broken"`
}

// List filtruje i sortuje listę wydań Gradle według selektora.
// Pomija wydania uszkodzone i niefinalne. Oznacza bieżące wydanie notatką "current".
//
// Parametry:
//   - releases: lista wydań Gradle
//   - selector: selektor ("", "latest" lub prefiks wersji)
//
// Zwraca:
//   - lista RemoteVersion z notatkami
func List(releases []Release, selector string) []dependencies.RemoteVersion {
	var versions []string
	notes := map[string]string{}
	for _, release := range releases {
		if release.Broken || !release.Final {
			continue
		}
		if selector != "" && selector != "latest" && !dependencies.VersionMatchesPrefix(release.Version, selector) {
			continue
		}
		versions = append(versions, release.Version)
		if release.Current {
			notes[release.Version] = "current"
		}
	}
	versions = dependencies.SortVersionsDescending(versions)
	remote := make([]dependencies.RemoteVersion, 0, len(versions))
	for _, version := range versions {
		remote = append(remote, dependencies.RemoteVersion{Version: version, Note: notes[version]})
	}
	return remote
}

// ResolveVersion rozwiązuje żądaną wersję Gradle do konkretnej wersji do pobrania.
// Obsługuje "latest", major version (np. "8") i dokładne wersje.
//
// Parametry:
//   - requested: żądana wersja lub alias
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func ResolveVersion(requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || RequestIsMajor(requested) {
		releases, err := FetchVersions(VersionsURL)
		if err != nil {
			return "", err
		}
		if version, ok := SelectVersion(requested, releases); ok {
			return version, nil
		}
		return "", fmt.Errorf("gradle version %q not found in %s", requested, VersionsURL)
	}
	if err := ValidateRequest(requested); err != nil {
		return "", err
	}
	return requested, nil
}

// ValidateRequest waliduje format żądanej wersji Gradle.
// Dozwolone: "latest", major version (np. "8") lub dokładna wersja.
//
// Parametry:
//   - requested: żądana wersja do walidacji
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func ValidateRequest(requested string) error {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || RequestIsMajor(requested) || RequestIsExactVersion(requested) {
		return nil
	}
	return fmt.Errorf("unsupported gradle selector %q: use latest, a numeric major like 8, or an exact version", requested)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Gradle do listy już zainstalowanych wersji.
//
// Parametry:
//   - requested: żądana wersja lub alias
//   - installedVersions: lista zainstalowanych wersji
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func ResolveInstalledVersion(requested string, installedVersions []string) (string, bool) {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || RequestIsMajor(requested) {
		releases := make([]Release, 0, len(installedVersions))
		for _, version := range installedVersions {
			releases = append(releases, Release{Version: version, Final: true})
		}
		return SelectVersion(requested, releases)
	}
	for _, version := range installedVersions {
		if version == requested {
			return version, true
		}
	}
	return "", false
}

// RemoteVersions pobiera zdalną listę wersji Gradle z services.gradle.org.
//
// Parametry:
//   - selector: selektor wersji
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać danych
func RemoteVersions(selector string) ([]dependencies.RemoteVersion, error) {
	if err := ValidateRequest(selector); err != nil {
		return nil, err
	}
	releases, err := FetchVersions(VersionsURL)
	if err != nil {
		return nil, err
	}
	return List(releases, strings.TrimSpace(selector)), nil
}

// SelectVersion wybiera najnowszą wersję Gradle pasującą do żądania.
// Dla "latest" zwraca bieżące wydanie; w przeciwnym razie najnowszą pasującą wersję.
//
// Parametry:
//   - requested: żądana wersja lub alias
//   - releases: lista wydań Gradle
//
// Zwraca:
//   - wybrana wersja
//   - true jeśli znaleziono
func SelectVersion(requested string, releases []Release) (string, bool) {
	if requested == "" || requested == "latest" {
		for _, release := range releases {
			if release.Current && release.Final && !release.Broken {
				return release.Version, true
			}
		}
	}
	var versions []string
	for _, release := range releases {
		if release.Broken || !release.Final {
			continue
		}
		if requested == "" || requested == "latest" || dependencies.VersionMatchesPrefix(release.Version, requested) {
			versions = append(versions, release.Version)
		}
	}
	if len(versions) == 0 {
		return "", false
	}
	return dependencies.SortVersionsDescending(versions)[0], true
}

// RequestIsMajor sprawdza, czy żądana wersja jest głównym numerem (np. "8").
//
// Parametry:
//   - requested: żądana wersja
//
// Zwraca:
//   - true gdy to główny numer wersji
func RequestIsMajor(requested string) bool {
	return dependencies.IsNumericVersionPrefix(requested) && !strings.Contains(strings.TrimPrefix(requested, "v"), ".")
}

// RequestIsExactVersion sprawdza, czy żądana wersja zaczyna się od cyfry (może być dokładną wersją).
//
// Parametry:
//   - requested: żądana wersja
//
// Zwraca:
//   - true gdy to prawdopodobnie dokładna wersja
func RequestIsExactVersion(requested string) bool {
	return dependencies.IsPlainExactVersion(strings.TrimSpace(requested))
}

// FetchVersionsFromService pobiera listę wydań Gradle z API services.gradle.org.
//
// Parametry:
//   - url: URL API
//
// Zwraca:
//   - lista wydań
//   - błąd gdy pobieranie lub parsowanie JSON się nie powiodło
func FetchVersionsFromService(url string) ([]Release, error) {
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
	if len(releases) == 0 {
		return nil, fmt.Errorf("download %s: no Gradle versions in metadata", url)
	}
	return releases, nil
}
