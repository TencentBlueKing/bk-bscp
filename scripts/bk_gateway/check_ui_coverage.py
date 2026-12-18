#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""核对 bscp UI（ui/src）调用的接口是否都已注册到蓝鲸网关。

SaaS 部署下 UI 的请求都经网关转发，网关上没有注册的接口会返回 404；私有化部署直连 api-server，
不受影响，所以需要单独核对。脚本从 ui/src 提取接口的方法与路径，与 docs/swagger/bkapigw/swagger.json
对比，输出：

- 网关未注册的接口（区分仍在使用和死代码）
- UI 用到的网关资源，即需要授权给 SaaS app_code 的资源
- UI 用到的文件流资源（SaaS 下文件内容不经网关，这些资源不授权）

提取范围：
- 请求实例（`import http from '.../request'`）的 get/post/put/delete/patch 调用，第一个参数可以是
  字符串、模板字符串、三元表达式、字符串拼接，或同一文件中前面定义的局部常量
- 不经 axios、直接拼 `${BK_BCS_BSCP_API}/api/v1/...` 的地址（如 `<a>` 下载链接、通知中心组件），按 GET 处理
- 注释中的代码不统计；api/ 下导出函数没有被任何地方引用的，标为死代码

用法：
    python3 scripts/bk_gateway/check_ui_coverage.py [--ignore FILE] [--json FILE] [--strict]

--strict：存在仍在使用、且不在 --ignore 名单中的未注册接口时，以非零状态退出，供 CI 使用。
--ignore：每行 `METHOD /api/v1/path  # 原因`，路径参数写成 `{}`。
"""

import argparse
import itertools
import json
import os
import re
import sys

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
REPO_ROOT = os.path.dirname(os.path.dirname(SCRIPT_DIR))
DEFAULT_UI_SRC = os.path.join(REPO_ROOT, "ui", "src")
DEFAULT_SWAGGER = os.path.join(REPO_ROOT, "docs", "swagger", "bkapigw", "swagger.json")

API_PREFIX = "/api/v1/"
HTTP_METHODS = ("get", "post", "put", "delete", "patch")
PARAM = "{}"
# 模板字符串中 ${BK_BCS_BSCP_API} 的占位，展开后替换成 API_PREFIX 之前的部分
API_BASE_MARK = "\x00API_BASE\x00"

# SaaS 下文件内容由浏览器直连存储，这些文件流资源不授权给 SaaS app_code
FILE_STREAM_OPERATION_IDS = {
    "upload_content",
    "download_content",
    "init_multipart_upload",
    "multipart_upload",
    "complete_multipart_upload",
}

ENV_SCOPE_PATTERN = re.compile(r"/projects/\{\w+\}/envs/\{\w+\}")
PROJECT_SCOPE_PATTERN = re.compile(r"/projects/\{\w+\}")
REQUEST_IMPORT_PATTERN = re.compile(r"import\s+(\w+)\s+from\s+['\"][./@]*(?:/)?request(?:/index)?['\"]")
SCRIPT_BLOCK_PATTERN = re.compile(r"(<script\b[^>]*>)(.*?)(</script>)", re.S)
EXPORT_PATTERN = re.compile(r"export\s+(?:const|function|async\s+function)\s+(\w+)")
LOCAL_FUNC_PATTERN = re.compile(r"(?:const|function|async\s+function)\s+(\w+)\s*(?:=\s*(?:async\s*)?\(|\()")
API_BASE_TEMPLATE_PATTERN = re.compile(r"`([^`]*BK_BCS_BSCP_API[^`]*)`")
REGEX_PRECEDERS = set("(,=:[!&|?{};+-*%<>~^")


def blank(text):
    """把文本替换成等长空白，保留换行，使行号不变。"""
    return re.sub(r"[^\n]", " ", text)


def strip_comments(src):
    """去掉 JS/TS 注释（替换成空白），字符串、模板字符串和正则字面量原样保留。"""
    out = []
    i, n = 0, len(src)
    # 模板字符串中 ${...} 的嵌套栈：元素为进入表达式时的花括号深度
    template_stack = []
    brace_depth = 0
    last_significant = ""
    while i < n:
        c = src[i]
        nxt = src[i + 1] if i + 1 < n else ""
        if c == "/" and nxt == "/":
            end = src.find("\n", i)
            end = n if end == -1 else end
            out.append(blank(src[i:end]))
            i = end
            continue
        if c == "/" and nxt == "*":
            end = src.find("*/", i + 2)
            end = n if end == -1 else end + 2
            out.append(blank(src[i:end]))
            i = end
            continue
        if c in "'\"":
            j = skip_string(src, i)
            out.append(src[i:j])
            i = j
            last_significant = c
            continue
        if c == "`" or (c == "}" and template_stack and brace_depth == template_stack[-1]):
            if c == "}":
                template_stack.pop()
            j = i + 1
            while j < n:
                if src[j] == "\\":
                    j += 2
                    continue
                if src[j] == "`":
                    j += 1
                    break
                if src[j] == "$" and j + 1 < n and src[j + 1] == "{":
                    j += 2
                    template_stack.append(brace_depth)
                    break
                j += 1
            out.append(src[i:j])
            i = j
            last_significant = "`"
            continue
        if c == "/" and (last_significant == "" or last_significant in REGEX_PRECEDERS):
            j = skip_regex(src, i)
            if j > i:
                out.append(src[i:j])
                i = j
                last_significant = "/"
                continue
        if c == "{":
            brace_depth += 1
        elif c == "}":
            brace_depth -= 1
        out.append(c)
        if not c.isspace():
            last_significant = c
        i += 1
    return "".join(out)


def skip_string(src, i):
    quote = src[i]
    j = i + 1
    while j < len(src):
        if src[j] == "\\":
            j += 2
            continue
        if src[j] == quote or src[j] == "\n":
            return j + 1
        j += 1
    return j


def skip_regex(src, i):
    """跳过正则字面量，返回结束位置；不像正则时返回 i。"""
    j = i + 1
    in_class = False
    while j < len(src):
        ch = src[j]
        if ch == "\n":
            return i
        if ch == "\\":
            j += 2
            continue
        if ch == "[":
            in_class = True
        elif ch == "]":
            in_class = False
        elif ch == "/" and not in_class:
            j += 1
            while j < len(src) and src[j].isalpha():
                j += 1
            return j
        j += 1
    return i


def skip_template(src, i):
    """从反引号开始跳过整个模板字符串（含嵌套表达式），返回结束位置。"""
    j = i + 1
    while j < len(src):
        ch = src[j]
        if ch == "\\":
            j += 2
            continue
        if ch == "`":
            return j + 1
        if ch == "$" and j + 1 < len(src) and src[j + 1] == "{":
            j = read_expression(src, j + 2, terminators="}")
            j += 1
            continue
        j += 1
    return j


def read_expression(src, i, terminators=",)", stop_at_newline=False):
    """从 i 开始读一个表达式，在顶层遇到终止符时停止，返回终止符的位置。"""
    depth = 0
    j = i
    while j < len(src):
        ch = src[j]
        if ch in "'\"":
            j = skip_string(src, j)
            continue
        if ch == "`":
            j = skip_template(src, j)
            continue
        if depth == 0 and ch in terminators:
            return j
        if depth == 0 and stop_at_newline and ch == "\n" and expression_ends_at_newline(src, i, j):
            return j
        if ch in "([{":
            depth += 1
        elif ch in ")]}":
            if depth == 0:
                return j
            depth -= 1
        j += 1
    return j


def expression_ends_at_newline(src, start, j):
    before = src[start:j].rstrip()
    after = src[j:].lstrip()
    if not before:
        return False
    if before[-1] in "?:+=(,|&":
        return False
    if after[:1] in ("?", ":", "+", ".", "|", "&"):
        return False
    return True


def split_top_level(expr, sep):
    """按顶层分隔符切分表达式。"""
    parts, depth, start, j = [], 0, 0, 0
    while j < len(expr):
        ch = expr[j]
        if ch in "'\"":
            j = skip_string(expr, j)
            continue
        if ch == "`":
            j = skip_template(expr, j)
            continue
        if ch in "([{":
            depth += 1
        elif ch in ")]}":
            depth -= 1
        elif depth == 0 and expr.startswith(sep, j):
            parts.append(expr[start:j])
            start = j + len(sep)
            j = start
            continue
        j += 1
    parts.append(expr[start:])
    return parts


def split_ternary(expr):
    """顶层三元表达式返回 (条件, 真分支, 假分支)，否则返回 None。"""
    depth, j, q = 0, 0, -1
    nested = 0
    while j < len(expr):
        ch = expr[j]
        if ch in "'\"":
            j = skip_string(expr, j)
            continue
        if ch == "`":
            j = skip_template(expr, j)
            continue
        if ch in "([{":
            depth += 1
        elif ch in ")]}":
            depth -= 1
        elif depth == 0 and ch == "?" and expr[j + 1:j + 2] not in ("?", ".") and expr[j - 1:j] != "?":
            if q == -1:
                q = j
            else:
                nested += 1
        elif depth == 0 and ch == ":" and q != -1:
            if nested == 0:
                return expr[:q], expr[q + 1:j], expr[j + 1:]
            nested -= 1
        j += 1
    return None


def strip_parens(expr):
    expr = expr.strip()
    while expr.startswith("(") and read_expression(expr, 1, terminators=")") == len(expr) - 1:
        expr = expr[1:-1].strip()
    return expr


def expand(expr, code, pos, resolve_ident=True, seen=None):
    """把 URL 表达式展开成候选字符串列表，路径参数替换为 {}；无法确定时返回 None。"""
    expr = strip_parens(expr)
    if not expr:
        return None
    ternary = split_ternary(expr)
    if ternary:
        a = expand(ternary[1], code, pos, resolve_ident, seen)
        b = expand(ternary[2], code, pos, resolve_ident, seen)
        if a is None or b is None:
            return None
        return a + b
    plus_parts = split_top_level(expr, "+")
    if len(plus_parts) > 1:
        expanded = [expand(p, code, pos, resolve_ident, seen) for p in plus_parts]
        if any(e is None for e in expanded):
            return None
        return ["".join(combo) for combo in itertools.product(*expanded)]
    if expr[0] in "'\"" and skip_string(expr, 0) == len(expr):
        return [expr[1:-1]]
    if expr[0] == "`" and skip_template(expr, 0) == len(expr):
        return expand_template(expr[1:-1], code, pos)
    if resolve_ident and re.fullmatch(r"[A-Za-z_$][\w$]*", expr):
        seen = seen or set()
        if expr in seen:
            return None
        seen.add(expr)
        definition = find_local_definition(code, expr, pos)
        if definition is None:
            return None
        return expand(definition, code, pos, resolve_ident, seen)
    return None


def expand_template(body, code, pos):
    pieces = [[""]]
    j, start = 0, 0
    while j < len(body):
        if body[j] == "\\":
            j += 2
            continue
        if body[j] == "$" and body[j + 1:j + 2] == "{":
            pieces.append([body[start:j]])
            end = read_expression(body, j + 2, terminators="}")
            inner = body[j + 2:end].strip()
            if "BK_BCS_BSCP_API" in inner:
                pieces.append([API_BASE_MARK])
            else:
                literal = expand(inner, code, pos, resolve_ident=False)
                pieces.append(literal if literal and all(PARAM not in s for s in literal) else [PARAM])
            j = end + 1
            start = j
            continue
        j += 1
    pieces.append([body[start:]])
    return ["".join(combo) for combo in itertools.product(*pieces)]


def find_local_definition(code, name, pos):
    """返回调用位置之前最近一次 `const/let/var name = ...` 的右值。"""
    matches = list(re.finditer(r"\b(?:const|let|var)\s+" + re.escape(name) + r"\s*(?::[^=]+)?=\s*", code[:pos]))
    if not matches:
        return None
    start = matches[-1].end()
    end = read_expression(code, start, terminators=";", stop_at_newline=True)
    return code[start:end]


def normalize_url(raw):
    """返回 ("internal", 路径) / ("external", 原始地址) / ("unknown", 原始地址)。"""
    url = raw.strip()
    if url.startswith(API_BASE_MARK):
        url = url[len(API_BASE_MARK):]
        if not url.startswith(API_PREFIX):
            return "unknown", raw
        url = url[len(API_PREFIX):]
    elif re.match(r"^(https?:)?//", url) or url.startswith(PARAM):
        return "external", raw
    url = re.split(r"[?#]", url, maxsplit=1)[0]
    url = re.sub(r"/+", "/", url).strip("/")
    return "internal", API_PREFIX + url


def to_segments(path):
    segs = []
    for seg in path.strip("/").split("/"):
        segs.append(PARAM if PARAM in seg else seg)
    return segs


def line_of(code, pos):
    return code.count("\n", 0, pos) + 1


def enclosing_function(code, pos):
    name = None
    for m in EXPORT_PATTERN.finditer(code, 0, pos):
        name = ("export", m.group(1))
    if name:
        return name
    for m in LOCAL_FUNC_PATTERN.finditer(code, 0, pos):
        name = ("local", m.group(1))
    return name or ("", "")


def load_source(path):
    with open(path, encoding="utf-8") as f:
        text = f.read()
    if path.endswith(".vue"):
        out, last = [], 0
        for m in SCRIPT_BLOCK_PATTERN.finditer(text):
            out.append(blank(text[last:m.start(2)]))
            out.append(m.group(2))
            last = m.end(2)
        out.append(blank(text[last:]))
        text = "".join(out)
    return strip_comments(text)


def iter_source_files(ui_src):
    for root, dirs, files in os.walk(ui_src):
        dirs[:] = [d for d in dirs if d != "node_modules"]
        for name in sorted(files):
            if name.endswith((".ts", ".tsx", ".js", ".vue")) and not name.endswith(".d.ts"):
                yield os.path.join(root, name)


def extract_calls(rel_path, code):
    """提取一个文件中的接口调用。"""
    calls = []
    clients = set(REQUEST_IMPORT_PATTERN.findall(code))
    if clients:
        pattern = re.compile(r"\b(" + "|".join(map(re.escape, clients)) + r")\s*\.\s*(" + "|".join(HTTP_METHODS) +
                             r")\s*(<)?")
        for m in pattern.finditer(code):
            j = m.end()
            if m.group(3):
                depth = 1
                while j < len(code) and depth:
                    depth += {"<": 1, ">": -1}.get(code[j], 0)
                    j += 1
            while j < len(code) and code[j].isspace():
                j += 1
            if j >= len(code) or code[j] != "(":
                continue
            end = read_expression(code, j + 1)
            expr = code[j + 1:end]
            calls.append(build_call(rel_path, code, m.start(), m.group(2).upper(), expr, "axios"))
    for m in API_BASE_TEMPLATE_PATTERN.finditer(code):
        if "baseURL" in code[max(0, m.start() - 20):m.start()]:
            continue
        calls.append(build_call(rel_path, code, m.start(), "GET", m.group(0), "link"))
    return calls


def build_call(rel_path, code, pos, method, expr, via):
    kind, func = enclosing_function(code, pos)
    candidates = expand(expr, code, pos)
    return {
        "file": rel_path,
        "line": line_of(code, pos),
        "method": method,
        "expr": " ".join(expr.split()),
        "via": via,
        "func": func,
        "func_kind": kind,
        "candidates": candidates,
    }


def load_gateway(swagger_path):
    with open(swagger_path, encoding="utf-8") as f:
        doc = json.load(f)
    resources = []
    for path, item in doc["paths"].items():
        for method, op in item.items():
            if method not in HTTP_METHODS:
                continue
            ext = op.get("x-bk-apigateway-resource", {})
            if "/inner/" in path:
                scope = "inner"
            elif ENV_SCOPE_PATTERN.search(path):
                scope = "env"
            elif PROJECT_SCOPE_PATTERN.search(path):
                scope = "project"
            else:
                scope = "unscoped"
            resources.append({
                "method": method.upper(),
                "path": path,
                "segments": path.strip("/").split("/"),
                "operation_id": op.get("operationId", ""),
                "public": ext.get("isPublic", True),
                "user_verified": ext.get("authConfig", {}).get("userVerifiedRequired", True),
                "scope": scope,
            })
    return resources


def match_route(method, segments, resources):
    """返回最佳匹配的网关资源列表（静态段相同越多越优先），无匹配时返回空列表。"""
    best, best_score = [], -1
    for res in resources:
        if res["method"] != method or len(res["segments"]) != len(segments):
            continue
        score = 0
        for ui_seg, gw_seg in zip(segments, res["segments"]):
            gw_param = gw_seg.startswith("{") and gw_seg.endswith("}")
            if gw_param:
                continue
            if ui_seg != gw_seg:
                score = -1
                break
            score += 1
        if score < 0:
            continue
        if score > best_score:
            best, best_score = [res], score
        elif score == best_score:
            best.append(res)
    return best


def find_references(files_code, name, def_file):
    """统计导出函数在 ui/src 中的引用次数（不含定义本身）。"""
    pattern = re.compile(r"(?<![\w$.])" + re.escape(name) + r"(?![\w$])")
    count = 0
    for rel, code in files_code.items():
        hits = len(pattern.findall(code))
        if rel == def_file:
            hits -= 1
        count += max(hits, 0)
    return count


def load_ignore(path):
    ignored = {}
    if not path:
        return ignored
    with open(path, encoding="utf-8") as f:
        for line in f:
            body, _, reason = line.partition("#")
            body = body.strip()
            if not body:
                continue
            method, route = body.split(None, 1)
            ignored[(method.upper(), route.strip())] = reason.strip()
    return ignored


def analyze(ui_src, swagger_path):
    files_code = {}
    for path in iter_source_files(ui_src):
        files_code[os.path.relpath(path, ui_src)] = load_source(path)
    resources = load_gateway(swagger_path)

    calls = []
    for rel, code in files_code.items():
        calls.extend(extract_calls(rel, code))

    ref_cache = {}
    for call in calls:
        call["dead"] = False
        if call["func_kind"] == "export" and call["file"].startswith("api" + os.sep):
            key = (call["file"], call["func"])
            if key not in ref_cache:
                ref_cache[key] = find_references(files_code, call["func"], call["file"])
            call["dead"] = ref_cache[key] == 0
        call["routes"] = []
        if call["candidates"] is None:
            continue
        for raw in call["candidates"]:
            kind, path = normalize_url(raw)
            route = {"raw": raw, "kind": kind, "path": path, "matches": []}
            if kind == "internal":
                route["matches"] = match_route(call["method"], to_segments(path), resources)
            call["routes"].append(route)
    return calls, resources


def route_key(method, path):
    return method, "/" + "/".join(to_segments(path))


def summarize(calls, ignored):
    result = {
        "unresolved": [],
        "external": [],
        "missing_live": [],
        "missing_ignored": [],
        "missing_dead": [],
        "ambiguous": [],
        "matched": {},
    }
    for call in calls:
        where = "%s:%d %s" % (call["file"], call["line"], call["func"])
        if call["candidates"] is None:
            result["unresolved"].append({"where": where, "method": call["method"], "expr": call["expr"],
                                         "dead": call["dead"]})
            continue
        for route in call["routes"]:
            if route["kind"] != "internal":
                result["external"].append({"where": where, "method": call["method"], "url": route["path"]})
                continue
            key = route_key(call["method"], route["path"])
            item = {"where": where, "method": call["method"], "path": key[1], "via": call["via"],
                    "dead": call["dead"]}
            if not route["matches"]:
                if call["dead"]:
                    result["missing_dead"].append(item)
                elif key in ignored:
                    item["reason"] = ignored[key]
                    result["missing_ignored"].append(item)
                else:
                    result["missing_live"].append(item)
                continue
            if len(route["matches"]) > 1:
                result["ambiguous"].append(dict(item, candidates=[r["operation_id"] for r in route["matches"]]))
            for res in route["matches"]:
                entry = result["matched"].setdefault(res["operation_id"], {
                    "operation_id": res["operation_id"],
                    "method": res["method"],
                    "path": res["path"],
                    "public": res["public"],
                    "scope": res["scope"],
                    "user_verified": res["user_verified"],
                    "live_callers": [],
                    "dead_callers": [],
                })
                entry["dead_callers" if call["dead"] else "live_callers"].append(where)
    return result


def dedupe(items, keys):
    seen, out = {}, []
    for item in items:
        k = tuple(item[x] for x in keys)
        if k in seen:
            seen[k]["where"] += "; " + item["where"]
            continue
        item = dict(item)
        seen[k] = item
        out.append(item)
    return out


def print_report(result, total_calls):
    matched = result["matched"].values()
    live = [m for m in matched if m["live_callers"]]
    dead_only = [m for m in matched if not m["live_callers"]]
    stream = sorted(m["operation_id"] for m in live if m["operation_id"] in FILE_STREAM_OPERATION_IDS)
    inner = sorted(m["operation_id"] for m in live if m["scope"] == "inner")
    grant = [m for m in live if m["operation_id"] not in FILE_STREAM_OPERATION_IDS and m["scope"] != "inner"]

    missing_live = dedupe(result["missing_live"], ("method", "path"))
    missing_dead = dedupe(result["missing_dead"], ("method", "path"))
    missing_ignored = dedupe(result["missing_ignored"], ("method", "path"))

    print("== 统计")
    print("调用点 %d 个；匹配到网关资源 %d 个（仍在使用 %d 个，只被死代码调用 %d 个）" % (
        total_calls, len(live) + len(dead_only), len(live), len(dead_only)))
    print("网关未注册：仍在使用 %d 个，已忽略 %d 个，死代码 %d 个；无法解析的地址 %d 处；外部地址 %d 处" % (
        len(missing_live), len(missing_ignored), len(missing_dead), len(result["unresolved"]),
        len(result["external"])))

    def section(title, items, fmt):
        print("\n== %s（%d）" % (title, len(items)))
        for item in items:
            print("  " + fmt(item))

    section("网关未注册、仍在使用", missing_live, lambda x: "%-6s %s    <- %s" % (x["method"], x["path"], x["where"]))
    section("网关未注册、已忽略", missing_ignored,
            lambda x: "%-6s %s    # %s    <- %s" % (x["method"], x["path"], x["reason"], x["where"]))
    section("网关未注册、死代码", missing_dead, lambda x: "%-6s %s    <- %s" % (x["method"], x["path"], x["where"]))
    section("无法解析的地址", result["unresolved"],
            lambda x: "%-6s %s    <- %s%s" % (x["method"], x["expr"], x["where"], "（死代码）" if x["dead"] else ""))
    section("外部地址（不经 SaaS 和网关）", dedupe(result["external"], ("method", "url")),
            lambda x: "%-6s %s    <- %s" % (x["method"], x["url"], x["where"]))
    section("匹配到多个资源", result["ambiguous"],
            lambda x: "%-6s %s -> %s    <- %s" % (x["method"], x["path"], ", ".join(x["candidates"]), x["where"]))
    section("UI 调用的 inner 资源（不应出现）", inner, str)
    section("UI 调用的文件流资源（SaaS 不授权，需改为存储直连）", stream, str)
    section("只被死代码调用的资源（不授权）", sorted(m["operation_id"] for m in dead_only), str)

    print("\n== 授权给 SaaS app_code 的资源（%d）" % len(grant))
    order = {"env": 0, "project": 1, "unscoped": 2}
    for m in sorted(grant, key=lambda x: (not x["public"], order.get(x["scope"], 9), x["operation_id"])):
        print("  %-48s %-8s %-6s %-6s %s" % (m["operation_id"], "public" if m["public"] else "private",
                                              m["scope"], m["method"], m["path"]))
    return missing_live


def main():
    parser = argparse.ArgumentParser(description="核对 ui/src 调用的接口是否都已注册到蓝鲸网关")
    parser.add_argument("--ui-src", default=DEFAULT_UI_SRC)
    parser.add_argument("--swagger", default=DEFAULT_SWAGGER)
    parser.add_argument("--ignore", help="忽略名单，每行 `METHOD /api/v1/path  # 原因`")
    parser.add_argument("--json", help="把完整结果写入 JSON 文件")
    parser.add_argument("--strict", action="store_true", help="存在仍在使用的未注册接口时以非零状态退出")
    args = parser.parse_args()

    calls, _ = analyze(args.ui_src, args.swagger)
    result = summarize(calls, load_ignore(args.ignore))
    missing_live = print_report(result, len(calls))
    if args.json:
        result["matched"] = sorted(result["matched"].values(), key=lambda x: x["operation_id"])
        with open(args.json, "w", encoding="utf-8") as f:
            json.dump(result, f, ensure_ascii=False, indent=2)
    if args.strict and (missing_live or result["unresolved"]):
        sys.exit(1)


if __name__ == "__main__":
    main()
