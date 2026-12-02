#!/usr/bin/env python3
"""
DSL 编码/解码辅助工具

用于在客户端对 Dify DSL 进行 Base64 编码，以绕过 WAF 限制
"""

import json
import yaml
import base64
import gzip
import argparse
from typing import Dict, Any


def encode_dsl(dsl_data: Any, compress: bool = False) -> str:
    """
    对 DSL 数据进行 Base64 编码
    
    Args:
        dsl_data: DSL 数据（字典、字符串或文件路径）
        compress: 是否使用 gzip 压缩（推荐用于大型 DSL）
        
    Returns:
        Base64 编码后的字符串
    """
    # 如果是字符串且是文件路径，读取文件
    if isinstance(dsl_data, str):
        try:
            with open(dsl_data, 'r', encoding='utf-8') as f:
                content = f.read()
                # 尝试解析为 YAML/JSON
                try:
                    dsl_data = yaml.safe_load(content)
                except:
                    dsl_data = json.loads(content)
        except FileNotFoundError:
            # 不是文件路径，当作字符串处理
            pass
    
    # 转换为 JSON 字符串
    if isinstance(dsl_data, dict):
        dsl_str = json.dumps(dsl_data, ensure_ascii=False)
    else:
        dsl_str = str(dsl_data)
    
    # 转换为 bytes
    dsl_bytes = dsl_str.encode('utf-8')
    
    # 可选：gzip 压缩
    if compress:
        dsl_bytes = gzip.compress(dsl_bytes, compresslevel=9)
    
    # Base64 编码
    encoded = base64.b64encode(dsl_bytes).decode('ascii')
    
    return encoded


def decode_dsl(encoded_str: str, compressed: bool = False) -> Dict:
    """
    解码 Base64 编码的 DSL
    
    Args:
        encoded_str: Base64 编码的字符串
        compressed: 是否经过 gzip 压缩
        
    Returns:
        解码后的 DSL 字典
    """
    # Base64 解码
    decoded_bytes = base64.b64decode(encoded_str)
    
    # 可选：gzip 解压
    if compressed:
        decoded_bytes = gzip.decompress(decoded_bytes)
    
    # 转换为字符串
    dsl_str = decoded_bytes.decode('utf-8')
    
    # 解析为字典
    try:
        return json.loads(dsl_str)
    except json.JSONDecodeError:
        return yaml.safe_load(dsl_str)


def create_request_payload(dsl_file: str, compress: bool = False, 
                          compatibility_check: bool = True) -> Dict:
    """
    创建完整的请求负载
    
    Args:
        dsl_file: DSL 文件路径
        compress: 是否压缩
        compatibility_check: 是否启用兼容性检查
        
    Returns:
        请求负载字典
    """
    # 读取并编码 DSL
    encoded_dsl = encode_dsl(dsl_file, compress)
    
    # 构建请求（使用新的 difyDslBase64 字段）
    payload = {
        "function": "convert",
        "params": {
            "difyDslBase64": encoded_dsl,
            "compressed": compress,
            "compatibilityCheck": compatibility_check
        }
    }
    
    return payload


def main():
    """命令行工具主函数"""
    parser = argparse.ArgumentParser(
        description='DSL 编码/解码辅助工具',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
示例:
  # 编码 DSL 文件
  python encode_helper.py encode input.yaml -o encoded.txt
  
  # 编码并压缩
  python encode_helper.py encode input.yaml -o encoded.txt --compress
  
  # 解码
  python encode_helper.py decode encoded.txt -o decoded.yaml
  
  # 创建完整的请求负载
  python encode_helper.py create-request input.yaml -o request.json --compress
        """
    )
    
    subparsers = parser.add_subparsers(dest='command', help='子命令')
    
    # encode 子命令
    encode_parser = subparsers.add_parser('encode', help='编码 DSL')
    encode_parser.add_argument('input', help='输入文件路径')
    encode_parser.add_argument('-o', '--output', help='输出文件路径（不指定则打印到控制台）')
    encode_parser.add_argument('--compress', action='store_true', help='使用 gzip 压缩')
    
    # decode 子命令
    decode_parser = subparsers.add_parser('decode', help='解码 DSL')
    decode_parser.add_argument('input', help='编码后的文件路径或字符串')
    decode_parser.add_argument('-o', '--output', help='输出文件路径（不指定则打印到控制台）')
    decode_parser.add_argument('--compressed', action='store_true', help='输入经过 gzip 压缩')
    
    # create-request 子命令
    request_parser = subparsers.add_parser('create-request', help='创建请求负载')
    request_parser.add_argument('input', help='DSL 文件路径')
    request_parser.add_argument('-o', '--output', help='输出文件路径（不指定则打印到控制台）')
    request_parser.add_argument('--compress', action='store_true', help='使用 gzip 压缩')
    request_parser.add_argument('--no-compat-check', action='store_true', 
                               help='禁用兼容性检查')
    
    args = parser.parse_args()
    
    if not args.command:
        parser.print_help()
        return
    
    try:
        if args.command == 'encode':
            result = encode_dsl(args.input, args.compress)
            if args.output:
                with open(args.output, 'w', encoding='utf-8') as f:
                    f.write(result)
                print(f"✅ 编码完成: {args.output}")
                print(f"   原始大小: {len(open(args.input, 'rb').read())} bytes")
                print(f"   编码后大小: {len(result)} bytes")
            else:
                print(result)
                
        elif args.command == 'decode':
            # 读取输入
            try:
                with open(args.input, 'r', encoding='utf-8') as f:
                    encoded_str = f.read().strip()
            except FileNotFoundError:
                encoded_str = args.input
            
            result = decode_dsl(encoded_str, args.compressed)
            
            if args.output:
                with open(args.output, 'w', encoding='utf-8') as f:
                    yaml.dump(result, f, allow_unicode=True, 
                            default_flow_style=False, sort_keys=False)
                print(f"✅ 解码完成: {args.output}")
            else:
                print(yaml.dump(result, allow_unicode=True, 
                              default_flow_style=False, sort_keys=False))
                
        elif args.command == 'create-request':
            result = create_request_payload(
                args.input, 
                args.compress, 
                not args.no_compat_check
            )
            
            if args.output:
                with open(args.output, 'w', encoding='utf-8') as f:
                    json.dump(result, f, ensure_ascii=False, indent=2)
                print(f"✅ 请求负载已创建: {args.output}")
                print(f"   编码方式: base64")
                print(f"   压缩: {'是' if args.compress else '否'}")
                print(f"   兼容性检查: {'是' if not args.no_compat_check else '否'}")
            else:
                print(json.dumps(result, ensure_ascii=False, indent=2))
                
    except Exception as e:
        print(f"❌ 错误: {e}")
        import traceback
        traceback.print_exc()
        return 1
    
    return 0


if __name__ == '__main__':
    exit(main())

