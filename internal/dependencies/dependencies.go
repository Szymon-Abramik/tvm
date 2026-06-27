package dependencies

import "io"

// Provider opisuje interfejs dostawcy dla rodziny narzędzi, np. node lub java.
// Każdy dostawca musi implementować metody Name, BinDirs, Env, Install oraz Plan.
type Provider interface {
	Name() string
	BinDirs(installDir string) []string
	Env(installDir string) map[string]string
	Install(ctx InstallContext) error
	Plan(ctx InstallContext) []string
}

// VersionResolver to interfejs dostawcy umożliwiający rozwiązywanie żądanej wersji do konkretnej wersji do pobrania.
type VersionResolver interface {
	ResolveVersion(ctx InstallContext) (string, error)
}

// InstalledVersionResolver to interfejs dostawcy umożliwiający dopasowanie żądanej wersji do już zainstalowanej.
type InstalledVersionResolver interface {
	ResolveInstalledVersion(requestedVersion string, installedVersions []string) (string, bool)
}

// InstalledVersion przechowuje zainstalowaną wersję razem z metadanymi instalacji.
type InstalledVersion struct {
	Version  string
	Channel  string
	Note     string
	Metadata InstallMetadata
}

// InstalledVersionMetadataResolver umożliwia providerowi dopasowanie zainstalowanej wersji z użyciem metadanych.
type InstalledVersionMetadataResolver interface {
	ResolveInstalledVersionWithMetadata(requestedVersion string, installed []InstalledVersion) (string, bool)
}

// VersionRequestValidator to interfejs dostawcy umożliwiający walidację formatu żądanej wersji.
type VersionRequestValidator interface {
	ValidateVersionRequest(requestedVersion string) error
}

// RemoteVersionLister to interfejs dostawcy umożliwiający pobranie listy dostępnych zdalnie wersji.
type RemoteVersionLister interface {
	RemoteVersions(ctx InstallContext, selector string) ([]RemoteVersion, error)
}

// InstallMetadataProvider pozwala providerowi uzupełnić metadane instalacji po rozwiązaniu wersji.
type InstallMetadataProvider interface {
	InstallMetadata(ctx InstallContext, requestedVersion string) (InstallMetadata, error)
}

// EnvWarningProvider to interfejs dostawcy umożliwiający generowanie ostrzeżeń dotyczących środowiska wykonawczego.
type EnvWarningProvider interface {
	EnvWarnings(home, projectDir, storeRoot, installDir string) []string
}

type RemoteVersion struct {
	// Version to numer wersji.
	Version string
	// Note to opcjonalna notatka (np. "lts/iron", "current", "pre-release").
	Note string
}

type WeakChecksumPrompt struct {
	// ToolName to nazwa narzędzia.
	ToolName string
	// Version to wersja narzędzia.
	Version string
	// ArchiveURL to URL archiwum do pobrania.
	ArchiveURL string
	// StrongChecksumURL to URL silniejszej sumy kontrolnej (np. sha256, sha512).
	StrongChecksumURL string
	// StrongChecksumType to typ silniejszej sumy kontrolnej.
	StrongChecksumType string
	// WeakChecksumURL to URL słabszej sumy kontrolnej (fallback, np. sha1).
	WeakChecksumURL string
	// WeakChecksumType to typ słabszej sumy kontrolnej.
	WeakChecksumType string
}

type InstallContext struct {
	// ToolName to nazwa narzędzia do zainstalowania.
	ToolName string
	// Version to żądana wersja (może być aliasem).
	Version string
	// InstallDir to docelowy katalog instalacji.
	InstallDir string
	// CacheDir to katalog cache do przechowywania pobranych archiwów.
	CacheDir string
	// OS to system operacyjny (np. "linux", "darwin", "windows").
	OS string
	// Arch to architektura procesora (np. "amd64", "arm64").
	Arch string
	// Progress to strumień wyjściowy do wyświetlania postępu pobierania.
	Progress io.Writer
	// ConfirmWeakChecksum to funkcja wywołana, gdy silniejsza suma kontrolna jest niedostępna; prosi użytkownika o zgodę na słabszą.
	ConfirmWeakChecksum func(WeakChecksumPrompt) bool
}
