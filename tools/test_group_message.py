#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
OneBot 12 群消息测试脚本
用于调试群消息发送是否生效
"""

import requests
import json
import sys

def send_group_message(host, port, group_id, text):
    """发送群消息"""
    url = f"http://{host}:{port}/"
    
    payload = {
        "action": "send_message",
        "params": {
            "detail_type": "group",
            "group_id": str(group_id),
            "message": [
                {"type": "text", "data": {"text": text}}
            ]
        }
    }
    
    print(f"[INFO] 发送请求:")
    print(json.dumps(payload, indent=2, ensure_ascii=False))
    
    try:
        response = requests.post(url, json=payload, timeout=10)
        print(f"\n[INFO] 状态码: {response.status_code}")
        print(f"[INFO] 响应:")
        resp_json = response.json()
        print(json.dumps(resp_json, indent=2, ensure_ascii=False))
        
        if resp_json.get("status") == "ok":
            print(f"\n✅ 群消息发送成功！")
            print(f"   message_id: {resp_json['data']['message_id']}")
            return True
        else:
            print(f"\n❌ 群消息发送失败！")
            print(f"   错误: {resp_json.get('message')}")
            return False
    except Exception as e:
        print(f"\n❌ 发送失败: {e}")
        return False


def send_private_message(host, port, user_id, text):
    """发送私聊消息（用于对比）"""
    url = f"http://{host}:{port}/"
    
    payload = {
        "action": "send_message",
        "params": {
            "detail_type": "private",
            "user_id": str(user_id),
            "message": [
                {"type": "text", "data": {"text": text}}
            ]
        }
    }
    
    print(f"[INFO] 发送请求:")
    print(json.dumps(payload, indent=2, ensure_ascii=False))
    
    try:
        response = requests.post(url, json=payload, timeout=10)
        print(f"\n[INFO] 状态码: {response.status_code}")
        print(f"[INFO] 响应:")
        resp_json = response.json()
        print(json.dumps(resp_json, indent=2, ensure_ascii=False))
        
        if resp_json.get("status") == "ok":
            print(f"\n✅ 私聊消息发送成功！")
            print(f"   message_id: {resp_json['data']['message_id']}")
            return True
        else:
            print(f"\n❌ 私聊消息发送失败！")
            print(f"   错误: {resp_json.get('message')}")
            return False
    except Exception as e:
        print(f"\n❌ 发送失败: {e}")
        return False


if __name__ == "__main__":
    import argparse
    
    parser = argparse.ArgumentParser(description="OneBot 12 群消息测试")
    parser.add_argument("--host", default="127.0.0.1", help="OneBot 服务器地址")
    parser.add_argument("--port", type=int, default=8080, help="OneBot HTTP 端口")
    parser.add_argument("--group-id", type=int, help="群组 ID（用于发送群消息测试）")
    parser.add_argument("--user-id", type=int, help="用户 ID（用于发送私聊消息测试）")
    parser.add_argument("--text", default="测试消息", help="消息内容")
    parser.add_argument("--test-type", choices=["group", "private", "both"], default="both", 
                        help="测试类型")
    
    args = parser.parse_args()
    
    print("=" * 60)
    print("OneBot 12 群消息发送测试")
    print("=" * 60)
    
    success = True
    
    if args.test_type in ["group", "both"]:
        if not args.group_id:
            print("❌ 错误：测试群消息需要 --group-id 参数")
            print("\n使用示例:")
            print("  python3 test_group_message.py --group-id=<group_id> --text='测试群消息'")
            sys.exit(1)
        
        print(f"\n[测试 1] 发送群消息到群组 {args.group_id}")
        print("-" * 60)
        success = send_group_message(args.host, args.port, args.group_id, args.text)
    
    if args.test_type in ["private", "both"]:
        if not args.user_id:
            print("❌ 错误：测试私聊消息需要 --user-id 参数")
            print("\n使用示例:")
            print("  python3 test_group_message.py --user-id=<user_id> --text='测试私聊消息'")
            if args.test_type == "private":
                sys.exit(1)
        else:
            print(f"\n[测试 2] 发送私聊消息到用户 {args.user_id}")
            print("-" * 60)
            success = send_private_message(args.host, args.port, args.user_id, args.text) and success
    
    print("\n" + "=" * 60)
    if success:
        print("✅ 测试完成，所有消息都已发送")
    else:
        print("❌ 测试完成，但部分消息发送失败")
    print("=" * 60)
    
    # 调试建议
    print("\n[调试建议]")
    print("1. 查看服务器日志（应看到 'send_message:' 开头的日志）")
    print("2. 确认群组 ID 是否正确（通常是负数）")
    print("3. 确认 Bot 是否有权限在该群组发送消息")
    print("4. 查看 'send_message:' 日志中的 'detail_type' 和 'group_id' 值是否正确")
    print("5. 如果 detail_type 为 'group' 但 group_id 为 0 或错误，说明参数没有正确解析")
    
    sys.exit(0 if success else 1)
