package remote

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tvm/internal/dependencies"
)

const LatestAssetsAPI = "https://api.adoptium.net/v3/assets/latest/%s/hotspot"
const VersionAssetsAPI = "https://api.adoptium.net/v3/assets/version/%s"
const FeatureReleasesAPI = "https://api.adoptium.net/v3/assets/feature_releases/%s/ga"
const AvailableReleasesAPI = "https://api.adoptium.net/v3/info/available_releases"

// FetchRelease to domyślna funkcja pobierająca wydanie Javy z API Adoptium.
var FetchRelease = FetchReleaseFromAPI

// FetchAvailableReleases to domyślna funkcja pobierająca dostępne wydania Javy.
var FetchAvailableReleases = FetchAvailableReleasesFromAPI

// AvailableReleases przechowuje informacje o dostępnych wydaniach Javy z API Adoptium.
type AvailableReleases struct {
	// Available to lista wszystkich dostępnych wersji głównych.
	Available []int
	// AvailableLTS to lista dostępnych wersji LTS.
	AvailableLTS []int
	// MostRecentFeature to najnowsza wersja feature.
	MostRecentFeature int
	// MostRecentLTS to najnowsza wersja LTS.
	MostRecentLTS int
}

// Release reprezentuje wydanie Javy z API Adoptium.
type Release struct {
	// Binary to pojedynczy binarny zasób wydania.
	Binary Binary `json:"binary"`
	// Binaries to lista binarnych zasobów wydania.
	Binaries []Binary `json:"binaries"`
	// Version to dane wersji wydania.
	Version VersionData `json:"version"`
	// VersionData to alternatywne dane wersji wydania.
	VersionData VersionData `json:"version_data"`
}

// Binary reprezentuje binarny zasób wydania Javy.
type Binary struct {
	// Package to pakiet dystrybucyjny.
	Package Package `json:"package"`
}

// Package reprezentuje pakiet dystrybucyjny wydania Javy.
type Package struct {
	// Link to URL do pobrania pakietu.
	Link string `json:"link"`
	// Checksum to suma kontrolna pakietu.
	Checksum string `json:"checksum"`
	// ChecksumLink to URL do pliku z sumą kontrolną.
	ChecksumLink string `json:"checksum_link"`
}

// VersionData przechowuje dane wersji wydania Javy.
type VersionData struct {
	// OpenJDKVersion to wersja OpenJDK.
	OpenJDKVersion string `json:"openjdk_version"`
	// Semver to wersja semantyczna.
	Semver string `json:"semver"`
}

// APIAvailableReleases przechowuje odpowiedź API Adoptium z listą dostępnych wydań.
type APIAvailableReleases struct {
	// AvailableReleases to lista wszystkich dostępnych wersji.
	AvailableReleases []int `json:"available_releases"`
	// MostRecentFeatureRelease to najnowsze wydanie feature.
	MostRecentFeatureRelease int `json:"most_recent_feature_release"`
	// MostRecentLTS to najnowsze wydanie LTS.
	MostRecentLTS int `json:"most_recent_lts"`
	// AvailableLTSReleases to lista dostępnych wydań LTS.
	AvailableLTSReleases []int `json:"available_lts_releases"`
}

// Request przechowuje parametry zapytania do API Adoptium.
type Request struct {
	// URL to URL zapytania.
	URL string
	// Query to parametry zapytania.
	Query url.Values
	// VersionPrefix to prefiks wersji do filtrowania.
	VersionPrefix string
}

// List filtruje i sortuje listę dostępnych wersji Javy według selektora.
// Oznacza notatkami "latest", "lts" odpowiednie wersje.
//
// Parametry:
//   - releases: dostępne wydania
//   - selector: selektor ("", "latest", "lts" lub konkretna wersja)
//
// Zwraca:
//   - lista RemoteVersion z notatkami
func List(releases AvailableReleases, selector string) []dependencies.RemoteVersion {
	versions := append([]int(nil), releases.Available...)
	if len(versions) == 0 {
		versions = append(versions, releases.AvailableLTS...)
	}
	sortIntsDescending(versions)
	lts := map[int]bool{}
	for _, version := range releases.AvailableLTS {
		lts[version] = true
	}
	var remote []dependencies.RemoteVersion
	for _, version := range versions {
		versionText := fmt.Sprint(version)
		if selector != "" && selector != "latest" && selector != "lts" && selector != versionText {
			continue
		}
		if selector == "lts" && !lts[version] {
			continue
		}
		item := dependencies.RemoteVersion{Version: versionText}
		switch {
		case version == releases.MostRecentFeature:
			item.Note = "latest"
		case version == releases.MostRecentLTS:
			item.Note = "lts"
		case lts[version]:
			item.Note = "lts"
		}
		remote = append(remote, item)
	}
	return remote
}

// ResolveVersion rozwiązuje żądaną wersję Javy do konkretnej wersji do pobrania.
// Obsługuje "latest", "lts", feature version (np. "21") i dokładne wersje.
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
	requested = strings.TrimSpace(requested)
	if err := ValidateRequest(requested); err != nil {
		return "", err
	}
	if requested == "latest" || requested == "lts" {
		releases, err := FetchAvailableReleases(AvailableReleasesAPI)
		if err != nil {
			return "", err
		}
		if requested == "lts" {
			requested = fmt.Sprint(releases.MostRecentLTS)
		} else {
			requested = fmt.Sprint(releases.MostRecentFeatureRelease)
		}
	}
	if !FeatureVersion(requested) {
		return requested, nil
	}
	release, err := FetchRelease(requested, osName, arch)
	if err != nil {
		return "", err
	}
	if version := CanonicalVersion(release); version != "" {
		if FeatureVersion(version) {
			return "", fmt.Errorf("temurin JDK %s resolved to non-concrete version %q", requested, version)
		}
		return version, nil
	}
	return "", fmt.Errorf("temurin JDK %s release metadata does not contain a concrete version", requested)
}

func ValidateRequest(requested string) error {
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "latest" || requested == "lts" || FeatureVersion(requested) || dependencies.IsPlainExactVersion(requested) {
		return nil
	}
	return fmt.Errorf("unsupported java selector %q: use latest, lts, a feature version like 21, or an exact version like 21.0.11+9", requested)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Javy do listy już zainstalowanych wersji.
// Obsługuje "latest", "lts", feature version i dokładne wersje.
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
	if requested == "" || requested == "latest" {
		return selectInstalledVersion(installedVersions, func(string) bool { return true })
	}
	if requested == "lts" {
		return selectInstalledVersion(installedVersions, installedVersionIsKnownLTS)
	}
	if FeatureVersion(requested) {
		return selectInstalledVersion(installedVersions, func(version string) bool {
			return dependencies.MajorVersion(version) == requested
		})
	}
	for _, version := range installedVersions {
		if version == requested {
			return version, true
		}
	}
	return "", false
}

// RemoteVersions pobiera zdalną listę wersji Javy z API Adoptium i filtruje według selektora.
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
	releases, err := FetchAvailableReleases(AvailableReleasesAPI)
	if err != nil {
		return nil, err
	}
	return List(AvailableReleases{
		Available:         releases.AvailableReleases,
		AvailableLTS:      releases.AvailableLTSReleases,
		MostRecentFeature: releases.MostRecentFeatureRelease,
		MostRecentLTS:     releases.MostRecentLTS,
	}, strings.TrimSpace(selector)), nil
}

// FetchReleaseFromAPI pobiera wydanie Javy z API Adoptium.
//
// Parametry:
//   - version: wersja Javy
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - Release
//   - błąd gdy wydanie nie zostało znalezione
func FetchReleaseFromAPI(version string, osName string, arch string) (Release, error) {
	request, err := ReleaseRequest(version, osName, arch)
	if err != nil {
		return Release{}, err
	}

	client := http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(request.URL + "?" + request.Query.Encode())
	if err != nil {
		return Release{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Release{}, fmt.Errorf("download %s: unexpected status %s", request.URL, res.Status)
	}
	var releases []Release
	if err := json.NewDecoder(res.Body).Decode(&releases); err != nil {
		return Release{}, err
	}
	for _, release := range releases {
		if request.VersionPrefix != "" && !ReleaseMatchesVersion(release, request.VersionPrefix) {
			continue
		}
		pkg := ReleasePackage(release)
		if pkg.Link != "" && (pkg.Checksum != "" || pkg.ChecksumLink != "") {
			return release, nil
		}
	}
	return Release{}, fmt.Errorf("temurin JDK %s for %s/%s not found", version, osName, arch)
}

// FetchAvailableReleasesFromAPI pobiera listę dostępnych wydań Javy z API Adoptium.
//
// Parametry:
//   - url: URL API
//
// Zwraca:
//   - APIAvailableReleases
//   - błąd gdy pobieranie się nie powiodło
func FetchAvailableReleasesFromAPI(url string) (APIAvailableReleases, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return APIAvailableReleases{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return APIAvailableReleases{}, fmt.Errorf("download %s: unexpected status %s", url, res.Status)
	}
	var releases APIAvailableReleases
	if err := json.NewDecoder(res.Body).Decode(&releases); err != nil {
		return APIAvailableReleases{}, err
	}
	if releases.MostRecentFeatureRelease == 0 {
		return APIAvailableReleases{}, fmt.Errorf("download %s: no Java feature releases in metadata", url)
	}
	return releases, nil
}

// ReleaseRequest tworzy zapytanie do API Adoptium dla podanej wersji, OS i architektury.
//
// Parametry:
//   - version: wersja Javy
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - Request
//   - błąd gdy wersja zawiera niedozwolony sufiks
func ReleaseRequest(version string, osName string, arch string) (Request, error) {
	version = strings.TrimSpace(version)
	if strings.Contains(version, "-") {
		return Request{}, fmt.Errorf("unsupported Java version %q: tvm installs Temurin only, use version without distribution suffix", version)
	}
	query := url.Values{}
	query.Set("architecture", Arch(arch))
	query.Set("image_type", "jdk")
	query.Set("os", OS(osName))
	query.Set("vendor", "eclipse")
	if FeatureVersion(version) {
		return Request{URL: fmt.Sprintf(LatestAssetsAPI, url.PathEscape(version)), Query: query}, nil
	}
	query.Set("jvm_impl", "hotspot")
	if !strings.Contains(version, "+") {
		query.Set("page_size", "50")
		return Request{
			URL:           fmt.Sprintf(FeatureReleasesAPI, url.PathEscape(Major(version))),
			Query:         query,
			VersionPrefix: version,
		}, nil
	}
	return Request{URL: fmt.Sprintf(VersionAssetsAPI, url.PathEscape(version)), Query: query}, nil
}

// PlanSource zwraca URL źródła do wyświetlenia w planie instalacji.
//
// Parametry:
//   - version: wersja Javy
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//
// Zwraca:
//   - URL źródła
func PlanSource(version string, osName string, arch string) string {
	request, err := ReleaseRequest(version, osName, arch)
	if err != nil {
		return err.Error()
	}
	return request.URL + "?" + request.Query.Encode()
}

// ReleasePackage zwraca pierwszy dostępny pakiet z wydania Javy.
//
// Parametry:
//   - release: wydanie Javy
//
// Zwraca:
//   - Package
func ReleasePackage(release Release) Package {
	if release.Binary.Package.Link != "" {
		return release.Binary.Package
	}
	for _, binary := range release.Binaries {
		if binary.Package.Link != "" {
			return binary.Package
		}
	}
	return Package{}
}

// FeatureVersion sprawdza, czy wersja składa się wyłącznie z cyfr (jest feature version, np. "21").
//
// Parametry:
//   - version: wersja do sprawdzenia
//
// Zwraca:
//   - true gdy wersja jest numeryczna
func FeatureVersion(version string) bool {
	version = strings.TrimSpace(version)
	if version == "" {
		return false
	}
	for _, r := range version {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// CanonicalVersion wyodrębnia kanoniczną wersję z wydania Javy (np. "17.0.12+7").
//
// Parametry:
//   - release: wydanie Javy
//
// Zwraca:
//   - kanoniczna wersja lub pusty łańcuch
func CanonicalVersion(release Release) string {
	for _, candidate := range []string{
		release.Version.Semver,
		release.Version.OpenJDKVersion,
		release.VersionData.Semver,
		release.VersionData.OpenJDKVersion,
	} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if i := strings.Index(candidate, "-"); i >= 0 {
			candidate = candidate[:i]
		}
		base, build, hasBuild := strings.Cut(candidate, "+")
		if base == "" {
			continue
		}
		if hasBuild && FeatureVersion(base) && build != "" {
			return base + "+" + build
		}
		return base
	}
	return ""
}

// ReleaseMatchesVersion sprawdza, czy wydanie pasuje do podanej wersji.
//
// Parametry:
//   - release: wydanie Javy
//   - version: wersja do porównania
//
// Zwraca:
//   - true gdy wydanie pasuje do wersji
func ReleaseMatchesVersion(release Release, version string) bool {
	for _, candidate := range []string{
		release.Version.OpenJDKVersion,
		release.Version.Semver,
		release.VersionData.OpenJDKVersion,
		release.VersionData.Semver,
	} {
		if candidate == version || strings.HasPrefix(candidate, version+"+") {
			return true
		}
	}
	return false
}

// Major zwraca główny numer wersji (przed pierwszym znakiem nie-cyfrowym).
//
// Parametry:
//   - version: wersja
//
// Zwraca:
//   - główny numer wersji
func Major(version string) string {
	for i, r := range version {
		if r < '0' || r > '9' {
			if i > 0 {
				return version[:i]
			}
			return version
		}
	}
	return version
}

// OS mapuje nazwę systemu operacyjnego Go na nazwę używaną przez API Adoptium.
//
// Parametry:
//   - osName: nazwa systemu (np. "darwin")
//
// Zwraca:
//   - nazwa OS dla API (np. "mac")
func OS(osName string) string {
	switch osName {
	case "darwin":
		return "mac"
	default:
		return osName
	}
}

// Arch mapuje nazwę architektury Go na nazwę używaną przez API Adoptium.
//
// Parametry:
//   - arch: architektura (np. "amd64", "arm64")
//
// Zwraca:
//   - nazwa architektury dla API (np. "x64", "aarch64")
func Arch(arch string) string {
	switch arch {
	case "amd64":
		return "x64"
	case "arm64":
		return "aarch64"
	default:
		return arch
	}
}

func sortIntsDescending(values []int) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] > values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func selectInstalledVersion(installedVersions []string, match func(string) bool) (string, bool) {
	for _, version := range dependencies.SortVersionsDescending(installedVersions) {
		if match(version) {
			return version, true
		}
	}
	return "", false
}

func installedVersionIsKnownLTS(version string) bool {
	switch dependencies.MajorVersion(version) {
	case "8", "11", "17", "21", "25":
		return true
	default:
		return false
	}
}
