# WeUIBot

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v2-red?logo=wails)](https://wails.io)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)](https://vuejs.org)
[![TailwindCSS](https://img.shields.io/badge/Tailwind-v4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![Platform](https://img.shields.io/badge/Windows-Tested-success)]()
[![Platform](https://img.shields.io/badge/macOS-Untested-yellow)]()
[![License](https://img.shields.io/badge/License-MIT-blue)](LICENSE)
[![Status](https://img.shields.io/badge/Status-In%20Development-orange)]()

微信自动化消息服务，支持 Windows 和 macOS 跨平台运行。

## 功能

- 发送文本消息（支持 @群成员）
- 发送文件消息（支持本地文件/URL）
- Webhook 接收消息，支持 AI 自动回复
- JS Hook 脚本扩展
- Bearer Token 认证
- Wails 桌面 GUI（Vue3 + TailwindCSS）

## 技术栈

| 层 | 技术 |
|---|---|
| GUI | Wails v2 + Vue3 + TailwindCSS + shadcn-vue |
| 后端 | Go + Fiber |
| UI 自动化 (Windows) | Windows UI Automation COM + AutoHotkey |
| UI 自动化 (macOS) | AXUIElement + CGEvent (planned) |
| 脚本引擎 (Windows) | AutoHotkey v2 DLL |
| 脚本引擎 (macOS) | osascript / AppleScript |

## 项目结构

```
weuibot/
├── main.go                # 入口，embed frontend/dist
├── backend/
│   ├── server.go          # HTTP 路由注册、Start/Stop
│   ├── handler/           # 请求处理（msg、webhook）
│   ├── service/           # 业务逻辑（ScriptService、AIService、WebhookService）
│   ├── model/             # 共享数据类型
│   ├── config/            # 配置加载
│   ├── app/               # Wails GUI 入口
│   └── utils/             # 工具函数
├── frontend/              # Vue3 + Vite + TailwindCSS
├── pkg/
│   ├── logger/            # 日志
│   └── narrator/          # UI 自动化（跨平台）
├── cmd/worker/            # AHK worker 子进程 (Windows)
├── plugins/autohotkey/    # AHK DLL + 脚本
├── scripts/               # JS Hook 脚本
├── build/                 # 构建资源（appicon、icon.ico）
├── wails.json
├── Makefile
└── build.bat              # Windows 一键构建
```

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+ / pnpm
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### 开发

```bash
wails dev
```

### 构建

```bash
# 跨平台（推荐）
wails build

# Windows 一键构建（含 icon 转换）
build.bat

# 或使用 Makefile
make build
```

### 配置

编辑 `config.yaml`：

```yaml
server:
  port: 3000

auth:
  bearer_token: ""

ai:
  provider: openai
  api_key: ""
  model: gpt-3.5-turbo
  base_url: https://api.openai.com/v1
  mode: auto

hook:
  enabled: false
  script_path: scripts/hook.js

log:
  level: info
  file_path: logs/weuibot.log
  console: true
```

## API

### 发送消息

```
POST /api/v1/msg
Authorization: Bearer <token>
Content-Type: application/json
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| name | string | 是 | 目标联系人/群名称 |
| content | string | 是 | 消息内容或文件路径/URL |
| msgType | string | 否 | `text`(默认) / `file` |
| atList | string[] | 否 | @列表（仅文本消息） |
| filename | string | 否 | 文件名（仅文件消息） |

```bash
curl -X POST http://localhost:3000/api/v1/msg \
  -H "Content-Type: application/json" \
  -d '{"name": "文件传输助手", "content": "Hello!"}'
```

### Webhook

```
POST /api/v1/webhook
```

接收外部消息回调（如 chatlog），异步处理并触发 AI 回复。

## 运行依赖

- Windows 10/11 或 macOS
- 微信 PC 客户端（保持登录）
- Windows: WebView2 Runtime（Wails 需要）

## License

MIT