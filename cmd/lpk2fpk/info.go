package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dustin/go-humanize"
	"github.com/ply20071108/lpk2fpk/internal/lpk"
	"github.com/ply20071108/lpk2fpk/internal/manifest"
	"github.com/spf13/cobra"
)

var (
	primary = lipgloss.Color("#14B8A6")

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primary).
			Padding(0, 1).
			MarginBottom(1)

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E2E8F0")).
			Width(16).
			Align(lipgloss.Left)

	valStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))

	bulletStyle = lipgloss.NewStyle().
			Foreground(primary).
			SetString("  • ")

	subStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B"))

	sectionBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primary).
			Padding(1, 2)
)

func kv(key, val string) string {
	if val == "" {
		return ""
	}
	return keyStyle.Render(key) + valStyle.Render(val) + "\n"
}

func bullet(format string, args ...any) string {
	return bulletStyle.String() + valStyle.Render(fmt.Sprintf(format, args...)) + "\n"
}

func section(title string, body string) string {
	if body == "" {
		return ""
	}
	header := headerStyle.Render(title) + "\n"
	return header + body + "\n"
}

var infoCmd = &cobra.Command{
	Use:   "info -i <input.lpk>",
	Short: "Show LPK package information",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		if input == "" {
			cmd.Help()
			return nil
		}

		if _, err := os.Stat(input); os.IsNotExist(err) {
			return fmt.Errorf("input file %s not found", input)
		}

		pkg, err := lpk.Extract(input, func(string, ...any) {})
		if err != nil {
			return fmt.Errorf("extract lpk: %w", err)
		}
		defer os.RemoveAll(pkg.TempDir)

		meta, err := manifest.ParseManifest(pkg.ManifestYml, pkg.PackageYml)
		if err != nil {
			return fmt.Errorf("parse manifest: %w", err)
		}

		var b strings.Builder

		b.WriteString(kv("Package:", meta.Package))
		b.WriteString(kv("Name:", meta.Name))
		b.WriteString(kv("Version:", meta.Version))
		b.WriteString(kv("Description:", meta.Desc))
		b.WriteString(kv("Author:", meta.Author))
		b.WriteString(kv("Homepage:", meta.Homepage))
		b.WriteString(kv("License:", meta.License))
		b.WriteString(kv("Min OS Ver:", meta.MinOSVer))
		b.WriteString(kv("App Image:", meta.AppImage))
		b.WriteString(kv("Subdomain:", meta.Subdomain))
		b.WriteString(kv("App Name:", meta.AppName()))

		if len(meta.Locales) > 0 {
			langs := make([]string, 0, len(meta.Locales))
			for l := range meta.Locales {
				langs = append(langs, l)
			}
			sort.Strings(langs)
			first := true
			for _, l := range langs {
				li := meta.Locales[l]
				var line string
				if first {
					line = keyStyle.Render("Locales:")
					first = false
				} else {
					line = keyStyle.Render("")
				}
				line += valStyle.Render(fmt.Sprintf("%s → %s", l, li.Name))
				if li.Desc != "" {
					line += subStyle.Render(fmt.Sprintf(" (%s)", li.Desc))
				}
				b.WriteString(line + "\n")
			}
		}

		metaBody := b.String()
		metaBlock := sectionBorder.Render(strings.TrimRight(metaBody, "\n"))

		var entriesBody strings.Builder
		if len(meta.Entries) > 0 {
			for _, e := range meta.Entries {
				t := meta.GetEntryTitle(e)
				entriesBody.WriteString(bullet("%s  %s  %s", e.ID, t, e.Path))
			}
		}

		var svcsBody strings.Builder
		if len(meta.Services) > 0 {
			svcNames := make([]string, 0, len(meta.Services))
			for n := range meta.Services {
				svcNames = append(svcNames, n)
			}
			sort.Strings(svcNames)
			for _, n := range svcNames {
				svc := meta.Services[n]
				line := n
				if svc.Image != "" {
					line += fmt.Sprintf("  (%s)", svc.Image)
				}
				svcsBody.WriteString(bullet("%s", line))
			}
		}

		var accelBody strings.Builder
		if meta.GPUAccel || meta.USBAccel || meta.KVMAccel {
			if meta.GPUAccel {
				accelBody.WriteString(bullet("GPU"))
			}
			if meta.USBAccel {
				accelBody.WriteString(bullet("USB"))
			}
			if meta.KVMAccel {
				accelBody.WriteString(bullet("KVM"))
			}
		}

		var ingressBody strings.Builder
		if len(meta.Ingress) > 0 {
			for _, ig := range meta.Ingress {
				line := fmt.Sprintf("%s/%d", ig.Protocol, ig.Port)
				if ig.Service != "" {
					line += fmt.Sprintf(" → %s", ig.Service)
				}
				ingressBody.WriteString(bullet("%s", line))
			}
		}

		var envBody strings.Builder
		if len(meta.EnvVars) > 0 {
			for _, e := range meta.EnvVars {
				envBody.WriteString(bullet("%s", e))
			}
		}

		var contentBody strings.Builder
		wr := func(s string) { contentBody.WriteString(s) }
		nl := func() { contentBody.WriteString("\n") }

		contentLabel := func(label string) string {
			return fmt.Sprintf("  %-9s", label+":")
		}

		if len(pkg.ContentTar) > 0 {
			contentFiles, cerr := lpk.ExtractContentTar(pkg.ContentTar)
			wr(valStyle.Render(contentLabel("archive") + " " + humanize.Bytes(uint64(len(pkg.ContentTar)))))
			nl()
			if cerr != nil {
				wr(subStyle.Render(contentLabel("extract error") + " " + cerr.Error()))
				nl()
			} else if len(contentFiles) > 0 {
				names := make([]string, 0, len(contentFiles))
				for n := range contentFiles {
					names = append(names, n)
				}
				sort.Strings(names)
				wr(valStyle.Render(fmt.Sprintf("  %d file(s)", len(contentFiles))))
				nl()
				for _, n := range names {
					wr(bullet("%-30s %s", n, humanize.Bytes(uint64(len(contentFiles[n])))))
				}
			}
		}

		var exportsStr string
		if pkg.ExportsDir != "" {
			entries, err := os.ReadDir(pkg.ExportsDir)
			if err == nil && len(entries) > 0 {
				exportsStr = fmt.Sprintf("%d entries", len(entries))
			}
		}

		body := metaBlock + "\n\n"

		body += section("Entries", entriesBody.String())

		rightCol := section("Services", svcsBody.String())
		rightCol += section("Acceleration", accelBody.String())
		rightCol += section("Ingress", ingressBody.String())
		rightCol += section("Environment", envBody.String())

		if rightCol != "\n" {
			body += rightCol
		}

		body += section("Content", contentBody.String())
		if exportsStr != "" {
			body += kv("Exports:", exportsStr)
		}

		fmt.Println(body)
		return nil
	},
}

func init() {
	infoCmd.Flags().StringP("input", "i", "", "Input LPK file path")
	rootCmd.AddCommand(infoCmd)
}
