#!/usr/bin/env python3
"""
测试prompt_template的转换，特别是memory中的query_prompt_template
"""

import yaml
import sys
from dify_to_aistudio_converter import DifyToAIStudioConverter


def test_memory_query_prompt():
    """测试memory中的query_prompt_template转换"""
    print("=" * 70)
    print("测试 Memory Query Prompt Template 转换")
    print("=" * 70)
    
    # 测试用例1：只有system prompt，memory中有query_prompt
    test_case_1 = {
        'version': '0.3.1',
        'kind': 'app',
        'app': {'name': '测试1', 'mode': 'workflow'},
        'workflow': {
            'graph': {
                'nodes': [
                    {
                        'id': 'start_1',
                        'type': 'custom',
                        'position': {'x': 100, 'y': 100},
                        'data': {
                            'type': 'start',
                            'title': '开始',
                            'variables': []
                        }
                    },
                    {
                        'id': 'llm_1',
                        'type': 'custom',
                        'position': {'x': 400, 'y': 100},
                        'data': {
                            'type': 'llm',
                            'title': 'LLM节点',
                            'model': {
                                'provider': 'openai',
                                'name': 'gpt-4',
                                'completion_params': {'temperature': 0.7}
                            },
                            'prompt_template': [
                                {
                                    'role': 'system',
                                    'text': '你是一个助手',
                                    'id': 'sys-1'
                                }
                            ],
                            'memory': {
                                'query_prompt_template': '用户问题：{{#sys.query#}}',
                                'window': {'enabled': True, 'size': 10}
                            },
                            'context': {'enabled': False},
                            'vision': {'enabled': False}
                        }
                    }
                ],
                'edges': [
                    {
                        'id': 'edge_1',
                        'source': 'start_1',
                        'target': 'llm_1'
                    }
                ]
            },
            'conversation_variables': [],
            'features': {},
            'environment_variables': {}
        }
    }
    
    # 测试用例2：已有user prompt和memory中的query_prompt（内容相同）
    test_case_2 = {
        'version': '0.3.1',
        'kind': 'app',
        'app': {'name': '测试2', 'mode': 'workflow'},
        'workflow': {
            'graph': {
                'nodes': [
                    {
                        'id': 'start_1',
                        'type': 'custom',
                        'position': {'x': 100, 'y': 100},
                        'data': {
                            'type': 'start',
                            'title': '开始',
                            'variables': []
                        }
                    },
                    {
                        'id': 'llm_2',
                        'type': 'custom',
                        'position': {'x': 400, 'y': 100},
                        'data': {
                            'type': 'llm',
                            'title': 'LLM节点',
                            'model': {
                                'provider': 'openai',
                                'name': 'gpt-4',
                                'completion_params': {'temperature': 0.7}
                            },
                            'prompt_template': [
                                {
                                    'role': 'system',
                                    'text': '你是一个助手',
                                    'id': 'sys-1'
                                },
                                {
                                    'role': 'user',
                                    'text': '用户问题：{{#sys.query#}}',
                                    'id': 'user-1'
                                }
                            ],
                            'memory': {
                                'query_prompt_template': '用户问题：{{#sys.query#}}',
                                'window': {'enabled': True, 'size': 10}
                            },
                            'context': {'enabled': False},
                            'vision': {'enabled': False}
                        }
                    }
                ],
                'edges': [
                    {
                        'id': 'edge_1',
                        'source': 'start_1',
                        'target': 'llm_2'
                    }
                ]
            },
            'conversation_variables': [],
            'features': {},
            'environment_variables': {}
        }
    }
    
    # 测试用例3：已有user prompt和memory中的query_prompt（内容不同）
    test_case_3 = {
        'version': '0.3.1',
        'kind': 'app',
        'app': {'name': '测试3', 'mode': 'workflow'},
        'workflow': {
            'graph': {
                'nodes': [
                    {
                        'id': 'start_1',
                        'type': 'custom',
                        'position': {'x': 100, 'y': 100},
                        'data': {
                            'type': 'start',
                            'title': '开始',
                            'variables': []
                        }
                    },
                    {
                        'id': 'llm_3',
                        'type': 'custom',
                        'position': {'x': 400, 'y': 100},
                        'data': {
                            'type': 'llm',
                            'title': 'LLM节点',
                            'model': {
                                'provider': 'openai',
                                'name': 'gpt-4',
                                'completion_params': {'temperature': 0.7}
                            },
                            'prompt_template': [
                                {
                                    'role': 'system',
                                    'text': '你是一个助手',
                                    'id': 'sys-1'
                                },
                                {
                                    'role': 'user',
                                    'text': '简单问题：{{#sys.query#}}',
                                    'id': 'user-1'
                                }
                            ],
                            'memory': {
                                'query_prompt_template': '当前时间：{{#time.text#}}\n用户问题：{{#sys.query#}}',
                                'window': {'enabled': True, 'size': 10}
                            },
                            'context': {'enabled': False},
                            'vision': {'enabled': False}
                        }
                    }
                ],
                'edges': [
                    {
                        'id': 'edge_1',
                        'source': 'start_1',
                        'target': 'llm_3'
                    }
                ]
            },
            'conversation_variables': [],
            'features': {},
            'environment_variables': {}
        }
    }
    
    test_cases = [
        ('测试1: 只有system prompt + memory query_prompt', test_case_1, 'llm_1', 2),
        ('测试2: 已有相同user prompt + memory query_prompt', test_case_2, 'llm_2', 2),
        ('测试3: 已有不同user prompt + memory query_prompt', test_case_3, 'llm_3', 3)
    ]
    
    converter = DifyToAIStudioConverter(enable_compatibility_check=False)
    
    for test_name, test_data, llm_node_id, expected_prompt_count in test_cases:
        print(f"\n{test_name}")
        print("-" * 70)
        
        # 保存测试输入
        test_file = f"test_prompt_{llm_node_id}.yaml"
        with open(test_file, 'w', encoding='utf-8') as f:
            yaml.dump(test_data, f, allow_unicode=True, default_flow_style=False)
        
        # 执行转换
        output_file = f"output_prompt_{llm_node_id}.yaml"
        result = converter.convert(test_file, output_file)
        
        # 验证结果
        nodes = {n['id']: n for n in result['workflow']['graph']['nodes']}
        llm_node = nodes.get(llm_node_id)
        
        if llm_node:
            prompt_template = llm_node['data']['prompt_template']
            print(f"Prompt Template 数量: {len(prompt_template)} (期望: {expected_prompt_count})")
            
            for idx, prompt in enumerate(prompt_template):
                print(f"  {idx+1}. {prompt['role']}: {prompt['text'][:50]}...")
            
            # 检查是否有user角色的prompt
            user_prompts = [p for p in prompt_template if p['role'] == 'user']
            print(f"User Prompts 数量: {len(user_prompts)}")
            
            if len(prompt_template) == expected_prompt_count:
                print(f"✅ 测试通过")
            else:
                print(f"❌ 测试失败: 期望{expected_prompt_count}个prompt，实际{len(prompt_template)}个")
                return False
        else:
            print(f"❌ 未找到节点 {llm_node_id}")
            return False
    
    print("\n" + "=" * 70)
    print("✅ 所有测试通过！")
    print("=" * 70)
    return True


def main():
    """运行测试"""
    try:
        if test_memory_query_prompt():
            print("\n🎉 Prompt Template 转换测试成功！")
            return 0
        else:
            print("\n❌ 测试失败")
            return 1
    except Exception as e:
        print(f"\n❌ 测试异常: {e}")
        import traceback
        traceback.print_exc()
        return 1


if __name__ == '__main__':
    sys.exit(main())

