package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInstallRequiresPlatformCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if Install(root, "linux") == nil {
		t.Fatal("Install() succeeded without mvn")
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "mvn"), []byte("ok"), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := Install(root, "linux"); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
}

func TestInstallRejectsNonExecutableCommandOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions test")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "mvn"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := Install(root, "linux"); err == nil {
		t.Fatal("Install() returned nil for non-executable mvn, want error")
	}
}
