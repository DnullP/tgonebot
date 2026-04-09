# 群消息发送调试指南

## 问题描述

私聊消息能正常发送和接收，但群消息无法正常发送。

## 调试步骤

### 第一步：确认群消息事件能被正常接收

运行服务器并向群组中发送一条消息，查看日志中是否有以下输出：

```
处理群消息事件：chat_type=group, chat_id=<group_id>, group_id=<group_id>, user_id=<user_id>, text=测试
推送事件: message.group
```

**如果没有看到这个日志：**
- ❌ 群消息事件没有被正确识别或推送
- 检查 Chat.Type 是否正确（应该不是 "private"）
- 检查 OneBot 的消息事件推送是否启用

**如果看到了这个日志：**
- ✅ 群消息事件接收和推送正常，继续第二步

---

### 第二步：通过 OneBot API 发送群消息

使用 Python 测试脚本发送群消息：

```bash
# 前置条件：安装 requests 库
pip install requests

# 发送群消息（替换群组 ID）
python3 tools/test_group_message.py \
  --group-id=<group_id> \
  --text="测试群消息" \
  --host=127.0.0.1 \
  --port=8080
```

或用 curl：

```bash
curl -X POST http://127.0.0.1:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "action": "send_message",
    "params": {
      "detail_type": "group",
      "group_id": "<group_id>",
      "message": [
        {"type": "text", "data": {"text": "测试群消息"}}
      ]
    }
  }' | jq .
```

查看服务器日志中是否有以下输出：

```
send_message: 群消息，group_id=<group_id>
send_message: 准备发送消息到 chatID=<group_id>
```

**如果看到了这些日志：**
- ✅ 动作处理正常，继续第三步

**如果没有看到：**
- ❌ 问题在于 OneBot 动作处理层面
- 检查是否收到了 send_message 动作请求
- 检查 HTTP 请求的格式是否正确

---

### 第三步：检查 Telegram 消息发送

查看日志中是否有任何错误信息，例如：

```
[错误日志示例]
send_message: 发送失败，error=telegram api returned an error
```

**可能的错误原因：**

| 错误信息 | 可能原因 | 解决方法 |
|---------|--------|--------|
| `CHAT_NOT_FOUND` | 群组不存在或 Bot 不在该群组 | 检查 group_id 是否正确；重新邀请 Bot 进入群组 |
| `CHAT_SEND_FORBIDDEN` | Bot 无权限在该群组发送消息 | 检查 Bot 权限设置；可能被静音或被限制 |
| `Message text is empty` | 消息内容为空 | 检查消息段数据是否正确 |
| `Too many requests` | 请求过于频繁 | 减少请求频率，等待限流恢复 |

---

## 完整的调试清单

- [ ] 确认服务器正在运行：`curl http://127.0.0.1:8080/ -d '{"action":"get_version"}' -H "Content-Type: application/json"`
- [ ] 确认私聊消息能正常发送（作为对比）
- [ ] 确认群组 ID 格式正确（应该是数字或负数，转为字符串）
- [ ] 确认 Bot 在该群组中是活跃的
- [ ] 查看日志中的 "处理群消息事件" 日志
- [ ] 查看日志中的 "send_message: 群消息" 日志
- [ ] 检查 Telegram 官方日志中是否有权限相关错误
- [ ] 尝试用不同的群组 ID 测试

---

## 日志级别调整

如果需要更详细的调试信息，修改 `config.json` 中的日志级别：

```json
{
  "log_level": "debug"
}
```

重启服务后会看到更详细的日志输出，包含：
- 参数获取的详细过程
- 消息转换的每一步
- Telegram API 调用的详细信息

---

## 常见问题

### Q：私聊消息正常，但群消息无法发送

**A：** 可能原因：
1. 群消息事件中的 `group_id` 被读取为了 0 或其他错误值
2. OneBot 业务端发送 `send_message` 时没有正确指定 `detail_type: "group"` 和 `group_id`
3. Bot 在群组中被静音或无权限发送消息

**解决方案：**
1. 检查日志中的 group_id 值是否正确
2. 确认业务端的请求格式完全符合文档
3. 检查 Bot 在 Telegram 群组中的权限

### Q：看到 "send_message: 群消息" 日志，但消息没有发送到 Telegram

**A：** 可能原因：
1. `detail_type` 或 `group_id` 参数没有正确解析
2. chatID 转换错误
3. Telegram API 返回错误

**解决方案：**
1. 启用 `debug` 日志级别查看详细信息
2. 检查运行时注入的 Telegram 凭据是否有效
3. 检查 Bot 是否有权限在该群组发送消息

### Q：出现 "无效的 detail_type" 错误

**A：** 说明请求中的 `detail_type` 既不是 "private" 也不是 "group"

**解决方案：**
- 确认请求的 JSON 格式完全正确
- `detail_type` 必须是小写的 `"private"` 或 `"group"`

---

## 更多帮助

如果问题仍未解决：

1. 收集完整的日志输出（同时启用 `debug` 级别）
2. 记录：
   - 群组 ID
   - 发送的请求 JSON
   - 服务器的完整日志输出
   - 预期和实际结果
3. 参考 [OneBot 12 实现文档](../docs/ONEBOT12-IMPLEMENTATION.md) 的动作部分

