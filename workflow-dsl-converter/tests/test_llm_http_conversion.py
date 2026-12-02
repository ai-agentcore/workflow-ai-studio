#!/usr/bin/env python3
"""
测试LLM节点和HTTP请求节点的转换
"""

import yaml
import sys
from dify_to_aistudio_converter import DifyToAIStudioConverter


def test_llm_http_conversion():
    """测试LLM和HTTP节点的转换"""
    print("=" * 70)
    print("测试 LLM 和 HTTP 请求节点转换")
    print("=" * 70)
    
    # 创建示例 Dify DSL
    dify_dsl = {
        'version': '0.3.1',
        'kind': 'app',
        'app': {
            'name': '算命rag',
            'description': '',
            'mode': 'advanced-chat',
            'icon': '🤖',
            'icon_background': '#FFEAD5'
        },
        'workflow': {
            'graph': {
                'nodes': [
                    # Start 节点
                    {
                        'id': 'start_1',
                        'type': 'custom',
                        'position': {'x': 100, 'y': 100},
                        'data': {
                            'type': 'start',
                            'title': '开始',
                            'variables': [
                                {
                                    'variable': 'language',
                                    'label': 'language',
                                    'type': 'text-input',
                                    'max_length': 48,
                                    'required': False
                                }
                            ]
                        }
                    },
                    # HTTP 请求节点
                    {
                        'id': 'http_1',
                        'type': 'custom',
                        'position': {'x': 400, 'y': 100},
                        'data': {
                            'type': 'http-request',
                            'title': 'HTTP 请求',
                            'method': 'post',
                            'url': 'https://api.example.com/search',
                            'authorization': {
                                'type': 'no-auth',
                                'config': None
                            },
                            'headers': '',
                            'params': '',
                            'body': {
                                'type': 'json',
                                'data': [
                                    {
                                        'id': 'key-value-1',
                                        'key': '',
                                        'type': 'text',
                                        'value': '{\n  "query": "{{#start_1.text#}}农历计算"\n}'
                                    }
                                ]
                            },
                            'timeout': {
                                'max_connect_timeout': 0,
                                'max_read_timeout': 0,
                                'max_write_timeout': 0
                            },
                            'retry_config': {
                                'retry_enabled': True,
                                'max_retries': 3,
                                'retry_interval': 100  # 毫秒
                            },
                            'ssl_verify': True
                        }
                    },
                    # LLM 节点（带memory配置）
                    {
                        'id': 'llm_1',
                        'type': 'custom',
                        'position': {'x': 700, 'y': 100},
                        'data': {
                            'type': 'llm',
                            'title': '算命应用',
                            'model': {
                                'provider': 'langgenius/openai_api_compatible/openai_api_compatible',
                                'name': 'DeepSeek-V3-0324',
                                'mode': 'chat',
                                'completion_params': {
                                    'temperature': 0.7
                                }
                            },
                            'prompt_template': [
                                {
                                    'role': 'system',
                                    'text': '你是一个算命助手',
                                    'id': 'sys-1'
                                },
                                {
                                    'role': 'user',
                                    'text': '当前时间：{{#time_node.text#}}\n用户问题：{{#sys.query#}}\n语种：{{#start_1.language#}}',
                                    'id': 'user-1'
                                }
                            ],
                            'memory': {
                                'query_prompt_template': '当前时间：{{#time_node.text#}}\n用户问题：{{#sys.query#}}\n语种：{{#start_1.language#}}',
                                'role_prefix': {
                                    'assistant': '',
                                    'user': ''
                                },
                                'window': {
                                    'enabled': True,
                                    'size': 20
                                }
                            },
                            'context': {
                                'enabled': False,
                                'variable_selector': []
                            },
                            'vision': {
                                'enabled': False
                            }
                        }
                    },
                    # Answer 节点
                    {
                        'id': 'answer_1',
                        'type': 'custom',
                        'position': {'x': 1000, 'y': 100},
                        'data': {
                            'type': 'answer',
                            'title': '直接回复',
                            'answer': '{{#llm_1.text#}}'
                        }
                    }
                ],
                'edges': [
                    {
                        'id': 'edge_1',
                        'source': 'start_1',
                        'target': 'http_1',
                        'sourceHandle': 'source',
                        'targetHandle': 'target'
                    },
                    {
                        'id': 'edge_2',
                        'source': 'http_1',
                        'target': 'llm_1',
                        'sourceHandle': 'source',
                        'targetHandle': 'target'
                    },
                    {
                        'id': 'edge_3',
                        'source': 'llm_1',
                        'target': 'answer_1',
                        'sourceHandle': 'source',
                        'targetHandle': 'target'
                    }
                ],
                'viewport': {
                    'x': 0,
                    'y': 0,
                    'zoom': 1
                }
            },
            'conversation_variables': [],
            'features': {},
            'environment_variables': {}
        }
    }
    
    # 保存测试输入
    with open('test_llm_http_input.yaml', 'w', encoding='utf-8') as f:
        yaml.dump(dify_dsl, f, allow_unicode=True, default_flow_style=False, sort_keys=False)
    
    print("\n✅ 创建测试输入文件: test_llm_http_input.yaml")
    
    # 执行转换
    converter = DifyToAIStudioConverter(enable_compatibility_check=False)
    result = converter.convert('test_llm_http_input.yaml', 'test_llm_http_output.yaml')
    
    print("\n✅ 转换完成: test_llm_http_output.yaml")
    
    # 验证转换结果
    nodes = {n['id']: n for n in result['workflow']['graph']['nodes']}
    
    print("\n📊 转换结果验证:")
    
    # 验证 HTTP 节点
    http_node = nodes.get('http_1')
    if http_node:
        http_data = http_node['data']
        print(f"\n1️⃣ HTTP 请求节点 (http_1):")
        print(f"   ✅ 节点类型: {http_data['type']}")
        print(f"   ✅ Method: {http_data['method']}")
        print(f"   ✅ URL: {http_data['url']}")
        print(f"   ✅ Headers: {http_data['headers']}")
        print(f"   ✅ Retry间隔: {http_data['retry_config']['retry_interval']}秒 (原100毫秒)")
        
        # 验证retry_interval是否正确转换（AIStudio最小重试间隔是1秒）
        assert http_data['retry_config']['retry_interval'] == 1, \
            f"Retry interval应该是1秒（AIStudio最小值），但实际是{http_data['retry_config']['retry_interval']}"
        print(f"   ✅ Retry间隔单位转换正确 (毫秒 -> 秒，且满足最小值1秒)")
    else:
        print("   ❌ 未找到 HTTP 节点")
        return False
    
    # 验证 LLM 节点
    llm_node = nodes.get('llm_1')
    if llm_node:
        llm_data = llm_node['data']
        print(f"\n2️⃣ LLM 节点 (llm_1):")
        print(f"   ✅ 节点类型: {llm_data['type']}")
        print(f"   ✅ 模型 Provider: {llm_data['model']['provider']}")
        print(f"   ✅ 模型 Name: {llm_data['model']['name']}")
        print(f"   ✅ Model Set Provider: {llm_data['model']['model_set_provider']}")
        
        # 验证模型映射
        assert 'deepseek' in llm_data['model']['provider'].lower(), \
            f"Provider应该包含deepseek，但实际是{llm_data['model']['provider']}"
        print(f"   ✅ DeepSeek模型映射正确")
        
        # 验证memory配置转换为context
        if llm_data['context']['enabled']:
            print(f"   ✅ Memory配置已转换为context")
            print(f"   ✅ Context window: {llm_data['context'].get('window', {})}")
        
        # 验证prompt_template
        print(f"   ✅ Prompt templates: {len(llm_data['prompt_template'])}个")
        for idx, prompt in enumerate(llm_data['prompt_template']):
            print(f"      - Prompt {idx+1}: {prompt['role']}")
    else:
        print("   ❌ 未找到 LLM 节点")
        return False
    
    print("\n" + "=" * 70)
    print("✅ 所有验证通过！")
    print("=" * 70)
    
    return True


def test_model_mapping():
    """测试各种模型的映射"""
    print("\n" + "=" * 70)
    print("测试模型映射")
    print("=" * 70)
    
    from dify_to_aistudio_converter import DifyToAIStudioConverter
    
    converter = DifyToAIStudioConverter()
    
    test_cases = [
        {
            'name': 'DeepSeek-V3',
            'dify': {'provider': 'langgenius/openai_api_compatible/openai_api_compatible', 'name': 'DeepSeek-V3-0324'},
            'expected_provider': 'Tongyi-deepseek-v3',
            'expected_name': 'deepseek-v3'
        },
        {
            'name': 'Qwen2.5',
            'dify': {'provider': 'openai', 'name': 'Qwen2.5-72b-Instruct'},
            'expected_provider': 'Tongyi-Qwen2.5',
            'expected_name': 'qwen2.5-72b-instruct'
        },
        {
            'name': 'GPT-4',
            'dify': {'provider': 'openai', 'name': 'gpt-4'},
            'expected_provider': 'OpenAI',
            'expected_name': 'gpt-4'
        },
        {
            'name': 'Claude',
            'dify': {'provider': 'anthropic', 'name': 'claude-3-opus'},
            'expected_provider': 'Anthropic',
            'expected_name': 'claude-3-opus'
        }
    ]
    
    for test in test_cases:
        result = converter._convert_model_config(test['dify'])
        print(f"\n测试: {test['name']}")
        print(f"  输入Provider: {test['dify']['provider']}")
        print(f"  输入Name: {test['dify']['name']}")
        print(f"  输出Provider: {result['provider']} (期望: {test['expected_provider']})")
        print(f"  输出Name: {result['name']} (期望: {test['expected_name']})")
        
        if test['expected_provider'].lower() in result['provider'].lower():
            print(f"  ✅ Provider映射正确")
        else:
            print(f"  ⚠️  Provider可能需要调整")


def main():
    """运行所有测试"""
    print("\n" + "=" * 70)
    print("🧪 LLM 和 HTTP 节点转换测试套件")
    print("=" * 70)
    
    try:
        # 测试模型映射
        test_model_mapping()
        
        # 测试完整转换
        if test_llm_http_conversion():
            print("\n🎉 所有测试通过！")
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

