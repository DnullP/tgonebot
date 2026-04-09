# 贡献指南

感谢你考虑为 TG-OneBot 做出贡献！

## 如何贡献

### 报告 Bug

如果你发现了 bug，请创建一个 issue 并包含以下信息：

- 详细的问题描述
- 复现步骤
- 预期行为和实际行为
- 运行环境（Go 版本、操作系统等）
- 相关日志或错误信息

### 提交新功能

在开始开发新功能之前：

1. 先创建一个 issue 讨论该功能的必要性
2. 等待维护者的反馈
3. Fork 仓库并创建新分支开始开发

### 开发流程

1. **Fork 仓库**

```bash
# 在 GitHub 上点击 Fork 按钮
```

2. **克隆你的 Fork**

```bash
git clone https://github.com/DnullP/tg-onebot.git
cd tg-onebot
```

3. **创建特性分支**

```bash
git checkout -b feature/your-feature-name
```

4. **进行开发**

- 遵循代码规范
- 添加必要的测试
- 更新文档

5. **运行测试**

```bash
go test ./...
```

6. **提交代码**

```bash
git add .
git commit -m "feat: 添加某某功能"
```

7. **推送到你的 Fork**

```bash
git push origin feature/your-feature-name
```

8. **创建 Pull Request**

在 GitHub 上创建 PR，描述你的更改。

## 代码规范

### Go 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 [Effective Go](https://golang.org/doc/effective_go.html)
- 保持函数简短，单一职责
- 添加必要的注释

### 提交信息规范

使用语义化的提交信息：

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Type 类型：**

- `feat`: 新功能
- `fix`: Bug 修复
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 重构
- `test`: 测试相关
- `chore`: 构建/工具相关

**示例：**

```
feat(adapter): 添加消息撤回功能

实现了 OneBot 12 的消息撤回接口，映射到 Telegram 的 deleteMessage API。

Closes #123
```

### 测试要求

- 所有新功能必须包含测试
- 保持测试覆盖率不低于现有水平
- 测试应该是独立、可重复的

### 文档要求

- 更新 README.md 中的功能列表
- 为新的 API 添加使用示例
- 更新相关的接口文档

## Pull Request 流程

1. 确保所有测试通过
2. 更新 README.md 和相关文档
3. PR 描述清晰，说明改动内容和原因
4. 等待代码审查
5. 根据反馈进行修改
6. 合并到主分支

## 获取帮助

- 查看现有的 [Issues](https://github.com/DnullP/tg-onebot/issues)
- 阅读 [OneBot 12 标准文档](https://12.onebot.dev/)
- 参考 [Telegram Bot API](https://core.telegram.org/bots/api)

## 行为准则

- 尊重他人
- 包容不同观点
- 接受建设性批评
- 关注对社区最有利的事情

## 许可证

通过贡献代码，你同意你的贡献将在 MIT 许可证下发布。
