package java

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
	javaremote "tvm/internal/dependencies/java/remote"
	javasetup "tvm/internal/dependencies/java/setup"
)

func TestJavaProviderEnvAndPlan(t *testing.T) {
	installDir := filepath.Join("store", "installs", "java", "21")
	env := Provider{}.Env(installDir)
	if env["JAVA_HOME"] != installDir {
		t.Fatalf("JAVA_HOME = %q, want %q", env["JAVA_HOME"], installDir)
	}

	plan := strings.Join(Provider{}.Plan(dependencies.InstallContext{
		ToolName:   "java",
		Version:    "21",
		InstallDir: installDir,
		CacheDir:   "cache",
		OS:         "linux",
		Arch:       "amd64",
	}), "\n")
	if !strings.Contains(plan, "api.adoptium.net") {
		t.Fatalf("plan = %q, want JDK source", plan)
	}
	if !strings.Contains(plan, "Temurin JDK") {
		t.Fatalf("plan = %q, want Temurin install description", plan)
	}
}

func TestJavaDownloadSpecUsesReleaseMetadata(t *testing.T) {
	spec := Provider{}.downloadSpec(dependencies.InstallContext{OS: "linux"}, javaremote.Release{
		Binary: javaremote.Binary{
			Package: javaremote.Package{
				Link:         "https://example.test/OpenJDK21U-jdk_x64_linux_hotspot.tar.gz",
				Checksum:     strings.Repeat("a", 64),
				ChecksumLink: "https://example.test/OpenJDK21U-jdk_x64_linux_hotspot.tar.gz.sha256.txt",
			},
		},
	})
	if spec.ArchiveURL != "https://example.test/OpenJDK21U-jdk_x64_linux_hotspot.tar.gz" {
		t.Fatalf("ArchiveURL = %q", spec.ArchiveURL)
	}
	if spec.ChecksumValue != strings.Repeat("a", 64) {
		t.Fatalf("ChecksumValue = %q", spec.ChecksumValue)
	}
	if spec.ArchiveType != "tar.gz" {
		t.Fatalf("ArchiveType = %q, want tar.gz", spec.ArchiveType)
	}
}

func TestTemurinPlatformMapping(t *testing.T) {
	if javaremote.OS("darwin") != "mac" {
		t.Fatalf("temurinOS(darwin) = %q, want mac", javaremote.OS("darwin"))
	}
	if javaremote.Arch("amd64") != "x64" {
		t.Fatalf("temurinArch(amd64) = %q, want x64", javaremote.Arch("amd64"))
	}
	if javaremote.Arch("arm64") != "aarch64" {
		t.Fatalf("temurinArch(arm64) = %q, want aarch64", javaremote.Arch("arm64"))
	}
}

func TestTemurinReleaseJSONUsesBinaryPackage(t *testing.T) {
	payload := `[{"binary":{"package":{"link":"https://example.test/jdk.tar.gz","checksum":"` + strings.Repeat("a", 64) + `","checksum_link":"https://example.test/jdk.tar.gz.sha256.txt"}}}]`
	var releases []javaremote.Release
	if err := json.Unmarshal([]byte(payload), &releases); err != nil {
		t.Fatalf("Unmarshal() returned error: %v", err)
	}
	if releases[0].Binary.Package.Link != "https://example.test/jdk.tar.gz" {
		t.Fatalf("package link = %q", releases[0].Binary.Package.Link)
	}
}

func TestTemurinExactReleaseJSONUsesBinariesPackage(t *testing.T) {
	payload := `[{"binaries":[{"package":{"link":"https://example.test/jdk-11.0.28.tar.gz","checksum":"` + strings.Repeat("b", 64) + `","checksum_link":"https://example.test/jdk-11.0.28.tar.gz.sha256.txt"}}]}]`
	var releases []javaremote.Release
	if err := json.Unmarshal([]byte(payload), &releases); err != nil {
		t.Fatalf("Unmarshal() returned error: %v", err)
	}
	pkg := javaremote.ReleasePackage(releases[0])
	if pkg.Link != "https://example.test/jdk-11.0.28.tar.gz" {
		t.Fatalf("package link = %q", pkg.Link)
	}
}

func TestTemurinReleaseRequestSeparatesFeatureAndExactVersions(t *testing.T) {
	featureRequest, err := javaremote.ReleaseRequest("21", "linux", "amd64")
	if err != nil {
		t.Fatalf("temurinReleaseRequest(feature) returned error: %v", err)
	}
	if !strings.Contains(featureRequest.URL, "/assets/latest/21/hotspot") {
		t.Fatalf("feature URL = %q, want latest endpoint", featureRequest.URL)
	}

	exactRequest, err := javaremote.ReleaseRequest("11.0.28+6", "linux", "amd64")
	if err != nil {
		t.Fatalf("temurinReleaseRequest(exact) returned error: %v", err)
	}
	if !strings.Contains(exactRequest.URL, "/assets/version/11.0.28+6") {
		t.Fatalf("exact URL = %q, want version endpoint", exactRequest.URL)
	}
	if exactRequest.Query.Get("jvm_impl") != "hotspot" {
		t.Fatalf("jvm_impl = %q, want hotspot", exactRequest.Query.Get("jvm_impl"))
	}
}

func TestTemurinReleaseRequestUsesFeatureReleasesForExactVersionWithoutBuild(t *testing.T) {
	request, err := javaremote.ReleaseRequest("11.0.28", "linux", "amd64")
	if err != nil {
		t.Fatalf("temurinReleaseRequest() returned error: %v", err)
	}
	if !strings.Contains(request.URL, "/assets/feature_releases/11/ga") {
		t.Fatalf("URL = %q, want feature_releases endpoint", request.URL)
	}
	if request.VersionPrefix != "11.0.28" {
		t.Fatalf("VersionPrefix = %q, want 11.0.28", request.VersionPrefix)
	}
}

func TestTemurinReleaseMatchesVersionWithoutBuild(t *testing.T) {
	release := javaremote.Release{Version: javaremote.VersionData{OpenJDKVersion: "11.0.28+6", Semver: "11.0.28+6"}}
	if !javaremote.ReleaseMatchesVersion(release, "11.0.28") {
		t.Fatal("temurinReleaseMatchesVersion() = false, want true")
	}
}

func TestResolveJavaVersionUsesTemurinSelectors(t *testing.T) {
	restoreRelease := stubTemurinRelease(javaremote.Release{
		Version: javaremote.VersionData{Semver: "21.0.11+10"},
		Binary: javaremote.Binary{
			Package: javaremote.Package{
				Link:     "https://example.test/jdk.tar.gz",
				Checksum: strings.Repeat("a", 64),
			},
		},
	})
	defer restoreRelease()
	restoreAvailable := stubTemurinAvailableReleases(javaremote.APIAvailableReleases{
		MostRecentFeatureRelease: 26,
		MostRecentLTS:            21,
	})
	defer restoreAvailable()

	version, err := javaremote.ResolveVersion("lts", "linux", "amd64")
	if err != nil {
		t.Fatalf("resolveJavaVersion(lts) returned error: %v", err)
	}
	if version != "21.0.11" {
		t.Fatalf("resolveJavaVersion(lts) = %q, want 21.0.11", version)
	}
}

func TestResolveJavaVersionKeepsExactVersionWithoutFetching(t *testing.T) {
	restoreRelease := stubTemurinRelease(javaremote.Release{})
	defer restoreRelease()
	restoreAvailable := stubTemurinAvailableReleases(javaremote.APIAvailableReleases{})
	defer restoreAvailable()

	version, err := javaremote.ResolveVersion("11.0.28", "linux", "amd64")
	if err != nil {
		t.Fatalf("resolveJavaVersion() returned error: %v", err)
	}
	if version != "11.0.28" {
		t.Fatalf("version = %q, want 11.0.28", version)
	}
}

func TestResolveInstalledJavaVersionUsesLocalSelectors(t *testing.T) {
	installed := []string{"17.0.15", "21.0.11", "22.0.2"}
	version, ok := javaremote.ResolveInstalledVersion("21", installed)
	if !ok || version != "21.0.11" {
		t.Fatalf("resolveInstalledJavaVersion(21) = %q, %v; want 21.0.11, true", version, ok)
	}
	version, ok = javaremote.ResolveInstalledVersion("lts", installed)
	if !ok || version != "21.0.11" {
		t.Fatalf("resolveInstalledJavaVersion(lts) = %q, %v; want 21.0.11, true", version, ok)
	}
}

func TestRemoteJavaVersionsListsAvailableFeatureReleases(t *testing.T) {
	restore := stubTemurinAvailableReleases(javaremote.APIAvailableReleases{
		AvailableReleases:        []int{8, 11, 17, 21, 26},
		AvailableLTSReleases:     []int{8, 11, 17, 21},
		MostRecentFeatureRelease: 26,
		MostRecentLTS:            21,
	})
	defer restore()

	versions, err := Provider{}.RemoteVersions(dependencies.InstallContext{}, "lts")
	if err != nil {
		t.Fatalf("RemoteVersions() returned error: %v", err)
	}
	got := remoteVersionLines(versions)
	want := "21:lts|17:lts|11:lts|8:lts"
	if got != want {
		t.Fatalf("RemoteVersions() = %q, want %q", got, want)
	}
}

func TestCanonicalJavaVersionStripsBuildAndSuffix(t *testing.T) {
	version := javaremote.CanonicalVersion(javaremote.Release{Version: javaremote.VersionData{OpenJDKVersion: "21.0.11+10-LTS"}})
	if version != "21.0.11" {
		t.Fatalf("canonicalJavaVersion() = %q, want 21.0.11", version)
	}
}

func remoteVersionLines(versions []dependencies.RemoteVersion) string {
	parts := make([]string, 0, len(versions))
	for _, version := range versions {
		parts = append(parts, version.Version+":"+version.Note)
	}
	return strings.Join(parts, "|")
}

func TestTemurinReleaseRequestRejectsDistributionSuffix(t *testing.T) {
	_, err := javaremote.ReleaseRequest("21.0.11-tem", "linux", "amd64")
	if err == nil {
		t.Fatal("temurinReleaseRequest() returned nil error, want unsupported distribution suffix")
	}
}

func stubTemurinRelease(release javaremote.Release) func() {
	previous := javaremote.FetchRelease
	javaremote.FetchRelease = func(string, string, string) (javaremote.Release, error) {
		return release, nil
	}
	return func() { javaremote.FetchRelease = previous }
}

func stubTemurinAvailableReleases(releases javaremote.APIAvailableReleases) func() {
	previous := javaremote.FetchAvailableReleases
	javaremote.FetchAvailableReleases = func(string) (javaremote.APIAvailableReleases, error) {
		return releases, nil
	}
	return func() { javaremote.FetchAvailableReleases = previous }
}

func TestVerifyJavaToolchainRequiresJavaAndJavac(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	for _, command := range []string{"java", "javac"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q) returned error: %v", command, err)
		}
	}
	if err := javasetup.Verify(root, "linux"); err != nil {
		t.Fatalf("verifyJavaToolchain() returned error: %v", err)
	}
	if err := os.Remove(filepath.Join(bin, "javac")); err != nil {
		t.Fatalf("Remove() returned error: %v", err)
	}
	if err := javasetup.Verify(root, "linux"); err == nil {
		t.Fatal("verifyJavaToolchain() returned nil, want missing javac error")
	}
}
