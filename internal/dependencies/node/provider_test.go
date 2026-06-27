package node

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
	nodedownload "tvm/internal/dependencies/node/download"
	noderemote "tvm/internal/dependencies/node/remote"
	nodesetup "tvm/internal/dependencies/node/setup"
)

func TestPlanContainsNodeDownloadSource(t *testing.T) {
	ctx := dependencies.InstallContext{
		ToolName:   "node",
		Version:    "20.20.1",
		InstallDir: filepath.Join("tmp", "node", "20.20.1"),
		CacheDir:   "/tmp/cache",
		OS:         "linux",
		Arch:       "amd64",
	}
	plan := Provider{}.Plan(ctx)
	got := strings.Join(plan, "\n")
	if !strings.Contains(got, "node-v20.20.1-linux-x64.tar.gz") {
		t.Fatalf("plan = %q, want linux x64 archive", got)
	}
	if !strings.Contains(got, "SHASUMS256.txt") {
		t.Fatalf("plan = %q, want checksum manifest", got)
	}

	spec := nodedownload.Spec(ctx.OS, ctx.Arch, "20.20.1")
	if spec.ArchiveType != "tar.gz" {
		t.Fatalf("ArchiveType = %q, want tar.gz", spec.ArchiveType)
	}
	if !spec.StripTopLevel {
		t.Fatal("StripTopLevel = false, want true")
	}
}

func TestDownloadSpecUsesWindowsZip(t *testing.T) {
	spec := nodedownload.Spec("windows", "amd64", "22.2.0")
	if !strings.Contains(spec.ArchiveURL, "node-v22.2.0-win-x64.zip") {
		t.Fatalf("ArchiveURL = %q, want windows zip", spec.ArchiveURL)
	}
	if spec.ArchiveType != "zip" {
		t.Fatalf("ArchiveType = %q, want zip", spec.ArchiveType)
	}
}

func TestNodeEnvUsesNodeLocalCorepackHome(t *testing.T) {
	installDir := filepath.Join("store", "installs", "node", "20.20.1")
	env := Provider{}.Env(installDir)
	if env["NODE_HOME"] != installDir {
		t.Fatalf("NODE_HOME = %q, want install dir", env["NODE_HOME"])
	}
	if env["COREPACK_HOME"] != filepath.Join(installDir, "corepack") {
		t.Fatalf("COREPACK_HOME = %q, want node-local corepack home", env["COREPACK_HOME"])
	}
	if env["NPM_CONFIG_PREFIX"] != installDir {
		t.Fatalf("NPM_CONFIG_PREFIX = %q, want install dir", env["NPM_CONFIG_PREFIX"])
	}
	if env["PNPM_HOME"] != filepath.Join(installDir, "pnpm-home") {
		t.Fatalf("PNPM_HOME = %q, want node-local pnpm home", env["PNPM_HOME"])
	}
	if env["TVM_NODE_BIN"] == "" || env["TVM_NODE_INC"] == "" {
		t.Fatalf("node helper env = %#v, want TVM_NODE_BIN/TVM_NODE_INC", env)
	}
}

func TestNodeBinDirsIncludePackageManagerGlobalBins(t *testing.T) {
	installDir := filepath.Join("store", "installs", "node", "20.20.1")
	got := Provider{}.BinDirs(installDir)
	want := []string{
		filepath.Join(installDir, "bin"),
		filepath.Join(installDir, "pnpm-home", "bin"),
		filepath.Join(installDir, "pnpm-home"),
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("BinDirs() = %#v, want %#v", got, want)
	}
}

func TestResolveNodeVersionUsesLatestMatchingMajorForPlatform(t *testing.T) {
	restore := stubNodeReleases([]noderemote.Release{
		{Version: "v21.0.0", Files: []string{"linux-x64"}},
		{Version: "v20.20.1", Files: []string{"linux-x64", "win-x64"}},
		{Version: "v20.19.0", Files: []string{"linux-x64"}},
	})
	defer restore()

	version, err := noderemote.ResolveVersion("20", "linux", "amd64")
	if err != nil {
		t.Fatalf("resolveNodeVersion() returned error: %v", err)
	}
	if version != "20.20.1" {
		t.Fatalf("version = %q, want 20.20.1", version)
	}
}

func TestResolveNodeVersionSupportsLatestAndLTSSelectors(t *testing.T) {
	restore := stubNodeReleases([]noderemote.Release{
		{Version: "v22.2.0", Files: []string{"linux-x64"}, LTS: ""},
		{Version: "v20.20.1", Files: []string{"linux-x64"}, LTS: "Iron"},
		{Version: "v18.20.8", Files: []string{"linux-x64"}, LTS: "Hydrogen"},
	})
	defer restore()

	tests := map[string]string{
		"latest": "22.2.0",
		"lts":    "20.20.1",
		"20":     "20.20.1",
	}
	for request, want := range tests {
		version, err := noderemote.ResolveVersion(request, "linux", "amd64")
		if err != nil {
			t.Fatalf("resolveNodeVersion(%q) returned error: %v", request, err)
		}
		if version != want {
			t.Fatalf("resolveNodeVersion(%q) = %q, want %q", request, version, want)
		}
	}
}

func TestResolveNodeVersionKeepsExactVersionWithoutFetching(t *testing.T) {
	restore := stubNodeReleases(nil)
	defer restore()

	version, err := noderemote.ResolveVersion("v20.20.1", "linux", "amd64")
	if err != nil {
		t.Fatalf("resolveNodeVersion() returned error: %v", err)
	}
	if version != "20.20.1" {
		t.Fatalf("version = %q, want 20.20.1", version)
	}
}

func TestResolveInstalledNodeVersionUsesLocalSelectors(t *testing.T) {
	installed := []string{"18.20.8", "20.19.0", "20.20.1"}
	version, ok := noderemote.ResolveInstalledVersion("20", installed)
	if !ok || version != "20.20.1" {
		t.Fatalf("resolveInstalledNodeVersion(20) = %q, %v; want 20.20.1, true", version, ok)
	}
	version, ok = noderemote.ResolveInstalledVersion("latest", installed)
	if !ok || version != "20.20.1" {
		t.Fatalf("resolveInstalledNodeVersion(latest) = %q, %v; want 20.20.1, true", version, ok)
	}
	version, ok = noderemote.ResolveInstalledVersion("lts", installed)
	if ok {
		t.Fatalf("resolveInstalledNodeVersion(lts) = %q, true; want false without LTS install metadata", version)
	}
}

func TestRemoteNodeVersionsFiltersBySelectorAndPlatform(t *testing.T) {
	restore := stubNodeReleases([]noderemote.Release{
		{Version: "v21.0.0", Files: []string{"linux-x64"}},
		{Version: "v20.20.1", Files: []string{"linux-x64"}, LTS: "Iron"},
		{Version: "v20.19.0", Files: []string{"win-x64"}, LTS: "Iron"},
		{Version: "v18.20.8", Files: []string{"linux-x64"}, LTS: "Hydrogen"},
	})
	defer restore()

	versions, err := Provider{}.RemoteVersions(dependencies.InstallContext{OS: "linux", Arch: "amd64"}, "lts")
	if err != nil {
		t.Fatalf("RemoteVersions() returned error: %v", err)
	}
	if len(versions) != 2 || versions[0].Version != "20.20.1" || versions[0].Note != "lts/iron" || versions[1].Version != "18.20.8" {
		t.Fatalf("RemoteVersions() = %#v, want LTS versions for current platform", versions)
	}
}

func TestVerifyNodeToolchainRequiresBundledNpmAndNpx(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	for _, command := range []string{"node", "npm", "npx"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q) returned error: %v", command, err)
		}
	}
	if err := nodesetup.Verify(root, "linux"); err != nil {
		t.Fatalf("verifyNodeToolchain() returned error: %v", err)
	}

	if err := os.Remove(filepath.Join(bin, "npm")); err != nil {
		t.Fatalf("Remove() returned error: %v", err)
	}
	if err := nodesetup.Verify(root, "linux"); err == nil {
		t.Fatal("verifyNodeToolchain() returned nil, want missing npm error")
	}
}

func TestVerifyNodeToolchainDoesNotRequirePackageManagerShimsWhenCorepackExists(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	for _, command := range []string{"node", "npm", "npx", "corepack"} {
		if err := os.WriteFile(filepath.Join(bin, command), []byte("ok"), 0o755); err != nil {
			t.Fatalf("WriteFile(%q) returned error: %v", command, err)
		}
	}
	if err := nodesetup.Verify(root, "linux"); err != nil {
		t.Fatalf("verifyNodeToolchain() returned error: %v", err)
	}
}

func TestPlanDocumentsPackageManagerIsolationOnly(t *testing.T) {
	plan := strings.Join(Provider{}.Plan(dependencies.InstallContext{
		ToolName:   "node",
		Version:    "20.20.1",
		InstallDir: filepath.Join("tmp", "node", "20.20.1"),
		CacheDir:   "/tmp/cache",
		OS:         "linux",
		Arch:       "amd64",
	}), "\n")
	for _, want := range []string{
		"post-install: create isolated package-manager directories only",
		"post-install: do not run corepack enable or corepack prepare automatically",
	} {
		if !strings.Contains(plan, want) {
			t.Fatalf("plan = %q, want %q", plan, want)
		}
	}
	for _, forbidden := range []string{"pnpm@", "yarn@"} {
		if strings.Contains(plan, forbidden) {
			t.Fatalf("plan = %q, want no automatic package manager setup %q", plan, forbidden)
		}
	}
}

func TestInstallMetadataStoresNodeChannelAndRemoteNote(t *testing.T) {
	restore := stubNodeReleases([]noderemote.Release{
		{Version: "v20.20.1", Files: []string{"linux-x64"}, LTS: "Iron"},
	})
	defer restore()

	ctx := dependencies.InstallContext{ToolName: "node", Version: "20.20.1", OS: "linux", Arch: "amd64"}
	meta, err := Provider{}.InstallMetadata(ctx, "lts")
	if err != nil {
		t.Fatalf("InstallMetadata(lts) returned error: %v", err)
	}
	if meta.Channel != "lts" || meta.RemoteNote != "lts/iron" {
		t.Fatalf("metadata = %#v, want channel lts and note lts/iron", meta)
	}

	meta, err = Provider{}.InstallMetadata(ctx, "20")
	if err != nil {
		t.Fatalf("InstallMetadata(20) returned error: %v", err)
	}
	if meta.Channel != "manual" || meta.RemoteNote != "lts/iron" {
		t.Fatalf("metadata = %#v, want manual channel and note lts/iron", meta)
	}
}

func TestNodeInstallMetadataDoesNotFailWhenRemoteNoteFetchFails(t *testing.T) {
	previous := noderemote.FetchReleases
	noderemote.FetchReleases = func(string) ([]noderemote.Release, error) {
		return nil, errors.New("remote unavailable")
	}
	defer func() { noderemote.FetchReleases = previous }()

	ctx := dependencies.InstallContext{ToolName: "node", Version: "20.20.1", OS: "linux", Arch: "amd64"}
	meta, err := Provider{}.InstallMetadata(ctx, "lts")
	if err != nil {
		t.Fatalf("InstallMetadata() returned error: %v", err)
	}
	if meta.Channel != "lts" {
		t.Fatalf("Channel = %q, want lts", meta.Channel)
	}
	if !strings.Contains(meta.RemoteNote, "note unavailable") {
		t.Fatalf("RemoteNote = %q, want note unavailable error", meta.RemoteNote)
	}
}

func stubNodeReleases(releases []noderemote.Release) func() {
	previous := noderemote.FetchReleases
	noderemote.FetchReleases = func(string) ([]noderemote.Release, error) {
		return releases, nil
	}
	return func() { noderemote.FetchReleases = previous }
}
