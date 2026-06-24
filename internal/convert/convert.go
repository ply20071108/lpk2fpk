package convert

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ply20071108/lpk2fpk/internal/builder"
	"github.com/ply20071108/lpk2fpk/internal/lpk"
	"github.com/ply20071108/lpk2fpk/internal/manifest"
)

type Converter struct {
	InputPath  string
	OutputPath string
	Verbose    bool
}

func New(inputPath, outputPath string, verbose bool) *Converter {
	return &Converter{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Verbose:    verbose,
	}
}

func (c *Converter) log(format string, args ...any) {
	if c.Verbose {
		fmt.Fprintf(os.Stderr, "[lpk2fpk] "+format+"\n", args...)
	}
}

func (c *Converter) Convert() error {
	c.log("starting conversion of %s", filepath.Base(c.InputPath))

	pkg, err := lpk.Extract(c.InputPath, c.log)
	if err != nil {
		return fmt.Errorf("extract lpk: %w", err)
	}
	defer os.RemoveAll(pkg.TempDir)

	meta, err := manifest.ParseManifest(pkg.ManifestYml, pkg.PackageYml)
	if err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}
	c.log("app: %s v%s (%s)", meta.Package, meta.Version, meta.Name)

	contentFiles, err := lpk.ExtractContentTar(pkg.ContentTar)
	if err != nil {
		return fmt.Errorf("extract content: %w", err)
	}
	if contentFiles != nil {
		c.log("extracted %d content files", len(contentFiles))
	}

	tmpDir, err := os.MkdirTemp("", "lpk2fpk-build-*")
	if err != nil {
		return fmt.Errorf("create build dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := builder.Build(tmpDir, meta, contentFiles, pkg, c.log); err != nil {
		return fmt.Errorf("build fpk: %w", err)
	}

	if err := builder.WriteFPK(tmpDir, c.OutputPath, c.log); err != nil {
		return fmt.Errorf("write fpk: %w", err)
	}

	return nil
}
