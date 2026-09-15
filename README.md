# AI 网关切换器 · AI Gateway Switcher  `v1.1.0`

一个 Windows / Linux 桌面小工具，把 **Claude Code** 和 **Codex**（终端 CLI + VS Code 插件）一键切换到指定的中转站 / API 网关，或一键切回官方。零运行时依赖、单文件，配置全部写在本机标准位置，随时可备份、可恢复。

## Linux 一键安装

```bash
curl -fsSL https://raw.githubusercontent.com/xx2468171796/AIwangguan/main/install.sh | sh
ai-gateway-switcher
```

程序会自动打开只监听 `127.0.0.1` 的配置页。以后在任意终端运行 `ai-gateway-switcher` 即可；支持 x86_64 和 ARM64。若 `~/.local/bin` 不在 `PATH`，安装器会明确提示。

> 面向内部销售 / 同事分发使用：填一把密钥、一个网关地址，点一下就切过去，不用记任何命令。

---

## ✨ 功能

- **两套一键切换**：Claude Code、Codex，各自填 API 密钥 + 中转地址，`接入中转` / `恢复默认` 一键搞定。
- **四个使用面全覆盖**：终端 CLI 与 VS Code 插件都会被正确配置（见下表）。
- **备份 / 恢复**：一键把当前所有相关配置快照到桌面，随时可逐字节还原；默认不自动备份，可选“应用前自动备份”。
- **只改中转相关键**：其余配置（MCP、插件、主题、代理等）原样保留，并留一次性备份 `*.relaybak`。
- **本地面板**：控制台可启动 / 停止 / 重启 / 打开配置页；配置页只监听 `127.0.0.1`，不对外。
- **中英双语 + 浅色界面**，内嵌完整使用文档。

---

## 📦 产物（下载即用）

| 项 | 说明 |
|---|---|
| **文件** | `AI网关切换器.exe` |
| **大小** | 约 7 MB，**单文件** |
| **依赖** | **无**（纯 Go 编译，内置网页与图片资源，无需装任何运行时） |
| **平台** | Windows 10 / 11（x64）、Linux（x86_64 / ARM64） |
| **用法** | 双击运行 → 自动弹出控制台并打开浏览器配置页 |

> 直接把这个 `.exe` 发给同事即可，双击就能用。首次打开会弹出赞赏码，可随手关闭。

---

## 🚀 快速使用（3 步）

1. 双击 `AI网关切换器.exe`（弹出黑色控制台 + 自动打开配置网页；没弹网页就在控制台输入 `4` 回车）。
2. 在网页里填两套：

   | | API 密钥 | 中转地址 (Base URL) |
   |---|---|---|
   | **Claude Code** | 你的 `sk-...` | `https://你的网关` |
   | **Codex** | 你的 `sk-...` | `https://你的网关/v1`（须以 `/v1` 结尾） |

   填好点 **接入中转**。
3. 让它生效（见下表）。想切回官方点 **恢复默认** 即可。

---

## 🧩 四个使用面怎么生效

| 使用面 | 写入位置 | 如何生效 |
|---|---|---|
| 终端里的 Claude Code | `~/.claude/settings.json` 的 `env` | 重启 Claude Code |
| VS Code 的 Claude 插件 | VS Code 用户设置 `claudeCode.environmentVariables` | **完全退出并重开 VS Code** |
| 终端里的 Codex | `~/.codex/config.toml`（密钥内联其中） | 新开一个终端窗口 |
| VS Code 的 Codex 插件 | 同上（插件与 CLI 共用 `config.toml`） | 新开一个 Codex 会话 |

> ⚠️ **Claude 插件**走 VS Code 环境变量，必须 **完全退出（Quit）再重开**，不是 Reload Window——环境变量只在进程启动时继承一次。
> **Codex 不受此限**：密钥直接写在 `config.toml` 里，每开一个新会话都会重读。

---

## 💾 备份 / 恢复

- 「备份」区点 **立即备份到桌面**：把 `~/.claude/settings.json`、`~/.codex/config.toml`、VS Code 用户设置、密钥环境变量打包成一个 `AI-Relay-Switcher-Backup-*.json` 存到桌面。
- 「恢复」下拉选一份 → **恢复所选备份**，本机配置逐字节还原到那个时间点（含删除当时不存在的文件、还原/清除环境变量）。
- 默认**不自动备份**；可勾选「应用前自动备份」在每次接入中转前自动存一份。

---

## ❓ 常见问题

- **切了不出货 / 报模型 404**：网关上游只服务当代模型，客户端默认即用当代模型，别手动指定旧型号；Codex 需要网关侧有对应的 OpenAI/ChatGPT 上游账号才出货。
- **Claude 插件在 VS Code 里没生效**：确认是**完全退出**后重开（不是 Reload Window）。
- **Codex 报 `Missing environment variable: SUB2API_API_KEY`**：旧版本写的配置（当时密钥走环境变量，`setx` 只对之后启动的进程生效，所以必须完全退出 VS Code）。重新点一次 **接入中转**，会改写成内联密钥，之后新开会话即可。
- **端口**：默认 `127.0.0.1:8765`，被占用会自动顺延到 8766–8795，只监听本机。
- **安全**：密钥只写入本机配置与桌面备份，不上传任何服务器；备份文件含明文密钥，请妥善保管。

---

## 🛠 从源码构建

纯 Go 标准库，运行时零第三方依赖。图标 / 版本号 / 中文产品名通过 `goversioninfo` 在编译期嵌入。

```bash
# 依赖：Go 1.25+，构建资源工具 goversioninfo（仅编译期）
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest

cd relay-switcher
go test ./...                                              # 跑测试
goversioninfo -o resource_windows_amd64.syso versioninfo.json   # 生成图标+版本资源
go build -ldflags="-s -w" -o "AI网关切换器.exe" .          # 编译单文件 exe

# Linux
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ai-gateway-switcher .
```

> 改版本号：改 `versioninfo.json` 里的版本 + `htmlpage.go`/`main.go` 里的版本字样，重新执行上面两步即可。推送 `v*` 标签时 GitHub Actions 会自动测试并发布 Linux amd64/arm64 单文件产物。
> 换图标：替换 `icon.ico` 后重跑 `goversioninfo`。换赞赏码：替换 `reward.png` 后重新 `go build`（已用 `//go:embed` 打进 exe）。

### 目录结构

```
main.go        程序入口：本地服务 + 控制台面板
htmlpage.go    浏览器配置页（中英双语 · 浅色 · 内嵌文档 · 赞赏弹窗）
vscode.go      VS Code 用户设置读写（claudeCode.environmentVariables）
backup.go      备份 / 恢复到桌面
assets.go      go:embed 赞赏码图片
*_test.go      单元测试（配置读写 / 幂等 / 备份还原 / 路径穿越防护）
versioninfo.json + resource_windows_amd64.syso   图标 / 版本 / 中文名资源
icon.ico  reward.png                             图标 / 赞赏码
```

---

## ☕ 赞赏

觉得好用的话，扫码请作者喝杯咖啡，**您的支持是我最大的动力！**

![赞赏码](reward.png)
