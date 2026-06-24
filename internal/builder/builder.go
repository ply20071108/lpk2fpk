package builder

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ply20071108/lpk2fpk/internal/lpk"
	"github.com/ply20071108/lpk2fpk/internal/manifest"
)

func firstNonEmpty[T comparable](vals ...T) T {
	for _, v := range vals {
		var zero T
		if v != zero {
			return v
		}
	}
	var zero T
	return zero
}

func Build(buildDir string, meta *manifest.ManifestMeta, contentFiles map[string][]byte, pkg *lpk.LpkPackage, log func(string, ...any)) error {
	appDir := filepath.Join(buildDir, "app")
	uiDir := filepath.Join(appDir, "ui")
	uiImagesDir := filepath.Join(uiDir, "images")
	dockerDir := filepath.Join(appDir, "docker")
	cmdDir := filepath.Join(buildDir, "cmd")
	configDir := filepath.Join(buildDir, "config")
	wizardDir := filepath.Join(buildDir, "wizard")

	for _, d := range []string{uiImagesDir, dockerDir, cmdDir, configDir, wizardDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("mkdir %s: %w", filepath.Base(d), err)
		}
	}

	appname := meta.Sanitize(meta.AppName())

	if err := writeManifest(buildDir, meta, appname, log); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	if err := writeAppContent(appDir, contentFiles, pkg, log); err != nil {
		return fmt.Errorf("write app content: %w", err)
	}
	if err := writeDockerCompose(dockerDir, meta, log); err != nil {
		return fmt.Errorf("write docker-compose: %w", err)
	}
	if err := writeEntryConfig(uiDir, meta, appname, log); err != nil {
		return fmt.Errorf("write entry config: %w", err)
	}
	if err := writeCmdScripts(cmdDir, meta, log); err != nil {
		return fmt.Errorf("write cmd scripts: %w", err)
	}
	if err := writeConfig(configDir, meta, appname, log); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := writeIcons(buildDir, pkg, log); err != nil {
		return fmt.Errorf("write icons: %w", err)
	}
	if err := writeLicense(buildDir, meta, log); err != nil {
		return fmt.Errorf("write license: %w", err)
	}
	if err := writeWizard(wizardDir, log); err != nil {
		return fmt.Errorf("write wizard: %w", err)
	}
	if err := buildAppTgz(appDir, buildDir, log); err != nil {
		return fmt.Errorf("build app.tgz: %w", err)
	}

	return nil
}

func WriteFPK(buildDir string, outputPath string, log func(string, ...any)) error {
	log("writing FPK: %s", filepath.Base(outputPath))

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("mkdir output dir: %w", err)
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer out.Close()

	gw := gzip.NewWriter(out)
	tw := tar.NewWriter(gw)

	for _, fe := range []struct{ src, dst string }{
		{buildDir + "/manifest", "manifest"},
		{buildDir + "/app.tgz", "app.tgz"},
		{buildDir + "/ICON.PNG", "ICON.PNG"},
		{buildDir + "/ICON_256.PNG", "ICON_256.PNG"},
		{buildDir + "/LICENSE", "LICENSE"},
	} {
		if err := addFileToTar(tw, fe.src, fe.dst, log); err != nil {
			return fmt.Errorf("add %s: %w", fe.dst, err)
		}
	}

	for _, de := range []struct{ path, name string }{
		{buildDir + "/cmd", "cmd"},
		{buildDir + "/config", "config"},
		{buildDir + "/wizard", "wizard"},
	} {
		if err := addDirToTar(tw, de.path, de.name); err != nil {
			return fmt.Errorf("add dir %s: %w", de.name, err)
		}
	}

	tw.Close()
	gw.Close()
	return nil
}

func writeManifest(dir string, meta *manifest.ManifestMeta, appname string, log func(string, ...any)) error {
	log("writing manifest")

	isDocker := meta.AppImage != ""
	platform := "all"
	if !isDocker {
		platform = "x86"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "appname=%s\n", appname)
	fmt.Fprintf(&b, "version=%s\n", meta.Version)
	fmt.Fprintf(&b, "display_name=%s\n", meta.Name)
	fmt.Fprintf(&b, "desc=%s\n", meta.Desc)
	fmt.Fprintf(&b, "platform=%s\n", platform)
	b.WriteString("source=thirdparty\n")
	if meta.Author != "" {
		fmt.Fprintf(&b, "maintainer=%s\n", meta.Author)
	}
	if meta.Homepage != "" {
		fmt.Fprintf(&b, "maintainer_url=%s\n", meta.Homepage)
	}
	if meta.MinOSVer != "" {
		fmt.Fprintf(&b, "os_min_version=%s\n", meta.MinOSVer)
	}
	b.WriteString("desktop_uidir=ui\n")
	fmt.Fprintf(&b, "desktop_applaunchname=%s.main\n", appname)
	if isDocker {
		b.WriteString("checkport=false\n")
	} else {
		fmt.Fprintf(&b, "service_port=%s\n", meta.ImagePort())
	}
	b.WriteString("ctl_stop=true\n")
	b.WriteString("disable_authorization_path=true\n")

	return os.WriteFile(filepath.Join(dir, "manifest"), []byte(b.String()), 0644)
}

func writeAppContent(appDir string, contentFiles map[string][]byte, pkg *lpk.LpkPackage, log func(string, ...any)) error {
	hasContent := len(contentFiles) > 0 || pkg.ContentTar != nil
	log("writing app content (has_content=%v)", hasContent)

	if pkg.ExportsDir != "" {
		entries, err := os.ReadDir(pkg.ExportsDir)
		if err != nil {
			return fmt.Errorf("read exports dir: %w", err)
		}
		for _, e := range entries {
			src := filepath.Join(pkg.ExportsDir, e.Name())
			dst := filepath.Join(appDir, "exports", e.Name())
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return fmt.Errorf("mkdir exports: %w", err)
			}
			if err := os.Rename(src, dst); err != nil {
				return fmt.Errorf("rename export %s: %w", e.Name(), err)
			}
		}
	}

	if contentFiles != nil {
		contentDir := filepath.Join(appDir, "content")
		for name, data := range contentFiles {
			if strings.HasSuffix(name, "/") || name == "." {
				continue
			}
			path := filepath.Join(contentDir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return fmt.Errorf("mkdir content: %w", err)
			}
			if err := os.WriteFile(path, data, 0644); err != nil {
				return fmt.Errorf("write content %s: %w", name, err)
			}
		}
	}

	return nil
}

func writeDockerCompose(dir string, meta *manifest.ManifestMeta, log func(string, ...any)) error {
	if meta.AppImage == "" {
		log("no docker image, skipping docker-compose.yaml")
		return nil
	}

	log("writing docker-compose.yaml")

	var b strings.Builder
	b.WriteString("services:\n")

	writeService := func(name, image string, env []string, hc *manifest.HealthCheckDef, deps []string, svc manifest.ServiceDef) {
		fmt.Fprintf(&b, "  %s:\n", name)
		fmt.Fprintf(&b, "    image: %s\n", image)

		if svc.Init {
			b.WriteString("    init: true\n")
		}

		if svc.Entrypoint != nil {
			fmt.Fprintf(&b, "    entrypoint: %s\n", *svc.Entrypoint)
		}

		if svc.Command != "" {
			fmt.Fprintf(&b, "    command: %s\n", svc.Command)
		}

		if svc.Workdir != "" {
			fmt.Fprintf(&b, "    working_dir: %s\n", svc.Workdir)
		} else if name == "app" && meta.Workdir != "" {
			fmt.Fprintf(&b, "    working_dir: %s\n", meta.Workdir)
		}

		user := firstNonEmpty(svc.User, svc.RunAs)
		if user == "" && name == "app" {
			user = firstNonEmpty(meta.User, meta.RunAs)
		}
		if user != "" {
			fmt.Fprintf(&b, "    user: \"%s\"\n", user)
		}

		if svc.ShmSize != "" {
			fmt.Fprintf(&b, "    shm_size: %s\n", svc.ShmSize)
		}
		if svc.NetworkMode != "" {
			fmt.Fprintf(&b, "    network_mode: %s\n", svc.NetworkMode)
		}
		if svc.MemLimit != "" {
			fmt.Fprintf(&b, "    mem_limit: %s\n", svc.MemLimit)
		}
		if svc.CPUs > 0 {
			fmt.Fprintf(&b, "    cpus: %g\n", svc.CPUs)
		}
		if svc.CPUShares > 0 {
			fmt.Fprintf(&b, "    cpu_shares: %d\n", svc.CPUShares)
		}

		if name == "app" && (meta.GPUAccel || meta.USBAccel || meta.KVMAccel) {
			b.WriteString("    devices:\n")
			if meta.GPUAccel {
				b.WriteString("      - /dev/dri:/dev/dri\n")
			}
			if meta.USBAccel {
				b.WriteString("      - /dev/bus/usb:/dev/bus/usb\n")
			}
			if meta.KVMAccel {
				b.WriteString("      - /dev/kvm:/dev/kvm\n")
				b.WriteString("      - /dev/vhost-net:/dev/vhost-net\n")
			}
		}

		allEnv := env
		if len(allEnv) == 0 {
			allEnv = svc.Environment
		}
		if len(allEnv) > 0 {
			b.WriteString("    environment:\n")
			for _, e := range allEnv {
				parts := strings.SplitN(e, "=", 2)
				if len(parts) == 2 {
					fmt.Fprintf(&b, "      %s: %s\n", parts[0], parts[1])
				} else {
					fmt.Fprintf(&b, "      - %s\n", e)
				}
			}
		}

		if len(svc.Binds) > 0 {
			b.WriteString("    volumes:\n")
			for _, bind := range svc.Binds {
				parts := strings.SplitN(bind, ":", 2)
				if len(parts) == 2 {
					volName := strings.TrimPrefix(parts[0], "/lzcapp/var/")
					volName = strings.TrimPrefix(volName, "/lzcapp/cache/")
					volName = strings.ReplaceAll(volName, "/", "-")
					volName = fmt.Sprintf("%s-%s", name, volName)
					fmt.Fprintf(&b, "      - %s:%s\n", volName, parts[1])
				}
			}
		}

		if len(svc.Tmpfs) > 0 {
			b.WriteString("    tmpfs:\n")
			for _, t := range svc.Tmpfs {
				fmt.Fprintf(&b, "      - %s\n", t)
			}
		}

		if hc != nil && !hc.Disable {
			b.WriteString("    healthcheck:\n")
			if len(hc.Test) > 0 {
				b.WriteString("      test:\n")
				for _, t := range hc.Test {
					fmt.Fprintf(&b, "        - \"%s\"\n", t)
				}
			} else if hc.TestURL != "" {
				fmt.Fprintf(&b, "      test: [\"CMD\", \"wget\", \"-q\", \"-O\", \"/dev/null\", \"%s\"]\n", hc.TestURL)
			}
			if hc.StartPeriod != "" {
				fmt.Fprintf(&b, "      start_period: %s\n", hc.StartPeriod)
			}
			if hc.Interval != "" {
				fmt.Fprintf(&b, "      interval: %s\n", hc.Interval)
			}
			if hc.Timeout != "" {
				fmt.Fprintf(&b, "      timeout: %s\n", hc.Timeout)
			}
			if hc.Retries > 0 {
				fmt.Fprintf(&b, "      retries: %d\n", hc.Retries)
			}
		}

		if len(deps) > 0 {
			b.WriteString("    depends_on:\n")
			for _, d := range deps {
				fmt.Fprintf(&b, "      - %s\n", d)
			}
		}
	}

	writeService("app", meta.GetResolvedImage(meta.AppImage), meta.EnvVars, meta.HealthCk, meta.DependsOn, manifest.ServiceDef{})

	for name, svc := range meta.Services {
		writeService(name, meta.GetResolvedImage(svc.Image), svc.Environment, svc.HealthCheck, svc.DependsOn, svc)
	}

	return os.WriteFile(filepath.Join(dir, "docker-compose.yaml"), []byte(b.String()), 0644)
}

func writeEntryConfig(uiDir string, meta *manifest.ManifestMeta, appname string, log func(string, ...any)) error {
	log("writing entry config")

	entries := meta.Entries

	hasUIEntry := false
	for _, e := range entries {
		if e.Path == "/" || (!strings.HasPrefix(e.Path, "/?") && e.Path != "") {
			hasUIEntry = true
			break
		}
	}
	if !hasUIEntry {
		entries = []manifest.EntryDef{{ID: "main", Title: meta.Name, Path: "/"}}
	}

	var b strings.Builder
	b.WriteString("{\n")
	b.WriteString("  \".url\": {\n")

	for i, e := range entries {
		eid := fmt.Sprintf("%s.%s", appname, e.ID)
		title := meta.GetEntryTitle(e)
		path := e.Path
		if path == "" {
			path = "/"
		}

		fmt.Fprintf(&b, "    \"%s\": {\n", eid)
		fmt.Fprintf(&b, "      \"title\": \"%s\",\n", escapeJSON(title))
		fmt.Fprintf(&b, "      \"icon\": \"images/icon_{0}.png\",\n")
		b.WriteString("      \"type\": \"url\",\n")
		if meta.AppImage != "" {
			b.WriteString("      \"protocol\": \"http\",\n")
			fmt.Fprintf(&b, "      \"port\": \"%s\",\n", meta.ImagePort())
		}
		fmt.Fprintf(&b, "      \"url\": \"%s\",\n", escapeJSON(path))
		b.WriteString("      \"allUsers\": true\n")

		if i < len(entries)-1 {
			b.WriteString("    },\n")
		} else {
			b.WriteString("    }\n")
		}
	}

	b.WriteString("  }\n")
	b.WriteString("}\n")

	return os.WriteFile(filepath.Join(uiDir, "config"), []byte(b.String()), 0644)
}

func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

func writeCmdScripts(dir string, meta *manifest.ManifestMeta, log func(string, ...any)) error {
	log("writing cmd scripts")

	isDocker := meta.AppImage != ""
	var mainScript string

	if isDocker {
		mainScript = `#!/bin/bash
FILE_PATH="${TRIM_APPDEST}/docker/docker-compose.yaml"

is_docker_running () {
    if [ -f "$FILE_PATH" ]; then
        docker compose -f "$FILE_PATH" ps --services --filter "status=running" 2>/dev/null | grep -q . && return 0
    fi
    return 1
}

case $1 in
start)
    docker compose -f "$FILE_PATH" up -d
    exit $?
    ;;
stop)
    docker compose -f "$FILE_PATH" down
    exit $?
    ;;
status)
    if is_docker_running; then
        exit 0
    else
        exit 3
    fi
    ;;
*)
    exit 1
    ;;
esac
`
	} else {
		mainScript = `#!/bin/bash
case $1 in
start)
    if [ -f "${TRIM_APPDEST}/start.sh" ]; then
        bash "${TRIM_APPDEST}/start.sh"
        exit $?
    fi
    exit 0
    ;;
stop)
    if [ -f "${TRIM_APPDEST}/stop.sh" ]; then
        bash "${TRIM_APPDEST}/stop.sh"
        exit $?
    fi
    exit 0
    ;;
status)
    if [ -f "${TRIM_APPDEST}/status.sh" ]; then
        bash "${TRIM_APPDEST}/status.sh"
        exit $?
    fi
    exit 3
    ;;
*)
    exit 1
    ;;
esac
`
	}

	for _, name := range []string{"main", "install_init", "install_callback", "uninstall_init", "uninstall_callback", "upgrade_init", "upgrade_callback", "config_init", "config_callback"} {
		content := "#!/bin/bash\nexit 0\n"
		switch name {
		case "main":
			content = mainScript
		case "uninstall_callback":
			content = "#!/bin/bash\nif [ \"$DELETE_DATA\" = \"true\" ]; then\n    echo \"User requested full data deletion\"\nfi\nexit 0\n"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0755); err != nil {
			return fmt.Errorf("write cmd %s: %w", name, err)
		}
	}

	return nil
}

func writeConfig(configDir string, meta *manifest.ManifestMeta, appname string, log func(string, ...any)) error {
	log("writing config files")

	isDocker := meta.AppImage != ""

	if isDocker {
		resource := fmt.Sprintf(`{
    "docker-project": {
        "projects": [
            {
                "name": "%s-stack",
                "path": "docker"
            }
        ]
    }
}
`, appname)
		if err := os.WriteFile(filepath.Join(configDir, "resource"), []byte(resource), 0644); err != nil {
			return fmt.Errorf("write resource: %w", err)
		}
	} else {
		resource := `{
    "data-share": {
        "shares": []
    }
}
`
		if err := os.WriteFile(filepath.Join(configDir, "resource"), []byte(resource), 0644); err != nil {
			return fmt.Errorf("write resource: %w", err)
		}
	}

	privilege := `{
    "defaults": {
        "username": "app",
        "groupname": "app"
    }
}
`
	return os.WriteFile(filepath.Join(configDir, "privilege"), []byte(privilege), 0644)
}

func writeIcons(dir string, pkg *lpk.LpkPackage, log func(string, ...any)) error {
	log("writing icons")

	if pkg.IconPng != nil {
		if err := os.WriteFile(filepath.Join(dir, "ICON.PNG"), pkg.IconPng, 0644); err != nil {
			return fmt.Errorf("write icon: %w", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ICON_256.PNG"), pkg.IconPng, 0644); err != nil {
			return fmt.Errorf("write icon 256: %w", err)
		}
		uiImagesDir := filepath.Join(dir, "app", "ui", "images")
		if err := os.MkdirAll(uiImagesDir, 0755); err != nil {
			return fmt.Errorf("mkdir ui images: %w", err)
		}
		if err := os.WriteFile(filepath.Join(uiImagesDir, "icon_64.png"), pkg.IconPng, 0644); err != nil {
			return fmt.Errorf("write icon 64: %w", err)
		}
		if err := os.WriteFile(filepath.Join(uiImagesDir, "icon_256.png"), pkg.IconPng, 0644); err != nil {
			return fmt.Errorf("write icon 256: %w", err)
		}
	} else {
		log("no icon.png found, creating placeholder")
		placeholder := make([]byte, 137)
		copy(placeholder, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
		for _, name := range []string{"ICON.PNG", "ICON_256.PNG"} {
			if err := os.WriteFile(filepath.Join(dir, name), placeholder, 0644); err != nil {
				return fmt.Errorf("write placeholder %s: %w", name, err)
			}
		}
	}

	return nil
}

func writeLicense(dir string, meta *manifest.ManifestMeta, log func(string, ...any)) error {
	log("writing license")

	var b strings.Builder
	b.WriteString("License: ")
	if meta.License != "" {
		b.WriteString(meta.License)
	} else {
		b.WriteString("MIT")
	}
	b.WriteString("\n")

	if meta.Homepage != "" {
		fmt.Fprintf(&b, "Homepage: %s\n", meta.Homepage)
	}
	if meta.Author != "" {
		fmt.Fprintf(&b, "Author: %s\n", meta.Author)
	}
	b.WriteString("\nThis package was converted from LPK format by lpk2fpk.\n")

	return os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(b.String()), 0644)
}

func writeWizard(dir string, log func(string, ...any)) error {
	log("writing wizard configs")

	for _, w := range []string{"install", "uninstall", "upgrade", "config"} {
		if err := os.MkdirAll(filepath.Join(dir, w), 0755); err != nil {
			return fmt.Errorf("mkdir wizard %s: %w", w, err)
		}
	}
	return nil
}

func buildAppTgz(appDir, buildDir string, log func(string, ...any)) error {
	log("building app.tgz")

	entries, err := os.ReadDir(appDir)
	if err != nil {
		return fmt.Errorf("read app dir: %w", err)
	}

	if len(entries) == 0 {
		log("app/ directory is empty, creating minimal app.tgz")
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		tw.Close()
		gw.Close()
		return os.WriteFile(filepath.Join(buildDir, "app.tgz"), buf.Bytes(), 0644)
	}

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	err = filepath.Walk(appDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appDir, path)
		if err != nil || rel == "." {
			return nil
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("tar header for %s: %w", rel, err)
		}
		hdr.Name = rel
		if info.IsDir() {
			hdr.Typeflag = tar.TypeDir
			hdr.Size = 0
		}

		if err := tw.WriteHeader(hdr); err != nil {
			return fmt.Errorf("write header %s: %w", rel, err)
		}

		if !info.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}
			if _, err := tw.Write(data); err != nil {
				return fmt.Errorf("write data %s: %w", rel, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk app dir: %w", err)
	}

	tw.Close()
	gw.Close()
	return os.WriteFile(filepath.Join(buildDir, "app.tgz"), buf.Bytes(), 0644)
}

func addFileToTar(tw *tar.Writer, src, dst string, log func(string, ...any)) error {
	data, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			log("  skipping %s (not found)", dst)
			return nil
		}
		return fmt.Errorf("read %s: %w", src, err)
	}

	hdr := &tar.Header{
		Name:     dst,
		Size:     int64(len(data)),
		Mode:     0644,
		Typeflag: tar.TypeReg,
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return fmt.Errorf("write tar header %s: %w", dst, err)
	}
	if _, err := tw.Write(data); err != nil {
		return fmt.Errorf("write tar data %s: %w", dst, err)
	}
	return nil
}

func addDirToTar(tw *tar.Writer, src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read dir %s: %w", src, err)
	}

	for _, entry := range entries {
		fullPath := filepath.Join(src, entry.Name())
		archiveName := dst + "/" + entry.Name()

		if entry.IsDir() {
			if err := tw.WriteHeader(&tar.Header{
				Name:     archiveName + "/",
				Mode:     0755,
				Typeflag: tar.TypeDir,
			}); err != nil {
				return fmt.Errorf("write dir header %s: %w", archiveName, err)
			}
			continue
		}

		data, err := os.ReadFile(fullPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", fullPath, err)
		}

		perm := int64(0644)
		if dst == "cmd" {
			perm = 0755
		}

		hdr := &tar.Header{
			Name:     archiveName,
			Size:     int64(len(data)),
			Mode:     perm,
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return fmt.Errorf("write file header %s: %w", archiveName, err)
		}
		if _, err := tw.Write(data); err != nil {
			return fmt.Errorf("write file data %s: %w", archiveName, err)
		}
	}
	return nil
}
