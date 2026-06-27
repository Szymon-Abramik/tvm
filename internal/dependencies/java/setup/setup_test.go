package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVerifyRequiresJavaAndJavac(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	for _, command := range []string{"java", "javac"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q): %v", command, err)
		}
	}
	if err := Verify(root, "linux"); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if err := os.Remove(filepath.Join(bin, "javac")); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := Verify(root, "linux"); err == nil {
		t.Fatal("Verify() succeeded without javac")
	}
}

func TestVerifyRejectsNonExecutableCommandOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions test")
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	for _, command := range []string{"java", "javac"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q): %v", command, err)
		}
	}
	if err := os.Chmod(filepath.Join(bin, "java"), 0o644); err != nil {
		t.Fatalf("Chmod(java): %v", err)
	}
	if err := Verify(root, "linux"); err == nil {
		t.Fatal("Verify() returned nil for non-executable java, want error")
	}
}
