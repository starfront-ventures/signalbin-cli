// Package selfupdate checks GitHub releases for a newer signalbin-cli build
// and replaces the currently running binary in place.
package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const releasesURL = "https://api.github.com/repos/starfront-ventures/signalbin-cli/releases/latest"

type Release struct {
	TagName string  `json:"tag_name"`
	HTMLURL string  `json:"html_url"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
}

// Latest fetches metadata for the newest published release.
func Latest(ctx context.Context) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("check latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("check latest release: %s: %s", resp.Status, string(body))
	}
	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	return &release, nil
}

// archiveName mirrors .goreleaser.yaml's archive name_template:
// signalbin_{os}_{arch}.tar.gz, or .zip on Windows.
func archiveName() string {
	format := "tar.gz"
	if runtime.GOOS == "windows" {
		format = "zip"
	}
	return fmt.Sprintf("signalbin_%s_%s.%s", runtime.GOOS, runtime.GOARCH, format)
}

func findAsset(assets []Asset, name string) (Asset, error) {
	for _, a := range assets {
		if a.Name == name {
			return a, nil
		}
	}
	return Asset{}, fmt.Errorf("no release asset named %s (this platform may not be published)", name)
}

// Apply downloads release's archive and checksums.txt, verifies the
// archive's sha256 against the published checksum, extracts the signalbin
// binary, and atomically replaces the currently running executable with it.
func Apply(ctx context.Context, release *Release) error {
	name := archiveName()
	asset, err := findAsset(release.Assets, name)
	if err != nil {
		return err
	}
	checksumsAsset, err := findAsset(release.Assets, "checksums.txt")
	if err != nil {
		return err
	}

	archiveBytes, err := download(ctx, asset.DownloadURL)
	if err != nil {
		return fmt.Errorf("download %s: %w", name, err)
	}
	checksums, err := download(ctx, checksumsAsset.DownloadURL)
	if err != nil {
		return fmt.Errorf("download checksums.txt: %w", err)
	}
	if err := verifyChecksum(archiveBytes, checksums, name); err != nil {
		return err
	}

	binaryName := "signalbin"
	if runtime.GOOS == "windows" {
		binaryName = "signalbin.exe"
	}
	binary, err := extractBinary(archiveBytes, name, binaryName)
	if err != nil {
		return fmt.Errorf("extract %s: %w", binaryName, err)
	}

	return replaceExecutable(binary)
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func verifyChecksum(archive, checksumsFile []byte, name string) error {
	sum := sha256.Sum256(archive)
	got := hex.EncodeToString(sum[:])
	for _, line := range strings.Split(string(checksumsFile), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != name {
			continue
		}
		if fields[0] != got {
			return fmt.Errorf("checksum mismatch for %s: got %s, want %s", name, got, fields[0])
		}
		return nil
	}
	return fmt.Errorf("no checksum entry found for %s", name)
}

func extractBinary(archiveBytes []byte, archiveName, binaryName string) ([]byte, error) {
	if strings.HasSuffix(archiveName, ".zip") {
		return extractFromZip(archiveBytes, binaryName)
	}
	return extractFromTarGz(archiveBytes, binaryName)
}

func extractFromTarGz(archiveBytes []byte, binaryName string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archiveBytes))
	if err != nil {
		return nil, err
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if header.Name == binaryName {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("%s not found in archive", binaryName)
}

func extractFromZip(archiveBytes []byte, binaryName string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name == binaryName {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer func() { _ = rc.Close() }()
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("%s not found in archive", binaryName)
}

// replaceExecutable writes binary to a temp file next to the running
// executable and swaps it in via rename, which is atomic on the same
// filesystem. The old binary is renamed aside first rather than removed
// outright, since Windows won't let a running exe be deleted or
// overwritten directly - only renamed.
func replaceExecutable(binary []byte) error {
	target, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running executable: %w", err)
	}
	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		return fmt.Errorf("resolve running executable: %w", err)
	}

	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".signalbin-update-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.Write(binary); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write new binary: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write new binary: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("chmod new binary: %w", err)
	}

	old := target + ".old"
	_ = os.Remove(old) // best-effort: a previous update's leftover
	if err := os.Rename(target, old); err != nil {
		return fmt.Errorf("move aside current binary: %w", err)
	}
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Rename(old, target) // best-effort restore so the install isn't left broken
		return fmt.Errorf("install new binary: %w", err)
	}
	_ = os.Remove(old) // best-effort - Windows may still hold this file open
	return nil
}
