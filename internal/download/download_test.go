package download

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
)

func TestDownloadFileWritesSuccessfulResponse(t *testing.T) {
	restore := stubHTTPGet(t, map[string]string{"https://example.test/archive.zip": "archive"})
	defer restore()

	dst := filepath.Join(t.TempDir(), "cache", "archive.zip")
	if err := downloadFile("https://example.test/archive.zip", dst, nil); err != nil {
		t.Fatalf("downloadFile() returned error: %v", err)
	}
	content, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("ReadFile() returned error: %v", err)
	}
	if string(content) != "archive" {
		t.Fatalf("content = %q, want archive", content)
	}
}

func TestDownloadFileWritesProgress(t *testing.T) {
	restore := stubHTTPGet(t, map[string]string{"https://example.test/archive.zip": "archive"})
	defer restore()

	dst := filepath.Join(t.TempDir(), "cache", "archive.zip")
	var progress bytes.Buffer
	if err := downloadFile("https://example.test/archive.zip", dst, &progress); err != nil {
		t.Fatalf("downloadFile() returned error: %v", err)
	}
	output := progress.String()
	if !strings.Contains(output, "\r\x1b[2K") {
		t.Fatalf("progress = %q, want line clear escape", output)
	}
	if !strings.Contains(output, "downloaded  archive.zip") {
		t.Fatalf("progress = %q, want archive name", output)
	}
	if !strings.Contains(output, "100%") {
		t.Fatalf("progress = %q, want completed percentage", output)
	}
	if !strings.HasSuffix(output, "\n") {
		t.Fatalf("progress = %q, want final newline", output)
	}
}

func TestInstallArchivePassesProgressToArchiveDownload(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "source.zip")
	writeZip(t, archivePath, map[string]string{
		"tool-1.0/bin/tool": "ok",
	})
	archiveContent, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatalf("ReadFile(archive) returned error: %v", err)
	}
	sum := sha256.Sum256(archiveContent)
	restore := stubHTTPGetBytes(t, map[string][]byte{
		"https://example.test/tool.zip": archiveContent,
	})
	defer restore()

	var progress bytes.Buffer
	ctx := dependencies.InstallContext{
		ToolName:   "tool",
		Version:    "1.0",
		InstallDir: filepath.Join(root, "installs", "tool", "1.0"),
		CacheDir:   filepath.Join(root, "cache"),
		Progress:   &progress,
	}
	err = InstallArchive(ctx, DownloadSpec{
		ArchiveURL:    "https://example.test/tool.zip",
		ArchiveType:   "zip",
		ChecksumValue: hex.EncodeToString(sum[:]),
		ChecksumType:  "sha256",
		StripTopLevel: true,
	})
	if err != nil {
		t.Fatalf("InstallArchive() returned error: %v", err)
	}
	output := progress.String()
	if !strings.Contains(output, "downloaded  tool.zip") || !strings.Contains(output, "100%") {
		t.Fatalf("progress = %q, want completed tool.zip download", output)
	}
}

func TestShortProgressNameKeepsLineCompact(t *testing.T) {
	got := shortProgressName("OpenJDK21U-jdk_x64_linux_hotspot_21.0.11_10.tar.gz", 24)
	if len(got) != 24 {
		t.Fatalf("len(shortProgressName()) = %d, want 24", len(got))
	}
	if !strings.Contains(got, "...") {
		t.Fatalf("shortProgressName() = %q, want ellipsis", got)
	}
	if !strings.HasSuffix(got, ".tar.gz") {
		t.Fatalf("shortProgressName() = %q, want useful suffix", got)
	}
}

func TestProgressLineFitsEveryTerminalWidth(t *testing.T) {
	reader := &downloadProgressReader{
		name:    "OpenJDK21U-jdk_x64_linux_hotspot_21.0.11_10.tar.gz",
		total:   207513939,
		written: 42600000,
	}
	for columns := 1; columns <= 140; columns++ {
		line := fitProgressLine(reader.line(false, columns), columns)
		if len(line) >= columns && columns > 1 {
			t.Fatalf("columns=%d line length=%d line=%q", columns, len(line), line)
		}
	}
}

func TestProgressLineAdaptsToResizedTerminal(t *testing.T) {
	reader := &downloadProgressReader{
		name:    "OpenJDK21U-jdk_x64_linux_hotspot_21.0.11_10.tar.gz",
		total:   207513939,
		written: 207513939,
	}
	narrow := fitProgressLine(reader.line(true, 20), 20)
	wide := fitProgressLine(reader.line(true, 100), 100)
	if len(narrow) >= 20 {
		t.Fatalf("narrow line length=%d line=%q", len(narrow), narrow)
	}
	if !strings.Contains(wide, "[") || !strings.Contains(wide, "]") {
		t.Fatalf("wide line = %q, want progress bar", wide)
	}
	if len(wide) >= 100 {
		t.Fatalf("wide line length=%d line=%q", len(wide), wide)
	}
}

func TestVerifyDownloadedFileUsesNamedChecksumManifest(t *testing.T) {
	content := []byte("node archive")
	sum := sha256.Sum256(content)
	manifest := fmt.Sprintf("%s  *node-v20-linux-x64.tar.gz\n", hex.EncodeToString(sum[:]))
	restore := stubHTTPGet(t, map[string]string{"https://example.test/SHASUMS256.txt": manifest})
	defer restore()

	path := filepath.Join(t.TempDir(), "node-v20-linux-x64.tar.gz")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("WriteFile() returned error: %v", err)
	}

	err := VerifyDownloadedFile(path, DownloadSpec{
		ChecksumURL:  "https://example.test/SHASUMS256.txt",
		ChecksumType: "sha256",
		ChecksumFile: "node-v20-linux-x64.tar.gz",
	})
	if err != nil {
		t.Fatalf("VerifyDownloadedFile() returned error: %v", err)
	}
}

func TestVerifyDownloadedFileUsesSingleHashChecksumFile(t *testing.T) {
	content := []byte("gradle archive")
	sum := sha512.Sum512(content)
	restore := stubHTTPGet(t, map[string]string{"https://example.test/archive.sha512": hex.EncodeToString(sum[:]) + "\n"})
	defer restore()

	path := filepath.Join(t.TempDir(), "apache-maven-3.9.6-bin.tar.gz")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("WriteFile() returned error: %v", err)
	}

	err := VerifyDownloadedFile(path, DownloadSpec{
		ChecksumURL:  "https://example.test/archive.sha512",
		ChecksumType: "sha512",
		ChecksumFile: filepath.Base(path),
	})
	if err != nil {
		t.Fatalf("VerifyDownloadedFile() returned error: %v", err)
	}
}

func TestVerifyDownloadedFileReportsMissingRequiredChecksumManifest(t *testing.T) {
	content := []byte("maven archive")
	restore := stubHTTPGet(t, map[string]string{})
	defer restore()

	path := filepath.Join(t.TempDir(), "apache-maven-3.8.8-bin.zip")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("WriteFile() returned error: %v", err)
	}

	err := VerifyDownloadedFile(path, DownloadSpec{
		ChecksumURL:  "https://example.test/archive.sha512",
		ChecksumType: "sha512",
		ChecksumFile: filepath.Base(path),
	})
	if err == nil {
		t.Fatal("VerifyDownloadedFile() returned nil, want missing checksum error")
	}
	if !strings.Contains(err.Error(), "required sha512 verification") {
		t.Fatalf("error = %v, want required sha512 verification", err)
	}
}

func TestVerifyDownloadedFileRejectsMissingChecksum(t *testing.T) {
	file := filepath.Join(t.TempDir(), "archive.zip")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatalf("WriteFile() returned error: %v", err)
	}

	err := VerifyDownloadedFile(file, DownloadSpec{
		ChecksumType: "sha256",
	})

	if err == nil {
		t.Fatal("VerifyDownloadedFile() returned nil, want missing checksum error")
	}
	if !strings.Contains(err.Error(), "without checksum verification") {
		t.Fatalf("error = %v, want missing checksum verification error", err)
	}
}

func TestVerifyDownloadedFileRejectsChecksumMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive.zip")
	if err := os.WriteFile(path, []byte("actual"), 0o644); err != nil {
		t.Fatalf("WriteFile() returned error: %v", err)
	}

	err := VerifyDownloadedFile(path, DownloadSpec{
		ChecksumValue: strings.Repeat("0", 64),
		ChecksumType:  "sha256",
	})
	if err == nil {
		t.Fatal("VerifyDownloadedFile() returned nil, want checksum mismatch")
	}
	if !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("error = %v, want checksum mismatch", err)
	}
}

func TestInstallArchiveCreatesInstallParentDirectory(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "tool.zip")
	writeZip(t, archivePath, map[string]string{
		"tool-1.0/bin/tool": "ok",
	})
	archiveContent, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatalf("ReadFile(archive) returned error: %v", err)
	}
	sum := sha256.Sum256(archiveContent)
	ctx := dependencies.InstallContext{
		ToolName:   "tool",
		Version:    "1.0",
		InstallDir: filepath.Join(root, "installs", "tool", "1.0"),
		CacheDir:   root,
	}

	err = InstallArchive(ctx, DownloadSpec{
		ArchiveURL:    "https://example.test/tool.zip",
		ArchiveType:   "zip",
		ChecksumValue: hex.EncodeToString(sum[:]),
		ChecksumType:  "sha256",
		StripTopLevel: true,
	})
	if err != nil {
		t.Fatalf("InstallArchive() returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ctx.InstallDir, "bin", "tool")); err != nil {
		t.Fatalf("expected extracted tool after parent creation: %v", err)
	}
}

func TestInstallArchiveChecksRequiredChecksumBeforeArchiveDownload(t *testing.T) {
	root := t.TempDir()
	restore := stubHTTPGet(t, map[string]string{})
	defer restore()

	err := InstallArchive(dependencies.InstallContext{
		ToolName:   "maven",
		Version:    "3.8.8",
		InstallDir: filepath.Join(root, "installs", "maven", "3.8.8"),
		CacheDir:   filepath.Join(root, "cache"),
	}, DownloadSpec{
		ArchiveURL:    "https://example.test/apache-maven-3.8.8-bin.zip",
		ArchiveType:   "zip",
		ChecksumURL:   "https://example.test/apache-maven-3.8.8-bin.zip.sha512",
		ChecksumType:  "sha512",
		ChecksumFile:  "apache-maven-3.8.8-bin.zip",
		StripTopLevel: true,
	})
	if err == nil {
		t.Fatal("InstallArchive() returned nil, want missing checksum error")
	}
	if _, statErr := os.Stat(filepath.Join(root, "cache", "apache-maven-3.8.8-bin.zip")); !os.IsNotExist(statErr) {
		t.Fatalf("archive was downloaded before checksum validation; stat error = %v", statErr)
	}
}

func TestInstallArchiveRequiresConfirmationForWeakChecksum(t *testing.T) {
	root := t.TempDir()
	restore := stubHTTPGet(t, map[string]string{})
	defer restore()

	err := InstallArchive(dependencies.InstallContext{
		ToolName:   "maven",
		Version:    "3.8.8",
		InstallDir: filepath.Join(root, "installs", "maven", "3.8.8"),
		CacheDir:   filepath.Join(root, "cache"),
	}, DownloadSpec{
		ArchiveURL:       "https://example.test/apache-maven-3.8.8-bin.zip",
		ArchiveType:      "zip",
		ChecksumURL:      "https://example.test/apache-maven-3.8.8-bin.zip.sha512",
		ChecksumType:     "sha512",
		ChecksumFile:     "apache-maven-3.8.8-bin.zip",
		WeakChecksumURL:  "https://example.test/apache-maven-3.8.8-bin.zip.sha1",
		WeakChecksumType: "sha1",
	})
	if err == nil {
		t.Fatal("InstallArchive() returned nil, want confirmation error")
	}
	if !strings.Contains(err.Error(), "requires interactive confirmation") {
		t.Fatalf("error = %v, want interactive confirmation", err)
	}
}

func TestInstallArchiveUsesWeakChecksumAfterConfirmation(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "source.zip")
	writeZip(t, archivePath, map[string]string{
		"apache-maven-3.8.8/bin/mvn": "ok",
	})
	archiveContent, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatalf("ReadFile(archive) returned error: %v", err)
	}
	sum := sha1.Sum(archiveContent)
	restore := stubHTTPGetBytes(t, map[string][]byte{
		"https://example.test/apache-maven-3.8.8-bin.zip":      archiveContent,
		"https://example.test/apache-maven-3.8.8-bin.zip.sha1": []byte(hex.EncodeToString(sum[:]) + "\n"),
	})
	defer restore()

	err = InstallArchive(dependencies.InstallContext{
		ToolName:   "maven",
		Version:    "3.8.8",
		InstallDir: filepath.Join(root, "installs", "maven", "3.8.8"),
		CacheDir:   filepath.Join(root, "cache"),
		ConfirmWeakChecksum: func(prompt dependencies.WeakChecksumPrompt) bool {
			return prompt.WeakChecksumType == "sha1"
		},
	}, DownloadSpec{
		ArchiveURL:       "https://example.test/apache-maven-3.8.8-bin.zip",
		ArchiveType:      "zip",
		ChecksumURL:      "https://example.test/apache-maven-3.8.8-bin.zip.sha512",
		ChecksumType:     "sha512",
		ChecksumFile:     "apache-maven-3.8.8-bin.zip",
		WeakChecksumURL:  "https://example.test/apache-maven-3.8.8-bin.zip.sha1",
		WeakChecksumType: "sha1",
		StripTopLevel:    true,
	})
	if err != nil {
		t.Fatalf("InstallArchive() returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "installs", "maven", "3.8.8", "bin", "mvn")); err != nil {
		t.Fatalf("expected extracted mvn after weak checksum confirmation: %v", err)
	}
}

func stubHTTPGet(t *testing.T, responses map[string]string) func() {
	t.Helper()
	bytes := make(map[string][]byte, len(responses))
	for url, content := range responses {
		bytes[url] = []byte(content)
	}
	return stubHTTPGetBytes(t, bytes)
}

func stubHTTPGetBytes(t *testing.T, responses map[string][]byte) func() {
	t.Helper()
	previous := httpGet
	httpGet = func(_ *http.Client, url string) (*http.Response, error) {
		content, ok := responses[url]
		if !ok {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Status:     "404 Not Found",
				Body:       io.NopCloser(strings.NewReader("not found")),
			}, nil
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Status:        "200 OK",
			Body:          io.NopCloser(bytes.NewReader(content)),
			ContentLength: int64(len(content)),
		}, nil
	}
	return func() { httpGet = previous }
}
