#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
验证i18n翻译配置文件
检查三个语言的YAML文件是否格式正确、翻译数量是否一致
"""

import yaml
import sys
from pathlib import Path

def load_yaml(filepath):
    """加载YAML文件"""
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            return yaml.safe_load(f)
    except Exception as e:
        print(f"❌ 加载失败 {filepath}: {e}")
        return None

def verify_translations():
    """验证所有翻译文件"""
    
    locales_dir = Path(__file__).parent / "locales"
    
    languages = {
        "zh_cn": "简体中文",
        "zh_tw": "繁体中文", 
        "ja_jp": "日本語"
    }
    
    all_data = {}
    all_keys = set()
    
    print("=" * 60)
    print("🔍 i18n 翻译验证工具")
    print("=" * 60)
    print()
    
    # 加载所有文件
    for lang_code, lang_name in languages.items():
        filepath = locales_dir / f"{lang_code}.yaml"
        data = load_yaml(filepath)
        
        if data is None:
            sys.exit(1)
            
        all_data[lang_code] = data
        
        text_count = len(data.get("text", {}))
        regex_count = len(data.get("regex", {}))
        
        print(f"✅ {lang_name} ({lang_code}.yaml)")
        print(f"   - text条目: {text_count}")
        print(f"   - regex条目: {regex_count}")
        print()
        
        # 收集所有key
        all_keys.update(data.get("text", {}).keys())
    
    # 检查翻译一致性
    print("-" * 60)
    print("🔎 检查翻译一致性")
    print("-" * 60)
    print()
    
    missing_found = False
    
    for key in sorted(all_keys):
        missing_in = []
        
        for lang_code, lang_name in languages.items():
            if key not in all_data[lang_code].get("text", {}):
                missing_in.append(f"{lang_name}({lang_code})")
        
        if missing_in:
            missing_found = True
            print(f"⚠️  '{key}' 缺失于: {', '.join(missing_in)}")
    
    if not missing_found:
        print("✅ 所有语言的翻译key完全一致")
    
    print()
    print("-" * 60)
    print("📊 统计汇总")
    print("-" * 60)
    print()
    print(f"总翻译条目数: {len(all_keys)}")
    print(f"支持语言数: {len(languages)}")
    print(f"翻译总量: {len(all_keys)} × {len(languages)} = {len(all_keys) * len(languages)}")
    print()
    
    # 显示部分示例
    print("-" * 60)
    print("💡 翻译示例（前5条）")
    print("-" * 60)
    print()
    
    sample_keys = sorted(list(all_keys))[:5]
    for key in sample_keys:
        print(f"原文: {key}")
        for lang_code, lang_name in languages.items():
            translation = all_data[lang_code].get("text", {}).get(key, "❌ 未翻译")
            print(f"  └─ {lang_name}: {translation}")
        print()
    
    print("=" * 60)
    print("✅ 验证完成！")
    print("=" * 60)
    
    return not missing_found

if __name__ == "__main__":
    success = verify_translations()
    sys.exit(0 if success else 1)

