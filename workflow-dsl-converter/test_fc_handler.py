#!/usr/bin/env python3
"""
测试函数计算入口
"""

import json
import sys
import os

# 添加 src 目录到路径
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'src'))

from index import handler


def test_plan():
    """测试 plan 方法"""
    print("=" * 60)
    print("测试 plan 方法")
    print("=" * 60)
    
    event = {
        "function": "plan",
        "params": {
            "difyDsl": {
                "version": "0.3.1",
                "kind": "app",
                "app": {
                    "name": "test-workflow",
                    "description": "测试工作流",
                    "mode": "advanced-chat"
                },
                "workflow": {
                    "conversation_variables": [],
                    "graph": {
                        "nodes": [
                            {
                                "id": "1",
                                "type": "custom",
                                "data": {
                                    "type": "start",
                                    "title": "开始"
                                },
                                "position": {"x": 100, "y": 100},
                                "positionAbsolute": {"x": 100, "y": 100}
                            },
                            {
                                "id": "2",
                                "type": "custom",
                                "data": {
                                    "type": "llm",
                                    "title": "LLM节点",
                                    "model": {
                                        "provider": "openai",
                                        "name": "gpt-4"
                                    },
                                    "prompt_template": [
                                        {"text": "你好"}
                                    ]
                                },
                                "position": {"x": 300, "y": 100},
                                "positionAbsolute": {"x": 300, "y": 100}
                            },
                            {
                                "id": "3",
                                "type": "custom",
                                "data": {
                                    "type": "tool",
                                    "title": "工具节点",
                                    "provider_id": "builtin",
                                    "tool_name": "web-scraper"
                                },
                                "position": {"x": 500, "y": 100},
                                "positionAbsolute": {"x": 500, "y": 100}
                            }
                        ],
                        "edges": [
                            {
                                "id": "1-2",
                                "source": "1",
                                "target": "2",
                                "sourceHandle": "source",
                                "targetHandle": "target"
                            },
                            {
                                "id": "2-3",
                                "source": "2",
                                "target": "3",
                                "sourceHandle": "source",
                                "targetHandle": "target"
                            }
                        ]
                    }
                }
            }
        }
    }
    
    result = handler(json.dumps(event), None)
    
    print("\n结果:")
    print(json.dumps(result, indent=2, ensure_ascii=False))
    
    if result.get("success"):
        print("\n✅ plan 方法测试通过")
    else:
        print("\n❌ plan 方法测试失败")
        return False
    
    return True


def test_convert():
    """测试 convert 方法"""
    print("\n" + "=" * 60)
    print("测试 convert 方法")
    print("=" * 60)
    
    event = {
        "function": "convert",
        "params": {
            "difyDsl": {
                "version": "0.3.1",
                "kind": "app",
                "app": {
                    "name": "test-workflow",
                    "description": "测试工作流",
                    "mode": "advanced-chat"
                },
                "workflow": {
                    "conversation_variables": [],
                    "graph": {
                        "nodes": [
                            {
                                "id": "1",
                                "type": "custom",
                                "data": {
                                    "type": "start",
                                    "title": "开始"
                                },
                                "position": {"x": 100, "y": 100},
                                "positionAbsolute": {"x": 100, "y": 100}
                            },
                            {
                                "id": "2",
                                "type": "custom",
                                "data": {
                                    "type": "code",
                                    "title": "代码节点",
                                    "code": "def main(): return {'result': 'ok'}",
                                    "code_language": "python3",
                                    "outputs": {}
                                },
                                "position": {"x": 300, "y": 100},
                                "positionAbsolute": {"x": 300, "y": 100}
                            }
                        ],
                        "edges": [
                            {
                                "id": "1-2",
                                "source": "1",
                                "target": "2",
                                "sourceHandle": "source",
                                "targetHandle": "target"
                            }
                        ]
                    }
                }
            },
            "compatibilityCheck": True
        }
    }
    
    result = handler(json.dumps(event), None)
    
    print("\n结果摘要:")
    if result.get("success"):
        data = result.get("data", {})
        print(f"  转换成功: {result.get('success')}")
        print(f"  节点数: {data.get('statistics', {}).get('totalNodes', 0)}")
        print(f"  边数: {data.get('statistics', {}).get('totalEdges', 0)}")
        print(f"  并行区域: {data.get('statistics', {}).get('parallelRegions', 0)}")
        
        # 显示部分 DSL
        aistudio_dsl = data.get('aiStudioDsl', {})
        print(f"\nAIStudio DSL 版本: {aistudio_dsl.get('version', 'N/A')}")
        print(f"AIStudio DSL 类型: {aistudio_dsl.get('kind', 'N/A')}")
        
        print("\n✅ convert 方法测试通过")
        return True
    else:
        print("\n❌ convert 方法测试失败")
        print(f"错误: {result.get('errorMsg')}")
        return False


def test_error_handling():
    """测试错误处理"""
    print("\n" + "=" * 60)
    print("测试错误处理")
    print("=" * 60)
    
    # 测试未知函数
    event = {
        "function": "unknown",
        "params": {}
    }
    
    result = handler(json.dumps(event), None)
    
    if not result.get("success") and "Unknown function" in result.get("errorMsg", ""):
        print("✅ 未知函数错误处理正确")
    else:
        print("❌ 未知函数错误处理失败")
        return False
    
    # 测试缺少参数
    event = {
        "function": "plan",
        "params": {}
    }
    
    result = handler(json.dumps(event), None)
    
    if not result.get("success") and "difyDsl is required" in result.get("errorMsg", ""):
        print("✅ 缺少参数错误处理正确")
    else:
        print("❌ 缺少参数错误处理失败")
        return False
    
    return True


def main():
    """运行所有测试"""
    print("\n" + "=" * 60)
    print("函数计算入口测试")
    print("=" * 60 + "\n")
    
    all_passed = True
    
    # 测试 plan
    if not test_plan():
        all_passed = False
    
    # 测试 convert
    if not test_convert():
        all_passed = False
    
    # 测试错误处理
    if not test_error_handling():
        all_passed = False
    
    print("\n" + "=" * 60)
    if all_passed:
        print("✅ 所有测试通过")
    else:
        print("❌ 部分测试失败")
    print("=" * 60 + "\n")
    
    return 0 if all_passed else 1


if __name__ == '__main__':
    sys.exit(main())

