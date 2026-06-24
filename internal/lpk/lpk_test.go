package lpk

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func makeTarFile(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, data := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name, Size: int64(len(data)), Mode: 0644, Typeflag: tar.TypeReg,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	return buf.Bytes()
}

func makeTarGzFile(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	tarData := makeTarFile(t, files)
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	gw.Write(tarData)
	gw.Close()
	return buf.Bytes()
}

func noopLog(_ string, _ ...any) {}

func TestExtractContentTar_RawTar(t *testing.T) {
	t.Parallel()

	files := map[string][]byte{
		"app/index.html":   []byte("<html>hello</html>"),
		"app/main.js":      []byte("console.log('hello');"),
		"data/config.json": []byte(`{"key": "value"}`),
	}
	tarData := makeTarFile(t, files)

	result, err := ExtractContentTar(tarData)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != len(files) {
		t.Fatalf("got %d files, want %d", len(result), len(files))
	}

	for name, want := range files {
		got, ok := result[name]
		if !ok {
			t.Errorf("missing file: %s", name)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("file %s: got %q, want %q", name, got, want)
		}
	}
}

func TestExtractContentTar_GzippedTar(t *testing.T) {
	t.Parallel()

	files := map[string][]byte{
		"app/index.html": []byte("<html>hello</html>"),
	}
	tarGzData := makeTarGzFile(t, files)

	result, err := ExtractContentTar(tarGzData)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != len(files) {
		t.Fatalf("got %d files, want %d", len(result), len(files))
	}

	got, ok := result["app/index.html"]
	if !ok {
		t.Fatal("missing app/index.html")
	}
	if !bytes.Equal(got, files["app/index.html"]) {
		t.Errorf("content: got %q, want %q", got, files["app/index.html"])
	}
}

func TestExtractContentTar_EmptyData(t *testing.T) {
	t.Parallel()

	result, err := ExtractContentTar(nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}

	result, err = ExtractContentTar([]byte{})
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestExtractContentTar_InvalidData(t *testing.T) {
	t.Parallel()

	_, err := ExtractContentTar([]byte("not a tar file"))
	if err == nil {
		t.Error("expected error for invalid tar data")
	}
}

func TestExtractContentTar_EmptyTar(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.Close()

	result, err := ExtractContentTar(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestExtractContentTar_OnlyDirectories(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.WriteHeader(&tar.Header{Name: "app/", Typeflag: tar.TypeDir, Mode: 0755})
	tw.WriteHeader(&tar.Header{Name: "app/sub/", Typeflag: tar.TypeDir, Mode: 0755})
	tw.Close()

	result, err := ExtractContentTar(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestLpkPackage_LoadFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	files := map[string]string{
		"manifest.yml":   "application:\n  image: test:latest\n",
		"package.yml":    "package: cloud.test.app\n",
		"icon.png":       "fake-png-data",
		"content.tar.gz": "fake-content",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	pkg := &LpkPackage{TempDir: dir}
	if err := pkg.loadFiles(); err != nil {
		t.Fatal(err)
	}

	if pkg.ManifestYml != files["manifest.yml"] {
		t.Errorf("ManifestYml = %q, want %q", pkg.ManifestYml, files["manifest.yml"])
	}
	if pkg.PackageYml != files["package.yml"] {
		t.Errorf("PackageYml = %q, want %q", pkg.PackageYml, files["package.yml"])
	}
	if string(pkg.IconPng) != files["icon.png"] {
		t.Errorf("IconPng = %q, want %q", pkg.IconPng, files["icon.png"])
	}
	if string(pkg.ContentTar) != files["content.tar.gz"] {
		t.Errorf("ContentTar = %q, want %q", pkg.ContentTar, files["content.tar.gz"])
	}
}

func TestLpkPackage_LoadFiles_Minimal(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.yml"), []byte("package: test"), 0644); err != nil {
		t.Fatal(err)
	}

	pkg := &LpkPackage{TempDir: dir}
	if err := pkg.loadFiles(); err != nil {
		t.Fatal(err)
	}

	if pkg.ManifestYml != "package: test" {
		t.Errorf("ManifestYml = %q, want %q", pkg.ManifestYml, "package: test")
	}
}

func TestLpkPackage_LoadFiles_NoManifest(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "somefile.txt"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	pkg := &LpkPackage{TempDir: dir}
	err := pkg.loadFiles()
	if err == nil {
		t.Fatal("expected error for missing manifest")
	}
}

func TestLpkPackage_LoadFiles_ImageAndExportsDirs(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "images"), 0755)
	os.MkdirAll(filepath.Join(dir, "exports"), 0755)
	os.WriteFile(filepath.Join(dir, "manifest.yml"), []byte("package: test"), 0644)
	os.WriteFile(filepath.Join(dir, "images", "logo.png"), []byte("img"), 0644)

	pkg := &LpkPackage{TempDir: dir}
	if err := pkg.loadFiles(); err != nil {
		t.Fatal(err)
	}

	if pkg.ImageDir != filepath.Join(dir, "images") {
		t.Errorf("ImageDir = %q, want %q", pkg.ImageDir, filepath.Join(dir, "images"))
	}
	if pkg.ExportsDir != filepath.Join(dir, "exports") {
		t.Errorf("ExportsDir = %q, want %q", pkg.ExportsDir, filepath.Join(dir, "exports"))
	}
}

func TestExtractTar(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	files := map[string][]byte{
		"manifest.yml":       []byte("package: test"),
		"app/index.html":     []byte("hello"),
		"dir/nested/file.txt": []byte("nested"),
	}
	tarData := makeTarFile(t, files)

	if err := extractTar(bytes.NewReader(tarData), dir); err != nil {
		t.Fatal(err)
	}

	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("read %s: %v", name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("file %s: got %q, want %q", name, got, want)
		}
	}
}

func TestExtractTar_SkipPathTraversal(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	files := map[string][]byte{
		"safe.txt":         []byte("safe"),
		"../outside.txt":   []byte("should not be written"),
		"sub/../../evil.txt": []byte("evil"),
	}
	tarData := makeTarFile(t, files)

	if err := extractTar(bytes.NewReader(tarData), dir); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, "outside.txt")); err == nil {
		t.Error("outside.txt was written despite path traversal")
	}
	if _, err := os.Stat(filepath.Join(dir, "safe.txt")); err != nil {
		t.Error("safe.txt was not written")
	}
}

func TestExtractTar_EmptyArchive(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.Close()

	if err := extractTar(bytes.NewReader(buf.Bytes()), dir); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expected empty dir, got %d entries", len(entries))
	}
}

func TestExtract(t *testing.T) {
	t.Parallel()

	t.Run("tar format", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		files := map[string][]byte{
			"manifest.yml": []byte("package: test"),
		}
		tarData := makeTarFile(t, files)
		lpkPath := filepath.Join(dir, "test.lpk")
		if err := os.WriteFile(lpkPath, tarData, 0644); err != nil {
			t.Fatal(err)
		}

		pkg, err := Extract(lpkPath, noopLog)
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(pkg.TempDir)

		if pkg.ManifestYml != "package: test" {
			t.Errorf("got %q, want %q", pkg.ManifestYml, "package: test")
		}
	})

	t.Run("zip format returns error", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		lpkPath := filepath.Join(dir, "test.lpk")

		zipData := []byte{0x50, 0x4B, 0x03, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
		if err := os.WriteFile(lpkPath, zipData, 0644); err != nil {
			t.Fatal(err)
		}

		_, err := Extract(lpkPath, noopLog)
		if err == nil {
			t.Fatal("expected error for ZIP format")
		}
	})

	t.Run("invalid file returns error", func(t *testing.T) {
		t.Parallel()
		_, err := Extract("/nonexistent/file.lpk", noopLog)
		if err == nil {
			t.Fatal("expected error for nonexistent file")
		}
	})
}

func TestContentTarGzDetection(t *testing.T) {
	t.Parallel()

	content := map[string][]byte{
		"file.txt": []byte("hello gz world"),
	}
	tarGzData := makeTarGzFile(t, content)

	result, err := ExtractContentTar(tarGzData)
	if err != nil {
		t.Fatal(err)
	}

	if string(result["file.txt"]) != "hello gz world" {
		t.Errorf("got %q, want %q", result["file.txt"], "hello gz world")
	}

	tarData := makeTarFile(t, content)
	result, err = ExtractContentTar(tarData)
	if err != nil {
		t.Fatal(err)
	}

	if string(result["file.txt"]) != "hello gz world" {
		t.Errorf("got %q, want %q", result["file.txt"], "hello gz world")
	}
}

func TestLoadFiles_ContentTarVariants(t *testing.T) {
	t.Parallel()

	t.Run("content.tar", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "manifest.yml"), []byte("package: test"), 0644)
		os.WriteFile(filepath.Join(dir, "content.tar"), []byte("raw-tar-data"), 0644)

		pkg := &LpkPackage{TempDir: dir}
		if err := pkg.loadFiles(); err != nil {
			t.Fatal(err)
		}
		if string(pkg.ContentTar) != "raw-tar-data" {
			t.Errorf("got %q, want %q", pkg.ContentTar, "raw-tar-data")
		}
	})

	t.Run("content.tar.gz", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "manifest.yml"), []byte("package: test"), 0644)
		os.WriteFile(filepath.Join(dir, "content.tar.gz"), []byte("gzipped-tar-data"), 0644)

		pkg := &LpkPackage{TempDir: dir}
		if err := pkg.loadFiles(); err != nil {
			t.Fatal(err)
		}
		if string(pkg.ContentTar) != "gzipped-tar-data" {
			t.Errorf("got %q, want %q", pkg.ContentTar, "gzipped-tar-data")
		}
	})
}
