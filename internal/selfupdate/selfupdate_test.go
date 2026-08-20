package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func buildTarGz(t *testing.T, name string, contents []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(contents)), Mode: 0o755}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildZip(t *testing.T, name string, contents []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractFromTarGz(t *testing.T) {
	archive := buildTarGz(t, "signalbin", []byte("fake binary bytes"))
	got, err := extractFromTarGz(archive, "signalbin")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "fake binary bytes" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractFromTarGzMissingFile(t *testing.T) {
	archive := buildTarGz(t, "something-else", []byte("data"))
	if _, err := extractFromTarGz(archive, "signalbin"); err == nil {
		t.Fatal("expected an error when the named file is absent")
	}
}

func TestExtractFromZip(t *testing.T) {
	archive := buildZip(t, "signalbin.exe", []byte("fake windows binary"))
	got, err := extractFromZip(archive, "signalbin.exe")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "fake windows binary" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractBinaryDispatchesOnArchiveName(t *testing.T) {
	tarArchive := buildTarGz(t, "signalbin", []byte("unix"))
	got, err := extractBinary(tarArchive, "signalbin_linux_amd64.tar.gz", "signalbin")
	if err != nil || string(got) != "unix" {
		t.Fatalf("tar.gz dispatch: got %q, err %v", got, err)
	}

	zipArchive := buildZip(t, "signalbin.exe", []byte("windows"))
	got, err = extractBinary(zipArchive, "signalbin_windows_amd64.zip", "signalbin.exe")
	if err != nil || string(got) != "windows" {
		t.Fatalf("zip dispatch: got %q, err %v", got, err)
	}
}

func TestVerifyChecksum(t *testing.T) {
	archive := []byte("archive contents")
	sum := sha256.Sum256(archive)
	checksums := []byte(hex.EncodeToString(sum[:]) + "  signalbin_linux_amd64.tar.gz\n" +
		"deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef  signalbin_darwin_amd64.tar.gz\n")

	if err := verifyChecksum(archive, checksums, "signalbin_linux_amd64.tar.gz"); err != nil {
		t.Fatalf("expected checksum to verify, got %v", err)
	}
}

func TestVerifyChecksumMismatch(t *testing.T) {
	archive := []byte("archive contents")
	checksums := []byte("deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef  signalbin_linux_amd64.tar.gz\n")

	if err := verifyChecksum(archive, checksums, "signalbin_linux_amd64.tar.gz"); err == nil {
		t.Fatal("expected a checksum mismatch error")
	}
}

func TestVerifyChecksumMissingEntry(t *testing.T) {
	archive := []byte("archive contents")
	checksums := []byte("deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef  signalbin_darwin_amd64.tar.gz\n")

	if err := verifyChecksum(archive, checksums, "signalbin_linux_amd64.tar.gz"); err == nil {
		t.Fatal("expected an error when no checksum entry matches the archive name")
	}
}

func TestFindAssetMissing(t *testing.T) {
	if _, err := findAsset(nil, "signalbin_linux_amd64.tar.gz"); err == nil {
		t.Fatal("expected an error for an empty asset list")
	}
}
