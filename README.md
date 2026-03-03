# WeUIBot

微信自动化消息发送服务，基于 AutoHotkey v2 实现 Windows 微信客户端的自动化操作。

## 功能

-   🔤 发送文本消息（支持 @群成员）
-   📁 发送文件消息（支持本地文件/URL）
-   🔐 Bearer Token 认证
-   ⚙️ YAML 配置文件

## 快速开始

### 1. 配置

编辑 `config.yaml`：

```yaml
server:
    port: 3000

auth:
    bearer_token: '' # 留空则不启用认证

ai:
    mode: 'auto'
log:
    ai:
        enabled: false
```

### 2. 运行

```bash
./weuibot.exe
```

## API

### 发送消息

```
POST /api/v1/msg
Authorization: Bearer <token>  # 如配置了 bearer_token
Content-Type: application/json
```

**请求参数：**

| 字段     | 类型     | 必填 | 说明                                 |
| -------- | -------- | ---- | ------------------------------------ |
| name     | string   | ✅   | 目标联系人/群名称                    |
| content  | string   | ✅   | 消息内容或文件路径/URL               |
| msgType  | string   | ❌   | 消息类型：`text`(默认)、`file`       |
| atList   | string[] | ❌   | @列表（仅文本消息）                  |
| filename | string   | ❌   | 文件名（仅文件消息，用于推断扩展名） |

**示例：**

```bash
# 发送文本
curl -X POST http://localhost:3000/api/v1/msg \
  -H "Content-Type: application/json" \
  -d '{"name": "文件传输助手", "content": "Hello!"}'

# 发送文本并 @成员
curl -X POST http://localhost:3000/api/v1/msg \
  -H "Content-Type: application/json" \
  -d '{"name": "群名", "content": "大家好", "atList": ["张三", "李四"]}'

# 发送本地文件
curl -X POST http://localhost:3000/api/v1/msg \
  -H "Content-Type: application/json" \
  -d '{"name": "文件传输助手", "content": "C:\\test.png", "msgType": "file"}'

# 发送 URL 文件
curl -X POST http://localhost:3000/api/v1/msg \
  -H "Content-Type: application/json" \
  -d '{"name": "文件传输助手", "content": "https://example.com/image.png", "msgType": "file"}'
```

**响应：**

```json
{
    "code": 200,
    "message": "ok",
    "data": null
}
```

### Webhook（接收消息）

用于接收外部消息回调（例如 chatlog 推送）。服务会立即返回 `200`，并在后台异步处理消息、触发 AI 回复和发送。

```
POST /api/v1/webhook
Authorization: Bearer <token>  # 如配置了 bearer_token
Content-Type: application/json
```

**请求示例：**

```bash
curl -X POST http://localhost:3000/api/v1/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "talker": "群名或联系人",
    "length": 1,
    "messages": [
      {
        "isSelf": false,
        "type": 1,
        "senderName": "张三",
        "content": "在吗？"
      }
    ]
  }'
```

**响应：**

```json
{
    "code": 200,
    "message": "消息已接收"
}
```

## 构建

```bash
# 需要安装 Go 1.21+
./build.bat
```

构建产物在 `build/` 目录：

```
build/
├── weuibot.exe
├── config.yaml
└── plugins/autohotkey/
    ├── AutoHotkey64.dll
    └── worker.exe
```

## 依赖

-   Windows 10/11
-   微信 PC 客户端（需保持登录状态）

## License

MIT
