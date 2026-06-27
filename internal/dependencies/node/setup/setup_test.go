package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNodeSetupDoesNotRequireCorepackManagedShims(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	for _, command := range []string{"node", "npm", "npx", "corepack"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q): %v", command, err)
		}
	}
	if err := Verify(root, "linux"); err != nil {
		t.Fatalf("Verify() should not require pnpm/yarn shims: %v", err)
	}
}

func TestEnsurePackageManagerDirsCreatesIsolatedDirs(t *testing.T) {
	root := t.TempDir()

	if err := EnsurePackageManagerDirs(root); err != nil {
		t.Fatalf("EnsurePackageManagerDirs() error = %v", err)
	}

	for _, dir := range []string{
		filepath.Join(root, "corepack"),
		filepath.Join(root, "pnpm-home"),
		filepath.Join(root, "lib", "node_modules"),
	} {
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			t.Fatalf("expected directory %s, err=%v", dir, err)
		}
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
	for _, command := range []string{"node", "npm", "npx"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q): %v", command, err)
		}
	}
	if err := os.Chmod(filepath.Join(bin, "npm"), 0o644); err != nil {
		t.Fatalf("Chmod(npm): %v", err)
	}
	if err := Verify(root, "linux"); err == nil {
		t.Fatal("Verify() returned nil for non-executable npm, want error")
	}
}
