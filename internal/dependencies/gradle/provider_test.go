package gradle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
	gradledownload "tvm/internal/dependencies/gradle/download"
	gradleremote "tvm/internal/dependencies/gradle/remote"
	gradlesetup "tvm/internal/dependencies/gradle/setup"
)

func TestGradleProviderEnvAndPlan(t *testing.T) {
	installDir := filepath.Join("store", "installs", "gradle", "8.8")
	env := Provider{}.Env(installDir)
	if env["GRADLE_HOME"] != installDir {
		t.Fatalf("GRADLE_HOME = %q, want %q", env["GRADLE_HOME"], installDir)
	}
	if env["GRADLE_USER_HOME"] != filepath.Join(installDir, "user-home") {
		t.Fatalf("GRADLE_USER_HOME = %q, want install-local user home", env["GRADLE_USER_HOME"])
	}

	plan := strings.Join(Provider{}.Plan(dependencies.InstallContext{
		ToolName:   "gradle",
		Version:    "8.8",
		InstallDir: installDir,
		CacheDir:   "cache",
	}), "\n")
	if !strings.Contains(plan, "gradle-8.8-bin.zip") {
		t.Fatalf("plan = %q, want Gradle source", plan)
	}
	if !strings.Contains(plan, ".sha256") {
		t.Fatalf("plan = %q, want sha256 checksum", plan)
	}
}

func TestGradleDownloadSpec(t *testing.T) {
	spec := gradledownload.Spec("8.8")
	if spec.ArchiveURL != "https://services.gradle.org/distributions/gradle-8.8-bin.zip" {
		t.Fatalf("ArchiveURL = %q, want Gradle distribution URL", spec.ArchiveURL)
	}
	if spec.ArchiveType != "zip" {
		t.Fatalf("ArchiveType = %q, want zip", spec.ArchiveType)
	}
	if !spec.StripTopLevel {
		t.Fatal("StripTopLevel = false, want true")
	}
}

func TestResolveGradleVersionUsesOfficialVersionServiceSelectors(t *testing.T) {
	restore := stubGradleVersions([]gradleremote.Release{
		{Version: "9.6.0", Current: true, Final: true},
		{Version: "9.7.0-rc-1", Final: false},
		{Version: "8.14.5", Final: true},
		{Version: "8.8", Final: true},
	})
	defer restore()

	tests := map[string]string{
		"latest": "9.6.0",
		"8":      "8.14.5",
	}
	for request, want := range tests {
		version, err := gradleremote.ResolveVersion(request)
		if err != nil {
			t.Fatalf("resolveGradleVersion(%q) returned error: %v", request, err)
		}
		if version != want {
			t.Fatalf("resolveGradleVersion(%q) = %q, want %q", request, version, want)
		}
	}
}

func TestResolveGradleVersionKeepsDottedVersionExact(t *testing.T) {
	restore := stubGradleVersions(nil)
	defer restore()

	version, err := gradleremote.ResolveVersion("8.8")
	if err != nil {
		t.Fatalf("resolveGradleVersion() returned error: %v", err)
	}
	if version != "8.8" {
		t.Fatalf("version = %q, want 8.8", version)
	}
}

func TestResolveInstalledGradleVersionUsesLocalMajorSelector(t *testing.T) {
	installed := []string{"8.8", "8.14.5", "9.6.0"}
	version, ok := gradleremote.ResolveInstalledVersion("8", installed)
	if !ok || version != "8.14.5" {
		t.Fatalf("resolveInstalledGradleVersion(8) = %q, %v; want 8.14.5, true", version, ok)
	}
}

func TestRemoteGradleVersionsFiltersFinalNonBrokenVersions(t *testing.T) {
	restore := stubGradleVersions([]gradleremote.Release{
		{Version: "9.6.0", Current: true, Final: true},
		{Version: "9.7.0-rc-1", Final: false},
		{Version: "8.14.5", Final: true},
		{Version: "8.8", Final: true},
		{Version: "8.7", Final: true, Broken: true},
	})
	defer restore()

	versions, err := Provider{}.RemoteVersions(dependencies.InstallContext{}, "8")
	if err != nil {
		t.Fatalf("RemoteVersions() returned error: %v", err)
	}
	if len(versions) != 2 || versions[0].Version != "8.14.5" || versions[1].Version != "8.8" {
		t.Fatalf("RemoteVersions() = %#v, want final non-broken Gradle 8 versions", versions)
	}
}

func TestVerifyGradleToolchainRequiresGradle(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(bin, "gradle"), []byte("ok"), 0o755); err != nil {
		t.Fatalf("WriteFile(gradle) returned error: %v", err)
	}
	if err := gradlesetup.Verify(root, "linux"); err != nil {
		t.Fatalf("verifyGradleToolchain() returned error: %v", err)
	}
	if err := os.Remove(filepath.Join(bin, "gradle")); err != nil {
		t.Fatalf("Remove() returned error: %v", err)
	}
	if err := gradlesetup.Verify(root, "linux"); err == nil {
		t.Fatal("verifyGradleToolchain() returned nil, want missing gradle error")
	}
}

func stubGradleVersions(releases []gradleremote.Release) func() {
	previous := gradleremote.FetchVersions
	gradleremote.FetchVersions = func(string) ([]gradleremote.Release, error) {
		return releases, nil
	}
	return func() { gradleremote.FetchVersions = previous }
}
