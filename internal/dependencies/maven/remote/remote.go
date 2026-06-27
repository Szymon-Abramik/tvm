package remote

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tvm/internal/dependencies"
)

const MetadataURL = "https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/maven-metadata.xml"

// FetchVersions to domyślna funkcja pobierająca listę wersji Mavena.
var FetchVersions = FetchVersionsFromMetadata

// List filtruje i sortuje listę wersji Mavena według selektora.
// Oznacza wersje pre-release notatką "pre-release".
//
// Parametry:
//   - versions: lista wersji
//   - selector: selektor ("" dla wszystkich, "latest" lub prefiks numeryczny)
//
// Zwraca:
//   - lista RemoteVersion z notatkami
func List(versions []string, selector string) []dependencies.RemoteVersion {
	selector = strings.TrimSpace(selector)
	var remote []dependencies.RemoteVersion
	for _, version := range dependencies.SortVersionsDescending(versions) {
		if selector != "" && selector != "latest" && !dependencies.VersionMatchesPrefix(version, selector) {
			continue
		}
		item := dependencies.RemoteVersion{Version: version}
		if !dependencies.IsStableVersion(version) {
			item.Note = "pre-release"
		}
		remote = append(remote, item)
	}
	return remote
}

// ResolveVersion rozwiązuje żądaną wersję Mavena do konkretnej wersji do pobrania.
// Obsługuje "latest", prefiksy numeryczne i dokładne wersje.
//
// Parametry:
//   - requested: żądana wersja lub alias
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func ResolveVersion(requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || RequestIsPrefix(requested) {
		versions, err := FetchVersions(MetadataURL)
		if err != nil {
			return "", err
		}
		if version, ok := SelectVersion(requested, versions); ok {
			return version, nil
		}
		return "", fmt.Errorf("maven version %q not found in %s", requested, MetadataURL)
	}
	if err := ValidateRequest(requested); err != nil {
		return "", err
	}
	return requested, nil
}

// ValidateRequest waliduje format żądanej wersji Mavena.
// Dozwolone: "latest", prefiks numeryczny (np. "3", "3.9") lub dokładna wersja.
//
// Parametry:
//   - requested: żądana wersja do walidacji
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func ValidateRequest(requested string) error {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || RequestIsPrefix(requested) || RequestIsExactVersion(requested) {
		return nil
	}
	return fmt.Errorf("unsupported maven selector %q: use latest, a numeric prefix like 3 or 3.9, or an exact version", requested)
}

// ResolveInstalledVersion dopasowuje żądaną wersję do listy już zainstalowanych wersji Mavena.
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
	if requested == "" || requested == "latest" || RequestIsPrefix(requested) {
		return SelectVersion(requested, installedVersions)
	}
	for _, version := range installedVersions {
		if version == requested {
			return version, true
		}
	}
	return "", false
}

// RemoteVersions pobiera zdalną listę wersji Mavena i filtruje według selektora.
//
// Parametry:
//   - selector: selektor wersji
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać metadanych
func RemoteVersions(selector string) ([]dependencies.RemoteVersion, error) {
	if err := ValidateRequest(selector); err != nil {
		return nil, err
	}
	versions, err := FetchVersions(MetadataURL)
	if err != nil {
		return nil, err
	}
	return List(versions, selector), nil
}

// RequestIsPrefix sprawdza, czy żądana wersja jest numerycznym prefiksem (mniej niż 2 kropki po odcięciu "v").
//
// Parametry:
//   - requested: żądana wersja
//
// Zwraca:
//   - true gdy to prefiks numeryczny
func RequestIsPrefix(requested string) bool {
	if !dependencies.IsNumericVersionPrefix(requested) {
		return false
	}
	return strings.Count(strings.TrimPrefix(requested, "v"), ".") < 2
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

// SelectVersion wybiera najnowszą stabilną wersję pasującą do żądania.
// Najpierw szuka wśród stabilnych wersji, potem we wszystkich.
//
// Parametry:
//   - requested: żądana wersja lub alias
//   - versions: lista dostępnych wersji
//
// Zwraca:
//   - wybrana wersja
//   - true jeśli znaleziono
func SelectVersion(requested string, versions []string) (string, bool) {
	for _, version := range dependencies.SortVersionsDescending(versions) {
		if !dependencies.IsStableVersion(version) {
			continue
		}
		if requested == "" || requested == "latest" || dependencies.VersionMatchesPrefix(version, requested) {
			return version, true
		}
	}
	for _, version := range dependencies.SortVersionsDescending(versions) {
		if requested == "" || requested == "latest" || dependencies.VersionMatchesPrefix(version, requested) {
			return version, true
		}
	}
	return "", false
}

type metadata struct {
	Versioning struct {
		Versions []string `xml:"versions>version"`
	} `xml:"versioning"`
}

// FetchVersionsFromMetadata pobiera listę wersji Mavena z repozytorium Maven Central.
//
// Parametry:
//   - url: URL do pliku maven-metadata.xml
//
// Zwraca:
//   - lista wersji
//   - błąd gdy pobieranie lub parsowanie XML się nie powiodło
func FetchVersionsFromMetadata(url string) ([]string, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("download %s: unexpected status %s", url, res.Status)
	}
	var metadata metadata
	if err := xml.NewDecoder(res.Body).Decode(&metadata); err != nil {
		return nil, err
	}
	if len(metadata.Versioning.Versions) == 0 {
		return nil, fmt.Errorf("download %s: no Maven versions in metadata", url)
	}
	return metadata.Versioning.Versions, nil
}
