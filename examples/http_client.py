#!/usr/bin/env python3
"""
TG-OneBot HTTP 客户端示例
演示如何通过 HTTP 接口调用 OneBot 动作
"""

import requests
import json

class OneBotHTTPClient:
    def __init__(self, host="127.0.0.1", port=8080):
        self.base_url = f"http://{host}:{port}/"
        self.headers = {"Content-Type": "application/json"}
    
    def call_action(self, action, params=None):
        """调用 OneBot 动作"""
        if params is None:
            params = {}
        
        data = {
            "action": action,
            "params": params
        }
        
        response = requests.post(self.base_url, json=data, headers=self.headers)
        return response.json()
    
    def get_version(self):
        """获取版本信息"""
        return self.call_action("get_version")
    
    def get_self_info(self):
        """获取 Bot 自身信息"""
        return self.call_action("get_self_info")
    
    def get_status(self):
        """获取运行状态"""
        return self.call_action("get_status")
    
    def send_text_message(self, user_id, text):
        """发送文本消息"""
        return self.call_action("send_message", {
            "detail_type": "private",
            "user_id": user_id,
            "message": [
                {
                    "type": "text",
                    "data": {"text": text}
                }
            ]
        })
    
    def send_group_text_message(self, group_id, text):
        """发送群组文本消息"""
        return self.call_action("send_message", {
            "detail_type": "group",
            "group_id": group_id,
            "message": [
                {
                    "type": "text",
                    "data": {"text": text}
                }
            ]
        })
    
    def send_image_message(self, user_id, file_id):
        """发送图片消息"""
        return self.call_action("send_message", {
            "detail_type": "private",
            "user_id": user_id,
            "message": [
                {
                    "type": "image",
                    "data": {"file_id": file_id}
                }
            ]
        })
    
    def get_group_info(self, group_id):
        """获取群组信息"""
        return self.call_action("get_group_info", {
            "group_id": group_id
        })
    
    def get_group_member_info(self, group_id, user_id):
        """获取群成员信息"""
        return self.call_action("get_group_member_info", {
            "group_id": group_id,
            "user_id": user_id
        })

def main():
    # 创建客户端
    client = OneBotHTTPClient()
    
    print("=" * 60)
    print("TG-OneBot HTTP 客户端示例")
    print("=" * 60)
    
    # 1. 获取版本信息
    print("\n1. 获取版本信息")
    version = client.get_version()
    print(json.dumps(version, indent=2, ensure_ascii=False))
    
    # 2. 获取 Bot 信息
    print("\n2. 获取 Bot 信息")
    self_info = client.get_self_info()
    print(json.dumps(self_info, indent=2, ensure_ascii=False))
    
    # 3. 获取状态
    print("\n3. 获取运行状态")
    status = client.get_status()
    print(json.dumps(status, indent=2, ensure_ascii=False))
    
    # 4. 发送消息示例（需要有效的 user_id）
    print("\n4. 发送消息示例")
    print("提示：要发送消息，请取消下面代码的注释并填入有效的 user_id")
    # user_id = "123456789"  # 替换为实际的用户 ID
    # result = client.send_text_message(user_id, "Hello from TG-OneBot!")
    # print(json.dumps(result, indent=2, ensure_ascii=False))
    
    print("\n" + "=" * 60)
    print("示例运行完成")
    print("=" * 60)

if __name__ == "__main__":
    main()
