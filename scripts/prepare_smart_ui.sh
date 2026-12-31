#!/usr/bin/env bash
# 从仓库根目录执行。蓝盾插件读取生成的目录并构建 S-Mart 安装包。
set -euo pipefail

for file in ui/dist/{index.html,config.json,403.html,login_success.html}; do
    if [[ ! -s "$file" ]]; then
        echo "缺少前端产物 $file，请先执行 make build_frontend" >&2
        exit 1
    fi
done
if ! compgen -G 'ui/dist/static/js/*.js' > /dev/null; then
    echo "缺少前端 JS 产物，请先执行 make build_frontend" >&2
    exit 1
fi

out=build/bscp-ui-smart
mkdir -p build
src=$(mktemp -d build/.bscp-ui-smart.XXXXXXXX)
trap 'rm -rf -- "$src"' EXIT
mkdir -p "$src"/{cmd/saas-ui/service,pkg,ui,ui_old/dist}

# 保留 go.mod 中 replace 指向的本地模块描述。测试依赖后端 pkg/rest，不参与打包。
cp app_desc.yaml embed.go go.mod go.sum "$src/"
cp pkg/go.mod pkg/go.sum "$src/pkg/"
for file in cmd/saas-ui/*.go cmd/saas-ui/service/*.go; do
    [[ "$file" == *_test.go ]] || cp "$file" "$src/$file"
done
cp -R ui/dist "$src/ui/"
# SaaS 只使用新 UI，给 embed.go 的另一个 go:embed 匹配一个占位文件。
: > "$src/ui_old/dist/index.html"

# mktemp 默认只允许创建者访问，后续插件可能使用不同的构建用户。
chmod 755 "$src"
# 整体替换，避免流水线复用工作区时带入旧版本的静态文件。
rm -rf -- "$out"
mv "$src" "$out"
echo "S-Mart 源码目录已生成 $out"
