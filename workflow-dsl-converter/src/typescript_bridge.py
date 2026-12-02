"""
Python 到 TypeScript CloudFlowConverter 的桥接
使用 subprocess 调用预编译的 Node.js 代码

数据传输方式：
  输入: 通过 stdin pipe 传入 JSON（不写临时文件，避免多租户安全问题）
  输出: 通过 stdout pipe 读取 JSON（Node.js 侧用 write callback 确保大数据完整刷出）
"""

import json
import subprocess
import time
from pathlib import Path
from typing import Dict, Any, Optional


class TypeScriptBridge:
    """TypeScript CloudFlowConverter 桥接器"""
    
    def __init__(self):
        """初始化桥接器"""
        self.base_path = Path(__file__).parent
        
        # 使用独立打包的 CloudFlowConverter bundle
        self.converter_js = self.base_path / "converter_wrapper.js"
        self.node_path = "node"
        
        # 验证文件存在
        if not self.converter_js.exists():
            raise FileNotFoundError(
                f"CloudFlowConverter wrapper not found at: {self.converter_js}\n"
                f"Please ensure cloudflow-converter.js exists in the same directory"
            )
        
        print(f"TypeScript Bridge initialized: {self.converter_js}")
    
    def convert_to_flow_definition(
        self, 
        aistudio_dsl: Dict[str, Any],
        timeout: int = 30
    ) -> Dict[str, Any]:
        """
        调用 TypeScript CloudFlowConverter 将 AIStudio DSL 转换为 Flow Definition
        
        数据全程通过 stdin/stdout pipe 传输，不经过文件系统，
        避免 FC 实例多租户共享 /tmp 时的数据泄露风险。
        
        Args:
            aistudio_dsl: AIStudio DSL 数据（包含 workflow.graph 等）
            timeout: 超时时间（秒），默认 30 秒
            
        Returns:
            {
                'success': bool,
                'definition': str,
                'flowName': str,
                'error': Optional[str],
                'duration_ms': int,
            }
        """
        start_time = time.time()
        
        try:
            # 序列化输入数据（传给 stdin）
            json_input = json.dumps(aistudio_dsl, ensure_ascii=False)
            
            # 通过 stdin pipe 传入数据，stdout pipe 读取结果
            # Node.js 侧使用 process.stdout.write + callback 确保大数据完整刷出
            result = subprocess.run(
                [self.node_path, str(self.converter_js)],
                input=json_input,
                capture_output=True,
                text=True,
                timeout=timeout,
                cwd=str(self.base_path),
                env={
                    **subprocess.os.environ,
                    'NODE_ENV': 'production',
                }
            )
            
            duration_ms = int((time.time() - start_time) * 1000)
            
            # 检查返回码
            if result.returncode != 0:
                error_msg = result.stderr.strip() if result.stderr else 'Unknown error'
                print(f"TypeScript conversion failed: {error_msg}")
                return {
                    'success': False,
                    'definition': '',
                    'flowName': '',
                    'error': f'Node.js process failed (exit code {result.returncode}): {error_msg}',
                    'duration_ms': duration_ms,
                }
            
            # 解析 stdout（JSON 格式）
            try:
                output = json.loads(result.stdout)
                
                if not output.get('success', False):
                    return {
                        'success': False,
                        'definition': '',
                        'flowName': '',
                        'error': output.get('error', 'Unknown TypeScript error'),
                        'duration_ms': duration_ms,
                    }
                
                return {
                    'success': True,
                    'definition': output.get('definition', ''),
                    'flowName': output.get('flowName', ''),
                    'modelReferences': output.get('modelReferences', []),
                    'error': None,
                    'duration_ms': duration_ms,
                }
                
            except json.JSONDecodeError as e:
                stdout_preview = result.stdout[:500] if result.stdout else '(empty)'
                print(f"Failed to parse TypeScript output ({len(result.stdout)} bytes): {e}")
                print(f"stdout preview: {stdout_preview}")
                return {
                    'success': False,
                    'definition': '',
                    'flowName': '',
                    'error': f'Failed to parse TypeScript output ({len(result.stdout)} bytes): {str(e)}',
                    'duration_ms': duration_ms,
                }
                
        except subprocess.TimeoutExpired:
            duration_ms = timeout * 1000
            print(f"TypeScript conversion timeout after {timeout}s")
            return {
                'success': False,
                'definition': '',
                'flowName': '',
                'error': f'Conversion timeout after {timeout}s',
                'duration_ms': duration_ms,
            }
            
        except FileNotFoundError as e:
            print(f"Node.js not found: {e}")
            return {
                'success': False,
                'definition': '',
                'flowName': '',
                'error': f'Node.js runtime not found: {str(e)}',
                'duration_ms': int((time.time() - start_time) * 1000),
            }
            
        except Exception as e:
            print(f"Unexpected error in TypeScript bridge: {e}")
            import traceback
            traceback.print_exc()
            return {
                'success': False,
                'definition': '',
                'flowName': '',
                'error': f'Unexpected error: {str(e)}',
                'duration_ms': int((time.time() - start_time) * 1000),
            }


# 单例模式（避免重复创建）
_bridge_instance: Optional[TypeScriptBridge] = None


def get_typescript_bridge() -> TypeScriptBridge:
    """
    获取 TypeScript 桥接器单例
    
    Returns:
        TypeScriptBridge 实例
    """
    global _bridge_instance
    if _bridge_instance is None:
        _bridge_instance = TypeScriptBridge()
    return _bridge_instance
