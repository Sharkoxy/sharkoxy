package main

import (
	"archive/zip"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// CI appends the exact official sing-box release zip whose SHA-256 is verified there and pinned below
// (SINGBOX_SHA256 in .github/workflows/build.yml, coreSHA256 in core.go). Keep all three in sync.
const bundledZipSHA256 = "99185d75d314a07dbba4a130c8ad986cbeb629a07927975636b341ca61f991df"

// A tampered installer could carry a different zip and install a different program as sing-box.exe.
// Hash everything after the PE image first; an empty string means there is no bundled engine.
func trailerSHA256(self string) (string, error) {
	end, err := peEnd(self)
	if err != nil {
		return "", err
	}
	f, err := os.Open(self)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() <= end {
		return "", nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, end, st.Size()-end)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Bound the unpacked size too, so even a corrupt/tampered archive cannot fill the disk.
const maxBundledFile = 128 << 20
const maxBundledTotal = 256 << 20

// The "full" installer is Sharkoxy-Setup.exe with the official sing-box release zip appended to it
// (copy /b Sharkoxy-Setup.exe + sing-box-...-windows-amd64.zip Sharkoxy-Setup-Full.exe).
// A zip can be read from the end of a file, so the exe still runs and still finds its zip.

// peEnd returns where the executable itself ends, i.e. the start of any appended data.
func peEnd(path string) (int64, error) {
	f, err := pe.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	var end int64
	for _, s := range f.Sections {
		if e := int64(s.Offset) + int64(s.Size); e > end {
			end = e
		}
	}
	return end, nil
}

// extractTrailer unpacks every file of an appended zip (flattened) into dir.
// It reports whether sing-box.exe was among them. No appended zip is not an error.
func extractTrailer(self, dir string) (bool, error) {
	f, err := os.Open(self)
	if err != nil {
		return false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	zr, err := zip.NewReader(f, st.Size())
	if err != nil {
		if errors.Is(err, zip.ErrFormat) {
			return false, nil
		}
		return false, err
	}
	found := false
	var total uint64
	for _, e := range zr.File {
		if e.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(e.Name)
		if base == "." || base == ".." || strings.ContainsAny(base, `/\:`) {
			continue
		}
		if e.UncompressedSize64 > maxBundledFile || total+e.UncompressedSize64 > maxBundledTotal {
			return found, errors.New("bundled archive is too large")
		}
		total += e.UncompressedSize64
		rc, err := e.Open()
		if err != nil {
			return found, err
		}
		out, err := os.OpenFile(filepath.Join(dir, base), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return found, err
		}
		n, err := io.CopyN(out, rc, maxBundledFile+1)
		rc.Close()
		out.Close()
		if err != nil && !errors.Is(err, io.EOF) {
			return found, err
		}
		if n > maxBundledFile {
			return found, errors.New("bundled archive is too large")
		}
		if strings.EqualFold(base, "sing-box.exe") {
			found = true
		}
	}
	return found, nil
}

// copyExeOnly copies the executable without any appended zip (used for Uninstall.exe).
func copyExeOnly(src, dst string) error {
	end, err := peEnd(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, io.NewSectionReader(in, 0, end))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
