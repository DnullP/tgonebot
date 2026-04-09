# 更新日志

所有重要的项目更改都会记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [未发布]

### 新增
- 无

### 变更
- 无

### 修复
- 无

## [1.0.0] - 2024-01-01

### 新增
- 🎉 首次发布
- ✅ 完整实现 OneBot 12 标准协议
- ✅ 支持 HTTP 和 WebSocket 通信方式
- ✅ 支持 HTTP Webhook 和反向 WebSocket
- ✅ 实现消息接收与发送（文本、图片、语音、视频等）
- ✅ 支持私聊和群聊
- ✅ 群组管理功能
- ✅ 用户信息查询
- ✅ 配置文件管理
- ✅ 完善的日志系统
- ✅ 单元测试覆盖
- ✅ Python 测试工具
- ✅ 构建和运行脚本
- 📚 完整的文档

### 支持的 OneBot 动作
- `send_message` - 发送消息
- `delete_message` - 删除消息（受限）
- `get_self_info` - 获取机器人信息
- `get_user_info` - 获取用户信息（受限）
- `get_group_info` - 获取群组信息
- `get_group_member_info` - 获取群成员信息
- `leave_group` - 退出群组
- `get_status` - 获取运行状态
- `get_version` - 获取版本信息
- `get_supported_actions` - 获取支持的动作列表

### 支持的 OneBot 事件
- 私聊消息事件
- 群组消息事件
- 心跳事件

### 支持的消息段
- 文本消息
- 图片消息
- 语音消息
- 音频消息
- 视频消息
- 文件消息
- 位置消息（仅接收）
- 回复消息

[未发布]: https://github.com/yourusername/tg-onebot/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/yourusername/tg-onebot/releases/tag/v1.0.0
