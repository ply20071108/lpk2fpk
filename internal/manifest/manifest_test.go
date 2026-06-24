package manifest

import (
	"strings"
	"testing"
)

func TestParseYAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		yaml string
		path []string
		want string
	}{
		{
			name: "simple key value",
			yaml: "package: cloud.lazycat.catlink.wechat",
			path: []string{"package"},
			want: "cloud.lazycat.catlink.wechat",
		},
		{
			name: "dotted version string",
			yaml: "version: 1.2.3",
			path: []string{"version"},
			want: "1.2.3",
		},
		{
			name: "unquoted value with spaces",
			yaml: "name: WeChat",
			path: []string{"name"},
			want: "WeChat",
		},
		{
			name: "value with colon (URL-like)",
			yaml: "image: myimage:latest",
			path: []string{"image"},
			want: "myimage:latest",
		},
		{
			name: "nested map",
			yaml: "application:\n  image: myimg\n  subdomain: app",
			path: []string{"application", "subdomain"},
			want: "app",
		},
		{
			name: "comment lines ignored",
			yaml: "# comment\npackage: test\n# another comment\n",
			path: []string{"package"},
			want: "test",
		},
		{
			name: "empty value returns empty",
			yaml: "key: ",
			path: []string{"key"},
			want: "",
		},
		{
			name: "missing key returns empty",
			yaml: "package: x",
			path: []string{"nonexistent"},
			want: "",
		},
		{
			name: "empty yaml returns empty",
			yaml: "",
			path: []string{"package"},
			want: "",
		},
		{
			name: "blank lines ignored",
			yaml: "package: test\n\nversion: 2",
			path: []string{"version"},
			want: "2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			node := parseYAML(tt.yaml)
			got := node.getString(tt.path...)
			if got != tt.want {
				t.Errorf("getString(%v) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestParseYAML_Seq(t *testing.T) {
	t.Parallel()

	t.Run("seq of strings", func(t *testing.T) {
		t.Parallel()
		yml := "routes:\n  - /\n  - /api\n  - /health"
		node := parseYAML(yml)
		got := node.getStrings("routes")
		want := []string{"/", "/api", "/health"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("routes[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("seq of maps", func(t *testing.T) {
		t.Parallel()
		yml := "entries:\n  - id: main\n    title: My App\n  - id: admin\n    title: Admin"
		node := parseYAML(yml)
		seq := node.getSeq("entries")
		if len(seq) != 2 {
			t.Fatalf("got %d entries, want 2", len(seq))
		}
		if got := seq[0].getString("id"); got != "main" {
			t.Errorf("entries[0].id = %q, want %q", got, "main")
		}
		if got := seq[0].getString("title"); got != "My App" {
			t.Errorf("entries[0].title = %q, want %q", got, "My App")
		}
		if got := seq[1].getString("id"); got != "admin" {
			t.Errorf("entries[1].id = %q, want %q", got, "admin")
		}
	})

	t.Run("seq items with colons in value", func(t *testing.T) {
		t.Parallel()
		yml := "binds:\n  - /data:/var/lib/data\n  - /log:/var/log"
		node := parseYAML(yml)
		got := node.getStrings("binds")
		want := []string{"/data:/var/lib/data", "/log:/var/log"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("binds[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("seq with nested key-colon map", func(t *testing.T) {
		t.Parallel()
		yml := "list:\n  - key: value\n    nested:\n      deep: yes"
		node := parseYAML(yml)
		seq := node.getSeq("list")
		if len(seq) != 1 {
			t.Fatalf("got %d items, want 1", len(seq))
		}
		if got := seq[0].getString("key"); got != "value" {
			t.Errorf("key = %q, want %q", got, "value")
		}
		nested := seq[0].get("nested")
		if nested == nil {
			t.Fatal("nested is nil")
		}
		if got := nested.getString("deep"); got != "yes" {
			t.Errorf("nested.deep = %q, want %q", got, "yes")
		}
	})
}

func TestParseYAML_Bool(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		yaml string
		path []string
		want bool
	}{
		{name: "true", yaml: "flag: true", path: []string{"flag"}, want: true},
		{name: "false", yaml: "flag: false", path: []string{"flag"}, want: false},
		{name: "yes", yaml: "flag: yes", path: []string{"flag"}, want: true},
		{name: "no", yaml: "flag: no", path: []string{"flag"}, want: false},
		{name: "empty is false", yaml: "flag: ", path: []string{"flag"}, want: false},
		{name: "missing is false", yaml: "other: true", path: []string{"flag"}, want: false},
		{name: "nested true", yaml: "app:\n  gpu: true", path: []string{"app", "gpu"}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			node := parseYAML(tt.yaml)
			got := node.getBool(tt.path...)
			if got != tt.want {
				t.Errorf("getBool(%v) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestParseManifest_PackageFields(t *testing.T) {
	t.Parallel()

	yml := `package: cloud.lazycat.catlink.wechat
version: 1.2.3
name: WeChat
description: 微信
author: Tencent
license: MIT
homepage: https://weixin.qq.com
min_os_version: "2.0"
permissions:
  required:
    - camera
    - microphone
  optional:
    - location
locales:
  zh-CN:
    name: 微信
    description: 微信聊天工具
    entries.main: 主界面
  en:
    name: WeChat
    description: WeChat messaging app
    entries.main: Home
`

	meta, err := ParseManifest("", yml)
	if err != nil {
		t.Fatal(err)
	}

	if meta.Package != "cloud.lazycat.catlink.wechat" {
		t.Errorf("Package = %q, want %q", meta.Package, "cloud.lazycat.catlink.wechat")
	}
	if meta.Version != "1.2.3" {
		t.Errorf("Version = %q, want %q", meta.Version, "1.2.3")
	}
	if meta.Name != "WeChat" {
		t.Errorf("Name = %q, want %q", meta.Name, "WeChat")
	}
	if meta.Desc != "微信" {
		t.Errorf("Desc = %q, want %q", meta.Desc, "微信")
	}
	if meta.Author != "Tencent" {
		t.Errorf("Author = %q, want %q", meta.Author, "Tencent")
	}
	if meta.License != "MIT" {
		t.Errorf("License = %q, want %q", meta.License, "MIT")
	}
	if meta.Homepage != "https://weixin.qq.com" {
		t.Errorf("Homepage = %q, want %q", meta.Homepage, "https://weixin.qq.com")
	}
	if meta.MinOSVer != "2.0" {
		t.Errorf("MinOSVer = %q, want %q", meta.MinOSVer, "2.0")
	}
}

func TestParseManifest_Permissions(t *testing.T) {
	t.Parallel()

	yml := `package: test
permissions:
  required:
    - camera
    - microphone
  optional:
    - location
`

	meta, err := ParseManifest("", yml)
	if err != nil {
		t.Fatal(err)
	}

	wantRequired := []string{"camera", "microphone"}
	if len(meta.Permissions.Required) != len(wantRequired) {
		t.Fatalf("Required permissions = %v, want %v", meta.Permissions.Required, wantRequired)
	}
	for i := range wantRequired {
		if meta.Permissions.Required[i] != wantRequired[i] {
			t.Errorf("Required[%d] = %q, want %q", i, meta.Permissions.Required[i], wantRequired[i])
		}
	}

	wantOptional := []string{"location"}
	if len(meta.Permissions.Optional) != len(wantOptional) {
		t.Fatalf("Optional permissions = %v, want %v", meta.Permissions.Optional, wantOptional)
	}
	for i := range wantOptional {
		if meta.Permissions.Optional[i] != wantOptional[i] {
			t.Errorf("Optional[%d] = %q, want %q", i, meta.Permissions.Optional[i], wantOptional[i])
		}
	}
}

func TestParseManifest_LocalesEntryTitles(t *testing.T) {
	t.Parallel()

	yml := `package: test
locales:
  zh-CN:
    name: 测试
    entries.main: 主页
    entries.admin: 管理
  en:
    name: Test
    entries.main: Home
`

	meta, err := ParseManifest("", yml)
	if err != nil {
		t.Fatal(err)
	}

	zh, ok := meta.Locales["zh-CN"]
	if !ok {
		t.Fatal("zh-CN locale not found")
	}
	if zh.Name != "测试" {
		t.Errorf("zh-CN name = %q, want %q", zh.Name, "测试")
	}
	if zh.EntryTitles["main"] != "主页" {
		t.Errorf("zh-CN entries.main = %q, want %q", zh.EntryTitles["main"], "主页")
	}
	if zh.EntryTitles["admin"] != "管理" {
		t.Errorf("zh-CN entries.admin = %q, want %q", zh.EntryTitles["admin"], "管理")
	}

	en, ok := meta.Locales["en"]
	if !ok {
		t.Fatal("en locale not found")
	}
	if en.EntryTitles["main"] != "Home" {
		t.Errorf("en entries.main = %q, want %q", en.EntryTitles["main"], "Home")
	}
}

func TestParseManifest_ApplicationFields(t *testing.T) {
	t.Parallel()

	yml := `application:
  image: myapp:latest
  subdomain: myapp
  gpu_accel: true
  usb_accel: false
  kvm_accel: true
  multi_instance: false
  workdir: /app
  run_as: root
  user: appuser
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if meta.AppImage != "myapp:latest" {
		t.Errorf("AppImage = %q, want %q", meta.AppImage, "myapp:latest")
	}
	if meta.Subdomain != "myapp" {
		t.Errorf("Subdomain = %q, want %q", meta.Subdomain, "myapp")
	}
	if !meta.GPUAccel {
		t.Error("GPUAccel should be true")
	}
	if meta.USBAccel {
		t.Error("USBAccel should be false")
	}
	if !meta.KVMAccel {
		t.Error("KVMAccel should be true")
	}
	if meta.MultiInst {
		t.Error("MultiInst should be false")
	}
	if meta.Workdir != "/app" {
		t.Errorf("Workdir = %q, want %q", meta.Workdir, "/app")
	}
	if meta.RunAs != "root" {
		t.Errorf("RunAs = %q, want %q", meta.RunAs, "root")
	}
	if meta.User != "appuser" {
		t.Errorf("User = %q, want %q", meta.User, "appuser")
	}
}

func TestParseManifest_Entries(t *testing.T) {
	t.Parallel()

	yml := `application:
  entries:
    - id: main
      title: My App
      path: /
    - id: admin
      title: Admin Panel
      path: /admin
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(meta.Entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(meta.Entries))
	}

	if meta.Entries[0].ID != "main" {
		t.Errorf("Entries[0].ID = %q, want %q", meta.Entries[0].ID, "main")
	}
	if meta.Entries[0].Title != "My App" {
		t.Errorf("Entries[0].Title = %q, want %q", meta.Entries[0].Title, "My App")
	}
	if meta.Entries[0].Path != "/" {
		t.Errorf("Entries[0].Path = %q, want %q", meta.Entries[0].Path, "/")
	}

	if meta.Entries[1].ID != "admin" {
		t.Errorf("Entries[1].ID = %q, want %q", meta.Entries[1].ID, "admin")
	}
}

func TestParseManifest_Upstreams(t *testing.T) {
	t.Parallel()

	yml := `application:
  upstreams:
    - location: /
      backend: http://localhost:8080
      backend_launch_command: node server.js
    - location: /api
      backend: http://localhost:8081
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(meta.Upstreams) != 2 {
		t.Fatalf("got %d upstreams, want 2", len(meta.Upstreams))
	}

	if meta.Upstreams[0].Location != "/" {
		t.Errorf("Upstreams[0].Location = %q, want %q", meta.Upstreams[0].Location, "/")
	}
	if meta.Upstreams[0].Backend != "http://localhost:8080" {
		t.Errorf("Upstreams[0].Backend = %q, want %q", meta.Upstreams[0].Backend, "http://localhost:8080")
	}
	if meta.Upstreams[0].LaunchCmd != "node server.js" {
		t.Errorf("Upstreams[0].LaunchCmd = %q, want %q", meta.Upstreams[0].LaunchCmd, "node server.js")
	}
	if meta.Upstreams[1].Location != "/api" {
		t.Errorf("Upstreams[1].Location = %q, want %q", meta.Upstreams[1].Location, "/api")
	}
}

func TestParseManifest_Ingress(t *testing.T) {
	t.Parallel()

	yml := `application:
  ingress:
    - protocol: http
      port: 8080
      service: app
    - protocol: https
      port: 8443
      service: web
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(meta.Ingress) != 2 {
		t.Fatalf("got %d ingress rules, want 2", len(meta.Ingress))
	}

	if meta.Ingress[0].Protocol != "http" {
		t.Errorf("Ingress[0].Protocol = %q, want %q", meta.Ingress[0].Protocol, "http")
	}
	if meta.Ingress[0].Port != 8080 {
		t.Errorf("Ingress[0].Port = %d, want %d", meta.Ingress[0].Port, 8080)
	}
	if meta.Ingress[0].Service != "app" {
		t.Errorf("Ingress[0].Service = %q, want %q", meta.Ingress[0].Service, "app")
	}

	if meta.Ingress[1].Port != 8443 {
		t.Errorf("Ingress[1].Port = %d, want %d", meta.Ingress[1].Port, 8443)
	}
}

func TestParseManifest_Environment(t *testing.T) {
	t.Parallel()

	t.Run("list style", func(t *testing.T) {
		t.Parallel()
		yml := `application:
  environment:
    - FOO=bar
    - BAZ=qux
`
		meta, err := ParseManifest(yml, "")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"FOO=bar", "BAZ=qux"}
		if len(meta.EnvVars) != len(want) {
			t.Fatalf("EnvVars = %v, want %v", meta.EnvVars, want)
		}
		for i := range want {
			if meta.EnvVars[i] != want[i] {
				t.Errorf("EnvVars[%d] = %q, want %q", i, meta.EnvVars[i], want[i])
			}
		}
	})

	t.Run("map style", func(t *testing.T) {
		t.Parallel()
		yml := `application:
  environment:
    FOO: bar
    BAZ: qux
`
		meta, err := ParseManifest(yml, "")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"BAZ=qux", "FOO=bar"}
		if len(meta.EnvVars) != len(want) {
			t.Fatalf("EnvVars = %v, want %v", meta.EnvVars, want)
		}
		for i := range want {
			if meta.EnvVars[i] != want[i] {
				t.Errorf("EnvVars[%d] = %q, want %q", i, meta.EnvVars[i], want[i])
			}
		}
	})
}

func TestParseManifest_Services(t *testing.T) {
	t.Parallel()

	yml := `services:
  db:
    image: postgres:15
    command: postgres -c max_connections=200
    user: postgres
    shm_size: 256m
    network_mode: bridge
    mem_limit: 512m
    init: true
    entrypoint: docker-entrypoint.sh
    workdir: /var/lib/postgresql
    environment:
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: myapp
    depends_on:
      - redis
    binds:
      - /data:/var/lib/postgresql/data
    tmpfs:
      - /tmp
    healthcheck:
      test:
        - CMD-SHELL
        - pg_isready -U postgres
      interval: 30s
      timeout: 10s
      retries: 5
      start_period: 60s
  redis:
    image: redis:7-alpine
    command: redis-server --appendonly yes
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(meta.Services) != 2 {
		t.Fatalf("got %d services, want 2", len(meta.Services))
	}

	db, ok := meta.Services["db"]
	if !ok {
		t.Fatal("service 'db' not found")
	}

	if db.Image != "postgres:15" {
		t.Errorf("db.Image = %q, want %q", db.Image, "postgres:15")
	}
	if db.Command != "postgres -c max_connections=200" {
		t.Errorf("db.Command = %q, want %q", db.Command, "postgres -c max_connections=200")
	}
	if db.User != "postgres" {
		t.Errorf("db.User = %q, want %q", db.User, "postgres")
	}
	if db.ShmSize != "256m" {
		t.Errorf("db.ShmSize = %q, want %q", db.ShmSize, "256m")
	}
	if db.NetworkMode != "bridge" {
		t.Errorf("db.NetworkMode = %q, want %q", db.NetworkMode, "bridge")
	}
	if db.MemLimit != "512m" {
		t.Errorf("db.MemLimit = %q, want %q", db.MemLimit, "512m")
	}
	if !db.Init {
		t.Error("db.Init should be true")
	}
	if db.Entrypoint == nil || *db.Entrypoint != "docker-entrypoint.sh" {
		t.Errorf("db.Entrypoint = %v, want %q", db.Entrypoint, "docker-entrypoint.sh")
	}
	if db.Workdir != "/var/lib/postgresql" {
		t.Errorf("db.Workdir = %q, want %q", db.Workdir, "/var/lib/postgresql")
	}

	envMap := make(map[string]string)
	for _, e := range db.Environment {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}
	if envMap["POSTGRES_PASSWORD"] != "secret" {
		t.Errorf("POSTGRES_PASSWORD = %q, want %q", envMap["POSTGRES_PASSWORD"], "secret")
	}
	if envMap["POSTGRES_DB"] != "myapp" {
		t.Errorf("POSTGRES_DB = %q, want %q", envMap["POSTGRES_DB"], "myapp")
	}
	if len(db.Environment) != 2 {
		t.Errorf("got %d env vars, want 2", len(db.Environment))
	}

	wantDepends := []string{"redis"}
	if len(db.DependsOn) != len(wantDepends) {
		t.Fatalf("db.DependsOn = %v, want %v", db.DependsOn, wantDepends)
	}
	for i := range wantDepends {
		if db.DependsOn[i] != wantDepends[i] {
			t.Errorf("db.DependsOn[%d] = %q, want %q", i, db.DependsOn[i], wantDepends[i])
		}
	}

	wantBinds := []string{"/data:/var/lib/postgresql/data"}
	if len(db.Binds) != len(wantBinds) {
		t.Fatalf("db.Binds = %v, want %v", db.Binds, wantBinds)
	}
	for i := range wantBinds {
		if db.Binds[i] != wantBinds[i] {
			t.Errorf("db.Binds[%d] = %q, want %q", i, db.Binds[i], wantBinds[i])
		}
	}

	wantTmpfs := []string{"/tmp"}
	if len(db.Tmpfs) != len(wantTmpfs) {
		t.Fatalf("db.Tmpfs = %v, want %v", db.Tmpfs, wantTmpfs)
	}
	for i := range wantTmpfs {
		if db.Tmpfs[i] != wantTmpfs[i] {
			t.Errorf("db.Tmpfs[%d] = %q, want %q", i, db.Tmpfs[i], wantTmpfs[i])
		}
	}

	if db.HealthCheck == nil {
		t.Fatal("db.HealthCheck is nil")
	}
	wantTest := []string{"CMD-SHELL", "pg_isready -U postgres"}
	if len(db.HealthCheck.Test) != len(wantTest) {
		t.Fatalf("db.HealthCheck.Test = %v, want %v", db.HealthCheck.Test, wantTest)
	}
	for i := range wantTest {
		if db.HealthCheck.Test[i] != wantTest[i] {
			t.Errorf("db.HealthCheck.Test[%d] = %q, want %q", i, db.HealthCheck.Test[i], wantTest[i])
		}
	}
	if db.HealthCheck.Interval != "30s" {
		t.Errorf("db.HealthCheck.Interval = %q, want %q", db.HealthCheck.Interval, "30s")
	}
	if db.HealthCheck.Timeout != "10s" {
		t.Errorf("db.HealthCheck.Timeout = %q, want %q", db.HealthCheck.Timeout, "10s")
	}
	if db.HealthCheck.Retries != 5 {
		t.Errorf("db.HealthCheck.Retries = %d, want %d", db.HealthCheck.Retries, 5)
	}
	if db.HealthCheck.StartPeriod != "60s" {
		t.Errorf("db.HealthCheck.StartPeriod = %q, want %q", db.HealthCheck.StartPeriod, "60s")
	}

	redis, ok := meta.Services["redis"]
	if !ok {
		t.Fatal("service 'redis' not found")
	}
	if redis.Image != "redis:7-alpine" {
		t.Errorf("redis.Image = %q, want %q", redis.Image, "redis:7-alpine")
	}
}

func TestParseManifest_ExtConfig(t *testing.T) {
	t.Parallel()

	yml := `ext_config:
  enable_document_access: true
  enable_media_access: false
  enable_clientfs_access: true
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	if !meta.ExtConfig.DocAccess {
		t.Error("DocAccess should be true")
	}
	if meta.ExtConfig.MediaAccess {
		t.Error("MediaAccess should be false")
	}
	if !meta.ExtConfig.ClientFS {
		t.Error("ClientFS should be true")
	}
}

func TestParseManifest_Routes(t *testing.T) {
	t.Parallel()

	yml := `application:
  routes:
    - /
    - /api
    - /health
`

	meta, err := ParseManifest(yml, "")
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"/", "/api", "/health"}
	if len(meta.Routes) != len(want) {
		t.Fatalf("Routes = %v, want %v", meta.Routes, want)
	}
	for i := range want {
		if meta.Routes[i] != want[i] {
			t.Errorf("Routes[%d] = %q, want %q", i, meta.Routes[i], want[i])
		}
	}
}

func TestParseManifest_CombinedSource(t *testing.T) {
	t.Parallel()

	packageYml := `package: cloud.test.myapp
version: 2.0.0
name: MyApp
description: My Test Application
`

	manifestYml := `application:
  image: myapp:v2
  subdomain: myapp
  entries:
    - id: main
      title: Main
      path: /
  environment:
    DEBUG: "true"
`

	meta, err := ParseManifest(manifestYml, packageYml)
	if err != nil {
		t.Fatal(err)
	}

	if meta.Package != "cloud.test.myapp" {
		t.Errorf("Package = %q, want %q", meta.Package, "cloud.test.myapp")
	}
	if meta.Version != "2.0.0" {
		t.Errorf("Version = %q, want %q", meta.Version, "2.0.0")
	}
	if meta.Name != "MyApp" {
		t.Errorf("Name = %q, want %q", meta.Name, "MyApp")
	}
	if meta.AppImage != "myapp:v2" {
		t.Errorf("AppImage = %q, want %q", meta.AppImage, "myapp:v2")
	}
	if len(meta.EnvVars) != 1 {
		t.Fatalf("EnvVars = %v, want 1 entry", meta.EnvVars)
	}
	if meta.EnvVars[0] != "DEBUG=true" {
		t.Errorf("EnvVars[0] = %q, want %q", meta.EnvVars[0], "DEBUG=true")
	}
}

func TestParseManifest_EmptyInput(t *testing.T) {
	t.Parallel()

	meta, err := ParseManifest("", "")
	if err != nil {
		t.Fatal(err)
	}

	if meta.Package != "" {
		t.Errorf("Package = %q, want empty", meta.Package)
	}
	if meta.Version != "0.0.1" {
		t.Errorf("Version = %q, want %q", meta.Version, "0.0.1")
	}
	if meta.Name != "" {
		t.Errorf("Name = %q, want empty", meta.Name)
	}
}

func TestManifestHelpers(t *testing.T) {
	t.Parallel()

	t.Run("AppName extracts last segment", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{Package: "cloud.lazycat.catlink.wechat"}
		if got := m.AppName(); got != "wechat" {
			t.Errorf("AppName() = %q, want %q", got, "wechat")
		}
	})

	t.Run("AppName single segment", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{Package: "myapp"}
		if got := m.AppName(); got != "myapp" {
			t.Errorf("AppName() = %q, want %q", got, "myapp")
		}
	})

	t.Run("Sanitize replaces special chars", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.Sanitize("Hello World!"); got != "Hello-World-" {
			t.Errorf("Sanitize() = %q, want %q", got, "Hello-World-")
		}
	})

	t.Run("Sanitize allows alphanumeric and underscores", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.Sanitize("my_app-v2"); got != "my_app-v2" {
			t.Errorf("Sanitize() = %q, want %q", got, "my_app-v2")
		}
	})

	t.Run("GetResolvedImage strips embed prefix", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.GetResolvedImage("embed:myimage:latest"); got != "myimage:latest" {
			t.Errorf("GetResolvedImage() = %q, want %q", got, "myimage:latest")
		}
	})

	t.Run("GetResolvedImage strips sha256 suffix", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.GetResolvedImage("myimage@sha256:abc123"); got != "myimage" {
			t.Errorf("GetResolvedImage() = %q, want %q", got, "myimage")
		}
	})

	t.Run("GetResolvedImage empty returns empty", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.GetResolvedImage(""); got != "" {
			t.Errorf("GetResolvedImage() = %q, want empty", got)
		}
	})

	t.Run("GetEntryTitle falls through locale order", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{
			Locales: map[string]LocaleInfo{
				"zh-CN": {EntryTitles: map[string]string{"main": "首页"}},
			},
		}
		e := EntryDef{ID: "main", Title: "Home"}
		if got := m.GetEntryTitle(e); got != "首页" {
			t.Errorf("GetEntryTitle() = %q, want %q", got, "首页")
		}
	})

	t.Run("GetEntryTitle falls back to EntryDef.Title", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		e := EntryDef{ID: "main", Title: "Home"}
		if got := m.GetEntryTitle(e); got != "Home" {
			t.Errorf("GetEntryTitle() = %q, want %q", got, "Home")
		}
	})

	t.Run("GetEntryTitle falls back to ID", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.GetEntryTitle(EntryDef{ID: "main"}); got != "main" {
			t.Errorf("GetEntryTitle() = %q, want %q", got, "main")
		}
	})

	t.Run("ImagePort returns first ingress port", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{
			Ingress: []IngressDef{{Port: 3000}, {Port: 8080}},
		}
		if got := m.ImagePort(); got != "3000" {
			t.Errorf("ImagePort() = %q, want %q", got, "3000")
		}
	})

	t.Run("ImagePort defaults to 8080", func(t *testing.T) {
		t.Parallel()
		m := &ManifestMeta{}
		if got := m.ImagePort(); got != "8080" {
			t.Errorf("ImagePort() = %q, want %q", got, "8080")
		}
	})
}

func TestParseManifest_DefaultValues(t *testing.T) {
	t.Parallel()

	t.Run("version defaults to 0.0.1", func(t *testing.T) {
		t.Parallel()
		meta, _ := ParseManifest("", "package: test")
		if meta.Version != "0.0.1" {
			t.Errorf("Version = %q, want %q", meta.Version, "0.0.1")
		}
	})

	t.Run("name defaults to package if empty", func(t *testing.T) {
		t.Parallel()
		meta, _ := ParseManifest("", "package: my.app")
		if meta.Name != "my.app" {
			t.Errorf("Name = %q, want %q", meta.Name, "my.app")
		}
	})

	t.Run("name keeps explicit value over package", func(t *testing.T) {
		t.Parallel()
		meta, _ := ParseManifest("", "package: my.app\nname: MyApp")
		if meta.Name != "MyApp" {
			t.Errorf("Name = %q, want %q", meta.Name, "MyApp")
		}
	})

	t.Run("desc defaults to name", func(t *testing.T) {
		t.Parallel()
		meta, _ := ParseManifest("", "package: test\nname: TestApp")
		if meta.Desc != "TestApp" {
			t.Errorf("Desc = %q, want %q", meta.Desc, "TestApp")
		}
	})
}

// -- Coverage edge cases --

func TestParseYAML_SeqEmptyValueAndColonOnly(t *testing.T) {
	t.Parallel()

	t.Run("seq item with key: (empty value)", func(t *testing.T) {
		t.Parallel()
		yml := "list:\n  - key:\n    nested: val"
		node := parseYAML(yml)
		seq := node.getSeq("list")
		if len(seq) != 1 {
			t.Fatalf("got %d items, want 1", len(seq))
		}
		if got := seq[0].getString("nested"); got != "val" {
			t.Errorf("nested = %q, want %q", got, "val")
		}
	})

	t.Run("seq item with empty value after colon-space", func(t *testing.T) {
		t.Parallel()
		yml := "list:\n  - key: "
		node := parseYAML(yml)
		seq := node.getSeq("list")
		if len(seq) != 1 {
			t.Fatalf("got %d items, want 1", len(seq))
		}
	})

	t.Run("seq item with only a value", func(t *testing.T) {
		t.Parallel()
		yml := "items:\n  - plainvalue\n  - another"
		node := parseYAML(yml)
		got := node.getStrings("items")
		want := []string{"plainvalue", "another"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("items[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	})
}

func TestYamlNode_NilGuards(t *testing.T) {
	t.Parallel()

	t.Run("getString on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.getString("a", "b"); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("getString intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.getString("a", "missing", "c"); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("get on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.get("a", "b"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("get intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.get("a", "missing", "c"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getStrings on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.getStrings("a"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getStrings intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.getStrings("a", "missing", "c"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getStrings scalar fallback", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("key: scalar_value")
		got := node.getStrings("key")
		want := []string{"scalar_value"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		if got[0] != want[0] {
			t.Errorf("got %q, want %q", got[0], want[0])
		}
	})

	t.Run("getStrings empty after nil", func(t *testing.T) {
		t.Parallel()
		// traverse to a node that exists but has no children and no value
		node := parseYAML("parent:\n  child:\n    sub: val\n")
		if got := node.getStrings("parent", "child", "sub", "nonexistent"); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})

	t.Run("getSeq on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.getSeq("a"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getSeq intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.getSeq("a", "missing", "c"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getSeq no seq returns nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("key: value")
		if got := node.getSeq("key"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getMap on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.getMap("a"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getMap intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.getMap("a", "missing", "c"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getChildren on nil node", func(t *testing.T) {
		t.Parallel()
		var n *yamlNode
		if got := n.getChildren("a"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})

	t.Run("getChildren intermediate nil", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("a:\n  b: val")
		if got := node.getChildren("a", "missing", "c"); got != nil {
			t.Errorf("got non-nil, want nil")
		}
	})
}

func TestParseYAML_EmptyFile(t *testing.T) {
	t.Parallel()

	t.Run("comment only", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("# just a comment")
		if node == nil {
			t.Fatal("node is nil")
		}
	})

	t.Run("whitespace only", func(t *testing.T) {
		t.Parallel()
		node := parseYAML("  \n\n  ")
		if node == nil {
			t.Fatal("node is nil")
		}
	})
}
