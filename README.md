# lpk2fpk

将 LPK（懒猫微服 Lazycat Package Kit）转换为 FPK（飞牛 FNOS Package Kit）的命令行工具。

## 参考文档

- [懒猫微服开发者中心](https://developer.lazycat.cloud)
- [FNOS 开发者中心](https://developer.fnnas.com)

> 本工具仅用于格式转换学习研究，所有包格式规范归原平台所有。  
> 如有侵权请联系删除。

## 安装

```bash
go install github.com/ply20071108/lpk2fpk/cmd/lpk2fpk@latest
```

或克隆后本地构建：

```bash
git clone https://github.com/ply20071108/lpk2fpk.git
cd lpk2fpk
go build -o lpk2fpk ./cmd/lpk2fpk
```

## 用法

```bash
# 转换 LPK 到 FPK（输出文件名自动推导）
lpk2fpk -i app.lpk

# 指定输出路径
lpk2fpk -i app.lpk -o output.fpk

# 覆盖已存在的输出文件
lpk2fpk -i app.lpk -f

# 查看详细日志
lpk2fpk -i app.lpk -v

# 查看 LPK 包信息
lpk2fpk info -i app.lpk

# 从应用商店下载并自动转换
lpk2fpk fetch --pkgid cloud.lazycat.catlink.wechat --version 0.11.4

# 指定输出路径和覆盖
lpk2fpk fetch --pkgid cloud.lazycat.catlink.wechat --version 0.11.4 -o out.fpk -f
```

### 子命令

#### `info` — 查看 LPK 包信息

显示包的元数据、服务、条目、内容文件等。

| 标志 | 别名 | 说明 |
|------|------|------|
| `--input` | `-i` | 输入 LPK 文件路径 |

#### `fetch` — 下载并转换

从应用商店下载 LPK 并自动转换为 FPK。下载到临时文件，转换完成后自动清理。

| 标志 | 说明 |
|------|------|
| `--pkgid` | 包 ID（如 `cloud.lazycat.catlink.wechat`） |
| `--version` | 包版本（如 `0.11.4`） |
| `--output` / `-o` | 输出 FPK 文件路径（默认: `<pkgid>-v<version>.fpk`） |
| `--force` / `-f` | 覆盖已存在的输出文件 |
| `--verbose` / `-v` | 输出详细日志 |

> 默认商店地址通过环境变量 `LPK_APPSTORE_URL` 覆盖，URL 模板中使用 `{appid}` 和 `{version}` 占位符。

### 全局选项

| 标志 | 别名 | 说明 |
|------|------|------|
| `--input` | `-i` | 输入 LPK 文件路径（必填） |
| `--output` | `-o` | 输出 FPK 文件路径（默认: 输入文件名.fpk） |
| `--force` | `-f` | 覆盖已存在的输出文件 |
| `--verbose` | `-v` | 输出详细日志 |
| `--help` | `-h` | 显示帮助 |

## 工作原理

1. **解包** — 读取 `.lpk` 文件（TAR 格式），提取 `manifest.yml`、`package.yml`、`icon.png`、`content.tar` 等
2. **解析清单** — 解析 YAML 清单，提取应用元数据（名称、版本、入口、环境变量等）
3. **构建 FPK** — 生成 FNOS 应用包结构，包含 manifest、app.tgz、ICON.PNG、cmd、config、wizard 等

## 许可

MIT
