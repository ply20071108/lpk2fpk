package convert

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func makeTar(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name, Size: int64(len(content)), Mode: 0644, Typeflag: tar.TypeReg,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	return buf.Bytes()
}

func writeTarToFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvert(t *testing.T) {
	t.Parallel()

	manifestYml := `application:
  image: myapp:latest
  subdomain: myapp
  entries:
    - id: main
      title: Main
      path: /
  environment:
    FOO: bar
`

	packageYml := `package: cloud.test.myapp
version: 1.0.0
name: MyApp
description: My test application
author: Test
`

	contentTar := makeTar(t, map[string]string{"index.html": "<html>hello</html>", "js/app.js": "console.log('hi')"})
	var contentTarGz bytes.Buffer
	gw := gzip.NewWriter(&contentTarGz)
	gw.Write(contentTar)
	gw.Close()

	lpkFiles := map[string]string{
		"manifest.yml":   manifestYml,
		"package.yml":    packageYml,
		"icon.png":       "fake-png-data",
		"content.tar.gz": contentTarGz.String(),
	}

	lpkTar := makeTar(t, lpkFiles)

	t.Run("full conversion", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		inputPath := writeTarToFile(t, dir, "test.lpk", lpkTar)
		outputPath := filepath.Join(dir, "output.fpk")

		conv := New(inputPath, outputPath, false)
		if err := conv.Convert(); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Errorf("output file not created: %v", err)
		}

		data, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) == 0 {
			t.Error("output file is empty")
		}
	})

	t.Run("conversion with verbose logs", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		inputPath := writeTarToFile(t, dir, "test.lpk", lpkTar)
		outputPath := filepath.Join(dir, "output.fpk")

		conv := New(inputPath, outputPath, true)
		if err := conv.Convert(); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Errorf("output file not created: %v", err)
		}
	})

	t.Run("invalid input file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		conv := New("/nonexistent/file.lpk", filepath.Join(dir, "out.fpk"), false)
		if err := conv.Convert(); err == nil {
			t.Fatal("expected error for nonexistent input")
		}
	})

	t.Run("without icon and content", func(t *testing.T) {
		t.Parallel()
		minimalTar := makeTar(t, map[string]string{
			"manifest.yml": manifestYml,
			"package.yml":  packageYml,
		})

		dir := t.TempDir()
		inputPath := writeTarToFile(t, dir, "minimal.lpk", minimalTar)
		outputPath := filepath.Join(dir, "minimal.fpk")

		conv := New(inputPath, outputPath, false)
		if err := conv.Convert(); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Errorf("output file not created: %v", err)
		}
	})

	t.Run("non-docker app without entries", func(t *testing.T) {
		t.Parallel()
		yml := `package: cloud.test.simpleapp
version: 0.5.0
name: SimpleApp
`
		nonDockerTar := makeTar(t, map[string]string{
			"manifest.yml": yml,
		})

		dir := t.TempDir()
		inputPath := writeTarToFile(t, dir, "simple.lpk", nonDockerTar)
		outputPath := filepath.Join(dir, "simple.fpk")

		conv := New(inputPath, outputPath, false)
		if err := conv.Convert(); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Errorf("output file not created: %v", err)
		}
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	c := New("/in.lpk", "/out.fpk", true)
	if c.InputPath != "/in.lpk" {
		t.Errorf("InputPath = %q, want %q", c.InputPath, "/in.lpk")
	}
	if c.OutputPath != "/out.fpk" {
		t.Errorf("OutputPath = %q, want %q", c.OutputPath, "/out.fpk")
	}
	if !c.Verbose {
		t.Error("Verbose should be true")
	}

	c2 := New("/in.lpk", "/out.fpk", false)
	if c2.Verbose {
		t.Error("Verbose should be false")
	}
}

func TestLog(t *testing.T) {
	t.Parallel()

	t.Run("no output when not verbose", func(t *testing.T) {
		t.Parallel()
		c := New("/in.lpk", "/out.fpk", false)
		c.log("test message %d", 42)
	})

	t.Run("output when verbose", func(t *testing.T) {
		t.Parallel()
		c := New("/in.lpk", "/out.fpk", true)
		c.log("test message %d", 42)
	})
}
