# OneBot 12 标准实现对照说明

本文档详细说明 TG-OneBot 如何实现 OneBot 12 标准（https://12.onebot.dev/），包括已实现、部分实现和未实现的功能。

## 1. 通信协议（OneBot Connect）

### 1.1 支持的通信方式

| 通信方式 | 支持情况 | 说明 |
|---------|--------|------|
| HTTP | ✅ 完全支持 | `POST /` 接收动作请求，返回 JSON/MessagePack 响应 |
| HTTP Webhook | ❌ 未实现 | 可向外推送事件，暂未实现 |
| 正向 WebSocket | ✅ 完全支持 | 同一连接上双向传输动作和事件 |
| 反向 WebSocket | ❌ 未实现 | 实现端主动连接业务端，暂未实现 |

### 1.2 鉴权

当前仓库不再提供任何鉴权或凭据样例。运行时凭据应由接入方在自身环境中注入，避免进入仓库或示例配置。

### 1.3 数据编解码

- **格式支持**
  - JSON（默认）：`Content-Type: application/json`
  - MessagePack：`Content-Type: application/msgpack`（仅 HTTP）
  
- **事件推送**
  - WebSocket：通过 text 帧推送事件
  - HTTP：通过 `get_latest_events` 动作轮询获取，支持 `timeout` 和 `limit` 参数

---

## 2. 事件（Events）

### 2.1 实现的事件类型

#### 2.1.1 元事件（Meta Events）

| 事件类型 | 支持情况 | 说明 |
|---------|--------|------|
| `meta.heartbeat` | ✅ 完全支持 | 周期性推送心跳（可配置间隔） |
| `meta.status_update` | ✅ 已实现 | 启动时推送 OneBot 状态 |
| `meta.connect` | ❌ 未实现 | WebSocket 首个连接事件，可后续补充 |

**心跳配置：**
```json
{
  "onebot": {
    "heartbeat": {
      "enabled": true,
      "interval": 5000  // 毫秒
    }
  }
}
```

#### 2.1.2 消息事件（Message Events）

| 事件类型 | 支持情况 | 详情 |
|---------|--------|------|
| `message.private` | ✅ 完全支持 | 私聊消息事件 |
| `message.group` | ✅ 完全支持 | 群组消息事件 |

**事件字段映射：**

| OneBot 字段 | Telegram 源 | 说明 |
|------------|-----------|------|
| `type` | - | 固定为 `message` |
| `detail_type` | `msg.Chat.Type` | `private` 或 `group` |
| `message_id` | `msg.ID` | 转为字符串 |
| `message` | 各消息段 | 转换后的消息段数组 |
| `alt_message` | `msg.Text` | 纯文本替代表示 |
| `user_id` | `msg.From.ID` | 发送者 ID，转为字符串 |
| `group_id` | `msg.Chat.ID` | 群组 ID（仅群消息），转为字符串 |

**事件推送示例：**
```json
{
  "type": "message",
  "detail_type": "private",
  "message_id": "123",
  "message": [
    {"type": "text", "data": {"text": "你好"}}
  ],
  "alt_message": "你好",
  "user_id": "user_id",
  "self": {
    "platform": "telegram",
    "user_id": "bot_id"
  },
  "time": 1766167917
}
```

### 2.2 不支持的事件

- 通知事件（`notice.*`）：Telegram 无此概念
- 请求事件（`request.*`）：Telegram 无此概念

---

## 3. 消息段（Message Segments）

### 3.1 支持的消息段类型

| 消息段类型 | Telegram 映射 | 发送支持 | 接收支持 | 说明 |
|-----------|-------------|--------|--------|------|
| `text` | `Message.Text` | ✅ | ✅ | 纯文本 |
| `image` | `Message.Photo` | ✅ | ✅ | 图片（使用 FileID） |
| `voice` | `Message.Voice` | ✅ | ✅ | 语音消息 |
| `audio` | `Message.Audio` | ✅ | ✅ | 音频文件 |
| `video` | `Message.Video` | ✅ | ✅ | 视频 |
| `file` | `Message.Document` | ✅ | ✅ | 文件 |
| `location` | `Message.Location` | ✅ | ✅ | 地理位置 |
| `reply` | `Message.ReplyToMessage` | ✅ | ✅ | 回复消息 |
| `mention` | `MessageEntity.mention` | ❌ | ⚠️ | 暂未实现 |
| `mention_all` | - | ❌ | ❌ | Telegram 无此概念 |

### 3.2 消息段数据结构

**text（文本）：**
```json
{"type": "text", "data": {"text": "消息内容"}}
```

**image/voice/audio/video/file（媒体）：**
```json
{"type": "image", "data": {"file_id": "AgADAgA..."}}
```
注：使用 Telegram FileID，可直接用于发送而无需下载

**location（位置）：**
```json
{
  "type": "location",
  "data": {
    "latitude": 31.23,
    "longitude": 121.47,
    "title": "地点名称",
    "content": "详细地址"
  }
}
```

**reply（回复）：**
```json
{
  "type": "reply",
  "data": {
    "message_id": "123",
    "user_id": "456"  // 发送时可不传
  }
}
```

---

## 4. 动作（Actions）

### 4.1 元动作（Meta Actions）

| 动作名 | 支持情况 | 参数 | 响应 | 说明 |
|------|--------|------|------|------|
| `get_version` | ✅ | 无 | `{impl, version, onebot_version, platform}` | 获取版本信息 |
| `get_status` | ✅ | 无 | `{good: bool, bots: [{self, online, good}]}` | 获取运行状态 |
| `get_supported_actions` | ✅ | 无 | `["动作名列表"]` | 获取支持的动作列表 |
| `get_latest_events` | ✅ | `limit, timeout` | 事件数组 | 轮询获取事件（HTTP 专用） |

**示例：**

```bash
# 获取版本
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"action":"get_version"}'

# 响应
{
  "status": "ok",
  "retcode": 0,
  "data": {
    "impl": "tg-onebot",
    "version": "1.0.0",
    "onebot_version": "12",
    "platform": "telegram"
  }
}
```

### 4.2 消息动作（Message Actions）

| 动作名 | 支持情况 | 说明 |
|------|--------|------|
| `send_message` | ✅ | 发送消息 |
| `delete_message` | ❌ | 不支持（见 4.2.1） |

#### 4.2.1 send_message - 发送消息

**参数：**

| 参数 | 类型 | 必要 | 说明 |
|-----|-----|------|------|
| `detail_type` | string | ✅ | `private`（私聊）或 `group`（群） |
| `user_id` | string | 当 detail_type=private | 用户 ID |
| `group_id` | string | 当 detail_type=group | 群组 ID |
| `message` | array | ✅ | 消息段数组 |

**实现细节：**
- 若消息中包含图片，使用 `SendPhoto` + caption
- 若包含语音，使用 `SendVoice` + caption
- 若包含音频，使用 `SendAudio` + caption
- 若包含视频，使用 `SendVideo` + caption
- 若包含文件，使用 `SendDocument` + caption
- 若包含 `reply` 段，映射到 `ReplyParameters`
- 多个 `text` 段拼接为单一文本

**请求示例：**
```json
{
  "action": "send_message",
  "params": {
    "detail_type": "private",
    "user_id": "user_id",
    "message": [
      {"type": "text", "data": {"text": "你好"}},
      {"type": "image", "data": {"file_id": "AgADAgA..."}}
    ]
  }
}
```

#### 4.2.2 delete_message - 删除消息

**不支持原因：** Telegram Bot API 删除消息需要 `chat_id`，但 OneBot 标准的 `delete_message` 动作仅提供 `message_id`。 需要在发送消息时缓存 `message_id -> chat_id` 的映射才能支持。

**错误响应：**
```json
{
  "status": "failed",
  "retcode": 10002,  // RetCodeUnsupportedAction
  "message": "delete_message 动作暂不支持：Telegram 删除消息需要 chat_id，但 OneBot 标准仅提供 message_id"
}
```

### 4.3 用户动作（User Actions）

| 动作名 | 支持情况 | 说明 |
|------|--------|------|
| `get_self_info` | ✅ | 获取机器人自身信息 |
| `get_user_info` | ⚠️ | 部分支持（见 4.3.2） |
| `get_friend_list` | ❌ | 不支持（见 4.3.3） |

#### 4.3.1 get_self_info - 获取机器人信息

**支持情况：** ✅ 完全支持

**响应字段：**
```json
{
  "user_id": "bot_id",
  "user_name": "MyBot",
  "user_displayname": "My Bot Name"
}
```

#### 4.3.2 get_user_info - 获取用户信息

**支持情况：** ⚠️ 部分支持（返回骨架）

**限制：** Telegram Bot API 不提供直接查询非群成员用户的接口。当前实现仅返回 `user_id`，其它字段为空。

**响应示例：**
```json
{
  "user_id": "user_id",
  "user_name": "",
  "user_displayname": ""
}
```

**日志提示：** `get_user_info: Telegram 不支持直接查询用户信息，仅返回 user_id`

#### 4.3.3 get_friend_list - 获取好友列表

**不支持原因：** Telegram 无"好友"概念。所有私聊对象都是平等的，且 Bot API 无法获取所有与 Bot 有过交互的用户列表。

### 4.4 群组动作（Group Actions）

| 动作名 | 支持情况 | 说明 |
|------|--------|------|
| `get_group_info` | ✅ | 获取群信息 |
| `get_group_list` | ❌ | 不支持（见 4.4.4） |
| `get_group_member_info` | ✅ | 获取群成员信息 |
| `get_group_member_list` | ❌ | 不支持（见 4.4.5） |
| `set_group_name` | ❌ | 不支持（见 4.4.6） |
| `leave_group` | ✅ | 退出群组 |

#### 4.4.1 get_group_info - 获取群信息

**支持情况：** ✅ 完全支持

**参数：**
```json
{"group_id": "群组ID"}
```

**响应：**
```json
{
  "group_id": "-1001234567890",
  "group_name": "Group Name"
}
```

#### 4.4.2 get_group_member_info - 获取群成员信息

**支持情况：** ✅ 完全支持

**参数：**
```json
{
  "group_id": "群组ID",
  "user_id": "user_id"
}
```

**响应：**
```json
{
  "user_id": "user_id",
  "user_name": "username",
  "user_displayname": "First Name"
}
```

#### 4.4.3 leave_group - 退出群组

**支持情况：** ✅ 完全支持

**参数：**
```json
{"group_id": "群组ID"}
```

#### 4.4.4 get_group_list - 获取群列表

**不支持原因：** Telegram Bot API 不提供直接获取 Bot 所在群组列表的接口。此信息只能通过事件被动获知。

#### 4.4.5 get_group_member_list - 获取群成员列表

**不支持原因：** Telegram Bot API 未提供批量获取群成员列表的接口。虽然可通过 `getChatAdministrators` 获取管理员列表（需特定权限），但标准的完整群成员列表无法获取。

#### 4.4.6 set_group_name - 设置群名称

**不支持原因：** Telegram Bot 需要特定管理权限才能修改群名称，且实际操作受限于 Telegram 权限模型。建议通过 Telegram 客户端进行。

### 4.5 错误响应

所有不支持的动作返回标准错误响应：

```json
{
  "status": "failed",
  "retcode": 10002,  // RetCodeUnsupportedAction
  "message": "具体错误原因"
}
```

**常见错误码：**
- `0`：成功（`RetCodeOK`）
- `1`：请求格式错误（`RetCodeBadRequest`）
- `10001`：不支持的参数（`RetCodeBadParam`）
- `10002`：不支持的动作（`RetCodeUnsupportedAction`）
- `20000`：平台错误（`RetCodePlatformError`）

---

## 5. 实现对应代码位置

### 5.1 事件推送

- **文件：** `adapter/adapter.go`
- **函数：** `handleTelegramMessage()` - 接收 Telegram Update 并转换为 OneBot 事件

### 5.2 消息转换

- **文件：** `adapter/adapter.go`
- **函数：** 
  - `convertTelegramMessage()` - Telegram Message → OneBot Message Segments
  - `sendTelegramMessage()` - OneBot Message Segments → Telegram 发送 API

### 5.3 动作处理

- **文件：** `adapter/adapter.go`
- **函数：** 各个 `handle*` 方法
  - `handleSendMessage()` - send_message 动作
  - `handleDeleteMessage()` - delete_message 动作（不支持）
  - `handleGetSelfInfo()` - get_self_info 动作
  - `handleGetUserInfo()` - get_user_info 动作（部分支持）
  - `handleGetGroupInfo()` - get_group_info 动作
  - `handleGetGroupMemberInfo()` - get_group_member_info 动作
  - `handleGetGroupMemberList()` - get_group_member_list 动作（不支持）
  - `handleLeaveGroup()` - leave_group 动作
  - `handleGetStatus()` - get_status 动作
  - `handleGetVersion()` - get_version 动作
  - `handleGetFriendList()` - get_friend_list 动作（不支持）
  - `handleGetGroupList()` - get_group_list 动作（不支持）
  - `handleSetGroupName()` - set_group_name 动作（不支持）

### 5.4 通信方式

- **HTTP/WebSocket：** go-libonebot 库内置实现（`vendor/github.com/botuniverse/go-libonebot`）
- **配置：** `config.json` 中的 `onebot.comm` 节点

---

## 6. 配置示例

### 完整配置（HTTP + WebSocket）

```json
{
  "telegram": {
    "proxy": ""
  },
  "onebot": {
    "heartbeat": {
      "enabled": true,
      "interval": 5000
    },
    "comm": {
      "http": [
        {
          "host": "0.0.0.0",
          "port": 8080,
          "event_enabled": true,
          "event_buffer_size": 0
        }
      ],
      "ws": [
        {
          "host": "0.0.0.0",
          "port": 8081
        }
      ]
    }
  },
  "log_level": "info"
}
```

---

## 7. 后续改进方向

### 7.1 已计划

- [ ] 实现 `meta.connect` 事件（WebSocket 首个连接事件）
- [ ] 实现 `delete_message` 动作（需缓存 message_id -> chat_id）
- [ ] 解析 Telegram MessageEntity 实现 `mention` 消息段
- [ ] 支持 HTTP Webhook 通信方式

### 7.2 受限于 Telegram API

- `get_user_info`：Telegram 无通用用户查询接口
- `get_group_member_list`：无批量列出接口
- `set_group_name`：权限模型限制
- `get_friend_list`：无"好友"概念

---

## 8. 测试示例

### 发送文本消息（私聊）
```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "send_message",
    "params": {
      "detail_type": "private",
      "user_id": "user_id",
      "message": [
        {"type": "text", "data": {"text": "Hello from OneBot 12!"}}
      ]
    }
  }'
```

### 发送文本消息（群组）
```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "send_message",
    "params": {
      "detail_type": "group",
      "group_id": "group_id",
      "message": [
        {"type": "text", "data": {"text": "Hello group from OneBot 12!"}}
      ]
    }
  }'
```

**注意：** 
- 私聊时使用 `detail_type: "private"` 和 `user_id`
- 群聊时使用 `detail_type: "group"` 和 `group_id`（负数也是合法的）
- `group_id` 必须是字符串格式，整数值也要转为字符串

### 获取群信息
```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "get_group_info",
    "params": {
      "group_id": "group_id"
    }
  }'
```

### WebSocket 连接与事件接收
```bash
wscat -c ws://localhost:8081/

# 发送动作请求
{"action":"get_version"}

# 接收事件（心跳）
{"type":"meta","detail_type":"heartbeat","interval":5000,...}
```

---

## 9. 参考资源

- **OneBot 12 标准：** https://12.onebot.dev/
- **go-libonebot：** https://github.com/botuniverse/go-libonebot
- **Telegram Bot API：** https://core.telegram.org/bots/api

