package lpk

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LpkPackage struct {
	TempDir     string
	ManifestYml string
	PackageYml  string
	ContentTar  []byte
	IconPng     []byte
	ImageDir    string
	ExportsDir  string
}

func isZip(r io.ReaderAt, size int64) bool {
	if size < 4 {
		return false
	}
	var magic [4]byte
	r.ReadAt(magic[:], 0)
	return magic[0] == 0x50 && magic[1] == 0x4B && (magic[2] == 0x03 || magic[2] == 0x05 || magic[2] == 0x07)
}

func Extract(input string, log func(string, ...any)) (*LpkPackage, error) {
	log("opening LPK file: %s", input)

	f, err := os.Open(input)
	if err != nil {
		return nil, fmt.Errorf("open lpk: %w", err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat lpk: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "lpk2fpk-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	if isZip(f, fi.Size()) {
		log("detected ZIP format LPK")
		zr, err := zip.NewReader(f, fi.Size())
		if err != nil {
			os.RemoveAll(tmpDir)
			return nil, fmt.Errorf("open zip: %w", err)
		}
		if err := extractZip(zr, tmpDir, log); err != nil {
			os.RemoveAll(tmpDir)
			return nil, fmt.Errorf("extract zip: %w", err)
		}
	} else {
		log("detected TAR format LPK")
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			os.RemoveAll(tmpDir)
			return nil, fmt.Errorf("seek tar: %w", err)
		}
		if err := extractTar(f, tmpDir); err != nil {
			os.RemoveAll(tmpDir)
			return nil, fmt.Errorf("extract tar: %w", err)
		}
	}

	pkg := &LpkPackage{TempDir: tmpDir}
	if err := pkg.loadFiles(); err != nil {
		os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("load lpk: %w", err)
	}
	return pkg, nil
}

func extractZip(zr *zip.Reader, dir string, log func(string, ...any)) error {
	for _, f := range zr.File {
		clean := filepath.Clean(f.Name)
		if strings.Contains(clean, "..") {
			continue
		}
		target := filepath.Join(dir, clean)

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return fmt.Errorf("mkdir %s: %w", f.Name, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return fmt.Errorf("mkdir for %s: %w", f.Name, err)
		}

		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("open zip entry %s: %w", f.Name, err)
		}

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY, f.Mode())
		if err != nil {
			rc.Close()
			return fmt.Errorf("create %s: %w", f.Name, err)
		}

		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return fmt.Errorf("write %s: %w", f.Name, err)
		}
	}
	return nil
}

func extractTar(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar read: %w", err)
		}

		clean := filepath.Clean(hdr.Name)
		if strings.Contains(clean, "..") {
			continue
		}
		target := filepath.Join(dir, clean)

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return fmt.Errorf("mkdir %s: %w", hdr.Name, err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return fmt.Errorf("mkdir for %s: %w", hdr.Name, err)
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY, os.FileMode(hdr.Mode))
			if err != nil {
				return fmt.Errorf("create %s: %w", hdr.Name, err)
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return fmt.Errorf("write %s: %w", hdr.Name, err)
			}
			f.Close()
		}
	}
	return nil
}

func (p *LpkPackage) loadFiles() error {
	entries, err := os.ReadDir(p.TempDir)
	if err != nil {
		return fmt.Errorf("read temp dir: %w", err)
	}

	for _, e := range entries {
		name := e.Name()
		fpath := filepath.Join(p.TempDir, name)

		if e.IsDir() {
			switch name {
			case "images":
				p.ImageDir = fpath
			case "exports":
				p.ExportsDir = fpath
			}
			continue
		}

		switch name {
		case "manifest.yml":
			data, readErr := os.ReadFile(fpath)
			if readErr == nil {
				p.ManifestYml = string(data)
			}
		case "package.yml":
			data, readErr := os.ReadFile(fpath)
			if readErr == nil {
				p.PackageYml = string(data)
			}
		case "icon.png":
			data, readErr := os.ReadFile(fpath)
			if readErr == nil {
				p.IconPng = data
			}
		case "content.tar", "content.tar.gz":
			data, readErr := os.ReadFile(fpath)
			if readErr == nil {
				p.ContentTar = data
			}
		}
	}

	if p.ManifestYml == "" && p.PackageYml == "" {
		return fmt.Errorf("lpk missing manifest.yml or package.yml")
	}
	return nil
}

func ExtractContentTar(data []byte) (map[string][]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}

	r := io.Reader(bytes.NewReader(data))

	if len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b {
		gr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("gzip open content: %w", err)
		}
		defer gr.Close()
		r = gr
	}

	files := make(map[string][]byte)
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("content tar read: %w", err)
		}
		if hdr.Typeflag == tar.TypeReg {
			buf, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("content read %s: %w", hdr.Name, err)
			}
			files[filepath.Clean(hdr.Name)] = buf
		}
	}

	return files, nil
}
