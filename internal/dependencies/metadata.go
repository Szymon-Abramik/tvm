package dependencies

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// MetadataFileName to nazwa pliku metadanych instalacji (.tvm-install.json).
const MetadataFileName = ".tvm-install.json"

// InstallMetadata przechowuje metadane instalacji narzędzia.
type InstallMetadata struct {
	// ToolName to nazwa narzędzia.
	ToolName string `json:"tool_name"`
	// RequestedVersion to wersja żądana przez użytkownika.
	RequestedVersion string `json:"requested_version"`
	// ResolvedVersion to faktycznie zainstalowana wersja.
	ResolvedVersion string `json:"resolved_version"`
	// InstalledAt to timestamp instalacji.
	InstalledAt time.Time `json:"installed_at"`
	// Channel opisuje kanał selektora użyty przy instalacji, np. "latest", "lts" albo "manual".
	Channel string `json:"channel,omitempty"`
	// RemoteNote przechowuje notatkę z metadanych upstream, np. "lts/iron".
	RemoteNote string `json:"remote_note,omitempty"`
}

func InstalledVersionsFromDirs(root string, toolName string, versionNames []string) ([]InstalledVersion, error) {
	installed := make([]InstalledVersion, 0, len(versionNames))
	for _, version := range versionNames {
		installDir := filepath.Join(root, version)
		metadata, err := ReadInstallMetadata(installDir)
		if err != nil {
			return nil, fmt.Errorf("read install metadata for %s@%s: %w", toolName, version, err)
		}
		if metadata.ToolName != toolName {
			return nil, fmt.Errorf("invalid install metadata for %s@%s: tool_name is %q", toolName, version, metadata.ToolName)
		}
		if metadata.ResolvedVersion != version {
			return nil, fmt.Errorf("invalid install metadata for %s@%s: resolved_version is %q", toolName, version, metadata.ResolvedVersion)
		}
		installed = append(installed, InstalledVersion{
			Version:  version,
			Channel:  metadata.Channel,
			Note:     metadata.RemoteNote,
			Metadata: metadata,
		})
	}
	return installed, nil
}

// WriteInstallMetadata zapisuje metadane instalacji do pliku .tvm-install.json w katalogu instalacji.
//
// Parametry:
//   - installDir: katalog instalacji
//   - metadata: metadane do zapisania
//
// Zwraca:
//   - błąd gdy zapis się nie powiódł
func WriteInstallMetadata(installDir string, metadata InstallMetadata) error {
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return err
	}
	content, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	content = append(content, '\n')
	return os.WriteFile(filepath.Join(installDir, MetadataFileName), content, 0o644)
}

func ReadInstallMetadata(installDir string) (InstallMetadata, error) {
	content, err := os.ReadFile(filepath.Join(installDir, MetadataFileName))
	if err != nil {
		return InstallMetadata{}, err
	}
	var metadata InstallMetadata
	if err := json.Unmarshal(content, &metadata); err != nil {
		return InstallMetadata{}, err
	}
	return metadata, nil
}
