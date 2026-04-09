#!/bin/bash
# 群消息接收诊断脚本

echo "════════════════════════════════════════════════════════════"
echo "  群消息接收诊断工具"
echo "════════════════════════════════════════════════════════════"
echo ""

if [ $# -eq 0 ]; then
    echo "❌ 错误：必须指定步骤"
    echo ""
    echo "使用方法："
    echo "  ./diagnose_group_message.sh check-bot     # 检查 Bot 信息"
    echo "  ./diagnose_group_message.sh find-groups   # 查找 Bot 所在的群组"
    echo "  ./diagnose_group_message.sh test          # 发送测试消息"
    echo ""
    exit 1
fi

case "$1" in
    check-bot)
        echo "[步骤 1] 检查 Bot 连接状态..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        echo "请确认以下项目："
        echo ""
        echo "✓ 启动 TG-OneBot 服务："
        echo "  $ TG_ONEBOT_TELEGRAM_TOKEN=... go run ./cmd/tg-onebot -config config.json"
        echo ""
        echo "✓ 在另一个终端测试连接："
        echo "  $ curl -X POST http://127.0.0.1:8080/ \\"
        echo "    -H 'Content-Type: application/json' \\"
        echo "    -d '{\"action\":\"get_version\"}' | jq ."
        echo ""
        echo "✓ 应该看到类似的响应："
        echo "  {\"status\":\"ok\",\"data\":{\"impl\":\"tg-onebot\",\"onebot_version\":\"12\"}}"
        echo ""
        ;;
    find-groups)
        echo "[步骤 2] 检查 Bot 是否在群组中..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        echo "⚠️  重要：你需要手动确认以下事项："
        echo ""
        echo "1️⃣  打开 Telegram 应用"
        echo "2️⃣  检查你的 Bot 是否在某个群组中"
        echo "3️⃣  如果没有，请将 Bot 添加到一个群组"
        echo "     - 在群组中 @<你的Bot账号>"
        echo "     - 或者复制 Bot 链接并在群组中粘贴"
        echo ""
        echo "4️⃣  确认群组中有其他成员或至少是你自己"
        echo ""
        echo "确认完毕后，继续执行下一步..."
        echo ""
        ;;
    test)
        echo "[步骤 3] 发送测试消息..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        echo "现在请在 Bot 所在的群组中发送一条消息。"
        echo ""
        echo "✓ 指定用户在群组中发送消息，例如："
        echo "  '测试群消息' 或 'Hello Group'"
        echo ""
        echo "✓ 同时观察 TG-OneBot 服务的日志输出"
        echo ""
        echo "预期的日志输出："
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        echo "✅ 群消息应该出现类似的日志（ChatType 不是 private）："
        echo "   INFO[...] 收到来自用户 123456 的消息: ID=100, Text=..., ChatType=supergroup, ChatID=-100123456"
        echo ""
        echo "❌ 如果看不到任何日志，说明："
        echo "   - Bot 可能没有收到群组消息"
        echo "   - 或 Bot 权限有限制"
        echo "   - 或消息确实没有发送到 Bot 所在的群组"
        echo ""
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        ;;
    *)
        echo "❌ 未知的步骤: $1"
        echo ""
        echo "有效的步骤："
        echo "  - check-bot     检查 Bot 连接"
        echo "  - find-groups   查找群组"
        echo "  - test          发送测试消息"
        echo ""
        exit 1
        ;;
esac
