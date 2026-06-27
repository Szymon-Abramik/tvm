package maven

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
	mavendownload "tvm/internal/dependencies/maven/download"
	mavenremote "tvm/internal/dependencies/maven/remote"
	mavensetup "tvm/internal/dependencies/maven/setup"
)

func TestMavenProviderEnvAndPlan(t *testing.T) {
	installDir := filepath.Join("store", "installs", "maven", "3.9.6")
	env := Provider{}.Env(installDir)
	if env["MAVEN_HOME"] != installDir {
		t.Fatalf("MAVEN_HOME = %q, want %q", env["MAVEN_HOME"], installDir)
	}

	plan := strings.Join(Provider{}.Plan(dependencies.InstallContext{
		ToolName:   "maven",
		Version:    "3.9.6",
		InstallDir: installDir,
		CacheDir:   "cache",
		OS:         "linux",
	}), "\n")
	if !strings.Contains(plan, "apache-maven-3.9.6-bin.zip") {
		t.Fatalf("plan = %q, want Maven source", plan)
	}
	if !strings.Contains(plan, ".sha512") {
		t.Fatalf("plan = %q, want sha512 checksum", plan)
	}
}

func TestMavenDownloadSpecUsesMavenCentralZipLikeSDKMAN(t *testing.T) {
	spec := mavendownload.Spec(dependencies.InstallContext{
		ToolName: "maven",
		Version:  "4.0.0",
		OS:       "linux",
	})
	if spec.ArchiveURL != "https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/4.0.0/apache-maven-4.0.0-bin.zip" {
		t.Fatalf("ArchiveURL = %q, want Maven Central URL", spec.ArchiveURL)
	}
	if spec.ChecksumURL != spec.ArchiveURL+".sha512" {
		t.Fatalf("ChecksumURL = %q, want Maven Central sha512 URL", spec.ChecksumURL)
	}
	if spec.ChecksumType != "sha512" {
		t.Fatalf("ChecksumType = %q, want sha512", spec.ChecksumType)
	}
}

func TestResolveMavenVersionUsesOfficialMetadataSelectors(t *testing.T) {
	restore := stubMavenVersions([]string{"4.0.0-rc-5", "3.9.16", "3.9.6", "3.8.8"})
	defer restore()

	tests := map[string]string{
		"latest": "3.9.16",
		"3":      "3.9.16",
		"3.9":    "3.9.16",
	}
	for request, want := range tests {
		version, err := mavenremote.ResolveVersion(request)
		if err != nil {
			t.Fatalf("resolveMavenVersion(%q) returned error: %v", request, err)
		}
		if version != want {
			t.Fatalf("resolveMavenVersion(%q) = %q, want %q", request, version, want)
		}
	}
}

func TestResolveMavenVersionKeepsExactVersionWithoutFetching(t *testing.T) {
	restore := stubMavenVersions(nil)
	defer restore()

	version, err := mavenremote.ResolveVersion("3.8.8")
	if err != nil {
		t.Fatalf("resolveMavenVersion() returned error: %v", err)
	}
	if version != "3.8.8" {
		t.Fatalf("version = %q, want 3.8.8", version)
	}
}

func TestResolveInstalledMavenVersionUsesLocalSelectors(t *testing.T) {
	installed := []string{"3.8.8", "3.9.6", "3.9.16"}
	version, ok := mavenremote.ResolveInstalledVersion("3.9", installed)
	if !ok || version != "3.9.16" {
		t.Fatalf("resolveInstalledMavenVersion(3.9) = %q, %v; want 3.9.16, true", version, ok)
	}
}

func TestRemoteMavenVersionsFiltersAndMarksPreRelease(t *testing.T) {
	restore := stubMavenVersions([]string{"4.0.0-rc-5", "3.9.16", "3.9.6", "3.8.8"})
	defer restore()

	versions, err := Provider{}.RemoteVersions(dependencies.InstallContext{}, "3.9")
	if err != nil {
		t.Fatalf("RemoteVersions() returned error: %v", err)
	}
	if len(versions) != 2 || versions[0].Version != "3.9.16" || versions[1].Version != "3.9.6" {
		t.Fatalf("RemoteVersions() = %#v, want 3.9.16 and 3.9.6", versions)
	}

	versions, err = Provider{}.RemoteVersions(dependencies.InstallContext{}, "4")
	if err != nil {
		t.Fatalf("RemoteVersions(4) returned error: %v", err)
	}
	if len(versions) != 1 || versions[0].Note != "pre-release" {
		t.Fatalf("RemoteVersions(4) = %#v, want pre-release note", versions)
	}
}

func TestVerifyMavenToolchainRequiresMvn(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(bin, "mvn"), []byte("ok"), 0o755); err != nil {
		t.Fatalf("WriteFile(mvn) returned error: %v", err)
	}
	if err := mavensetup.Install(root, "linux"); err != nil {
		t.Fatalf("verifyMavenToolchain() returned error: %v", err)
	}
	if err := os.Remove(filepath.Join(bin, "mvn")); err != nil {
		t.Fatalf("Remove() returned error: %v", err)
	}
	if err := mavensetup.Install(root, "linux"); err == nil {
		t.Fatal("verifyMavenToolchain() returned nil, want missing mvn error")
	}
}

func stubMavenVersions(versions []string) func() {
	previous := mavenremote.FetchVersions
	mavenremote.FetchVersions = func(string) ([]string, error) {
		return versions, nil
	}
	return func() { mavenremote.FetchVersions = previous }
}
