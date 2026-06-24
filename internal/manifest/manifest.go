package manifest

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type ManifestMeta struct {
	Package   string
	Version   string
	Name      string
	Desc      string
	Author    string
	License   string
	Homepage  string
	MinOSVer  string
	AppImage  string
	Subdomain string
	GPUAccel  bool
	USBAccel  bool
	KVMAccel  bool
	MultiInst bool
	Workdir   string
	RunAs     string
	User      string

	Entries   []EntryDef
	Routes    []string
	Upstreams []UpstreamDef
	Ingress   []IngressDef
	EnvVars   []string
	HealthCk  *HealthCheckDef
	DependsOn []string

	Services    map[string]ServiceDef
	ExtConfig   ExtConfigInfo
	Permissions PermissionsInfo
	Locales     map[string]LocaleInfo
}

type EntryDef struct {
	ID    string
	Title string
	Path  string
}

type UpstreamDef struct {
	Location  string
	Backend   string
	LaunchCmd string
}

type IngressDef struct {
	Protocol string
	Port     int
	Service  string
}

type HealthCheckDef struct {
	Test        []string
	Disable     bool
	TestURL     string
	StartPeriod string
	Timeout     string
	Interval    string
	Retries     int
}

type ServiceDef struct {
	Image       string
	Environment []string
	Command     string
	Entrypoint  *string
	DependsOn   []string
	Binds       []string
	HealthCheck *HealthCheckDef
	ShmSize     string
	NetworkMode string
	User        string
	RunAs       string
	Tmpfs       []string
	CPUShares   int64
	CPUs        float32
	MemLimit    string
	Init        bool
	Workdir     string
}

type ExtConfigInfo struct {
	DocAccess   bool
	MediaAccess bool
	ClientFS    bool
}

type PermissionsInfo struct {
	Required []string
	Optional []string
}

type LocaleInfo struct {
	Name        string
	Desc        string
	EntryTitles map[string]string
}

type yamlNode struct {
	value    string
	children map[string][]*yamlNode
	seq      []*yamlNode
}

func parseYAML(yml string) *yamlNode {
	root := &yamlNode{children: make(map[string][]*yamlNode)}
	lines := strings.Split(yml, "\n")

	var parents []*yamlNode
	var parentIndents []int

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(line) - len(strings.TrimLeft(line, " "))

		for len(parentIndents) > 0 && indent <= parentIndents[len(parentIndents)-1] {
			parents = parents[:len(parents)-1]
			parentIndents = parentIndents[:len(parentIndents)-1]
		}

		var parent *yamlNode
		if len(parents) > 0 {
			parent = parents[len(parents)-1]
		}

		if strings.HasPrefix(trimmed, "- ") {
			item := strings.TrimPrefix(trimmed, "- ")
			node := &yamlNode{children: make(map[string][]*yamlNode)}
			if idx := strings.Index(item, ": "); idx >= 0 {
				key := strings.TrimSpace(item[:idx])
				val := trimQuotes(strings.TrimSpace(item[idx+2:]))
				child := &yamlNode{value: val, children: make(map[string][]*yamlNode)}
				node.children[key] = []*yamlNode{child}
				if val == "" {
					parents = append(parents, child)
					parentIndents = append(parentIndents, indent+2)
				}
			} else if strings.HasSuffix(item, ":") {
				key := strings.TrimSuffix(item, ":")
				child := &yamlNode{children: make(map[string][]*yamlNode)}
				node.children[key] = []*yamlNode{child}
				parents = append(parents, child)
				parentIndents = append(parentIndents, indent+2)
			} else {
				node.value = trimQuotes(item)
			}
			if parent != nil {
				parent.seq = append(parent.seq, node)
			}
			parents = append(parents, node)
			parentIndents = append(parentIndents, indent)
			continue
		}

		if idx := strings.Index(trimmed, ":"); idx >= 0 {
			key := strings.TrimSpace(trimmed[:idx])
			val := trimQuotes(strings.TrimSpace(trimmed[idx+1:]))

			node := &yamlNode{value: val, children: make(map[string][]*yamlNode)}

			if parent != nil {
				parent.children[key] = append(parent.children[key], node)
			} else {
				root.children[key] = append(root.children[key], node)
			}

			if val == "" {
				parents = append(parents, node)
				parentIndents = append(parentIndents, indent)
			}
		}
	}

	return root
}

func trimQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func (n *yamlNode) getString(path ...string) string {
	current := n
	for _, p := range path {
		if current == nil {
			return ""
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return ""
		}
		current = items[0]
	}
	if current == nil {
		return ""
	}
	return current.value
}

func (n *yamlNode) getBool(path ...string) bool {
	v := strings.ToLower(n.getString(path...))
	return v == "true" || v == "yes"
}

func (n *yamlNode) get(path ...string) *yamlNode {
	current := n
	for _, p := range path {
		if current == nil {
			return nil
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return nil
		}
		current = items[0]
	}
	return current
}

func (n *yamlNode) getStrings(path ...string) []string {
	current := n
	for _, p := range path {
		if current == nil {
			return nil
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return nil
		}
		current = items[0]
	}
	if current == nil {
		return nil
	}

	if len(current.seq) > 0 {
		result := make([]string, 0, len(current.seq))
		for _, s := range current.seq {
			val := s.getString()
			if val != "" {
				result = append(result, val)
			}
		}
		return result
	}

	val := current.getString()
	if val != "" {
		return []string{val}
	}
	return nil
}

func (n *yamlNode) getSeq(path ...string) []*yamlNode {
	current := n
	for _, p := range path {
		if current == nil {
			return nil
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return nil
		}
		current = items[0]
	}
	if current == nil {
		return nil
	}
	if len(current.seq) > 0 {
		return current.seq
	}
	return nil
}

func (n *yamlNode) getMap(path ...string) map[string]*yamlNode {
	current := n
	for _, p := range path {
		if current == nil {
			return nil
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return nil
		}
		current = items[0]
	}
	if current == nil {
		return nil
	}

	result := make(map[string]*yamlNode, len(current.children))
	for k, vals := range current.children {
		if len(vals) > 0 {
			result[k] = vals[0]
		}
	}
	return result
}

func (n *yamlNode) getChildren(path ...string) map[string][]*yamlNode {
	current := n
	for _, p := range path {
		if current == nil {
			return nil
		}
		items, ok := current.children[p]
		if !ok || len(items) == 0 {
			return nil
		}
		current = items[0]
	}
	if current == nil {
		return nil
	}
	return current.children
}

func ParseManifest(manifestYml, packageYml string) (*ManifestMeta, error) {
	m := &ManifestMeta{
		Services: make(map[string]ServiceDef),
		Locales:  make(map[string]LocaleInfo),
	}

	if packageYml != "" {
		node := parseYAML(packageYml)
		parsePackageNode(m, node)
	}
	if manifestYml != "" {
		node := parseYAML(manifestYml)
		parseManifestNode(m, node)
	}

	if m.Name == "" {
		m.Name = m.Package
	}
	if m.Version == "" {
		m.Version = "0.0.1"
	}
	if m.Desc == "" {
		m.Desc = m.Name
	}

	return m, nil
}

func parsePackageNode(m *ManifestMeta, node *yamlNode) {
	m.Package = node.getString("package")
	m.Version = node.getString("version")
	m.Name = node.getString("name")
	m.Desc = node.getString("description")
	m.Author = node.getString("author")
	m.License = node.getString("license")
	m.Homepage = node.getString("homepage")
	m.MinOSVer = node.getString("min_os_version")

	m.Permissions.Required = node.getStrings("permissions", "required")
	m.Permissions.Optional = node.getStrings("permissions", "optional")

	if locales := node.getMap("locales"); locales != nil {
		for lang, ln := range locales {
			li := LocaleInfo{EntryTitles: make(map[string]string)}
			if lv := ln.getString("name"); lv != "" {
				li.Name = lv
			}
			if lv := ln.getString("description"); lv != "" {
				li.Desc = lv
			}
			for k, vals := range ln.children {
				if strings.HasPrefix(k, "entries.") {
					part := strings.TrimPrefix(k, "entries.")
					if len(vals) > 0 {
						li.EntryTitles[part] = vals[0].getString()
					}
				}
			}
			m.Locales[lang] = li
		}
	}
}

func parseManifestNode(m *ManifestMeta, node *yamlNode) {
	if app := node.get("application"); app != nil {
		m.AppImage = app.getString("image")
		m.Subdomain = app.getString("subdomain")
		m.GPUAccel = app.getBool("gpu_accel")
		m.USBAccel = app.getBool("usb_accel")
		m.KVMAccel = app.getBool("kvm_accel")
		m.MultiInst = app.getBool("multi_instance")
		m.Workdir = app.getString("workdir")
		m.RunAs = app.getString("run_as")
		m.User = app.getString("user")

		if entries := app.getSeq("entries"); entries != nil {
			for _, e := range entries {
				ed := EntryDef{
					ID:    e.getString("id"),
					Title: e.getString("title"),
					Path:  e.getString("path"),
				}
				if ed.ID != "" {
					m.Entries = append(m.Entries, ed)
				}
			}
		}

		m.Routes = node.getStrings("application", "routes")

		if upstreams := app.getSeq("upstreams"); upstreams != nil {
			for _, u := range upstreams {
				ud := UpstreamDef{
					Location:  u.getString("location"),
					Backend:   u.getString("backend"),
					LaunchCmd: u.getString("backend_launch_command"),
				}
				m.Upstreams = append(m.Upstreams, ud)
			}
		}

		if ingress := app.getSeq("ingress"); ingress != nil {
			for _, ig := range ingress {
				igd := IngressDef{
					Protocol: ig.getString("protocol"),
					Service:  ig.getString("service"),
				}
				portStr := ig.getString("port")
				if portStr != "" {
					fmt.Sscanf(portStr, "%d", &igd.Port)
				}
				m.Ingress = append(m.Ingress, igd)
			}
		}

		m.EnvVars = extractEnvFromNode(app.get("environment"))
		m.DependsOn = app.getStrings("depends_on")

		if hc := app.get("health_check"); hc != nil {
			m.HealthCk = &HealthCheckDef{
				Disable:     hc.getBool("disable"),
				TestURL:     hc.getString("test_url"),
				StartPeriod: hc.getString("start_period"),
				Timeout:     hc.getString("timeout"),
			}
		}
	}

	if ext := node.get("ext_config"); ext != nil {
		m.ExtConfig.DocAccess = ext.getBool("enable_document_access")
		m.ExtConfig.MediaAccess = ext.getBool("enable_media_access")
		m.ExtConfig.ClientFS = ext.getBool("enable_clientfs_access")
	}

	if svcs := node.getChildren("services"); svcs != nil {
		for name, svcList := range svcs {
			if len(svcList) == 0 {
				continue
			}
			svc := svcList[0]
			sd := ServiceDef{
				Image:       svc.getString("image"),
				Command:     svc.getString("command"),
				ShmSize:     svc.getString("shm_size"),
				NetworkMode: svc.getString("network_mode"),
				User:        svc.getString("user"),
				RunAs:       svc.getString("run_as"),
				MemLimit:    svc.getString("mem_limit"),
				Workdir:     svc.getString("workdir"),
				Init:        svc.getBool("init"),
			}

			if ep := svc.getString("entrypoint"); ep != "" {
				sd.Entrypoint = &ep
			}

			sd.Environment = extractEnvFromNode(svc.get("environment"))
			sd.DependsOn = svc.getStrings("depends_on")
			sd.Binds = svc.getStrings("binds")
			sd.Tmpfs = svc.getStrings("tmpfs")

			if hc := svc.get("healthcheck"); hc != nil {
				sd.HealthCheck = &HealthCheckDef{
					Disable:     hc.getBool("disable"),
					Test:        hc.getStrings("test"),
					StartPeriod: hc.getString("start_period"),
					Interval:    hc.getString("interval"),
					Timeout:     hc.getString("timeout"),
				}
				retriesStr := hc.getString("retries")
				if retriesStr != "" {
					fmt.Sscanf(retriesStr, "%d", &sd.HealthCheck.Retries)
				}
			}

			m.Services[name] = sd
		}
	}
}

func extractEnvFromNode(env *yamlNode) []string {
	if env == nil {
		return nil
	}
	if len(env.seq) > 0 {
		result := make([]string, 0, len(env.seq))
		for _, e := range env.seq {
			if e.value != "" {
				result = append(result, e.value)
			}
		}
		return result
	}
	result := make([]string, 0, len(env.children))
	for k, vals := range env.children {
		if len(vals) > 0 {
			v := vals[0].getString()
			if v != "" {
				result = append(result, k+"="+v)
			}
		}
	}
	slices.Sort(result)
	return result
}

func (m *ManifestMeta) AppName() string {
	parts := strings.Split(m.Package, ".")
	return parts[len(parts)-1]
}

func (m *ManifestMeta) Sanitize(s string) string {
	return replacer.ReplaceAllString(s, "-")
}

func (m *ManifestMeta) GetResolvedImage(image string) string {
	if image == "" {
		return ""
	}
	image = strings.TrimPrefix(image, "embed:")
	if idx := strings.Index(image, "@sha256:"); idx >= 0 {
		image = image[:idx]
	}
	return image
}

func (m *ManifestMeta) GetEntryTitle(e EntryDef) string {
	for _, lang := range []string{"zh-CN", "zh_CN", "zh", "en"} {
		if li, ok := m.Locales[lang]; ok {
			if t, ok := li.EntryTitles[e.ID]; ok && t != "" {
				return t
			}
		}
	}
	if e.Title != "" {
		return e.Title
	}
	return e.ID
}

func (m *ManifestMeta) ImagePort() string {
	for _, ig := range m.Ingress {
		if ig.Port > 0 {
			return fmt.Sprintf("%d", ig.Port)
		}
	}
	return "8080"
}

var replacer = regexp.MustCompile(`[^a-zA-Z0-9_-]`)
