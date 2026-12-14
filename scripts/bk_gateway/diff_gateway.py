#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""对比代码生成的 swagger.json 与蓝鲸网关导出的资源 yaml，列出两边不一致的资源。

用法: python3 diff_gateway.py <swagger.json> <网关导出的资源 yaml>
存在差异时退出码为 1。
"""

import json
import sys

import yaml

AUTH_KEYS = ("appVerifiedRequired", "userVerifiedRequired", "resourcePermissionRequired")


def load_resources(paths):
    resources = {}
    for path, path_item in paths.items():
        for method, config in path_item.items():
            if not isinstance(config, dict):
                continue
            extensions = config.get("x-bk-apigateway-resource") or {}
            backend_path = (extensions.get("backend") or {}).get("path") or path
            auth = extensions.get("authConfig") or {}
            resources[config.get("operationId")] = {
                "route": f"{method.upper()} {path}",
                "backend": backend_path,
                "isPublic": extensions.get("isPublic", True),
                "auth": {key: auth.get(key) for key in AUTH_KEYS},
            }
    return resources


def diff_resources(local, gateway):
    """返回 (仅在代码中, 仅在网关上, 字段不一致) 三类差异。"""
    only_local = sorted(set(local) - set(gateway))
    only_gateway = sorted(set(gateway) - set(local))
    changed = []
    for name in sorted(set(local) & set(gateway)):
        for field in ("route", "backend", "isPublic"):
            if local[name][field] != gateway[name][field]:
                changed.append((name, field, gateway[name][field], local[name][field]))
        for key in AUTH_KEYS:
            if local[name]["auth"][key] != gateway[name]["auth"][key]:
                changed.append((name, key, gateway[name]["auth"][key], local[name]["auth"][key]))
    return only_local, only_gateway, changed


def main(swagger_file, gateway_file):
    with open(swagger_file, encoding="utf-8") as f:
        local = load_resources(json.load(f).get("paths", {}))
    with open(gateway_file, encoding="utf-8") as f:
        gateway = load_resources(yaml.safe_load(f).get("paths", {}))

    only_local, only_gateway, changed = diff_resources(local, gateway)
    print(f"代码 {len(local)} 个资源，网关 {len(gateway)} 个资源。")
    print(f"\n仅在代码中（导入 swagger.json 后新增）: {len(only_local)}")
    for name in only_local:
        print(f"  + {name}  {local[name]['route']}")
    print(f"\n仅在网关上（需在网关上手动删除）: {len(only_gateway)}")
    for name in only_gateway:
        print(f"  - {name}  {gateway[name]['route']}")
    print(f"\n配置不一致（网关 -> 代码，导入后以代码为准）: {len(changed)}")
    for name, field, gateway_value, local_value in changed:
        print(f"  ~ {name} {field}: {gateway_value} -> {local_value}")
    moved = [name for name, field, _, _ in changed if field == "route"]
    if moved:
        print(f"\n其中 {len(moved)} 个资源的请求路径有变化（包括只有路径参数名不同）。导入按路径匹配资源，"
              f"会报资源名称重复，需先在网关上把这些资源的请求路径和后端路径改成代码中的写法: {', '.join(moved)}")
    return not (only_local or only_gateway or changed)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        print(__doc__)
        sys.exit(2)
    sys.exit(0 if main(sys.argv[1], sys.argv[2]) else 1)
