package main

import (
	"archive/tar"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "lpk2fpk")

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := wd
	for root != "/" {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		root = filepath.Dir(root)
	}
	if root == "/" {
		t.Fatal("go.mod not found")
	}

	cmd := exec.Command("go", "build", "-o", bin, "./cmd/lpk2fpk")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

func makeTestLPK(t *testing.T, dir string) string {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	pkgYml := "package: cloud.test.myapp\nversion: 1.0\nname: Test\n"
	tw.WriteHeader(&tar.Header{Name: "package.yml", Size: int64(len(pkgYml)), Mode: 0644, Typeflag: tar.TypeReg})
	tw.Write([]byte(pkgYml))

	manifestYml := "application:\n  image: nginx:latest\n  entries:\n    - id: main\n      title: Main\n      path: /\n"
	tw.WriteHeader(&tar.Header{Name: "manifest.yml", Size: int64(len(manifestYml)), Mode: 0644, Typeflag: tar.TypeReg})
	tw.Write([]byte(manifestYml))

	tw.Close()

	path := filepath.Join(dir, "test.lpk")
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLI(t *testing.T) {
	bin := buildBinary(t)

	t.Run("no flags prints help and exits 0", func(t *testing.T) {
		cmd := exec.Command(bin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected help output, got: %s", out)
		}
	})

	t.Run("--help exits 0", func(t *testing.T) {
		cmd := exec.Command(bin, "--help")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected usage, got: %s", out)
		}
	})

	t.Run("-h exits 0", func(t *testing.T) {
		cmd := exec.Command(bin, "-h")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected usage, got: %s", out)
		}
	})

	t.Run("nonexistent input exits 1", func(t *testing.T) {
		cmd := exec.Command(bin, "-i", "/nonexistent/file.lpk")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("not found")) {
			t.Errorf("expected not found error, got: %s", out)
		}
	})

	t.Run("valid LPK conversion", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		cmd := exec.Command(bin, "-i", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("success")) {
			t.Errorf("expected success message, got: %s", out)
		}
		if _, err := os.Stat(filepath.Join(dir, "test.fpk")); err != nil {
			t.Errorf("output test.fpk not created: %v", err)
		}
	})

	t.Run("output already exists without -f exits 1", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		os.WriteFile(filepath.Join(dir, "test.fpk"), []byte("existing"), 0644)

		cmd := exec.Command(bin, "-i", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("already exists")) {
			t.Errorf("expected already exists error, got: %s", out)
		}
	})

	t.Run("output already exists with -f overwrites", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		os.WriteFile(filepath.Join(dir, "test.fpk"), []byte("existing"), 0644)

		cmd := exec.Command(bin, "-f", "-i", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("success")) {
			t.Errorf("expected success, got: %s", out)
		}
	})

	t.Run("-o sets custom output path", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		output := filepath.Join(dir, "custom.fpk")

		cmd := exec.Command(bin, "-i", input, "-o", output)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if _, err := os.Stat(output); err != nil {
			t.Errorf("custom output not created: %v", err)
		}
	})

	t.Run("--input flag works", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)

		cmd := exec.Command(bin, "--input", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("success")) {
			t.Errorf("expected success, got: %s", out)
		}
	})

	t.Run("--force flag works", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		os.WriteFile(filepath.Join(dir, "test.fpk"), []byte("existing"), 0644)

		cmd := exec.Command(bin, "--force", "-i", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("success")) {
			t.Errorf("expected success, got: %s", out)
		}
	})

	t.Run("verbose output", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)

		cmd := exec.Command(bin, "-v", "-i", input)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("[lpk2fpk]")) {
			t.Errorf("expected verbose output, got: %s", out)
		}
	})

	t.Run("invalid lpk exits 1", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "bad.lpk")
		os.WriteFile(input, []byte("not a tar file"), 0644)

		cmd := exec.Command(bin, "-i", input)
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("Error:")) {
			t.Errorf("expected error message, got: %s", out)
		}
	})

	t.Run("-i is required for conversion", func(t *testing.T) {
		cmd := exec.Command(bin, "-o", "/tmp/out.fpk")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0 (help): %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected help output, got: %s", out)
		}
	})
}

func TestInfo(t *testing.T) {
	bin := buildBinary(t)

	t.Run("no flags prints help", func(t *testing.T) {
		cmd := exec.Command(bin, "info")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected help, got: %s", out)
		}
	})

	t.Run("nonexistent input exits 1", func(t *testing.T) {
		cmd := exec.Command(bin, "info", "-i", "/nonexistent/file.lpk")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("not found")) {
			t.Errorf("expected not found error, got: %s", out)
		}
	})

	t.Run("prints LPK info", func(t *testing.T) {
		dir := t.TempDir()
		input := makeTestLPK(t, dir)
		cmd := exec.Command(bin, "info", "-i", input)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "NO_COLOR=true")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("cloud.test.myapp")) {
			t.Errorf("expected package name, got: %s", out)
		}
		if !bytes.Contains(out, []byte("Version:        1.0")) {
			t.Errorf("expected version, got: %s", out)
		}
		if !bytes.Contains(out, []byte("Name:           Test")) {
			t.Errorf("expected name, got: %s", out)
		}
		if !bytes.Contains(out, []byte("App Image:      nginx:latest")) {
			t.Errorf("expected app image, got: %s", out)
		}
	})
}

func TestFetch(t *testing.T) {
	bin := buildBinary(t)

	t.Run("no flags prints help and exits 0", func(t *testing.T) {
		cmd := exec.Command(bin, "fetch")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("Usage:")) {
			t.Errorf("expected usage, got: %s", out)
		}
	})

	t.Run("uses default URL when LPK_APPSTORE_URL not set", func(t *testing.T) {
		cmd := exec.Command(bin, "fetch", "--pkgid", "test.app", "--version", "1.0")
		cmd.Env = append(os.Environ(), "NO_COLOR=true")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1 (network fail)")
		}
		if bytes.Contains(out, []byte("LPK_APPSTORE_URL")) {
			t.Errorf("should not require env var, got: %s", out)
		}
	})

	t.Run("downloads and converts LPK", func(t *testing.T) {
		var lpkData bytes.Buffer
		tw := tar.NewWriter(&lpkData)
		yml := "package: cloud.test.myapp\nversion: 1.0\nname: Test\n"
		tw.WriteHeader(&tar.Header{Name: "package.yml", Size: int64(len(yml)), Mode: 0644, Typeflag: tar.TypeReg})
		tw.Write([]byte(yml))
		tw.Close()

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write(lpkData.Bytes())
		}))
		defer ts.Close()

		dir := t.TempDir()
		cmd := exec.Command(bin, "fetch", "--pkgid", "cloud.test.myapp", "--version", "1.0")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"NO_COLOR=true",
			"LPK_APPSTORE_URL="+ts.URL+"/{appid}/{appid}-v{version}.lpk",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if !bytes.Contains(out, []byte("success")) {
			t.Errorf("expected success, got: %s", out)
		}
		if _, err := os.Stat(filepath.Join(dir, "cloud.test.myapp-v1.0.fpk")); err != nil {
			t.Errorf("expected fpk output: %v", err)
		}
	})

	t.Run("custom fpk output via -o", func(t *testing.T) {
		var lpkData bytes.Buffer
		tw := tar.NewWriter(&lpkData)
		yml := "package: cloud.test.myapp\nversion: 1.0\nname: Test\n"
		tw.WriteHeader(&tar.Header{Name: "package.yml", Size: int64(len(yml)), Mode: 0644, Typeflag: tar.TypeReg})
		tw.Write([]byte(yml))
		tw.Close()

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write(lpkData.Bytes())
		}))
		defer ts.Close()

		dir := t.TempDir()
		outPath := filepath.Join(dir, "custom.fpk")
		cmd := exec.Command(bin, "fetch", "--pkgid", "cloud.test.myapp", "--version", "1.0", "-o", outPath)
		cmd.Env = append(os.Environ(),
			"NO_COLOR=true",
			"LPK_APPSTORE_URL="+ts.URL+"/{appid}/{appid}-v{version}.lpk",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected exit 0: %v\n%s", err, out)
		}
		if _, err := os.Stat(outPath); err != nil {
			t.Errorf("expected custom fpk: %v", err)
		}
	})

	t.Run("already exists without -f exits 1", func(t *testing.T) {
		var lpkData bytes.Buffer
		tw := tar.NewWriter(&lpkData)
		yml := "package: cloud.test.myapp\nversion: 1.0\nname: Test\n"
		tw.WriteHeader(&tar.Header{Name: "package.yml", Size: int64(len(yml)), Mode: 0644, Typeflag: tar.TypeReg})
		tw.Write([]byte(yml))
		tw.Close()

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write(lpkData.Bytes())
		}))
		defer ts.Close()

		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "cloud.test.myapp-v1.0.fpk"), []byte("existing"), 0644)
		cmd := exec.Command(bin, "fetch", "--pkgid", "cloud.test.myapp", "--version", "1.0")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"NO_COLOR=true",
			"LPK_APPSTORE_URL="+ts.URL+"/{appid}/{appid}-v{version}.lpk",
		)
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("already exists")) {
			t.Errorf("expected already exists error, got: %s", out)
		}
	})

	t.Run("non-200 status returns error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer ts.Close()

		cmd := exec.Command(bin, "fetch", "--pkgid", "test.app", "--version", "1.0")
		cmd.Env = append(os.Environ(),
			"NO_COLOR=true",
			"LPK_APPSTORE_URL="+ts.URL+"/{appid}/{appid}-v{version}.lpk",
		)
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("expected exit code 1")
		}
		if !bytes.Contains(out, []byte("404")) {
			t.Errorf("expected 404 error, got: %s", out)
		}
	})
}
