package builder

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ply20071108/lpk2fpk/internal/lpk"
	"github.com/ply20071108/lpk2fpk/internal/manifest"
)

func noopLog(_ string, _ ...any) {}


func TestFirstNonEmpty(t *testing.T) {
	t.Parallel()

	t.Run("returns first non-zero", func(t *testing.T) {
		t.Parallel()
		if got := firstNonEmpty("", "b", "c"); got != "b" {
			t.Errorf("got %q, want %q", got, "b")
		}
	})

	t.Run("all empty returns zero", func(t *testing.T) {
		t.Parallel()
		if got := firstNonEmpty("", "", ""); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("first is non-empty", func(t *testing.T) {
		t.Parallel()
		if got := firstNonEmpty("a", "b"); got != "a" {
			t.Errorf("got %q, want %q", got, "a")
		}
	})

	t.Run("works with ints", func(t *testing.T) {
		t.Parallel()
		if got := firstNonEmpty(0, 0, 3, 5); got != 3 {
			t.Errorf("got %d, want %d", got, 3)
		}
	})
}

func TestEscapeJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"simple", "simple"},
		{"has \"quotes\"", "has \\\"quotes\\\""},
		{"has \\backslash\\", "has \\\\backslash\\\\"},
		{"has\nnewline", "has\\nnewline"},
		{"has\rtab", "has\\rtab"},
		{"has\ttab", "has\\ttab"},
		{"mixed\n\"tabs\"\tand", "mixed\\n\\\"tabs\\\"\\tand"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			got := escapeJSON(tt.input)
			if got != tt.want {
				t.Errorf("escapeJSON(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestWriteManifest(t *testing.T) {
	t.Parallel()

	t.Run("docker app", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage: "myapp:latest", Version: "1.0", Name: "MyApp",
			Desc: "An app", Author: "Me", Homepage: "https://example.com",
			MinOSVer: "2.0",
		}

		if err := writeManifest(dir, meta, "myapp", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "manifest"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "appname=myapp") {
			t.Errorf("missing appname, got: %s", content)
		}
		if !strings.Contains(content, "version=1.0") {
			t.Errorf("missing version, got: %s", content)
		}
		if !strings.Contains(content, "display_name=MyApp") {
			t.Errorf("missing display_name, got: %s", content)
		}
		if !strings.Contains(content, "desc=An app") {
			t.Errorf("missing desc, got: %s", content)
		}
		if !strings.Contains(content, "platform=all") {
			t.Errorf("expected platform=all for docker, got: %s", content)
		}
		if !strings.Contains(content, "maintainer=Me") {
			t.Errorf("missing maintainer, got: %s", content)
		}
		if !strings.Contains(content, "maintainer_url=https://example.com") {
			t.Errorf("missing maintainer_url, got: %s", content)
		}
		if !strings.Contains(content, "os_min_version=2.0") {
			t.Errorf("missing os_min_version, got: %s", content)
		}
		if !strings.Contains(content, "checkport=false") {
			t.Errorf("missing checkport=false, got: %s", content)
		}
		if !strings.Contains(content, "desktop_applaunchname=myapp.main") {
			t.Errorf("missing applaunchname, got: %s", content)
		}
	})

	t.Run("non-docker app", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			Version: "1.0", Name: "App", Desc: "desc",
			Ingress: []manifest.IngressDef{{Port: 3000}},
		}

		if err := writeManifest(dir, meta, "app", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "manifest"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "platform=x86") {
			t.Errorf("expected platform=x86, got: %s", content)
		}
		if !strings.Contains(content, "service_port=3000") {
			t.Errorf("missing service_port, got: %s", content)
		}
		if strings.Contains(content, "checkport=false") {
			t.Errorf("unexpected checkport=false for non-docker, got: %s", content)
		}
	})
}

func TestWriteAppContent(t *testing.T) {
	t.Parallel()

	t.Run("writes content files", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		os.MkdirAll(appDir, 0755)

		contentFiles := map[string][]byte{
			"index.html": []byte("<html>hello</html>"),
			"js/app.js":  []byte("console.log('hi');"),
		}

		if err := writeAppContent(appDir, contentFiles, &lpk.LpkPackage{}, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(appDir, "content", "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "<html>hello</html>" {
			t.Errorf("got %q", string(data))
		}

		data, err = os.ReadFile(filepath.Join(appDir, "content", "js", "app.js"))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "console.log('hi');" {
			t.Errorf("got %q", string(data))
		}
	})

	t.Run("nil content files is noop", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		os.MkdirAll(appDir, 0755)

		if err := writeAppContent(appDir, nil, &lpk.LpkPackage{}, noopLog); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("copies exports dir", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		os.MkdirAll(appDir, 0755)
		exportsDir := filepath.Join(dir, "exports-src")
		os.MkdirAll(exportsDir, 0755)
		writeReadFile(t, filepath.Join(exportsDir, "export.txt"), []byte("export-data"))

		pkg := &lpk.LpkPackage{ExportsDir: exportsDir}

		if err := writeAppContent(appDir, nil, pkg, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(appDir, "exports", "export.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "export-data" {
			t.Errorf("got %q, want %q", string(data), "export-data")
		}
	})

	t.Run("skips dir entries in content files", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		os.MkdirAll(appDir, 0755)

		contentFiles := map[string][]byte{
			"subdir/": nil,
			"file.txt": []byte("data"),
		}

		if err := writeAppContent(appDir, contentFiles, &lpk.LpkPackage{}, noopLog); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(filepath.Join(appDir, "content", "file.txt")); err != nil {
			t.Errorf("file.txt should exist: %v", err)
		}
	})
}

func TestWriteEntryConfig(t *testing.T) {
	t.Parallel()

	t.Run("with entries from manifest", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			Name: "TestApp", AppImage: "test:latest",
			Entries: []manifest.EntryDef{
				{ID: "main", Title: "Main", Path: "/"},
				{ID: "admin", Title: "Admin", Path: "/admin"},
			},
		}

		if err := writeEntryConfig(dir, meta, "testapp", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "config"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, `"title": "Main"`) {
			t.Errorf("missing Main title, got: %s", content)
		}
		if !strings.Contains(content, `"title": "Admin"`) {
			t.Errorf("missing Admin title, got: %s", content)
		}
		if !strings.Contains(content, `"url": "/"`) {
			t.Errorf("missing / url, got: %s", content)
		}
		if !strings.Contains(content, `"protocol": "http"`) {
			t.Errorf("missing http protocol, got: %s", content)
		}
		if !strings.Contains(content, `"testapp.main"`) {
			t.Errorf("missing entry id, got: %s", content)
		}
	})

	t.Run("no entries adds default", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{Name: "App"}

		if err := writeEntryConfig(dir, meta, "app", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "config"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, `"app.main"`) {
			t.Errorf("missing default entry, got: %s", content)
		}
		if !strings.Contains(content, `"title": "App"`) {
			t.Errorf("missing App title, got: %s", content)
		}
	})

	t.Run("non-docker no protocol field", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			Name: "App",
			Entries: []manifest.EntryDef{
				{ID: "main", Title: "Main", Path: "/"},
			},
		}

		if err := writeEntryConfig(dir, meta, "app", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "config"))
		if err != nil {
			t.Fatal(err)
		}

		if strings.Contains(string(data), `"protocol"`) {
			t.Errorf("unexpected protocol for non-docker app, got: %s", data)
		}
	})
}

func TestWriteCmdScripts(t *testing.T) {
	t.Parallel()

	t.Run("docker mode", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{AppImage: "test:latest"}

		if err := writeCmdScripts(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "main"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "docker compose") {
			t.Errorf("expected docker compose script, got: %s", content)
		}
	})

	t.Run("non-docker mode", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeCmdScripts(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "main"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if strings.Contains(content, "docker compose") {
			t.Errorf("unexpected docker content, got: %s", content)
		}
		if !strings.Contains(content, "start.sh") {
			t.Errorf("expected start.sh reference, got: %s", content)
		}
	})

	t.Run("all scripts created", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeCmdScripts(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{"main", "install_init", "install_callback", "uninstall_init", "uninstall_callback", "upgrade_init", "upgrade_callback", "config_init", "config_callback"} {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err != nil {
				t.Errorf("missing script: %s", name)
			}
		}
	})

	t.Run("uninstall_callback handles DELETE_DATA", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeCmdScripts(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "uninstall_callback"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "DELETE_DATA") {
			t.Errorf("expected DELETE_DATA handling, got: %s", data)
		}
	})
}

func TestWriteConfig(t *testing.T) {
	t.Parallel()

	t.Run("docker app writes docker resource", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{AppImage: "test:latest"}

		if err := writeConfig(dir, meta, "myapp", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "resource"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "docker-project") {
			t.Errorf("expected docker-project, got: %s", content)
		}
		if !strings.Contains(content, "myapp-stack") {
			t.Errorf("expected myapp-stack, got: %s", content)
		}
	})

	t.Run("non-docker writes data-share resource", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeConfig(dir, meta, "app", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "resource"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "data-share") {
			t.Errorf("expected data-share, got: %s", data)
		}
	})

	t.Run("privilege file written", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeConfig(dir, meta, "app", noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "privilege"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "username") {
			t.Errorf("expected privilege file, got: %s", data)
		}
	})
}

func TestWriteIcons(t *testing.T) {
	t.Parallel()

	t.Run("with icon writes all sizes", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		iconData := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x01, 0x02, 0x03}
		pkg := &lpk.LpkPackage{IconPng: iconData}

		if err := writeIcons(dir, pkg, noopLog); err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{"ICON.PNG", "ICON_256.PNG"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("missing %s: %v", name, err)
				continue
			}
			if !bytes.Equal(data, iconData) {
				t.Errorf("%s content mismatch", name)
			}
		}

		for _, name := range []string{"icon_64.png", "icon_256.png"} {
			data, err := os.ReadFile(filepath.Join(dir, "app", "ui", "images", name))
			if err != nil {
				t.Errorf("missing app/ui/images/%s: %v", name, err)
				continue
			}
			if !bytes.Equal(data, iconData) {
				t.Errorf("app/ui/images/%s content mismatch", name)
			}
		}
	})

	t.Run("without icon writes placeholders", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		pkg := &lpk.LpkPackage{}

		if err := writeIcons(dir, pkg, noopLog); err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{"ICON.PNG", "ICON_256.PNG"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("missing %s: %v", name, err)
				continue
			}
			if len(data) != 137 {
				t.Errorf("%s: got %d bytes, want 137", name, len(data))
			}
		}
	})
}

func TestWriteLicense(t *testing.T) {
	t.Parallel()

	t.Run("with full metadata", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			License: "Apache-2.0", Homepage: "https://example.com", Author: "Test",
		}

		if err := writeLicense(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "License: Apache-2.0") {
			t.Errorf("missing license, got: %s", content)
		}
		if !strings.Contains(content, "Homepage: https://example.com") {
			t.Errorf("missing homepage, got: %s", content)
		}
		if !strings.Contains(content, "Author: Test") {
			t.Errorf("missing author, got: %s", content)
		}
	})

	t.Run("empty metadata defaults to MIT", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeLicense(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "License: MIT") {
			t.Errorf("expected MIT default, got: %s", data)
		}
	})
}

func TestWriteWizard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	if err := writeWizard(dir, noopLog); err != nil {
		t.Fatal(err)
	}

	for _, w := range []string{"install", "uninstall", "upgrade", "config"} {
		path := filepath.Join(dir, w)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("missing wizard dir %s: %v", w, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", path)
		}
	}
}

func readTarGz(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()

	result := make(map[string][]byte)
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		buf, _ := io.ReadAll(tr)
		result[hdr.Name] = buf
	}
	return result
}

func writeReadFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func mkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func TestBuildAppTgz(t *testing.T) {
	t.Parallel()

	t.Run("empty dir creates minimal tgz", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		os.MkdirAll(appDir, 0755)

		if err := buildAppTgz(appDir, dir, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "app.tgz"))
		if err != nil {
			t.Fatal(err)
		}

		files := readTarGz(t, data)
		if len(files) != 0 {
			t.Errorf("expected empty tgz, got %d files", len(files))
		}
	})

	t.Run("packs subdirectories", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		appDir := filepath.Join(dir, "app")
		mkdirAll(t, filepath.Join(appDir, "ui"))
		mkdirAll(t, filepath.Join(appDir, "docker"))
		writeReadFile(t, filepath.Join(appDir, "ui", "config"), []byte("config-data"))
		writeReadFile(t, filepath.Join(appDir, "docker", "compose.yaml"), []byte("compose-data"))

		if err := buildAppTgz(appDir, dir, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "app.tgz"))
		if err != nil {
			t.Fatal(err)
		}

		files := readTarGz(t, data)
		if len(files) < 2 {
			t.Fatalf("got %d files, want at least 2", len(files))
		}

		if string(files["ui/config"]) != "config-data" {
			t.Errorf("ui/config = %q, want %q", files["ui/config"], "config-data")
		}
		if string(files["docker/compose.yaml"]) != "compose-data" {
			t.Errorf("docker/compose.yaml = %q, want %q", files["docker/compose.yaml"], "compose-data")
		}
	})
}

func TestAddFileToTar(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeReadFile(t, filepath.Join(dir, "test.txt"), []byte("hello world"))

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	if err := addFileToTar(tw, filepath.Join(dir, "test.txt"), "archived/test.txt", noopLog); err != nil {
		t.Fatal(err)
	}
	tw.Close()

	tr := tar.NewReader(&buf)
	hdr, err := tr.Next()
	if err != nil {
		t.Fatal(err)
	}

	if hdr.Name != "archived/test.txt" {
		t.Errorf("name = %q, want %q", hdr.Name, "archived/test.txt")
	}

	data, _ := io.ReadAll(tr)
	if string(data) != "hello world" {
		t.Errorf("content = %q, want %q", data, "hello world")
	}
}

func TestAddFileToTar_NotExist(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	if err := addFileToTar(tw, "/nonexistent/file", "skip.txt", noopLog); err != nil {
		t.Fatal("expected nil for nonexistent file, got:", err)
	}
	tw.Close()
}

func TestAddDirToTar(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeReadFile(t, filepath.Join(dir, "script.sh"), []byte("#!/bin/bash\necho hi"))
	writeReadFile(t, filepath.Join(dir, "data.txt"), []byte("data"))
	mkdirAll(t, filepath.Join(dir, "sub"))
	writeReadFile(t, filepath.Join(dir, "sub", "nested.txt"), []byte("nested"))

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	if err := addDirToTar(tw, dir, "cmd"); err != nil {
		t.Fatal(err)
	}
	tw.Close()

	tr := tar.NewReader(&buf)
	files := make(map[string][]byte)
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		data, _ := io.ReadAll(tr)
		files[hdr.Name] = data
	}

	if string(files["cmd/script.sh"]) != "#!/bin/bash\necho hi" {
		t.Errorf("script content mismatch")
	}
	if string(files["cmd/data.txt"]) != "data" {
		t.Errorf("data content mismatch")
	}
	if _, ok := files["cmd/sub/"]; !ok {
		t.Errorf("expected cmd/sub/ dir entry")
	}
}

func TestAddDirToTar_NotExist(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	if err := addDirToTar(tw, "/nonexistent/dir", "skip"); err != nil {
		t.Fatal("expected nil for nonexistent dir, got:", err)
	}
	tw.Close()
}

func TestAddFileToTar_ReadDirAsFileError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	subDir := filepath.Join(dir, "subdir")
	os.MkdirAll(subDir, 0755)

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	err := addFileToTar(tw, subDir, "should-fail.txt", noopLog)
	if err == nil {
		t.Fatal("expected error for reading a directory as file")
	}
	tw.Close()
}

func TestBuild_EmptyContentFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	meta := &manifest.ManifestMeta{
		Package: "test.app", Version: "1.0", Name: "App",
		Entries: []manifest.EntryDef{{ID: "main", Title: "Main", Path: "/"}},
		Ingress: []manifest.IngressDef{{Port: 8080}},
	}

	pkg := &lpk.LpkPackage{}
	if err := Build(dir, meta, map[string][]byte{}, pkg, noopLog); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.tgz")); err != nil {
		t.Errorf("app.tgz not created: %v", err)
	}
}

func TestWriteIcon_PlaceholderOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pkg := &lpk.LpkPackage{}

	if err := writeIcons(dir, pkg, noopLog); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"ICON.PNG", "ICON_256.PNG"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("missing %s: %v", name, err)
			continue
		}
		if len(data) != 137 {
			t.Errorf("%s: got %d bytes, want 137", name, len(data))
		}
		if data[0] != 0x89 || data[1] != 0x50 || data[2] != 0x4E || data[3] != 0x47 {
			t.Errorf("%s: missing PNG magic bytes", name)
		}
	}
}

func TestWriteWizard_AllDirsCreated(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	if err := writeWizard(dir, noopLog); err != nil {
		t.Fatal(err)
	}

	for _, w := range []string{"install", "uninstall", "upgrade", "config"} {
		path := filepath.Join(dir, w)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("missing wizard dir %s: %v", w, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", path)
		}
	}
}

func TestBuildAppTgz_MinimalContent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	appDir := filepath.Join(dir, "app")
	os.MkdirAll(appDir, 0755)
	writeReadFile(t, filepath.Join(appDir, "single.txt"), []byte("single-file"))

	if err := buildAppTgz(appDir, dir, noopLog); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "app.tgz"))
	if err != nil {
		t.Fatal(err)
	}

	files := readTarGz(t, data)
	if string(files["single.txt"]) != "single-file" {
		t.Errorf("got %q, want %q", files["single.txt"], "single-file")
	}
}

func TestBuildAppTgz_ErrorWalk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	appDir := filepath.Join(dir, "nonexistent-app")

	if err := buildAppTgz(appDir, dir, noopLog); err == nil {
		t.Fatal("expected error for nonexistent app dir")
	}
}

func TestWriteFPK_MissingManifest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mkdirAll(t, filepath.Join(dir, "cmd"))
	mkdirAll(t, filepath.Join(dir, "config"))
	mkdirAll(t, filepath.Join(dir, "wizard", "install"))
	writeReadFile(t, filepath.Join(dir, "app.tgz"), []byte("data"))
	outputPath := filepath.Join(dir, "nomanifest.fpk")

	if err := WriteFPK(dir, outputPath, noopLog); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outputPath); err != nil {
		t.Errorf("output not created: %v", err)
	}
}

func TestWriteDockerCompose(t *testing.T) {
	t.Parallel()

	t.Run("no docker image skips", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yaml")); !os.IsNotExist(err) {
			t.Error("docker-compose.yaml should not exist")
		}
	})

	t.Run("basic docker compose", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage: "myapp:latest",
			EnvVars:  []string{"FOO=bar", "BAZ=qux"},
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "image: myapp:latest") {
			t.Errorf("missing image, got: %s", content)
		}
		if !strings.Contains(content, "FOO") || !strings.Contains(content, "BAZ") {
			t.Errorf("missing env vars, got: %s", content)
		}
	})

	t.Run("with services and healthcheck", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()

		entrypoint := "/init.sh"
		meta := &manifest.ManifestMeta{
			AppImage: "app:latest",
			Services: map[string]manifest.ServiceDef{
				"db": {
					Image:    "postgres:15",
					Command:  "postgres -c max_connections=200",
					User:     "postgres",
					ShmSize:  "256m",
					Init:     true,
					Workdir:  "/var/lib/postgresql",
					Binds:    []string{"/lzcapp/var/data:/var/lib/postgresql/data"},
					Tmpfs:    []string{"/tmp"},
					Entrypoint: &entrypoint,
					HealthCheck: &manifest.HealthCheckDef{
						Test:        []string{"CMD-SHELL", "pg_isready"},
						Interval:    "30s",
						Timeout:     "10s",
						Retries:     5,
						StartPeriod: "60s",
					},
				},
			},
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "db:") {
			t.Errorf("missing db service, got: %s", content)
		}
		if !strings.Contains(content, "image: postgres:15") {
			t.Errorf("missing db image, got: %s", content)
		}
		if !strings.Contains(content, "user: \"postgres\"") {
			t.Errorf("missing user, got: %s", content)
		}
		if !strings.Contains(content, "init: true") {
			t.Errorf("missing init, got: %s", content)
		}
		if !strings.Contains(content, "CMD-SHELL") {
			t.Errorf("missing healthcheck test, got: %s", content)
		}
		if !strings.Contains(content, "interval: 30s") {
			t.Errorf("missing interval, got: %s", content)
		}
		if !strings.Contains(content, "db-data:/var/lib/postgresql/data") {
			t.Errorf("missing bind, got: %s", content)
		}
	})

	t.Run("with accel devices", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage: "app:latest",
			GPUAccel: true,
			USBAccel: true,
			KVMAccel: true,
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "/dev/dri") {
			t.Errorf("missing gpu device, got: %s", content)
		}
		if !strings.Contains(content, "/dev/bus/usb") {
			t.Errorf("missing usb device, got: %s", content)
		}
		if !strings.Contains(content, "/dev/kvm") {
			t.Errorf("missing kvm device, got: %s", content)
		}
	})

	t.Run("with depends_on", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage:  "app:latest",
			DependsOn: []string{"db", "redis"},
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "depends_on") {
			t.Errorf("expected depends_on, got: %s", data)
		}
	})

	t.Run("with healthcheck test_url", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage: "app:latest",
			HealthCk: &manifest.HealthCheckDef{
				TestURL:     "http://localhost:8080/health",
				StartPeriod: "10s",
				Interval:    "30s",
				Timeout:     "5s",
				Retries:     3,
			},
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		content := string(data)
		if !strings.Contains(content, "wget") {
			t.Errorf("expected wget test, got: %s", content)
		}
		if !strings.Contains(content, "start_period: 10s") {
			t.Errorf("missing start_period, got: %s", content)
		}
		if !strings.Contains(content, "retries: 3") {
			t.Errorf("missing retries, got: %s", content)
		}
	})

	t.Run("disabled healthcheck omits block", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		meta := &manifest.ManifestMeta{
			AppImage: "app:latest",
			HealthCk: &manifest.HealthCheckDef{Disable: true},
		}

		if err := writeDockerCompose(dir, meta, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
		if err != nil {
			t.Fatal(err)
		}

		if strings.Contains(string(data), "healthcheck") {
			t.Errorf("unexpected healthcheck when disabled, got: %s", data)
		}
	})
}

func TestWriteFPK(t *testing.T) {
	t.Parallel()

	setupBuildDir := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		writeReadFile(t, filepath.Join(dir, "manifest"), []byte("appname=test"))
		writeReadFile(t, filepath.Join(dir, "ICON.PNG"), []byte("icon"))
		writeReadFile(t, filepath.Join(dir, "ICON_256.PNG"), []byte("icon256"))
		writeReadFile(t, filepath.Join(dir, "LICENSE"), []byte("MIT"))
		writeReadFile(t, filepath.Join(dir, "app.tgz"), []byte("app-tgz-data"))

		mkdirAll(t, filepath.Join(dir, "cmd"))
		writeReadFile(t, filepath.Join(dir, "cmd", "main"), []byte("#!/bin/bash\nexit 0"))
		mkdirAll(t, filepath.Join(dir, "config"))
		writeReadFile(t, filepath.Join(dir, "config", "resource"), []byte("{}"))
		mkdirAll(t, filepath.Join(dir, "wizard", "install"))

		return dir
	}

	t.Run("writes valid tar.gz", func(t *testing.T) {
		t.Parallel()
		buildDir := setupBuildDir(t)
		outputPath := filepath.Join(t.TempDir(), "output.fpk")

		if err := WriteFPK(buildDir, outputPath, noopLog); err != nil {
			t.Fatal(err)
		}

		data, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}

		files := readTarGz(t, data)
		expected := []string{"manifest", "app.tgz", "ICON.PNG", "ICON_256.PNG", "LICENSE", "cmd/main", "config/resource", "wizard/install/"}
		for _, name := range expected {
			if _, ok := files[name]; !ok {
				t.Errorf("missing file in fpk: %s", name)
			}
		}
	})

	t.Run("skips non-existent optional files", func(t *testing.T) {
		t.Parallel()
		buildDir := t.TempDir()
		writeReadFile(t, filepath.Join(buildDir, "manifest"), []byte("appname=test"))
		writeReadFile(t, filepath.Join(buildDir, "app.tgz"), []byte("data"))
		outputPath := filepath.Join(t.TempDir(), "output.fpk")

		if err := WriteFPK(buildDir, outputPath, noopLog); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("creates output dir", func(t *testing.T) {
		t.Parallel()
		buildDir := t.TempDir()
		writeReadFile(t, filepath.Join(buildDir, "manifest"), []byte("appname=test"))
		writeReadFile(t, filepath.Join(buildDir, "app.tgz"), []byte("data"))
		outputPath := filepath.Join(t.TempDir(), "sub", "dir", "output.fpk")

		if err := WriteFPK(buildDir, outputPath, noopLog); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Errorf("output file not created: %v", err)
		}
	})
}

func TestBuild(t *testing.T) {
	t.Parallel()

	captureBuild := func(meta *manifest.ManifestMeta) string {
		t.Helper()
		buildDir := t.TempDir()

		contentFiles := map[string][]byte{
			"index.html": []byte("<html>hello</html>"),
		}

		pkg := &lpk.LpkPackage{}

		if err := Build(buildDir, meta, contentFiles, pkg, noopLog); err != nil {
			t.Fatal(err)
		}

		return buildDir
	}

	t.Run("non-docker app builds successfully", func(t *testing.T) {
		t.Parallel()
		meta := &manifest.ManifestMeta{
			Package: "cloud.test.myapp", Version: "1.0", Name: "MyApp",
			Desc: "Test app", Author: "Test",
			Entries: []manifest.EntryDef{{ID: "main", Title: "Main", Path: "/"}},
			Ingress: []manifest.IngressDef{{Port: 8080}},
		}

		dir := captureBuild(meta)

		for _, name := range []string{"manifest", "app.tgz", "LICENSE"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Errorf("missing %s: %v", name, err)
			}
		}
		for _, name := range []string{"cmd", "config", "wizard"} {
			info, err := os.Stat(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("missing dir %s: %v", name, err)
				continue
			}
			if !info.IsDir() {
				t.Errorf("%s is not a directory", name)
			}
		}
	})

	t.Run("docker app builds with compose", func(t *testing.T) {
		t.Parallel()
		meta := &manifest.ManifestMeta{
			Package: "cloud.test.dockerapp", Version: "2.0", Name: "DockerApp",
			Desc: "Docker app", AppImage: "app:latest",
			Entries: []manifest.EntryDef{{ID: "main", Title: "Main", Path: "/"}},
		}

		dir := captureBuild(meta)

		if _, err := os.Stat(filepath.Join(dir, "app", "docker", "docker-compose.yaml")); err != nil {
			t.Errorf("missing docker-compose.yaml: %v", err)
		}
	})

	t.Run("with icon copies icons", func(t *testing.T) {
		t.Parallel()
		buildDir := t.TempDir()
		meta := &manifest.ManifestMeta{
			Package: "test.app", Version: "1.0", Name: "Test",
			Entries: []manifest.EntryDef{{ID: "main", Title: "Main", Path: "/"}},
			Ingress: []manifest.IngressDef{{Port: 8080}},
		}

		contentFiles := map[string][]byte{}
		pkg := &lpk.LpkPackage{IconPng: []byte("fake-png-data")}

		if err := Build(buildDir, meta, contentFiles, pkg, noopLog); err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{"ICON.PNG", "ICON_256.PNG"} {
			data, err := os.ReadFile(filepath.Join(buildDir, name))
			if err != nil {
				t.Errorf("missing %s: %v", name, err)
				continue
			}
			if string(data) != "fake-png-data" {
				t.Errorf("%s content mismatch", name)
			}
		}
	})
}
