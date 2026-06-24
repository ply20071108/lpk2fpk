package main

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ply20071108/lpk2fpk/internal/convert"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var appstoreURL string

func init() {
	b, _ := base64.StdEncoding.DecodeString("aHR0cHM6Ly9kbC5sYXp5Y2F0LmNsb3VkL2FwcHN0b3JlL2xwa3MvcGtncy97YXBwaWR9L3thcHBpZH0tdnt2ZXJzaW9ufS5scGs=")
	appstoreURL = string(b)

	fetchCmd.Flags().String("pkgid", "", "Package ID (e.g. cloud.lazycat.catlink.wechat)")
	fetchCmd.Flags().String("version", "", "Package version (e.g. 0.11.4)")
	fetchCmd.Flags().StringP("output", "o", "", "Output FPK file path")
	fetchCmd.Flags().BoolP("force", "f", false, "Overwrite existing output file")
	fetchCmd.Flags().BoolP("verbose", "v", false, "Verbose output")
	rootCmd.AddCommand(fetchCmd)
}

var fetchCmd = &cobra.Command{
	Use:   "fetch --pkgid <id> --version <ver>",
	Short: "Download LPK and convert to FPK",
	RunE: func(cmd *cobra.Command, args []string) error {
		appid, _ := cmd.Flags().GetString("pkgid")
		version, _ := cmd.Flags().GetString("version")

		if appid == "" || version == "" {
			cmd.Help()
			return nil
		}

		force, _ := cmd.Flags().GetBool("force")
		verbose, _ := cmd.Flags().GetBool("verbose")

		tmpl := cmp.Or(os.Getenv("LPK_APPSTORE_URL"), appstoreURL)

		url := strings.NewReplacer(
			"{appid}", appid,
			"{version}", version,
		).Replace(tmpl)

		if verbose {
			fmt.Fprintf(os.Stderr, "downloading: %s\n", url)
		}

		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("download: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("download: %s", resp.Status)
		}

		tmpFile, err := os.CreateTemp("", "lpk2fpk-*.lpk")
		if err != nil {
			return fmt.Errorf("create temp file: %w", err)
		}
		tmpPath := tmpFile.Name()

		bar := progressbar.DefaultBytes(
			resp.ContentLength,
			fmt.Sprintf("downloading %s", appid),
		)

		if _, err := io.Copy(io.MultiWriter(tmpFile, bar), resp.Body); err != nil {
			tmpFile.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("write temp file: %w", err)
		}
		tmpFile.Close()
		fmt.Println()

		defer os.Remove(tmpPath)

		output, _ := cmd.Flags().GetString("output")
		if output == "" {
			output = fmt.Sprintf("%s-v%s.fpk", appid, version)
		}

		if !force {
			if _, err := os.Stat(output); err == nil {
				return fmt.Errorf("output file %s already exists (use -f to overwrite)", output)
			}
		}

		conv := convert.New(tmpPath, output, verbose)
		if err := conv.Convert(); err != nil {
			return err
		}

		fmt.Printf("success: converted %s -> %s\n", appid, filepath.Base(output))
		return nil
	},
}
