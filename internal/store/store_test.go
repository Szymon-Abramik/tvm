package store

import (
	"path/filepath"
	"testing"
)

func TestEffectiveStoreUsesStoreDirSetting(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	defaultStore := New(home, "")

	got := EffectiveStore(home, defaultStore, ".tvm-store", project)
	want := filepath.Join(project, ".tvm-store")
	if got.Root != want {
		t.Fatalf("EffectiveStore().Root = %q, want %q", got.Root, want)
	}
}

func TestNewUsesDefaultRoot(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	got := New(home, "")
	want := filepath.Join(home, ".tvm")
	if got.Root != want {
		t.Fatalf("Root = %q, want %q", got.Root, want)
	}
}

func TestNewUsesExplicitRoot(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	root := filepath.Join(t.TempDir(), "store")
	got := New(home, root)
	if got.Root != root {
		t.Fatalf("Root = %q, want explicit root %q", got.Root, root)
	}
}

func TestStorePaths(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	root := filepath.Join(t.TempDir(), "store")
	st := New(t.TempDir(), root)
	if st.InstallsDir() != filepath.Join(root, "installs") {
		t.Fatalf("InstallsDir() = %q", st.InstallsDir())
	}
	if st.CacheDir() != filepath.Join(root, "cache") {
		t.Fatalf("CacheDir() = %q", st.CacheDir())
	}
	if st.PlansDir() != filepath.Join(root, "cache", "plans") {
		t.Fatalf("PlansDir() = %q", st.PlansDir())
	}
	if st.InstallDir("java", "21") != filepath.Join(root, "installs", "java", "21") {
		t.Fatalf("InstallDir() = %q", st.InstallDir("java", "21"))
	}
}

func TestEnsureBaseDirs(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	st := New(t.TempDir(), filepath.Join(t.TempDir(), "store"))
	if err := st.EnsureBaseDirs(); err != nil {
		t.Fatalf("EnsureBaseDirs() returned error: %v", err)
	}
	for _, path := range []string{st.InstallsDir(), st.CacheDir(), st.PlansDir()} {
		if !dirExists(path) {
			t.Fatalf("%q was not created", path)
		}
	}
}
