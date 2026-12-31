# BSCP UI 的 S-Mart 构建与部署

## 蓝盾流水线

在同一个 Linux Job 中执行以下步骤。构建机需要 Make、Bash、Node.js（见仓库根目录 `.nvmrc`）和 npm，S-Mart 插件的 Go 构建环境需要支持 Go 1.25 并能获取 Go 依赖。

1. 用 Checkout 将 BSCP 仓库拉到工作目录下的 `bk-bscp`。
2. 在 Shell 步骤执行下方命令。已有本次提交的完整 `ui/dist` 时，可加 `SKIP_FRONTEND_BUILD=true` 复用。

   ```bash
   cd bk-bscp
   make prepare_smart_ui
   ```

3. 添加「蓝鲸 S-Mart 源码包构建工具」，源码路径填 `bk-bscp/build/bscp-ui-smart`，输出地址填 `./s-mart.tar`。如果 Checkout 直接放在工作目录根部，省略上面的 `cd` 和源码路径开头的 `bk-bscp/`。
4. 用制品归档步骤保存 `./s-mart.tar`。上传开发者中心时使用插件输出的安装包，请勿直接压缩源码目录上传。

`make prepare_smart_ui` 构建新 UI，将静态资源、Go 源码和 [app_desc.yaml](../../app_desc.yaml) 放入插件的源码目录。插件按描述文件编译 `./cmd/saas-ui`，Web 进程启动命令为 `./bin/saas-ui`，监听端口为 `5000`。

## 导入和升级

- 首次试装在开发者中心选择「云原生应用 → S-Mart 应用」，上传安装包并选择目标租户模式。默认应用 ID 为 `bscp-ui-smart`，如已占用，请在构建前修改 `bkAppCode`。
- 在部署环境配置 `BK_APIGW_URL`，包含网关名和 stage，例如 `https://<网关域名>/api/bk-bscp/prod`。核对平台注入的 `BKPAAS_APP_ID`、`BKPAAS_APP_SECRET` 和 `BKPAAS_LOGIN_URL`。如需覆盖登录地址，设置 `BK_LOGIN_URL`。按实际应用 ID 申请 BSCP 网关权限。
- 先在预发布验证 `/healthz`、登录回跳、空间列表和文件上传下载。升级时保持 `bkAppCode` 不变，递增 `appVersion` 后重新构建并上传。
