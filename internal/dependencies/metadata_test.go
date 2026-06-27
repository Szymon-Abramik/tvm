package dependencies

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteInstallMetadataCreatesFile(t *testing.T) {
	dir := t.TempDir()
	installDir := filepath.Join(dir, "installs", "node", "20.20.1")
	if err := os.MkdirAll(installDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	meta := InstallMetadata{
		ToolName:         "node",
		RequestedVersion: "20",
		ResolvedVersion:  "20.20.1",
		InstalledAt:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Channel:          "manual",
		RemoteNote:       "lts/iron",
	}
	if err := WriteInstallMetadata(installDir, meta); err != nil {
		t.Fatalf("WriteInstallMetadata() error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(installDir, MetadataFileName))
	if err != nil {
		t.Fatalf("ReadFile(metadata) error = %v", err)
	}
	if !strings.Contains(string(data), `"tool_name": "node"`) || !strings.Contains(string(data), `"requested_version": "20"`) {
		t.Fatalf("metadata content = %q, want tool_name and requested_version", string(data))
	}
	got, err := ReadInstallMetadata(installDir)
	if err != nil {
		t.Fatalf("ReadInstallMetadata() error = %v", err)
	}
	if got.Channel != "manual" || got.RemoteNote != "lts/iron" {
		t.Fatalf("metadata = %#v, want channel and remote note", got)
	}
}

func TestInstalledVersionsFromDirsReadsMetadata(t *testing.T) {
	root := t.TempDir()
	versionDir := filepath.Join(root, "20.20.1")
	meta := InstallMetadata{
		ToolName:        "node",
		ResolvedVersion: "20.20.1",
		Channel:         "lts",
		RemoteNote:      "lts/iron",
	}
	if err := WriteInstallMetadata(versionDir, meta); err != nil {
		t.Fatalf("WriteInstallMetadata() error = %v", err)
	}
	got, err := InstalledVersionsFromDirs(root, "node", []string{"20.20.1"})
	if err != nil {
		t.Fatalf("InstalledVersionsFromDirs() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("InstalledVersionsFromDirs() len = %d, want 1", len(got))
	}
	if got[0].Version != "20.20.1" || got[0].Channel != "lts" || got[0].Note != "lts/iron" {
		t.Fatalf("first installed version = %#v, want metadata", got[0])
	}
}

func TestInstalledVersionsFromDirsRejectsMissingMetadata(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "23.5.0"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	_, err := InstalledVersionsFromDirs(root, "node", []string{"23.5.0"})
	if err == nil || !strings.Contains(err.Error(), "read install metadata") {
		t.Fatalf("InstalledVersionsFromDirs() error = %v, want read metadata error", err)
	}
}

func TestInstalledVersionsFromDirsRejectsMismatchedMetadata(t *testing.T) {
	root := t.TempDir()
	versionDir := filepath.Join(root, "20.20.1")
	if err := WriteInstallMetadata(versionDir, InstallMetadata{
		ToolName:        "java",
		ResolvedVersion: "20.20.1",
	}); err != nil {
		t.Fatalf("WriteInstallMetadata() error = %v", err)
	}
	_, err := InstalledVersionsFromDirs(root, "node", []string{"20.20.1"})
	if err == nil || !strings.Contains(err.Error(), "tool_name") {
		t.Fatalf("InstalledVersionsFromDirs() error = %v, want tool_name mismatch", err)
	}
}
