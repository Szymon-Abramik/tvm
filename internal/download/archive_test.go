package download

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractZipStripsSingleTopLevelDirectory(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "tool.zip")
	writeZip(t, archivePath, map[string]string{
		"tool-1.0/bin/tool": "ok",
	})

	dst := filepath.Join(root, "install")
	if err := ExtractArchive(archivePath, "zip", dst, true); err != nil {
		t.Fatalf("ExtractArchive() returned error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dst, "bin", "tool"))
	if err != nil {
		t.Fatalf("expected extracted file: %v", err)
	}
	if string(content) != "ok" {
		t.Fatalf("content = %q, want ok", content)
	}
}

func TestExtractZipRejectsPathTraversal(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "bad.zip")
	writeZip(t, archivePath, map[string]string{
		"../escape": "bad",
	})

	if err := ExtractArchive(archivePath, "zip", filepath.Join(root, "install"), false); err == nil {
		t.Fatal("ExtractArchive() returned nil, want path traversal error")
	}
}

func TestExtractTarGzRejectsEscapingSymlink(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "bad.tar.gz")
	writeTarGzSymlink(t, archivePath, "tool/link", "../escape")

	if err := ExtractArchive(archivePath, "tar.gz", filepath.Join(root, "install"), true); err == nil {
		t.Fatal("ExtractArchive() returned nil, want symlink traversal error")
	}
}

func TestExtractTarGzAllowsSymlinkInsideStrippedTopLevelDirectory(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "node.tar.gz")
	writeTarGzSymlink(t, archivePath, "node/bin/npm", "../lib/node_modules/npm/bin/npm-cli.js")

	dst := filepath.Join(root, "install")
	if err := ExtractArchive(archivePath, "tar.gz", dst, true); err != nil {
		t.Fatalf("ExtractArchive() returned error: %v", err)
	}

	target, err := os.Readlink(filepath.Join(dst, "bin", "npm"))
	if err != nil {
		t.Fatalf("Readlink() returned error: %v", err)
	}
	if target != "../lib/node_modules/npm/bin/npm-cli.js" {
		t.Fatalf("symlink target = %q", target)
	}
}

func TestSafeArchivePathRejectsUnsafeNames(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"../evil",
		"..",
		"/tmp/evil",
		`..\evil`,
		`dir\..\evil`,
		"",
		".",
	} {
		if _, err := safeArchivePath(root, name); err == nil {
			t.Fatalf("safeArchivePath(%q) returned nil error, want rejection", name)
		}
	}
}

func TestExtractArchiveRejectsUnsafeInstallDestination(t *testing.T) {
	root := t.TempDir()
	archivePath := filepath.Join(root, "tool.zip")
	writeZip(t, archivePath, map[string]string{"tool/bin/tool": "ok"})

	for _, dst := range []string{"", ".", string(os.PathSeparator)} {
		if err := ExtractArchive(archivePath, "zip", dst, false); err == nil {
			t.Fatalf("ExtractArchive(..., %q) returned nil error, want rejection", dst)
		}
	}
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}
	writer := zip.NewWriter(file)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("Create(%q) returned error: %v", name, err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatalf("Write(%q) returned error: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("zip Close() returned error: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("file Close() returned error: %v", err)
	}
}

func writeTarGzSymlink(t *testing.T, path string, name string, target string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}
	gz := gzip.NewWriter(file)
	writer := tar.NewWriter(gz)
	if err := writer.WriteHeader(&tar.Header{Name: name, Linkname: target, Typeflag: tar.TypeSymlink, Mode: 0o755}); err != nil {
		t.Fatalf("WriteHeader() returned error: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("tar Close() returned error: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip Close() returned error: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("file Close() returned error: %v", err)
	}
}
