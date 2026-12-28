#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import copy
import json
import os
import re
import sys


# 与蓝鲸网关 apigateway/apis/web/resource/constants.py 的 PATH_PATTERN 保持一致。
# 网关对前端路径和 backend_config.path 都用该正则校验，冒号等字符会导致导入报
# “校验失败: backend_config.path: 输入值不匹配要求的模式”。
GATEWAY_PATH_PATTERN = re.compile(r"^/[\w{}/.-]*$")

# protoc-gen-openapiv2 为 additional_bindings 生成的 operationId 是 “主绑定名 + 序号”，
# 序号随绑定顺序变化，且看不出路由差异。网关资源名、MCP 工具名都取自 operationId，
# 因此按路径特征改成稳定的名字，主绑定的名字保持不变。
GENERATED_SUFFIX_PATTERN = re.compile(r"^(.+?)(\d+)$")
ENV_SCOPE_PATTERN = re.compile(r"/projects/\{\w+\}/envs/\{\w+\}")
PROJECT_SCOPE_PATTERN = re.compile(r"/projects/\{\w+\}")
INNER_TOKEN = "Inner"
ENV_TOKEN = "Env"
PROJECT_TOKEN = "Project"

# 蓝鲸网关要求 “MCP Server 名称 + 工具名称” 不超过 64 字符。MCP Server 名称形如
# bk-bscp-prod-file-config（24 字符），工具名取自 operationId，因此 operationId 不能超过 40 字符。
# /inner/ 接口仅供内部系统以应用身份调用，不注册为 MCP 工具，不受此限制。
MAX_OPERATION_ID_LENGTH = 40
# 改名后仍超长时，按顺序缩写 rpc 部分，直到满足长度要求。
# 已注册资源的名字依赖这里的顺序，只能在末尾追加。
RPC_ABBREVIATIONS = (
    ("Revisions", "Revs"),
    ("Revision", "Rev"),
    ("Template", "Tmpl"),
    ("References", "Refs"),
    ("Variables", "Vars"),
    ("Variable", "Var"),
    ("Permissions", "Perms"),
    ("Released", "Rel"),
    ("Unnamed", "Unnm"),
    ("Bound", "Bnd"),
    ("Multi", "Mul"),
)
# 网关上早已存在的超长资源名，未注册为 MCP 工具，改名会丢失调用方的授权，因此保留原名。
LENGTH_EXEMPT_OPERATION_IDS = {"Config_ImportOtherFormatTemplateVariables"}

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
# 不带项目/环境维度的非 inner 资源只允许名单内的资源。
UNSCOPED_ALLOWLIST_FILE = os.path.join(SCRIPT_DIR, "unscoped_resources.txt")
# 名单内的资源不公开：网关文档不展示、第三方应用不能申请，只由网关管理员授权给指定应用（如 bscp UI SaaS）。
PRIVATE_RESOURCES_FILE = os.path.join(SCRIPT_DIR, "private_resources.txt")
# 名单内 rpc 的其他绑定（项目、环境、inner）暂不注册，需要时从名单中移除。
DEFERRED_RPCS_FILE = os.path.join(SCRIPT_DIR, "deferred_binding_rpcs.txt")

DEFAULT_EXTENSIONS = {
    "isPublic": True,
    "allowApplyPermission": True,
    "authConfig": {
        "appVerifiedRequired": True,
        "userVerifiedRequired": True,
        "resourcePermissionRequired": True
    }
}


def build_inner_extensions(method, path):
    """为 /inner/ 接口动态构建蓝鲸网关扩展配置，通过 backend.path 将网关路径映射到实际后端路径。"""
    backend_path = path.replace("/inner/", "/", 1)
    return {
        "isPublic": False,
        "allowApplyPermission": True,
        "backend": {
            "type": "HTTP",
            "method": method,
            "path": backend_path,
            "matchSubpath": False,
            "timeout": 0,
            "upstreams": {},
            "transformHeaders": {}
        },
        "authConfig": {
            "appVerifiedRequired": True,
            "userVerifiedRequired": False,
            "resourcePermissionRequired": True
        }
    }


def iter_operations(paths):
    for path, path_item in paths.items():
        for method, method_config in path_item.items():
            if isinstance(method_config, dict):
                yield path, method, method_config


def build_binding_operation_id(base_id, path):
    """按路径特征生成 additional_bindings 的 operationId，如 Config_Inner_Env_Publish。"""
    service, _, rpc = base_id.partition("_")
    is_inner = "/inner/" in path
    scopes = [INNER_TOKEN] if is_inner else []
    if ENV_SCOPE_PATTERN.search(path):
        scopes.append(ENV_TOKEN)
    elif PROJECT_SCOPE_PATTERN.search(path):
        scopes.append(PROJECT_TOKEN)

    operation_id = "_".join([service, *scopes, rpc])
    if is_inner:
        return operation_id
    for word, abbreviation in RPC_ABBREVIATIONS:
        if len(operation_id) <= MAX_OPERATION_ID_LENGTH:
            break
        rpc = rpc.replace(word, abbreviation)
        operation_id = "_".join([service, *scopes, rpc])
    return operation_id


def normalize_operation_ids(paths):
    """把带序号的 operationId 改为稳定名字，返回改名数量，以及附加绑定到主绑定 operationId 的映射。"""
    operation_ids = {config.get("operationId") for _, _, config in iter_operations(paths)}
    renamed = 0
    primary_of = {}
    for path, method, config in iter_operations(paths):
        match = GENERATED_SUFFIX_PATTERN.match(config.get("operationId") or "")
        if not match or match.group(1) not in operation_ids:
            continue
        primary_of[(path, method)] = match.group(1)
        config["operationId"] = build_binding_operation_id(match.group(1), path)
        renamed += 1
    return renamed, primary_of


def load_name_list(file_path):
    with open(file_path, encoding="utf-8") as f:
        return {line.strip() for line in f if line.strip() and not line.startswith("#")}


def is_unscoped(path):
    return "/inner/" not in path and not PROJECT_SCOPE_PATTERN.search(path)


def filter_operations(paths, primary_of, unscoped_allowlist, deferred_rpcs):
    """去掉不在存量名单内的无维度接口和暂缓注册的绑定，返回两类被去掉的接口。"""
    unlisted, deferred = [], []
    for path in list(paths):
        path_item = paths[path]
        for method, config in list(path_item.items()):
            if not isinstance(config, dict):
                continue
            route = f"{method.upper()} {path} ({config.get('operationId')})"
            if primary_of.get((path, method)) in deferred_rpcs:
                deferred.append(route)
            elif is_unscoped(path) and config.get("operationId") not in unscoped_allowlist:
                unlisted.append(route)
            else:
                continue
            del path_item[method]
        if not any(isinstance(config, dict) for config in path_item.values()):
            del paths[path]
    return unlisted, deferred


def inject_extensions(paths, private_ids):
    """为未显式配置的接口注入网关扩展，名单内的非 inner 资源设为不公开。返回 inner、默认、不公开三类数量。"""
    inner_count = default_count = private_count = 0
    for path, method, config in iter_operations(paths):
        if "/inner/" in path:
            config["x-bk-apigateway-resource"] = build_inner_extensions(method, path)
            inner_count += 1
            continue
        default_count += 1
        if "x-bk-apigateway-resource" in config:
            continue
        extensions = copy.deepcopy(DEFAULT_EXTENSIONS)
        # IAM V4 资源回调只允许平台应用主动授权，无登录用户，禁止自助申请。
        if config.get("operationId") == "Auth_PullResource":
            extensions["isPublic"] = False
            extensions["allowApplyPermission"] = False
            extensions["authConfig"]["userVerifiedRequired"] = False
            private_count += 1
        elif config.get("operationId") in private_ids:
            extensions["isPublic"] = False
            private_count += 1
        config["x-bk-apigateway-resource"] = extensions
    return inner_count, default_count, private_count


def collect_operation_id_errors(paths):
    """校验 operationId 不重复，且非 inner 接口不超长。"""
    owners = {}
    for path, method, config in iter_operations(paths):
        owners.setdefault(config.get("operationId"), []).append(f"{method.upper()} {path}")
    errors = [f"operationId 重复: {op_id} <- {', '.join(routes)}"
              for op_id, routes in owners.items() if len(routes) > 1]
    errors += [f"operationId 超过 {MAX_OPERATION_ID_LENGTH} 字符: {op_id}（{len(op_id)}）<- {', '.join(routes)}"
               for op_id, routes in owners.items()
               if op_id and len(op_id) > MAX_OPERATION_ID_LENGTH and op_id not in LENGTH_EXEMPT_OPERATION_IDS
               and any("/inner/" not in r for r in routes)]
    return errors


def is_path_param(segment):
    return segment.startswith("{") and segment.endswith("}")


def routes_overlap(path_a, path_b):
    """同一请求能否同时匹配两条路径：段数相同，每段要么相同，要么至少一边是参数，且存在静态段对参数段。"""
    segments_a, segments_b = path_a.strip("/").split("/"), path_b.strip("/").split("/")
    if len(segments_a) != len(segments_b):
        return False
    mixed = False
    for a, b in zip(segments_a, segments_b):
        if is_path_param(a) and is_path_param(b):
            continue
        if is_path_param(a) or is_path_param(b):
            mixed = True
        elif a != b:
            return False
    return mixed


def collect_route_conflict_errors(paths):
    """网关（APISIX radixtree）对都带参数的路径按路径长度而不是静态段优先匹配，并会把能同时匹配的两条路径判为重复资源。"""
    routes = [(method.upper(), path, config.get("operationId")) for path, method, config in iter_operations(paths)]
    errors = []
    for i, (method_a, path_a, op_a) in enumerate(routes):
        for method_b, path_b, op_b in routes[i + 1:]:
            if method_a == method_b and routes_overlap(path_a, path_b):
                errors.append(f"{method_a} {path_a} ({op_a}) 与 {path_b} ({op_b})")
    return errors


def collect_tag_errors(paths):
    """网关不允许只有大小写不同的标签。"""
    variants = {}
    for _, _, config in iter_operations(paths):
        for tag in config.get("tags") or []:
            variants.setdefault(tag.lower(), set()).add(tag)
    return [f"标签只有大小写不同: {', '.join(sorted(tags))}" for tags in variants.values() if len(tags) > 1]


def collect_path_errors(paths):
    """校验注入结果中的路径能否被蓝鲸网关接受。未显式配置 backend 时，网关以前端路径作为后端路径。"""
    errors = []
    for path, path_item in paths.items():
        if not GATEWAY_PATH_PATTERN.match(path):
            errors.append(f"前端请求路径不合法: {path}")
        for method, method_config in path_item.items():
            if not isinstance(method_config, dict):
                continue
            extensions = method_config.get("x-bk-apigateway-resource") or {}
            backend_path = (extensions.get("backend") or {}).get("path") or path
            if not GATEWAY_PATH_PATTERN.match(backend_path):
                errors.append(f"后端请求路径不合法: {method.upper()} {path} -> {backend_path}")
    return errors


def inject_bk_gateway_config(file_path):
    try:
        with open(file_path, 'r', encoding='utf-8') as f:
            swagger_data = json.load(f)
    except Exception as e:
        print(f"读取或解析文件失败 [{file_path}]: {e}")
        return False

    paths = swagger_data.get("paths", {})
    renamed_count, primary_of = normalize_operation_ids(paths)
    unscoped_allowlist = load_name_list(UNSCOPED_ALLOWLIST_FILE)
    unlisted, deferred = filter_operations(paths, primary_of, unscoped_allowlist, load_name_list(DEFERRED_RPCS_FILE))
    if unlisted:
        print(f"跳过 {len(unlisted)} 个不带项目/环境维度、且不在 {os.path.basename(UNSCOPED_ALLOWLIST_FILE)} 中的接口:")
        for route in unlisted:
            print(f"  - {route}")
    stale = sorted(unscoped_allowlist - {config.get("operationId") for _, _, config in iter_operations(paths)})
    if stale:
        print(f"提示: {os.path.basename(UNSCOPED_ALLOWLIST_FILE)} 中有 {len(stale)} 个名字已不在生成结果中，"
              f"确认网关资源已下线后请从名单中删除: {', '.join(stale)}")

    private_ids = load_name_list(PRIVATE_RESOURCES_FILE)
    stale = sorted(private_ids - {config.get("operationId") for _, _, config in iter_operations(paths)})
    if stale:
        print(f"提示: {os.path.basename(PRIVATE_RESOURCES_FILE)} 中有 {len(stale)} 个名字不在生成结果中: "
              f"{', '.join(stale)}")
    inner_count, default_count, private_count = inject_extensions(paths, private_ids)

    inject_count = inner_count + default_count
    if inject_count == 0:
        print(f"未在 {file_path} 中检测到接口，跳过注入。")
        return True

    errors = collect_path_errors(paths)
    if errors:
        print(f"校验失败, {file_path} 中存在 {len(errors)} 个网关不接受的路径, 已跳过写入:")
        for error in errors:
            print(f"  - {error}")
        print("请修改 proto 中 google.api.http 的路径（如 gRPC 自定义动词的冒号）后重新生成。")
        return False

    errors = collect_operation_id_errors(paths)
    if errors:
        print(f"校验失败, {file_path} 中存在 {len(errors)} 个不合规的 operationId, 已跳过写入:")
        for error in errors:
            print(f"  - {error}")
        print("同一 rpc 的多个绑定需在 inner、项目、环境维度上可区分，请调整 proto 中的绑定路径；"
              "超长时请缩短 rpc 名或在 RPC_ABBREVIATIONS 中补充缩写。")
        return False

    errors = collect_route_conflict_errors(paths)
    if errors:
        print(f"校验失败, {file_path} 中存在 {len(errors)} 组网关会判为重复的路径, 已跳过写入:")
        for error in errors:
            print(f"  - {error}")
        print("请修改 proto 中的绑定路径，让静态段不与另一条路径的参数段落在同一位置（如 config_items/compare_conflicts "
              "与 config_items/{id} 冲突，改为 config_item_conflicts）。")
        return False

    errors = collect_tag_errors(paths)
    if errors:
        print(f"校验失败, {file_path} 中存在 {len(errors)} 组网关不接受的标签, 已跳过写入:")
        for error in errors:
            print(f"  - {error}")
        print("请统一 proto 中 openapiv2_operation 的 tags 或 swag 注解的 @Tags。")
        return False

    try:
        with open(file_path, 'w', encoding='utf-8') as f:
            json.dump(swagger_data, f, indent=2, ensure_ascii=False)
        print(f"成功, 已为 {file_path} 注入蓝鲸网关配置: inner={inner_count}, default={default_count}"
              f"（其中不公开={private_count}）, operationId 改名={renamed_count}, 暂缓注册的绑定={len(deferred)}。")
    except Exception as e:
        print(f"写入文件失败 [{file_path}]: {e}")
        return False
    return True


if __name__ == "__main__":
    # 支持从命令行传入多个文件路径
    if len(sys.argv) < 2:
        print("使用方法: python3 inject_bk_gateway.py <file1.json> <file2.json> ...")
        sys.exit(1)

    if not all([inject_bk_gateway_config(target_file) for target_file in sys.argv[1:]]):
        sys.exit(1)