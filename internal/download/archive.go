package download

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func ExtractArchive(archivePath string, archiveType string, dst string, stripTopLevel bool) error {
	if err := validateInstallDestination(dst); err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp(filepath.Dir(dst), ".tvm-extract-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	switch archiveType {
	case "zip":
		err = extractZip(archivePath, tmpDir)
	case "tar.gz", "tgz":
		err = extractTarGz(archivePath, tmpDir, stripTopLevel)
	default:
		err = fmt.Errorf("unsupported archive type %q", archiveType)
	}
	if err != nil {
		return err
	}

	src := tmpDir
	if stripTopLevel {
		src, err = singleChildDir(tmpDir)
		if err != nil {
			return err
		}
	}

	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

func extractZip(path string, dst string) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, file := range reader.File {
		target, err := safeArchivePath(dst, file.Name)
		if err != nil {
			return err
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, file.Mode()); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		err = writeFileFromReader(target, src, file.Mode())
		closeErr := src.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func extractTarGz(path string, dst string, stripTopLevel bool) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target, err := safeArchivePath(dst, header.Name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := writeFileFromReader(target, tr, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if !safeSymlinkTarget(header.Name, header.Linkname, stripTopLevel) {
				return fmt.Errorf("archive symlink escapes target directory: %s -> %s", header.Name, header.Linkname)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(header.Linkname, target); err != nil && !os.IsExist(err) {
				return err
			}
		}
	}
}

func writeFileFromReader(path string, src io.Reader, mode os.FileMode) error {
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func safeArchivePath(root string, name string) (string, error) {
	original := name
	name = strings.ReplaceAll(name, "\\", "/")
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", fmt.Errorf("archive entry escapes target directory: %s", original)
		}
	}
	name = path.Clean(name)
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("archive entry escapes target directory: %s", original)
	}
	local, err := filepath.Localize(name)
	if err != nil {
		return "", fmt.Errorf("invalid archive path %q: %w", original, err)
	}
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("archive entry is not local: %s", original)
	}
	return filepath.Join(root, local), nil
}

func validateInstallDestination(dst string) error {
	clean := filepath.Clean(strings.TrimSpace(dst))
	if clean == "" {
		return fmt.Errorf("refusing to use empty install destination")
	}
	if clean == "." || clean == string(os.PathSeparator) {
		return fmt.Errorf("refusing to use unsafe install destination %q", dst)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && clean == filepath.Clean(home) {
		return fmt.Errorf("refusing to use home directory as install destination %q", dst)
	}
	return nil
}

func safeSymlinkTarget(entryName string, linkName string, stripTopLevel bool) bool {
	if filepath.IsAbs(linkName) {
		return false
	}
	entryName = filepath.ToSlash(filepath.Clean(entryName))
	entryDir := filepath.ToSlash(filepath.Dir(entryName))
	target := filepath.ToSlash(filepath.Clean(filepath.Join(entryDir, linkName)))
	if target == "." || strings.HasPrefix(target, "../") || target == ".." {
		return false
	}
	if !stripTopLevel {
		return true
	}
	entryTopLevel := strings.Split(entryName, "/")[0]
	targetTopLevel := strings.Split(target, "/")[0]
	if entryTopLevel == "." || entryTopLevel == "" {
		return false
	}
	return targetTopLevel == entryTopLevel
}

func singleChildDir(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		return root, nil
	}
	return filepath.Join(root, entries[0].Name()), nil
}
