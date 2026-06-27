package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVerifyRequiresPlatformCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if Verify(root, "linux") == nil {
		t.Fatal("Verify() succeeded without gradle")
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "gradle"), []byte("ok"), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := Verify(root, "linux"); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
}

func TestVerifyRejectsNonExecutableCommandOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions test")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "gradle"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := Verify(root, "linux"); err == nil {
		t.Fatal("Verify() returned nil for non-executable gradle, want error")
	}
}
