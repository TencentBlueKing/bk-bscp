> 此文档自动化生成，请勿修改

## 基本信息

开发注意：
- 记录返回的 `x-request-id` header,可排查用
- 返回格式默认为 `application/json`

## 接口列表

### config

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback | [Config_ApprovalCallback](#config-approval-callback) | itsm v4 回调接口 |
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve | [Config_Approve](#config-approve) | 审批同步，其中v2版本中itsm也是复用这个接口进行回调 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_delete | [Config_BatchDeleteKv](#config-batch-delete-kv) | 批量删除键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/config_items | [Config_BatchUpsertConfigItems](#config-batch-upsert-config-items) | 批量创建或更新文件配置项 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/kvs | [Config_BatchUpsertKvs](#config-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/bind_process_instance | [Config_BindProcessInstance](#config-bind-process-instance) | 绑定配置模板与进程实例 |
| GET | /api/v1/config/biz_id/{bizId}/topo | [Config_BizTopo](#config-biz-topo) | 根据业务查询拓扑 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/check | [Config_CheckConfig](#config-check-config) | 配置检查 |
| GET | /api/v1/config/biz_id/{bizId}/credential/{credentialName}/check | [Config_CheckCredentialName](#config-check-credential-name) | 检测客户端密钥名称 |
| GET | /api/v1/config/biz_id/{bizId}/sync/sync_status | [Config_CmdbGseStatus](#config-cmdb-gse-status) | 获取同步的状态 |
| GET | /api/v1/config/biz_id/{bizId}/config_template/variable | [Config_ConfigTemplateVariable](#config-config-template-variable) | 配置模板变量 |
| POST | /api/v1/config/biz_id/{bizId}/config_template | [Config_CreateConfigTemplate](#config-create-config-template) | 创建配置模板 |
| POST | /api/v1/config/biz_id/{bizId}/credentials | [Config_CreateCredentials](#config-create-credentials) | 创建客户端密钥 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs | [Config_CreateEnvironment](#config-create-environment) | 创建环境 |
| POST | /api/v1/config/biz/{bizId}/hooks | [Config_CreateHook](#config-create-hook) | 创建脚本 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs | [Config_CreateKv](#config-create-kv) | 创建键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects | [Config_CreateProject](#config-create-project) | 创建项目 |
| POST | /api/v1/config/create/release/release/app_id/{appId}/biz_id/{bizId} | [Config_CreateRelease](#config-create-release) | 生成版本 |
| DELETE | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_DeleteConfigTemplate](#config-delete-config-template) | 删除配置模板 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_DeleteEnvironment](#config-delete-environment) | 删除环境 |
| DELETE | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_DeleteHook](#config-delete-hook) | 删除脚本 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{id} | [Config_DeleteKv](#config-delete-kv) | 删除键值配置项 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_DeleteProject](#config-delete-project) | 删除项目 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approval_callback | [Config_Env_ApprovalCallback](#config-env-approval-callback) | itsm v4 回调接口 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approve | [Config_Env_Approve](#config-env-approve) | 审批同步，其中v2版本中itsm也是复用这个接口进行回调 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_delete | [Config_Env_BatchDeleteKv](#config-env-batch-delete-kv) | 批量删除键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items | [Config_Env_BatchUpsertConfigItems](#config-env-batch-upsert-config-items) | 批量创建或更新文件配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs | [Config_Env_BatchUpsertKvs](#config-env-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs | [Config_Env_CreateKv](#config-env-create-kv) | 创建键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases | [Config_Env_CreateRelease](#config-env-create-release) | 生成版本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{id} | [Config_Env_DeleteKv](#config-env-delete-kv) | 删除键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish | [Config_Env_GenerateReleaseAndPublish](#config-env-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps | [Config_Env_GetAppByName](#config-env-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} | [Config_Env_GetConfigItem](#config-env-get-config-item) | 获取文件配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName} | [Config_Env_GetReleaseByName](#config-env-get-release-by-name) | 按服务版本名 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/hooks | [Config_Env_GetReleaseHook](#config-env-get-release-hook) |  |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items/{id} | [Config_Env_GetReleasedConfigItem](#config-env-get-released-config-item) | 获取已发布文件配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs/{key} | [Config_Env_GetReleasedKv](#config-env-get-released-kv) | 获取已生成版本键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_revisions | [Config_Env_ListAppBoundTmplRevisions](#config-env-list-app-bound-tmpl-revisions) | 按未命名版本服务获取绑定的模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/list | [Config_Env_ListAppsBySpaceRest](#config-env-list-apps-by-space-rest) | 按 space 查询 app 信息 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/list | [Config_Env_ListConfigItems](#config-env-list-config-items) | 获取文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list | [Config_Env_ListKvs](#config-env-list-kvs) | 获取键值配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions | [Config_Env_ListReleasedAppBoundTmplRevs](#config-env-list-released-app-bound-tmpl-revs) | 按已发布版本服务获取绑定的模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items | [Config_Env_ListReleasedConfigItems](#config-env-list-released-config-items) | 获取已发布文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs | [Config_Env_ListReleasedKvs](#config-env-list-released-kvs) | 获取已生成版本键值配置项列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases | [Config_Env_ListReleases](#config-env-list-releases) | 获取服务版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish | [Config_Env_Publish](#config-env-publish) | 发布指定版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_hooks | [Config_Env_UpdateConfigHook](#config-env-update-config-hook) | 引用前后置脚本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key} | [Config_Env_UpdateKv](#config-env-update-kv) | 更新键值配置项 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/generate | [Config_GenerateConfig](#config-generate-config) | 配置生成 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/publish | [Config_GenerateReleaseAndPublish](#config-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/config/biz/{bizId}/apps/query/name/{appName} | [Config_GetAppByName](#config-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/config_items/{id} | [Config_GetConfigItem](#config-get-config-item) | 获取文件配置项 |
| GET | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_GetConfigTemplate](#config-get-config-template) | 获取配置模板 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_GetEnvironment](#config-get-environment) | 获取环境详情 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/query/by_name | [Config_GetEnvironmentByName](#config-get-environment-by-name) | 根据环境名称获取环境 |
| GET | /api/v1/config/biz/{bizId}/groups/query/name/{groupName} | [Config_GetGroupByName](#config-get-group-by-name) | 按名称获取分组 |
| GET | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_GetHook](#config-get-hook) | 获取脚本 |
| GET | /api/v1/config/biz_id/{bizId}/process_config_view | [Config_GetProcessConfigView](#config-get-process-config-view) | 查询指定业务是否开启进程与配置管理可见性 |
| GET | /api/v1/config/biz_id/{bizId}/process_instance_topo | [Config_GetProcessInstanceTopo](#config-get-process-instance-topo) | 进程实例拓扑 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_GetProject](#config-get-project) | 获取项目详情 |
| GET | /api/v1/config/biz/{bizId}/projects/query/by_key | [Config_GetProjectByKey](#config-get-project-by-key) | 根据项目key获取项目 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName} | [Config_GetReleaseByName](#config-get-release-by-name) | 按服务版本名 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/hooks | [Config_GetReleaseHook](#config-get-release-hook) |  |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id} | [Config_GetReleasedConfigItem](#config-get-released-config-item) | 获取已发布文件配置项 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs/{key} | [Config_GetReleasedKv](#config-get-released-kv) | 获取已生成版本键值配置项 |
| POST | /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/detail | [Config_GetTaskBatchDetail](#config-get-task-batch-detail) | 任务批次详情 |
| POST | /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve | [Config_Inner_Approve](#config-inner-approve) | 审批同步，其中v2版本中itsm也是复用这个接口进行回调 |
| PUT | /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items | [Config_Inner_BatchUpsertConfigItems](#config-inner-batch-upsert-config-items) | 批量创建或更新文件配置项 |
| PUT | /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs | [Config_Inner_BatchUpsertKvs](#config-inner-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/inner/config/biz_id/{bizId}/config_instances/check | [Config_Inner_CheckConfig](#config-inner-check-config) | 配置检查 |
| GET | /api/v1/inner/config/biz_id/{bizId}/sync/sync_status | [Config_Inner_CmdbGseStatus](#config-inner-cmdb-gse-status) | 获取同步的状态 |
| POST | /api/v1/inner/config/create/release/release/app_id/{appId}/biz_id/{bizId} | [Config_Inner_CreateRelease](#config-inner-create-release) | 生成版本 |
| PUT | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs | [Config_Inner_Env_BatchUpsertKvs](#config-inner-env-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish | [Config_Inner_Env_GenerateReleaseAndPublish](#config-inner-env-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps | [Config_Inner_Env_GetAppByName](#config-inner-env-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName} | [Config_Inner_Env_GetReleaseByName](#config-inner-env-get-release-by-name) | 按服务版本名 |
| POST | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish | [Config_Inner_Env_Publish](#config-inner-env-publish) | 发布指定版本 |
| POST | /api/v1/inner/config/biz_id/{bizId}/config_instances/generate | [Config_Inner_GenerateConfig](#config-inner-generate-config) | 配置生成 |
| POST | /api/v1/inner/config/biz/{bizId}/apps/{appId}/publish | [Config_Inner_GenerateReleaseAndPublish](#config-inner-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/inner/config/biz/{bizId}/apps/query/name/{appName} | [Config_Inner_GetAppByName](#config-inner-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items/{id} | [Config_Inner_GetConfigItem](#config-inner-get-config-item) | 获取文件配置项 |
| GET | /api/v1/inner/config/biz/{bizId}/groups/query/name/{groupName} | [Config_Inner_GetGroupByName](#config-inner-get-group-by-name) | 按名称获取分组 |
| GET | /api/v1/inner/config/biz_id/{bizId}/process_config_view | [Config_Inner_GetProcessConfigView](#config-inner-get-process-config-view) | 查询指定业务是否开启进程与配置管理可见性 |
| GET | /api/v1/inner/config/biz/{bizId}/projects/query/by_key | [Config_Inner_GetProjectByKey](#config-inner-get-project-by-key) | 根据项目key获取项目 |
| GET | /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName} | [Config_Inner_GetReleaseByName](#config-inner-get-release-by-name) | 按服务版本名 |
| GET | /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id} | [Config_Inner_GetReleasedConfigItem](#config-inner-get-released-config-item) | 获取已发布文件配置项 |
| POST | /api/v1/inner/config/biz_id/{bizId}/task_batch/{batchId}/detail | [Config_Inner_GetTaskBatchDetail](#config-inner-get-task-batch-detail) | 任务批次详情 |
| POST | /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items | [Config_Inner_ListConfigItems](#config-inner-list-config-items) | 获取文件配置项列表 |
| POST | /api/v1/inner/config/biz_id/{bizId}/config_template/list | [Config_Inner_ListConfigTemplate](#config-inner-list-config-template) | 配置模板列表 |
| POST | /api/v1/inner/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions | [Config_Inner_ListConfigTemplateRevisions](#config-inner-list-config-template-revisions) | 配置模板版本列表 |
| POST | /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list | [Config_Inner_ListKvs](#config-inner-list-kvs) | 获取键值配置项列表 |
| POST | /api/v1/inner/config/biz_id/{bizId}/process/list | [Config_Inner_ListProcess](#config-inner-list-process) | 进程管理
进程列表 |
| POST | /api/v1/inner/config/biz_id/{bizId}/process/inner_ips | [Config_Inner_ListProcessInnerIPs](#config-inner-list-process-inner-i-ps) | 进程 IP 查询：按 expression_scope 过滤命中进程，返回去重后的内网 IP 列表（对齐 gsekit process_status） |
| POST | /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items | [Config_Inner_ListReleasedConfigItems](#config-inner-list-released-config-items) | 获取已发布文件配置项列表 |
| GET | /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases | [Config_Inner_ListReleases](#config-inner-list-releases) | 获取服务版本列表 |
| POST | /api/v1/inner/config/biz_id/{bizId}/process/delete | [Config_Inner_OperateDeleteProcess](#config-inner-operate-delete-process) | 一键清除进程缩容实例（从最后一个缩容实例开始清除，按实例状态拆解为停止 / 取消托管 / 直接删除；
进程数量与实例数量一致时无缩容，无需清除） |
| POST | /api/v1/inner/config/biz_id/{bizId}/process/operate | [Config_Inner_OperateProcess](#config-inner-operate-process) | 进程操作（start、stop、register、unregister、restart、reload、kill） |
| POST | /api/v1/inner/config/biz_id/{bizId}/process/update_register | [Config_Inner_OperateUpdateRegisterProcess](#config-inner-operate-update-register-process) | 更新托管信息操作（update_register） |
| GET | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/query/by_name | [Config_Inner_Project_GetEnvironmentByName](#config-inner-project-get-environment-by-name) | 根据环境名称获取环境 |
| GET | /api/v1/inner/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName} | [Config_Inner_Project_GetGroupByName](#config-inner-project-get-group-by-name) | 按名称获取分组 |
| POST | /api/v1/inner/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId} | [Config_Inner_Publish](#config-inner-publish) | 发布指定版本 |
| POST | /api/v1/inner/config/biz_id/{bizId}/config_instances/push | [Config_Inner_PushConfig](#config-inner-push-config) | 配置下发 |
| POST | /api/v1/inner/config/biz_id/{bizId}/sync/cmdb_gse_status | [Config_Inner_SyncCmdbGseStatus](#config-inner-sync-cmdb-gse-status) | 同步cc和gse状态 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/template_revisions | [Config_ListAppBoundTmplRevisions](#config-list-app-bound-tmpl-revisions) | 按未命名版本服务获取绑定的模板版本列表 |
| POST | /api/v1/config/list/app/app/biz_id/{bizId} | [Config_ListAppsBySpaceRest](#config-list-apps-by-space-rest) | 按 space 查询 app 信息 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/config_items | [Config_ListConfigItems](#config-list-config-items) | 获取文件配置项列表 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/list | [Config_ListConfigTemplate](#config-list-config-template) | 配置模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions | [Config_ListConfigTemplateRevisions](#config-list-config-template-revisions) | 配置模板版本列表 |
| GET | /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scopes | [Config_ListCredentialScopes](#config-list-credential-scopes) | 获取客户端密钥关联服务的列表 |
| GET | /api/v1/config/biz_id/{bizId}/credentials | [Config_ListCredentials](#config-list-credentials) | 获取客户端密钥 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/list | [Config_ListEnvironments](#config-list-environments) | 环境管理 |
| GET | /api/v1/config/biz/{bizId}/hooks | [Config_ListHooks](#config-list-hooks) | 获取脚本列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/list | [Config_ListKvs](#config-list-kvs) | 获取键值配置项列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/list | [Config_ListProcess](#config-list-process) | 进程管理
进程列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/inner_ips | [Config_ListProcessInnerIPs](#config-list-process-inner-i-ps) | 进程 IP 查询：按 expression_scope 过滤命中进程，返回去重后的内网 IP 列表（对齐 gsekit process_status） |
| POST | /api/v1/config/biz/{bizId}/projects/list | [Config_ListProjects](#config-list-projects) | 项目管理 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions | [Config_ListReleasedAppBoundTmplRevisions](#config-list-released-app-bound-tmpl-revisions) | 按已发布版本服务获取绑定的模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items | [Config_ListReleasedConfigItems](#config-list-released-config-items) | 获取已发布文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs | [Config_ListReleasedKvs](#config-list-released-kvs) | 获取已生成版本键值配置项列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases | [Config_ListReleases](#config-list-releases) | 获取服务版本列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list | [Config_ListTemplateRevisions](#config-list-template-revisions) | 获取模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list_not_bound | [Config_ListTemplatesNotBound](#config-list-templates-not-bound) | 获取未绑定的模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/delete | [Config_OperateDeleteProcess](#config-operate-delete-process) | 一键清除进程缩容实例（从最后一个缩容实例开始清除，按实例状态拆解为停止 / 取消托管 / 直接删除；
进程数量与实例数量一致时无缩容，无需清除） |
| POST | /api/v1/config/biz_id/{bizId}/process/operate | [Config_OperateProcess](#config-operate-process) | 进程操作（start、stop、register、unregister、restart、reload、kill） |
| POST | /api/v1/config/biz_id/{bizId}/process/update_register | [Config_OperateUpdateRegisterProcess](#config-operate-update-register-process) | 更新托管信息操作（update_register） |
| GET | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/preview_bind_process_instance | [Config_PreviewBindProcessInstance](#config-preview-bind-process-instance) | 预览绑定配置模板与进程实例 |
| GET | /api/v1/config/biz_id/{bizId}/process_instance/{serviceInstanceId} | [Config_ProcessInstance](#config-process-instance) | 根据服务实例查询实例进程列表 |
| POST | /api/v1/config/biz_id/{bizId}/process_template/{serviceTemplateId} | [Config_ProcessTemplate](#config-process-template) | 根据服务模板查询模板进程列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialName}/check | [Config_Project_CheckCredentialName](#config-project-check-credential-name) | 检测客户端密钥名称 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/credentials | [Config_Project_CreateCredentials](#config-project-create-credentials) | 创建客户端密钥 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks | [Config_Project_CreateHook](#config-project-create-hook) | 创建脚本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_DeleteHook](#config-project-delete-hook) | 删除脚本 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName} | [Config_Project_GetGroupByName](#config-project-get-group-by-name) | 按名称获取分组 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_GetHook](#config-project-get-hook) | 获取脚本 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scopes | [Config_Project_ListCredentialScopes](#config-project-list-credential-scopes) | 获取客户端密钥关联服务的列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credentials | [Config_Project_ListCredentials](#config-project-list-credentials) | 获取客户端密钥 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks | [Config_Project_ListHooks](#config-project-list-hooks) | 获取脚本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list | [Config_Project_ListTemplateRevisions](#config-project-list-template-revisions) | 获取模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list_not_bound | [Config_Project_ListTemplatesNotBound](#config-project-list-templates-not-bound) | 获取未绑定的模板列表 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id} | [Config_Project_UpdateCredential](#config-project-update-credential) | 更新客户端密钥 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scope | [Config_Project_UpdateCredentialScope](#config-project-update-credential-scope) | 更新客户端密钥关联服务规则 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_UpdateHook](#config-project-update-hook) | 更新脚本 |
| POST | /api/v1/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId} | [Config_Publish](#config-publish) | 发布指定版本 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/push | [Config_PushConfig](#config-push-config) | 配置下发 |
| GET | /api/v1/config/biz_id/{bizId}/service_instance/{moduleId} | [Config_ServiceInstance](#config-service-instance) | 根据模块获取服务实例列表 |
| GET | /api/v1/config/biz_id/{bizId}/service_template | [Config_ServiceTemplate](#config-service-template) | 根据业务查询服务模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/sync/cmdb_gse_status | [Config_SyncCmdbGseStatus](#config-sync-cmdb-gse-status) | 同步cc和gse状态 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/config_hooks | [Config_UpdateConfigHook](#config-update-config-hook) | 引用前后置脚本 |
| PUT | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_UpdateConfigTemplate](#config-update-config-template) | 编辑配置模板 |
| PUT | /api/v1/config/biz_id/{bizId}/credential | [Config_UpdateCredential](#config-update-credential) | 更新客户端密钥 |
| PUT | /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scope | [Config_UpdateCredentialScope](#config-update-credential-scope) | 更新客户端密钥关联服务规则 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_UpdateEnvironment](#config-update-environment) | 更新环境 |
| PUT | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_UpdateHook](#config-update-hook) | 更新脚本 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key} | [Config_UpdateKv](#config-update-kv) | 更新键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_UpdateProject](#config-update-project) | 更新项目 |

### healthz

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /healthz | [Healthz](#healthz) | Healthz 接口 |

### 文件相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /api/v1/biz/{biz_id}/content/download | [download_content](#download-content) | 下载文件内容 |
| GET | /api/v1/biz/{biz_id}/content/download_url | [get_content_download_url](#get-content-download-url) | 获取文件内容下载URL |
| GET | /api/v1/biz/{biz_id}/content/metadata | [get_content_metadata](#get-content-metadata) | 获取文件内容元数据 |
| POST | /api/v1/inner/biz/{biz_id}/content/multipart/complete | [inner_complete_multipart_upload](#inner-complete-multipart-upload) | 完成文件分块上传（内部调用） |
| POST | /api/v1/inner/biz/{biz_id}/content/multipart/init | [inner_init_multipart_upload](#inner-init-multipart-upload) | 初始化文件分块上传（内部调用） |
| PUT | /api/v1/inner/biz/{biz_id}/content/multipart/upload | [inner_multipart_upload](#inner-multipart-upload) | 分块上传文件内容（内部调用） |
| PUT | /api/v1/inner/biz/{biz_id}/content/upload | [inner_upload_content](#inner-upload-content) | 上传文件内容（内部调用） |
| PUT | /api/v1/biz/{biz_id}/content/upload | [upload_content](#upload-content) | 上传文件内容 |

### 系统相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /api/v1/inner/feature_flags | [get_feature_flags](#get-feature-flags) | 获取特性开关及资源限制配置 |

## 接口详情

### <span id="config-approval-callback"></span> itsm v4 回调接口 (*Config_ApprovalCallback*)

```
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| callbackToken | string |  |  |
| ticket | [PbreleaseTicket](#pbrelease-ticket) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback HTTP/1.1
Content-Type: application/json

{
  "callbackToken": "",
  "ticket": {
    "approveResult": false,
    "callbackResult": {},
    "createdAt": "",
    "currentProcessors": [
      {}
    ],
    "currentSteps": [
      {
        "activityKey": "",
        "name": "",
        "ticketId": ""
      }
    ],
    "endAt": "",
    "formData": {
      "ticketTitle": ""
    },
    "frontendUrl": "",
    "id": "",
    "portalId": "",
    "serviceId": "",
    "sn": "",
    "status": "",
    "statusDisplay": "",
    "systemId": "",
    "title": "",
    "updatedAt": "",
    "workflowId": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-approve"></span> 审批同步，其中v2版本中itsm也是复用这个接口进行回调 (*Config_Approve*)

```
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| releaseId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| publishStatus | string |  |  |
| reason | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "projectId": 0,
  "publishStatus": "",
  "reason": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-batch-delete-kv"></span> 批量删除键值配置项 (*Config_BatchDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 键值配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_delete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-batch-upsert-config-items"></span> 批量创建或更新文件配置项 (*Config_BatchUpsertConfigItems*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbcsBatchUpsertConfigItemsReqTemplateBinding](#pbcs-batch-upsert-config-items-req-template-binding) |  |  |
| envId | int64 (formatted integer) |  | 环境ID |
| items | \[\][PbcsBatchUpsertConfigItemsReqConfigItem](#pbcs-batch-upsert-config-items-req-config-item) |  |  |
| projectId | int64 (formatted integer) |  | 项目ID |
| replaceAll | boolean |  | 是否替换全部：如果为true会覆盖已有的文件，不存在的则删除 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateBinding": {
        "templateRevisions": [
          {
            "isLatest": false,
            "templateId": 0,
            "templateRevisionId": 0
          }
        ],
        "templateSetId": 0
      },
      "templateSpaceId": 0
    }
  ],
  "envId": 0,
  "items": [
    {
      "byteSize": "",
      "charset": "",
      "fileMode": "",
      "fileType": "",
      "md5": "",
      "memo": "",
      "name": "",
      "path": "",
      "privilege": "",
      "sign": "",
      "user": "",
      "userGroup": ""
    }
  ],
  "projectId": 0,
  "replaceAll": false,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-batch-upsert-kvs"></span> 批量创建或更新键值配置项 (*Config_BatchUpsertKvs*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| kvs | \[\][PbcsBatchUpsertKvsReqKv](#pbcs-batch-upsert-kvs-req-kv) |  |  |
| replaceAll | boolean |  | 是否清空：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "kvs": [
    {
      "certificateExpirationDate": "",
      "key": "",
      "kvType": "",
      "memo": "",
      "secretHidden": false,
      "secretType": "",
      "value": ""
    }
  ],
  "replaceAll": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-bind-process-instance"></span> 绑定配置模板与进程实例 (*Config_BindProcessInstance*)

```
POST /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/bind_process_instance
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模版ID |
| ccProcessIds | []int64 (formatted integer) |  | 配置模版关联的CC进程实例ID列表 |
| ccTemplateProcessIds | []int64 (formatted integer) |  | 配置模版关联的CC模板进程ID列表 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/bind_process_instance HTTP/1.1
Content-Type: application/json

{
  "ccProcessIds": [
    {}
  ],
  "ccTemplateProcessIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-biz-topo"></span> 根据业务查询拓扑 (*Config_BizTopo*)

```
GET /api/v1/config/biz_id/{bizId}/topo
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/topo HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-check-config"></span> 配置检查 (*Config_CheckConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group) |  | 配置模版组 |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/check HTTP/1.1
Content-Type: application/json

{
  "configTemplateGroups": [
    {
      "ccProcessIds": [
        {}
      ],
      "configTemplateId": 0,
      "configTemplateVersionId": 0
    }
  ],
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-check-credential-name"></span> 检测客户端密钥名称 (*Config_CheckCredentialName*)

```
GET /api/v1/config/biz_id/{bizId}/credential/{credentialName}/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialName | string | ✓ | 密钥名称 |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/credential/{credentialName}/check HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-cmdb-gse-status"></span> 获取同步的状态 (*Config_CmdbGseStatus*)

```
GET /api/v1/config/biz_id/{bizId}/sync/sync_status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/sync/sync_status HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-config-template-variable"></span> 配置模板变量 (*Config_ConfigTemplateVariable*)

```
GET /api/v1/config/biz_id/{bizId}/config_template/variable
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/config_template/variable HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-create-config-template"></span> 创建配置模板 (*Config_CreateConfigTemplate*)

```
POST /api/v1/config/biz_id/{bizId}/config_template
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| byteSize | uint64 (formatted string) |  | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string |  | 目标平台: win、unix |
| fullPath | string |  | 文件路径 |
| highlightStyle | string |  | 高亮风格 |
| md5 | string |  | 文件md5 |
| privilege | string |  | 文件权限 |
| revisionName | string |  | 模板文件版本号 |
| sign | string |  | 文件sha256 |
| templateMemo | string |  | 配置模版描述 |
| templateName | string |  | 配置模版名称 |
| templateSpaceId | int64 (formatted integer) |  | 模板空间ID |
| user | string |  | 用户权限名 |
| userGroup | string |  | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_template HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fullPath": "",
  "highlightStyle": "",
  "md5": "",
  "privilege": "",
  "revisionName": "",
  "sign": "",
  "templateMemo": "",
  "templateName": "",
  "templateSpaceId": 0,
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-credentials"></span> 创建客户端密钥 (*Config_CreateCredentials*)

```
POST /api/v1/config/biz_id/{bizId}/credentials
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| memo | string |  | 密钥描述 |
| name | string | ✓ | 密钥名称 |
| scope | []string |  | 暂未用到 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/credentials HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "name": "",
  "scope": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-environment"></span> 创建环境 (*Config_CreateEnvironment*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 环境备注 |
| name | string |  | 环境名称 |
| type | string |  | 环境类型 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "name": "",
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-hook"></span> 创建脚本 (*Config_CreateHook*)

```
POST /api/v1/config/biz/{bizId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| content | string | ✓ | 脚本内容 |
| memo | string |  | 脚本描述 |
| name | string | ✓ | 脚本名称 |
| revisionName | string | ✓ | 版本号 |
| tags | []string |  | 分类标签 |
| type | string | ✓ | 脚本类型 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/hooks HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": "",
  "revisionName": "",
  "tags": [
    {}
  ],
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-kv"></span> 创建键值配置项 (*Config_CreateKv*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| certificateExpirationDate | string |  | 证书过期时间 |
| key | string | ✓ | 配置项名 |
| kvType | string | ✓ | 键值类型：(any、string、number、text、json、yaml、xml、secret) |
| memo | string |  | 描述 |
| secretHidden | boolean |  | 是否隐藏值：是=true，否=false |
| secretType | string |  | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |
| value | string | ✓ | 配置项值 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "certificateExpirationDate": "",
  "key": "",
  "kvType": "",
  "memo": "",
  "secretHidden": false,
  "secretType": "",
  "value": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-project"></span> 创建项目 (*Config_CreateProject*)

```
POST /api/v1/config/biz/{bizId}/projects
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| memo | string |  | 项目备注 |
| name | string |  | 项目名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-release"></span> 生成版本 (*Config_CreateRelease*)

```
POST /api/v1/config/create/release/release/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| memo | string |  | 版本描述 |
| name | string |  | 版本名称 |
| projectId | int64 (formatted integer) |  | 项目ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/create/release/release/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "memo": "",
  "name": "",
  "projectId": 0,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-delete-config-template"></span> 删除配置模板 (*Config_DeleteConfigTemplate*)

```
DELETE /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模版ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-environment"></span> 删除环境 (*Config_DeleteEnvironment*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-hook"></span> 删除脚本 (*Config_DeleteHook*)

```
DELETE /api/v1/config/biz/{bizId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| force | boolean |  | 是否强制删除 |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-kv"></span> 删除键值配置项 (*Config_DeleteKv*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 键值配置项ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-project"></span> 删除项目 (*Config_DeleteProject*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-approval-callback"></span> itsm v4 回调接口 (*Config_Env_ApprovalCallback*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approval_callback
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| callbackToken | string |  |  |
| ticket | [PbreleaseTicket](#pbrelease-ticket) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approval_callback HTTP/1.1
Content-Type: application/json

{
  "callbackToken": "",
  "ticket": {
    "approveResult": false,
    "callbackResult": {},
    "createdAt": "",
    "currentProcessors": [
      {}
    ],
    "currentSteps": [
      {
        "activityKey": "",
        "name": "",
        "ticketId": ""
      }
    ],
    "endAt": "",
    "formData": {
      "ticketTitle": ""
    },
    "frontendUrl": "",
    "id": "",
    "portalId": "",
    "serviceId": "",
    "sn": "",
    "status": "",
    "statusDisplay": "",
    "systemId": "",
    "title": "",
    "updatedAt": "",
    "workflowId": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-approve"></span> 审批同步，其中v2版本中itsm也是复用这个接口进行回调 (*Config_Env_Approve*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approve
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| publishStatus | string |  |  |
| reason | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approve HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "projectId": 0,
  "publishStatus": "",
  "reason": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-batch-delete-kv"></span> 批量删除键值配置项 (*Config_Env_BatchDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 键值配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_delete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-batch-upsert-config-items"></span> 批量创建或更新文件配置项 (*Config_Env_BatchUpsertConfigItems*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][PbcsBatchUpsertConfigItemsReqTemplateBinding](#pbcs-batch-upsert-config-items-req-template-binding) |  |  |
| envId | int64 (formatted integer) |  | 环境ID |
| items | \[\][PbcsBatchUpsertConfigItemsReqConfigItem](#pbcs-batch-upsert-config-items-req-config-item) |  |  |
| projectId | int64 (formatted integer) |  | 项目ID |
| replaceAll | boolean |  | 是否替换全部：如果为true会覆盖已有的文件，不存在的则删除 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateBinding": {
        "templateRevisions": [
          {
            "isLatest": false,
            "templateId": 0,
            "templateRevisionId": 0
          }
        ],
        "templateSetId": 0
      },
      "templateSpaceId": 0
    }
  ],
  "envId": 0,
  "items": [
    {
      "byteSize": "",
      "charset": "",
      "fileMode": "",
      "fileType": "",
      "md5": "",
      "memo": "",
      "name": "",
      "path": "",
      "privilege": "",
      "sign": "",
      "user": "",
      "userGroup": ""
    }
  ],
  "projectId": 0,
  "replaceAll": false,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-batch-upsert-kvs"></span> 批量创建或更新键值配置项 (*Config_Env_BatchUpsertKvs*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| kvs | \[\][PbcsBatchUpsertKvsReqKv](#pbcs-batch-upsert-kvs-req-kv) |  |  |
| replaceAll | boolean |  | 是否清空：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "kvs": [
    {
      "certificateExpirationDate": "",
      "key": "",
      "kvType": "",
      "memo": "",
      "secretHidden": false,
      "secretType": "",
      "value": ""
    }
  ],
  "replaceAll": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-create-kv"></span> 创建键值配置项 (*Config_Env_CreateKv*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| certificateExpirationDate | string |  | 证书过期时间 |
| key | string | ✓ | 配置项名 |
| kvType | string | ✓ | 键值类型：(any、string、number、text、json、yaml、xml、secret) |
| memo | string |  | 描述 |
| secretHidden | boolean |  | 是否隐藏值：是=true，否=false |
| secretType | string |  | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |
| value | string | ✓ | 配置项值 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "certificateExpirationDate": "",
  "key": "",
  "kvType": "",
  "memo": "",
  "secretHidden": false,
  "secretType": "",
  "value": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-create-release"></span> 生成版本 (*Config_Env_CreateRelease*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| envId | int64 (formatted integer) |  | 环境ID |
| memo | string |  | 版本描述 |
| name | string |  | 版本名称 |
| projectId | int64 (formatted integer) |  | 项目ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "memo": "",
  "name": "",
  "projectId": 0,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-delete-kv"></span> 删除键值配置项 (*Config_Env_DeleteKv*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 键值配置项ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-generate-release-and-publish"></span> 生成版本并发布 (*Config_Env_GenerateReleaseAndPublish*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []string |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| releaseMemo | string |  | 版本描述 |
| releaseName | string |  | 服务版本名 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "releaseMemo": "",
  "releaseName": "",
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-get-app-by-name"></span> 按服务名称获取 (*Config_Env_GetAppByName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| appName | string |  | 服务名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-config-item"></span> 获取文件配置项 (*Config_Env_GetConfigItem*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-release-by-name"></span> 按服务版本名 (*Config_Env_GetReleaseByName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseName | string | ✓ | 服务版本名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-release-hook"></span> config env get release hook (*Config_Env_GetReleaseHook*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/hooks HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-released-config-item"></span> 获取已发布文件配置项 (*Config_Env_GetReleasedConfigItem*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-released-kv"></span> 获取已生成版本键值配置项 (*Config_Env_GetReleasedKv*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs/{key}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| key | string | ✓ | 键值配置项的键 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs/{key} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-list-app-bound-tmpl-revisions"></span> 按未命名版本服务获取绑定的模板版本列表 (*Config_Env_ListAppBoundTmplRevisions*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| status | []string |  | 模板状态：(ADD、REVISE、DELETE、UNCHANGE) |
| withStatus | boolean |  | 为模板配置项设置文件状态：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "search": {},
  "status": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-apps-by-space-rest"></span> 按 space 查询 app 信息 (*Config_Env_ListAppsBySpaceRest*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| configType | string |  | 服务类型：文件型=file, 键值型=kv |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索条件 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "configType": "",
  "limit": 0,
  "search": {},
  "start": 0,
  "topIds": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-config-items"></span> 获取文件配置项列表 (*Config_Env_ListConfigItems*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 文件配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| withStatus | boolean |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "ids": [
    {}
  ],
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0,
  "status": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-kvs"></span> 获取键值配置项列表 (*Config_Env_ListKvs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| key | []string |  | 查询特定的配置项名 |
| kvType | []string |  | 键值类型：(any、string、number、text、json、yaml、xml、secret) |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | string |  | 排序类型：desc |
| search | [interface{}](#interface) |  | 搜索的值 |
| sort | string |  | 排序的值，例如：key |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 键值配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| topIds | []int64 (formatted integer) |  | 需要置顶ID |
| withStatus | boolean |  | 暂时未用到 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "key": [
    {}
  ],
  "kvType": [
    {}
  ],
  "limit": 0,
  "order": "",
  "search": {},
  "sort": "",
  "start": 0,
  "status": [
    {}
  ],
  "topIds": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-released-app-bound-tmpl-revs"></span> 按已发布版本服务获取绑定的模板版本列表 (*Config_Env_ListReleasedAppBoundTmplRevs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| search | [interface{}](#interface) |  | 搜索 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "search": {}
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-released-config-items"></span> 获取已发布文件配置项列表 (*Config_Env_ListReleasedConfigItems*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-released-kvs"></span> 获取已生成版本键值配置项列表 (*Config_Env_ListReleasedKvs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否获取所有 |
| key | []string |  |  |
| kvType | []string |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | string |  |  |
| search | [interface{}](#interface) |  |  |
| sort | string |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "key": [
    {}
  ],
  "kvType": [
    {}
  ],
  "limit": 0,
  "order": "",
  "search": {},
  "sort": "",
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-releases"></span> 获取服务版本列表 (*Config_Env_ListReleases*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| deprecated | boolean |  | 是否弃用：是=true，否=false |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-publish"></span> 发布指定版本 (*Config_Env_Publish*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 上线说明 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-config-hook"></span> 引用前后置脚本 (*Config_Env_UpdateConfigHook*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| postHookId | int64 (formatted integer) |  | 后置脚本：脚本ID |
| preHookId | int64 (formatted integer) |  | 前置脚本：脚本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_hooks HTTP/1.1
Content-Type: application/json

{
  "postHookId": 0,
  "preHookId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-kv"></span> 更新键值配置项 (*Config_Env_UpdateKv*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| key | string | ✓ | 配置项名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 描述 |
| secretHidden | boolean |  | 是否隐藏值：是=true，否=false |
| secretType | string |  | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |
| value | string | ✓ | 配置项值 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key} HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "secretHidden": false,
  "secretType": "",
  "value": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-generate-config"></span> 配置生成 (*Config_GenerateConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/generate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group) |  | 配置模版组 |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/generate HTTP/1.1
Content-Type: application/json

{
  "configTemplateGroups": [
    {
      "ccProcessIds": [
        {}
      ],
      "configTemplateId": 0,
      "configTemplateVersionId": 0
    }
  ],
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-generate-release-and-publish"></span> 生成版本并发布 (*Config_GenerateReleaseAndPublish*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []string |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| releaseMemo | string |  | 版本描述 |
| releaseName | string |  | 服务版本名 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "releaseMemo": "",
  "releaseName": "",
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-get-app-by-name"></span> 按服务名称获取 (*Config_GetAppByName*)

```
GET /api/v1/config/biz/{bizId}/apps/query/name/{appName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appName | string | ✓ | 服务名称 |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/query/name/{appName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-config-item"></span> 获取文件配置项 (*Config_GetConfigItem*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-config-template"></span> 获取配置模板 (*Config_GetConfigTemplate*)

```
GET /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模版ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-environment"></span> 获取环境详情 (*Config_GetEnvironment*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-environment-by-name"></span> 根据环境名称获取环境 (*Config_GetEnvironmentByName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/query/by_name
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| envName | string |  | 环境名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/query/by_name HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-group-by-name"></span> 按名称获取分组 (*Config_GetGroupByName*)

```
GET /api/v1/config/biz/{bizId}/groups/query/name/{groupName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupName | string | ✓ | 分组名 |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/groups/query/name/{groupName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-hook"></span> 获取脚本 (*Config_GetHook*)

```
GET /api/v1/config/biz/{bizId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-process-config-view"></span> 查询指定业务是否开启进程与配置管理可见性 (*Config_GetProcessConfigView*)

```
GET /api/v1/config/biz_id/{bizId}/process_config_view
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/process_config_view HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-process-instance-topo"></span> 进程实例拓扑 (*Config_GetProcessInstanceTopo*)

```
GET /api/v1/config/biz_id/{bizId}/process_instance_topo
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/process_instance_topo HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-project"></span> 获取项目详情 (*Config_GetProject*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-project-by-key"></span> 根据项目key获取项目 (*Config_GetProjectByKey*)

```
GET /api/v1/config/biz/{bizId}/projects/query/by_key
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectKey | string |  | 项目key |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/query/by_key HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-release-by-name"></span> 按服务版本名 (*Config_GetReleaseByName*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseName | string | ✓ | 服务版本名 |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-release-hook"></span> config get release hook (*Config_GetReleaseHook*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/hooks HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-released-config-item"></span> 获取已发布文件配置项 (*Config_GetReleasedConfigItem*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-released-kv"></span> 获取已生成版本键值配置项 (*Config_GetReleasedKv*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs/{key}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| key | string | ✓ | 键值配置项的键 |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs/{key} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-task-batch-detail"></span> 任务批次详情 (*Config_GetTaskBatchDetail*)

```
POST /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/detail
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| batchId | int64 (formatted integer) | ✓ | 批任务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessIds | []int64 (formatted integer) |  | CC进程ID列表 |
| ignoreErrorCodes | []int32 (formatted integer) |  | 需忽略的错误码列表，命中该错误码的失败任务视为成功 |
| instIds | []int64 (formatted integer) |  | 模块下的递增ID序号列表 |
| limit | int64 (formatted integer) |  | 限制数量 |
| moduleNames | []string |  | 模块名称列表 |
| processAliases | []string |  | 进程别名列表 |
| serviceNames | []string |  | 服务名称列表 |
| setNames | []string |  | 集群名称列表 |
| start | int64 (formatted integer) |  | 起始位置 |
| status | string |  | 任务状态: INITIALIZING, RUNNING, SUCCESS, FAILURE |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/detail HTTP/1.1
Content-Type: application/json

{
  "ccProcessIds": [
    {}
  ],
  "ignoreErrorCodes": [
    {}
  ],
  "instIds": [
    {}
  ],
  "limit": 0,
  "moduleNames": [
    {}
  ],
  "processAliases": [
    {}
  ],
  "serviceNames": [
    {}
  ],
  "setNames": [
    {}
  ],
  "start": 0,
  "status": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-approve"></span> 审批同步，其中v2版本中itsm也是复用这个接口进行回调 (*Config_Inner_Approve*)

```
POST /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| releaseId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| publishStatus | string |  |  |
| reason | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "projectId": 0,
  "publishStatus": "",
  "reason": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-batch-upsert-config-items"></span> 批量创建或更新文件配置项 (*Config_Inner_BatchUpsertConfigItems*)

```
PUT /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbcsBatchUpsertConfigItemsReqTemplateBinding](#pbcs-batch-upsert-config-items-req-template-binding) |  |  |
| envId | int64 (formatted integer) |  | 环境ID |
| items | \[\][PbcsBatchUpsertConfigItemsReqConfigItem](#pbcs-batch-upsert-config-items-req-config-item) |  |  |
| projectId | int64 (formatted integer) |  | 项目ID |
| replaceAll | boolean |  | 是否替换全部：如果为true会覆盖已有的文件，不存在的则删除 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateBinding": {
        "templateRevisions": [
          {
            "isLatest": false,
            "templateId": 0,
            "templateRevisionId": 0
          }
        ],
        "templateSetId": 0
      },
      "templateSpaceId": 0
    }
  ],
  "envId": 0,
  "items": [
    {
      "byteSize": "",
      "charset": "",
      "fileMode": "",
      "fileType": "",
      "md5": "",
      "memo": "",
      "name": "",
      "path": "",
      "privilege": "",
      "sign": "",
      "user": "",
      "userGroup": ""
    }
  ],
  "projectId": 0,
  "replaceAll": false,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-batch-upsert-kvs"></span> 批量创建或更新键值配置项 (*Config_Inner_BatchUpsertKvs*)

```
PUT /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| kvs | \[\][PbcsBatchUpsertKvsReqKv](#pbcs-batch-upsert-kvs-req-kv) |  |  |
| replaceAll | boolean |  | 是否清空：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "kvs": [
    {
      "certificateExpirationDate": "",
      "key": "",
      "kvType": "",
      "memo": "",
      "secretHidden": false,
      "secretType": "",
      "value": ""
    }
  ],
  "replaceAll": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-check-config"></span> 配置检查 (*Config_Inner_CheckConfig*)

```
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group) |  | 配置模版组 |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/check HTTP/1.1
Content-Type: application/json

{
  "configTemplateGroups": [
    {
      "ccProcessIds": [
        {}
      ],
      "configTemplateId": 0,
      "configTemplateVersionId": 0
    }
  ],
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-cmdb-gse-status"></span> 获取同步的状态 (*Config_Inner_CmdbGseStatus*)

```
GET /api/v1/inner/config/biz_id/{bizId}/sync/sync_status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz_id/{bizId}/sync/sync_status HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-create-release"></span> 生成版本 (*Config_Inner_CreateRelease*)

```
POST /api/v1/inner/config/create/release/release/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| memo | string |  | 版本描述 |
| name | string |  | 版本名称 |
| projectId | int64 (formatted integer) |  | 项目ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/create/release/release/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "envId": 0,
  "memo": "",
  "name": "",
  "projectId": 0,
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-env-batch-upsert-kvs"></span> 批量创建或更新键值配置项 (*Config_Inner_Env_BatchUpsertKvs*)

```
PUT /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| kvs | \[\][PbcsBatchUpsertKvsReqKv](#pbcs-batch-upsert-kvs-req-kv) |  |  |
| replaceAll | boolean |  | 是否清空：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs HTTP/1.1
Content-Type: application/json

{
  "kvs": [
    {
      "certificateExpirationDate": "",
      "key": "",
      "kvType": "",
      "memo": "",
      "secretHidden": false,
      "secretType": "",
      "value": ""
    }
  ],
  "replaceAll": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-env-generate-release-and-publish"></span> 生成版本并发布 (*Config_Inner_Env_GenerateReleaseAndPublish*)

```
POST /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []string |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| releaseMemo | string |  | 版本描述 |
| releaseName | string |  | 服务版本名 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "releaseMemo": "",
  "releaseName": "",
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-env-get-app-by-name"></span> 按服务名称获取 (*Config_Inner_Env_GetAppByName*)

```
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| appName | string |  | 服务名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-env-get-release-by-name"></span> 按服务版本名 (*Config_Inner_Env_GetReleaseByName*)

```
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseName | string | ✓ | 服务版本名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-env-publish"></span> 发布指定版本 (*Config_Inner_Env_Publish*)

```
POST /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 上线说明 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-generate-config"></span> 配置生成 (*Config_Inner_GenerateConfig*)

```
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/generate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group) |  | 配置模版组 |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/generate HTTP/1.1
Content-Type: application/json

{
  "configTemplateGroups": [
    {
      "ccProcessIds": [
        {}
      ],
      "configTemplateId": 0,
      "configTemplateVersionId": 0
    }
  ],
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-generate-release-and-publish"></span> 生成版本并发布 (*Config_Inner_GenerateReleaseAndPublish*)

```
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []string |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| releaseMemo | string |  | 版本描述 |
| releaseName | string |  | 服务版本名 |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/publish HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "releaseMemo": "",
  "releaseName": "",
  "variables": [
    {
      "defaultVal": "",
      "memo": "",
      "name": "",
      "type": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-app-by-name"></span> 按服务名称获取 (*Config_Inner_GetAppByName*)

```
GET /api/v1/inner/config/biz/{bizId}/apps/query/name/{appName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appName | string | ✓ | 服务名称 |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/apps/query/name/{appName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-config-item"></span> 获取文件配置项 (*Config_Inner_GetConfigItem*)

```
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-group-by-name"></span> 按名称获取分组 (*Config_Inner_GetGroupByName*)

```
GET /api/v1/inner/config/biz/{bizId}/groups/query/name/{groupName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupName | string | ✓ | 分组名 |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/groups/query/name/{groupName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-process-config-view"></span> 查询指定业务是否开启进程与配置管理可见性 (*Config_Inner_GetProcessConfigView*)

```
GET /api/v1/inner/config/biz_id/{bizId}/process_config_view
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz_id/{bizId}/process_config_view HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-project-by-key"></span> 根据项目key获取项目 (*Config_Inner_GetProjectByKey*)

```
GET /api/v1/inner/config/biz/{bizId}/projects/query/by_key
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectKey | string |  | 项目key |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/projects/query/by_key HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-release-by-name"></span> 按服务版本名 (*Config_Inner_GetReleaseByName*)

```
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseName | string | ✓ | 服务版本名 |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-released-config-item"></span> 获取已发布文件配置项 (*Config_Inner_GetReleasedConfigItem*)

```
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-get-task-batch-detail"></span> 任务批次详情 (*Config_Inner_GetTaskBatchDetail*)

```
POST /api/v1/inner/config/biz_id/{bizId}/task_batch/{batchId}/detail
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| batchId | int64 (formatted integer) | ✓ | 批任务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessIds | []int64 (formatted integer) |  | CC进程ID列表 |
| ignoreErrorCodes | []int32 (formatted integer) |  | 需忽略的错误码列表，命中该错误码的失败任务视为成功 |
| instIds | []int64 (formatted integer) |  | 模块下的递增ID序号列表 |
| limit | int64 (formatted integer) |  | 限制数量 |
| moduleNames | []string |  | 模块名称列表 |
| processAliases | []string |  | 进程别名列表 |
| serviceNames | []string |  | 服务名称列表 |
| setNames | []string |  | 集群名称列表 |
| start | int64 (formatted integer) |  | 起始位置 |
| status | string |  | 任务状态: INITIALIZING, RUNNING, SUCCESS, FAILURE |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/task_batch/{batchId}/detail HTTP/1.1
Content-Type: application/json

{
  "ccProcessIds": [
    {}
  ],
  "ignoreErrorCodes": [
    {}
  ],
  "instIds": [
    {}
  ],
  "limit": 0,
  "moduleNames": [
    {}
  ],
  "processAliases": [
    {}
  ],
  "serviceNames": [
    {}
  ],
  "setNames": [
    {}
  ],
  "start": 0,
  "status": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-config-items"></span> 获取文件配置项列表 (*Config_Inner_ListConfigItems*)

```
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 文件配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| withStatus | boolean |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "ids": [
    {}
  ],
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0,
  "status": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-config-template"></span> 配置模板列表 (*Config_Inner_ListConfigTemplate*)

```
POST /api/v1/inner/config/biz_id/{bizId}/config_template/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [PbctTemplateSearchCond](#pbct-template-search-cond) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/config_template/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {
    "fileName": "",
    "reviser": "",
    "templateId": [
      {}
    ],
    "templateName": ""
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-config-template-revisions"></span> 配置模板版本列表 (*Config_Inner_ListConfigTemplateRevisions*)

```
POST /api/v1/inner/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模板ID |
| all | boolean |  | 是否获取所有 |
| latest | boolean |  | 只返回最新创建的版本，即生成、检查、下发实际使用的版本。为 true 时忽略 search、start、limit、all |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| withContent | boolean |  | 是否返回配置文件内容 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "latest": false,
  "limit": 0,
  "search": {},
  "start": 0,
  "withContent": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-kvs"></span> 获取键值配置项列表 (*Config_Inner_ListKvs*)

```
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| key | []string |  | 查询特定的配置项名 |
| kvType | []string |  | 键值类型：(any、string、number、text、json、yaml、xml、secret) |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | string |  | 排序类型：desc |
| search | [interface{}](#interface) |  | 搜索的值 |
| sort | string |  | 排序的值，例如：key |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 键值配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| topIds | []int64 (formatted integer) |  | 需要置顶ID |
| withStatus | boolean |  | 暂时未用到 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "key": [
    {}
  ],
  "kvType": [
    {}
  ],
  "limit": 0,
  "order": "",
  "search": {},
  "sort": "",
  "start": 0,
  "status": [
    {}
  ],
  "topIds": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-process"></span> 进程管理</br>进程列表 (*Config_Inner_ListProcess*)

```
POST /api/v1/inner/config/biz_id/{bizId}/process/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/process/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {
    "ccProcessIds": [
      {}
    ],
    "ccSyncStatuses": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    },
    "innerIps": [
      {}
    ],
    "managedStatuses": [
      {}
    ],
    "modules": [
      {}
    ],
    "processAliases": [
      {}
    ],
    "processStatuses": [
      {}
    ],
    "processTemplateIds": [
      {}
    ],
    "serviceInstances": [
      {}
    ],
    "sets": [
      {}
    ]
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-process-inner-i-ps"></span> 进程 IP 查询：按 expression_scope 过滤命中进程，返回去重后的内网 IP 列表（对齐 gsekit process_status） (*Config_Inner_ListProcessInnerIPs*)

```
POST /api/v1/inner/config/biz_id/{bizId}/process/inner_ips
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/process/inner_ips HTTP/1.1
Content-Type: application/json

{
  "search": {
    "ccProcessIds": [
      {}
    ],
    "ccSyncStatuses": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    },
    "innerIps": [
      {}
    ],
    "managedStatuses": [
      {}
    ],
    "modules": [
      {}
    ],
    "processAliases": [
      {}
    ],
    "processStatuses": [
      {}
    ],
    "processTemplateIds": [
      {}
    ],
    "serviceInstances": [
      {}
    ],
    "sets": [
      {}
    ]
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-released-config-items"></span> 获取已发布文件配置项列表 (*Config_Inner_ListReleasedConfigItems*)

```
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-list-releases"></span> 获取服务版本列表 (*Config_Inner_ListReleases*)

```
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| deprecated | boolean |  | 是否弃用：是=true，否=false |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/apps/{appId}/releases HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-operate-delete-process"></span> 一键清除进程缩容实例（从最后一个缩容实例开始清除，按实例状态拆解为停止 / 取消托管 / 直接删除；</br>进程数量与实例数量一致时无缩容，无需清除） (*Config_Inner_OperateDeleteProcess*)

```
POST /api/v1/inner/config/biz_id/{bizId}/process/delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| processId | int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/process/delete HTTP/1.1
Content-Type: application/json

{
  "processId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-operate-process"></span> 进程操作（start、stop、register、unregister、restart、reload、kill） (*Config_Inner_OperateProcess*)

```
POST /api/v1/inner/config/biz_id/{bizId}/process/operate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |
| operateType | string |  | 操作类型：start、stop、register、unregister、restart、reload、kill |
| processIds | []int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/process/operate HTTP/1.1
Content-Type: application/json

{
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  },
  "operateType": "",
  "processIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-operate-update-register-process"></span> 更新托管信息操作（update_register） (*Config_Inner_OperateUpdateRegisterProcess*)

```
POST /api/v1/inner/config/biz_id/{bizId}/process/update_register
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| enableProcessRestart | boolean |  | 是否启停进程：默认为false |
| processId | int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/process/update_register HTTP/1.1
Content-Type: application/json

{
  "enableProcessRestart": false,
  "processId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-project-get-environment-by-name"></span> 根据环境名称获取环境 (*Config_Inner_Project_GetEnvironmentByName*)

```
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/query/by_name
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| envName | string |  | 环境名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/query/by_name HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-project-get-group-by-name"></span> 按名称获取分组 (*Config_Inner_Project_GetGroupByName*)

```
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupName | string | ✓ | 分组名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/inner/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-inner-publish"></span> 发布指定版本 (*Config_Inner_Publish*)

```
POST /api/v1/inner/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 上线说明 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-push-config"></span> 配置下发 (*Config_Inner_PushConfig*)

```
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/push
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| batchId | int64 (formatted integer) |  | 配置生成操作产生的批任务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/config_instances/push HTTP/1.1
Content-Type: application/json

{
  "batchId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-sync-cmdb-gse-status"></span> 同步cc和gse状态 (*Config_Inner_SyncCmdbGseStatus*)

```
POST /api/v1/inner/config/biz_id/{bizId}/sync/cmdb_gse_status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/sync/cmdb_gse_status HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-list-app-bound-tmpl-revisions"></span> 按未命名版本服务获取绑定的模板版本列表 (*Config_ListAppBoundTmplRevisions*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| search | [interface{}](#interface) |  | 搜索 |
| status | []string |  | 模板状态：(ADD、REVISE、DELETE、UNCHANGE) |
| withStatus | boolean |  | 为模板配置项设置文件状态：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "search": {},
  "status": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-apps-by-space-rest"></span> 按 space 查询 app 信息 (*Config_ListAppsBySpaceRest*)

```
POST /api/v1/config/list/app/app/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| configType | string |  | 服务类型：文件型=file, 键值型=kv |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索条件 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/list/app/app/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "configType": "",
  "limit": 0,
  "search": {},
  "start": 0,
  "topIds": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-config-items"></span> 获取文件配置项列表 (*Config_ListConfigItems*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 文件配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| withStatus | boolean |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "ids": [
    {}
  ],
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0,
  "status": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-config-template"></span> 配置模板列表 (*Config_ListConfigTemplate*)

```
POST /api/v1/config/biz_id/{bizId}/config_template/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [PbctTemplateSearchCond](#pbct-template-search-cond) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_template/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {
    "fileName": "",
    "reviser": "",
    "templateId": [
      {}
    ],
    "templateName": ""
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-config-template-revisions"></span> 配置模板版本列表 (*Config_ListConfigTemplateRevisions*)

```
POST /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模板ID |
| all | boolean |  | 是否获取所有 |
| latest | boolean |  | 只返回最新创建的版本，即生成、检查、下发实际使用的版本。为 true 时忽略 search、start、limit、all |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| withContent | boolean |  | 是否返回配置文件内容 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "latest": false,
  "limit": 0,
  "search": {},
  "start": 0,
  "withContent": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-credential-scopes"></span> 获取客户端密钥关联服务的列表 (*Config_ListCredentialScopes*)

```
GET /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scopes
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialId | int64 (formatted integer) | ✓ | 客户端密钥ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scopes HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-credentials"></span> 获取客户端密钥 (*Config_ListCredentials*)

```
GET /api/v1/config/biz_id/{bizId}/credentials
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| enable | boolean |  | 是否启用：是=true,否=false |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/credentials HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-environments"></span> 环境管理 (*Config_ListEnvironments*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchCondition | [interface{}](#interface) |  | 搜索条件: JSON 格式 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "searchCondition": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-hooks"></span> 获取脚本列表 (*Config_ListHooks*)

```
GET /api/v1/config/biz/{bizId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| name | string |  |  |
| notTag | boolean |  |  |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  |  |
| start | int64 (formatted integer) |  | 当前页码 |
| tag | string |  |  |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hooks HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-kvs"></span> 获取键值配置项列表 (*Config_ListKvs*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| key | []string |  | 查询特定的配置项名 |
| kvType | []string |  | 键值类型：(any、string、number、text、json、yaml、xml、secret) |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | string |  | 排序类型：desc |
| search | [interface{}](#interface) |  | 搜索的值 |
| sort | string |  | 排序的值，例如：key |
| start | int64 (formatted integer) |  | 当前页码 |
| status | []string |  | 键值配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |
| topIds | []int64 (formatted integer) |  | 需要置顶ID |
| withStatus | boolean |  | 暂时未用到 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "key": [
    {}
  ],
  "kvType": [
    {}
  ],
  "limit": 0,
  "order": "",
  "search": {},
  "sort": "",
  "start": 0,
  "status": [
    {}
  ],
  "topIds": [
    {}
  ],
  "withStatus": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-process"></span> 进程管理</br>进程列表 (*Config_ListProcess*)

```
POST /api/v1/config/biz_id/{bizId}/process/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {
    "ccProcessIds": [
      {}
    ],
    "ccSyncStatuses": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    },
    "innerIps": [
      {}
    ],
    "managedStatuses": [
      {}
    ],
    "modules": [
      {}
    ],
    "processAliases": [
      {}
    ],
    "processStatuses": [
      {}
    ],
    "processTemplateIds": [
      {}
    ],
    "serviceInstances": [
      {}
    ],
    "sets": [
      {}
    ]
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-process-inner-i-ps"></span> 进程 IP 查询：按 expression_scope 过滤命中进程，返回去重后的内网 IP 列表（对齐 gsekit process_status） (*Config_ListProcessInnerIPs*)

```
POST /api/v1/config/biz_id/{bizId}/process/inner_ips
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/inner_ips HTTP/1.1
Content-Type: application/json

{
  "search": {
    "ccProcessIds": [
      {}
    ],
    "ccSyncStatuses": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    },
    "innerIps": [
      {}
    ],
    "managedStatuses": [
      {}
    ],
    "modules": [
      {}
    ],
    "processAliases": [
      {}
    ],
    "processStatuses": [
      {}
    ],
    "processTemplateIds": [
      {}
    ],
    "serviceInstances": [
      {}
    ],
    "sets": [
      {}
    ]
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-projects"></span> 项目管理 (*Config_ListProjects*)

```
POST /api/v1/config/biz/{bizId}/projects/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchCondition | [interface{}](#interface) |  | 搜索条件: JSON 格式 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "searchCondition": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-released-app-bound-tmpl-revisions"></span> 按已发布版本服务获取绑定的模板版本列表 (*Config_ListReleasedAppBoundTmplRevisions*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| search | [interface{}](#interface) |  | 搜索 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "search": {}
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-released-config-items"></span> 获取已发布文件配置项列表 (*Config_ListReleasedConfigItems*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "envId": 0,
  "limit": 0,
  "projectId": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-released-kvs"></span> 获取已生成版本键值配置项列表 (*Config_ListReleasedKvs*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否获取所有 |
| key | []string |  |  |
| kvType | []string |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | string |  |  |
| search | [interface{}](#interface) |  |  |
| sort | string |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "key": [
    {}
  ],
  "kvType": [
    {}
  ],
  "limit": 0,
  "order": "",
  "search": {},
  "sort": "",
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-releases"></span> 获取服务版本列表 (*Config_ListReleases*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| deprecated | boolean |  | 是否弃用：是=true，否=false |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-template-revisions"></span> 获取模板版本列表 (*Config_ListTemplateRevisions*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-templates-not-bound"></span> 获取未绑定的模板列表 (*Config_ListTemplatesNotBound*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list_not_bound
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list_not_bound HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-operate-delete-process"></span> 一键清除进程缩容实例（从最后一个缩容实例开始清除，按实例状态拆解为停止 / 取消托管 / 直接删除；</br>进程数量与实例数量一致时无缩容，无需清除） (*Config_OperateDeleteProcess*)

```
POST /api/v1/config/biz_id/{bizId}/process/delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| processId | int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/delete HTTP/1.1
Content-Type: application/json

{
  "processId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-operate-process"></span> 进程操作（start、stop、register、unregister、restart、reload、kill） (*Config_OperateProcess*)

```
POST /api/v1/config/biz_id/{bizId}/process/operate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| operateRange | [PbprocOperateRange](#pbproc-operate-range) |  |  |
| operateType | string |  | 操作类型：start、stop、register、unregister、restart、reload、kill |
| processIds | []int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/operate HTTP/1.1
Content-Type: application/json

{
  "operateRange": {
    "configTemplateIds": [
      {}
    ],
    "environment": "",
    "expressionScope": {
      "moduleName": "",
      "processAlias": "",
      "processId": "",
      "serviceName": "",
      "setName": ""
    }
  },
  "operateType": "",
  "processIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-operate-update-register-process"></span> 更新托管信息操作（update_register） (*Config_OperateUpdateRegisterProcess*)

```
POST /api/v1/config/biz_id/{bizId}/process/update_register
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| enableProcessRestart | boolean |  | 是否启停进程：默认为false |
| processId | int64 (formatted integer) |  | 进程ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/update_register HTTP/1.1
Content-Type: application/json

{
  "enableProcessRestart": false,
  "processId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-preview-bind-process-instance"></span> 预览绑定配置模板与进程实例 (*Config_PreviewBindProcessInstance*)

```
GET /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/preview_bind_process_instance
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模版ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/preview_bind_process_instance HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-process-instance"></span> 根据服务实例查询实例进程列表 (*Config_ProcessInstance*)

```
GET /api/v1/config/biz_id/{bizId}/process_instance/{serviceInstanceId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| serviceInstanceId | int64 (formatted integer) | ✓ | 服务实例ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/process_instance/{serviceInstanceId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-process-template"></span> 根据服务模板查询模板进程列表 (*Config_ProcessTemplate*)

```
POST /api/v1/config/biz_id/{bizId}/process_template/{serviceTemplateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| serviceTemplateId | int64 (formatted integer) | ✓ | 服务模板ID |
| processTemplateIds | []int64 (formatted integer) |  | 进程模板ID列表 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process_template/{serviceTemplateId} HTTP/1.1
Content-Type: application/json

{
  "processTemplateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-check-credential-name"></span> 检测客户端密钥名称 (*Config_Project_CheckCredentialName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialName}/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialName | string | ✓ | 密钥名称 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialName}/check HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-create-credentials"></span> 创建客户端密钥 (*Config_Project_CreateCredentials*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/credentials
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 密钥描述 |
| name | string | ✓ | 密钥名称 |
| scope | []string |  | 暂未用到 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/credentials HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "name": "",
  "scope": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-create-hook"></span> 创建脚本 (*Config_Project_CreateHook*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| content | string | ✓ | 脚本内容 |
| memo | string |  | 脚本描述 |
| name | string | ✓ | 脚本名称 |
| revisionName | string | ✓ | 版本号 |
| tags | []string |  | 分类标签 |
| type | string | ✓ | 脚本类型 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": "",
  "revisionName": "",
  "tags": [
    {}
  ],
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-hook"></span> 删除脚本 (*Config_Project_DeleteHook*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| force | boolean |  | 是否强制删除 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-get-group-by-name"></span> 按名称获取分组 (*Config_Project_GetGroupByName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupName | string | ✓ | 分组名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-get-hook"></span> 获取脚本 (*Config_Project_GetHook*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-credential-scopes"></span> 获取客户端密钥关联服务的列表 (*Config_Project_ListCredentialScopes*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scopes
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialId | int64 (formatted integer) | ✓ | 客户端密钥ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scopes HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-credentials"></span> 获取客户端密钥 (*Config_Project_ListCredentials*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credentials
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| enable | boolean |  | 是否启用：是=true,否=false |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credentials HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-hooks"></span> 获取脚本列表 (*Config_Project_ListHooks*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| name | string |  |  |
| notTag | boolean |  |  |
| searchKey | string |  |  |
| start | int64 (formatted integer) |  | 当前页码 |
| tag | string |  |  |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-template-revisions"></span> 获取模板版本列表 (*Config_Project_ListTemplateRevisions*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-templates-not-bound"></span> 获取未绑定的模板列表 (*Config_Project_ListTemplatesNotBound*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list_not_bound
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list_not_bound HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-credential"></span> 更新客户端密钥 (*Config_Project_UpdateCredential*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 客户端密钥ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| enable | boolean |  | 是否启用：是=true,否=false |
| memo | string |  | 密钥描述 |
| name | string |  | 密钥名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id} HTTP/1.1
Content-Type: application/json

{
  "enable": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-credential-scope"></span> 更新客户端密钥关联服务规则 (*Config_Project_UpdateCredentialScope*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scope
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialId | int64 (formatted integer) | ✓ | 密钥ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| addScope | \[\][PbcrsCredentialScopeSpec](#pbcrs-credential-scope-spec) |  | 新增规则 |
| alterScope | \[\][PbcrsUpdateScopeSpec](#pbcrs-update-scope-spec) |  | 更新规则 |
| delId | []int64 (formatted integer) |  | 删除规则 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scope HTTP/1.1
Content-Type: application/json

{
  "addScope": [
    {
      "app": "",
      "envId": 0,
      "envName": "",
      "envType": "",
      "scope": ""
    }
  ],
  "alterScope": [
    {
      "app": "",
      "envId": 0,
      "id": 0,
      "scope": ""
    }
  ],
  "delId": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-hook"></span> 更新脚本 (*Config_Project_UpdateHook*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  |  |
| tags | []string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "tags": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-publish"></span> 发布指定版本 (*Config_Publish*)

```
POST /api/v1/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 全部实例上线：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组上线：分组ID，如果有值那么all必须是false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 上线说明 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "labels": [
    {}
  ],
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-push-config"></span> 配置下发 (*Config_PushConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/push
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| batchId | int64 (formatted integer) |  | 配置生成操作产生的批任务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/push HTTP/1.1
Content-Type: application/json

{
  "batchId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-service-instance"></span> 根据模块获取服务实例列表 (*Config_ServiceInstance*)

```
GET /api/v1/config/biz_id/{bizId}/service_instance/{moduleId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| moduleId | int64 (formatted integer) | ✓ | 模块ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/service_instance/{moduleId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-service-template"></span> 根据业务查询服务模板列表 (*Config_ServiceTemplate*)

```
GET /api/v1/config/biz_id/{bizId}/service_template
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/service_template HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-sync-cmdb-gse-status"></span> 同步cc和gse状态 (*Config_SyncCmdbGseStatus*)

```
POST /api/v1/config/biz_id/{bizId}/sync/cmdb_gse_status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/sync/cmdb_gse_status HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-update-config-hook"></span> 引用前后置脚本 (*Config_UpdateConfigHook*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/config_hooks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| postHookId | int64 (formatted integer) |  | 后置脚本：脚本ID |
| preHookId | int64 (formatted integer) |  | 前置脚本：脚本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/config_hooks HTTP/1.1
Content-Type: application/json

{
  "postHookId": 0,
  "preHookId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-config-template"></span> 编辑配置模板 (*Config_UpdateConfigTemplate*)

```
PUT /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| configTemplateId | int64 (formatted integer) | ✓ | 配置模版ID |
| byteSize | uint64 (formatted string) |  | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string |  | 目标平台: win、unix |
| fullPath | string |  | 文件路径 |
| highlightStyle | string |  | 高亮风格 |
| md5 | string |  | 文件md5 |
| privilege | string |  | 文件权限 |
| revisionMemo | string |  | 配置模版版本描述 |
| revisionName | string |  | 模板文件版本号 |
| sign | string |  | 文件sha256 |
| templateName | string |  | 配置模版名称 |
| user | string |  | 用户权限名 |
| userGroup | string |  | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fullPath": "",
  "highlightStyle": "",
  "md5": "",
  "privilege": "",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "templateName": "",
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-credential"></span> 更新客户端密钥 (*Config_UpdateCredential*)

```
PUT /api/v1/config/biz_id/{bizId}/credential
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| enable | boolean |  | 是否启用：是=true,否=false |
| memo | string |  | 密钥描述 |
| name | string |  | 密钥名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz_id/{bizId}/credential HTTP/1.1
Content-Type: application/json

{
  "enable": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-credential-scope"></span> 更新客户端密钥关联服务规则 (*Config_UpdateCredentialScope*)

```
PUT /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scope
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| credentialId | int64 (formatted integer) | ✓ | 密钥ID |
| addScope | \[\][PbcrsCredentialScopeSpec](#pbcrs-credential-scope-spec) |  | 新增规则 |
| alterScope | \[\][PbcrsUpdateScopeSpec](#pbcrs-update-scope-spec) |  | 更新规则 |
| delId | []int64 (formatted integer) |  | 删除规则 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scope HTTP/1.1
Content-Type: application/json

{
  "addScope": [
    {
      "app": "",
      "envId": 0,
      "envName": "",
      "envType": "",
      "scope": ""
    }
  ],
  "alterScope": [
    {
      "app": "",
      "envId": 0,
      "id": 0,
      "scope": ""
    }
  ],
  "delId": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-environment"></span> 更新环境 (*Config_UpdateEnvironment*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 环境备注 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} HTTP/1.1
Content-Type: application/json

{
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-hook"></span> 更新脚本 (*Config_UpdateHook*)

```
PUT /api/v1/config/biz/{bizId}/hooks/{hookId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| memo | string |  |  |
| tags | []string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/hooks/{hookId} HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "tags": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-kv"></span> 更新键值配置项 (*Config_UpdateKv*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| key | string | ✓ | 配置项名 |
| memo | string |  | 描述 |
| secretHidden | boolean |  | 是否隐藏值：是=true，否=false |
| secretType | string |  | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |
| value | string | ✓ | 配置项值 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key} HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "secretHidden": false,
  "secretType": "",
  "value": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-project"></span> 更新项目 (*Config_UpdateProject*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 项目备注 |
| name | string |  | 项目名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId} HTTP/1.1
Content-Type: application/json

{
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="healthz"></span> Healthz 接口 (*Healthz*)

```
GET /healthz
```

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /healthz HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="download-content"></span> 下载文件内容 (*download_content*)

```
GET /api/v1/biz/{biz_id}/content/download
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.byte_size | integer |  |
| data.md5 | string |  |
| data.sha256 | string |  |



#### 输入示例

```bash
GET /api/v1/biz/{biz_id}/content/download HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "byte_size": 0,
    "md5": "",
    "sha256": ""
  }
}
```

### <span id="get-content-download-url"></span> 获取文件内容下载URL (*get_content_download_url*)

```
GET /api/v1/biz/{biz_id}/content/download_url
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.download_url | string |  |
| data.expire_seconds | integer |  |



#### 输入示例

```bash
GET /api/v1/biz/{biz_id}/content/download_url HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "download_url": "",
    "expire_seconds": 0
  }
}
```

### <span id="get-content-metadata"></span> 获取文件内容元数据 (*get_content_metadata*)

```
GET /api/v1/biz/{biz_id}/content/metadata
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| app-id | integer | ✓ | 如果是应用配置项，则设置该应用ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.byte_size | integer |  |
| data.md5 | string |  |
| data.sha256 | string |  |



#### 输入示例

```bash
GET /api/v1/biz/{biz_id}/content/metadata HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "byte_size": 0,
    "md5": "",
    "sha256": ""
  }
}
```

### <span id="get-feature-flags"></span> 获取特性开关及资源限制配置 (*get_feature_flags*)

```
GET /api/v1/inner/feature_flags
```

根据业务ID（biz）获取该业务下的特性开关以及资源配额限制。

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz | string |  | 业务ID/业务标识 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.BIZ_VIEW | boolean | BizView 是否开启业务体验 |
| data.ENABLE_TENANT_MODE | boolean | EnableTenantMode 是否开启租户模式 |
| data.PROCESS_CONFIG_VIEW | boolean | ProcessConfigView 进程与配置管理是否可见 |
| data.RESOURCE_LIMIT | [ServiceFeatureFlags](#service-feature-flags) | ResourceLimit 业务资源限制 |
| data.TENANT_MODE | string | TenantMode 租户模式 |
| data.TRPC_GO_PLUGIN | [ServiceFeatureFlags](#service-feature-flags) | TrpcGoPlugin trpc go plugin |



#### 输入示例

```bash
GET /api/v1/inner/feature_flags HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "BIZ_VIEW": false,
    "ENABLE_TENANT_MODE": false,
    "PROCESS_CONFIG_VIEW": false,
    "RESOURCE_LIMIT": {},
    "TENANT_MODE": "",
    "TRPC_GO_PLUGIN": {}
  }
}
```

### <span id="inner-complete-multipart-upload"></span> 完成文件分块上传（内部调用） (*inner_complete_multipart_upload*)

```
POST /api/v1/inner/biz/{biz_id}/content/multipart/complete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |
| X-Bscp-Upload-Id | string | ✓ | 分块上传ID，由初始化分块上传接口返回 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.byte_size | integer |  |
| data.md5 | string |  |
| data.sha256 | string |  |



#### 输入示例

```bash
POST /api/v1/inner/biz/{biz_id}/content/multipart/complete HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "byte_size": 0,
    "md5": "",
    "sha256": ""
  }
}
```

### <span id="inner-init-multipart-upload"></span> 初始化文件分块上传（内部调用） (*inner_init_multipart_upload*)

```
POST /api/v1/inner/biz/{biz_id}/content/multipart/init
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |



#### 输入示例

```bash
POST /api/v1/inner/biz/{biz_id}/content/multipart/init HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {}
}
```

### <span id="inner-multipart-upload"></span> 分块上传文件内容（内部调用） (*inner_multipart_upload*)

```
PUT /api/v1/inner/biz/{biz_id}/content/multipart/upload
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Part-Num | integer | ✓ | 分块序号，从1开始 |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |
| X-Bscp-Upload-Id | string | ✓ | 分块上传ID，由初始化分块上传接口返回 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/inner/biz/{biz_id}/content/multipart/upload HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="inner-upload-content"></span> 上传文件内容（内部调用） (*inner_upload_content*)

```
PUT /api/v1/inner/biz/{biz_id}/content/upload
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.byte_size | integer |  |
| data.md5 | string |  |
| data.sha256 | string |  |



#### 输入示例

```bash
PUT /api/v1/inner/biz/{biz_id}/content/upload HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "byte_size": 0,
    "md5": "",
    "sha256": ""
  }
}
```

### <span id="upload-content"></span> 上传文件内容 (*upload_content*)

```
PUT /api/v1/biz/{biz_id}/content/upload
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bkapi-File-Content-Id | string | ✓ | 上传文件内容的SHA256值 |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.byte_size | integer |  |
| data.md5 | string |  |
| data.sha256 | string |  |



#### 输入示例

```bash
PUT /api/v1/biz/{biz_id}/content/upload HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "byte_size": 0,
    "md5": "",
    "sha256": ""
  }
}
```

## Models

### <span id="config-approval-callback-body"></span> ConfigApprovalCallbackBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| callbackToken | string| `string` |  | |  |  |
| ticket | [PbreleaseTicket](#pbrelease-ticket)| `PbreleaseTicket` |  | |  |  |



### <span id="config-approve-body"></span> ConfigApproveBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| publishStatus | string| `string` |  | |  |  |
| reason | string| `string` |  | |  |  |



### <span id="config-batch-delete-kv-body"></span> ConfigBatchDeleteKvBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 键值配置项ID |  |



### <span id="config-batch-upsert-config-items-body"></span> ConfigBatchUpsertConfigItemsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbcsBatchUpsertConfigItemsReqTemplateBinding](#pbcs-batch-upsert-config-items-req-template-binding)| `[]*PbcsBatchUpsertConfigItemsReqTemplateBinding` |  | |  |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| items | \[\][PbcsBatchUpsertConfigItemsReqConfigItem](#pbcs-batch-upsert-config-items-req-config-item)| `[]*PbcsBatchUpsertConfigItemsReqConfigItem` |  | |  |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| replaceAll | boolean| `bool` |  | | 是否替换全部：如果为true会覆盖已有的文件，不存在的则删除 |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="config-batch-upsert-kvs-body"></span> ConfigBatchUpsertKvsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| kvs | \[\][PbcsBatchUpsertKvsReqKv](#pbcs-batch-upsert-kvs-req-kv)| `[]*PbcsBatchUpsertKvsReqKv` |  | |  |  |
| replaceAll | boolean| `bool` |  | | 是否清空：是=true，否=false |  |



### <span id="config-check-config-body"></span> ConfigCheckConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group)| `[]*PbcinConfigTemplateGroup` |  | | 配置模版组 |  |
| operateRange | [PbprocOperateRange](#pbproc-operate-range)| `PbprocOperateRange` |  | |  |  |



### <span id="config-create-config-template-body"></span> ConfigCreateConfigTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | | 目标平台: win、unix |  |
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 高亮风格 |  |
| md5 | string| `string` |  | | 文件md5 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| revisionName | string| `string` |  | | 模板文件版本号 |  |
| sign | string| `string` |  | | 文件sha256 |  |
| templateMemo | string| `string` |  | | 配置模版描述 |  |
| templateName | string| `string` |  | | 配置模版名称 |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="config-create-credentials-body"></span> ConfigCreateCredentialsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 密钥描述 |  |
| name | string| `string` | ✓ | | 密钥名称 |  |
| scope | []string| `[]string` |  | | 暂未用到 |  |



### <span id="config-create-environment-body"></span> ConfigCreateEnvironmentBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 环境备注 |  |
| name | string| `string` |  | | 环境名称 |  |
| type | string| `string` |  | | 环境类型 |  |



### <span id="config-create-hook-body"></span> ConfigCreateHookBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` | ✓ | | 脚本内容 |  |
| memo | string| `string` |  | | 脚本描述 |  |
| name | string| `string` | ✓ | | 脚本名称 |  |
| revisionName | string| `string` | ✓ | | 版本号 |  |
| tags | []string| `[]string` |  | | 分类标签 |  |
| type | string| `string` | ✓ | | 脚本类型 |  |



### <span id="config-create-kv-body"></span> ConfigCreateKvBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| certificateExpirationDate | string| `string` |  | | 证书过期时间 |  |
| key | string| `string` | ✓ | | 配置项名 |  |
| kvType | string| `string` | ✓ | | 键值类型：(any、string、number、text、json、yaml、xml、secret) |  |
| memo | string| `string` |  | | 描述 |  |
| secretHidden | boolean| `bool` |  | | 是否隐藏值：是=true，否=false |  |
| secretType | string| `string` |  | | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |  |
| value | string| `string` | ✓ | | 配置项值 |  |



### <span id="config-create-project-body"></span> ConfigCreateProjectBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 项目备注 |  |
| name | string| `string` |  | | 项目名称 |  |



### <span id="config-create-release-body"></span> ConfigCreateReleaseBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| memo | string| `string` |  | | 版本描述 |  |
| name | string| `string` |  | | 版本名称 |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="config-generate-config-body"></span> ConfigGenerateConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group)| `[]*PbcinConfigTemplateGroup` |  | | 配置模版组 |  |
| operateRange | [PbprocOperateRange](#pbproc-operate-range)| `PbprocOperateRange` |  | |  |  |



### <span id="config-generate-release-and-publish-body"></span> ConfigGenerateReleaseAndPublishBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 全部实例上线：是=true，否=false |  |
| grayPublishMode | string| `string` |  | | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |  |
| groupName | string| `string` |  | | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |  |
| groups | []string| `[]string` |  | | 分组上线：分组ID，如果有值那么all必须是false |  |
| labels | \[\][interface{}](#interface)| `[]interface{}` |  | | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |  |
| releaseMemo | string| `string` |  | | 版本描述 |  |
| releaseName | string| `string` |  | | 服务版本名 |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="config-get-task-batch-detail-body"></span> ConfigGetTaskBatchDetailBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | CC进程ID列表 |  |
| ignoreErrorCodes | []int32 (formatted integer)| `[]int32` |  | | 需忽略的错误码列表，命中该错误码的失败任务视为成功 |  |
| instIds | []int64 (formatted integer)| `[]int64` |  | | 模块下的递增ID序号列表 |  |
| limit | int64 (formatted integer)| `int64` |  | | 限制数量 |  |
| moduleNames | []string| `[]string` |  | | 模块名称列表 |  |
| processAliases | []string| `[]string` |  | | 进程别名列表 |  |
| serviceNames | []string| `[]string` |  | | 服务名称列表 |  |
| setNames | []string| `[]string` |  | | 集群名称列表 |  |
| start | int64 (formatted integer)| `int64` |  | | 起始位置 |  |
| status | string| `string` |  | | 任务状态: INITIALIZING, RUNNING, SUCCESS, FAILURE |  |



### <span id="config-list-app-bound-tmpl-revisions-body"></span> ConfigListAppBoundTmplRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| status | []string| `[]string` |  | | 模板状态：(ADD、REVISE、DELETE、UNCHANGE) |  |
| withStatus | boolean| `bool` |  | | 为模板配置项设置文件状态：是=true，否=false |  |



### <span id="config-list-apps-by-space-rest-body"></span> ConfigListAppsBySpaceRestBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| configType | string| `string` |  | | 服务类型：文件型=file, 键值型=kv |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索条件 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| topIds | string| `string` |  | | 需要置顶ID |  |



### <span id="config-list-config-items-body"></span> ConfigListConfigItemsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| status | []string| `[]string` |  | | 文件配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |  |
| withStatus | boolean| `bool` |  | |  |  |



### <span id="config-list-config-template-body"></span> ConfigListConfigTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [PbctTemplateSearchCond](#pbct-template-search-cond)| `PbctTemplateSearchCond` |  | |  |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-config-template-revisions-body"></span> ConfigListConfigTemplateRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| latest | boolean| `bool` |  | | 只返回最新创建的版本，即生成、检查、下发实际使用的版本。为 true 时忽略 search、start、limit、all |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| withContent | boolean| `bool` |  | | 是否返回配置文件内容 |  |



### <span id="config-list-environments-body"></span> ConfigListEnvironmentsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| searchCondition | [interface{}](#interface)| `interface{}` |  | | 搜索条件: JSON 格式 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-kvs-body"></span> ConfigListKvsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| key | []string| `[]string` |  | | 查询特定的配置项名 |  |
| kvType | []string| `[]string` |  | | 键值类型：(any、string、number、text、json、yaml、xml、secret) |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| order | string| `string` |  | | 排序类型：desc |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索的值 |  |
| sort | string| `string` |  | | 排序的值，例如：key |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| status | []string| `[]string` |  | | 键值配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |  |
| topIds | []int64 (formatted integer)| `[]int64` |  | | 需要置顶ID |  |
| withStatus | boolean| `bool` |  | | 暂时未用到 |  |



### <span id="config-list-process-body"></span> ConfigListProcessBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition)| `PbprocProcessSearchCondition` |  | |  |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-process-inner-i-ps-body"></span> ConfigListProcessInnerIPsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| search | [PbprocProcessSearchCondition](#pbproc-process-search-condition)| `PbprocProcessSearchCondition` |  | |  |  |



### <span id="config-list-projects-body"></span> ConfigListProjectsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| searchCondition | [interface{}](#interface)| `interface{}` |  | | 搜索条件: JSON 格式 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-released-app-bound-tmpl-revisions-body"></span> ConfigListReleasedAppBoundTmplRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |



### <span id="config-list-released-config-items-body"></span> ConfigListReleasedConfigItemsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-released-kvs-body"></span> ConfigListReleasedKvsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| key | []string| `[]string` |  | |  |  |
| kvType | []string| `[]string` |  | |  |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| order | string| `string` |  | |  |  |
| search | [interface{}](#interface)| `interface{}` |  | |  |  |
| sort | string| `string` |  | |  |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-template-revisions-body"></span> ConfigListTemplateRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-templates-not-bound-body"></span> ConfigListTemplatesNotBoundBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-operate-delete-process-body"></span> ConfigOperateDeleteProcessBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| processId | int64 (formatted integer)| `int64` |  | | 进程ID |  |



### <span id="config-operate-process-body"></span> ConfigOperateProcessBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| operateRange | [PbprocOperateRange](#pbproc-operate-range)| `PbprocOperateRange` |  | |  |  |
| operateType | string| `string` |  | | 操作类型：start、stop、register、unregister、restart、reload、kill |  |
| processIds | []int64 (formatted integer)| `[]int64` |  | | 进程ID |  |



### <span id="config-operate-update-register-process-body"></span> ConfigOperateUpdateRegisterProcessBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| enableProcessRestart | boolean| `bool` |  | | 是否启停进程：默认为false |  |
| processId | int64 (formatted integer)| `int64` |  | | 进程ID |  |



### <span id="config-process-template-body"></span> ConfigProcessTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| processTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 进程模板ID列表 |  |



### <span id="config-publish-body"></span> ConfigPublishBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 全部实例上线：是=true，否=false |  |
| default | boolean| `bool` |  | |  |  |
| grayPublishMode | string| `string` |  | | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |  |
| groupName | string| `string` |  | | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |  |
| groups | []int64 (formatted integer)| `[]int64` |  | | 分组上线：分组ID，如果有值那么all必须是false |  |
| labels | \[\][interface{}](#interface)| `[]interface{}` |  | | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |  |
| memo | string| `string` |  | | 上线说明 |  |



### <span id="config-push-config-body"></span> ConfigPushConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 配置生成操作产生的批任务ID |  |



### <span id="config-sync-cmdb-gse-status-body"></span> ConfigSyncCmdbGseStatusBody


  

[interface{}](#interface)

### <span id="config-update-config-hook-body"></span> ConfigUpdateConfigHookBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| postHookId | int64 (formatted integer)| `int64` |  | | 后置脚本：脚本ID |  |
| preHookId | int64 (formatted integer)| `int64` |  | | 前置脚本：脚本ID |  |



### <span id="config-update-config-template-body"></span> ConfigUpdateConfigTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | | 目标平台: win、unix |  |
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 高亮风格 |  |
| md5 | string| `string` |  | | 文件md5 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| revisionMemo | string| `string` |  | | 配置模版版本描述 |  |
| revisionName | string| `string` |  | | 模板文件版本号 |  |
| sign | string| `string` |  | | 文件sha256 |  |
| templateName | string| `string` |  | | 配置模版名称 |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="config-update-credential-body"></span> ConfigUpdateCredentialBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| enable | boolean| `bool` |  | | 是否启用：是=true,否=false |  |
| memo | string| `string` |  | | 密钥描述 |  |
| name | string| `string` |  | | 密钥名称 |  |



### <span id="config-update-credential-scope-body"></span> ConfigUpdateCredentialScopeBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| addScope | \[\][PbcrsCredentialScopeSpec](#pbcrs-credential-scope-spec)| `[]*PbcrsCredentialScopeSpec` |  | | 新增规则 |  |
| alterScope | \[\][PbcrsUpdateScopeSpec](#pbcrs-update-scope-spec)| `[]*PbcrsUpdateScopeSpec` |  | | 更新规则 |  |
| delId | []int64 (formatted integer)| `[]int64` |  | | 删除规则 |  |



### <span id="config-update-environment-body"></span> ConfigUpdateEnvironmentBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 环境备注 |  |



### <span id="config-update-hook-body"></span> ConfigUpdateHookBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | |  |  |
| tags | []string| `[]string` |  | |  |  |



### <span id="config-update-kv-body"></span> ConfigUpdateKvBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 描述 |  |
| secretHidden | boolean| `bool` |  | | 是否隐藏值：是=true，否=false |  |
| secretType | string| `string` |  | | 密钥类型：(password、、certificate、secret_key、token、custom)，如果kv_type=secret必填项 |  |
| value | string| `string` | ✓ | | 配置项值 |  |



### <span id="config-update-project-body"></span> ConfigUpdateProjectBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 项目备注 |  |
| name | string| `string` |  | | 项目名称 |  |



### <span id="get-hook-info-spec-releases"></span> GetHookInfoSpecReleases


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| notReleaseId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="release-status-released-group"></span> ReleaseStatusReleasedGroup


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| edited | boolean| `bool` |  | | 是否为已编辑状态 |  |
| id | int64 (formatted integer)| `int64` |  | | 版本分组ID |  |
| mode | string| `string` |  | | 分组类型（枚举值：custom、debug、default） |  |
| name | string| `string` |  | | 服务版本分组名 |  |
| newSelector | [interface{}](#interface)| `interface{}` |  | | 修改后的分组选择器 |  |
| oldSelector | [interface{}](#interface)| `interface{}` |  | | 当前线上分组选择器 |  |
| uid | string| `string` |  | | 调试分组的实例UID |  |



### <span id="cc-resource-limit"></span> cc.ResourceLimit


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appConfigCnt | integer| `int64` |  | | AppConfigCnt 单个app下允许创建的配置数（模版+非模版），默认为2000 |  |
| maxFileSize | integer| `int64` |  | | MaxFileSize 配置文件大小上限，单位 MB，默认为200MB |  |
| maxUploadContentLength | integer| `int64` |  | | MaxUploadContentLength 最大内容长度 |  |
| tmplSetTmplCnt | integer| `int64` |  | | TmplSetTmplCnt 单个模版套餐下允许创建的模版数，默认为2000 |  |



### <span id="pbapp-app"></span> pbappApp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID：Deprecated: use space instead |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| id | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spaceId | string| `string` |  | | 业务ID |  |
| spaceName | string| `string` |  | | 业务名称 |  |
| spaceTypeId | string| `string` |  | | 业务类型ID |  |
| spaceTypeName | string| `string` |  | | 业务类型 |  |
| spec | [PbappAppSpec](#pbapp-app-spec)| `PbappAppSpec` |  | |  |  |



### <span id="pbapp-app-spec"></span> pbappAppSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| alias | string| `string` |  | | 服务别名 |  |
| approveType | string| `string` |  | | 审批类型：会签=count_sign、或签=or_sign |  |
| approver | string| `string` |  | | 审批人列表 |  |
| configType | string| `string` |  | | 服务类型：文件型=file, 键值型=kv |  |
| dataType | string| `string` |  | | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |  |
| envDisplay | string| `string` |  | | 环境显示名称 |  |
| isApprove | boolean| `bool` |  | | 是否需要审批：是=true，否=false |  |
| memo | string| `string` |  | | 服务描述 |  |
| name | string| `string` |  | | 服务名 |  |



### <span id="pbatb-app-bound-tmpl-revision-group-by-set"></span> pbatbAppBoundTmplRevisionGroupBySet


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisions | \[\][PbatbAppBoundTmplRevisionGroupBySettemplateRevisionDetail](#pbatb-app-bound-tmpl-revision-group-by-settemplate-revision-detail)| `[]*PbatbAppBoundTmplRevisionGroupBySettemplateRevisionDetail` |  | |  |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名 |  |



### <span id="pbatb-app-bound-tmpl-revision-group-by-settemplate-revision-detail"></span> pbatbAppBoundTmplRevisionGroupBySettemplate_revision_detail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileState | string| `string` |  | | 文件状态 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| isConflict | boolean| `bool` |  | | 是否冲突 |  |
| isLatest | boolean| `bool` |  | | 是否是最新版本：是=true,否=false |  |
| md5 | string| `string` |  | | 文件MD5 |  |
| name | string| `string` |  | | 模板文件名 |  |
| path | string| `string` |  | | 模板文件路径 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| signature | string| `string` |  | | 文件sha256 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| templateRevisionName | string| `string` |  | | 模板文件版本名 |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="pbatb-released-app-bound-tmpl-revision-group-by-set"></span> pbatbReleasedAppBoundTmplRevisionGroupBySet


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisions | \[\][PbatbReleasedAppBoundTmplRevisionGroupBySettemplateRevisionDetail](#pbatb-released-app-bound-tmpl-revision-group-by-settemplate-revision-detail)| `[]*PbatbReleasedAppBoundTmplRevisionGroupBySettemplateRevisionDetail` |  | |  |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名 |  |



### <span id="pbatb-released-app-bound-tmpl-revision-group-by-settemplate-revision-detail"></span> pbatbReleasedAppBoundTmplRevisionGroupBySettemplate_revision_detail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| isLatest | boolean| `bool` |  | | 是否是最新版本：是=true,否=false |  |
| md5 | string| `string` |  | | 文件md5 |  |
| name | string| `string` |  | | 模板文件名 |  |
| originByteSize | uint64 (formatted string)| `string` |  | | 源文件大小 |  |
| originSignature | string| `string` |  | | 源文件sha256 |  |
| path | string| `string` |  | | 模板文件路径 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| reviser | string| `string` |  | | 更新人 |  |
| signature | string| `string` |  | | 文件sha256 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| templateRevisionName | string| `string` |  | | 模板文件版本名 |  |
| updateAt | string| `string` |  | | 更新时间 |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="pbatb-template-binding"></span> pbatbTemplateBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisions | \[\][PbatbTemplateRevisionBinding](#pbatb-template-revision-binding)| `[]*PbatbTemplateRevisionBinding` |  | |  |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |



### <span id="pbatb-template-revision-binding"></span> pbatbTemplateRevisionBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isLatest | boolean| `bool` |  | | 是否是最新：模板文件版本ID在该模板文件中是最新的一个版本 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |



### <span id="pbbase-created-revision"></span> pbbaseCreatedRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |



### <span id="pbbase-revision"></span> pbbaseRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |
| reviser | string| `string` |  | | 更新人 |  |
| updateAt | string| `string` |  | | 更新时间 |  |



### <span id="pbci-config-item"></span> pbciConfigItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbciConfigItemAttachment](#pbci-config-item-attachment)| `PbciConfigItemAttachment` |  | |  |  |
| commitSpec | [PbcommitCommitSpec](#pbcommit-commit-spec)| `PbcommitCommitSpec` |  | |  |  |
| configItemId | int64 (formatted integer)| `int64` |  | | 文件配置项ID |  |
| fileState | string| `string` |  | | 文件配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |  |
| id | int64 (formatted integer)| `int64` |  | | 文件配置项ID |  |
| isConflict | boolean| `bool` |  | | 是否存在冲突：是=true，否=false |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbciConfigItemSpec](#pbci-config-item-spec)| `PbciConfigItemSpec` |  | |  |  |



### <span id="pbci-config-item-attachment"></span> pbciConfigItemAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |



### <span id="pbci-config-item-spec"></span> pbciConfigItemSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| charset | string| `string` |  | |  |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| memo | string| `string` |  | | 文件描述 |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |
| permission | [PbciFilePermission](#pbci-file-permission)| `PbciFilePermission` |  | |  |  |



### <span id="pbci-file-permission"></span> pbciFilePermission


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| privilege | string| `string` |  | | 文件权限 | `644` |
| user | string| `string` |  | | 用户名 |  |
| userGroup | string| `string` |  | | 用户组名 |  |



### <span id="pbcin-config-template-group"></span> pbcinConfigTemplateGroup


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | CC进程ID列表 |  |
| configTemplateId | int64 (formatted integer)| `int64` |  | | 配置模版ID |  |
| configTemplateVersionId | int64 (formatted integer)| `int64` |  | | 配置模版版本ID |  |



### <span id="pbcommit-commit-spec"></span> pbcommitCommitSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |
| contentId | int64 (formatted integer)| `int64` |  | | 文件配置项内容ID |  |
| memo | string| `string` |  | | 描述 |  |



### <span id="pbcommit-released-commit-spec"></span> pbcommitReleasedCommitSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | [PbcontentReleasedContentSpec](#pbcontent-released-content-spec)| `PbcontentReleasedContentSpec` |  | |  |  |
| contentId | int64 (formatted integer)| `int64` |  | | 文件配置项内容ID |  |
| memo | string| `string` |  | | 描述 |  |



### <span id="pbcontent-content-spec"></span> pbcontentContentSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| md5 | string| `string` |  | | 文件md5 |  |
| signature | string| `string` |  | | 文件sha256 |  |



### <span id="pbcontent-released-content-spec"></span> pbcontentReleasedContentSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| md5 | string| `string` |  | | 文件md5 |  |
| originByteSize | uint64 (formatted string)| `string` |  | | 源文件大小 |  |
| originSignature | string| `string` |  | | 源文件sha256 |  |
| signature | string| `string` |  | | 文件sha256 |  |



### <span id="pbcredential-credential-attachment"></span> pbcredentialCredentialAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbcredential-credential-list"></span> pbcredentialCredentialList


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbcredentialCredentialAttachment](#pbcredential-credential-attachment)| `PbcredentialCredentialAttachment` |  | |  |  |
| credentialScopes | []string| `[]string` |  | | 关联规则 |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端密钥ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbcredentialCredentialSpec](#pbcredential-credential-spec)| `PbcredentialCredentialSpec` |  | |  |  |



### <span id="pbcredential-credential-spec"></span> pbcredentialCredentialSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| credentialType | string| `string` |  | | 凭证类型：(bearToken) |  |
| enable | boolean| `bool` |  | | 是否启用：是=true，否=false |  |
| encAlgorithm | string| `string` |  | | enc算法 |  |
| encCredential | string| `string` |  | | enc凭证 |  |
| memo | string| `string` |  | | 密钥说明 |  |
| name | string| `string` |  | | 密钥名称 |  |



### <span id="pbcrs-credential-scope-attachment"></span> pbcrsCredentialScopeAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| credentialId | int64 (formatted integer)| `int64` |  | | 客户端密钥ID |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbcrs-credential-scope-list"></span> pbcrsCredentialScopeList


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbcrsCredentialScopeAttachment](#pbcrs-credential-scope-attachment)| `PbcrsCredentialScopeAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端密钥关联服务ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbcrsCredentialScopeSpec](#pbcrs-credential-scope-spec)| `PbcrsCredentialScopeSpec` |  | |  |  |



### <span id="pbcrs-credential-scope-spec"></span> pbcrsCredentialScopeSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| app | string| `string` |  | | 服务名称 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| envName | string| `string` |  | | 环境名称 |  |
| envType | string| `string` |  | | 环境类型 |  |
| scope | string| `string` |  | | 关联规则 |  |



### <span id="pbcrs-update-scope-spec"></span> pbcrsUpdateScopeSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| app | string| `string` |  | | 服务名称 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端密钥关联服务ID |  |
| scope | string| `string` |  | | 关联规则 |  |



### <span id="pbcs-approval-callback-resp"></span> pbcsApprovalCallbackResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| message | string| `string` |  | | 消息 |  |
| result | boolean| `bool` |  | | 结果 |  |



### <span id="pbcs-approve-resp"></span> pbcsApproveResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| code | int32 (formatted integer)| `int32` |  | |  |  |
| haveCredentials | boolean| `bool` |  | |  |  |
| havePull | boolean| `bool` |  | |  |  |
| message | string| `string` |  | |  |  |



### <span id="pbcs-batch-delete-resp"></span> pbcsBatchDeleteResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| failedIds | []int64 (formatted integer)| `[]int64` |  | | 操作失败的ID |  |
| successfulIds | []int64 (formatted integer)| `[]int64` |  | | 操作成功的ID |  |



### <span id="pbcs-batch-upsert-config-items-req-config-item"></span> pbcsBatchUpsertConfigItemsReqConfigItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| md5 | string| `string` |  | | 文件md5 |  |
| memo | string| `string` |  | | 文件描述 |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| sign | string| `string` |  | | 文件sha256 |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="pbcs-batch-upsert-config-items-req-template-binding"></span> pbcsBatchUpsertConfigItemsReqTemplateBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateBinding | [PbatbTemplateBinding](#pbatb-template-binding)| `PbatbTemplateBinding` |  | |  |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbcs-batch-upsert-config-items-resp"></span> pbcsBatchUpsertConfigItemsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 文件配置项ID |  |



### <span id="pbcs-batch-upsert-kvs-req-kv"></span> pbcsBatchUpsertKvsReqKv


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| certificateExpirationDate | string| `string` |  | | 证书过期时间 |  |
| key | string| `string` |  | | 配置项名 |  |
| kvType | string| `string` |  | | 键值类型：(any、string、number、text、json、yaml、xml、secret) |  |
| memo | string| `string` |  | | 描述 |  |
| secretHidden | boolean| `bool` |  | | 是否隐藏值：是=true，否=false |  |
| secretType | string| `string` |  | | 密钥类型：(password、、certificate、secret_key、token、custom) |  |
| value | string| `string` |  | | 配置项值 |  |



### <span id="pbcs-batch-upsert-kvs-resp"></span> pbcsBatchUpsertKvsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 键值配置项ID |  |



### <span id="pbcs-bind-process-instance-resp"></span> pbcsBindProcessInstanceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 配置模版ID |  |



### <span id="pbcs-biz-topo-resp"></span> pbcsBizTopoResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizTopoNodes | \[\][PbctBizTopoNode](#pbct-biz-topo-node)| `[]*PbctBizTopoNode` |  | |  |  |



### <span id="pbcs-check-config-resp"></span> pbcsCheckConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 批任务ID |  |



### <span id="pbcs-check-credential-name-resp"></span> pbcsCheckCredentialNameResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exist | boolean| `bool` |  | | 是否存在：是=true,否=false |  |



### <span id="pbcs-cmdb-gse-status-resp"></span> pbcsCmdbGseStatusResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| lastSyncTime | date-time (formatted string)| `strfmt.DateTime` |  | | 最近一次同步时间 |  |
| status | string| `string` |  | | 同步状态 |  |



### <span id="pbcs-config-bind-process-instance-body"></span> pbcsConfigBindProcessInstanceBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 配置模版关联的CC进程实例ID列表 |  |
| ccTemplateProcessIds | []int64 (formatted integer)| `[]int64` |  | | 配置模版关联的CC模板进程ID列表 |  |



### <span id="pbcs-config-template-variable-resp"></span> pbcsConfigTemplateVariableResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateVariables | \[\][PbctConfigTemplateVariable](#pbct-config-template-variable)| `[]*PbctConfigTemplateVariable` |  | |  |  |



### <span id="pbcs-create-config-template-resp"></span> pbcsCreateConfigTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 配置模版ID |  |



### <span id="pbcs-create-credential-resp"></span> pbcsCreateCredentialResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 客户端密钥ID |  |



### <span id="pbcs-create-environment-resp"></span> pbcsCreateEnvironmentResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 环境ID |  |



### <span id="pbcs-create-hook-resp"></span> pbcsCreateHookResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 脚本ID |  |



### <span id="pbcs-create-kv-resp"></span> pbcsCreateKvResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 键值配置项ID |  |



### <span id="pbcs-create-project-resp"></span> pbcsCreateProjectResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbcs-create-release-resp"></span> pbcsCreateReleaseResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 生成配置服务版本ID |  |



### <span id="pbcs-delete-config-template-resp"></span> pbcsDeleteConfigTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-delete-environment-resp"></span> pbcsDeleteEnvironmentResp


  

[interface{}](#interface)

### <span id="pbcs-delete-hook-resp"></span> pbcsDeleteHookResp


  

[interface{}](#interface)

### <span id="pbcs-delete-kv-resp"></span> pbcsDeleteKvResp


  

[interface{}](#interface)

### <span id="pbcs-delete-project-resp"></span> pbcsDeleteProjectResp


  

[interface{}](#interface)

### <span id="pbcs-generate-config-resp"></span> pbcsGenerateConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 批任务ID |  |



### <span id="pbcs-get-config-item-resp"></span> pbcsGetConfigItemResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configItem | [PbciConfigItem](#pbci-config-item)| `PbciConfigItem` |  | |  |  |
| content | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |



### <span id="pbcs-get-config-template-resp"></span> pbcsGetConfigTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindTemplate | [PbctBindTemplate](#pbct-bind-template)| `PbctBindTemplate` |  | |  |  |



### <span id="pbcs-get-environment-resp"></span> pbcsGetEnvironmentResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbenvironmentEnvironmentAttachment](#pbenvironment-environment-attachment)| `PbenvironmentEnvironmentAttachment` |  | | 环境附件 |  |
| id | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| spec | [PbenvironmentEnvironmentSpec](#pbenvironment-environment-spec)| `PbenvironmentEnvironmentSpec` |  | | 环境规格 |  |



### <span id="pbcs-get-hook-info-spec"></span> pbcsGetHookInfoSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 脚本描述 |  |
| name | string| `string` |  | | 脚本名 |  |
| releases | [GetHookInfoSpecReleases](#get-hook-info-spec-releases)| `GetHookInfoSpecReleases` |  | |  |  |
| tags | []string| `[]string` |  | | 脚本标签 |  |
| type | string| `string` |  | | 脚本类型：(shell、python、bat、powershell) |  |



### <span id="pbcs-get-hook-resp"></span> pbcsGetHookResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbhookHookAttachment](#pbhook-hook-attachment)| `PbhookHookAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 脚本ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbcsGetHookInfoSpec](#pbcs-get-hook-info-spec)| `PbcsGetHookInfoSpec` |  | |  |  |



### <span id="pbcs-get-process-config-view-resp"></span> pbcsGetProcessConfigViewResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| enabled | boolean| `bool` |  | |  |  |



### <span id="pbcs-get-process-instance-topo-resp"></span> pbcsGetProcessInstanceTopoResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizTopoNodes | \[\][PbctBizTopoNode](#pbct-biz-topo-node)| `[]*PbctBizTopoNode` |  | |  |  |



### <span id="pbcs-get-project-resp"></span> pbcsGetProjectResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbprojectProjectAttachment](#pbproject-project-attachment)| `PbprojectProjectAttachment` |  | | 项目附件 |  |
| id | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| spec | [PbprojectProjectSpec](#pbproject-project-spec)| `PbprojectProjectSpec` |  | | 项目规格 |  |



### <span id="pbcs-get-release-hook-resp"></span> pbcsGetReleaseHookResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| postHook | [PbcsGetReleaseHookRespHook](#pbcs-get-release-hook-resp-hook)| `PbcsGetReleaseHookRespHook` |  | |  |  |
| preHook | [PbcsGetReleaseHookRespHook](#pbcs-get-release-hook-resp-hook)| `PbcsGetReleaseHookRespHook` |  | |  |  |



### <span id="pbcs-get-release-hook-resp-hook"></span> pbcsGetReleaseHookRespHook


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` |  | |  |  |
| hookId | int64 (formatted integer)| `int64` |  | | 脚本ID |  |
| hookName | string| `string` |  | |  |  |
| hookRevisionId | int64 (formatted integer)| `int64` |  | |  |  |
| hookRevisionName | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |



### <span id="pbcs-get-released-config-item-resp"></span> pbcsGetReleasedConfigItemResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configItem | [PbrciReleasedConfigItem](#pbrci-released-config-item)| `PbrciReleasedConfigItem` |  | |  |  |



### <span id="pbcs-get-released-kv-resp"></span> pbcsGetReleasedKvResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| kv | [PbrkvReleasedKv](#pbrkv-released-kv)| `PbrkvReleasedKv` |  | |  |  |



### <span id="pbcs-get-task-batch-detail-resp"></span> pbcsGetTaskBatchDetailResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 任务总数 |  |
| filterOptions | [PbtbTaskDetailFilterOptions](#pbtb-task-detail-filter-options)| `PbtbTaskDetailFilterOptions` |  | | 任务详情过滤选项 |  |
| statistics | \[\][PbtbTaskStatusStatItem](#pbtb-task-status-stat-item)| `[]*PbtbTaskStatusStatItem` |  | | 状态统计列表 |  |
| taskBatch | [PbtbTaskBatch](#pbtb-task-batch)| `PbtbTaskBatch` |  | | 任务批次信息 |  |
| tasks | \[\][PbtbTaskDetail](#pbtb-task-detail)| `[]*PbtbTaskDetail` |  | | 任务详情列表 |  |



### <span id="pbcs-list-app-bound-tmpl-revisions-resp"></span> pbcsListAppBoundTmplRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatbAppBoundTmplRevisionGroupBySet](#pbatb-app-bound-tmpl-revision-group-by-set)| `[]*PbatbAppBoundTmplRevisionGroupBySet` |  | |  |  |



### <span id="pbcs-list-apps-resp"></span> pbcsListAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbappApp](#pbapp-app)| `[]*PbappApp` |  | |  |  |
| fileAppsCount | int64 (formatted integer)| `int64` |  | | 文件型服务总数 |  |
| kvAppsCount | int64 (formatted integer)| `int64` |  | | 键值型服务总数 |  |



### <span id="pbcs-list-config-items-resp"></span> pbcsListConfigItemsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| conflictNumber | int64 (formatted integer)| `int64` |  | |  |  |
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbciConfigItem](#pbci-config-item)| `[]*PbciConfigItem` |  | |  |  |
| totalQuantity | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-list-config-template-resp"></span> pbcsListConfigTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbctConfigTemplate](#pbct-config-template)| `[]*PbctConfigTemplate` |  | |  |  |
| templateSet | [PbcsListConfigTemplateRespItem](#pbcs-list-config-template-resp-item)| `PbcsListConfigTemplateRespItem` |  | |  |  |
| templateSpace | [PbcsListConfigTemplateRespItem](#pbcs-list-config-template-resp-item)| `PbcsListConfigTemplateRespItem` |  | |  |  |



### <span id="pbcs-list-config-template-resp-item"></span> pbcsListConfigTemplateRespItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |



### <span id="pbcs-list-config-template-revisions-resp"></span> pbcsListConfigTemplateRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtrTemplateRevision](#pbtr-template-revision)| `[]*PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-credential-scopes-resp"></span> pbcsListCredentialScopesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcrsCredentialScopeList](#pbcrs-credential-scope-list)| `[]*PbcrsCredentialScopeList` |  | |  |  |



### <span id="pbcs-list-credentials-resp"></span> pbcsListCredentialsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcredentialCredentialList](#pbcredential-credential-list)| `[]*PbcredentialCredentialList` |  | |  |  |



### <span id="pbcs-list-environments-resp"></span> pbcsListEnvironmentsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| devEnvironments | \[\][PbenvironmentEnvironment](#pbenvironment-environment)| `[]*PbenvironmentEnvironment` |  | | 开发环境列表 |  |
| prodEnvironments | \[\][PbenvironmentEnvironment](#pbenvironment-environment)| `[]*PbenvironmentEnvironment` |  | | 生产环境列表 |  |
| stagingEnvironments | \[\][PbenvironmentEnvironment](#pbenvironment-environment)| `[]*PbenvironmentEnvironment` |  | | 预发布环境列表 |  |
| testEnvironments | \[\][PbenvironmentEnvironment](#pbenvironment-environment)| `[]*PbenvironmentEnvironment` |  | | 测试环境列表 |  |



### <span id="pbcs-list-hooks-resp"></span> pbcsListHooksResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcsListHooksRespDetail](#pbcs-list-hooks-resp-detail)| `[]*PbcsListHooksRespDetail` |  | |  |  |
| exclusionCount | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-list-hooks-resp-detail"></span> pbcsListHooksRespDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundNum | int64 (formatted integer)| `int64` |  | |  |  |
| confirmDelete | boolean| `bool` |  | |  |  |
| hook | [PbhookHook](#pbhook-hook)| `PbhookHook` |  | |  |  |
| publishedRevisionId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-list-kvs-resp"></span> pbcsListKvsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbkvKv](#pbkv-kv)| `[]*PbkvKv` |  | |  |  |
| exclusionCount | int64 (formatted integer)| `int64` |  | | 排除删除后的数量 |  |
| isCertExpired | boolean| `bool` |  | | 是否有证书过期：是=true，否=false |  |



### <span id="pbcs-list-process-inner-i-ps-resp"></span> pbcsListProcessInnerIPsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ips | []string| `[]string` |  | | 去重后的内网IP列表 |  |



### <span id="pbcs-list-process-resp"></span> pbcsListProcessResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| cmdbProcessConfigUrl | string| `string` |  | |  |  |
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| filterOptions | [PbprocFilterOptions](#pbproc-filter-options)| `PbprocFilterOptions` |  | |  |  |
| process | \[\][PbprocProcess](#pbproc-process)| `[]*PbprocProcess` |  | | 进程列表 |  |



### <span id="pbcs-list-projects-resp"></span> pbcsListProjectsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| projects | \[\][PbprojectProject](#pbproject-project)| `[]*PbprojectProject` |  | |  |  |



### <span id="pbcs-list-released-app-bound-tmpl-revisions-resp"></span> pbcsListReleasedAppBoundTmplRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatbReleasedAppBoundTmplRevisionGroupBySet](#pbatb-released-app-bound-tmpl-revision-group-by-set)| `[]*PbatbReleasedAppBoundTmplRevisionGroupBySet` |  | |  |  |



### <span id="pbcs-list-released-config-items-resp"></span> pbcsListReleasedConfigItemsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbrciReleasedConfigItem](#pbrci-released-config-item)| `[]*PbrciReleasedConfigItem` |  | |  |  |



### <span id="pbcs-list-released-kvs-resp"></span> pbcsListReleasedKvsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbrkvReleasedKv](#pbrkv-released-kv)| `[]*PbrkvReleasedKv` |  | |  |  |



### <span id="pbcs-list-releases-resp"></span> pbcsListReleasesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbreleaseRelease](#pbrelease-release)| `[]*PbreleaseRelease` |  | |  |  |



### <span id="pbcs-list-template-revisions-resp"></span> pbcsListTemplateRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtrTemplateRevision](#pbtr-template-revision)| `[]*PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-templates-not-bound-resp"></span> pbcsListTemplatesNotBoundResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtemplateTemplate](#pbtemplate-template)| `[]*PbtemplateTemplate` |  | |  |  |



### <span id="pbcs-operate-process-resp"></span> pbcsOperateProcessResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchID | int64 (formatted integer)| `int64` |  | | 批任务ID |  |



### <span id="pbcs-preview-bind-process-instance-resp"></span> pbcsPreviewBindProcessInstanceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| instanceProcesses | \[\][PbctBindProcessInstance](#pbct-bind-process-instance)| `[]*PbctBindProcessInstance` |  | |  |  |
| templateProcesses | \[\][PbctBindProcessInstance](#pbct-bind-process-instance)| `[]*PbctBindProcessInstance` |  | |  |  |



### <span id="pbcs-process-instance-resp"></span> pbcsProcessInstanceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| processInstances | \[\][PbctListProcessInstance](#pbct-list-process-instance)| `[]*PbctListProcessInstance` |  | |  |  |



### <span id="pbcs-process-template-resp"></span> pbcsProcessTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| processTemplates | \[\][PbctProcTemplate](#pbct-proc-template)| `[]*PbctProcTemplate` |  | |  |  |



### <span id="pbcs-publish-resp"></span> pbcsPublishResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| haveCredentials | boolean| `bool` |  | | 是否有关联密钥 |  |
| havePull | boolean| `bool` |  | | 是否被客户端拉取过 |  |
| id | int64 (formatted integer)| `int64` |  | | 版本发布后的ID |  |



### <span id="pbcs-push-config-resp"></span> pbcsPushConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 批任务ID |  |



### <span id="pbcs-service-instance-resp"></span> pbcsServiceInstanceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| serviceInstances | \[\][PbctServiceInstanceInfo](#pbct-service-instance-info)| `[]*PbctServiceInstanceInfo` |  | |  |  |



### <span id="pbcs-service-template-resp"></span> pbcsServiceTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| serviceTemplates | \[\][PbctServiceTemplate](#pbct-service-template)| `[]*PbctServiceTemplate` |  | |  |  |



### <span id="pbcs-sync-cmdb-gse-status-resp"></span> pbcsSyncCmdbGseStatusResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| taskId | string| `string` |  | |  |  |



### <span id="pbcs-update-config-hook-resp"></span> pbcsUpdateConfigHookResp


  

[interface{}](#interface)

### <span id="pbcs-update-config-template-resp"></span> pbcsUpdateConfigTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-update-credential-scope-resp"></span> pbcsUpdateCredentialScopeResp


  

[interface{}](#interface)

### <span id="pbcs-update-credentials-resp"></span> pbcsUpdateCredentialsResp


  

[interface{}](#interface)

### <span id="pbcs-update-environment-resp"></span> pbcsUpdateEnvironmentResp


  

[interface{}](#interface)

### <span id="pbcs-update-hook-resp"></span> pbcsUpdateHookResp


  

[interface{}](#interface)

### <span id="pbcs-update-kv-resp"></span> pbcsUpdateKvResp


  

[interface{}](#interface)

### <span id="pbcs-update-project-resp"></span> pbcsUpdateProjectResp


  

[interface{}](#interface)

### <span id="pbct-bind-process-instance"></span> pbctBindProcessInstance


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |
| processName | string| `string` |  | |  |  |



### <span id="pbct-bind-template"></span> pbctBindTemplate


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 关联cc中未通过服务模板创建的进程实例ID |  |
| ccTemplateProcessIds | []int64 (formatted integer)| `[]int64` |  | | 关联cc服务模版下的模板进程ID |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 高亮风格 |  |
| md5 | string| `string` |  | | 文件md5 |  |
| privilege | string| `string` |  | | 文件权限 |  |
| revisionName | string| `string` |  | | 模板文件版本号 |  |
| sign | string| `string` |  | | 文件sha256 |  |
| templateMemo | string| `string` |  | | 配置模版描述 |  |
| templateName | string| `string` |  | | 配置模版名称 |  |
| templateSetName | string| `string` |  | | 模板套餐名称 |  |
| templateSpaceName | string| `string` |  | | 模板空间名称 |  |
| user | string| `string` |  | | 用户权限名 |  |
| userGroup | string| `string` |  | | 用户组权限名 |  |



### <span id="pbct-biz-topo-node"></span> pbctBizTopoNode


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bkInstId | int64 (formatted integer)| `int64` |  | |  |  |
| bkInstName | string| `string` |  | |  |  |
| bkObjIcon | string| `string` |  | |  |  |
| bkObjId | string| `string` |  | |  |  |
| bkObjName | string| `string` |  | |  |  |
| child | \[\][interface{}](#interface)| `[]interface{}` |  | |  |  |
| default | int64 (formatted integer)| `int64` |  | |  |  |
| processCount | int64 (formatted integer)| `int64` |  | |  |  |
| processTemplateIds | []int64 (formatted integer)| `[]int64` |  | |  |  |
| serviceTemplateId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbct-config-template"></span> pbctConfigTemplate


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbctConfigTemplateAttachment](#pbct-config-template-attachment)| `PbctConfigTemplateAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 配置模板ID |  |
| isConfigReleased | boolean| `bool` |  | |  |  |
| isProcBound | boolean| `bool` |  | |  |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbctConfigTemplateSpec](#pbct-config-template-spec)| `PbctConfigTemplateSpec` |  | |  |  |



### <span id="pbct-config-template-attachment"></span> pbctConfigTemplateAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 关联cc中未通过服务模板创建的进程实例ID |  |
| ccTemplateProcessIds | []int64 (formatted integer)| `[]int64` |  | | 关联cc服务模版下的模板进程ID |  |
| templateId | int64 (formatted integer)| `int64` |  | | 关联的模板ID |  |
| tenantId | string| `string` |  | | 租户ID |  |



### <span id="pbct-config-template-spec"></span> pbctConfigTemplateSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 语法高亮 |  |
| templateName | string| `string` |  | | 配置模版名称 |  |



### <span id="pbct-config-template-variable"></span> pbctConfigTemplateVariable


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| key | string| `string` |  | | 变量键 |  |
| value | string| `string` |  | | 变量值 |  |



### <span id="pbct-list-process-instance"></span> pbctListProcessInstance


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| property | [PbctProcessInfo](#pbct-process-info)| `PbctProcessInfo` |  | |  |  |
| relation | [PbctRelation](#pbct-relation)| `PbctRelation` |  | |  |  |



### <span id="pbct-proc-template"></span> pbctProcTemplate


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bkBizId | int64 (formatted integer)| `int64` |  | |  |  |
| bkProcessName | string| `string` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| serviceTemplateId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbct-process-info"></span> pbctProcessInfo


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bkFuncName | string| `string` |  | |  |  |
| bkProcessId | int32 (formatted integer)| `int32` |  | |  |  |
| bkProcessName | string| `string` |  | |  |  |



### <span id="pbct-relation"></span> pbctRelation


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bkBizId | int32 (formatted integer)| `int32` |  | |  |  |
| bkHostId | int32 (formatted integer)| `int32` |  | |  |  |
| bkProcessId | int32 (formatted integer)| `int32` |  | |  |  |
| bkSupplierAccount | string| `string` |  | |  |  |
| processTemplateId | int32 (formatted integer)| `int32` |  | |  |  |
| serviceInstanceId | int32 (formatted integer)| `int32` |  | |  |  |



### <span id="pbct-service-instance-info"></span> pbctServiceInstanceInfo


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int32 (formatted integer)| `int32` |  | |  |  |
| name | string| `string` |  | |  |  |
| processCount | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbct-service-template"></span> pbctServiceTemplate


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |
| processCount | int64 (formatted integer)| `int64` |  | |  |  |
| processTemplateIds | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="pbct-template-search-cond"></span> pbctTemplateSearchCond


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| fileName | string| `string` |  | |  |  |
| reviser | string| `string` |  | |  |  |
| templateId | []int64 (formatted integer)| `[]int64` |  | |  |  |
| templateName | string| `string` |  | |  |  |



### <span id="pbenvironment-environment"></span> pbenvironmentEnvironment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbenvironmentEnvironmentAttachment](#pbenvironment-environment-attachment)| `PbenvironmentEnvironmentAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbenvironmentEnvironmentSpec](#pbenvironment-environment-spec)| `PbenvironmentEnvironmentSpec` |  | |  |  |



### <span id="pbenvironment-environment-attachment"></span> pbenvironmentEnvironmentAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| tenantId | string| `string` |  | | 租户ID |  |



### <span id="pbenvironment-environment-spec"></span> pbenvironmentEnvironmentSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appCount | int64 (formatted integer)| `int64` |  | | 服务总数 |  |
| displayOrder | int64 (formatted integer)| `int64` |  | | 环境排序 |  |
| memo | string| `string` |  | | 环境描述 |  |
| name | string| `string` |  | | 环境名称 |  |
| protected | boolean| `bool` |  | | 是否保护: true-保护, false-不保护 |  |
| type | string| `string` |  | | 环境类型 |  |



### <span id="pbgroup-group"></span> pbgroupGroup


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbgroupGroupAttachment](#pbgroup-group-attachment)| `PbgroupGroupAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 分组ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbgroupGroupSpec](#pbgroup-group-spec)| `PbgroupGroupSpec` |  | |  |  |



### <span id="pbgroup-group-attachment"></span> pbgroupGroupAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbgroup-group-spec"></span> pbgroupGroupSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindApps | []int64 (formatted integer)| `[]int64` |  | | 绑定的服务 |  |
| mode | string| `string` |  | |  |  |
| name | string| `string` |  | | 分组名 |  |
| public | boolean| `bool` |  | `true`| 服务可见范围，公开=true，指定服务=false |  |
| selector | [interface{}](#interface)| `interface{}` |  | |  |  |
| uid | string| `string` |  | |  |  |



### <span id="pbhook-hook"></span> pbhookHook


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbhookHookAttachment](#pbhook-hook-attachment)| `PbhookHookAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 脚本ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbhookHookSpec](#pbhook-hook-spec)| `PbhookHookSpec` |  | |  |  |



### <span id="pbhook-hook-attachment"></span> pbhookHookAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbhook-hook-spec"></span> pbhookHookSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` |  | | 脚本内容 |  |
| memo | string| `string` |  | | 脚本描述 |  |
| name | string| `string` |  | | 脚本名称 |  |
| revisionName | string| `string` |  | | 脚本版本号 |  |
| tags | []string| `[]string` |  | | 脚本标签 |  |
| type | string| `string` |  | | 脚本类型：(shell、python、bat、powershell) |  |



### <span id="pbkv-kv"></span> pbkvKv


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbkvKvAttachment](#pbkv-kv-attachment)| `PbkvKvAttachment` |  | |  |  |
| contentSpec | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 键值配置项ID |  |
| kvState | string| `string` |  | | 键值配置项状态：(ADD、DELETE、REVISE、UNCHANGE) |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbkvKvSpec](#pbkv-kv-spec)| `PbkvKvSpec` |  | |  |  |



### <span id="pbkv-kv-attachment"></span> pbkvKvAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |



### <span id="pbkv-kv-spec"></span> pbkvKvSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| certificateExpirationDate | string| `string` |  | | 证书过期时间 |  |
| key | string| `string` |  | | 配置项名 |  |
| kvType | string| `string` |  | | 键值类型：(any、string、number、text、json、yaml、xml、secret) |  |
| memo | string| `string` |  | | 描述 |  |
| secretHidden | boolean| `bool` |  | | 是否隐藏值：是=true，否=false |  |
| secretType | string| `string` |  | | 密钥类型：(password、、certificate、secret_key、token、custom) |  |
| value | string| `string` |  | | 配置项值 |  |



### <span id="pbpi-proc-inst"></span> pbpiProcInst


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbpiProcInstAttachment](#pbpi-proc-inst-attachment)| `PbpiProcInstAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 进程实例ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbpiProcInstSpec](#pbpi-proc-inst-spec)| `PbpiProcInstSpec` |  | |  |  |



### <span id="pbpi-proc-inst-attachment"></span> pbpiProcInstAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| ccProcessId | int64 (formatted integer)| `int64` |  | | cc进程ID |  |
| processId | int64 (formatted integer)| `int64` |  | | 进程管理ID |  |
| tenantId | string| `string` |  | | 租户ID |  |



### <span id="pbpi-proc-inst-spec"></span> pbpiProcInstSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| actions | map of boolean| `map[string]bool` |  | | 展示操作按钮是否可以操作(key可以是unregister,stop) |  |
| hostInstSeq | int64 (formatted integer)| `int64` |  | | HostInstSeq |  |
| managedStatus | string| `string` |  | | 托管状态:managed,unmanaged |  |
| moduleInstSeq | int64 (formatted integer)| `int64` |  | | ModuleInstSeq |  |
| name | string| `string` |  | |  |  |
| status | string| `string` |  | | 进程状态:running,stopped |  |
| statusUpdatedAt | date-time (formatted string)| `strfmt.DateTime` |  | | 状态更新时间 |  |



### <span id="pbproc-action-availability"></span> pbprocActionAvailability


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| enabled | boolean| `bool` |  | |  |  |
| reason | string| `string` |  | |  |  |



### <span id="pbproc-expression-scope"></span> pbprocExpressionScope


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| moduleName | string| `string` |  | | 模块名称表达式 |  |
| processAlias | string| `string` |  | | 进程别名表达式 |  |
| processId | string| `string` |  | | CC进程ID表达式(支持切片) |  |
| serviceName | string| `string` |  | | 服务实例名称表达式 |  |
| setName | string| `string` |  | | 集群名称表达式 |  |



### <span id="pbproc-filter-options"></span> pbprocFilterOptions


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccSyncStatuses | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | cc同步状态 |  |
| innerIps | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 内网IP |  |
| managedStatuses | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 托管状态 |  |
| processStatuses | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 进程状态 |  |



### <span id="pbproc-operate-range"></span> pbprocOperateRange


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 配置模版ID列表 |  |
| environment | string| `string` |  | | 环境类型(1:测试 2: 体验 3: 正式) |  |
| expressionScope | [PbprocExpressionScope](#pbproc-expression-scope)| `PbprocExpressionScope` |  | | 表达式范围 |  |



### <span id="pbproc-process"></span> pbprocProcess


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbprocProcessAttachment](#pbproc-process-attachment)| `PbprocProcessAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 进程管理ID |  |
| procInst | \[\][PbpiProcInst](#pbpi-proc-inst)| `[]*PbpiProcInst` |  | | 进程实例 |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbprocProcessSpec](#pbproc-process-spec)| `PbprocProcessSpec` |  | |  |  |



### <span id="pbproc-process-attachment"></span> pbprocProcessAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| agentId | string| `string` |  | | agent_id |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| ccProcessId | int64 (formatted integer)| `int64` |  | | cc进程ID |  |
| cloudId | int64 (formatted integer)| `int64` |  | | cloud_id |  |
| hostId | int64 (formatted integer)| `int64` |  | | 主机ID |  |
| moduleId | int64 (formatted integer)| `int64` |  | | 模块ID |  |
| processTemplateId | int64 (formatted integer)| `int64` |  | | 进程模板ID |  |
| serviceInstanceId | int64 (formatted integer)| `int64` |  | | 服务实例ID |  |
| setId | int64 (formatted integer)| `int64` |  | | 集群ID |  |
| tenantId | string| `string` |  | | 租户ID |  |



### <span id="pbproc-process-search-condition"></span> pbprocProcessSearchCondition


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 进程ID |  |
| ccSyncStatuses | []string| `[]string` |  | | cc同步状态 |  |
| environment | string| `string` |  | | 环境 |  |
| expressionScope | [PbprocExpressionScope](#pbproc-expression-scope)| `PbprocExpressionScope` |  | | 表达式范围(附加过滤) |  |
| innerIps | []string| `[]string` |  | | 内网IP |  |
| managedStatuses | []string| `[]string` |  | | 托管状态 |  |
| modules | []string| `[]string` |  | | 模块名称 |  |
| processAliases | []string| `[]string` |  | | 进程别名 |  |
| processStatuses | []string| `[]string` |  | | 进程状态 |  |
| processTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 进程模板ID |  |
| serviceInstances | []string| `[]string` |  | | 服务名称 |  |
| sets | []string| `[]string` |  | | 集群名称 |  |



### <span id="pbproc-process-spec"></span> pbprocProcessSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| actions | map of [PbprocActionAvailability](#pbproc-action-availability)| `map[string]PbprocActionAvailability` |  | | 展示操作按钮是否可以操作(key可以是register,unregister,start,stop,restart,reload,kill,pull) |  |
| agentStatus | string| `string` |  | | Agent状态 |  |
| alias | string| `string` |  | | 进程别名 |  |
| bindTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 绑定模板ID |  |
| ccSyncStatus | string| `string` |  | | cc同步状态:synced,deleted,updated |  |
| environment | string| `string` |  | | 环境类型(1:测试, 2:体验, 3:正式) |  |
| innerIp | string| `string` |  | | 内网IP |  |
| managedStatus | string| `string` |  | | 托管状态:managed,unmanaged |  |
| moduleName | string| `string` |  | | 模块 |  |
| newAlias | string| `string` |  | | 新进程别名 |  |
| osType | string| `string` |  | | 操作系统类型 |  |
| prevData | string| `string` |  | | 上一次同步的数据 |  |
| procNum | int64 (formatted integer)| `int64` |  | | 进程数量 |  |
| processConfigViewUrl | string| `string` |  | | 查看进程配置的url |  |
| processStateSyncedAt | date-time (formatted string)| `strfmt.DateTime` |  | | 进程状态同步时间 |  |
| serviceName | string| `string` |  | | 服务实例名称 |  |
| setName | string| `string` |  | | 集群 |  |
| sourceData | string| `string` |  | | 本次同步的数据 |  |
| status | string| `string` |  | | 进程状态:running,stopped |  |



### <span id="pbproject-project"></span> pbprojectProject


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbprojectProjectAttachment](#pbproject-project-attachment)| `PbprojectProjectAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbprojectProjectSpec](#pbproject-project-spec)| `PbprojectProjectSpec` |  | |  |  |



### <span id="pbproject-project-attachment"></span> pbprojectProjectAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| tenantId | string| `string` |  | | 租户ID |  |



### <span id="pbproject-project-spec"></span> pbprojectProjectSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appCount | int64 (formatted integer)| `int64` |  | | 服务总数 |  |
| envCount | int64 (formatted integer)| `int64` |  | | 环境数 |  |
| isDefault | boolean| `bool` |  | | 是否默认：true-是，false-否 |  |
| key | string| `string` |  | | 项目标识 |  |
| memo | string| `string` |  | | 项目描述 |  |
| name | string| `string` |  | | 项目名称 |  |
| protected | boolean| `bool` |  | | 是否保护: true-保护, false-不保护 |  |



### <span id="pbrci-released-config-item"></span> pbrciReleasedConfigItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbciConfigItemAttachment](#pbci-config-item-attachment)| `PbciConfigItemAttachment` |  | |  |  |
| commitId | int64 (formatted integer)| `int64` |  | | 文件配置项版本记录ID |  |
| commitSpec | [PbcommitReleasedCommitSpec](#pbcommit-released-commit-spec)| `PbcommitReleasedCommitSpec` |  | |  |  |
| configItemId | int64 (formatted integer)| `int64` |  | | 文件配置项ID |  |
| id | int64 (formatted integer)| `int64` |  | | 服务版本文件配置项ID |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbciConfigItemSpec](#pbci-config-item-spec)| `PbciConfigItemSpec` |  | |  |  |



### <span id="pbrelease-callback-result"></span> pbreleaseCallbackResult


  

[interface{}](#interface)

### <span id="pbrelease-current-steps"></span> pbreleaseCurrentSteps


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| activityKey | string| `string` |  | |  |  |
| name | string| `string` |  | |  |  |
| ticketId | string| `string` |  | |  |  |



### <span id="pbrelease-form-data"></span> pbreleaseFormData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ticketTitle | string| `string` |  | |  |  |



### <span id="pbrelease-release"></span> pbreleaseRelease


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbreleaseReleaseAttachment](#pbrelease-release-attachment)| `PbreleaseReleaseAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| revision | [PbbaseCreatedRevision](#pbbase-created-revision)| `PbbaseCreatedRevision` |  | |  |  |
| spec | [PbreleaseReleaseSpec](#pbrelease-release-spec)| `PbreleaseReleaseSpec` |  | |  |  |
| status | [PbreleaseReleaseStatus](#pbrelease-release-status)| `PbreleaseReleaseStatus` |  | |  |  |



### <span id="pbrelease-release-attachment"></span> pbreleaseReleaseAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |



### <span id="pbrelease-release-spec"></span> pbreleaseReleaseSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| deprecated | boolean| `bool` |  | | 是否弃用：是=true，否=false |  |
| memo | string| `string` |  | | 版本描述 |  |
| name | string| `string` |  | | 版本名称 |  |
| publishNum | int64 (formatted integer)| `int64` |  | | 发布数量 |  |



### <span id="pbrelease-release-status"></span> pbreleaseReleaseStatus


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| fullyReleased | boolean| `bool` |  | |  |  |
| publishStatus | string| `string` |  | | 版本状态（枚举值：not_released、partial_released、full_released） |  |
| releasedGroups | \[\][ReleaseStatusReleasedGroup](#release-status-released-group)| `[]*ReleaseStatusReleasedGroup` |  | |  |  |
| strategyStatus | string| `string` |  | |  |  |



### <span id="pbrelease-ticket"></span> pbreleaseTicket


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| approveResult | boolean| `bool` |  | |  |  |
| callbackResult | [PbreleaseCallbackResult](#pbrelease-callback-result)| `PbreleaseCallbackResult` |  | |  |  |
| createdAt | string| `string` |  | |  |  |
| currentProcessors | \[\][interface{}](#interface)| `[]interface{}` |  | |  |  |
| currentSteps | \[\][PbreleaseCurrentSteps](#pbrelease-current-steps)| `[]*PbreleaseCurrentSteps` |  | |  |  |
| endAt | string| `string` |  | |  |  |
| formData | [PbreleaseFormData](#pbrelease-form-data)| `PbreleaseFormData` |  | |  |  |
| frontendUrl | string| `string` |  | |  |  |
| id | string| `string` |  | |  |  |
| portalId | string| `string` |  | |  |  |
| serviceId | string| `string` |  | |  |  |
| sn | string| `string` |  | |  |  |
| status | string| `string` |  | |  |  |
| statusDisplay | string| `string` |  | |  |  |
| systemId | string| `string` |  | |  |  |
| title | string| `string` |  | |  |  |
| updatedAt | string| `string` |  | |  |  |
| workflowId | string| `string` |  | |  |  |



### <span id="pbrkv-released-kv"></span> pbrkvReleasedKv


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbkvKvAttachment](#pbkv-kv-attachment)| `PbkvKvAttachment` |  | |  |  |
| contentSpec | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 服务版本键值配置项ID |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbkvKvSpec](#pbkv-kv-spec)| `PbkvKvSpec` |  | |  |  |



### <span id="pbtb-choice"></span> pbtbChoice


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | | 选项ID |  |
| name | string| `string` |  | | 选项名称 |  |



### <span id="pbtb-operate-range"></span> pbtbOperateRange


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| moduleName | string| `string` |  | | 模块名称表达式 |  |
| processAlias | string| `string` |  | | 进程别名表达式 |  |
| processId | string| `string` |  | | CC进程ID表达式 |  |
| serviceName | string| `string` |  | | 服务实例名称表达式 |  |
| setName | string| `string` |  | | 集群名称表达式 |  |



### <span id="pbtb-process-task-data"></span> pbtbProcessTaskData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| environment | string| `string` |  | | 环境 |  |
| operateRange | [PbtbOperateRange](#pbtb-operate-range)| `PbtbOperateRange` |  | | 操作范围 |  |



### <span id="pbtb-task-batch"></span> pbtbTaskBatch


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| creator | string| `string` |  | | 创建人 |  |
| endAt | date-time (formatted string)| `strfmt.DateTime` |  | | 结束时间 |  |
| executionTime | float (formatted number)| `float32` |  | | 执行耗时(秒) |  |
| id | int64 (formatted integer)| `int64` |  | | 任务批次ID |  |
| startAt | date-time (formatted string)| `strfmt.DateTime` |  | | 开始时间 |  |
| status | string| `string` |  | | 任务状态 |  |
| taskAction | string| `string` |  | | 任务动作 |  |
| taskData | [PbtbProcessTaskData](#pbtb-process-task-data)| `PbtbProcessTaskData` |  | | 任务数据 |  |
| taskObject | string| `string` |  | | 任务对象 |  |



### <span id="pbtb-task-detail"></span> pbtbTaskDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| compareStatus | string| `string` |  | | 对比状态：SAME、DIFFERENT、NEVER_PUBLISHED、UNKNOWN |  |
| creator | string| `string` |  | | 创建者 |  |
| executionTime | float (formatted number)| `float32` |  | | 执行时间(s) |  |
| message | string| `string` |  | | 任务消息 |  |
| status | string| `string` |  | | 任务状态：INIT、RUNNING、SUCCESS、IGNORED、FAILURE。IGNORED 为任务框架原生终态，步骤发现目标态已满足（GSE 幂等错误码 828 重复启动 / 829 无需停止）时收敛，表示操作被幂等忽略 |  |
| taskId | string| `string` |  | | 任务详情ID |  |
| taskPayload | [PbtbTaskPayload](#pbtb-task-payload)| `PbtbTaskPayload` |  | | 进程配置快照 |  |



### <span id="pbtb-task-detail-filter-options"></span> pbtbTaskDetailFilterOptions


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| aliasChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 进程别名查询选项 |  |
| ccProcessIdChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | CC进程ID查询选项 |  |
| instIdChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 实例ID查询选项 |  |
| moduleNameChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 模块名查询选项 |  |
| serviceNameChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 服务名称查询选项 |  |
| setNameChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 集群名查询选项 |  |



### <span id="pbtb-task-payload"></span> pbtbTaskPayload


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| agentId | string| `string` |  | | Agent ID |  |
| alias | string| `string` |  | | 进程别名 |  |
| ccProcessId | int64 (formatted integer)| `int64` |  | | CC进程ID |  |
| configData | string| `string` |  | | 进程启动相关配置 |  |
| environment | string| `string` |  | | 环境 |  |
| funcName | string| `string` |  | | 进程二进制文件名 |  |
| hostInstSeq | int64 (formatted integer)| `int64` |  | | 主机级别的序号 |  |
| innerIp | string| `string` |  | | IP |  |
| moduleInstSeq | int64 (formatted integer)| `int64` |  | | 模块级别的序号 |  |
| moduleName | string| `string` |  | | 模块名 |  |
| priority | int32 (formatted integer)| `int32` |  | | 进程启动优先级 |  |
| serviceName | string| `string` |  | | 服务实例 |  |
| setName | string| `string` |  | | 集群名 |  |



### <span id="pbtb-task-status-stat-item"></span> pbtbTaskStatusStatItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 数量 |  |
| message | string| `string` |  | | 状态描述 |  |
| status | string| `string` |  | | 任务状态：INIT、RUNNING、SUCCESS、IGNORED、FAILURE（五类，IGNORED 为任务框架原生终态） |  |



### <span id="pbtemplate-template"></span> pbtemplateTemplate


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbtemplateTemplateAttachment](#pbtemplate-template-attachment)| `PbtemplateTemplateAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbtemplateTemplateSpec](#pbtemplate-template-spec)| `PbtemplateTemplateSpec` |  | |  |  |



### <span id="pbtemplate-template-attachment"></span> pbtemplateTemplateAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbtemplate-template-spec"></span> pbtemplateTemplateSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 文件描述 |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |



### <span id="pbtr-template-revision"></span> pbtrTemplateRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbtrTemplateRevisionAttachment](#pbtr-template-revision-attachment)| `PbtrTemplateRevisionAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| isProcBound | boolean| `bool` |  | |  |  |
| revision | [PbbaseCreatedRevision](#pbbase-created-revision)| `PbbaseCreatedRevision` |  | |  |  |
| spec | [PbtrTemplateRevisionSpec](#pbtr-template-revision-spec)| `PbtrTemplateRevisionSpec` |  | |  |  |



### <span id="pbtr-template-revision-attachment"></span> pbtrTemplateRevisionAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbtr-template-revision-spec"></span> pbtrTemplateRevisionSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| charset | string| `string` |  | |  |  |
| content | string| `string` |  | | 配置文件内容，仅列表接口 with_content=true 时返回 |  |
| contentSpec | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |
| permission | [PbciFilePermission](#pbci-file-permission)| `PbciFilePermission` |  | |  |  |
| revisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| revisionName | string| `string` |  | | 模板文件版本号 |  |
| templateName | string| `string` |  | |  |  |



### <span id="pbtv-template-variable-spec"></span> pbtvTemplateVariableSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| defaultVal | string| `string` |  | | 默认值 |  |
| memo | string| `string` |  | | 变量描述 |  |
| name | string| `string` |  | | 变量名称 |  |
| type | string| `string` |  | | 变量类型：string、number |  |



### <span id="protobuf-any"></span> protobufAny


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| @type | string| `string` |  | |  |  |



**Additional Properties**

any

### <span id="protobuf-null-value"></span> protobufNullValue


> `NullValue` is a singleton enumeration to represent the null value for the
`Value` type union.

 The JSON representation for `NullValue` is JSON `null`.

 - NULL_VALUE: Null value.
  



| Name | Type | Go type | Default | Description | Example |
|------|------|---------| ------- |-------------|---------|
| protobufNullValue | string| string | `"NULL_VALUE"`| `NullValue` is a singleton enumeration to represent the null value for the</br>`Value` type union.</br></br> The JSON representation for `NullValue` is JSON `null`.</br></br> - NULL_VALUE: Null value. |  |



### <span id="repository-object-metadata"></span> repository.ObjectMetadata


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byte_size | integer| `int64` |  | |  |  |
| md5 | string| `string` |  | |  |  |
| sha256 | string| `string` |  | |  |  |



### <span id="rest-o-k-response"></span> rest.OKResponse


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| data | [interface{}](#interface)| `interface{}` |  | |  |  |



### <span id="rpc-status"></span> rpcStatus


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| code | int32 (formatted integer)| `int32` |  | |  |  |
| details | \[\][ProtobufAny](#protobuf-any)| `[]*ProtobufAny` |  | |  |  |
| message | string| `string` |  | |  |  |



### <span id="service-download-url-response"></span> service.DownloadURLResponse


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| download_url | string| `string` |  | |  |  |
| expire_seconds | integer| `int64` |  | |  |  |



### <span id="service-feature-flags"></span> service.FeatureFlags


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| BIZ_VIEW | boolean| `bool` |  | | BizView 是否开启业务体验 |  |
| ENABLE_TENANT_MODE | boolean| `bool` |  | | EnableTenantMode 是否开启租户模式 |  |
| PROCESS_CONFIG_VIEW | boolean| `bool` |  | | ProcessConfigView 进程与配置管理是否可见 |  |
| RESOURCE_LIMIT | [ServiceFeatureFlags](#service-feature-flags)| `ServiceFeatureFlags` |  | | ResourceLimit 业务资源限制 |  |
| TENANT_MODE | string| `string` |  | | TenantMode 租户模式 |  |
| TRPC_GO_PLUGIN | [ServiceFeatureFlags](#service-feature-flags)| `ServiceFeatureFlags` |  | | TrpcGoPlugin trpc go plugin |  |



### <span id="service-trpc-go-plugin"></span> service.TrpcGoPlugin


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bscp_module_domain | string| `string` |  | |  |  |
| enable | boolean| `bool` |  | |  |  |
| module_domain | string| `string` |  | |  |  |


