#!/usr/bin/env python3
"""
OneBot 12 API 测试工具
用于测试 TG-OneBot 的 HTTP 和 WebSocket 接口
"""

import json
import requests
import websocket
import argparse
import sys
from typing import Dict, Any, Optional

class OneBotTester:
    def __init__(self, host: str = "127.0.0.1", http_port: int = 8080,
                 ws_port: int = 8081):
        self.http_url = f"http://{host}:{http_port}/"
        self.ws_url = f"ws://{host}:{ws_port}/"
        self.headers = {}
    
    def test_http_action(self, action: str, params: Optional[Dict[str, Any]] = None) -> Dict:
        """通过 HTTP 测试动作"""
        if params is None:
            params = {}
        
        data = {
            "action": action,
            "params": params
        }
        
        print(f"\n→ HTTP 请求: {action}")
        print(f"   参数: {json.dumps(params, ensure_ascii=False, indent=2)}")
        
        try:
            response = requests.post(
                self.http_url,
                json=data,
                headers=self.headers,
                timeout=10
            )
            result = response.json()
            print(f"← HTTP 响应:")
            print(f"   {json.dumps(result, ensure_ascii=False, indent=2)}")
            return result
        except Exception as e:
            print(f"✗ 错误: {e}")
            return {"status": "failed", "message": str(e)}
    
    def test_ws_action(self, action: str, params: Optional[Dict[str, Any]] = None) -> Dict:
        """通过 WebSocket 测试动作"""
        if params is None:
            params = {}
        
        data = {
            "action": action,
            "params": params
        }
        
        print(f"\n→ WebSocket 请求: {action}")
        print(f"   参数: {json.dumps(params, ensure_ascii=False, indent=2)}")
        
        try:
            ws = websocket.create_connection(self.ws_url, header=self.headers)
            ws.send(json.dumps(data))
            result = json.loads(ws.recv())
            ws.close()
            
            print(f"← WebSocket 响应:")
            print(f"   {json.dumps(result, ensure_ascii=False, indent=2)}")
            return result
        except Exception as e:
            print(f"✗ 错误: {e}")
            return {"status": "failed", "message": str(e)}
    
    def run_tests(self, protocol: str = "http"):
        """运行测试套件"""
        print(f"\n{'='*60}")
        print(f"OneBot 12 API 测试 ({protocol.upper()})")
        print(f"{'='*60}")
        
        test_func = self.test_http_action if protocol == "http" else self.test_ws_action
        
        # 测试 1: 获取版本信息
        print("\n[测试 1] 获取版本信息")
        test_func("get_version")
        
        # 测试 2: 获取状态
        print("\n[测试 2] 获取运行状态")
        test_func("get_status")
        
        # 测试 3: 获取自身信息
        print("\n[测试 3] 获取机器人自身信息")
        test_func("get_self_info")
        
        # 测试 4: 获取支持的动作列表
        print("\n[测试 4] 获取支持的动作列表")
        test_func("get_supported_actions")
        
        # 测试 5: 发送私聊消息 (需要用户提供 user_id)
        print("\n[测试 5] 发送私聊消息 (跳过 - 需要有效的 user_id)")
        # user_id = input("输入目标用户 ID (或按回车跳过): ").strip()
        # if user_id:
        #     test_func("send_message", {
        #         "detail_type": "private",
        #         "user_id": user_id,
        #         "message": [{"type": "text", "data": {"text": "测试消息"}}]
        #     })
        
        print(f"\n{'='*60}")
        print("测试完成")
        print(f"{'='*60}\n")

def main():
    parser = argparse.ArgumentParser(description="OneBot 12 API 测试工具")
    parser.add_argument("--host", default="127.0.0.1", help="服务器地址")
    parser.add_argument("--http-port", type=int, default=8080, help="HTTP 端口")
    parser.add_argument("--ws-port", type=int, default=8081, help="WebSocket 端口")
    parser.add_argument("--protocol", choices=["http", "ws"], default="http", 
                        help="测试协议")
    parser.add_argument("--action", help="测试单个动作")
    parser.add_argument("--params", help="动作参数 (JSON 格式)")
    
    args = parser.parse_args()
    
    tester = OneBotTester(
        host=args.host,
        http_port=args.http_port,
        ws_port=args.ws_port
    )
    
    if args.action:
        # 测试单个动作
        params = json.loads(args.params) if args.params else {}
        if args.protocol == "http":
            tester.test_http_action(args.action, params)
        else:
            tester.test_ws_action(args.action, params)
    else:
        # 运行完整测试套件
        tester.run_tests(args.protocol)

if __name__ == "__main__":
    main()
