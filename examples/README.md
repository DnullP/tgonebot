# 示例

本目录保留两类示例：

- `http_client.py`：以 OneBot 客户端身份访问独立运行的 TG-OneBot 服务。
- `sdk/main.go`：把 TG-OneBot 作为 Go 模块嵌入到你自己的程序中。

## 独立服务模式

先启动 CLI：

```bash
TG_ONEBOT_TELEGRAM_TOKEN=... go run ./cmd/tg-onebot -config config.json
```

然后运行 HTTP 示例：

```bash
python3 examples/http_client.py
```

## 模块嵌入模式

运行嵌入示例：

```bash
TG_ONEBOT_TELEGRAM_TOKEN=... go run ./examples/sdk
```

这个模式下，TG-OneBot 不再作为独立进程存在，而是和你的业务进程共享生命周期。
