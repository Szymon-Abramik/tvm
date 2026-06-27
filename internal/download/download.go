package download

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tvm/internal/dependencies"
)

var httpGet = func(client *http.Client, url string) (*http.Response, error) {
	return client.Get(url)
}

type DownloadSpec struct {
	ArchiveURL       string
	ArchiveType      string
	ChecksumURL      string
	ChecksumType     string
	ChecksumValue    string
	ChecksumFile     string
	WeakChecksumURL  string
	WeakChecksumType string
	StripTopLevel    bool
}

func InstallArchive(ctx dependencies.InstallContext, spec DownloadSpec) error {
	if Installed(ctx.InstallDir) {
		return nil
	}
	if spec.ArchiveURL == "" {
		return fmt.Errorf("missing archive URL for %s@%s", ctx.ToolName, ctx.Version)
	}
	if spec.ArchiveType == "" {
		return fmt.Errorf("missing archive type for %s@%s", ctx.ToolName, ctx.Version)
	}

	if err := os.MkdirAll(ctx.CacheDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ctx.InstallDir), 0o755); err != nil {
		return err
	}

	if spec.ChecksumValue == "" && spec.ChecksumURL != "" && spec.ChecksumFile != "" {
		expected, err := checksumFromManifest(spec.ChecksumURL, spec.ChecksumFile)
		if err != nil {
			resolvedSpec, resolveErr := resolveWeakChecksum(ctx, spec, err)
			if resolveErr != nil {
				return resolveErr
			}
			spec = resolvedSpec
		} else {
			spec.ChecksumValue = expected
		}
	}

	archivePath := filepath.Join(ctx.CacheDir, filepath.Base(spec.ArchiveURL))
	if !fileExists(archivePath) {
		if err := downloadFile(spec.ArchiveURL, archivePath, ctx.Progress); err != nil {
			return err
		}
	}
	if err := VerifyDownloadedFile(archivePath, spec); err != nil {
		_ = os.Remove(archivePath)
		return err
	}
	return ExtractArchive(archivePath, spec.ArchiveType, ctx.InstallDir, spec.StripTopLevel)
}

func resolveWeakChecksum(ctx dependencies.InstallContext, spec DownloadSpec, strongErr error) (DownloadSpec, error) {
	var missing missingChecksumManifestError
	if !errors.As(strongErr, &missing) || spec.WeakChecksumURL == "" || spec.WeakChecksumType == "" {
		return spec, strongErr
	}
	if ctx.ConfirmWeakChecksum == nil {
		return spec, fmt.Errorf("%w; weaker %s verification is available at %s but requires interactive confirmation", strongErr, spec.WeakChecksumType, spec.WeakChecksumURL)
	}
	if !ctx.ConfirmWeakChecksum(dependencies.WeakChecksumPrompt{
		ToolName:           ctx.ToolName,
		Version:            ctx.Version,
		ArchiveURL:         spec.ArchiveURL,
		StrongChecksumURL:  spec.ChecksumURL,
		StrongChecksumType: spec.ChecksumType,
		WeakChecksumURL:    spec.WeakChecksumURL,
		WeakChecksumType:   spec.WeakChecksumType,
	}) {
		return spec, fmt.Errorf("install cancelled: %s@%s requires confirmation to use weaker %s checksum verification", ctx.ToolName, ctx.Version, spec.WeakChecksumType)
	}
	expected, err := checksumFromManifest(spec.WeakChecksumURL, spec.ChecksumFile)
	if err != nil {
		return spec, fmt.Errorf("%w; weaker %s checksum is also unavailable: %v", strongErr, spec.WeakChecksumType, err)
	}
	spec.ChecksumURL = spec.WeakChecksumURL
	spec.ChecksumType = spec.WeakChecksumType
	spec.ChecksumValue = expected
	return spec, nil
}

func downloadFile(url string, dst string, progress io.Writer) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	client := http.Client{Timeout: 10 * time.Minute}
	res, err := httpGet(&client, url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("download %s: unexpected status %s", url, res.Status)
	}
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	reader := io.Reader(res.Body)
	if progress != nil {
		reader = newDownloadProgressReader(res.Body, progress, filepath.Base(dst), res.ContentLength)
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		if progress != nil {
			clearProgressLine(progress)
		}
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}

func VerifyDownloadedFile(path string, spec DownloadSpec) error {
	expected := strings.TrimSpace(spec.ChecksumValue)
	var err error
	if expected == "" && spec.ChecksumURL != "" && spec.ChecksumFile != "" {
		expected, err = checksumFromManifest(spec.ChecksumURL, spec.ChecksumFile)
		if err != nil {
			return err
		}
	}
	if expected == "" {
		return fmt.Errorf("refusing to install %s without checksum verification", filepath.Base(path))
	}
	actual, err := fileChecksum(path, spec.ChecksumType)
	if err != nil {
		return err
	}
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", path, actual, expected)
	}
	return nil
}

func checksumFromManifest(url string, filename string) (string, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	res, err := httpGet(&client, url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if res.StatusCode == http.StatusNotFound {
			return "", missingChecksumManifestError{URL: url, ChecksumType: strings.ToLower(specChecksumTypeFromURL(url))}
		}
		return "", fmt.Errorf("download %s: unexpected status %s", url, res.Status)
	}
	content, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 1 && isHexChecksum(fields[0]) {
			return fields[0], nil
		}
		if len(fields) >= 2 && checksumLineMatchesFile(fields[1:], filename) {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("checksum for %s not found in %s", filename, url)
}

type missingChecksumManifestError struct {
	URL          string
	ChecksumType string
}

func (e missingChecksumManifestError) Error() string {
	return fmt.Sprintf("checksum manifest not found at %s; this version is not installable with required %s verification", e.URL, e.ChecksumType)
}

func checksumLineMatchesFile(fields []string, filename string) bool {
	for _, field := range fields {
		if filepath.Base(strings.TrimPrefix(field, "*")) == filename {
			return true
		}
	}
	return false
}

func isHexChecksum(value string) bool {
	if len(value) < 32 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func fileChecksum(path string, checksumType string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	switch strings.ToLower(checksumType) {
	case "sha1":
		hash := sha1.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	case "sha256", "":
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	case "sha512":
		hash := sha512.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hash.Sum(nil)), nil
	default:
		return "", fmt.Errorf("unsupported checksum type %q", checksumType)
	}
}

func specChecksumTypeFromURL(url string) string {
	switch {
	case strings.HasSuffix(url, ".sha512"):
		return "sha512"
	case strings.HasSuffix(url, ".sha256"):
		return "sha256"
	default:
		return "checksum"
	}
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
