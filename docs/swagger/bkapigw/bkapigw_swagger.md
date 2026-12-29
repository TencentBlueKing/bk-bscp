> 此文档自动化生成，请勿修改

## 基本信息

开发注意：
- 记录返回的 `x-request-id` header,可排查用
- 返回格式默认为 `application/json`

## 接口列表

### auth

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /api/v1/auth/iam/permission/check | [Auth_CheckPermission](#auth-check-permission) | 权限中心权限检测 |
| POST | /api/v1/auth/iam/find/resource | [Auth_PullResource](#auth-pull-resource) | 权限中心和审计中心拉取资源实例 |
| GET | /api/v1/auth/user/spaces | [list_user_spaces](#list-user-spaces) |  |

### config

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets | [Config_AddTmplsToTmplSets](#config-add-tmpls-to-tmpl-sets) | 添加至模板套餐中 |
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback | [Config_ApprovalCallback](#config-approval-callback) | ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 |
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve | [Config_Approve](#config-approve) | 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/config_items/batch_delete | [Config_BatchDeleteConfigItems](#config-batch-delete-config-items) | 批量删除文件配置项 |
| POST | /api/v1/config/biz/{bizId}/groups/batch_delete | [Config_BatchDeleteGroups](#config-batch-delete-groups) | 批量删除分组 |
| POST | /api/v1/config/biz/{bizId}/hooks/batch_delete | [Config_BatchDeleteHook](#config-batch-delete-hook) | 批量删除脚本 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_delete | [Config_BatchDeleteKv](#config-batch-delete-kv) | 批量删除键值配置项 |
| DELETE | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates | [Config_BatchDeleteTemplate](#config-batch-delete-template) | 批量删除模板 |
| POST | /api/v1/config/biz/{bizId}/template_variables/batch_delete | [Config_BatchDeleteTemplateVariable](#config-batch-delete-template-variable) | 批量删除模板变量 |
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/config_items/batch_undelete | [Config_BatchUnDeleteConfigItem](#config-batch-un-delete-config-item) | 批量恢复文件配置项 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_undelete | [Config_BatchUnDeleteKv](#config-batch-un-delete-kv) | 批量恢复键值配置项 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions | [Config_BatchUpdateTemplatePermissions](#config-batch-update-template-permissions) | 批量更新模板权限 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/config_items | [Config_BatchUpsertConfigItems](#config-batch-upsert-config-items) | 批量创建或更新文件配置项 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/kvs | [Config_BatchUpsertKvs](#config-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates | [Config_BatchUpsertTemplates](#config-batch-upsert-templates) | 批量创建或更新模板 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/bind_process_instance | [Config_BindProcessInstance](#config-bind-process-instance) | 绑定配置模板与进程实例 |
| GET | /api/v1/config/biz_id/{bizId}/topo | [Config_BizTopo](#config-biz-topo) | 根据业务查询拓扑 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/conflict_check | [Config_CheckAppTemplateBinding](#config-check-app-template-binding) | 检测服务绑定的模板套餐 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/check_exists | [Config_CheckClientQueryName](#config-check-client-query-name) | 检测客户端查询条件名 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/check | [Config_CheckConfig](#config-check-config) | 配置检查 |
| GET | /api/v1/config/biz_id/{bizId}/credential/{credentialName}/check | [Config_CheckCredentialName](#config-check-credential-name) | 检测客户端密钥名称 |
| GET | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release/{name}/check | [Config_CheckReleaseName](#config-check-release-name) | 检测服务版本名 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps | [Config_CheckTemplateSetReferencesApps](#config-check-template-set-references-apps) | 检测模板套餐引用的服务 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/annotation_statistics | [Config_ClientAnnotationStatistics](#config-client-annotation-statistics) | 客户端附加信息统计 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/config_version_statistics | [Config_ClientConfigVersionStatistics](#config-client-config-version-statistics) | 客户端配置版本统计 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/label_statistics | [Config_ClientLabelStatistics](#config-client-label-statistics) | 客户端标签统计 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_statistics | [Config_ClientPullStatistics](#config-client-pull-statistics) | 客户端拉取状态统计 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_trend_statistics | [Config_ClientPullTrendStatistics](#config-client-pull-trend-statistics) | 客户端拉取趋势统计 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/specific_failed_reason | [Config_ClientSpecificFailedReason](#config-client-specific-failed-reason) | 获取客户端失败原因 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/version_statistics | [Config_ClientVersionStatistics](#config-client-version-statistics) | 客户端组件版本统计 |
| GET | /api/v1/config/biz_id/{bizId}/sync/sync_status | [Config_CmdbGseStatus](#config-cmdb-gse-status) | 获取同步的状态 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/compare | [Config_CompareConfig](#config-compare-config) | 配置对比 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/config_item_conflicts | [Config_CompareConfigItemConflicts](#config-compare-config-item-conflicts) | 文件服务以及和其他服务版本之间对比 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/kv_conflicts | [Config_CompareKvConflicts](#config-compare-kv-conflicts) | 键值服务以及和其他服务版本之间对比 |
| POST | /api/v1/config/biz_id/{bizId}/config_generate/status | [Config_ConfigGenerateStatus](#config-config-generate-status) | 配置生成状态 |
| GET | /api/v1/config/biz_id/{bizId}/config_template_variables | [Config_ConfigTemplateVariable](#config-config-template-variable) | 配置模板变量 |
| POST | /api/v1/config/create/app/app/biz_id/{bizId} | [Config_CreateApp](#config-create-app) | 创建服务 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings | [Config_CreateAppTemplateBinding](#config-create-app-template-binding) | 创建绑定服务的模板(暂无用到) |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/client_querys | [Config_CreateClientQuery](#config-create-client-query) | 创建客户端查询条件 |
| POST | /api/v1/config/create/config_item/config_item/app_id/{appId}/biz_id/{bizId} | [Config_CreateConfigItem](#config-create-config-item) | 创建文件配置项 |
| POST | /api/v1/config/biz_id/{bizId}/config_template | [Config_CreateConfigTemplate](#config-create-config-template) | 创建配置模板 |
| POST | /api/v1/config/biz_id/{bizId}/credentials | [Config_CreateCredentials](#config-create-credentials) | 创建客户端密钥 |
| POST | /api/v1/config/template_spaces/default | [Config_CreateDefaultTmplSpace](#config-create-default-tmpl-space) | 创建模板默认空间(仅由系统本身调用) |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs | [Config_CreateEnvironment](#config-create-environment) | 创建环境 |
| POST | /api/v1/config/biz/{bizId}/groups | [Config_CreateGroup](#config-create-group) | 创建分组 |
| POST | /api/v1/config/biz/{bizId}/hooks | [Config_CreateHook](#config-create-hook) | 创建脚本 |
| POST | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions | [Config_CreateHookRevision](#config-create-hook-revision) | 创建脚本版本 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs | [Config_CreateKv](#config-create-kv) | 创建键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects | [Config_CreateProject](#config-create-project) | 创建项目 |
| POST | /api/v1/config/create/release/release/app_id/{appId}/biz_id/{bizId} | [Config_CreateRelease](#config-create-release) | 生成版本 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates | [Config_CreateTemplate](#config-create-template) | 创建模板 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions | [Config_CreateTemplateRevision](#config-create-template-revision) | 创建模板版本 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets | [Config_CreateTemplateSet](#config-create-template-set) | 创建模板套餐 |
| POST | /api/v1/config/biz/{bizId}/template_spaces | [Config_CreateTemplateSpace](#config-create-template-space) | 创建模板空间 |
| POST | /api/v1/config/biz/{bizId}/template_variables | [Config_CreateTemplateVariable](#config-create-template-variable) | 创建模板变量 |
| GET | /api/v1/config/biz_id/{bizId}/credential/scope/preview | [Config_CredentialScopePreview](#config-credential-scope-preview) | 预览客户端密钥关联配置项 |
| DELETE | /api/v1/config/delete/app/app/app_id/{appId}/biz_id/{bizId} | [Config_DeleteApp](#config-delete-app) | 删除服务 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_sets | [Config_DeleteAppBoundTmplSets](#config-delete-app-bound-tmpl-sets) | 移除服务引用的模板套餐(暂未用到) |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId} | [Config_DeleteAppTemplateBinding](#config-delete-app-template-binding) | 删除绑定服务的模板 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id} | [Config_DeleteClientQuery](#config-delete-client-query) | 删除客户端查询条件 |
| DELETE | /api/v1/config/delete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} | [Config_DeleteConfigItem](#config-delete-config-item) | 删除文件配置项 |
| DELETE | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_DeleteConfigTemplate](#config-delete-config-template) | 删除配置模板 |
| DELETE | /api/v1/config/biz_id/{bizId}/credential | [Config_DeleteCredential](#config-delete-credential) | 删除客户端密钥 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_DeleteEnvironment](#config-delete-environment) | 删除环境 |
| DELETE | /api/v1/config/biz/{bizId}/groups/{groupId} | [Config_DeleteGroup](#config-delete-group) | 删除分组 |
| DELETE | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_DeleteHook](#config-delete-hook) | 删除脚本 |
| DELETE | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_DeleteHookRevision](#config-delete-hook-revision) | 删除脚本版本 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{id} | [Config_DeleteKv](#config-delete-kv) | 删除键值配置项 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_DeleteProject](#config-delete-project) | 删除项目 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId} | [Config_DeleteRelease](#config-delete-release) | 删除服务版本 |
| DELETE | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId} | [Config_DeleteTemplate](#config-delete-template) | 删除模板 |
| DELETE | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} | [Config_DeleteTemplateSet](#config-delete-template-set) | 删除模板套餐 |
| DELETE | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId} | [Config_DeleteTemplateSpace](#config-delete-template-space) | 删除模板空间 |
| DELETE | /api/v1/config/biz/{bizId}/template_variables/{templateVariableId} | [Config_DeleteTemplateVariable](#config-delete-template-variable) | 删除模板变量 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets | [Config_DeleteTmplsFromTmplSets](#config-delete-tmpls-from-tmpl-sets) | 从模板套餐中移出 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/deprecate | [Config_DeprecateRelease](#config-deprecate-release) | 废弃服务版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approval_callback | [Config_Env_ApprovalCallback](#config-env-approval-callback) | ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/approve | [Config_Env_Approve](#config-env-approve) | 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_delete | [Config_Env_BatchDeleteConfigItems](#config-env-batch-delete-config-items) | 批量删除文件配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_delete | [Config_Env_BatchDeleteKv](#config-env-batch-delete-kv) | 批量删除键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_undelete | [Config_Env_BatchUnDeleteConfigItem](#config-env-batch-un-delete-config-item) | 批量恢复文件配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_undelete | [Config_Env_BatchUnDeleteKv](#config-env-batch-un-delete-kv) | 批量恢复键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items | [Config_Env_BatchUpsertConfigItems](#config-env-batch-upsert-config-items) | 批量创建或更新文件配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs | [Config_Env_BatchUpsertKvs](#config-env-batch-upsert-kvs) | 批量创建或更新键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/conflict_check | [Config_Env_CheckAppTemplateBinding](#config-env-check-app-template-binding) | 检测服务绑定的模板套餐 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/check_exists | [Config_Env_CheckClientQueryName](#config-env-check-client-query-name) | 检测客户端查询条件名 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/release_names/{name}/check | [Config_Env_CheckReleaseName](#config-env-check-release-name) | 检测服务版本名 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/annotation_statistics | [Config_Env_ClientAnnotationStatistics](#config-env-client-annotation-statistics) | 客户端附加信息统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/config_version_statistics | [Config_Env_ClientConfigVersionStatistics](#config-env-client-config-version-statistics) | 客户端配置版本统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/label_statistics | [Config_Env_ClientLabelStatistics](#config-env-client-label-statistics) | 客户端标签统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_statistics | [Config_Env_ClientPullStatistics](#config-env-client-pull-statistics) | 客户端拉取状态统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_trend_statistics | [Config_Env_ClientPullTrendStatistics](#config-env-client-pull-trend-statistics) | 客户端拉取趋势统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/specific_failed_reason | [Config_Env_ClientSpecificFailedReason](#config-env-client-specific-failed-reason) | 获取客户端失败原因 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/version_statistics | [Config_Env_ClientVersionStatistics](#config-env-client-version-statistics) | 客户端组件版本统计 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/clone | [Config_Env_CloneApp](#config-env-clone-app) | 克隆服务 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_item_conflicts | [Config_Env_CompareConfigItemConflicts](#config-env-compare-config-item-conflicts) | 文件服务以及和其他服务版本之间对比 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kv_conflicts | [Config_Env_CompareKvConflicts](#config-env-compare-kv-conflicts) | 键值服务以及和其他服务版本之间对比 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps | [Config_Env_CreateApp](#config-env-create-app) | 创建服务 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings | [Config_Env_CreateAppTemplateBinding](#config-env-create-app-template-binding) | 创建绑定服务的模板(暂无用到) |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys | [Config_Env_CreateClientQuery](#config-env-create-client-query) | 创建客户端查询条件 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items | [Config_Env_CreateConfigItem](#config-env-create-config-item) | 创建文件配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs | [Config_Env_CreateKv](#config-env-create-kv) | 创建键值配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases | [Config_Env_CreateRelease](#config-env-create-release) | 生成版本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} | [Config_Env_DeleteApp](#config-env-delete-app) | 删除服务 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id} | [Config_Env_DeleteClientQuery](#config-env-delete-client-query) | 删除客户端查询条件 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} | [Config_Env_DeleteConfigItem](#config-env-delete-config-item) | 删除文件配置项 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{id} | [Config_Env_DeleteKv](#config-env-delete-kv) | 删除键值配置项 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId} | [Config_Env_DeleteRelease](#config-env-delete-release) | 删除服务版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/deprecate | [Config_Env_DeprecateRelease](#config-env-deprecate-release) | 废弃服务版本 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/near_certificate | [Config_Env_FindNearExpiryCertKvs](#config-env-find-near-expiry-cert-kvs) | 查找临近到期证书 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/publish | [Config_Env_GenerateReleaseAndPublish](#config-env-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} | [Config_Env_GetApp](#config-env-get-app) | 获取服务 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps | [Config_Env_GetAppByName](#config-env-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables_references | [Config_Env_GetAppTmplVariableRefs](#config-env-get-app-tmpl-variable-refs) | 获取未命名服务版本被引用的变量 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} | [Config_Env_GetConfigItem](#config-env-get-config-item) | 获取文件配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/publish | [Config_Env_GetLastPublish](#config-env-get-last-publish) |  |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/select | [Config_Env_GetLastSelect](#config-env-get-last-select) |  |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/query/name/{releaseName} | [Config_Env_GetReleaseByName](#config-env-get-release-by-name) | 按服务版本名 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/hooks | [Config_Env_GetReleaseHook](#config-env-get-release-hook) |  |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId} | [Config_Env_GetReleasedAppBoundTmplRev](#config-env-get-released-app-bound-tmpl-rev) | 查看已发布版本服务的模板版本详情 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables_references | [Config_Env_GetReleasedAppTmplVarRefs](#config-env-get-released-app-tmpl-var-refs) | 获取服务版本下被引用的变量 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items/{id} | [Config_Env_GetReleasedConfigItem](#config-env-get-released-config-item) | 获取已发布文件配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs/{key} | [Config_Env_GetReleasedKv](#config-env-get-released-kv) | 获取已生成版本键值配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/status | [Config_Env_GetReleasesStatus](#config-env-get-releases-status) |  |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/import_template_set | [Config_Env_ImportFromTemplateSetToApp](#config-env-import-from-template-set-to-app) | 配置服务引用模版套餐 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{format}/import | [Config_Env_ImportKvs](#config-env-import-kvs) | 批量导出文本格式键值配置项 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/published/all | [Config_Env_ListAllReleasedConfigItems](#config-env-list-all-released-config-items) | 列出所有已发布的配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_revisions | [Config_Env_ListAppBoundTmplRevisions](#config-env-list-app-bound-tmpl-revisions) | 按未命名版本服务获取绑定的模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/groups | [Config_Env_ListAppGroups](#config-env-list-app-groups) | 按服务获取分组 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings | [Config_Env_ListAppTemplateBindings](#config-env-list-app-template-bindings) | 按服务获取绑定的模板列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables | [Config_Env_ListAppTmplVariables](#config-env-list-app-tmpl-variables) | 获取未命名服务版本模板变量 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/list | [Config_Env_ListAppsBySpaceRest](#config-env-list-apps-by-space-rest) | 按 space 查询 app 信息 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_events/{clientId} | [Config_Env_ListClientEvents](#config-env-list-client-events) | 获取客户端拉取记录列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/labels_and_annotations | [Config_Env_ListClientLabelAndAnnotation](#config-env-list-client-label-and-annotation) | 获取客户端标签和附加信息列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys | [Config_Env_ListClientQuerys](#config-env-list-client-querys) | 获取客户端查询条件列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients | [Config_Env_ListClients](#config-env-list-clients) | 获取客户端列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/tuple | [Config_Env_ListConfigItemByTuple](#config-env-list-config-item-by-tuple) | 按绝对路径获取文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/config_items/count | [Config_Env_ListConfigItemCount](#config-env-list-config-item-count) | 获取文件型服务配置数量列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/list | [Config_Env_ListConfigItems](#config-env-list-config-items) | 获取文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list | [Config_Env_ListKvs](#config-env-list-kvs) | 获取键值配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions | [Config_Env_ListReleasedAppBoundTmplRevs](#config-env-list-released-app-bound-tmpl-revs) | 按已发布版本服务获取绑定的模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables | [Config_Env_ListReleasedAppTmplVariables](#config-env-list-released-app-tmpl-variables) | 获取服务版本的模板变量列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/config_items | [Config_Env_ListReleasedConfigItems](#config-env-list-released-config-items) | 获取已发布文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/kvs | [Config_Env_ListReleasedKvs](#config-env-list-released-kvs) | 获取已生成版本键值配置项列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases | [Config_Env_ListReleases](#config-env-list-releases) | 获取服务版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/publish | [Config_Env_Publish](#config-env-publish) | 发布指定版本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_set/{templateSetId} | [Config_Env_RemoveAppBoundTmplSet](#config-env-remove-app-bound-tmpl-set) | 移除服务引用的模板套餐 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/retry | [Config_Env_RetryClients](#config-env-retry-clients) | 重试客户端拉取 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/submit | [Config_Env_SubmitPublishApprove](#config-env-submit-publish-approve) | 上线服务版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undelete | [Config_Env_UnDeleteConfigItem](#config-env-un-delete-config-item) | 恢复文件配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undelete | [Config_Env_UnDeleteKv](#config-env-un-delete-kv) | 恢复键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/undeprecate | [Config_Env_UnDeprecateRelease](#config-env-un-deprecate-release) | 撤回废弃服务版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undo | [Config_Env_UndoConfigItem](#config-env-undo-config-item) | 撤销文件配置项 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undo | [Config_Env_UndoKv](#config-env-undo-kv) | 撤销修改的键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} | [Config_Env_UpdateApp](#config-env-update-app) | 更新服务 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId}/template_revisions | [Config_Env_UpdateAppBoundTmplRevisions](#config-env-update-app-bound-tmpl-revisions) | 替换服务引用后的模板版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId} | [Config_Env_UpdateAppTemplateBinding](#config-env-update-app-template-binding) | 更新绑定服务的模板 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables | [Config_Env_UpdateAppTmplVariables](#config-env-update-app-tmpl-variables) | 更新未命名服务版本变量 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id} | [Config_Env_UpdateClientQuery](#config-env-update-client-query) | 更新客户端查询条件 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_hooks | [Config_Env_UpdateConfigHook](#config-env-update-config-hook) | 引用前后置脚本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} | [Config_Env_UpdateConfigItem](#config-env-update-config-item) | 更新文件配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key} | [Config_Env_UpdateKv](#config-env-update-kv) | 更新键值配置项 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/extract_template_variables | [Config_ExtractAppTmplVariables](#config-extract-app-tmpl-variables) | 提取模板变量 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/near_certificate | [Config_FindNearExpiryCertKvs](#config-find-near-expiry-cert-kvs) | 查找临近到期证书 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/generate | [Config_GenerateConfig](#config-generate-config) | 配置生成 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/publish | [Config_GenerateReleaseAndPublish](#config-generate-release-and-publish) | 生成版本并发布 |
| GET | /api/v1/config/template_spaces/bizs | [Config_GetAllBizsOfTmplSpaces](#config-get-all-bizs-of-tmpl-spaces) | GetAllBizsOfTmplSpaces called only by system itself |
| GET | /api/v1/config/biz/{bizId}/apps/{appId} | [Config_GetApp](#config-get-app) | 获取服务 |
| GET | /api/v1/config/biz/{bizId}/apps/query/name/{appName} | [Config_GetAppByName](#config-get-app-by-name) | 按服务名称获取 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/template_variables_references | [Config_GetAppTmplVariableRefs](#config-get-app-tmpl-variable-refs) | 获取未命名服务版本被引用的变量 |
| GET | /api/v1/config/biz_id/{bizId}/config_instances/diff/{taskId} | [Config_GetConfigDiff](#config-get-config-diff) | 配置对比 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/config_items/{id} | [Config_GetConfigItem](#config-get-config-item) | 获取文件配置项 |
| GET | /api/v1/config/biz_id/{bizId}/render_task/{taskId}/result | [Config_GetConfigRenderResult](#config-get-config-render-result) | 查看配置生成结果 |
| GET | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_GetConfigTemplate](#config-get-config-template) | 获取配置模板 |
| GET | /api/v1/config/biz_id/{bizId}/config_instances/view | [Config_GetConfigView](#config-get-config-view) | 获取配置 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_GetEnvironment](#config-get-environment) | 获取环境详情 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/query/by_name | [Config_GetEnvironmentByName](#config-get-environment-by-name) | 根据环境名称获取环境 |
| GET | /api/v1/config/biz/{bizId}/groups/query/name/{groupName} | [Config_GetGroupByName](#config-get-group-by-name) | 按名称获取分组 |
| GET | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_GetHook](#config-get-hook) | 获取脚本 |
| GET | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_GetHookRevision](#config-get-hook-revision) | 获取脚本版本 |
| GET | /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/publish | [Config_GetLastPublish](#config-get-last-publish) |  |
| GET | /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/select | [Config_GetLastSelect](#config-get-last-select) |  |
| GET | /api/v1/config/biz_id/{bizId}/process_config_view | [Config_GetProcessConfigView](#config-get-process-config-view) | 查询指定业务是否开启进程与配置管理可见性 |
| GET | /api/v1/config/biz_id/{bizId}/process_instance_topo | [Config_GetProcessInstanceTopo](#config-get-process-instance-topo) | 进程实例拓扑 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_GetProject](#config-get-project) | 获取项目详情 |
| GET | /api/v1/config/biz/{bizId}/projects/query/by_key | [Config_GetProjectByKey](#config-get-project-by-key) | 根据项目key获取项目 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId} | [Config_GetRelease](#config-get-release) | 获取服务版本 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/query/name/{releaseName} | [Config_GetReleaseByName](#config-get-release-by-name) | 按服务版本名 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/hooks | [Config_GetReleaseHook](#config-get-release-hook) |  |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId} | [Config_GetReleasedAppBoundTmplRevision](#config-get-released-app-bound-tmpl-revision) | 查看已发布版本服务的模板版本详情 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables_references | [Config_GetReleasedAppTmplVariableRefs](#config-get-released-app-tmpl-variable-refs) | 获取服务版本下被引用的变量 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items/{id} | [Config_GetReleasedConfigItem](#config-get-released-config-item) | 获取已发布文件配置项 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs/{key} | [Config_GetReleasedKv](#config-get-released-kv) | 获取已生成版本键值配置项 |
| GET | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/status | [Config_GetReleasesStatus](#config-get-releases-status) |  |
| POST | /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/detail | [Config_GetTaskBatchDetail](#config-get-task-batch-detail) | 任务批次详情 |
| GET | /api/v1/config/biz_id/{bizId}/apps/{appId}/config_items/count | [Config_GetTemplateAndNonTemplateCICount](#config-get-template-and-non-template-c-i-count) | 获取模板和非模板配置项数量 |
| GET | /api/v1/config/biz/{bizId}/templates/{templateId}/template_revisions | [Config_GetTemplateRevision](#config-get-template-revision) | 获取模板版本 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/import_template_set | [Config_ImportFromTemplateSetToApp](#config-import-from-template-set-to-app) | 配置服务引用模版套餐 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{format}/import | [Config_ImportKvs](#config-import-kvs) | 批量导出文本格式键值配置项 |
| POST | /api/v1/config/biz/{bizId}/template_variables/{format}/import | [Config_ImportOtherFormatTemplateVariables](#config-import-other-format-template-variables) |  |
| POST | /api/v1/config/biz/{bizId}/template_variables/import | [Config_ImportTemplateVariables](#config-import-template-variables) | 批量导入简单文件模板变量 |
| POST | /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback | [Config_Inner_ApprovalCallback](#config-inner-approval-callback) | ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 |
| POST | /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approve | [Config_Inner_Approve](#config-inner-approve) | 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 |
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
| GET | /api/v1/config/biz/{bizId}/groups | [Config_ListAllGroups](#config-list-all-groups) | 获取所有分组列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/template_revisions | [Config_ListAppBoundTmplRevisions](#config-list-app-bound-tmpl-revisions) | 按未命名版本服务获取绑定的模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/groups | [Config_ListAppGroups](#config-list-app-groups) | 按服务获取分组 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings | [Config_ListAppTemplateBindings](#config-list-app-template-bindings) | 按服务获取绑定的模板列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/template_sets | [Config_ListAppTemplateSets](#config-list-app-template-sets) | 获取模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/template_variables | [Config_ListAppTmplVariables](#config-list-app-tmpl-variables) | 获取未命名服务版本模板变量 |
| POST | /api/v1/config/list/app/app/biz_id/{bizId} | [Config_ListAppsBySpaceRest](#config-list-apps-by-space-rest) | 按 space 查询 app 信息 |
| GET | /api/v1/config/biz/{bizId}/apps | [Config_ListAppsRest](#config-list-apps-rest) | 获取用户有权限的 spaces 所有的 apps |
| GET | /api/v1/config/biz_id/{bizId}/audits | [Config_ListAudits](#config-list-audits) |  |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/client_events/{clientId} | [Config_ListClientEvents](#config-list-client-events) | 获取客户端拉取记录列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/labels_and_annotations | [Config_ListClientLabelAndAnnotation](#config-list-client-label-and-annotation) | 获取客户端标签和附加信息列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/client_querys | [Config_ListClientQuerys](#config-list-client-querys) | 获取客户端查询条件列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients | [Config_ListClients](#config-list-clients) | 获取客户端列表 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/list | [Config_ListConfigInstances](#config-list-config-instances) | 配置实例列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/config_items/tuple | [Config_ListConfigItemByTuple](#config-list-config-item-by-tuple) | 按绝对路径获取文件配置项列表 |
| POST | /api/v1/config/config_item_count/biz_id/{bizId} | [Config_ListConfigItemCount](#config-list-config-item-count) | 获取文件型服务配置数量列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/config_items | [Config_ListConfigItems](#config-list-config-items) | 获取文件配置项列表 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/list | [Config_ListConfigTemplate](#config-list-config-template) | 配置模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/revisions | [Config_ListConfigTemplateRevisions](#config-list-config-template-revisions) | 配置模板版本列表 |
| GET | /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scopes | [Config_ListCredentialScopes](#config-list-credential-scopes) | 获取客户端密钥关联服务的列表 |
| GET | /api/v1/config/biz_id/{bizId}/credentials | [Config_ListCredentials](#config-list-credentials) | 获取客户端密钥 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/list | [Config_ListEnvironments](#config-list-environments) | 环境管理 |
| GET | /api/v1/config/biz/{bizId}/groups/{groupId}/released_apps | [Config_ListGroupReleasedApps](#config-list-group-released-apps) | 按分组获取服务 |
| GET | /api/v1/config/biz/{bizId}/hooks/{hookId}/references | [Config_ListHookReferences](#config-list-hook-references) | 获取被引用的脚本配置服务列表 |
| GET | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/references | [Config_ListHookRevisionReferences](#config-list-hook-revision-references) | 获取被引用的脚本版本配置服务列表 |
| GET | /api/v1/config/biz/{bizId}/hook_tags | [Config_ListHookTags](#config-list-hook-tags) | 获取脚本标签列表 |
| GET | /api/v1/config/biz/{bizId}/hooks | [Config_ListHooks](#config-list-hooks) | 获取脚本列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/list | [Config_ListKvs](#config-list-kvs) | 获取键值配置项列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details | [Config_ListLatestTmplBoundUnnamedApps](#config-list-latest-tmpl-bound-unnamed-apps) | 按最新的模板版本获取未命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details | [Config_ListMultiTmplBoundTmplSets](#config-list-multi-tmpl-bound-tmpl-sets) | 获取服务绑定的模板套餐以及模板列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details | [Config_ListMultiTmplSetBoundUnnamedApps](#config-list-multi-tmpl-set-bound-unnamed-apps) | 按多模板套餐获取绑定的未命名版本服务列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/list | [Config_ListProcess](#config-list-process) | 进程管理
进程列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/inner_ips | [Config_ListProcessInnerIPs](#config-list-process-inner-i-ps) | 进程 IP 查询：按 expression_scope 过滤命中进程，返回去重后的内网 IP 列表（对齐 gsekit process_status） |
| POST | /api/v1/config/biz/{bizId}/projects/list | [Config_ListProjects](#config-list-projects) | 项目管理 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions | [Config_ListReleasedAppBoundTmplRevisions](#config-list-released-app-bound-tmpl-revisions) | 按已发布版本服务获取绑定的模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables | [Config_ListReleasedAppTmplVariables](#config-list-released-app-tmpl-variables) | 获取服务版本的模板变量列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/config_items | [Config_ListReleasedConfigItems](#config-list-released-config-items) | 获取已发布文件配置项列表 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs | [Config_ListReleasedKvs](#config-list-released-kvs) | 获取已生成版本键值配置项列表 |
| GET | /api/v1/config/biz/{bizId}/apps/{appId}/releases | [Config_ListReleases](#config-list-releases) | 获取服务版本列表 |
| POST | /api/v1/config/biz_id/{bizId}/task_batch/list | [Config_ListTaskBatch](#config-list-task-batch) | 任务历史列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/tuple | [Config_ListTemplateByTuple](#config-list-template-by-tuple) | 按模板绝对路径获取模板列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list | [Config_ListTemplateRevisions](#config-list-template-revisions) | 获取模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/template_revisions/list_by_ids | [Config_ListTemplateRevisionsByIDs](#config-list-template-revisions-by-i-ds) | 按模板版本ID获取模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets | [Config_ListTemplateSets](#config-list-template-sets) | 获取模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/template_sets/{templateSetId}/template_revisions | [Config_ListTemplateSetsAndRevisions](#config-list-template-sets-and-revisions) | 获取模板套餐下的所有版本列表 |
| POST | /api/v1/config/biz/{bizId}/template_sets/list_by_ids | [Config_ListTemplateSetsByIDs](#config-list-template-sets-by-i-ds) | 按模板套餐ID获取模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces | [Config_ListTemplateSpaces](#config-list-template-spaces) | 获取模板空间列表 |
| POST | /api/v1/config/biz/{bizId}/template_variables/list | [Config_ListTemplateVariables](#config-list-template-variables) | 获取模板变量列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list | [Config_ListTemplates](#config-list-templates) | 获取模板列表(全部配置文件) |
| POST | /api/v1/config/biz/{bizId}/templates/list_by_ids | [Config_ListTemplatesByIDs](#config-list-templates-by-i-ds) | 按模板ID获取模板列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list_not_bound | [Config_ListTemplatesNotBound](#config-list-templates-not-bound) | 获取未绑定的模板列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_counts | [Config_ListTmplBoundCounts](#config-list-tmpl-bound-counts) | 获取模板绑定服务数列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_named_app_details | [Config_ListTmplBoundNamedApps](#config-list-tmpl-bound-named-apps) | 获取模板绑定的服务以及模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details | [Config_ListTmplBoundTmplSets](#config-list-tmpl-bound-tmpl-sets) | 获取服务绑定的模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details | [Config_ListTmplBoundUnnamedApps](#config-list-tmpl-bound-unnamed-apps) | 获取模板绑定的服务列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts | [Config_ListTmplRevisionBoundCounts](#config-list-tmpl-revision-bound-counts) | 获取模板版本绑定服务数列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details | [Config_ListTmplRevisionBoundNamedApps](#config-list-tmpl-revision-bound-named-apps) | 按模板版本获取绑定的已命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details | [Config_ListTmplRevisionBoundUnnamedApps](#config-list-tmpl-revision-bound-unnamed-apps) | 按模板版本获取绑定的未命名版本服务列表 |
| POST | /api/v1/config/biz/{bizId}/template_revisions/list_names_by_template_ids | [Config_ListTmplRevisionNamesByTmplIDs](#config-list-tmpl-revision-names-by-tmpl-i-ds) | 按模板ID获取模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_counts | [Config_ListTmplSetBoundCounts](#config-list-tmpl-set-bound-counts) | 获取模板套餐绑定服务数列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_named_app_details | [Config_ListTmplSetBoundNamedApps](#config-list-tmpl-set-bound-named-apps) | 按模板套餐获取绑定的已命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details | [Config_ListTmplSetBoundUnnamedApps](#config-list-tmpl-set-bound-unnamed-apps) | 按模板套餐获取绑定的未命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/template_sets/list_all_of_biz | [Config_ListTmplSetsOfBiz](#config-list-tmpl-sets-of-biz) | 按服务ID获取模板套餐列表 |
| POST | /api/v1/config/biz/{bizId}/template_spaces/list_by_ids | [Config_ListTmplSpacesByIDs](#config-list-tmpl-spaces-by-i-ds) |  |
| POST | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates | [Config_ListTmplsOfTmplSet](#config-list-tmpls-of-tmpl-set) | 按模板套餐获取模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/process/delete | [Config_OperateDeleteProcess](#config-operate-delete-process) | 一键清除进程缩容实例（从最后一个缩容实例开始清除，按实例状态拆解为停止 / 取消托管 / 直接删除；
进程数量与实例数量一致时无缩容，无需清除） |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/operate | [Config_OperateGenerateConfig](#config-operate-generate-config) | 配置生成操作 |
| POST | /api/v1/config/biz_id/{bizId}/process/operate | [Config_OperateProcess](#config-operate-process) | 进程操作（start、stop、register、unregister、restart、reload、kill） |
| POST | /api/v1/config/biz_id/{bizId}/process/update_register | [Config_OperateUpdateRegisterProcess](#config-operate-update-register-process) | 更新托管信息操作（update_register） |
| GET | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}/preview_bind_process_instance | [Config_PreviewBindProcessInstance](#config-preview-bind-process-instance) | 预览绑定配置模板与进程实例 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/preview | [Config_PreviewConfig](#config-preview-config) | 配置预览 |
| POST | /api/v1/config/biz_id/{bizId}/process/filter_options | [Config_ProcessFilterOptions](#config-process-filter-options) | 进程过滤条件（进程模板/CC 进程范围可能较多，用 POST body 传递，避免 URL 长度限制） |
| GET | /api/v1/config/biz_id/{bizId}/process_instance/{serviceInstanceId} | [Config_ProcessInstance](#config-process-instance) | 根据服务实例查询实例进程列表 |
| POST | /api/v1/config/biz_id/{bizId}/process_template/{serviceTemplateId} | [Config_ProcessTemplate](#config-process-template) | 根据服务模板查询模板进程列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets | [Config_Project_AddTmplsToTmplSets](#config-project-add-tmpls-to-tmpl-sets) | 添加至模板套餐中 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/batch_delete | [Config_Project_BatchDeleteGroups](#config-project-batch-delete-groups) | 批量删除分组 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/batch_delete | [Config_Project_BatchDeleteHook](#config-project-batch-delete-hook) | 批量删除脚本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates | [Config_Project_BatchDeleteTemplate](#config-project-batch-delete-template) | 批量删除模板 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/batch_delete | [Config_Project_BatchDeleteTmplVariable](#config-project-batch-delete-tmpl-variable) | 批量删除模板变量 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions | [Config_Project_BatchUpdateTmplPerms](#config-project-batch-update-tmpl-perms) | 批量更新模板权限 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates | [Config_Project_BatchUpsertTemplates](#config-project-batch-upsert-templates) | 批量创建或更新模板 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialName}/check | [Config_Project_CheckCredentialName](#config-project-check-credential-name) | 检测客户端密钥名称 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps | [Config_Project_CheckTmplSetRefsApps](#config-project-check-tmpl-set-refs-apps) | 检测模板套餐引用的服务 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/credentials | [Config_Project_CreateCredentials](#config-project-create-credentials) | 创建客户端密钥 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/groups | [Config_Project_CreateGroup](#config-project-create-group) | 创建分组 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks | [Config_Project_CreateHook](#config-project-create-hook) | 创建脚本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions | [Config_Project_CreateHookRevision](#config-project-create-hook-revision) | 创建脚本版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates | [Config_Project_CreateTemplate](#config-project-create-template) | 创建模板 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions | [Config_Project_CreateTemplateRevision](#config-project-create-template-revision) | 创建模板版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets | [Config_Project_CreateTemplateSet](#config-project-create-template-set) | 创建模板套餐 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces | [Config_Project_CreateTemplateSpace](#config-project-create-template-space) | 创建模板空间 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables | [Config_Project_CreateTemplateVariable](#config-project-create-template-variable) | 创建模板变量 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/scope/preview | [Config_Project_CredentialScopePreview](#config-project-credential-scope-preview) | 预览客户端密钥关联配置项 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id} | [Config_Project_DeleteCredential](#config-project-delete-credential) | 删除客户端密钥 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId} | [Config_Project_DeleteGroup](#config-project-delete-group) | 删除分组 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_DeleteHook](#config-project-delete-hook) | 删除脚本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_Project_DeleteHookRevision](#config-project-delete-hook-revision) | 删除脚本版本 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} | [Config_Project_DeleteTemplateSet](#config-project-delete-template-set) | 删除模板套餐 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId} | [Config_Project_DeleteTemplateSpace](#config-project-delete-template-space) | 删除模板空间 |
| DELETE | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId} | [Config_Project_DeleteTemplateVariable](#config-project-delete-template-variable) | 删除模板变量 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets | [Config_Project_DeleteTmplsFromTmplSets](#config-project-delete-tmpls-from-tmpl-sets) | 从模板套餐中移出 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/name/{groupName} | [Config_Project_GetGroupByName](#config-project-get-group-by-name) | 按名称获取分组 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_GetHook](#config-project-get-hook) | 获取脚本 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_Project_GetHookRevision](#config-project-get-hook-revision) | 获取脚本版本 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/templates/{templateId}/template_revisions | [Config_Project_GetTemplateRevision](#config-project-get-template-revision) | 获取模板版本 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import/{format} | [Config_Project_ImportOtherFormatTmplVars](#config-project-import-other-format-tmpl-vars) |  |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import | [Config_Project_ImportTemplateVariables](#config-project-import-template-variables) | 批量导入简单文件模板变量 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/groups | [Config_Project_ListAllGroups](#config-project-list-all-groups) | 获取所有分组列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/audits | [Config_Project_ListAudits](#config-project-list-audits) |  |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scopes | [Config_Project_ListCredentialScopes](#config-project-list-credential-scopes) | 获取客户端密钥关联服务的列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/credentials | [Config_Project_ListCredentials](#config-project-list-credentials) | 获取客户端密钥 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId}/released_apps | [Config_Project_ListGroupReleasedApps](#config-project-list-group-released-apps) | 按分组获取服务 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/selector/{labelName} | [Config_Project_ListGroupSelector](#config-project-list-group-selector) | 分组选择器 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/references | [Config_Project_ListHookReferences](#config-project-list-hook-references) | 获取被引用的脚本配置服务列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/references | [Config_Project_ListHookRevReferences](#config-project-list-hook-rev-references) | 获取被引用的脚本版本配置服务列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/list | [Config_Project_ListHookRevisions](#config-project-list-hook-revisions) | 获取脚本版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/query/tags | [Config_Project_ListHookTags](#config-project-list-hook-tags) | 获取脚本标签列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks | [Config_Project_ListHooks](#config-project-list-hooks) | 获取脚本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details | [Config_Project_ListLatestTmplBndUnnmApps](#config-project-list-latest-tmpl-bnd-unnm-apps) | 按最新的模板版本获取未命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details | [Config_Project_ListMulTmplSetBndUnnmApps](#config-project-list-mul-tmpl-set-bnd-unnm-apps) | 按多模板套餐获取绑定的未命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details | [Config_Project_ListMultiTmplBndTmplSets](#config-project-list-multi-tmpl-bnd-tmpl-sets) | 获取服务绑定的模板套餐以及模板列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/list | [Config_Project_ListTemplateRevisions](#config-project-list-template-revisions) | 获取模板版本列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_by_ids | [Config_Project_ListTemplateRevsByIDs](#config-project-list-template-revs-by-i-ds) | 按模板版本ID获取模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets | [Config_Project_ListTemplateSets](#config-project-list-template-sets) | 获取模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/{templateSetId}/template_revisions | [Config_Project_ListTemplateSetsAndRevs](#config-project-list-template-sets-and-revs) | 获取模板套餐下的所有版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces | [Config_Project_ListTemplateSpaces](#config-project-list-template-spaces) | 获取模板空间列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/list | [Config_Project_ListTemplateVariables](#config-project-list-template-variables) | 获取模板变量列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list | [Config_Project_ListTemplates](#config-project-list-templates) | 获取模板列表(全部配置文件) |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/templates/list_by_ids | [Config_Project_ListTemplatesByIDs](#config-project-list-templates-by-i-ds) | 按模板ID获取模板列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list_not_bound | [Config_Project_ListTemplatesNotBound](#config-project-list-templates-not-bound) | 获取未绑定的模板列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_counts | [Config_Project_ListTmplBoundCounts](#config-project-list-tmpl-bound-counts) | 获取模板绑定服务数列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details | [Config_Project_ListTmplBoundTmplSets](#config-project-list-tmpl-bound-tmpl-sets) | 获取服务绑定的模板套餐列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details | [Config_Project_ListTmplBoundUnnamedApps](#config-project-list-tmpl-bound-unnamed-apps) | 获取模板绑定的服务列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts | [Config_Project_ListTmplRevBoundCounts](#config-project-list-tmpl-rev-bound-counts) | 获取模板版本绑定服务数列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details | [Config_Project_ListTmplRevBoundNamedApps](#config-project-list-tmpl-rev-bound-named-apps) | 按模板版本获取绑定的已命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details | [Config_Project_ListTmplRevBoundUnnmApps](#config-project-list-tmpl-rev-bound-unnm-apps) | 按模板版本获取绑定的未命名版本服务列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_names_by_template_ids | [Config_Project_ListTmplRevNamesByTmplIDs](#config-project-list-tmpl-rev-names-by-tmpl-i-ds) | 按模板ID获取模板版本列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details | [Config_Project_ListTmplSetBoundUnnmApps](#config-project-list-tmpl-set-bound-unnm-apps) | 按模板套餐获取绑定的未命名版本服务列表 |
| GET | /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/list_all_of_biz | [Config_Project_ListTmplSetsOfBiz](#config-project-list-tmpl-sets-of-biz) | 按服务ID获取模板套餐列表 |
| POST | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates | [Config_Project_ListTmplsOfTmplSet](#config-project-list-tmpls-of-tmpl-set) | 按模板套餐获取模板列表 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/publish | [Config_Project_PublishHookRevision](#config-project-publish-hook-revision) | 上线脚本版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id} | [Config_Project_UpdateCredential](#config-project-update-credential) | 更新客户端密钥 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{credentialId}/scope | [Config_Project_UpdateCredentialScope](#config-project-update-credential-scope) | 更新客户端密钥关联服务规则 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId} | [Config_Project_UpdateGroup](#config-project-update-group) | 更新分组 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId} | [Config_Project_UpdateHook](#config-project-update-hook) | 更新脚本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_Project_UpdateHookRevision](#config-project-update-hook-revision) | 更新脚本版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions | [Config_Project_UpdateTemplateRevision](#config-project-update-template-revision) | 更新模板版本 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} | [Config_Project_UpdateTemplateSet](#config-project-update-template-set) | 更新模板套餐 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId} | [Config_Project_UpdateTemplateSpace](#config-project-update-template-space) | 更新模板空间 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId} | [Config_Project_UpdateTemplateVariable](#config-project-update-template-variable) | 更新模板变量 |
| POST | /api/v1/config/update/strategy/publish/publish/release_id/{releaseId}/app_id/{appId}/biz_id/{bizId} | [Config_Publish](#config-publish) | 发布指定版本 |
| PUT | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/publish | [Config_PublishHookRevision](#config-publish-hook-revision) | 上线脚本版本 |
| POST | /api/v1/config/biz_id/{bizId}/config_instances/push | [Config_PushConfig](#config-push-config) | 配置下发 |
| DELETE | /api/v1/config/biz/{bizId}/apps/{appId}/template_set/{templateSetId} | [Config_RemoveAppBoundTmplSet](#config-remove-app-bound-tmpl-set) | 移除服务引用的模板套餐 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/clients/retry | [Config_RetryClients](#config-retry-clients) | 重试客户端拉取 |
| POST | /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/retry | [Config_RetryTasks](#config-retry-tasks) | 重试失败的任务 |
| GET | /api/v1/config/biz_id/{bizId}/service_instance/{moduleId} | [Config_ServiceInstance](#config-service-instance) | 根据模块获取服务实例列表 |
| GET | /api/v1/config/biz_id/{bizId}/service_template | [Config_ServiceTemplate](#config-service-template) | 根据业务查询服务模板列表 |
| POST | /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/submit | [Config_SubmitPublishApprove](#config-submit-publish-approve) | 上线服务版本 |
| POST | /api/v1/config/biz_id/{bizId}/sync/cmdb_gse_status | [Config_SyncCmdbGseStatus](#config-sync-cmdb-gse-status) | 同步cc和gse状态 |
| POST | /api/v1/config/task_batch/statistics/failure_tasks | [Config_TaskFailureTasks](#config-task-failure-tasks) | 进程操作任务失败明细（与统计共用筛选条件） |
| POST | /api/v1/config/task_batch/statistics | [Config_TaskStatistics](#config-task-statistics) | 进程操作任务统计（概览 + 三个图表）。
跨业务统计，仅按时间范围与人员过滤，不判断用户业务权限。 |
| POST | /api/v1/config/undelete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} | [Config_UnDeleteConfigItem](#config-un-delete-config-item) | 恢复文件配置项 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undelete | [Config_UnDeleteKv](#config-un-delete-kv) | 恢复键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/undeprecate | [Config_UnDeprecateRelease](#config-un-deprecate-release) | 撤回废弃服务版本 |
| POST | /api/v1/config/undo/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} | [Config_UndoConfigItem](#config-undo-config-item) | 撤销文件配置项 |
| POST | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undo | [Config_UndoKv](#config-undo-kv) | 撤销修改的键值配置项 |
| PUT | /api/v1/config/update/app/app/app_id/{appId}/biz_id/{bizId} | [Config_UpdateApp](#config-update-app) | 更新服务 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_revisions | [Config_UpdateAppBoundTmplRevisions](#config-update-app-bound-tmpl-revisions) | 替换服务引用后的模板版本 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId} | [Config_UpdateAppTemplateBinding](#config-update-app-template-binding) | 更新绑定服务的模板 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/template_variables | [Config_UpdateAppTmplVariables](#config-update-app-tmpl-variables) | 更新未命名服务版本变量 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id} | [Config_UpdateClientQuery](#config-update-client-query) | 更新客户端查询条件 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/config_hooks | [Config_UpdateConfigHook](#config-update-config-hook) | 引用前后置脚本 |
| PUT | /api/v1/config/update/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} | [Config_UpdateConfigItem](#config-update-config-item) | 更新文件配置项 |
| PUT | /api/v1/config/biz_id/{bizId}/config_template/{configTemplateId} | [Config_UpdateConfigTemplate](#config-update-config-template) | 编辑配置模板 |
| PUT | /api/v1/config/biz_id/{bizId}/credential | [Config_UpdateCredential](#config-update-credential) | 更新客户端密钥 |
| PUT | /api/v1/config/biz_id/{bizId}/credential/{credentialId}/scope | [Config_UpdateCredentialScope](#config-update-credential-scope) | 更新客户端密钥关联服务规则 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId} | [Config_UpdateEnvironment](#config-update-environment) | 更新环境 |
| PUT | /api/v1/config/biz/{bizId}/groups/{groupId} | [Config_UpdateGroup](#config-update-group) | 更新分组 |
| PUT | /api/v1/config/biz/{bizId}/hooks/{hookId} | [Config_UpdateHook](#config-update-hook) | 更新脚本 |
| PUT | /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} | [Config_UpdateHookRevision](#config-update-hook-revision) | 更新脚本版本 |
| PUT | /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key} | [Config_UpdateKv](#config-update-kv) | 更新键值配置项 |
| PUT | /api/v1/config/biz/{bizId}/projects/{projectId} | [Config_UpdateProject](#config-update-project) | 更新项目 |
| PUT | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId} | [Config_UpdateTemplate](#config-update-template) | 更新模板 |
| PUT | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions | [Config_UpdateTemplateRevision](#config-update-template-revision) | 更新模板版本 |
| PUT | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} | [Config_UpdateTemplateSet](#config-update-template-set) | 更新模板套餐 |
| PUT | /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId} | [Config_UpdateTemplateSpace](#config-update-template-space) | 更新模板空间 |
| PUT | /api/v1/config/biz/{bizId}/template_variables/{templateVariableId} | [Config_UpdateTemplateVariable](#config-update-template-variable) | 更新模板变量 |

### kv相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /api/v1/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/kvs/export | [export_kvs](#export-kvs) | 导出服务的 kv（release_id 为 0 时导出未命名版本） |

### 变量相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/variables/export | [export_app_variables](#export-app-variables) | 导出服务未命名版本的变量 |
| GET | /api/v1/config/biz/{biz_id}/projects/{project_id}/variables/export | [export_global_variables](#export-global-variables) | 导出项目下的全局变量 |
| GET | /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/variables/export | [export_released_app_variables](#export-released-app-variables) | 导出服务已命名版本的变量 |

### 文件相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /api/v1/biz/{biz_id}/content/multipart/complete | [complete_multipart_upload](#complete-multipart-upload) | 完成文件分块上传 |
| POST | /api/v1/biz/{biz_id}/content/upload/confirm | [confirm_content_upload](#confirm-content-upload) | 确认文件内容上传 |
| POST | /api/v1/biz/{biz_id}/content/upload_url | [create_content_upload_url](#create-content-upload-url) | 申请文件内容上传链接 |
| GET | /api/v1/biz/{biz_id}/content/download | [download_content](#download-content) | 下载文件内容 |
| GET | /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/config_item/export_url | [get_config_items_export_url](#get-config-items-export-url) | 获取配置项压缩包下载链接 |
| GET | /api/v1/biz/{biz_id}/content/download_url | [get_content_download_url](#get-content-download-url) | 获取文件内容下载URL |
| GET | /api/v1/biz/{biz_id}/content/metadata | [get_content_metadata](#get-content-metadata) | 获取文件内容元数据 |
| GET | /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/{template_id}/export_url | [get_template_export_url](#get-template-export-url) | 获取模板压缩包下载链接 |
| POST | /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/config_item/import_by_transfer | [import_config_items_by_transfer](#import-config-items-by-transfer) | 按中转文件导入配置项 |
| POST | /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/import_by_transfer | [import_templates_by_transfer](#import-templates-by-transfer) | 按中转文件导入模板 |
| POST | /api/v1/biz/{biz_id}/content/multipart/init | [init_multipart_upload](#init-multipart-upload) | 初始化文件分块上传 |
| POST | /api/v1/inner/biz/{biz_id}/content/multipart/complete | [inner_complete_multipart_upload](#inner-complete-multipart-upload) | 完成文件分块上传（内部调用） |
| POST | /api/v1/inner/biz/{biz_id}/content/multipart/init | [inner_init_multipart_upload](#inner-init-multipart-upload) | 初始化文件分块上传（内部调用） |
| PUT | /api/v1/inner/biz/{biz_id}/content/multipart/upload | [inner_multipart_upload](#inner-multipart-upload) | 分块上传文件内容（内部调用） |
| PUT | /api/v1/inner/biz/{biz_id}/content/upload | [inner_upload_content](#inner-upload-content) | 上传文件内容（内部调用） |
| PUT | /api/v1/biz/{biz_id}/content/multipart/upload | [multipart_upload](#multipart-upload) | 分块上传文件内容 |
| PUT | /api/v1/biz/{biz_id}/content/upload | [upload_content](#upload-content) | 上传文件内容 |

### 系统相关

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| GET | /api/v1/inner/feature_flags | [get_feature_flags](#get-feature-flags) | 获取特性开关及资源限制配置 |
| GET | /api/v1/feature_flags | [get_ui_feature_flags](#get-ui-feature-flags) | 获取特性开关及资源限制配置（页面使用） |
| GET | /api/v1/auth/user/info | [get_user_info](#get-user-info) | 获取当前登录用户信息 |
| GET | /api/v1/announcements | [list_announcements](#list-announcements) | 获取通知中心的当前公告 |

### 进程配置

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /api/v1/config/biz_id/{biz_id}/process_config_view/enable | [enable_process_config_view](#enable-process-config-view) | 业务自助开启进程与配置管理 |

## 接口详情

### <span id="auth-check-permission"></span> 权限中心权限检测 (*Auth_CheckPermission*)

```
POST /api/v1/auth/iam/permission/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| resources | \[\][PbasResourceAttribute](#pbas-resource-attribute) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/auth/iam/permission/check HTTP/1.1
Content-Type: application/json

{
  "resources": [
    {
      "basic": {
        "action": "",
        "resourceId": 0,
        "type": ""
      },
      "bizId": 0,
      "environmentId": 0,
      "projectId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="auth-pull-resource"></span> 权限中心和审计中心拉取资源实例 (*Auth_PullResource*)

```
POST /api/v1/auth/iam/find/resource
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| filter | [interface{}](#interface) |  |  |
| method | string |  |  |
| page | [PbasPage](#pbas-page) |  |  |
| requires | []string |  |  |
| type | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/auth/iam/find/resource HTTP/1.1
Content-Type: application/json

{
  "filter": {},
  "method": "",
  "page": {
    "limit": 0,
    "offset": 0,
    "page": 0,
    "pageSize": 0
  },
  "requires": [
    {}
  ],
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-add-tmpls-to-tmpl-sets"></span> 添加至模板套餐中 (*Config_AddTmplsToTmplSets*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "noSetSpecified": false,
  "templateIds": [
    {}
  ],
  "templateSetIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-approval-callback"></span> ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 (*Config_ApprovalCallback*)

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
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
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
  "envId": 0,
  "projectId": 0,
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

### <span id="config-approve"></span> 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 (*Config_Approve*)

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

### <span id="config-batch-delete-config-items"></span> 批量删除文件配置项 (*Config_BatchDeleteConfigItems*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items/batch_delete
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
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items/batch_delete HTTP/1.1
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

### <span id="config-batch-delete-groups"></span> 批量删除分组 (*Config_BatchDeleteGroups*)

```
POST /api/v1/config/biz/{bizId}/groups/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 需批量操作的ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/groups/batch_delete HTTP/1.1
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

### <span id="config-batch-delete-hook"></span> 批量删除脚本 (*Config_BatchDeleteHook*)

```
POST /api/v1/config/biz/{bizId}/hooks/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| force | boolean |  | 是否强制删除 |
| ids | []int64 (formatted integer) |  | 脚本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/hooks/batch_delete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "force": false,
  "ids": [
    {}
  ]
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

### <span id="config-batch-delete-template"></span> 批量删除模板 (*Config_BatchDeleteTemplate*)

```
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| force | boolean |  | 是否强制删除：是=true，否=false |
| projectId | int64 (formatted integer) |  | 项目ID |
| templateIds | string |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-batch-delete-template-variable"></span> 批量删除模板变量 (*Config_BatchDeleteTemplateVariable*)

```
POST /api/v1/config/biz/{bizId}/template_variables/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 需批量操作的ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_variables/batch_delete HTTP/1.1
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

### <span id="config-batch-un-delete-config-item"></span> 批量恢复文件配置项 (*Config_BatchUnDeleteConfigItem*)

```
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/config_items/batch_undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ids | []int64 (formatted integer) |  | 文件配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/config_items/batch_undelete HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-batch-un-delete-kv"></span> 批量恢复键值配置项 (*Config_BatchUnDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| keys | []string |  | 配置项名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/batch_undelete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "keys": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-batch-update-template-permissions"></span> 批量更新模板权限 (*Config_BatchUpdateTemplatePermissions*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| appIds | []int64 (formatted integer) |  | 服务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| privilege | string |  | 文件权限 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| user | string |  | 用户名 |
| userGroup | string |  | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions HTTP/1.1
Content-Type: application/json

{
  "appIds": [
    {}
  ],
  "exclusionOperation": false,
  "noSetSpecified": false,
  "privilege": "644",
  "templateIds": [
    {}
  ],
  "user": "",
  "userGroup": ""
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

### <span id="config-batch-upsert-templates"></span> 批量创建或更新模板 (*Config_BatchUpsertTemplates*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| items | \[\][PbcsBatchUpsertTemplatesReqItem](#pbcs-batch-upsert-templates-req-item) |  |  |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID，需要添加至某个套餐中 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "byteSize": "",
      "charset": "",
      "fileMode": "",
      "fileType": "",
      "id": 0,
      "md5": "",
      "memo": "",
      "name": "",
      "path": "",
      "privilege": "644",
      "sign": "",
      "user": "",
      "userGroup": ""
    }
  ],
  "templateSetIds": [
    {}
  ]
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

### <span id="config-check-app-template-binding"></span> 检测服务绑定的模板套餐 (*Config_CheckAppTemplateBinding*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/conflict_check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/conflict_check HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-check-client-query-name"></span> 检测客户端查询条件名 (*Config_CheckClientQueryName*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/check_exists
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| name | string |  | 搜索条件名 |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/check_exists HTTP/1.1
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

### <span id="config-check-release-name"></span> 检测服务版本名 (*Config_CheckReleaseName*)

```
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/release/{name}/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| name | string | ✓ | 服务版本名 |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/release/{name}/check HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-check-template-set-references-apps"></span> 检测模板套餐引用的服务 (*Config_CheckTemplateSetReferencesApps*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| items | \[\][PbcsCheckTemplateSetReferencesAppsReqItem](#pbcs-check-template-set-references-apps-req-item) |  |  |
| templateSetIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "id": 0,
      "name": ""
    }
  ],
  "templateSetIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-annotation-statistics"></span> 客户端附加信息统计 (*Config_ClientAnnotationStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/annotation_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/annotation_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-config-version-statistics"></span> 客户端配置版本统计 (*Config_ClientConfigVersionStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/config_version_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/config_version_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-label-statistics"></span> 客户端标签统计 (*Config_ClientLabelStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/label_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/label_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-pull-statistics"></span> 客户端拉取状态统计 (*Config_ClientPullStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-pull-trend-statistics"></span> 客户端拉取趋势统计 (*Config_ClientPullTrendStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_trend_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/pull_trend_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-specific-failed-reason"></span> 获取客户端失败原因 (*Config_ClientSpecificFailedReason*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/specific_failed_reason
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/specific_failed_reason HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-client-version-statistics"></span> 客户端组件版本统计 (*Config_ClientVersionStatistics*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/version_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/version_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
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

### <span id="config-compare-config"></span> 配置对比 (*Config_CompareConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/compare
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessId | int64 (formatted integer) |  | CC进程ID |
| configVersionId | int64 (formatted integer) |  | 配置模版版本ID |
| moduleInstSeq | int64 (formatted integer) |  | 模块下的递增ID序号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/compare HTTP/1.1
Content-Type: application/json

{
  "ccProcessId": 0,
  "configVersionId": 0,
  "moduleInstSeq": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-compare-config-item-conflicts"></span> 文件服务以及和其他服务版本之间对比 (*Config_CompareConfigItemConflicts*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/config_item_conflicts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| otherAppId | int64 (formatted integer) |  | 需对比其他的服务ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| releaseId | int64 (formatted integer) |  | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/config_item_conflicts HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-compare-kv-conflicts"></span> 键值服务以及和其他服务版本之间对比 (*Config_CompareKvConflicts*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/kv_conflicts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| otherAppId | int64 (formatted integer) |  | 其他服务ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| releaseId | int64 (formatted integer) |  | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/kv_conflicts HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-config-generate-status"></span> 配置生成状态 (*Config_ConfigGenerateStatus*)

```
POST /api/v1/config/biz_id/{bizId}/config_generate/status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| batchId | int64 (formatted integer) |  | 任务批次ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_generate/status HTTP/1.1
Content-Type: application/json

{
  "batchId": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-config-template-variable"></span> 配置模板变量 (*Config_ConfigTemplateVariable*)

```
GET /api/v1/config/biz_id/{bizId}/config_template_variables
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
GET /api/v1/config/biz_id/{bizId}/config_template_variables HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-create-app"></span> 创建服务 (*Config_CreateApp*)

```
POST /api/v1/config/create/app/app/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| alias | string | ✓ | 服务别名 |
| approveType | string |  | 审批类型：会签=count_sign、或签=or_sign |
| approver | string |  | 审批人列表 |
| configType | string | ✓ | 服务类型：文件型=file, 键值型=kv |
| dataType | string | ✓ | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |
| isApprove | boolean |  | 是否需要审批：是=true，否=false |
| memo | string |  | 服务描述 |
| name | string | ✓ | 服务名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/create/app/app/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "alias": "",
  "approveType": "",
  "approver": "",
  "configType": "",
  "dataType": "",
  "isApprove": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-app-template-binding"></span> 创建绑定服务的模板(暂无用到) (*Config_CreateAppTemplateBinding*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-client-query"></span> 创建客户端查询条件 (*Config_CreateClientQuery*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/client_querys
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| searchCondition | [interface{}](#interface) |  | 搜索的值 |
| searchName | string |  | 搜索条件 |
| searchType | string |  | 搜索类型：recent、common |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/client_querys HTTP/1.1
Content-Type: application/json

{
  "searchCondition": {},
  "searchName": "",
  "searchType": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-config-item"></span> 创建文件配置项 (*Config_CreateConfigItem*)

```
POST /api/v1/config/create/config_item/config_item/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 文件描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户权限名 |
| userGroup | string | ✓ | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/create/config_item/config_item/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "",
  "sign": "",
  "user": "",
  "userGroup": ""
}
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
| isDraft | boolean |  | 本次保存的这条版本记录是否作为草稿（版本级），草稿版本不参与配置下发 |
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
  "isDraft": false,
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

### <span id="config-create-default-tmpl-space"></span> 创建模板默认空间(仅由系统本身调用) (*Config_CreateDefaultTmplSpace*)

```
POST /api/v1/config/template_spaces/default
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) |  | 业务ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/template_spaces/default HTTP/1.1
Content-Type: application/json

{
  "bizId": 0,
  "projectId": 0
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

### <span id="config-create-group"></span> 创建分组 (*Config_CreateGroup*)

```
POST /api/v1/config/biz/{bizId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindApps | []int64 (formatted integer) |  | 绑定的服务 |
| mode | string |  | 分组枚举类型：custom,debug |
| name | string | ✓ | 分组名称 |
| public | boolean | ✓ | 服务可见范围，公开=true，指定服务=false |
| selector | [interface{}](#interface) | ✓ | 标签选择器：op=(eq、ne、gt、ge...)等操作符 |
| uid | string |  | debug UID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/groups HTTP/1.1
Content-Type: application/json

{
  "bindApps": [
    {}
  ],
  "mode": "",
  "name": "",
  "public": false,
  "selector": {},
  "uid": ""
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

### <span id="config-create-hook-revision"></span> 创建脚本版本 (*Config_CreateHookRevision*)

```
POST /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| content | string | ✓ | 脚本内容 |
| memo | string |  | 版本描述 |
| name | string | ✓ | 版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": ""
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

### <span id="config-create-template"></span> 创建模板 (*Config_CreateTemplate*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 模板描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID，需要添加至某个套餐中 |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "templateSetIds": [
    {}
  ],
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-template-revision"></span> 创建模板版本 (*Config_CreateTemplateRevision*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-template-set"></span> 创建模板套餐 (*Config_CreateTemplateSet*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| boundApps | []int64 (formatted integer) |  | 绑定的服务 |
| memo | string |  | 模板套餐描述 |
| name | string | ✓ | 模板套餐名称 |
| public | boolean | ✓ | 服务可见范围，公开=true，指定服务=false |
| templateIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets HTTP/1.1
Content-Type: application/json

{
  "boundApps": [
    {}
  ],
  "memo": "",
  "name": "",
  "public": false,
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-create-template-space"></span> 创建模板空间 (*Config_CreateTemplateSpace*)

```
POST /api/v1/config/biz/{bizId}/template_spaces
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| memo | string |  | 模板空间描述 |
| name | string | ✓ | 模板空间名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces HTTP/1.1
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

### <span id="config-create-template-variable"></span> 创建模板变量 (*Config_CreateTemplateVariable*)

```
POST /api/v1/config/biz/{bizId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| defaultVal | string |  | 默认值 |
| memo | string |  | 变量描述 |
| name | string | ✓ | 变量名称 |
| type | string | ✓ | 变量类型：string、number |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_variables HTTP/1.1
Content-Type: application/json

{
  "defaultVal": "",
  "memo": "",
  "name": "",
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-credential-scope-preview"></span> 预览客户端密钥关联配置项 (*Config_CredentialScopePreview*)

```
GET /api/v1/config/biz_id/{bizId}/credential/scope/preview
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| appName | string |  | 服务名称 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| scope | string |  | 关联规则 |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/credential/scope/preview HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-app"></span> 删除服务 (*Config_DeleteApp*)

```
DELETE /api/v1/config/delete/app/app/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/delete/app/app/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-app-bound-tmpl-sets"></span> 移除服务引用的模板套餐(暂未用到) (*Config_DeleteAppBoundTmplSets*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetIds | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_sets HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-app-template-binding"></span> 删除绑定服务的模板 (*Config_DeleteAppTemplateBinding*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-client-query"></span> 删除客户端查询条件 (*Config_DeleteClientQuery*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 客户端查询条件ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-config-item"></span> 删除文件配置项 (*Config_DeleteConfigItem*)

```
DELETE /api/v1/config/delete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId}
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
DELETE /api/v1/config/delete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json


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

### <span id="config-delete-credential"></span> 删除客户端密钥 (*Config_DeleteCredential*)

```
DELETE /api/v1/config/biz_id/{bizId}/credential
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) |  | 客户端密钥ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz_id/{bizId}/credential HTTP/1.1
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

### <span id="config-delete-group"></span> 删除分组 (*Config_DeleteGroup*)

```
DELETE /api/v1/config/biz/{bizId}/groups/{groupId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/groups/{groupId} HTTP/1.1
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

### <span id="config-delete-hook-revision"></span> 删除脚本版本 (*Config_DeleteHookRevision*)

```
DELETE /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| force | boolean |  | 是否强制：是=true，否=false |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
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

### <span id="config-delete-release"></span> 删除服务版本 (*Config_DeleteRelease*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}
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
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-template"></span> 删除模板 (*Config_DeleteTemplate*)

```
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| force | boolean |  | 是否强制：是=true，否=false |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-template-set"></span> 删除模板套餐 (*Config_DeleteTemplateSet*)

```
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| force | boolean |  | 是否强制：是=true，否=false |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-template-space"></span> 删除模板空间 (*Config_DeleteTemplateSpace*)

```
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-template-variable"></span> 删除模板变量 (*Config_DeleteTemplateVariable*)

```
DELETE /api/v1/config/biz/{bizId}/template_variables/{templateVariableId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateVariableId | int64 (formatted integer) | ✓ | 模板变量ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/template_variables/{templateVariableId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-delete-tmpls-from-tmpl-sets"></span> 从模板套餐中移出 (*Config_DeleteTmplsFromTmplSets*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "noSetSpecified": false,
  "templateIds": [
    {}
  ],
  "templateSetIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-deprecate-release"></span> 废弃服务版本 (*Config_DeprecateRelease*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/deprecate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/deprecate HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-approval-callback"></span> ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 (*Config_Env_ApprovalCallback*)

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
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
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
  "envId": 0,
  "projectId": 0,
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

### <span id="config-env-approve"></span> 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 (*Config_Env_Approve*)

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

### <span id="config-env-batch-delete-config-items"></span> 批量删除文件配置项 (*Config_Env_BatchDeleteConfigItems*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_delete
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
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_delete HTTP/1.1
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

### <span id="config-env-batch-un-delete-config-item"></span> 批量恢复文件配置项 (*Config_Env_BatchUnDeleteConfigItem*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| ids | []int64 (formatted integer) |  | 文件配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/batch_undelete HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-batch-un-delete-kv"></span> 批量恢复键值配置项 (*Config_Env_BatchUnDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| keys | []string |  | 配置项名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/batch_undelete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "keys": [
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

### <span id="config-env-check-app-template-binding"></span> 检测服务绑定的模板套餐 (*Config_Env_CheckAppTemplateBinding*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/conflict_check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/conflict_check HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-check-client-query-name"></span> 检测客户端查询条件名 (*Config_Env_CheckClientQueryName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/check_exists
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| name | string |  | 搜索条件名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/check_exists HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-check-release-name"></span> 检测服务版本名 (*Config_Env_CheckReleaseName*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/release_names/{name}/check
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| name | string | ✓ | 服务版本名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/release_names/{name}/check HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-client-annotation-statistics"></span> 客户端附加信息统计 (*Config_Env_ClientAnnotationStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/annotation_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/annotation_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-config-version-statistics"></span> 客户端配置版本统计 (*Config_Env_ClientConfigVersionStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/config_version_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/config_version_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-label-statistics"></span> 客户端标签统计 (*Config_Env_ClientLabelStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/label_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/label_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-pull-statistics"></span> 客户端拉取状态统计 (*Config_Env_ClientPullStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-pull-trend-statistics"></span> 客户端拉取趋势统计 (*Config_Env_ClientPullTrendStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_trend_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/pull_trend_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-specific-failed-reason"></span> 获取客户端失败原因 (*Config_Env_ClientSpecificFailedReason*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/specific_failed_reason
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/specific_failed_reason HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-client-version-statistics"></span> 客户端组件版本统计 (*Config_Env_ClientVersionStatistics*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/version_statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| foreignKeys | [interface{}](#interface) |  | 副维度的数据 |
| isDuplicates | boolean |  | 拉取趋势是否去重 |
| lastHeartbeatTime | int64 (formatted string) |  | 心跳时间 |
| primaryKey | string |  | 区分标签的主维度 |
| pullTime | int64 (formatted string) |  | 拉取趋势时间 |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/version_statistics HTTP/1.1
Content-Type: application/json

{
  "foreignKeys": {},
  "isDuplicates": false,
  "lastHeartbeatTime": "",
  "primaryKey": "",
  "pullTime": "",
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  }
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-clone-app"></span> 克隆服务 (*Config_Env_CloneApp*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/clone
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| alias | string |  | 服务别名 |
| approveType | string |  | 审批类型：会签=count_sign、或签=or_sign |
| approver | string |  | 审批人列表 |
| bindings | \[\][PbcsCloneAppReqTemplateBinding](#pbcs-clone-app-req-template-binding) |  |  |
| configItems | \[\][PbcsCloneAppReqConfigItem](#pbcs-clone-app-req-config-item) |  |  |
| configType | string |  | 数据格式：文件型=file, 键值型=kv |
| dataType | string |  | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |
| isApprove | boolean |  | 是否需要审批：是=true，否=false |
| kvItems | \[\][PbcsCloneAppReqKv](#pbcs-clone-app-req-kv) |  |  |
| memo | string |  | 服务描述 |
| name | string |  | 服务名称 |
| postHookId | int64 (formatted integer) |  | 后置脚本：脚本ID |
| preHookId | int64 (formatted integer) |  | 前置脚本：脚本ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/clone HTTP/1.1
Content-Type: application/json

{
  "alias": "",
  "approveType": "",
  "approver": "",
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
  "configItems": [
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
  "configType": "",
  "dataType": "",
  "isApprove": false,
  "kvItems": [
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
  "memo": "",
  "name": "",
  "postHookId": 0,
  "preHookId": 0,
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

### <span id="config-env-compare-config-item-conflicts"></span> 文件服务以及和其他服务版本之间对比 (*Config_Env_CompareConfigItemConflicts*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_item_conflicts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| otherAppId | int64 (formatted integer) |  | 需对比其他的服务ID |
| releaseId | int64 (formatted integer) |  | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_item_conflicts HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-compare-kv-conflicts"></span> 键值服务以及和其他服务版本之间对比 (*Config_Env_CompareKvConflicts*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kv_conflicts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| otherAppId | int64 (formatted integer) |  | 其他服务ID |
| releaseId | int64 (formatted integer) |  | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kv_conflicts HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-create-app"></span> 创建服务 (*Config_Env_CreateApp*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| alias | string | ✓ | 服务别名 |
| approveType | string |  | 审批类型：会签=count_sign、或签=or_sign |
| approver | string |  | 审批人列表 |
| configType | string | ✓ | 服务类型：文件型=file, 键值型=kv |
| dataType | string | ✓ | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |
| isApprove | boolean |  | 是否需要审批：是=true，否=false |
| memo | string |  | 服务描述 |
| name | string | ✓ | 服务名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps HTTP/1.1
Content-Type: application/json

{
  "alias": "",
  "approveType": "",
  "approver": "",
  "configType": "",
  "dataType": "",
  "isApprove": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-create-app-template-binding"></span> 创建绑定服务的模板(暂无用到) (*Config_Env_CreateAppTemplateBinding*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-create-client-query"></span> 创建客户端查询条件 (*Config_Env_CreateClientQuery*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| searchCondition | [interface{}](#interface) |  | 搜索的值 |
| searchName | string |  | 搜索条件 |
| searchType | string |  | 搜索类型：recent、common |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys HTTP/1.1
Content-Type: application/json

{
  "searchCondition": {},
  "searchName": "",
  "searchType": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-create-config-item"></span> 创建文件配置项 (*Config_Env_CreateConfigItem*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 文件描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户权限名 |
| userGroup | string | ✓ | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "",
  "sign": "",
  "user": "",
  "userGroup": ""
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

### <span id="config-env-delete-app"></span> 删除服务 (*Config_Env_DeleteApp*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-delete-client-query"></span> 删除客户端查询条件 (*Config_Env_DeleteClientQuery*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 客户端查询条件ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-delete-config-item"></span> 删除文件配置项 (*Config_Env_DeleteConfigItem*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}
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
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} HTTP/1.1
Content-Type: application/json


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

### <span id="config-env-delete-release"></span> 删除服务版本 (*Config_Env_DeleteRelease*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}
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
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-deprecate-release"></span> 废弃服务版本 (*Config_Env_DeprecateRelease*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/deprecate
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
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/deprecate HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-find-near-expiry-cert-kvs"></span> 查找临近到期证书 (*Config_Env_FindNearExpiryCertKvs*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/near_certificate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| days | int64 (formatted integer) |  | 单位天，获取在指定天数内即将过期的证书 |
| limit | int64 (formatted integer) |  | 每页条数 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/near_certificate HTTP/1.1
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

### <span id="config-env-get-app"></span> 获取服务 (*Config_Env_GetApp*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} HTTP/1.1
Content-Type: application/json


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

### <span id="config-env-get-app-tmpl-variable-refs"></span> 获取未命名服务版本被引用的变量 (*Config_Env_GetAppTmplVariableRefs*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables_references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables_references HTTP/1.1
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

### <span id="config-env-get-last-publish"></span> config env get last publish (*Config_Env_GetLastPublish*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/publish HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-last-select"></span> config env get last select (*Config_Env_GetLastSelect*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/select
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/last/select HTTP/1.1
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

### <span id="config-env-get-released-app-bound-tmpl-rev"></span> 查看已发布版本服务的模板版本详情 (*Config_Env_GetReleasedAppBoundTmplRev*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-get-released-app-tmpl-var-refs"></span> 获取服务版本下被引用的变量 (*Config_Env_GetReleasedAppTmplVarRefs*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables_references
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
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables_references HTTP/1.1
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

### <span id="config-env-get-releases-status"></span> config env get releases status (*Config_Env_GetReleasesStatus*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/status HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-import-from-template-set-to-app"></span> 配置服务引用模版套餐 (*Config_Env_ImportFromTemplateSetToApp*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/import_template_set
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][ImportFromTemplateSetToAppReqBinding](#import-from-template-set-to-app-req-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/import_template_set HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateName": "",
          "templateRevisionId": 0,
          "templateRevisionName": ""
        }
      ],
      "templateSetId": 0,
      "templateSetName": "",
      "templateSpaceId": 0,
      "templateSpaceName": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-import-kvs"></span> 批量导出文本格式键值配置项 (*Config_Env_ImportKvs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{format}/import
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| format | string | ✓ | 导入文件的格式：json、yaml |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| data | string |  | 导入的数据 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{format}/import HTTP/1.1
Content-Type: application/json

{
  "data": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-all-released-config-items"></span> 列出所有已发布的配置项 (*Config_Env_ListAllReleasedConfigItems*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/published/all
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/published/all HTTP/1.1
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

### <span id="config-env-list-app-groups"></span> 按服务获取分组 (*Config_Env_ListAppGroups*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/groups HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-list-app-template-bindings"></span> 按服务获取绑定的模板列表 (*Config_Env_ListAppTemplateBindings*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-list-app-tmpl-variables"></span> 获取未命名服务版本模板变量 (*Config_Env_ListAppTmplVariables*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables HTTP/1.1
Content-Type: application/json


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

### <span id="config-env-list-client-events"></span> 获取客户端拉取记录列表 (*Config_Env_ListClientEvents*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_events/{clientId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| clientId | int64 (formatted integer) | ✓ | 客户端ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| endTime | string |  | 结束时间 |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | [PbcsListClientEventsReqOrder](#pbcs-list-client-events-req-order) |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| startTime | string |  | 开始时间 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_events/{clientId} HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "endTime": "",
  "limit": 0,
  "order": {
    "asc": "id,name,...",
    "desc": "id,name,..."
  },
  "searchValue": "",
  "start": 0,
  "startTime": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-client-label-and-annotation"></span> 获取客户端标签和附加信息列表 (*Config_Env_ListClientLabelAndAnnotation*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/labels_and_annotations
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| lastHeartbeatTime | int64 (formatted string) |  | 最后心跳时间 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/labels_and_annotations HTTP/1.1
Content-Type: application/json

{
  "lastHeartbeatTime": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-client-querys"></span> 获取客户端查询条件列表 (*Config_Env_ListClientQuerys*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchType | string |  | 搜索类型：recent、common |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-list-clients"></span> 获取客户端列表 (*Config_Env_ListClients*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| lastHeartbeatTime | int64 (formatted string) |  | 最后心跳时间 |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | [PbcsListClientsReqOrder](#pbcs-list-clients-req-order) |  |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "lastHeartbeatTime": "2024-11-14 17:53:47",
  "limit": 0,
  "order": {
    "asc": "id,name,...",
    "desc": "id,name,..."
  },
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-config-item-by-tuple"></span> 按绝对路径获取文件配置项列表 (*Config_Env_ListConfigItemByTuple*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/tuple
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| items | \[\][PbcsListConfigItemByTupleReqItem](#pbcs-list-config-item-by-tuple-req-item) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/tuple HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "name": "",
      "path": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-list-config-item-count"></span> 获取文件型服务配置数量列表 (*Config_Env_ListConfigItemCount*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/config_items/count
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| appId | []int64 (formatted integer) |  | 服务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/config_items/count HTTP/1.1
Content-Type: application/json

{
  "appId": [
    {}
  ]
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

### <span id="config-env-list-released-app-tmpl-variables"></span> 获取服务版本的模板变量列表 (*Config_Env_ListReleasedAppTmplVariables*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables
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
GET /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/template_variables HTTP/1.1
Content-Type: application/json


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

### <span id="config-env-remove-app-bound-tmpl-set"></span> 移除服务引用的模板套餐 (*Config_Env_RemoveAppBoundTmplSet*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_set/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_set/{templateSetId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-env-retry-clients"></span> 重试客户端拉取 (*Config_Env_RetryClients*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/retry
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| clientIds | []int64 (formatted integer) |  | 客户端ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/clients/retry HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "clientIds": [
    {}
  ],
  "exclusionOperation": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-submit-publish-approve"></span> 上线服务版本 (*Config_Env_SubmitPublishApprove*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/submit
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否全量发布：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组ID |
| isCompare | boolean |  | 是否比较差异：是=true，否=false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 描述 |
| publishTime | string |  | 如果publish_type为scheduled时才会有值 |
| publishType | string |  | 发布策略：(manually、automatically、scheduled、immediately) |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/submit HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "isCompare": false,
  "labels": [
    {}
  ],
  "memo": "",
  "publishTime": "2024-11-14 17:53:47",
  "publishType": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-un-delete-config-item"></span> 恢复文件配置项 (*Config_Env_UnDeleteConfigItem*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undelete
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
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undelete HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-un-delete-kv"></span> 恢复键值配置项 (*Config_Env_UnDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| key | string | ✓ | 配置项名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undelete HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-un-deprecate-release"></span> 撤回废弃服务版本 (*Config_Env_UnDeprecateRelease*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/undeprecate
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
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/{releaseId}/undeprecate HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-undo-config-item"></span> 撤销文件配置项 (*Config_Env_UndoConfigItem*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undo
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
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}/undo HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-undo-kv"></span> 撤销修改的键值配置项 (*Config_Env_UndoKv*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undo
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| key | string | ✓ | 配置项名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/{key}/undo HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-app"></span> 更新服务 (*Config_Env_UpdateApp*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| alias | string | ✓ | 服务别名 |
| approveType | string |  | 审批类型：会签=count_sign、或签=or_sign |
| approver | string |  | 审批人列表 |
| dataType | string | ✓ | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |
| isApprove | boolean |  | 是否需要审批：是=true，否=false |
| memo | string |  | 服务描述 |
| name | string | ✓ | 服务别名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId} HTTP/1.1
Content-Type: application/json

{
  "alias": "",
  "approveType": "",
  "approver": "",
  "dataType": "",
  "isApprove": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-app-bound-tmpl-revisions"></span> 替换服务引用后的模板版本 (*Config_Env_UpdateAppBoundTmplRevisions*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-app-template-binding"></span> 更新绑定服务的模板 (*Config_Env_UpdateAppTemplateBinding*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_bindings/{bindingId} HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-env-update-app-tmpl-variables"></span> 更新未命名服务版本变量 (*Config_Env_UpdateAppTmplVariables*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/template_variables HTTP/1.1
Content-Type: application/json

{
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

### <span id="config-env-update-client-query"></span> 更新客户端查询条件 (*Config_Env_UpdateClientQuery*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 客户端查询条件ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| searchCondition | [interface{}](#interface) |  | 搜索的值 |
| searchName | string |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/client_querys/{id} HTTP/1.1
Content-Type: application/json

{
  "searchCondition": {},
  "searchName": ""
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

### <span id="config-env-update-config-item"></span> 更新文件配置项 (*Config_Env_UpdateConfigItem*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) | ✓ | 环境ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 文件描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户权限名 |
| userGroup | string | ✓ | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/config_items/{id} HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "",
  "sign": "",
  "user": "",
  "userGroup": ""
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

### <span id="config-extract-app-tmpl-variables"></span> 提取模板变量 (*Config_ExtractAppTmplVariables*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/extract_template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/extract_template_variables HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-find-near-expiry-cert-kvs"></span> 查找临近到期证书 (*Config_FindNearExpiryCertKvs*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/kvs/near_certificate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| days | int64 (formatted integer) |  | 单位天，获取在指定天数内即将过期的证书 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/kvs/near_certificate HTTP/1.1
Content-Type: application/json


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

### <span id="config-get-all-bizs-of-tmpl-spaces"></span> GetAllBizsOfTmplSpaces called only by system itself (*Config_GetAllBizsOfTmplSpaces*)

```
GET /api/v1/config/template_spaces/bizs
```

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/template_spaces/bizs HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-app"></span> 获取服务 (*Config_GetApp*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId} HTTP/1.1
Content-Type: application/json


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

### <span id="config-get-app-tmpl-variable-refs"></span> 获取未命名服务版本被引用的变量 (*Config_GetAppTmplVariableRefs*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_variables_references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_variables_references HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-config-diff"></span> 配置对比 (*Config_GetConfigDiff*)

```
GET /api/v1/config/biz_id/{bizId}/config_instances/diff/{taskId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| taskId | string | ✓ | 任务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/config_instances/diff/{taskId} HTTP/1.1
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

### <span id="config-get-config-render-result"></span> 查看配置生成结果 (*Config_GetConfigRenderResult*)

```
GET /api/v1/config/biz_id/{bizId}/render_task/{taskId}/result
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| taskId | string | ✓ | 任务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/render_task/{taskId}/result HTTP/1.1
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

### <span id="config-get-config-view"></span> 获取配置 (*Config_GetConfigView*)

```
GET /api/v1/config/biz_id/{bizId}/config_instances/view
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessId | int64 (formatted integer) |  | CC进程ID |
| configTemplateId | int64 (formatted integer) |  | 配置模板ID |
| configVersionId | int64 (formatted integer) |  | 配置模板版本ID |
| moduleInstSeq | int64 (formatted integer) |  | 模块下的进程实例序列号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/config_instances/view HTTP/1.1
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

### <span id="config-get-hook-revision"></span> 获取脚本版本 (*Config_GetHookRevision*)

```
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-last-publish"></span> config get last publish (*Config_GetLastPublish*)

```
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/publish HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-last-select"></span> config get last select (*Config_GetLastSelect*)

```
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/select
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/last/select HTTP/1.1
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

### <span id="config-get-release"></span> 获取服务版本 (*Config_GetRelease*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}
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
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId} HTTP/1.1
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

### <span id="config-get-released-app-bound-tmpl-revision"></span> 查看已发布版本服务的模板版本详情 (*Config_GetReleasedAppBoundTmplRevision*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions/{templateRevisionId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-released-app-tmpl-variable-refs"></span> 获取服务版本下被引用的变量 (*Config_GetReleasedAppTmplVariableRefs*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables_references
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
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables_references HTTP/1.1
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

### <span id="config-get-releases-status"></span> config get releases status (*Config_GetReleasesStatus*)

```
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/status
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ |  |
| bizId | int64 (formatted integer) | ✓ |  |
| releaseId | int64 (formatted integer) | ✓ |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/status HTTP/1.1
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

### <span id="config-get-template-and-non-template-c-i-count"></span> 获取模板和非模板配置项数量 (*Config_GetTemplateAndNonTemplateCICount*)

```
GET /api/v1/config/biz_id/{bizId}/apps/{appId}/config_items/count
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/apps/{appId}/config_items/count HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-get-template-revision"></span> 获取模板版本 (*Config_GetTemplateRevision*)

```
GET /api/v1/config/biz/{bizId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| revisionName | string |  | 模板文件版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-import-from-template-set-to-app"></span> 配置服务引用模版套餐 (*Config_ImportFromTemplateSetToApp*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/import_template_set
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][ImportFromTemplateSetToAppReqBinding](#import-from-template-set-to-app-req-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/import_template_set HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateName": "",
          "templateRevisionId": 0,
          "templateRevisionName": ""
        }
      ],
      "templateSetId": 0,
      "templateSetName": "",
      "templateSpaceId": 0,
      "templateSpaceName": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-import-kvs"></span> 批量导出文本格式键值配置项 (*Config_ImportKvs*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{format}/import
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| format | string | ✓ | 导入文件的格式：json、yaml |
| data | string |  | 导入的数据 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{format}/import HTTP/1.1
Content-Type: application/json

{
  "data": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-import-other-format-template-variables"></span> config import other format template variables (*Config_ImportOtherFormatTemplateVariables*)

```
POST /api/v1/config/biz/{bizId}/template_variables/{format}/import
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |
| format | string | ✓ |  |
| data | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_variables/{format}/import HTTP/1.1
Content-Type: application/json

{
  "data": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-import-template-variables"></span> 批量导入简单文件模板变量 (*Config_ImportTemplateVariables*)

```
POST /api/v1/config/biz/{bizId}/template_variables/import
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| separator | string |  | 分隔符：(" ",",",";","|") |
| variables | string |  | 内容 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_variables/import HTTP/1.1
Content-Type: application/json

{
  "separator": "",
  "variables": "bk_bscp_nginx_ip string 1.1.1.1"
}
```

#### 输出示例

```json
{}
```

### <span id="config-inner-approval-callback"></span> ITSM 审批回调接口，v2 与 v4 共用：调用方只能给出工单号，审批结论由服务端回查 ITSM 确认 (*Config_Inner_ApprovalCallback*)

```
POST /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| callbackToken | string |  |  |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| ticket | [PbreleaseTicket](#pbrelease-ticket) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/inner/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/approval_callback HTTP/1.1
Content-Type: application/json

{
  "callbackToken": "",
  "envId": 0,
  "projectId": 0,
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

### <span id="config-inner-approve"></span> 人工审批接口：通过/驳回/撤回/上线均由页面或 API 发起，ITSM 审批结论统一走 ApprovalCallback 回调 (*Config_Inner_Approve*)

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
| draft | boolean |  | 只返回当前草稿版本。草稿不参与生成、检查、下发，没有草稿时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 latest 同时为 true |
| latest | boolean |  | 只返回最新正式版本（排除草稿），即生成、检查、下发实际使用的版本。只有草稿、还没有正式版本时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 draft 同时为 true |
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
  "draft": false,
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

### <span id="config-list-all-groups"></span> 获取所有分组列表 (*Config_ListAllGroups*)

```
GET /api/v1/config/biz/{bizId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) |  | 项目ID |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/groups HTTP/1.1
Content-Type: application/json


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

### <span id="config-list-app-groups"></span> 按服务获取分组 (*Config_ListAppGroups*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/groups HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-app-template-bindings"></span> 按服务获取绑定的模板列表 (*Config_ListAppTemplateBindings*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-app-template-sets"></span> 获取模板套餐列表 (*Config_ListAppTemplateSets*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_sets HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-app-tmpl-variables"></span> 获取未命名服务版本模板变量 (*Config_ListAppTmplVariables*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/template_variables HTTP/1.1
Content-Type: application/json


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

### <span id="config-list-apps-rest"></span> 获取用户有权限的 spaces 所有的 apps (*Config_ListAppsRest*)

```
GET /api/v1/config/biz/{bizId}/apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| operator | string |  | 操作人 |
| projectId | int64 (formatted integer) |  | 项目ID |
| search | string |  | 搜索条件 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-audits"></span> config list audits (*Config_ListAudits*)

```
GET /api/v1/config/biz_id/{bizId}/audits
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |
| action | string |  |  |
| all | boolean |  |  |
| appId | int64 (formatted integer) |  |  |
| endTime | string |  |  |
| id | int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  |  |
| name | string |  |  |
| operateWay | string |  |  |
| operator | string |  |  |
| projectId | int64 (formatted integer) |  | 项目ID |
| resInstance | string |  |  |
| resourceType | string |  |  |
| start | int64 (formatted integer) |  |  |
| startTime | string |  |  |
| status | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz_id/{bizId}/audits HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-client-events"></span> 获取客户端拉取记录列表 (*Config_ListClientEvents*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/client_events/{clientId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| clientId | int64 (formatted integer) | ✓ | 客户端ID |
| all | boolean |  | 是否获取所有 |
| endTime | string |  | 结束时间 |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | [PbcsListClientEventsReqOrder](#pbcs-list-client-events-req-order) |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| startTime | string |  | 开始时间 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/client_events/{clientId} HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "endTime": "",
  "limit": 0,
  "order": {
    "asc": "id,name,...",
    "desc": "id,name,..."
  },
  "searchValue": "",
  "start": 0,
  "startTime": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-client-label-and-annotation"></span> 获取客户端标签和附加信息列表 (*Config_ListClientLabelAndAnnotation*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/labels_and_annotations
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| lastHeartbeatTime | int64 (formatted string) |  | 最后心跳时间 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/labels_and_annotations HTTP/1.1
Content-Type: application/json

{
  "lastHeartbeatTime": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-client-querys"></span> 获取客户端查询条件列表 (*Config_ListClientQuerys*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/client_querys
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchType | string |  | 搜索类型：recent、common |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/apps/{appId}/client_querys HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-clients"></span> 获取客户端列表 (*Config_ListClients*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| lastHeartbeatTime | int64 (formatted string) |  | 最后心跳时间 |
| limit | int64 (formatted integer) |  | 每页条数 |
| order | [PbcsListClientsReqOrder](#pbcs-list-clients-req-order) |  |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition) |  |  |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "lastHeartbeatTime": "2024-11-14 17:53:47",
  "limit": 0,
  "order": {
    "asc": "id,name,...",
    "desc": "id,name,..."
  },
  "search": {
    "annotations": {},
    "clientIds": [
      {}
    ],
    "clientType": "",
    "clientVersion": "",
    "currentReleaseName": "",
    "endPullTime": "",
    "failedReason": "",
    "ip": "",
    "label": [
      {}
    ],
    "onlineStatus": [
      {}
    ],
    "releaseChangeStatus": [
      {}
    ],
    "startPullTime": "",
    "targetReleaseName": "",
    "uid": ""
  },
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-config-instances"></span> 配置实例列表 (*Config_ListConfigInstances*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| configTemplateId | int64 (formatted integer) |  | 配置模板ID |
| configTemplateVersionIds | []int64 (formatted integer) |  | 配置模板版本ID列表 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [PbcinConfigInstanceSearchCondition](#pbcin-config-instance-search-condition) |  | 进程搜索过滤条件 |
| start | int64 (formatted integer) |  | 起始位置，从0开始 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "configTemplateId": 0,
  "configTemplateVersionIds": [
    {}
  ],
  "limit": 0,
  "search": {
    "ccProcessIds": [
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
    "modules": [
      {}
    ],
    "processAliases": [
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

### <span id="config-list-config-item-by-tuple"></span> 按绝对路径获取文件配置项列表 (*Config_ListConfigItemByTuple*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items/tuple
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| items | \[\][PbcsListConfigItemByTupleReqItem](#pbcs-list-config-item-by-tuple-req-item) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/config_items/tuple HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "name": "",
      "path": ""
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-config-item-count"></span> 获取文件型服务配置数量列表 (*Config_ListConfigItemCount*)

```
POST /api/v1/config/config_item_count/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| appId | []int64 (formatted integer) |  | 服务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/config_item_count/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "appId": [
    {}
  ]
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
| draft | boolean |  | 只返回当前草稿版本。草稿不参与生成、检查、下发，没有草稿时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 latest 同时为 true |
| latest | boolean |  | 只返回最新正式版本（排除草稿），即生成、检查、下发实际使用的版本。只有草稿、还没有正式版本时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 draft 同时为 true |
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
  "draft": false,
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

### <span id="config-list-group-released-apps"></span> 按分组获取服务 (*Config_ListGroupReleasedApps*)

```
GET /api/v1/config/biz/{bizId}/groups/{groupId}/released_apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/groups/{groupId}/released_apps HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-hook-references"></span> 获取被引用的脚本配置服务列表 (*Config_ListHookReferences*)

```
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/references HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-hook-revision-references"></span> 获取被引用的脚本版本配置服务列表 (*Config_ListHookRevisionReferences*)

```
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/references HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-hook-tags"></span> 获取脚本标签列表 (*Config_ListHookTags*)

```
GET /api/v1/config/biz/{bizId}/hook_tags
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/hook_tags HTTP/1.1
Content-Type: application/json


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

### <span id="config-list-latest-tmpl-bound-unnamed-apps"></span> 按最新的模板版本获取未命名版本服务列表 (*Config_ListLatestTmplBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-multi-tmpl-bound-tmpl-sets"></span> 获取服务绑定的模板套餐以及模板列表 (*Config_ListMultiTmplBoundTmplSets*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |
| templateIds | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-multi-tmpl-set-bound-unnamed-apps"></span> 按多模板套餐获取绑定的未命名版本服务列表 (*Config_ListMultiTmplSetBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |
| templateSetIds | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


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

### <span id="config-list-released-app-tmpl-variables"></span> 获取服务版本的模板变量列表 (*Config_ListReleasedAppTmplVariables*)

```
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables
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
GET /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_variables HTTP/1.1
Content-Type: application/json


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

### <span id="config-list-task-batch"></span> 任务历史列表 (*Config_ListTaskBatch*)

```
POST /api/v1/config/biz_id/{bizId}/task_batch/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| executors | []string |  | 执行帐户列表（创建者） |
| limit | int64 (formatted integer) |  | 限制数量 |
| sort | [PbcsSortRule](#pbcs-sort-rule) |  | 排序规则 |
| start | int64 (formatted integer) |  | 起始位置 |
| statuses | []string |  | 执行状态列表: running, failed, succeed, partly_failed |
| taskActions | []string |  | 任务动作列表: register,unregister, start, stop, restart, reload, kill |
| taskObjects | []string |  | 任务对象类型列表: process, config_file |
| timeRangeEnd | string |  | 时间范围终点（如：2024-01-31T23:59:59Z） |
| timeRangeStart | string |  | 时间范围起点（如：2024-01-01T00:00:00Z） |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/task_batch/list HTTP/1.1
Content-Type: application/json

{
  "executors": [
    {}
  ],
  "limit": 0,
  "sort": {
    "field": "",
    "order": ""
  },
  "start": 0,
  "statuses": [
    {}
  ],
  "taskActions": [
    {}
  ],
  "taskObjects": [
    {}
  ],
  "timeRangeEnd": "",
  "timeRangeStart": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-template-by-tuple"></span> 按模板绝对路径获取模板列表 (*Config_ListTemplateByTuple*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/tuple
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| items | \[\][PbcsListTemplateByTupleReqItem](#pbcs-list-template-by-tuple-req-item) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/tuple HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "name": "",
      "path": ""
    }
  ]
}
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

### <span id="config-list-template-revisions-by-i-ds"></span> 按模板版本ID获取模板版本列表 (*Config_ListTemplateRevisionsByIDs*)

```
POST /api/v1/config/biz/{bizId}/template_revisions/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ids | []int64 (formatted integer) |  | 模板文件版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_revisions/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-template-sets"></span> 获取模板套餐列表 (*Config_ListTemplateSets*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-template-sets-and-revisions"></span> 获取模板套餐下的所有版本列表 (*Config_ListTemplateSetsAndRevisions*)

```
GET /api/v1/config/biz/{bizId}/template_sets/{templateSetId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_sets/{templateSetId}/template_revisions HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-template-sets-by-i-ds"></span> 按模板套餐ID获取模板套餐列表 (*Config_ListTemplateSetsByIDs*)

```
POST /api/v1/config/biz/{bizId}/template_sets/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ids | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_sets/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-template-spaces"></span> 获取模板空间列表 (*Config_ListTemplateSpaces*)

```
GET /api/v1/config/biz/{bizId}/template_spaces
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-template-variables"></span> 获取模板变量列表 (*Config_ListTemplateVariables*)

```
POST /api/v1/config/biz/{bizId}/template_variables/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  | 支持搜索的字段：name |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | []int64 (formatted integer) |  | 需置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_variables/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "searchFields": "",
  "searchValue": "",
  "start": 0,
  "topIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-templates"></span> 获取模板列表(全部配置文件) (*Config_ListTemplates*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "ids": [
    {}
  ],
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-templates-by-i-ds"></span> 按模板ID获取模板列表 (*Config_ListTemplatesByIDs*)

```
POST /api/v1/config/biz/{bizId}/templates/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ids | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/templates/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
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

### <span id="config-list-tmpl-bound-counts"></span> 获取模板绑定服务数列表 (*Config_ListTmplBoundCounts*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_counts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/bound_counts HTTP/1.1
Content-Type: application/json

{
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-bound-named-apps"></span> 获取模板绑定的服务以及模板版本列表 (*Config_ListTmplBoundNamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_named_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_named_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-bound-tmpl-sets"></span> 获取服务绑定的模板套餐列表 (*Config_ListTmplBoundTmplSets*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-bound-unnamed-apps"></span> 获取模板绑定的服务列表 (*Config_ListTmplBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-revision-bound-counts"></span> 获取模板版本绑定服务数列表 (*Config_ListTmplRevisionBoundCounts*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| templateRevisionIds | []int64 (formatted integer) |  | 模板文件版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts HTTP/1.1
Content-Type: application/json

{
  "templateRevisionIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-revision-bound-named-apps"></span> 按模板版本获取绑定的已命名版本服务列表 (*Config_ListTmplRevisionBoundNamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-revision-bound-unnamed-apps"></span> 按模板版本获取绑定的未命名版本服务列表 (*Config_ListTmplRevisionBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-revision-names-by-tmpl-i-ds"></span> 按模板ID获取模板版本列表 (*Config_ListTmplRevisionNamesByTmplIDs*)

```
POST /api/v1/config/biz/{bizId}/template_revisions/list_names_by_template_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_revisions/list_names_by_template_ids HTTP/1.1
Content-Type: application/json

{
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-set-bound-counts"></span> 获取模板套餐绑定服务数列表 (*Config_ListTmplSetBoundCounts*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_counts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/bound_counts HTTP/1.1
Content-Type: application/json

{
  "templateSetIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-set-bound-named-apps"></span> 按模板套餐获取绑定的已命名版本服务列表 (*Config_ListTmplSetBoundNamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_named_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_named_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-set-bound-unnamed-apps"></span> 按模板套餐获取绑定的未命名版本服务列表 (*Config_ListTmplSetBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| projectId | int64 (formatted integer) |  | 项目ID |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-sets-of-biz"></span> 按服务ID获取模板套餐列表 (*Config_ListTmplSetsOfBiz*)

```
GET /api/v1/config/biz/{bizId}/template_sets/list_all_of_biz
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| appId | int64 (formatted integer) |  | 服务ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/template_sets/list_all_of_biz HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpl-spaces-by-i-ds"></span> config list tmpl spaces by i ds (*Config_ListTmplSpacesByIDs*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ids | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-list-tmpls-of-tmpl-set"></span> 按模板套餐获取模板列表 (*Config_ListTmplsOfTmplSet*)

```
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "ids": [
    {}
  ],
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

### <span id="config-operate-generate-config"></span> 配置生成操作 (*Config_OperateGenerateConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/operate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| batchId | int64 (formatted integer) |  | 任务批次ID |
| operationType | string |  | 操作类型：regenerate、retry |
| taskId | string |  | 任务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/operate HTTP/1.1
Content-Type: application/json

{
  "batchId": 0,
  "operationType": "",
  "taskId": ""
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

### <span id="config-preview-config"></span> 配置预览 (*Config_PreviewConfig*)

```
POST /api/v1/config/biz_id/{bizId}/config_instances/preview
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessId | int64 (formatted integer) |  | CC进程ID |
| moduleInstSeq | int64 (formatted integer) |  | 模块下的递增ID序号(未提供则默认渲染序列号最小的实例) |
| templateContent | string |  | 配置模版内容 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/config_instances/preview HTTP/1.1
Content-Type: application/json

{
  "ccProcessId": 0,
  "moduleInstSeq": 0,
  "templateContent": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-process-filter-options"></span> 进程过滤条件（进程模板/CC 进程范围可能较多，用 POST body 传递，避免 URL 长度限制） (*Config_ProcessFilterOptions*)

```
POST /api/v1/config/biz_id/{bizId}/process/filter_options
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| ccProcessIds | []int64 (formatted integer) |  | 进程ID |
| environment | string |  | 环境 |
| processTemplateIds | []int64 (formatted integer) |  | 进程模板ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/process/filter_options HTTP/1.1
Content-Type: application/json

{
  "ccProcessIds": [
    {}
  ],
  "environment": "",
  "processTemplateIds": [
    {}
  ]
}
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

### <span id="config-project-add-tmpls-to-tmpl-sets"></span> 添加至模板套餐中 (*Config_Project_AddTmplsToTmplSets*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/add_to_template_sets HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "noSetSpecified": false,
  "templateIds": [
    {}
  ],
  "templateSetIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-batch-delete-groups"></span> 批量删除分组 (*Config_Project_BatchDeleteGroups*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/groups/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 需批量操作的ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/groups/batch_delete HTTP/1.1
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

### <span id="config-project-batch-delete-hook"></span> 批量删除脚本 (*Config_Project_BatchDeleteHook*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| force | boolean |  | 是否强制删除 |
| ids | []int64 (formatted integer) |  | 脚本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/batch_delete HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "force": false,
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-batch-delete-template"></span> 批量删除模板 (*Config_Project_BatchDeleteTemplate*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| force | boolean |  | 是否强制删除：是=true，否=false |
| templateIds | string |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-batch-delete-tmpl-variable"></span> 批量删除模板变量 (*Config_Project_BatchDeleteTmplVariable*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/batch_delete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| ids | []int64 (formatted integer) |  | 需批量操作的ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/batch_delete HTTP/1.1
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

### <span id="config-project-batch-update-tmpl-perms"></span> 批量更新模板权限 (*Config_Project_BatchUpdateTmplPerms*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| appIds | []int64 (formatted integer) |  | 服务ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| privilege | string |  | 文件权限 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| user | string |  | 用户名 |
| userGroup | string |  | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_set/{templateSetId}/templates/batch_update_templates_permissions HTTP/1.1
Content-Type: application/json

{
  "appIds": [
    {}
  ],
  "exclusionOperation": false,
  "noSetSpecified": false,
  "privilege": "644",
  "templateIds": [
    {}
  ],
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-batch-upsert-templates"></span> 批量创建或更新模板 (*Config_Project_BatchUpsertTemplates*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| items | \[\][PbcsBatchUpsertTemplatesReqItem](#pbcs-batch-upsert-templates-req-item) |  |  |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID，需要添加至某个套餐中 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/batch_upsert_templates HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "byteSize": "",
      "charset": "",
      "fileMode": "",
      "fileType": "",
      "id": 0,
      "md5": "",
      "memo": "",
      "name": "",
      "path": "",
      "privilege": "644",
      "sign": "",
      "user": "",
      "userGroup": ""
    }
  ],
  "templateSetIds": [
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

### <span id="config-project-check-tmpl-set-refs-apps"></span> 检测模板套餐引用的服务 (*Config_Project_CheckTmplSetRefsApps*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| items | \[\][PbcsCheckTemplateSetReferencesAppsReqItem](#pbcs-check-template-set-references-apps-req-item) |  |  |
| templateSetIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/check_template_set_references_apps HTTP/1.1
Content-Type: application/json

{
  "items": [
    {
      "id": 0,
      "name": ""
    }
  ],
  "templateSetIds": [
    {}
  ]
}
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

### <span id="config-project-create-group"></span> 创建分组 (*Config_Project_CreateGroup*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindApps | []int64 (formatted integer) |  | 绑定的服务 |
| mode | string |  | 分组枚举类型：custom,debug |
| name | string | ✓ | 分组名称 |
| public | boolean | ✓ | 服务可见范围，公开=true，指定服务=false |
| selector | [interface{}](#interface) | ✓ | 标签选择器：op=(eq、ne、gt、ge...)等操作符 |
| uid | string |  | debug UID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/groups HTTP/1.1
Content-Type: application/json

{
  "bindApps": [
    {}
  ],
  "mode": "",
  "name": "",
  "public": false,
  "selector": {},
  "uid": ""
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

### <span id="config-project-create-hook-revision"></span> 创建脚本版本 (*Config_Project_CreateHookRevision*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| content | string | ✓ | 脚本内容 |
| memo | string |  | 版本描述 |
| name | string | ✓ | 版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-create-template"></span> 创建模板 (*Config_Project_CreateTemplate*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 模板描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID，需要添加至某个套餐中 |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "templateSetIds": [
    {}
  ],
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-create-template-revision"></span> 创建模板版本 (*Config_Project_CreateTemplateRevision*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-create-template-set"></span> 创建模板套餐 (*Config_Project_CreateTemplateSet*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| boundApps | []int64 (formatted integer) |  | 绑定的服务 |
| memo | string |  | 模板套餐描述 |
| name | string | ✓ | 模板套餐名称 |
| public | boolean | ✓ | 服务可见范围，公开=true，指定服务=false |
| templateIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets HTTP/1.1
Content-Type: application/json

{
  "boundApps": [
    {}
  ],
  "memo": "",
  "name": "",
  "public": false,
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-create-template-space"></span> 创建模板空间 (*Config_Project_CreateTemplateSpace*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| memo | string |  | 模板空间描述 |
| name | string | ✓ | 模板空间名称 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces HTTP/1.1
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

### <span id="config-project-create-template-variable"></span> 创建模板变量 (*Config_Project_CreateTemplateVariable*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| defaultVal | string |  | 默认值 |
| memo | string |  | 变量描述 |
| name | string | ✓ | 变量名称 |
| type | string | ✓ | 变量类型：string、number |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables HTTP/1.1
Content-Type: application/json

{
  "defaultVal": "",
  "memo": "",
  "name": "",
  "type": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-credential-scope-preview"></span> 预览客户端密钥关联配置项 (*Config_Project_CredentialScopePreview*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/scope/preview
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| appName | string |  | 服务名称 |
| envId | int64 (formatted integer) |  | 环境ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| scope | string |  | 关联规则 |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/credential/scope/preview HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-credential"></span> 删除客户端密钥 (*Config_Project_DeleteCredential*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 客户端密钥ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/credential/{id} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-group"></span> 删除分组 (*Config_Project_DeleteGroup*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId} HTTP/1.1
Content-Type: application/json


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

### <span id="config-project-delete-hook-revision"></span> 删除脚本版本 (*Config_Project_DeleteHookRevision*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| force | boolean |  | 是否强制：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-template-set"></span> 删除模板套餐 (*Config_Project_DeleteTemplateSet*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| force | boolean |  | 是否强制：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-template-space"></span> 删除模板空间 (*Config_Project_DeleteTemplateSpace*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-template-variable"></span> 删除模板变量 (*Config_Project_DeleteTemplateVariable*)

```
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateVariableId | int64 (formatted integer) | ✓ | 模板变量ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-delete-tmpls-from-tmpl-sets"></span> 从模板套餐中移出 (*Config_Project_DeleteTmplsFromTmplSets*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |
| noSetSpecified | boolean |  | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |
| templateSetIds | []int64 (formatted integer) |  | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/delete_from_template_sets HTTP/1.1
Content-Type: application/json

{
  "exclusionOperation": false,
  "noSetSpecified": false,
  "templateIds": [
    {}
  ],
  "templateSetIds": [
    {}
  ]
}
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

### <span id="config-project-get-hook-revision"></span> 获取脚本版本 (*Config_Project_GetHookRevision*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-get-template-revision"></span> 获取模板版本 (*Config_Project_GetTemplateRevision*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| revisionName | string |  | 模板文件版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-import-other-format-tmpl-vars"></span> config project import other format tmpl vars (*Config_Project_ImportOtherFormatTmplVars*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import/{format}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |
| format | string | ✓ |  |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| data | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import/{format} HTTP/1.1
Content-Type: application/json

{
  "data": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-import-template-variables"></span> 批量导入简单文件模板变量 (*Config_Project_ImportTemplateVariables*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| separator | string |  | 分隔符：(" ",",",";","|") |
| variables | string |  | 内容 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import HTTP/1.1
Content-Type: application/json

{
  "separator": "",
  "variables": "bk_bscp_nginx_ip string 1.1.1.1"
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-all-groups"></span> 获取所有分组列表 (*Config_Project_ListAllGroups*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| topIds | string |  | 需要置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-audits"></span> config project list audits (*Config_Project_ListAudits*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/audits
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ |  |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| action | string |  |  |
| all | boolean |  |  |
| appId | int64 (formatted integer) |  |  |
| endTime | string |  |  |
| id | int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  |  |
| name | string |  |  |
| operateWay | string |  |  |
| operator | string |  |  |
| resInstance | string |  |  |
| resourceType | string |  |  |
| start | int64 (formatted integer) |  |  |
| startTime | string |  |  |
| status | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/audits HTTP/1.1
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

### <span id="config-project-list-group-released-apps"></span> 按分组获取服务 (*Config_Project_ListGroupReleasedApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId}/released_apps
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId}/released_apps HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-group-selector"></span> 分组选择器 (*Config_Project_ListGroupSelector*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/selector/{labelName}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| labelName | string | ✓ | 标签名 |
| projectId | int64 (formatted integer) | ✓ | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/groups/query/selector/{labelName} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-hook-references"></span> 获取被引用的脚本配置服务列表 (*Config_Project_ListHookReferences*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/references HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-hook-rev-references"></span> 获取被引用的脚本版本配置服务列表 (*Config_Project_ListHookRevReferences*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/references
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchKey | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/references HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-hook-revisions"></span> 获取脚本版本列表 (*Config_Project_ListHookRevisions*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |
| state | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "search": {},
  "start": 0,
  "state": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-hook-tags"></span> 获取脚本标签列表 (*Config_Project_ListHookTags*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/query/tags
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
GET /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/query/tags HTTP/1.1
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

### <span id="config-project-list-latest-tmpl-bnd-unnm-apps"></span> 按最新的模板版本获取未命名版本服务列表 (*Config_Project_ListLatestTmplBndUnnmApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details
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
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/latest/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-mul-tmpl-set-bnd-unnm-apps"></span> 按多模板套餐获取绑定的未命名版本服务列表 (*Config_Project_ListMulTmplSetBndUnnmApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| start | int64 (formatted integer) |  | 当前页码 |
| templateSetIds | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-multi-tmpl-bnd-tmpl-sets"></span> 获取服务绑定的模板套餐以及模板列表 (*Config_Project_ListMultiTmplBndTmplSets*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| start | int64 (formatted integer) |  | 当前页码 |
| templateIds | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_template_set_details HTTP/1.1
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

### <span id="config-project-list-template-revs-by-i-ds"></span> 按模板版本ID获取模板版本列表 (*Config_Project_ListTemplateRevsByIDs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| ids | []int64 (formatted integer) |  | 模板文件版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-template-sets"></span> 获取模板套餐列表 (*Config_Project_ListTemplateSets*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-template-sets-and-revs"></span> 获取模板套餐下的所有版本列表 (*Config_Project_ListTemplateSetsAndRevs*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/{templateSetId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/{templateSetId}/template_revisions HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-template-spaces"></span> 获取模板空间列表 (*Config_Project_ListTemplateSpaces*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-template-variables"></span> 获取模板变量列表 (*Config_Project_ListTemplateVariables*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  | 支持搜索的字段：name |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |
| topIds | []int64 (formatted integer) |  | 需置顶ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "limit": 0,
  "searchFields": "",
  "searchValue": "",
  "start": 0,
  "topIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-templates"></span> 获取模板列表(全部配置文件) (*Config_Project_ListTemplates*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/list HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "ids": [
    {}
  ],
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-templates-by-i-ds"></span> 按模板ID获取模板列表 (*Config_Project_ListTemplatesByIDs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/templates/list_by_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| ids | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/templates/list_by_ids HTTP/1.1
Content-Type: application/json

{
  "ids": [
    {}
  ]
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

### <span id="config-project-list-tmpl-bound-counts"></span> 获取模板绑定服务数列表 (*Config_Project_ListTmplBoundCounts*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_counts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/bound_counts HTTP/1.1
Content-Type: application/json

{
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-bound-tmpl-sets"></span> 获取服务绑定的模板套餐列表 (*Config_Project_ListTmplBoundTmplSets*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details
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
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_template_set_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-bound-unnamed-apps"></span> 获取模板绑定的服务列表 (*Config_Project_ListTmplBoundUnnamedApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details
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
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-rev-bound-counts"></span> 获取模板版本绑定服务数列表 (*Config_Project_ListTmplRevBoundCounts*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| templateRevisionIds | []int64 (formatted integer) |  | 模板文件版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/bound_counts HTTP/1.1
Content-Type: application/json

{
  "templateRevisionIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-rev-bound-named-apps"></span> 按模板版本获取绑定的已命名版本服务列表 (*Config_Project_ListTmplRevBoundNamedApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_named_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-rev-bound-unnm-apps"></span> 按模板版本获取绑定的未命名版本服务列表 (*Config_Project_ListTmplRevBoundUnnmApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateRevisionId | int64 (formatted integer) | ✓ | 模板文件版本ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| searchFields | string |  |  |
| searchValue | string |  | 搜索的值 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions/{templateRevisionId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-rev-names-by-tmpl-i-ds"></span> 按模板ID获取模板版本列表 (*Config_Project_ListTmplRevNamesByTmplIDs*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_names_by_template_ids
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateIds | []int64 (formatted integer) |  | 模板文件ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_revisions/list_names_by_template_ids HTTP/1.1
Content-Type: application/json

{
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-set-bound-unnm-apps"></span> 按模板套餐获取绑定的未命名版本服务列表 (*Config_Project_ListTmplSetBoundUnnmApps*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| limit | int64 (formatted integer) |  | 每页条数 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/bound_unnamed_app_details HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpl-sets-of-biz"></span> 按服务ID获取模板套餐列表 (*Config_Project_ListTmplSetsOfBiz*)

```
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/list_all_of_biz
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| appId | int64 (formatted integer) |  | 服务ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{bizId}/projects/{projectId}/template_sets/list_all_of_biz HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-project-list-tmpls-of-tmpl-set"></span> 按模板套餐获取模板列表 (*Config_Project_ListTmplsOfTmplSet*)

```
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| all | boolean |  | 是否获取所有 |
| ids | []int64 (formatted integer) |  |  |
| limit | int64 (formatted integer) |  | 每页条数 |
| search | [interface{}](#interface) |  | 搜索 |
| start | int64 (formatted integer) |  | 当前页码 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}/templates HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "ids": [
    {}
  ],
  "limit": 0,
  "search": {},
  "start": 0
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-publish-hook-revision"></span> 上线脚本版本 (*Config_Project_PublishHookRevision*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/publish HTTP/1.1
Content-Type: application/json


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

### <span id="config-project-update-group"></span> 更新分组 (*Config_Project_UpdateGroup*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| bindApps | []int64 (formatted integer) |  | 绑定的服务 |
| mode | string |  | 分组枚举类型：custom,debug |
| name | string |  | 分组名称 |
| public | boolean |  | 服务可见范围，公开=true，指定服务=false |
| selector | [interface{}](#interface) |  | 标签选择器：op=(eq、ne、gt、ge...)等操作符 |
| uid | string |  | debug UID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/groups/{groupId} HTTP/1.1
Content-Type: application/json

{
  "bindApps": [
    {}
  ],
  "mode": "",
  "name": "",
  "public": false,
  "selector": {},
  "uid": ""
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

### <span id="config-project-update-hook-revision"></span> 更新脚本版本 (*Config_Project_UpdateHookRevision*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| content | string | ✓ | 内容 |
| memo | string |  | 描述 |
| name | string | ✓ | 脚本版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-template-revision"></span> 更新模板版本 (*Config_Project_UpdateTemplateRevision*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| templateRevisionId | int64 (formatted integer) |  | 模板文件版本ID |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "templateRevisionId": 0,
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-template-set"></span> 更新模板套餐 (*Config_Project_UpdateTemplateSet*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| boundApps | []int64 (formatted integer) |  |  |
| force | boolean |  | 是否强制：是=true，否=false |
| memo | string |  | 模板套餐描述 |
| name | string |  | 模板套餐名称 |
| public | boolean |  | 服务可见范围，公开=true，指定服务=false |
| templateIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} HTTP/1.1
Content-Type: application/json

{
  "boundApps": [
    {}
  ],
  "force": false,
  "memo": "",
  "name": "",
  "public": false,
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-template-space"></span> 更新模板空间 (*Config_Project_UpdateTemplateSpace*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| memo | string |  | 模板空间描述 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId} HTTP/1.1
Content-Type: application/json

{
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-project-update-template-variable"></span> 更新模板变量 (*Config_Project_UpdateTemplateVariable*)

```
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| projectId | int64 (formatted integer) | ✓ | 项目ID |
| templateVariableId | int64 (formatted integer) | ✓ | 模板变量ID |
| defaultVal | string |  | 默认值 |
| memo | string |  | 变量描述 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/{templateVariableId} HTTP/1.1
Content-Type: application/json

{
  "defaultVal": "",
  "memo": ""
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

### <span id="config-publish-hook-revision"></span> 上线脚本版本 (*Config_PublishHookRevision*)

```
PUT /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/publish
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/publish HTTP/1.1
Content-Type: application/json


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

### <span id="config-remove-app-bound-tmpl-set"></span> 移除服务引用的模板套餐 (*Config_RemoveAppBoundTmplSet*)

```
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_set/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
DELETE /api/v1/config/biz/{bizId}/apps/{appId}/template_set/{templateSetId} HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-retry-clients"></span> 重试客户端拉取 (*Config_RetryClients*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/retry
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| all | boolean |  | 是否获取所有 |
| clientIds | []int64 (formatted integer) |  | 客户端ID |
| exclusionOperation | boolean |  | 是否排除操作：是=true，否=false |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/clients/retry HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "clientIds": [
    {}
  ],
  "exclusionOperation": false
}
```

#### 输出示例

```json
{}
```

### <span id="config-retry-tasks"></span> 重试失败的任务 (*Config_RetryTasks*)

```
POST /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/retry
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| batchId | int64 (formatted integer) | ✓ | 任务批次ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| taskAction | string |  | 任务动作:config_publish、config_generate、process_operations |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/task_batch/{batchId}/retry HTTP/1.1
Content-Type: application/json

{
  "taskAction": ""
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

### <span id="config-submit-publish-approve"></span> 上线服务版本 (*Config_SubmitPublishApprove*)

```
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/submit
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |
| all | boolean |  | 是否全量发布：是=true，否=false |
| default | boolean |  |  |
| grayPublishMode | string |  | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |
| groupName | string |  | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |
| groups | []int64 (formatted integer) |  | 分组ID |
| isCompare | boolean |  | 是否比较差异：是=true，否=false |
| labels | \[\][interface{}](#interface) |  | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |
| memo | string |  | 描述 |
| publishTime | string |  | 如果publish_type为scheduled时才会有值 |
| publishType | string |  | 发布策略：(manually、automatically、scheduled、immediately) |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz_id/{bizId}/app_id/{appId}/release_id/{releaseId}/submit HTTP/1.1
Content-Type: application/json

{
  "all": false,
  "default": false,
  "grayPublishMode": "",
  "groupName": "",
  "groups": [
    {}
  ],
  "isCompare": false,
  "labels": [
    {}
  ],
  "memo": "",
  "publishTime": "2024-11-14 17:53:47",
  "publishType": ""
}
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

### <span id="config-task-failure-tasks"></span> 进程操作任务失败明细（与统计共用筛选条件） (*Config_TaskFailureTasks*)

```
POST /api/v1/config/task_batch/statistics/failure_tasks
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| creators | []string |  | 人员多选，必填；为空时返回空结果 |
| limit | int64 (formatted integer) |  | 限制数量 |
| search | [PbcsTaskFailureSearch](#pbcs-task-failure-search) |  | 扩展筛选条件 |
| start | int64 (formatted integer) |  | 起始位置 |
| timeRangeEnd | string |  | 时间范围终点 |
| timeRangeStart | string |  | 时间范围起点 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/task_batch/statistics/failure_tasks HTTP/1.1
Content-Type: application/json

{
  "creators": [
    {}
  ],
  "limit": 0,
  "search": {
    "bizIds": [
      {}
    ],
    "bizNames": [
      {}
    ],
    "creators": [
      {}
    ],
    "endTime": "",
    "errorCodes": [
      {}
    ],
    "failureMessage": "",
    "startTime": "",
    "statuses": [
      {}
    ],
    "taskIds": [
      {}
    ]
  },
  "start": 0,
  "timeRangeEnd": "",
  "timeRangeStart": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-task-statistics"></span> 进程操作任务统计（概览 + 三个图表）。</br>跨业务统计，仅按时间范围与人员过滤，不判断用户业务权限。 (*Config_TaskStatistics*)

```
POST /api/v1/config/task_batch/statistics
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| creators | []string |  | 人员多选，必填；为空时返回空结果 |
| timeRangeEnd | string |  | 时间范围终点 |
| timeRangeStart | string |  | 时间范围起点 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/task_batch/statistics HTTP/1.1
Content-Type: application/json

{
  "creators": [
    {}
  ],
  "timeRangeEnd": "",
  "timeRangeStart": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-un-delete-config-item"></span> 恢复文件配置项 (*Config_UnDeleteConfigItem*)

```
POST /api/v1/config/undelete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/undelete/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-un-delete-kv"></span> 恢复键值配置项 (*Config_UnDeleteKv*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undelete
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| key | string | ✓ | 配置项名 |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undelete HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-un-deprecate-release"></span> 撤回废弃服务版本 (*Config_UnDeprecateRelease*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/undeprecate
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| releaseId | int64 (formatted integer) | ✓ | 服务版本ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/undeprecate HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-undo-config-item"></span> 撤销文件配置项 (*Config_UndoConfigItem*)

```
POST /api/v1/config/undo/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/undo/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{}
```

#### 输出示例

```json
{}
```

### <span id="config-undo-kv"></span> 撤销修改的键值配置项 (*Config_UndoKv*)

```
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undo
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| key | string | ✓ | 配置项名 |
| envId | int64 (formatted integer) |  | 环境ID |
| projectId | int64 (formatted integer) |  | 项目ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
POST /api/v1/config/biz/{bizId}/apps/{appId}/kvs/{key}/undo HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="config-update-app"></span> 更新服务 (*Config_UpdateApp*)

```
PUT /api/v1/config/update/app/app/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| alias | string | ✓ | 服务别名 |
| approveType | string |  | 审批类型：会签=count_sign、或签=or_sign |
| approver | string |  | 审批人列表 |
| dataType | string | ✓ | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |
| isApprove | boolean |  | 是否需要审批：是=true，否=false |
| memo | string |  | 服务描述 |
| name | string | ✓ | 服务别名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/update/app/app/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "alias": "",
  "approveType": "",
  "approver": "",
  "dataType": "",
  "isApprove": false,
  "memo": "",
  "name": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-app-bound-tmpl-revisions"></span> 替换服务引用后的模板版本 (*Config_UpdateAppBoundTmplRevisions*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-app-template-binding"></span> 更新绑定服务的模板 (*Config_UpdateAppTemplateBinding*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bindingId | int64 (formatted integer) | ✓ | 服务绑定模板套餐后的ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_bindings/{bindingId} HTTP/1.1
Content-Type: application/json

{
  "bindings": [
    {
      "templateRevisions": [
        {
          "isLatest": false,
          "templateId": 0,
          "templateRevisionId": 0
        }
      ],
      "templateSetId": 0
    }
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-app-tmpl-variables"></span> 更新未命名服务版本变量 (*Config_UpdateAppTmplVariables*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_variables
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/template_variables HTTP/1.1
Content-Type: application/json

{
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

### <span id="config-update-client-query"></span> 更新客户端查询条件 (*Config_UpdateClientQuery*)

```
PUT /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 客户端查询条件ID |
| searchCondition | [interface{}](#interface) |  | 搜索的值 |
| searchName | string |  | 搜索条件 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/apps/{appId}/client_querys/{id} HTTP/1.1
Content-Type: application/json

{
  "searchCondition": {},
  "searchName": ""
}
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

### <span id="config-update-config-item"></span> 更新文件配置项 (*Config_UpdateConfigItem*)

```
PUT /api/v1/config/update/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| appId | int64 (formatted integer) | ✓ | 服务ID |
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| id | int64 (formatted integer) | ✓ | 文件配置项ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| memo | string |  | 文件描述 |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| sign | string | ✓ | 文件sha256 |
| user | string | ✓ | 用户权限名 |
| userGroup | string | ✓ | 用户组权限名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/update/config_item/config_item/config_item_id/{id}/app_id/{appId}/biz_id/{bizId} HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "memo": "",
  "name": "",
  "path": "",
  "privilege": "",
  "sign": "",
  "user": "",
  "userGroup": ""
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
| isDraft | boolean |  | 本次保存的这条版本记录是否作为草稿（版本级），草稿版本不参与配置下发 |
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
  "isDraft": false,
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

### <span id="config-update-group"></span> 更新分组 (*Config_UpdateGroup*)

```
PUT /api/v1/config/biz/{bizId}/groups/{groupId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| groupId | int64 (formatted integer) | ✓ | 分组ID |
| bindApps | []int64 (formatted integer) |  | 绑定的服务 |
| mode | string |  | 分组枚举类型：custom,debug |
| name | string |  | 分组名称 |
| public | boolean |  | 服务可见范围，公开=true，指定服务=false |
| selector | [interface{}](#interface) |  | 标签选择器：op=(eq、ne、gt、ge...)等操作符 |
| uid | string |  | debug UID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/groups/{groupId} HTTP/1.1
Content-Type: application/json

{
  "bindApps": [
    {}
  ],
  "mode": "",
  "name": "",
  "public": false,
  "selector": {},
  "uid": ""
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

### <span id="config-update-hook-revision"></span> 更新脚本版本 (*Config_UpdateHookRevision*)

```
PUT /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| hookId | int64 (formatted integer) | ✓ | 脚本ID |
| revisionId | int64 (formatted integer) | ✓ | 脚本版本ID |
| content | string | ✓ | 内容 |
| memo | string |  | 描述 |
| name | string | ✓ | 脚本版本号 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId} HTTP/1.1
Content-Type: application/json

{
  "content": "",
  "memo": "",
  "name": ""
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

### <span id="config-update-template"></span> 更新模板 (*Config_UpdateTemplate*)

```
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| memo | string |  | 模板文件描述 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId} HTTP/1.1
Content-Type: application/json

{
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-template-revision"></span> 更新模板版本 (*Config_UpdateTemplateRevision*)

```
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateId | int64 (formatted integer) | ✓ | 模板文件ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| byteSize | uint64 (formatted string) | ✓ | 文件大小 |
| charset | string |  | 文件编码 |
| fileMode | string | ✓ | 文件模式 |
| fileType | string | ✓ | 配置文件格式：文本文件=file, 二进制文件=binary |
| name | string | ✓ | 文件名 |
| path | string | ✓ | 文件路径 |
| privilege | string | ✓ | 文件权限 |
| revisionMemo | string |  | 模板文件版本描述 |
| revisionName | string | ✓ | 模板文件版本号 |
| sign | string | ✓ | 文件sha256 |
| templateRevisionId | int64 (formatted integer) |  | 模板文件版本ID |
| user | string | ✓ | 用户名 |
| userGroup | string | ✓ | 用户组名 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/templates/{templateId}/template_revisions HTTP/1.1
Content-Type: application/json

{
  "byteSize": "",
  "charset": "",
  "fileMode": "",
  "fileType": "",
  "name": "",
  "path": "",
  "privilege": "644",
  "revisionMemo": "",
  "revisionName": "",
  "sign": "",
  "templateRevisionId": 0,
  "user": "",
  "userGroup": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-template-set"></span> 更新模板套餐 (*Config_UpdateTemplateSet*)

```
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSetId | int64 (formatted integer) | ✓ | 模板套餐ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| boundApps | []int64 (formatted integer) |  |  |
| force | boolean |  | 是否强制：是=true，否=false |
| memo | string |  | 模板套餐描述 |
| name | string |  | 模板套餐名称 |
| public | boolean |  | 服务可见范围，公开=true，指定服务=false |
| templateIds | []int64 (formatted integer) |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}/template_sets/{templateSetId} HTTP/1.1
Content-Type: application/json

{
  "boundApps": [
    {}
  ],
  "force": false,
  "memo": "",
  "name": "",
  "public": false,
  "templateIds": [
    {}
  ]
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-template-space"></span> 更新模板空间 (*Config_UpdateTemplateSpace*)

```
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateSpaceId | int64 (formatted integer) | ✓ | 模板空间ID |
| memo | string |  | 模板空间描述 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/template_spaces/{templateSpaceId} HTTP/1.1
Content-Type: application/json

{
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="config-update-template-variable"></span> 更新模板变量 (*Config_UpdateTemplateVariable*)

```
PUT /api/v1/config/biz/{bizId}/template_variables/{templateVariableId}
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| bizId | int64 (formatted integer) | ✓ | 业务ID |
| templateVariableId | int64 (formatted integer) | ✓ | 模板变量ID |
| defaultVal | string |  | 默认值 |
| memo | string |  | 变量描述 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
PUT /api/v1/config/biz/{bizId}/template_variables/{templateVariableId} HTTP/1.1
Content-Type: application/json

{
  "defaultVal": "",
  "memo": ""
}
```

#### 输出示例

```json
{}
```

### <span id="complete-multipart-upload"></span> 完成文件分块上传 (*complete_multipart_upload*)

```
POST /api/v1/biz/{biz_id}/content/multipart/complete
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
POST /api/v1/biz/{biz_id}/content/multipart/complete HTTP/1.1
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

### <span id="confirm-content-upload"></span> 确认文件内容上传 (*confirm_content_upload*)

```
POST /api/v1/biz/{biz_id}/content/upload/confirm
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |
| sign | string |  | Sign 配置内容的 sha256 |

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
POST /api/v1/biz/{biz_id}/content/upload/confirm HTTP/1.1
Content-Type: application/json

{
  "sign": ""
}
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

### <span id="create-content-upload-url"></span> 申请文件内容上传链接 (*create_content_upload_url*)

```
POST /api/v1/biz/{biz_id}/content/upload_url
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| X-Bscp-App-Id | integer |  | 如果是应用配置项，则设置该应用ID |
| X-Bscp-Template-Space-Id | integer |  | 如果是模版配置项，则设置该模版空间ID |
| byte_size | integer |  | ByteSize 文件大小 |
| file_name | string |  | FileName 文件名，kind=transfer 时必填 |
| kind | string |  | Kind 上传类型：content 配置内容，transfer 导入压缩包 |
| sign | string |  | Sign 配置内容的 sha256，kind=content 时必填 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.exists | boolean | Exists 配置内容是否已存在，已存在时不需要上传，直接调用确认接口 |
| data.expire_seconds | integer | ExpireSeconds 链接有效期 |
| data.headers | map of string | Headers 上传时需要附带的请求头 |
| data.method | string | Method 上传使用的 HTTP 方法 |
| data.transfer_id | string | TransferID 中转文件 ID，kind=transfer 时返回，导入时传入 |
| data.upload_url | string | UploadURL 临时上传链接，只能用 1 次 |



#### 输入示例

```bash
POST /api/v1/biz/{biz_id}/content/upload_url HTTP/1.1
Content-Type: application/json

{
  "byte_size": 0,
  "file_name": "",
  "kind": "",
  "sign": ""
}
```

#### 输出示例

```json
{
  "data": {
    "exists": false,
    "expire_seconds": 0,
    "headers": {},
    "method": "",
    "transfer_id": "",
    "upload_url": ""
  }
}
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

### <span id="enable-process-config-view"></span> 业务自助开启进程与配置管理 (*enable_process_config_view*)

```
POST /api/v1/config/biz_id/{biz_id}/process_config_view/enable
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| biz_name | string |  |  |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.enabled | boolean |  |



#### 输入示例

```bash
POST /api/v1/config/biz_id/{biz_id}/process_config_view/enable HTTP/1.1
Content-Type: application/json

{
  "biz_name": ""
}
```

#### 输出示例

```json
{
  "data": {
    "enabled": false
  }
}
```

### <span id="export-app-variables"></span> 导出服务未命名版本的变量 (*export_app_variables*)

```
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/variables/export
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| app_id | integer | ✓ | 服务ID |
| biz_id | integer | ✓ | 业务ID |
| env_id | integer | ✓ | 环境ID |
| project_id | integer | ✓ | 项目ID |
| format | string | ✓ | 导出格式：json、yaml |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/variables/export HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="export-global-variables"></span> 导出项目下的全局变量 (*export_global_variables*)

```
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/variables/export
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| project_id | integer | ✓ | 项目ID |
| format | string | ✓ | 导出格式：json、yaml |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/variables/export HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="export-kvs"></span> 导出服务的 kv（release_id 为 0 时导出未命名版本） (*export_kvs*)

```
GET /api/v1/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/kvs/export
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| app_id | integer | ✓ | 服务ID |
| biz_id | integer | ✓ | 业务ID |
| env_id | integer | ✓ | 环境ID |
| project_id | integer | ✓ | 项目ID |
| release_id | integer | ✓ | 版本ID，0 表示未命名版本 |
| format | string | ✓ | 导出格式：json、yaml、xlsx、xml |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/kvs/export HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="export-released-app-variables"></span> 导出服务已命名版本的变量 (*export_released_app_variables*)

```
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/variables/export
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| app_id | integer | ✓ | 服务ID |
| biz_id | integer | ✓ | 业务ID |
| env_id | integer | ✓ | 环境ID |
| project_id | integer | ✓ | 项目ID |
| release_id | integer | ✓ | 版本ID |
| format | string | ✓ | 导出格式：json、yaml |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/variables/export HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="get-config-items-export-url"></span> 获取配置项压缩包下载链接 (*get_config_items_export_url*)

```
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/config_item/export_url
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| app_id | integer | ✓ | 服务ID |
| biz_id | integer | ✓ | 业务ID |
| env_id | integer | ✓ | 环境ID |
| project_id | integer | ✓ | 项目ID |
| release_id | integer | ✓ | 版本ID，0 表示未命名版本 |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.download_url | string | DownloadURL 压缩包的临时下载链接，只能用 1 次 |
| data.expire_seconds | integer | ExpireSeconds 链接有效期 |
| data.file_name | string | FileName 压缩包文件名 |



#### 输入示例

```bash
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/config_item/export_url HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "download_url": "",
    "expire_seconds": 0,
    "file_name": ""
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
| expire_seconds | integer |  | 链接有效期（秒），范围 60～3600，不传时为 3600。存储不支持直连时固定为 3600 |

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
| data.PROCESS_CONFIG_ENABLED | boolean | ProcessConfigEnabled 当前部署是否开放进程与配置管理。false 时菜单完全不展示。 |
| data.PROCESS_CONFIG_VIEW | boolean | ProcessConfigView 当前业务是否已加入进程与配置管理白名单 |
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
    "PROCESS_CONFIG_ENABLED": false,
    "PROCESS_CONFIG_VIEW": false,
    "RESOURCE_LIMIT": {},
    "TENANT_MODE": "",
    "TRPC_GO_PLUGIN": {}
  }
}
```

### <span id="get-template-export-url"></span> 获取模板压缩包下载链接 (*get_template_export_url*)

```
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/{template_id}/export_url
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| project_id | integer | ✓ | 项目ID |
| template_id | integer | ✓ | 模板ID，0 表示导出整个模板空间 |
| template_space_id | integer | ✓ | 模板空间ID |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.download_url | string | DownloadURL 压缩包的临时下载链接，只能用 1 次 |
| data.expire_seconds | integer | ExpireSeconds 链接有效期 |
| data.file_name | string | FileName 压缩包文件名 |



#### 输入示例

```bash
GET /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/{template_id}/export_url HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "download_url": "",
    "expire_seconds": 0,
    "file_name": ""
  }
}
```

### <span id="get-ui-feature-flags"></span> 获取特性开关及资源限制配置（页面使用） (*get_ui_feature_flags*)

```
GET /api/v1/feature_flags
```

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
| data.PROCESS_CONFIG_ENABLED | boolean | ProcessConfigEnabled 当前部署是否开放进程与配置管理。false 时菜单完全不展示。 |
| data.PROCESS_CONFIG_VIEW | boolean | ProcessConfigView 当前业务是否已加入进程与配置管理白名单 |
| data.RESOURCE_LIMIT | [ServiceFeatureFlags](#service-feature-flags) | ResourceLimit 业务资源限制 |
| data.TENANT_MODE | string | TenantMode 租户模式 |
| data.TRPC_GO_PLUGIN | [ServiceFeatureFlags](#service-feature-flags) | TrpcGoPlugin trpc go plugin |



#### 输入示例

```bash
GET /api/v1/feature_flags HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "BIZ_VIEW": false,
    "ENABLE_TENANT_MODE": false,
    "PROCESS_CONFIG_ENABLED": false,
    "PROCESS_CONFIG_VIEW": false,
    "RESOURCE_LIMIT": {},
    "TENANT_MODE": "",
    "TRPC_GO_PLUGIN": {}
  }
}
```

### <span id="get-user-info"></span> 获取当前登录用户信息 (*get_user_info*)

```
GET /api/v1/auth/user/info
```

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.avatar_url | string |  |
| data.tenant_id | string |  |
| data.time_zone | string |  |
| data.username | string |  |



#### 输入示例

```bash
GET /api/v1/auth/user/info HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {
    "avatar_url": "",
    "tenant_id": "",
    "time_zone": "",
    "username": ""
  }
}
```

### <span id="import-config-items-by-transfer"></span> 按中转文件导入配置项 (*import_config_items_by_transfer*)

```
POST /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/config_item/import_by_transfer
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| app_id | integer | ✓ | 服务ID |
| biz_id | integer | ✓ | 业务ID |
| env_id | integer | ✓ | 环境ID |
| project_id | integer | ✓ | 项目ID |
| file_name | string |  | FileName 原始文件名，不解压时作为导入后的文件名 |
| transfer_id | string |  | TransferID 申请上传链接（kind=transfer）时返回的中转文件 ID |
| unzip | boolean |  | Unzip 是否自动解压，对应旧导入接口的请求头 X-Bscp-Unzip |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.exist | \[\][TypesTemplateItem](#types-template-item) |  |
| data.msg | string |  |
| data.non_exist | \[\][TypesTemplateItem](#types-template-item) |  |



#### 输入示例

```bash
POST /api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/config_item/import_by_transfer HTTP/1.1
Content-Type: application/json

{
  "file_name": "",
  "transfer_id": "",
  "unzip": false
}
```

#### 输出示例

```json
{
  "data": {
    "exist": [
      {
        "byte_size": 0,
        "file_mode": "",
        "file_type": "",
        "id": 0,
        "md5": "",
        "memo": "",
        "name": "",
        "path": "",
        "privilege": "",
        "sign": "",
        "user": "",
        "user_group": ""
      }
    ],
    "msg": "",
    "non_exist": [
      {
        "byte_size": 0,
        "file_mode": "",
        "file_type": "",
        "id": 0,
        "md5": "",
        "memo": "",
        "name": "",
        "path": "",
        "privilege": "",
        "sign": "",
        "user": "",
        "user_group": ""
      }
    ]
  }
}
```

### <span id="import-templates-by-transfer"></span> 按中转文件导入模板 (*import_templates_by_transfer*)

```
POST /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/import_by_transfer
```

#### 输入参数

| 参数名称 | 类型 | 是否必填 | 描述 |
|------|--------|------|---------|
| biz_id | integer | ✓ | 业务ID |
| project_id | integer | ✓ | 项目ID |
| template_space_id | integer | ✓ | 模板空间ID |
| file_name | string |  | FileName 原始文件名，不解压时作为导入后的文件名 |
| transfer_id | string |  | TransferID 申请上传链接（kind=transfer）时返回的中转文件 ID |
| unzip | boolean |  | Unzip 是否自动解压，对应旧导入接口的请求头 X-Bscp-Unzip |

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|
| code | integer | 返回码 |
| message | string | 返回消息 |
| code | integer | 返回码 |
| message | string | 返回消息 |
| data | object | 返回body |
| data.exist | \[\][TypesTemplateItem](#types-template-item) |  |
| data.msg | string |  |
| data.non_exist | \[\][TypesTemplateItem](#types-template-item) |  |



#### 输入示例

```bash
POST /api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/import_by_transfer HTTP/1.1
Content-Type: application/json

{
  "file_name": "",
  "transfer_id": "",
  "unzip": false
}
```

#### 输出示例

```json
{
  "data": {
    "exist": [
      {
        "byte_size": 0,
        "file_mode": "",
        "file_type": "",
        "id": 0,
        "md5": "",
        "memo": "",
        "name": "",
        "path": "",
        "privilege": "",
        "sign": "",
        "user": "",
        "user_group": ""
      }
    ],
    "msg": "",
    "non_exist": [
      {
        "byte_size": 0,
        "file_mode": "",
        "file_type": "",
        "id": 0,
        "md5": "",
        "memo": "",
        "name": "",
        "path": "",
        "privilege": "",
        "sign": "",
        "user": "",
        "user_group": ""
      }
    ]
  }
}
```

### <span id="init-multipart-upload"></span> 初始化文件分块上传 (*init_multipart_upload*)

```
POST /api/v1/biz/{biz_id}/content/multipart/init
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
POST /api/v1/biz/{biz_id}/content/multipart/init HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{
  "data": {}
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

### <span id="list-announcements"></span> 获取通知中心的当前公告 (*list_announcements*)

```
GET /api/v1/announcements
```

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/announcements HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="list-user-spaces"></span> list user spaces (*list_user_spaces*)

```
GET /api/v1/auth/user/spaces
```

#### 输出参数

| 参数名称 | 类型 | 描述 |
|------|--------|---------|

#### 输入示例

```bash
GET /api/v1/auth/user/spaces HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
```

### <span id="multipart-upload"></span> 分块上传文件内容 (*multipart_upload*)

```
PUT /api/v1/biz/{biz_id}/content/multipart/upload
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
PUT /api/v1/biz/{biz_id}/content/multipart/upload HTTP/1.1
Content-Type: application/json


```

#### 输出示例

```json
{}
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

### <span id="app-template-variable-referencereference"></span> AppTemplateVariableReferencereference


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| name | string| `string` |  | | 模板文件名 |  |
| path | string| `string` |  | | 模板文件路径 |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |



### <span id="compare-config-item-conflicts-resp-non-template-config"></span> CompareConfigItemConflictsRespNonTemplateConfig


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| configItemSpec | [PbciConfigItemSpec](#pbci-config-item-spec)| `PbciConfigItemSpec` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 文件配置项ID |  |
| isExist | boolean| `bool` |  | | 是否存在：是=true，否=false |  |
| md5 | string| `string` |  | | 文件MD5 |  |
| signature | string| `string` |  | | 文件sha256 |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="compare-config-item-conflicts-resp-template-config"></span> CompareConfigItemConflictsRespTemplateConfig


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isExist | boolean| `bool` |  | | 是否存在：是=true，否=false |  |
| templateRevisions | \[\][TemplateConfigTemplateRevisionDetail](#template-config-template-revision-detail)| `[]*TemplateConfigTemplateRevisionDetail` |  | |  |  |
| templateSetExist | boolean| `bool` |  | | 模板套餐是否存在：是=true，否=false |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetIsEmpty | boolean| `bool` |  | | 模板套餐是否为空：是=true，否=false |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |
| templateSpaceExist | boolean| `bool` |  | | 模板空间是否存在：是=true，否=false |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名 |  |



### <span id="config-add-tmpls-to-tmpl-sets-body"></span> ConfigAddTmplsToTmplSetsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| noSetSpecified | boolean| `bool` |  | | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID |  |



### <span id="config-approval-callback-body"></span> ConfigApprovalCallbackBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| callbackToken | string| `string` |  | |  |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| ticket | [PbreleaseTicket](#pbrelease-ticket)| `PbreleaseTicket` |  | |  |  |



### <span id="config-approve-body"></span> ConfigApproveBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| publishStatus | string| `string` |  | |  |  |
| reason | string| `string` |  | |  |  |



### <span id="config-batch-delete-config-items-body"></span> ConfigBatchDeleteConfigItemsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 键值配置项ID |  |



### <span id="config-batch-delete-groups-body"></span> ConfigBatchDeleteGroupsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 需批量操作的ID |  |



### <span id="config-batch-delete-hook-body"></span> ConfigBatchDeleteHookBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| force | boolean| `bool` |  | | 是否强制删除 |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 脚本ID |  |



### <span id="config-batch-delete-kv-body"></span> ConfigBatchDeleteKvBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 键值配置项ID |  |



### <span id="config-batch-delete-template-variable-body"></span> ConfigBatchDeleteTemplateVariableBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| ids | []int64 (formatted integer)| `[]int64` |  | | 需批量操作的ID |  |



### <span id="config-batch-un-delete-config-item-body"></span> ConfigBatchUnDeleteConfigItemBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 文件配置项ID |  |



### <span id="config-batch-un-delete-kv-body"></span> ConfigBatchUnDeleteKvBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| keys | []string| `[]string` |  | | 配置项名 |  |



### <span id="config-batch-update-template-permissions-body"></span> ConfigBatchUpdateTemplatePermissionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appIds | []int64 (formatted integer)| `[]int64` |  | | 服务ID |  |
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| noSetSpecified | boolean| `bool` |  | | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |  |
| privilege | string| `string` |  | | 文件权限 | `644` |
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |
| user | string| `string` |  | | 用户名 |  |
| userGroup | string| `string` |  | | 用户组名 |  |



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



### <span id="config-batch-upsert-templates-body"></span> ConfigBatchUpsertTemplatesBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsBatchUpsertTemplatesReqItem](#pbcs-batch-upsert-templates-req-item)| `[]*PbcsBatchUpsertTemplatesReqItem` |  | |  |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID，需要添加至某个套餐中 |  |



### <span id="config-check-app-template-binding-body"></span> ConfigCheckAppTemplateBindingBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding)| `[]*PbatbTemplateBinding` |  | |  |  |



### <span id="config-check-config-body"></span> ConfigCheckConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateGroups | \[\][PbcinConfigTemplateGroup](#pbcin-config-template-group)| `[]*PbcinConfigTemplateGroup` |  | | 配置模版组 |  |
| operateRange | [PbprocOperateRange](#pbproc-operate-range)| `PbprocOperateRange` |  | |  |  |



### <span id="config-check-template-set-references-apps-body"></span> ConfigCheckTemplateSetReferencesAppsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsCheckTemplateSetReferencesAppsReqItem](#pbcs-check-template-set-references-apps-req-item)| `[]*PbcsCheckTemplateSetReferencesAppsReqItem` |  | |  |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="config-client-annotation-statistics-body"></span> ConfigClientAnnotationStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-config-version-statistics-body"></span> ConfigClientConfigVersionStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-label-statistics-body"></span> ConfigClientLabelStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-pull-statistics-body"></span> ConfigClientPullStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-pull-trend-statistics-body"></span> ConfigClientPullTrendStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-specific-failed-reason-body"></span> ConfigClientSpecificFailedReasonBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-client-version-statistics-body"></span> ConfigClientVersionStatisticsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| foreignKeys | [interface{}](#interface)| `interface{}` |  | | 副维度的数据 |  |
| isDuplicates | boolean| `bool` |  | | 拉取趋势是否去重 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 心跳时间 |  |
| primaryKey | string| `string` |  | | 区分标签的主维度 |  |
| pullTime | int64 (formatted string)| `string` |  | | 拉取趋势时间 |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | | 搜索条件 |  |



### <span id="config-clone-app-body"></span> ConfigCloneAppBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| alias | string| `string` |  | | 服务别名 |  |
| approveType | string| `string` |  | | 审批类型：会签=count_sign、或签=or_sign |  |
| approver | string| `string` |  | | 审批人列表 |  |
| bindings | \[\][PbcsCloneAppReqTemplateBinding](#pbcs-clone-app-req-template-binding)| `[]*PbcsCloneAppReqTemplateBinding` |  | |  |  |
| configItems | \[\][PbcsCloneAppReqConfigItem](#pbcs-clone-app-req-config-item)| `[]*PbcsCloneAppReqConfigItem` |  | |  |  |
| configType | string| `string` |  | | 数据格式：文件型=file, 键值型=kv |  |
| dataType | string| `string` |  | | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |  |
| isApprove | boolean| `bool` |  | | 是否需要审批：是=true，否=false |  |
| kvItems | \[\][PbcsCloneAppReqKv](#pbcs-clone-app-req-kv)| `[]*PbcsCloneAppReqKv` |  | |  |  |
| memo | string| `string` |  | | 服务描述 |  |
| name | string| `string` |  | | 服务名称 |  |
| postHookId | int64 (formatted integer)| `int64` |  | | 后置脚本：脚本ID |  |
| preHookId | int64 (formatted integer)| `int64` |  | | 前置脚本：脚本ID |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="config-compare-config-body"></span> ConfigCompareConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessId | int64 (formatted integer)| `int64` |  | | CC进程ID |  |
| configVersionId | int64 (formatted integer)| `int64` |  | | 配置模版版本ID |  |
| moduleInstSeq | int64 (formatted integer)| `int64` |  | | 模块下的递增ID序号 |  |



### <span id="config-create-app-body"></span> ConfigCreateAppBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| alias | string| `string` | ✓ | | 服务别名 |  |
| approveType | string| `string` |  | | 审批类型：会签=count_sign、或签=or_sign |  |
| approver | string| `string` |  | | 审批人列表 |  |
| configType | string| `string` | ✓ | | 服务类型：文件型=file, 键值型=kv |  |
| dataType | string| `string` | ✓ | | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |  |
| isApprove | boolean| `bool` |  | | 是否需要审批：是=true，否=false |  |
| memo | string| `string` |  | | 服务描述 |  |
| name | string| `string` | ✓ | | 服务名称 |  |



### <span id="config-create-app-template-binding-body"></span> ConfigCreateAppTemplateBindingBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding)| `[]*PbatbTemplateBinding` |  | |  |  |



### <span id="config-create-client-query-body"></span> ConfigCreateClientQueryBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| searchCondition | [interface{}](#interface)| `interface{}` |  | | 搜索的值 |  |
| searchName | string| `string` |  | | 搜索条件 |  |
| searchType | string| `string` |  | | 搜索类型：recent、common |  |



### <span id="config-create-config-item-body"></span> ConfigCreateConfigItemBody


> 参数 sign和byte_size 需通过上传文件的接口返回，curl -X PUT /api/v1/biz/{biz_id}/content/upload -H 'Content-Type: text/plain' -d '文件内容'
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| memo | string| `string` |  | | 文件描述 |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 |  |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| user | string| `string` | ✓ | | 用户权限名 |  |
| userGroup | string| `string` | ✓ | | 用户组权限名 |  |



### <span id="config-create-config-template-body"></span> ConfigCreateConfigTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | | 目标平台: win、unix |  |
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 高亮风格 |  |
| isDraft | boolean| `bool` |  | | 本次保存的这条版本记录是否作为草稿（版本级），草稿版本不参与配置下发 |  |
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



### <span id="config-create-default-tmpl-space-body"></span> ConfigCreateDefaultTmplSpaceBody


  

[interface{}](#interface)

### <span id="config-create-environment-body"></span> ConfigCreateEnvironmentBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 环境备注 |  |
| name | string| `string` |  | | 环境名称 |  |
| type | string| `string` |  | | 环境类型 |  |



### <span id="config-create-group-body"></span> ConfigCreateGroupBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindApps | []int64 (formatted integer)| `[]int64` |  | | 绑定的服务 |  |
| mode | string| `string` |  | | 分组枚举类型：custom,debug |  |
| name | string| `string` | ✓ | | 分组名称 |  |
| public | boolean| `bool` | ✓ | `true`| 服务可见范围，公开=true，指定服务=false |  |
| selector | [interface{}](#interface)| `interface{}` | ✓ | | 标签选择器：op=(eq、ne、gt、ge...)等操作符 | `{"labels_and":[{"key":"env","op":"eq","value":"test"},{"key":"version","op":"gt","value":1}]}` |
| uid | string| `string` |  | | debug UID |  |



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



### <span id="config-create-hook-revision-body"></span> ConfigCreateHookRevisionBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` | ✓ | | 脚本内容 |  |
| memo | string| `string` |  | | 版本描述 |  |
| name | string| `string` | ✓ | | 版本号 |  |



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



### <span id="config-create-template-body"></span> ConfigCreateTemplateBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| memo | string| `string` |  | | 模板描述 |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 | `644` |
| revisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| revisionName | string| `string` | ✓ | | 模板文件版本号 |  |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID，需要添加至某个套餐中 |  |
| user | string| `string` | ✓ | | 用户名 |  |
| userGroup | string| `string` | ✓ | | 用户组名 |  |



### <span id="config-create-template-revision-body"></span> ConfigCreateTemplateRevisionBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 | `644` |
| revisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| revisionName | string| `string` | ✓ | | 模板文件版本号 |  |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| user | string| `string` | ✓ | | 用户名 |  |
| userGroup | string| `string` | ✓ | | 用户组名 |  |



### <span id="config-create-template-set-body"></span> ConfigCreateTemplateSetBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundApps | []int64 (formatted integer)| `[]int64` |  | | 绑定的服务 |  |
| memo | string| `string` |  | | 模板套餐描述 |  |
| name | string| `string` | ✓ | | 模板套餐名称 |  |
| public | boolean| `bool` | ✓ | `true`| 服务可见范围，公开=true，指定服务=false |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="config-create-template-space-body"></span> ConfigCreateTemplateSpaceBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 模板空间描述 |  |
| name | string| `string` | ✓ | | 模板空间名称 |  |



### <span id="config-create-template-variable-body"></span> ConfigCreateTemplateVariableBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| defaultVal | string| `string` |  | | 默认值 |  |
| memo | string| `string` |  | | 变量描述 |  |
| name | string| `string` | ✓ | | 变量名称 |  |
| type | string| `string` | ✓ | | 变量类型：string、number |  |



### <span id="config-delete-tmpls-from-tmpl-sets-body"></span> ConfigDeleteTmplsFromTmplSetsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |
| noSetSpecified | boolean| `bool` |  | | 是否未指定套餐：是=true，否=false, 区分全部套餐和未指定套餐 |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID |  |



### <span id="config-deprecate-release-body"></span> ConfigDeprecateReleaseBody


  

[interface{}](#interface)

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



### <span id="config-import-from-template-set-to-app-body"></span> ConfigImportFromTemplateSetToAppBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][ImportFromTemplateSetToAppReqBinding](#import-from-template-set-to-app-req-binding)| `[]*ImportFromTemplateSetToAppReqBinding` |  | |  |  |



### <span id="config-import-kvs-body"></span> ConfigImportKvsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| data | string| `string` |  | | 导入的数据 |  |



### <span id="config-import-other-format-template-variables-body"></span> ConfigImportOtherFormatTemplateVariablesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| data | string| `string` |  | |  |  |



### <span id="config-import-template-variables-body"></span> ConfigImportTemplateVariablesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| separator | string| `string` |  | `" "`| 分隔符：(" ",",",";","|") |  |
| variables | string| `string` |  | | 内容 | `bk_bscp_nginx_ip string 1.1.1.1` |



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



### <span id="config-list-client-events-body"></span> ConfigListClientEventsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| endTime | string| `string` |  | | 结束时间 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| order | [PbcsListClientEventsReqOrder](#pbcs-list-client-events-req-order)| `PbcsListClientEventsReqOrder` |  | |  |  |
| searchValue | string| `string` |  | | 搜索的值 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| startTime | string| `string` |  | | 开始时间 |  |



### <span id="config-list-client-label-and-annotation-body"></span> ConfigListClientLabelAndAnnotationBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 最后心跳时间 |  |



### <span id="config-list-clients-body"></span> ConfigListClientsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| lastHeartbeatTime | int64 (formatted string)| `string` |  | | 最后心跳时间 | `2024-11-14 17:53:47` |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| order | [PbcsListClientsReqOrder](#pbcs-list-clients-req-order)| `PbcsListClientsReqOrder` |  | |  |  |
| search | [PbclientClientQueryCondition](#pbclient-client-query-condition)| `PbclientClientQueryCondition` |  | |  |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-config-instances-body"></span> ConfigListConfigInstancesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| configTemplateId | int64 (formatted integer)| `int64` |  | | 配置模板ID |  |
| configTemplateVersionIds | []int64 (formatted integer)| `[]int64` |  | | 配置模板版本ID列表 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [PbcinConfigInstanceSearchCondition](#pbcin-config-instance-search-condition)| `PbcinConfigInstanceSearchCondition` |  | | 进程搜索过滤条件 |  |
| start | int64 (formatted integer)| `int64` |  | | 起始位置，从0开始 |  |



### <span id="config-list-config-item-by-tuple-body"></span> ConfigListConfigItemByTupleBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsListConfigItemByTupleReqItem](#pbcs-list-config-item-by-tuple-req-item)| `[]*PbcsListConfigItemByTupleReqItem` |  | |  |  |



### <span id="config-list-config-item-count-body"></span> ConfigListConfigItemCountBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | []int64 (formatted integer)| `[]int64` |  | | 服务ID |  |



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
| draft | boolean| `bool` |  | | 只返回当前草稿版本。草稿不参与生成、检查、下发，没有草稿时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 latest 同时为 true |  |
| latest | boolean| `bool` |  | | 只返回最新正式版本（排除草稿），即生成、检查、下发实际使用的版本。只有草稿、还没有正式版本时返回空列表。为 true 时忽略 search、start、limit、all，且不能与 draft 同时为 true |  |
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



### <span id="config-list-hook-revisions-body"></span> ConfigListHookRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| state | string| `string` |  | |  |  |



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



### <span id="config-list-task-batch-body"></span> ConfigListTaskBatchBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| executors | []string| `[]string` |  | | 执行帐户列表（创建者） |  |
| limit | int64 (formatted integer)| `int64` |  | | 限制数量 |  |
| sort | [PbcsSortRule](#pbcs-sort-rule)| `PbcsSortRule` |  | | 排序规则 |  |
| start | int64 (formatted integer)| `int64` |  | | 起始位置 |  |
| statuses | []string| `[]string` |  | | 执行状态列表: running, failed, succeed, partly_failed |  |
| taskActions | []string| `[]string` |  | | 任务动作列表: register,unregister, start, stop, restart, reload, kill |  |
| taskObjects | []string| `[]string` |  | | 任务对象类型列表: process, config_file |  |
| timeRangeEnd | string| `string` |  | | 时间范围终点（如：2024-01-31T23:59:59Z） |  |
| timeRangeStart | string| `string` |  | | 时间范围起点（如：2024-01-01T00:00:00Z） |  |



### <span id="config-list-template-by-tuple-body"></span> ConfigListTemplateByTupleBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsListTemplateByTupleReqItem](#pbcs-list-template-by-tuple-req-item)| `[]*PbcsListTemplateByTupleReqItem` |  | |  |  |



### <span id="config-list-template-revisions-body"></span> ConfigListTemplateRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-template-revisions-by-i-ds-body"></span> ConfigListTemplateRevisionsByIDsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 模板文件版本ID |  |



### <span id="config-list-template-sets-by-i-ds-body"></span> ConfigListTemplateSetsByIDsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID |  |



### <span id="config-list-template-variables-body"></span> ConfigListTemplateVariablesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| searchFields | string| `string` |  | | 支持搜索的字段：name |  |
| searchValue | string| `string` |  | | 搜索的值 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |
| topIds | []int64 (formatted integer)| `[]int64` |  | | 需置顶ID |  |



### <span id="config-list-templates-body"></span> ConfigListTemplatesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-templates-by-i-ds-body"></span> ConfigListTemplatesByIDsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



### <span id="config-list-templates-not-bound-body"></span> ConfigListTemplatesNotBoundBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-list-tmpl-bound-counts-body"></span> ConfigListTmplBoundCountsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



### <span id="config-list-tmpl-revision-bound-counts-body"></span> ConfigListTmplRevisionBoundCountsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisionIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件版本ID |  |



### <span id="config-list-tmpl-revision-names-by-tmpl-i-ds-body"></span> ConfigListTmplRevisionNamesByTmplIDsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



### <span id="config-list-tmpl-set-bound-counts-body"></span> ConfigListTmplSetBoundCountsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID |  |



### <span id="config-list-tmpl-spaces-by-i-ds-body"></span> ConfigListTmplSpacesByIDsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="config-list-tmpls-of-tmpl-set-body"></span> ConfigListTmplsOfTmplSetBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |
| limit | int64 (formatted integer)| `int64` |  | | 每页条数 |  |
| search | [interface{}](#interface)| `interface{}` |  | | 搜索 |  |
| start | int64 (formatted integer)| `int64` |  | | 当前页码 |  |



### <span id="config-operate-delete-process-body"></span> ConfigOperateDeleteProcessBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| processId | int64 (formatted integer)| `int64` |  | | 进程ID |  |



### <span id="config-operate-generate-config-body"></span> ConfigOperateGenerateConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 任务批次ID |  |
| operationType | string| `string` |  | | 操作类型：regenerate、retry |  |
| taskId | string| `string` |  | | 任务ID |  |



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



### <span id="config-preview-config-body"></span> ConfigPreviewConfigBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessId | int64 (formatted integer)| `int64` |  | | CC进程ID |  |
| moduleInstSeq | int64 (formatted integer)| `int64` |  | | 模块下的递增ID序号(未提供则默认渲染序列号最小的实例) |  |
| templateContent | string| `string` |  | | 配置模版内容 |  |



### <span id="config-process-filter-options-body"></span> ConfigProcessFilterOptionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 进程ID |  |
| environment | string| `string` |  | | 环境 |  |
| processTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 进程模板ID |  |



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



### <span id="config-retry-clients-body"></span> ConfigRetryClientsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否获取所有 |  |
| clientIds | []int64 (formatted integer)| `[]int64` |  | | 客户端ID |  |
| exclusionOperation | boolean| `bool` |  | | 是否排除操作：是=true，否=false |  |



### <span id="config-retry-tasks-body"></span> ConfigRetryTasksBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| taskAction | string| `string` |  | | 任务动作:config_publish、config_generate、process_operations |  |



### <span id="config-submit-publish-approve-body"></span> ConfigSubmitPublishApproveBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| all | boolean| `bool` |  | | 是否全量发布：是=true，否=false |  |
| default | boolean| `bool` |  | |  |  |
| grayPublishMode | string| `string` |  | | 灰度发布模式，仅在 all 为 false 时有效，枚举值：publish_by_labels,publish_by_groups |  |
| groupName | string| `string` |  | | 在 gray_publish_mode 为 publish_by_labels 时生效，用于根据 labels 生成一个分组时对其命名，如果有服务有可用的（绑定了服务）同 labels 的分组存在，则复用旧的分组，不会新创建分组 |  |
| groups | []int64 (formatted integer)| `[]int64` |  | | 分组ID |  |
| isCompare | boolean| `bool` |  | | 是否比较差异：是=true，否=false |  |
| labels | \[\][interface{}](#interface)| `[]interface{}` |  | | 要发布的标签列表，仅在 gray_publish_mode 为 publish_by_labels 时生效 |  |
| memo | string| `string` |  | | 描述 |  |
| publishTime | string| `string` |  | | 如果publish_type为scheduled时才会有值 | `2024-11-14 17:53:47` |
| publishType | string| `string` |  | | 发布策略：(manually、automatically、scheduled、immediately) |  |



### <span id="config-sync-cmdb-gse-status-body"></span> ConfigSyncCmdbGseStatusBody


  

[interface{}](#interface)

### <span id="config-un-delete-config-item-body"></span> ConfigUnDeleteConfigItemBody


  

[interface{}](#interface)

### <span id="config-un-delete-kv-body"></span> ConfigUnDeleteKvBody


  

[interface{}](#interface)

### <span id="config-un-deprecate-release-body"></span> ConfigUnDeprecateReleaseBody


  

[interface{}](#interface)

### <span id="config-undo-config-item-body"></span> ConfigUndoConfigItemBody


  

[interface{}](#interface)

### <span id="config-undo-kv-body"></span> ConfigUndoKvBody


  

[interface{}](#interface)

### <span id="config-update-app-body"></span> ConfigUpdateAppBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| alias | string| `string` | ✓ | | 服务别名 |  |
| approveType | string| `string` |  | | 审批类型：会签=count_sign、或签=or_sign |  |
| approver | string| `string` |  | | 审批人列表 |  |
| dataType | string| `string` | ✓ | | 键值型服务数据类型：(any、string、number、text、json、yaml、xml、secret) |  |
| isApprove | boolean| `bool` |  | | 是否需要审批：是=true，否=false |  |
| memo | string| `string` |  | | 服务描述 |  |
| name | string| `string` | ✓ | | 服务别名 |  |



### <span id="config-update-app-bound-tmpl-revisions-body"></span> ConfigUpdateAppBoundTmplRevisionsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding)| `[]*PbatbTemplateBinding` |  | |  |  |



### <span id="config-update-app-template-binding-body"></span> ConfigUpdateAppTemplateBindingBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding)| `[]*PbatbTemplateBinding` |  | |  |  |



### <span id="config-update-app-tmpl-variables-body"></span> ConfigUpdateAppTmplVariablesBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="config-update-client-query-body"></span> ConfigUpdateClientQueryBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| searchCondition | [interface{}](#interface)| `interface{}` |  | | 搜索的值 |  |
| searchName | string| `string` |  | | 搜索条件 |  |



### <span id="config-update-config-hook-body"></span> ConfigUpdateConfigHookBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| postHookId | int64 (formatted integer)| `int64` |  | | 后置脚本：脚本ID |  |
| preHookId | int64 (formatted integer)| `int64` |  | | 前置脚本：脚本ID |  |



### <span id="config-update-config-item-body"></span> ConfigUpdateConfigItemBody


> 参数 sign和byte_size 需通过上传文件的接口返回，curl -X PUT /api/v1/biz/{biz_id}/content/upload -H 'Content-Type: text/plain' -d '文件内容'
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| memo | string| `string` |  | | 文件描述 |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 |  |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| user | string| `string` | ✓ | | 用户权限名 |  |
| userGroup | string| `string` | ✓ | | 用户组权限名 |  |



### <span id="config-update-config-template-body"></span> ConfigUpdateConfigTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` |  | | 目标平台: win、unix |  |
| fullPath | string| `string` |  | | 文件路径 |  |
| highlightStyle | string| `string` |  | | 高亮风格 |  |
| isDraft | boolean| `bool` |  | | 本次保存的这条版本记录是否作为草稿（版本级），草稿版本不参与配置下发 |  |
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



### <span id="config-update-group-body"></span> ConfigUpdateGroupBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindApps | []int64 (formatted integer)| `[]int64` |  | | 绑定的服务 |  |
| mode | string| `string` |  | | 分组枚举类型：custom,debug |  |
| name | string| `string` |  | | 分组名称 |  |
| public | boolean| `bool` |  | `true`| 服务可见范围，公开=true，指定服务=false |  |
| selector | [interface{}](#interface)| `interface{}` |  | | 标签选择器：op=(eq、ne、gt、ge...)等操作符 | `{"labels_and":[{"key":"env","op":"eq","value":"test"},{"key":"version","op":"gt","value":1}]}` |
| uid | string| `string` |  | | debug UID |  |



### <span id="config-update-hook-body"></span> ConfigUpdateHookBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | |  |  |
| tags | []string| `[]string` |  | |  |  |



### <span id="config-update-hook-revision-body"></span> ConfigUpdateHookRevisionBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` | ✓ | | 内容 |  |
| memo | string| `string` |  | | 描述 |  |
| name | string| `string` | ✓ | | 脚本版本号 |  |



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



### <span id="config-update-template-body"></span> ConfigUpdateTemplateBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 模板文件描述 |  |



### <span id="config-update-template-revision-body"></span> ConfigUpdateTemplateRevisionBody


> 请求参数
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 | `644` |
| revisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| revisionName | string| `string` | ✓ | | 模板文件版本号 |  |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| user | string| `string` | ✓ | | 用户名 |  |
| userGroup | string| `string` | ✓ | | 用户组名 |  |



### <span id="config-update-template-set-body"></span> ConfigUpdateTemplateSetBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundApps | []int64 (formatted integer)| `[]int64` |  | |  |  |
| force | boolean| `bool` |  | | 是否强制：是=true，否=false |  |
| memo | string| `string` |  | | 模板套餐描述 |  |
| name | string| `string` |  | | 模板套餐名称 |  |
| public | boolean| `bool` |  | `true`| 服务可见范围，公开=true，指定服务=false |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="config-update-template-space-body"></span> ConfigUpdateTemplateSpaceBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 模板空间描述 |  |



### <span id="config-update-template-variable-body"></span> ConfigUpdateTemplateVariableBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| defaultVal | string| `string` |  | | 默认值 |  |
| memo | string| `string` |  | | 变量描述 |  |



### <span id="get-hook-info-spec-releases"></span> GetHookInfoSpecReleases


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| notReleaseId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="grant-resource-creator-action-req-ancestor"></span> GrantResourceCreatorActionReqAncestor


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | |  |  |
| system | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |



### <span id="import-from-template-set-to-app-req-binding"></span> ImportFromTemplateSetToAppReqBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisions | \[\][ImportFromTemplateSetToAppReqBindingTemplateRevisionBinding](#import-from-template-set-to-app-req-binding-template-revision-binding)| `[]*ImportFromTemplateSetToAppReqBindingTemplateRevisionBinding` |  | | 模板版本 |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名称 |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名称 |  |



### <span id="import-from-template-set-to-app-req-binding-template-revision-binding"></span> ImportFromTemplateSetToAppReqBindingTemplateRevisionBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isLatest | boolean| `bool` |  | | 是否最新版本 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateName | string| `string` |  | | 模板名称 |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionName | string| `string` |  | | 模板版本号 |  |



### <span id="list-all-groups-data-bind-app"></span> ListAllGroupsDataBindApp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| name | string| `string` |  | | 服务名 |  |



### <span id="list-all-groups-resp-list-all-groups-data"></span> ListAllGroupsRespListAllGroupsData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindApps | \[\][ListAllGroupsDataBindApp](#list-all-groups-data-bind-app)| `[]*ListAllGroupsDataBindApp` |  | | 绑定的服务 |  |
| edited | boolean| `bool` |  | | 分组是否编辑过（old_selector和new_selector不一致 |  |
| envApps | \[\][PbtsetEnvApps](#pbtset-env-apps)| `[]*PbtsetEnvApps` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 分组ID |  |
| name | string| `string` |  | | 分组名 |  |
| public | boolean| `bool` |  | | 服务可见范围，公开=true，指定服务=false |  |
| releasedAppsNum | int64 (formatted integer)| `int64` |  | | 已上线应用数量 |  |
| selector | [interface{}](#interface)| `interface{}` |  | | 标签选择器：op=(eq、ne、gt、ge...)等操作符 | `{"labels_and":[{"key":"env","op":"eq","value":"test"},{"key":"version","op":"gt","value":1}]}` |



### <span id="list-app-groups-resp-list-app-groups-data"></span> ListAppGroupsRespListAppGroupsData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| edited | boolean| `bool` |  | | 分组是否编辑过（old_selector和new_selector不一致 |  |
| groupId | int64 (formatted integer)| `int64` |  | | 分组ID |  |
| groupName | string| `string` |  | |  |  |
| newSelector | [interface{}](#interface)| `interface{}` |  | | 即将上线的分组选择器 |  |
| oldSelector | [interface{}](#interface)| `interface{}` |  | | 当前线上分组选择器，如未上线则为空 |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |



### <span id="list-group-released-apps-resp-list-group-released-apps-data"></span> ListGroupReleasedAppsRespListGroupReleasedAppsData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | |  |  |
| appName | string| `string` |  | | 服务名称 |  |
| edited | boolean| `bool` |  | | 是否为已编辑状态 |  |
| envDisplay | string| `string` |  | | 环境名称 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |
| releaseTime | date-time (formatted string)| `strfmt.DateTime` |  | | 服务版本上线时间 |  |



### <span id="list-hook-revisions-resp-list-hook-revisions-data"></span> ListHookRevisionsRespListHookRevisionsData


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundNum | int64 (formatted integer)| `int64` |  | |  |  |
| confirmDelete | boolean| `bool` |  | |  |  |
| hookRevision | [PbhrHookRevision](#pbhr-hook-revision)| `PbhrHookRevision` |  | |  |  |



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



### <span id="template-config-template-revision-detail"></span> TemplateConfigTemplateRevisionDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isLatest | boolean| `bool` |  | | 是否最新：是=true，否=false |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| variables | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="template-revision-names-detailrevision-names"></span> TemplateRevisionNamesDetailrevision_names


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| templateRevisionName | string| `string` |  | | 模板文件版本名 |  |



### <span id="template-set-of-biz-detail-template-set-of-biz"></span> TemplateSetOfBizDetailTemplateSetOfBiz


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="cc-resource-limit"></span> cc.ResourceLimit


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appConfigCnt | integer| `int64` |  | | AppConfigCnt 单个app下允许创建的配置数（模版+非模版），默认为2000 |  |
| maxFileSize | integer| `int64` |  | | MaxFileSize 配置文件大小上限，单位 MB，默认为200MB |  |
| maxUploadContentLength | integer| `int64` |  | | MaxUploadContentLength 最大内容长度 |  |
| tmplSetTmplCnt | integer| `int64` |  | | TmplSetTmplCnt 单个模版套餐下允许创建的模版数，默认为2000 |  |



### <span id="kit-user"></span> kit.User


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| avatar_url | string| `string` |  | |  |  |
| tenant_id | string| `string` |  | |  |  |
| time_zone | string| `string` |  | |  |  |
| username | string| `string` |  | |  |  |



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



### <span id="pbapp-audit-app"></span> pbappAuditApp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| approveType | string| `string` |  | | 审批类型：会签=count_sign、或签=or_sign |  |
| creator | string| `string` |  | | 创建人 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| name | string| `string` |  | | 服务名 |  |



### <span id="pbas-authorize-batch-resp"></span> pbasAuthorizeBatchResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| decisions | \[\][PbasDecision](#pbas-decision)| `[]*PbasDecision` |  | |  |  |



### <span id="pbas-basic"></span> pbasBasic


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| action | string| `string` |  | |  |  |
| resourceId | int64 (formatted integer)| `int64` |  | |  |  |
| type | string| `string` |  | |  |  |



### <span id="pbas-basic-detail"></span> pbasBasicDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| action | string| `string` |  | |  |  |
| actionName | string| `string` |  | |  |  |
| resourceId | string| `string` |  | |  |  |
| resourceName | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |
| typeName | string| `string` |  | |  |  |



### <span id="pbas-c-m-d-b"></span> pbasCMDB


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appCode | string| `string` |  | |  |  |
| appSecret | string| `string` |  | |  |  |
| bkUserName | string| `string` |  | |  |  |
| host | string| `string` |  | |  |  |
| useEsb | boolean| `bool` |  | |  |  |



### <span id="pbas-check-permission-req"></span> pbasCheckPermissionReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| resources | \[\][PbasResourceAttribute](#pbas-resource-attribute)| `[]*PbasResourceAttribute` |  | |  |  |



### <span id="pbas-check-permission-resp"></span> pbasCheckPermissionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| applyUrl | string| `string` |  | |  |  |
| isAllowed | boolean| `bool` |  | |  |  |
| resources | \[\][PbasBasicDetail](#pbas-basic-detail)| `[]*PbasBasicDetail` |  | |  |  |



### <span id="pbas-decision"></span> pbasDecision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| authorized | boolean| `bool` |  | |  |  |
| resource | [PbasResourceAttribute](#pbas-resource-attribute)| `PbasResourceAttribute` |  | |  |  |



### <span id="pbas-e-s-b"></span> pbasESB


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appCode | string| `string` |  | |  |  |
| appSecret | string| `string` |  | |  |  |
| endpoints | []string| `[]string` |  | |  |  |
| tls | [PbasTLS](#pbas-tls)| `PbasTLS` |  | |  |  |
| user | string| `string` |  | |  |  |



### <span id="pbas-get-auth-conf-resp"></span> pbasGetAuthConfResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| cmdb | [PbasCMDB](#pbas-c-m-d-b)| `PbasCMDB` |  | |  |  |
| esb | [PbasESB](#pbas-e-s-b)| `PbasESB` |  | |  |  |
| loginAuth | [PbasLoginAuth](#pbas-login-auth)| `PbasLoginAuth` |  | |  |  |



### <span id="pbas-get-permission-to-apply-resp"></span> pbasGetPermissionToApplyResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| applyUrl | string| `string` |  | |  |  |
| permission | [PbasIamPermission](#pbas-iam-permission)| `PbasIamPermission` |  | |  |  |



### <span id="pbas-i-a-m-verify-resp"></span> pbasIAMVerifyResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isAuthorized | boolean| `bool` |  | |  |  |



### <span id="pbas-iam-action"></span> pbasIamAction


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | |  |  |
| name | string| `string` |  | |  |  |
| relatedResourceTypes | \[\][PbasIamResourceType](#pbas-iam-resource-type)| `[]*PbasIamResourceType` |  | |  |  |



### <span id="pbas-iam-permission"></span> pbasIamPermission


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| actions | \[\][PbasIamAction](#pbas-iam-action)| `[]*PbasIamAction` |  | |  |  |
| systemId | string| `string` |  | |  |  |
| systemName | string| `string` |  | |  |  |



### <span id="pbas-iam-resource-attribute"></span> pbasIamResourceAttribute


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | |  |  |
| values | \[\][PbasIamResourceAttributeValue](#pbas-iam-resource-attribute-value)| `[]*PbasIamResourceAttributeValue` |  | |  |  |



### <span id="pbas-iam-resource-attribute-value"></span> pbasIamResourceAttributeValue


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | |  |  |



### <span id="pbas-iam-resource-instance"></span> pbasIamResourceInstance


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | |  |  |
| name | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |
| typeName | string| `string` |  | |  |  |



### <span id="pbas-iam-resource-instances"></span> pbasIamResourceInstances


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| instances | \[\][PbasIamResourceInstance](#pbas-iam-resource-instance)| `[]*PbasIamResourceInstance` |  | |  |  |



### <span id="pbas-iam-resource-type"></span> pbasIamResourceType


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attributes | \[\][PbasIamResourceAttribute](#pbas-iam-resource-attribute)| `[]*PbasIamResourceAttribute` |  | |  |  |
| instances | \[\][PbasIamResourceInstances](#pbas-iam-resource-instances)| `[]*PbasIamResourceInstances` |  | |  |  |
| systemId | string| `string` |  | |  |  |
| systemName | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |
| typeName | string| `string` |  | |  |  |



### <span id="pbas-list-user-space-resp"></span> pbasListUserSpaceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbasSpace](#pbas-space)| `[]*PbasSpace` |  | |  |  |



### <span id="pbas-login-auth"></span> pbasLoginAuth


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| gwPubkey | string| `string` |  | |  |  |
| host | string| `string` |  | |  |  |
| innerHost | string| `string` |  | |  |  |
| provider | string| `string` |  | |  |  |
| useEsb | boolean| `bool` |  | |  |  |



### <span id="pbas-page"></span> pbasPage






**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| limit | int64 (formatted integer)| `int64` |  | |  |  |
| offset | int64 (formatted integer)| `int64` |  | |  |  |
| page | int64 (formatted integer)| `int64` |  | |  |  |
| pageSize | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbas-pull-resource-req"></span> pbasPullResourceReq






**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| filter | [interface{}](#interface)| `interface{}` |  | |  |  |
| method | string| `string` |  | |  |  |
| page | [PbasPage](#pbas-page)| `PbasPage` |  | |  |  |
| requires | []string| `[]string` |  | |  |  |
| type | string| `string` |  | |  |  |



### <span id="pbas-query-space-resp"></span> pbasQuerySpaceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbasSpace](#pbas-space)| `[]*PbasSpace` |  | |  |  |



### <span id="pbas-resource-attribute"></span> pbasResourceAttribute


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| basic | [PbasBasic](#pbas-basic)| `PbasBasic` |  | |  |  |
| bizId | int64 (formatted integer)| `int64` |  | |  |  |
| environmentId | int64 (formatted integer)| `int64` |  | |  |  |
| projectId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbas-space"></span> pbasSpace


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| spaceEnName | string| `string` |  | |  |  |
| spaceId | string| `string` |  | |  |  |
| spaceName | string| `string` |  | |  |  |
| spaceTypeId | string| `string` |  | |  |  |
| spaceTypeName | string| `string` |  | |  |  |
| spaceUid | string| `string` |  | |  |  |



### <span id="pbas-tls"></span> pbasTLS


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| caFile | string| `string` |  | |  |  |
| certFile | string| `string` |  | |  |  |
| insecureSkipVerify | boolean| `bool` |  | |  |  |
| keyFile | string| `string` |  | |  |  |
| password | string| `string` |  | |  |  |



### <span id="pbas-user-info"></span> pbasUserInfo


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| userName | string| `string` |  | |  |  |



### <span id="pbas-verify-env-resp"></span> pbasVerifyEnvResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exists | boolean| `bool` |  | | 环境是否存在 |  |



### <span id="pbas-verify-project-resp"></span> pbasVerifyProjectResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exists | boolean| `bool` |  | | 项目是否存在 |  |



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



### <span id="pbatb-app-template-binding"></span> pbatbAppTemplateBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbatbAppTemplateBindingAttachment](#pbatb-app-template-binding-attachment)| `PbatbAppTemplateBindingAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 服务绑定模板套餐后的ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbatbAppTemplateBindingSpec](#pbatb-app-template-binding-spec)| `PbatbAppTemplateBindingSpec` |  | |  |  |



### <span id="pbatb-app-template-binding-attachment"></span> pbatbAppTemplateBindingAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |



### <span id="pbatb-app-template-binding-spec"></span> pbatbAppTemplateBindingSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindings | \[\][PbatbTemplateBinding](#pbatb-template-binding)| `[]*PbatbTemplateBinding` |  | |  |  |
| latestTemplateIds | []int64 (formatted integer)| `[]int64` |  | | 最新模板ID：模板文件版本是最新的版本 |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |
| templateRevisionIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件版本ID |  |
| templateSetIds | []int64 (formatted integer)| `[]int64` |  | | 模板套餐ID |  |
| templateSpaceIds | []int64 (formatted integer)| `[]int64` |  | | 模板空间ID |  |



### <span id="pbatb-conflict"></span> pbatbConflict


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateName | string| `string` |  | | 模板文件名 |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="pbatb-released-app-bound-tmpl-revision"></span> pbatbReleasedAppBoundTmplRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| createAt | string| `string` |  | | 更新时间 |  |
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
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名 |  |
| updateAt | string| `string` |  | | 更新时间 |  |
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



### <span id="pbatv-app-template-variable-reference"></span> pbatvAppTemplateVariableReference


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| references | \[\][AppTemplateVariableReferencereference](#app-template-variable-referencereference)| `[]*AppTemplateVariableReferencereference` |  | |  |  |
| variableName | string| `string` |  | | 变量名 |  |



### <span id="pbaudit-audit"></span> pbauditAudit


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbauditAuditAttachment](#pbaudit-audit-attachment)| `PbauditAuditAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| revision | [PbauditRevision](#pbaudit-revision)| `PbauditRevision` |  | |  |  |
| spec | [PbauditAuditSpec](#pbaudit-audit-spec)| `PbauditAuditSpec` |  | |  |  |



### <span id="pbaudit-audit-attachment"></span> pbauditAuditAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | |  |  |
| bizId | int64 (formatted integer)| `int64` |  | |  |  |
| projectId | int64 (formatted integer)| `int64` |  | |  |  |
| resId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbaudit-audit-spec"></span> pbauditAuditSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| action | string| `string` |  | |  |  |
| appCode | string| `string` |  | |  |  |
| detail | string| `string` |  | |  |  |
| isCompare | boolean| `bool` |  | |  |  |
| operateWay | string| `string` |  | |  |  |
| operator | string| `string` |  | |  |  |
| resInstance | string| `string` |  | |  |  |
| resType | string| `string` |  | |  |  |
| rid | string| `string` |  | |  |  |
| status | string| `string` |  | |  |  |



### <span id="pbaudit-list-audits-app-strategy"></span> pbauditListAuditsAppStrategy


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| app | [PbappAuditApp](#pbapp-audit-app)| `PbappAuditApp` |  | |  |  |
| audit | [PbauditAudit](#pbaudit-audit)| `PbauditAudit` |  | |  |  |
| strategy | [PbstrategyAuditStrategy](#pbstrategy-audit-strategy)| `PbstrategyAuditStrategy` |  | |  |  |



### <span id="pbaudit-revision"></span> pbauditRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createdAt | string| `string` |  | |  |  |



### <span id="pbbase-created-revision"></span> pbbaseCreatedRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |



### <span id="pbbase-empty-resp"></span> pbbaseEmptyResp


  

[interface{}](#interface)

### <span id="pbbase-revision"></span> pbbaseRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |
| reviser | string| `string` |  | | 更新人 |  |
| updateAt | string| `string` |  | | 更新时间 |  |



### <span id="pbce-client-event"></span> pbceClientEvent


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbceClientEventAttachment](#pbce-client-event-attachment)| `PbceClientEventAttachment` |  | |  |  |
| heartbeatTime | date-time (formatted string)| `strfmt.DateTime` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端事件ID |  |
| messageType | string| `string` |  | |  |  |
| originalReleaseName | string| `string` |  | |  |  |
| spec | [PbceClientEventSpec](#pbce-client-event-spec)| `PbceClientEventSpec` |  | |  |  |
| targetReleaseName | string| `string` |  | |  |  |



### <span id="pbce-client-event-attachment"></span> pbceClientEventAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| clientId | int64 (formatted integer)| `int64` |  | | 客户端ID |  |
| clientMode | string| `string` |  | | 拉取方式：pull、watch |  |
| cursorId | string| `string` |  | | 事件ID |  |
| uid | string| `string` |  | | 客户端UID |  |



### <span id="pbce-client-event-spec"></span> pbceClientEventSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| downloadFileNum | int64 (formatted integer)| `int64` |  | | 下载的文件数 |  |
| downloadFileSize | double (formatted number)| `float64` |  | | 下载的文件大小 |  |
| endTime | date-time (formatted string)| `strfmt.DateTime` |  | | 结束时间 |  |
| failedDetailReason | string| `string` |  | | 失败详细信息原因 |  |
| originalReleaseId | int64 (formatted integer)| `int64` |  | | 源版本ID |  |
| releaseChangeFailedReason | string| `string` |  | | 发布变更失败原因 |  |
| releaseChangeStatus | string| `string` |  | | 配置拉取状态 |  |
| specificFailedReason | string| `string` |  | | 具体失败原因 |  |
| startTime | date-time (formatted string)| `strfmt.DateTime` |  | | 开始时间 |  |
| targetReleaseId | int64 (formatted integer)| `int64` |  | | 模板版本ID |  |
| totalFileNum | int64 (formatted integer)| `int64` |  | | 总文件数 |  |
| totalFileSize | double (formatted number)| `float64` |  | | 总文件大小 |  |
| totalSeconds | double (formatted number)| `float64` |  | | 总耗时 |  |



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



### <span id="pbci-list-config-item-counts"></span> pbciListConfigItemCounts


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| updateAt | string| `string` |  | | 更新时间 |  |



### <span id="pbcin-choice"></span> pbcinChoice


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | | 选项ID |  |
| name | string| `string` |  | | 选项名称 |  |



### <span id="pbcin-config-content"></span> pbcinConfigContent


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| checksum | string| `string` |  | |  |  |
| content | string| `string` |  | |  |  |



### <span id="pbcin-config-instance"></span> pbcinConfigInstance


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| ccProcessId | int64 (formatted integer)| `int64` |  | | CC进程ID |  |
| configTemplateId | int64 (formatted integer)| `int64` |  | | 配置模板ID |  |
| configTemplateName | string| `string` |  | | 配置模板名称 |  |
| configVersionMemo | string| `string` |  | | 配置模版版本描述 |  |
| configVersionName | string| `string` |  | | 配置模版关联的版本号名称 |  |
| fileName | string| `string` |  | | 文件名称 |  |
| latestTemplateRevisionId | int64 (formatted integer)| `int64` |  | | 最新的配置模版版本ID |  |
| module | string| `string` |  | | 模块名称 |  |
| moduleInstSeq | int64 (formatted integer)| `int64` |  | | 模块实例序列号 |  |
| processAlias | string| `string` |  | | 进程别名 |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| serviceInstance | string| `string` |  | | 服务实例名称 |  |
| set | string| `string` |  | | 集群名称 |  |



### <span id="pbcin-config-instance-filter-options"></span> pbcinConfigInstanceFilterOptions


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| latestTemplateRevisionId | int64 (formatted integer)| `int64` |  | | 最新的配置模版版本ID |  |
| latestTemplateRevisionName | string| `string` |  | | 最新的配置模版版本号 |  |
| templateVersionChoices | \[\][PbcinChoice](#pbcin-choice)| `[]*PbcinChoice` |  | | 配置模版版本查询选项 |  |



### <span id="pbcin-config-instance-search-condition"></span> pbcinConfigInstanceSearchCondition


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 进程ID |  |
| environment | string| `string` |  | | 环境 |  |
| expressionScope | [PbprocExpressionScope](#pbproc-expression-scope)| `PbprocExpressionScope` |  | | 表达式范围(附加过滤) |  |
| modules | []string| `[]string` |  | | 模块名称 |  |
| processAliases | []string| `[]string` |  | | 进程别名 |  |
| serviceInstances | []string| `[]string` |  | | 服务名称 |  |
| sets | []string| `[]string` |  | | 集群名称 |  |



### <span id="pbcin-config-template-group"></span> pbcinConfigTemplateGroup


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | CC进程ID列表 |  |
| configTemplateId | int64 (formatted integer)| `int64` |  | | 配置模版ID |  |
| configTemplateVersionId | int64 (formatted integer)| `int64` |  | | 配置模版版本ID |  |



### <span id="pbcin-config-version"></span> pbcinConfigVersion


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| data | [PbcinConfigContent](#pbcin-config-content)| `PbcinConfigContent` |  | |  |  |
| operator | string| `string` |  | |  |  |
| timestamp | date-time (formatted string)| `strfmt.DateTime` |  | |  |  |



### <span id="pbclient-client"></span> pbclientClient


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbclientClientAttachment](#pbclient-client-attachment)| `PbclientClientAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端ID |  |
| messageType | string| `string` |  | |  |  |
| spec | [PbclientClientSpec](#pbclient-client-spec)| `PbclientClientSpec` |  | |  |  |



### <span id="pbclient-client-attachment"></span> pbclientClientAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |
| uid | string| `string` |  | | 客户端UID |  |



### <span id="pbclient-client-query-condition"></span> pbclientClientQueryCondition


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| annotations | [interface{}](#interface)| `interface{}` |  | | 附加信息 |  |
| clientIds | []int64 (formatted integer)| `[]int64` |  | | 客户端ID |  |
| clientType | string| `string` |  | | 客户端组件类型 |  |
| clientVersion | string| `string` |  | | 客户端组件版本 |  |
| currentReleaseName | string| `string` |  | | 当前版本 |  |
| endPullTime | string| `string` |  | | 结束拉取时间 |  |
| failedReason | string| `string` |  | | 客户端失败主类原因 |  |
| ip | string| `string` |  | | 客户端IP |  |
| label | []string| `[]string` |  | | 客户端标签 |  |
| onlineStatus | []string| `[]string` |  | | 在线状态：online、offline |  |
| releaseChangeStatus | []string| `[]string` |  | | 最近一次拉取状态：Success、Failed、Processing、Skip |  |
| startPullTime | string| `string` |  | | 开始拉取时间 |  |
| targetReleaseName | string| `string` |  | | 目标版本 |  |
| uid | string| `string` |  | | 客户端UID |  |



### <span id="pbclient-client-resource"></span> pbclientClientResource


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| cpuAvgUsage | double (formatted number)| `float64` |  | | 平均cpu使用率 |  |
| cpuMaxUsage | double (formatted number)| `float64` |  | | 最大cpu使用率 |  |
| cpuMinUsage | double (formatted number)| `float64` |  | | 最小cpu使用率 |  |
| cpuUsage | double (formatted number)| `float64` |  | | 当前cpu使用率 |  |
| memoryAvgUsage | uint64 (formatted string)| `string` |  | | 平均内存使用率 |  |
| memoryMaxUsage | uint64 (formatted string)| `string` |  | | 最大内存使用率 |  |
| memoryMinUsage | uint64 (formatted string)| `string` |  | | 最小内存使用率 |  |
| memoryUsage | uint64 (formatted string)| `string` |  | | 当前内存使用率 |  |



### <span id="pbclient-client-spec"></span> pbclientClientSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| annotations | string| `string` |  | | 附加信息 |  |
| clientType | string| `string` |  | | 客户端组件类型 |  |
| clientVersion | string| `string` |  | | 客户端组件版本 |  |
| currentReleaseId | int64 (formatted integer)| `int64` |  | | 当前版本ID |  |
| currentReleaseName | string| `string` |  | | 当前版本 |  |
| failedDetailReason | string| `string` |  | | 失败详细信息原因 |  |
| firstConnectTime | date-time (formatted string)| `strfmt.DateTime` |  | | 首次拉取时间 |  |
| ip | string| `string` |  | | 客户端IP |  |
| labels | string| `string` |  | | 客户端标签 |  |
| lastHeartbeatTime | date-time (formatted string)| `strfmt.DateTime` |  | | 最后一次拉取时间 |  |
| onlineStatus | string| `string` |  | | 在线状态：online、offline |  |
| releaseChangeFailedReason | string| `string` |  | | 发布变更失败原因 |  |
| releaseChangeStatus | string| `string` |  | | 最近一次拉取状态：Success、Failed、Processing、Skip |  |
| resource | [PbclientClientResource](#pbclient-client-resource)| `PbclientClientResource` |  | |  |  |
| specificFailedReason | string| `string` |  | | 具体失败原因 |  |
| targetReleaseId | int64 (formatted integer)| `int64` |  | | 目标版本ID |  |
| targetReleaseName | string| `string` |  | | 目标版本 |  |
| totalSeconds | double (formatted number)| `float64` |  | | 变更总耗时 |  |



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



### <span id="pbcq-client-query"></span> pbcqClientQuery


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbcqClientQueryAttachment](#pbcq-client-query-attachment)| `PbcqClientQueryAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 客户端查询条件ID |  |
| spec | [PbcqClientQuerySpec](#pbcq-client-query-spec)| `PbcqClientQuerySpec` |  | |  |  |



### <span id="pbcq-client-query-attachment"></span> pbcqClientQueryAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbcq-client-query-spec"></span> pbcqClientQuerySpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createdAt | date-time (formatted string)| `strfmt.DateTime` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建人 |  |
| searchCondition | [interface{}](#interface)| `interface{}` |  | | 搜索条件 |  |
| searchName | string| `string` |  | | 搜索名 |  |
| searchType | string| `string` |  | | 搜索类型：recent、commo |  |
| updatedAt | date-time (formatted string)| `strfmt.DateTime` |  | | 更新时间 |  |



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



### <span id="pbcs-add-tmpls-to-tmpl-sets-resp"></span> pbcsAddTmplsToTmplSetsResp


  

[interface{}](#interface)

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



### <span id="pbcs-batch-delete-template-resp"></span> pbcsBatchDeleteTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-batch-un-delete-config-item-resp"></span> pbcsBatchUnDeleteConfigItemResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| failedIds | []int64 (formatted integer)| `[]int64` |  | | 操作失败的ID |  |
| successfulIds | []int64 (formatted integer)| `[]int64` |  | | 操作成功的ID |  |



### <span id="pbcs-batch-un-delete-kv-resp"></span> pbcsBatchUnDeleteKvResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| failedKeys | []string| `[]string` |  | | 删除失败的key |  |
| successfulKeys | []string| `[]string` |  | | 删除成功的key |  |



### <span id="pbcs-batch-update-template-permissions-resp"></span> pbcsBatchUpdateTemplatePermissionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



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



### <span id="pbcs-batch-upsert-templates-req-item"></span> pbcsBatchUpsertTemplatesReqItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` | ✓ | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| fileMode | string| `string` | ✓ | `"unix"`| 文件模式 |  |
| fileType | string| `string` | ✓ | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| id | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| md5 | string| `string` | ✓ | | 文件MD5 |  |
| memo | string| `string` |  | | 模板描述 |  |
| name | string| `string` | ✓ | | 文件名 |  |
| path | string| `string` | ✓ | | 文件路径 |  |
| privilege | string| `string` | ✓ | | 文件权限 | `644` |
| sign | string| `string` | ✓ | | 文件sha256 |  |
| user | string| `string` | ✓ | | 用户名 |  |
| userGroup | string| `string` | ✓ | | 用户组名 |  |



### <span id="pbcs-batch-upsert-templates-resp"></span> pbcsBatchUpsertTemplatesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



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



### <span id="pbcs-check-app-template-binding-resp"></span> pbcsCheckAppTemplateBindingResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatbConflict](#pbatb-conflict)| `[]*PbatbConflict` |  | |  |  |



### <span id="pbcs-check-client-query-name-resp"></span> pbcsCheckClientQueryNameResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exist | boolean| `bool` |  | | 是否存在：是=true，否=false |  |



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



### <span id="pbcs-check-release-name-resp"></span> pbcsCheckReleaseNameResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exist | boolean| `bool` |  | | 是否存在：是=true，否=false |  |



### <span id="pbcs-check-template-set-references-apps-req-item"></span> pbcsCheckTemplateSetReferencesAppsReqItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |



### <span id="pbcs-check-template-set-references-apps-resp"></span> pbcsCheckTemplateSetReferencesAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsCheckTemplateSetReferencesAppsRespItem](#pbcs-check-template-set-references-apps-resp-item)| `[]*PbcsCheckTemplateSetReferencesAppsRespItem` |  | |  |  |



### <span id="pbcs-check-template-set-references-apps-resp-item"></span> pbcsCheckTemplateSetReferencesAppsRespItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appExceedsLimit | boolean| `bool` |  | |  |  |
| appExceedsQuantity | int64 (formatted integer)| `int64` |  | |  |  |
| appId | int64 (formatted integer)| `int64` |  | |  |  |
| appName | string| `string` |  | | 服务名称 |  |
| templateSetExceedsLimit | boolean| `bool` |  | |  |  |
| templateSetExceedsQuantity | int64 (formatted integer)| `int64` |  | |  |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | |  |  |



### <span id="pbcs-clone-app-req-config-item"></span> pbcsCloneAppReqConfigItem


  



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



### <span id="pbcs-clone-app-req-kv"></span> pbcsCloneAppReqKv


  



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



### <span id="pbcs-clone-app-req-template-binding"></span> pbcsCloneAppReqTemplateBinding


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateBinding | [PbatbTemplateBinding](#pbatb-template-binding)| `PbatbTemplateBinding` |  | |  |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbcs-cmdb-gse-status-resp"></span> pbcsCmdbGseStatusResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| lastSyncTime | date-time (formatted string)| `strfmt.DateTime` |  | | 最近一次同步时间 |  |
| status | string| `string` |  | | 同步状态 |  |



### <span id="pbcs-compare-config-item-conflicts-resp"></span> pbcsCompareConfigItemConflictsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| nonTemplateConfigs | \[\][CompareConfigItemConflictsRespNonTemplateConfig](#compare-config-item-conflicts-resp-non-template-config)| `[]*CompareConfigItemConflictsRespNonTemplateConfig` |  | | 非模板文件 |  |
| templateConfigs | \[\][CompareConfigItemConflictsRespTemplateConfig](#compare-config-item-conflicts-resp-template-config)| `[]*CompareConfigItemConflictsRespTemplateConfig` |  | | 模板文件 |  |



### <span id="pbcs-compare-config-resp"></span> pbcsCompareConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| newConfigContent | [PbcsCompareConfigRespConfigContent](#pbcs-compare-config-resp-config-content)| `PbcsCompareConfigRespConfigContent` |  | | 新配置内容 |  |
| oldConfigContent | [PbcsCompareConfigRespConfigContent](#pbcs-compare-config-resp-config-content)| `PbcsCompareConfigRespConfigContent` |  | | 旧配置内容 |  |



### <span id="pbcs-compare-config-resp-config-content"></span> pbcsCompareConfigRespConfigContent


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` |  | | 配置内容 |  |
| createTime | date-time (formatted string)| `strfmt.DateTime` |  | | 创建时间 |  |



### <span id="pbcs-compare-kv-conflicts-resp"></span> pbcsCompareKvConflictsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exist | \[\][PbcsCompareKvConflictsRespKv](#pbcs-compare-kv-conflicts-resp-kv)| `[]*PbcsCompareKvConflictsRespKv` |  | | 已存在的键值配置项 |  |
| nonExist | \[\][PbcsCompareKvConflictsRespKv](#pbcs-compare-kv-conflicts-resp-kv)| `[]*PbcsCompareKvConflictsRespKv` |  | | 不已存在的键值配置项 |  |



### <span id="pbcs-compare-kv-conflicts-resp-kv"></span> pbcsCompareKvConflictsRespKv


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| key | string| `string` |  | | 配置项名 |  |
| kvType | string| `string` |  | | 键值类型：(any、string、number、text、json、yaml、xml、secret) |  |
| memo | string| `string` |  | | 描述 |  |
| secretHidden | boolean| `bool` |  | | 是否隐藏值：是=true，否=false |  |
| secretType | string| `string` |  | | 密钥类型：(password、、certificate、secret_key、token、custom) |  |
| value | string| `string` |  | | 配置项值 |  |



### <span id="pbcs-config-bind-process-instance-body"></span> pbcsConfigBindProcessInstanceBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | []int64 (formatted integer)| `[]int64` |  | | 配置模版关联的CC进程实例ID列表 |  |
| ccTemplateProcessIds | []int64 (formatted integer)| `[]int64` |  | | 配置模版关联的CC模板进程ID列表 |  |



### <span id="pbcs-config-config-generate-status-body"></span> pbcsConfigConfigGenerateStatusBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 任务批次ID |  |



### <span id="pbcs-config-generate-status-resp"></span> pbcsConfigGenerateStatusResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configGenerateStatuses | \[\][PbcsConfigGenerateStatusRespConfigGenerateStatus](#pbcs-config-generate-status-resp-config-generate-status)| `[]*PbcsConfigGenerateStatusRespConfigGenerateStatus` |  | | 配置生成任务状态列表 |  |



### <span id="pbcs-config-generate-status-resp-config-generate-status"></span> pbcsConfigGenerateStatusRespConfigGenerateStatus


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configInstanceKey | string| `string` |  | | 配置实例标识 |  |
| generationTime | date-time (formatted string)| `strfmt.DateTime` |  | | 生成时间 |  |
| status | string| `string` |  | | 配置生成任务状态状态 |  |
| taskId | string| `string` |  | | 任务ID |  |



### <span id="pbcs-config-template-variable-resp"></span> pbcsConfigTemplateVariableResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configTemplateVariables | \[\][PbctConfigTemplateVariable](#pbct-config-template-variable)| `[]*PbctConfigTemplateVariable` |  | |  |  |



### <span id="pbcs-create-app-resp"></span> pbcsCreateAppResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 服务ID |  |



### <span id="pbcs-create-app-template-binding-resp"></span> pbcsCreateAppTemplateBindingResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-create-client-query-resp"></span> pbcsCreateClientQueryResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 客户端查询条件ID |  |



### <span id="pbcs-create-config-item-resp"></span> pbcsCreateConfigItemResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 文件配置项ID |  |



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



### <span id="pbcs-create-default-tmpl-space-req"></span> pbcsCreateDefaultTmplSpaceReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbcs-create-default-tmpl-space-resp"></span> pbcsCreateDefaultTmplSpaceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-create-environment-resp"></span> pbcsCreateEnvironmentResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 环境ID |  |



### <span id="pbcs-create-group-resp"></span> pbcsCreateGroupResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 分组ID |  |



### <span id="pbcs-create-hook-resp"></span> pbcsCreateHookResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 脚本ID |  |



### <span id="pbcs-create-hook-revision-resp"></span> pbcsCreateHookRevisionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |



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



### <span id="pbcs-create-template-resp"></span> pbcsCreateTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |



### <span id="pbcs-create-template-revision-resp"></span> pbcsCreateTemplateRevisionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |



### <span id="pbcs-create-template-set-resp"></span> pbcsCreateTemplateSetResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |



### <span id="pbcs-create-template-space-resp"></span> pbcsCreateTemplateSpaceResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbcs-create-template-variable-resp"></span> pbcsCreateTemplateVariableResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板变量ID |  |



### <span id="pbcs-credential-scope-preview-resp"></span> pbcsCredentialScopePreviewResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcsCredentialScopePreviewRespDetail](#pbcs-credential-scope-preview-resp-detail)| `[]*PbcsCredentialScopePreviewRespDetail` |  | |  |  |



### <span id="pbcs-credential-scope-preview-resp-detail"></span> pbcsCredentialScopePreviewRespDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |



### <span id="pbcs-delete-app-bound-tmpl-sets-resp"></span> pbcsDeleteAppBoundTmplSetsResp


  

[interface{}](#interface)

### <span id="pbcs-delete-app-resp"></span> pbcsDeleteAppResp


  

[interface{}](#interface)

### <span id="pbcs-delete-app-template-binding-resp"></span> pbcsDeleteAppTemplateBindingResp


  

[interface{}](#interface)

### <span id="pbcs-delete-client-query-resp"></span> pbcsDeleteClientQueryResp


  

[interface{}](#interface)

### <span id="pbcs-delete-config-item-resp"></span> pbcsDeleteConfigItemResp


  

[interface{}](#interface)

### <span id="pbcs-delete-config-template-resp"></span> pbcsDeleteConfigTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-delete-credentials-resp"></span> pbcsDeleteCredentialsResp


  

[interface{}](#interface)

### <span id="pbcs-delete-environment-resp"></span> pbcsDeleteEnvironmentResp


  

[interface{}](#interface)

### <span id="pbcs-delete-group-resp"></span> pbcsDeleteGroupResp


  

[interface{}](#interface)

### <span id="pbcs-delete-hook-resp"></span> pbcsDeleteHookResp


  

[interface{}](#interface)

### <span id="pbcs-delete-hook-revision-resp"></span> pbcsDeleteHookRevisionResp


  

[interface{}](#interface)

### <span id="pbcs-delete-kv-resp"></span> pbcsDeleteKvResp


  

[interface{}](#interface)

### <span id="pbcs-delete-project-resp"></span> pbcsDeleteProjectResp


  

[interface{}](#interface)

### <span id="pbcs-delete-release-resp"></span> pbcsDeleteReleaseResp


  

[interface{}](#interface)

### <span id="pbcs-delete-template-resp"></span> pbcsDeleteTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-delete-template-set-resp"></span> pbcsDeleteTemplateSetResp


  

[interface{}](#interface)

### <span id="pbcs-delete-template-space-resp"></span> pbcsDeleteTemplateSpaceResp


  

[interface{}](#interface)

### <span id="pbcs-delete-template-variable-resp"></span> pbcsDeleteTemplateVariableResp


  

[interface{}](#interface)

### <span id="pbcs-deprecate-release-resp"></span> pbcsDeprecateReleaseResp


  

[interface{}](#interface)

### <span id="pbcs-extract-app-tmpl-variables-resp"></span> pbcsExtractAppTmplVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | []string| `[]string` |  | |  |  |



### <span id="pbcs-find-near-expiry-cert-kvs-resp"></span> pbcsFindNearExpiryCertKvsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted string)| `string` |  | | 总数 |  |
| details | \[\][PbkvKv](#pbkv-kv)| `[]*PbkvKv` |  | |  |  |



### <span id="pbcs-generate-config-resp"></span> pbcsGenerateConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 批任务ID |  |



### <span id="pbcs-get-all-bizs-of-tmpl-spaces-resp"></span> pbcsGetAllBizsOfTmplSpacesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizIds | []int64 (formatted integer)| `[]int64` |  | |  |  |



### <span id="pbcs-get-app-tmpl-variable-refs-resp"></span> pbcsGetAppTmplVariableRefsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatvAppTemplateVariableReference](#pbatv-app-template-variable-reference)| `[]*PbatvAppTemplateVariableReference` |  | |  |  |



### <span id="pbcs-get-config-diff-resp"></span> pbcsGetConfigDiffResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configFileName | string| `string` |  | | 配置文件名称 |  |
| configFilePath | string| `string` |  | | 配置文件路径 |  |
| configTemplateName | string| `string` |  | | 配置模板名称 |  |
| currentOnline | [PbcinConfigVersion](#pbcin-config-version)| `PbcinConfigVersion` |  | |  |  |
| lastDispatched | [PbcinConfigVersion](#pbcin-config-version)| `PbcinConfigVersion` |  | |  |  |



### <span id="pbcs-get-config-item-resp"></span> pbcsGetConfigItemResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configItem | [PbciConfigItem](#pbci-config-item)| `PbciConfigItem` |  | |  |  |
| content | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |



### <span id="pbcs-get-config-render-result-resp"></span> pbcsGetConfigRenderResultResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configFileGroup | string| `string` |  | | 配置文件所属组 |  |
| configFileName | string| `string` |  | | 配置文件名称 |  |
| configFileOwner | string| `string` |  | | 配置文件所有者 |  |
| configFilePath | string| `string` |  | | 配置文件路径 |  |
| configFilePermission | string| `string` |  | | 配置文件权限 |  |
| configInstanceKey | string| `string` |  | | 配置实例标识 |  |
| configTemplateId | int64 (formatted integer)| `int64` |  | | 配置模版ID |  |
| configTemplateName | string| `string` |  | | 配置模版名称 |  |
| content | string| `string` |  | | 配置渲染内容 |  |



### <span id="pbcs-get-config-template-resp"></span> pbcsGetConfigTemplateResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bindTemplate | [PbctBindTemplate](#pbct-bind-template)| `PbctBindTemplate` |  | |  |  |



### <span id="pbcs-get-config-view-resp"></span> pbcsGetConfigViewResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configFileGroup | string| `string` |  | | 用户组权限名 |  |
| configFileName | string| `string` |  | | 配置文件名称 |  |
| configFileOwner | string| `string` |  | | 用户权限名 |  |
| configFilePath | string| `string` |  | | 配置文件路径 |  |
| configFilePermission | string| `string` |  | | 文件权限 |  |
| configTemplateName | string| `string` |  | | 配置模板名称 |  |
| lastDispatched | [PbcinConfigVersion](#pbcin-config-version)| `PbcinConfigVersion` |  | |  |  |
| previewConfig | [PbcinConfigVersion](#pbcin-config-version)| `PbcinConfigVersion` |  | |  |  |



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



### <span id="pbcs-get-last-publish-resp"></span> pbcsGetLastPublishResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| finalApprovalTime | string| `string` |  | |  |  |
| isPublishing | boolean| `bool` |  | |  |  |
| publishRecord | \[\][PbreleasePublishRecord](#pbrelease-publish-record)| `[]*PbreleasePublishRecord` |  | |  |  |
| releaseId | int64 (formatted integer)| `int64` |  | |  |  |
| versionName | string| `string` |  | |  |  |



### <span id="pbcs-get-last-select-resp"></span> pbcsGetLastSelectResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| isApprove | boolean| `bool` |  | |  |  |
| publishType | string| `string` |  | |  |  |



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



### <span id="pbcs-get-released-app-bound-tmpl-revision-resp"></span> pbcsGetReleasedAppBoundTmplRevisionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| detail | [PbatbReleasedAppBoundTmplRevision](#pbatb-released-app-bound-tmpl-revision)| `PbatbReleasedAppBoundTmplRevision` |  | |  |  |



### <span id="pbcs-get-released-app-tmpl-variable-refs-resp"></span> pbcsGetReleasedAppTmplVariableRefsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatvAppTemplateVariableReference](#pbatv-app-template-variable-reference)| `[]*PbatvAppTemplateVariableReference` |  | |  |  |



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



### <span id="pbcs-get-template-and-non-template-c-i-count-resp"></span> pbcsGetTemplateAndNonTemplateCICountResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configItemCount | uint64 (formatted string)| `string` |  | | 文件配置项数量 |  |
| templateConfigItemCount | uint64 (formatted string)| `string` |  | | 模板文件数量 |  |



### <span id="pbcs-get-template-revision-resp"></span> pbcsGetTemplateRevisionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| detail | [PbcsGetTemplateRevisionRespTemplateRevision](#pbcs-get-template-revision-resp-template-revision)| `PbcsGetTemplateRevisionRespTemplateRevision` |  | |  |  |



### <span id="pbcs-get-template-revision-resp-template-revision"></span> pbcsGetTemplateRevisionRespTemplateRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byteSize | uint64 (formatted string)| `string` |  | | 文件大小 |  |
| charset | string| `string` |  | | 文件编码 |  |
| createAt | string| `string` |  | | 创建时间 |  |
| creator | string| `string` |  | | 创建者 |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| isLatest | boolean| `bool` |  | | 是否最新版本：是=true，否=false |  |
| md5 | string| `string` |  | | 文件MD5 |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |
| privilege | string| `string` |  | | 文件权限 | `644` |
| signature | string| `string` |  | | 文件sha256 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| templateRevisionName | string| `string` |  | | 模板文件版本号 |  |
| user | string| `string` |  | | 用户名 |  |
| userGroup | string| `string` |  | | 用户组 |  |



### <span id="pbcs-import-from-template-set-to-app-resp"></span> pbcsImportFromTemplateSetToAppResp


  

[interface{}](#interface)

### <span id="pbcs-import-kvs-resp"></span> pbcsImportKvsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | | 键值配置项ID |  |



### <span id="pbcs-import-other-format-template-variables-resp"></span> pbcsImportOtherFormatTemplateVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |
| variableCount | int64 (formatted integer)| `int64` |  | | 总数 |  |



### <span id="pbcs-import-template-variables-resp"></span> pbcsImportTemplateVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ids | []int64 (formatted integer)| `[]int64` |  | |  |  |
| variableCount | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbcs-list-all-groups-resp"></span> pbcsListAllGroupsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][ListAllGroupsRespListAllGroupsData](#list-all-groups-resp-list-all-groups-data)| `[]*ListAllGroupsRespListAllGroupsData` |  | |  |  |



### <span id="pbcs-list-all-released-config-items-resp"></span> pbcsListAllReleasedConfigItemsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsListAllReleasedConfigItemsRespItem](#pbcs-list-all-released-config-items-resp-item)| `[]*PbcsListAllReleasedConfigItemsRespItem` |  | |  |  |



### <span id="pbcs-list-all-released-config-items-resp-item"></span> pbcsListAllReleasedConfigItemsRespItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| name | string| `string` |  | | 配置项名称 |  |
| sign | string| `string` |  | | 文件sha256 |  |



### <span id="pbcs-list-app-bound-tmpl-revisions-resp"></span> pbcsListAppBoundTmplRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbatbAppBoundTmplRevisionGroupBySet](#pbatb-app-bound-tmpl-revision-group-by-set)| `[]*PbatbAppBoundTmplRevisionGroupBySet` |  | |  |  |



### <span id="pbcs-list-app-groups-resp"></span> pbcsListAppGroupsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][ListAppGroupsRespListAppGroupsData](#list-app-groups-resp-list-app-groups-data)| `[]*ListAppGroupsRespListAppGroupsData` |  | |  |  |



### <span id="pbcs-list-app-template-bindings-resp"></span> pbcsListAppTemplateBindingsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbatbAppTemplateBinding](#pbatb-app-template-binding)| `[]*PbatbAppTemplateBinding` |  | |  |  |



### <span id="pbcs-list-app-template-sets-resp"></span> pbcsListAppTemplateSetsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtsetTemplateSet](#pbtset-template-set)| `[]*PbtsetTemplateSet` |  | |  |  |



### <span id="pbcs-list-app-tmpl-variables-resp"></span> pbcsListAppTmplVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



### <span id="pbcs-list-apps-resp"></span> pbcsListAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbappApp](#pbapp-app)| `[]*PbappApp` |  | |  |  |
| fileAppsCount | int64 (formatted integer)| `int64` |  | | 文件型服务总数 |  |
| kvAppsCount | int64 (formatted integer)| `int64` |  | | 键值型服务总数 |  |



### <span id="pbcs-list-audits-resp"></span> pbcsListAuditsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | |  |  |
| details | \[\][PbauditListAuditsAppStrategy](#pbaudit-list-audits-app-strategy)| `[]*PbauditListAuditsAppStrategy` |  | |  |  |



### <span id="pbcs-list-client-events-req-order"></span> pbcsListClientEventsReqOrder


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| asc | string| `string` |  | | 按正序 | `id,name,...` |
| desc | string| `string` |  | | 按倒序 | `id,name,...` |



### <span id="pbcs-list-client-events-resp"></span> pbcsListClientEventsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbceClientEvent](#pbce-client-event)| `[]*PbceClientEvent` |  | |  |  |



### <span id="pbcs-list-client-querys-resp"></span> pbcsListClientQuerysResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcqClientQuery](#pbcq-client-query)| `[]*PbcqClientQuery` |  | |  |  |



### <span id="pbcs-list-clients-req-order"></span> pbcsListClientsReqOrder


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| asc | string| `string` |  | | 按正序 | `id,name,...` |
| desc | string| `string` |  | | 按倒序 | `id,name,...` |



### <span id="pbcs-list-clients-resp"></span> pbcsListClientsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcsListClientsRespItem](#pbcs-list-clients-resp-item)| `[]*PbcsListClientsRespItem` |  | |  |  |
| exclusionCount | int64 (formatted integer)| `int64` |  | | 排除离线的数量 |  |



### <span id="pbcs-list-clients-resp-item"></span> pbcsListClientsRespItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| client | [PbclientClient](#pbclient-client)| `PbclientClient` |  | |  |  |
| cpuMaxUsageStr | string| `string` |  | | 最大cpu使用率 |  |
| cpuUsageStr | string| `string` |  | | 当前cpu使用率 |  |
| memoryMaxUsageStr | string| `string` |  | | 最大内存使用率 |  |
| memoryUsageStr | string| `string` |  | | 当前内存使用率 |  |



### <span id="pbcs-list-config-instances-resp"></span> pbcsListConfigInstancesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| configInstances | \[\][PbcinConfigInstance](#pbcin-config-instance)| `[]*PbcinConfigInstance` |  | | 配置实例列表 |  |
| count | int64 (formatted integer)| `int64` |  | | 配置实例总数 |  |
| filterOptions | [PbcinConfigInstanceFilterOptions](#pbcin-config-instance-filter-options)| `PbcinConfigInstanceFilterOptions` |  | | 配置实例过滤选项 |  |



### <span id="pbcs-list-config-item-by-tuple-req-item"></span> pbcsListConfigItemByTupleReqItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| name | string| `string` |  | |  |  |
| path | string| `string` |  | |  |  |



### <span id="pbcs-list-config-item-by-tuple-resp"></span> pbcsListConfigItemByTupleResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbciConfigItem](#pbci-config-item)| `[]*PbciConfigItem` |  | |  |  |



### <span id="pbcs-list-config-item-count-resp"></span> pbcsListConfigItemCountResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbciListConfigItemCounts](#pbci-list-config-item-counts)| `[]*PbciListConfigItemCounts` |  | |  |  |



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



### <span id="pbcs-list-group-released-apps-resp"></span> pbcsListGroupReleasedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][ListGroupReleasedAppsRespListGroupReleasedAppsData](#list-group-released-apps-resp-list-group-released-apps-data)| `[]*ListGroupReleasedAppsRespListGroupReleasedAppsData` |  | |  |  |



### <span id="pbcs-list-group-selector-resp"></span> pbcsListGroupSelectorResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| values | []string| `[]string` |  | |  |  |



### <span id="pbcs-list-hook-references-resp"></span> pbcsListHookReferencesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcsListHookReferencesRespDetail](#pbcs-list-hook-references-resp-detail)| `[]*PbcsListHookReferencesRespDetail` |  | |  |  |



### <span id="pbcs-list-hook-references-resp-detail"></span> pbcsListHookReferencesRespDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名称 |  |
| deprecated | boolean| `bool` |  | |  |  |
| envDisplay | string| `string` |  | | 环境名称+环境类型 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| hookRevisionId | int64 (formatted integer)| `int64` |  | | 脚本版本ID |  |
| hookRevisionName | string| `string` |  | | 脚本版本名 |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |
| type | string| `string` |  | | 前/后置脚本：(pre_hook、post_hook) |  |



### <span id="pbcs-list-hook-revision-references-resp"></span> pbcsListHookRevisionReferencesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbcsListHookRevisionReferencesRespDetail](#pbcs-list-hook-revision-references-resp-detail)| `[]*PbcsListHookRevisionReferencesRespDetail` |  | |  |  |



### <span id="pbcs-list-hook-revision-references-resp-detail"></span> pbcsListHookRevisionReferencesRespDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | |  |  |
| appName | string| `string` |  | | 服务名称 |  |
| deprecated | boolean| `bool` |  | |  |  |
| envDisplay | string| `string` |  | | 环境名称+环境类型 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |
| revisionId | int64 (formatted integer)| `int64` |  | | 脚本版本ID |  |
| revisionName | string| `string` |  | |  |  |
| type | string| `string` |  | | 前/后置脚本：(pre_hook、post_hook) |  |



### <span id="pbcs-list-hook-revisions-resp"></span> pbcsListHookRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][ListHookRevisionsRespListHookRevisionsData](#list-hook-revisions-resp-list-hook-revisions-data)| `[]*ListHookRevisionsRespListHookRevisionsData` |  | |  |  |



### <span id="pbcs-list-hook-tags-resp"></span> pbcsListHookTagsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbhookCountHookTags](#pbhook-count-hook-tags)| `[]*PbhookCountHookTags` |  | |  |  |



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



### <span id="pbcs-list-latest-tmpl-bound-unnamed-apps-resp"></span> pbcsListLatestTmplBoundUnnamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrLatestTemplateBoundUnnamedAppDetail](#pbtbr-latest-template-bound-unnamed-app-detail)| `[]*PbtbrLatestTemplateBoundUnnamedAppDetail` |  | |  |  |



### <span id="pbcs-list-multi-tmpl-bound-tmpl-sets-resp"></span> pbcsListMultiTmplBoundTmplSetsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrMultiTemplateBoundTemplateSetDetail](#pbtbr-multi-template-bound-template-set-detail)| `[]*PbtbrMultiTemplateBoundTemplateSetDetail` |  | |  |  |



### <span id="pbcs-list-multi-tmpl-set-bound-unnamed-apps-resp"></span> pbcsListMultiTmplSetBoundUnnamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrMultiTemplateSetBoundUnnamedAppDetail](#pbtbr-multi-template-set-bound-unnamed-app-detail)| `[]*PbtbrMultiTemplateSetBoundUnnamedAppDetail` |  | |  |  |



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



### <span id="pbcs-list-released-app-tmpl-variables-resp"></span> pbcsListReleasedAppTmplVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `[]*PbtvTemplateVariableSpec` |  | |  |  |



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



### <span id="pbcs-list-task-batch-resp"></span> pbcsListTaskBatchResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| filterOptions | [PbtbFilterOptions](#pbtb-filter-options)| `PbtbFilterOptions` |  | | 查询过滤选项 |  |
| list | \[\][PbtbTaskBatch](#pbtb-task-batch)| `[]*PbtbTaskBatch` |  | | 任务批次列表 |  |



### <span id="pbcs-list-template-by-tuple-req-item"></span> pbcsListTemplateByTupleReqItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| name | string| `string` |  | | 模板文件名 |  |
| path | string| `string` |  | | 模板文件路径 |  |



### <span id="pbcs-list-template-by-tuple-resp"></span> pbcsListTemplateByTupleResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| items | \[\][PbcsListTemplateByTupleRespItem](#pbcs-list-template-by-tuple-resp-item)| `[]*PbcsListTemplateByTupleRespItem` |  | |  |  |



### <span id="pbcs-list-template-by-tuple-resp-item"></span> pbcsListTemplateByTupleRespItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| template | [PbtemplateTemplate](#pbtemplate-template)| `PbtemplateTemplate` |  | |  |  |
| templateRevision | [PbtrTemplateRevision](#pbtr-template-revision)| `PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-template-revisions-by-i-ds-resp"></span> pbcsListTemplateRevisionsByIDsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtrTemplateRevision](#pbtr-template-revision)| `[]*PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-template-revisions-resp"></span> pbcsListTemplateRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtrTemplateRevision](#pbtr-template-revision)| `[]*PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-template-sets-and-revisions-resp"></span> pbcsListTemplateSetsAndRevisionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbcsListTemplateSetsAndRevisionsRespDetail](#pbcs-list-template-sets-and-revisions-resp-detail)| `[]*PbcsListTemplateSetsAndRevisionsRespDetail` |  | |  |  |



### <span id="pbcs-list-template-sets-and-revisions-resp-detail"></span> pbcsListTemplateSetsAndRevisionsRespDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| template | [PbtemplateTemplate](#pbtemplate-template)| `PbtemplateTemplate` |  | |  |  |
| templateRevision | \[\][PbtrTemplateRevision](#pbtr-template-revision)| `[]*PbtrTemplateRevision` |  | |  |  |



### <span id="pbcs-list-template-sets-by-i-ds-resp"></span> pbcsListTemplateSetsByIDsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtsetTemplateSet](#pbtset-template-set)| `[]*PbtsetTemplateSet` |  | |  |  |



### <span id="pbcs-list-template-sets-resp"></span> pbcsListTemplateSetsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtsetTemplateSet](#pbtset-template-set)| `[]*PbtsetTemplateSet` |  | |  |  |



### <span id="pbcs-list-template-spaces-resp"></span> pbcsListTemplateSpacesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtsTemplateSpace](#pbts-template-space)| `[]*PbtsTemplateSpace` |  | |  |  |



### <span id="pbcs-list-template-variables-resp"></span> pbcsListTemplateVariablesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtvTemplateVariable](#pbtv-template-variable)| `[]*PbtvTemplateVariable` |  | |  |  |



### <span id="pbcs-list-templates-by-i-ds-resp"></span> pbcsListTemplatesByIDsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtemplateTemplate](#pbtemplate-template)| `[]*PbtemplateTemplate` |  | |  |  |



### <span id="pbcs-list-templates-not-bound-resp"></span> pbcsListTemplatesNotBoundResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtemplateTemplate](#pbtemplate-template)| `[]*PbtemplateTemplate` |  | |  |  |



### <span id="pbcs-list-templates-resp"></span> pbcsListTemplatesResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtemplateTemplate](#pbtemplate-template)| `[]*PbtemplateTemplate` |  | |  |  |



### <span id="pbcs-list-tmpl-bound-counts-resp"></span> pbcsListTmplBoundCountsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtbrTemplateBoundCounts](#pbtbr-template-bound-counts)| `[]*PbtbrTemplateBoundCounts` |  | |  |  |



### <span id="pbcs-list-tmpl-bound-named-apps-resp"></span> pbcsListTmplBoundNamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateBoundNamedAppDetail](#pbtbr-template-bound-named-app-detail)| `[]*PbtbrTemplateBoundNamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-bound-tmpl-sets-resp"></span> pbcsListTmplBoundTmplSetsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateBoundTemplateSetDetail](#pbtbr-template-bound-template-set-detail)| `[]*PbtbrTemplateBoundTemplateSetDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-bound-unnamed-apps-resp"></span> pbcsListTmplBoundUnnamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateBoundUnnamedAppDetail](#pbtbr-template-bound-unnamed-app-detail)| `[]*PbtbrTemplateBoundUnnamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-revision-bound-counts-resp"></span> pbcsListTmplRevisionBoundCountsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtbrTemplateRevisionBoundCounts](#pbtbr-template-revision-bound-counts)| `[]*PbtbrTemplateRevisionBoundCounts` |  | |  |  |



### <span id="pbcs-list-tmpl-revision-bound-named-apps-resp"></span> pbcsListTmplRevisionBoundNamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateRevisionBoundNamedAppDetail](#pbtbr-template-revision-bound-named-app-detail)| `[]*PbtbrTemplateRevisionBoundNamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-revision-bound-unnamed-apps-resp"></span> pbcsListTmplRevisionBoundUnnamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateRevisionBoundUnnamedAppDetail](#pbtbr-template-revision-bound-unnamed-app-detail)| `[]*PbtbrTemplateRevisionBoundUnnamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-revision-names-by-tmpl-i-ds-resp"></span> pbcsListTmplRevisionNamesByTmplIDsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtrTemplateRevisionNamesDetail](#pbtr-template-revision-names-detail)| `[]*PbtrTemplateRevisionNamesDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-set-bound-counts-resp"></span> pbcsListTmplSetBoundCountsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtbrTemplateSetBoundCounts](#pbtbr-template-set-bound-counts)| `[]*PbtbrTemplateSetBoundCounts` |  | |  |  |



### <span id="pbcs-list-tmpl-set-bound-named-apps-resp"></span> pbcsListTmplSetBoundNamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateSetBoundNamedAppDetail](#pbtbr-template-set-bound-named-app-detail)| `[]*PbtbrTemplateSetBoundNamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-set-bound-unnamed-apps-resp"></span> pbcsListTmplSetBoundUnnamedAppsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtbrTemplateSetBoundUnnamedAppDetail](#pbtbr-template-set-bound-unnamed-app-detail)| `[]*PbtbrTemplateSetBoundUnnamedAppDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-sets-of-biz-resp"></span> pbcsListTmplSetsOfBizResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtsetTemplateSetOfBizDetail](#pbtset-template-set-of-biz-detail)| `[]*PbtsetTemplateSetOfBizDetail` |  | |  |  |



### <span id="pbcs-list-tmpl-spaces-by-i-ds-resp"></span> pbcsListTmplSpacesByIDsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| details | \[\][PbtsTemplateSpace](#pbts-template-space)| `[]*PbtsTemplateSpace` |  | |  |  |



### <span id="pbcs-list-tmpls-of-tmpl-set-resp"></span> pbcsListTmplsOfTmplSetResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| details | \[\][PbtemplateTemplate](#pbtemplate-template)| `[]*PbtemplateTemplate` |  | |  |  |



### <span id="pbcs-operate-generate-config-resp"></span> pbcsOperateGenerateConfigResp


  

[interface{}](#interface)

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



### <span id="pbcs-preview-config-resp"></span> pbcsPreviewConfigResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` |  | | 配置渲染内容 |  |



### <span id="pbcs-process-filter-options-resp"></span> pbcsProcessFilterOptionsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| ccProcessIds | \[\][PbprocProcessFilterOption](#pbproc-process-filter-option)| `[]*PbprocProcessFilterOption` |  | |  |  |
| modules | \[\][PbprocProcessFilterOption](#pbproc-process-filter-option)| `[]*PbprocProcessFilterOption` |  | |  |  |
| processAliases | \[\][PbprocProcessFilterOption](#pbproc-process-filter-option)| `[]*PbprocProcessFilterOption` |  | |  |  |
| serviceInstances | \[\][PbprocProcessFilterOption](#pbproc-process-filter-option)| `[]*PbprocProcessFilterOption` |  | |  |  |
| sets | \[\][PbprocProcessFilterOption](#pbproc-process-filter-option)| `[]*PbprocProcessFilterOption` |  | |  |  |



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



### <span id="pbcs-publish-hook-revision-resp"></span> pbcsPublishHookRevisionResp


  

[interface{}](#interface)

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



### <span id="pbcs-remove-app-bound-tmpl-set-resp"></span> pbcsRemoveAppBoundTmplSetResp


  

[interface{}](#interface)

### <span id="pbcs-retry-clients-resp"></span> pbcsRetryClientsResp


  

[interface{}](#interface)

### <span id="pbcs-retry-tasks-resp"></span> pbcsRetryTasksResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| retryCount | int64 (formatted integer)| `int64` |  | | 重试的任务数量 |  |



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



### <span id="pbcs-sort-rule"></span> pbcsSortRule


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| field | string| `string` |  | | 排序字段: id, start_at, end_at |  |
| order | string| `string` |  | | 排序方向: ASC, DESC |  |



### <span id="pbcs-sync-cmdb-gse-status-resp"></span> pbcsSyncCmdbGseStatusResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| taskId | string| `string` |  | |  |  |



### <span id="pbcs-task-failure-search"></span> pbcsTaskFailureSearch


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizIds | []string| `[]string` |  | | 业务ID多选 |  |
| bizNames | []string| `[]string` |  | | 业务名称多选 |  |
| creators | []string| `[]string` |  | | 创建人（操作人）多选，需包含在基础 creators 范围内 |  |
| endTime | string| `string` |  | | 结束时间，作为任务结束时间的上界（<=），需在 time_range 内且不早于 start_time |  |
| errorCodes | []string| `[]string` |  | | 错误码多选，-- 表示无错误码 |  |
| failureMessage | string| `string` |  | | 失败信息模糊搜索 |  |
| startTime | string| `string` |  | | 开始时间，作为任务开始时间的下界（>=），需在 time_range 内 |  |
| statuses | []string| `[]string` |  | | 执行状态多选 |  |
| taskIds | []string| `[]string` |  | | 任务ID多选 |  |



### <span id="pbcs-task-failure-tasks-req"></span> pbcsTaskFailureTasksReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| creators | []string| `[]string` |  | | 人员多选，必填；为空时返回空结果 |  |
| limit | int64 (formatted integer)| `int64` |  | | 限制数量 |  |
| search | [PbcsTaskFailureSearch](#pbcs-task-failure-search)| `PbcsTaskFailureSearch` |  | | 扩展筛选条件 |  |
| start | int64 (formatted integer)| `int64` |  | | 起始位置 |  |
| timeRangeEnd | string| `string` |  | | 时间范围终点 |  |
| timeRangeStart | string| `string` |  | | 时间范围起点 |  |



### <span id="pbcs-task-failure-tasks-resp"></span> pbcsTaskFailureTasksResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 总数 |  |
| filterOptions | [PbtbTaskFailureFilterOptions](#pbtb-task-failure-filter-options)| `PbtbTaskFailureFilterOptions` |  | | 动态筛选选项 |  |
| list | \[\][PbtbFailureTaskItem](#pbtb-failure-task-item)| `[]*PbtbFailureTaskItem` |  | | 失败明细列表 |  |



### <span id="pbcs-task-statistics-req"></span> pbcsTaskStatisticsReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| creators | []string| `[]string` |  | | 人员多选，必填；为空时返回空结果 |  |
| timeRangeEnd | string| `string` |  | | 时间范围终点 |  |
| timeRangeStart | string| `string` |  | | 时间范围起点 |  |



### <span id="pbcs-task-statistics-resp"></span> pbcsTaskStatisticsResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| businesses | \[\][PbtbChartItem](#pbtb-chart-item)| `[]*PbtbChartItem` |  | | 业务失败分布 |  |
| creators | \[\][PbtbChartItem](#pbtb-chart-item)| `[]*PbtbChartItem` |  | | 人员失败分布 |  |
| errorCodes | \[\][PbtbChartItem](#pbtb-chart-item)| `[]*PbtbChartItem` |  | | 错误码分布 |  |
| overview | [PbtbTaskStatisticsOverview](#pbtb-task-statistics-overview)| `PbtbTaskStatisticsOverview` |  | | 概览卡片 |  |



### <span id="pbcs-un-delete-config-item-resp"></span> pbcsUnDeleteConfigItemResp


  

[interface{}](#interface)

### <span id="pbcs-un-delete-kv-resp"></span> pbcsUnDeleteKvResp


  

[interface{}](#interface)

### <span id="pbcs-un-deprecate-release-resp"></span> pbcsUnDeprecateReleaseResp


  

[interface{}](#interface)

### <span id="pbcs-undo-config-item-resp"></span> pbcsUndoConfigItemResp


  

[interface{}](#interface)

### <span id="pbcs-undo-kv-resp"></span> pbcsUndoKvResp


  

[interface{}](#interface)

### <span id="pbcs-update-app-bound-tmpl-revisions-resp"></span> pbcsUpdateAppBoundTmplRevisionsResp


  

[interface{}](#interface)

### <span id="pbcs-update-app-template-binding-resp"></span> pbcsUpdateAppTemplateBindingResp


  

[interface{}](#interface)

### <span id="pbcs-update-app-tmpl-variables-resp"></span> pbcsUpdateAppTmplVariablesResp


  

[interface{}](#interface)

### <span id="pbcs-update-client-query-resp"></span> pbcsUpdateClientQueryResp


  

[interface{}](#interface)

### <span id="pbcs-update-config-hook-resp"></span> pbcsUpdateConfigHookResp


  

[interface{}](#interface)

### <span id="pbcs-update-config-item-resp"></span> pbcsUpdateConfigItemResp


  

[interface{}](#interface)

### <span id="pbcs-update-config-template-resp"></span> pbcsUpdateConfigTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-update-credential-scope-resp"></span> pbcsUpdateCredentialScopeResp


  

[interface{}](#interface)

### <span id="pbcs-update-credentials-resp"></span> pbcsUpdateCredentialsResp


  

[interface{}](#interface)

### <span id="pbcs-update-environment-resp"></span> pbcsUpdateEnvironmentResp


  

[interface{}](#interface)

### <span id="pbcs-update-group-resp"></span> pbcsUpdateGroupResp


  

[interface{}](#interface)

### <span id="pbcs-update-hook-resp"></span> pbcsUpdateHookResp


  

[interface{}](#interface)

### <span id="pbcs-update-hook-revision-resp"></span> pbcsUpdateHookRevisionResp


  

[interface{}](#interface)

### <span id="pbcs-update-kv-resp"></span> pbcsUpdateKvResp


  

[interface{}](#interface)

### <span id="pbcs-update-project-resp"></span> pbcsUpdateProjectResp


  

[interface{}](#interface)

### <span id="pbcs-update-template-resp"></span> pbcsUpdateTemplateResp


  

[interface{}](#interface)

### <span id="pbcs-update-template-revision-resp"></span> pbcsUpdateTemplateRevisionResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |



### <span id="pbcs-update-template-set-resp"></span> pbcsUpdateTemplateSetResp


  

[interface{}](#interface)

### <span id="pbcs-update-template-space-resp"></span> pbcsUpdateTemplateSpaceResp


  

[interface{}](#interface)

### <span id="pbcs-update-template-variable-resp"></span> pbcsUpdateTemplateVariableResp


  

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
| hasDraft | boolean| `bool` |  | | 该配置模板当前是否存在草稿版本（模板级），展示版本为最新正式版本，草稿版本不参与配置下发。与 TemplateRevisionSpec.is_draft（版本级，表示该条版本是否为草稿）含义不同 |  |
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
| hasDraft | boolean| `bool` |  | | 该配置模板当前是否存在草稿版本（模板级），草稿版本不参与配置下发。与 TemplateRevisionSpec.is_draft（版本级，表示该条版本是否为草稿）含义不同 |  |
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



### <span id="pbhook-count-hook-tags"></span> pbhookCountHookTags


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| counts | int64 (formatted integer)| `int64` |  | | 总数 |  |
| tag | string| `string` |  | | 脚本标签 |  |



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



### <span id="pbhr-hook-revision"></span> pbhrHookRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbhrHookRevisionAttachment](#pbhr-hook-revision-attachment)| `PbhrHookRevisionAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 脚本版本ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbhrHookRevisionSpec](#pbhr-hook-revision-spec)| `PbhrHookRevisionSpec` |  | |  |  |



### <span id="pbhr-hook-revision-attachment"></span> pbhrHookRevisionAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| hookId | int64 (formatted integer)| `int64` |  | | 脚本ID |  |



### <span id="pbhr-hook-revision-spec"></span> pbhrHookRevisionSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| content | string| `string` |  | | 脚本版本内容 |  |
| memo | string| `string` |  | | 脚本版本描述 |  |
| name | string| `string` |  | | 脚本版本号 |  |
| state | string| `string` |  | | 脚本版本状态：(not_deployed、deployed、shutdown) |  |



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



### <span id="pbproc-process-filter-option"></span> pbprocProcessFilterOption


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |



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



### <span id="pbrelease-publish-record"></span> pbreleasePublishRecord


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| creator | string| `string` |  | |  |  |
| finalApprovalTime | string| `string` |  | |  |  |
| fullyReleased | boolean| `bool` |  | |  |  |
| name | string| `string` |  | |  |  |
| publishTime | string| `string` |  | |  |  |
| scope | [PbstrategyScope](#pbstrategy-scope)| `PbstrategyScope` |  | |  |  |
| updatedAt | string| `string` |  | |  |  |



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



### <span id="pbstrategy-app-spec"></span> pbstrategyAppSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| approveType | string| `string` |  | |  |  |
| creator | string| `string` |  | |  |  |



### <span id="pbstrategy-audit-strategy"></span> pbstrategyAuditStrategy


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| approver | string| `string` |  | |  |  |
| approverProgress | string| `string` |  | |  |  |
| creator | string| `string` |  | |  |  |
| finalApprovalTime | string| `string` |  | |  |  |
| itsmTicketSn | string| `string` |  | |  |  |
| itsmTicketStateId | string| `string` |  | |  |  |
| itsmTicketStatus | string| `string` |  | |  |  |
| itsmTicketType | string| `string` |  | |  |  |
| itsmTicketUrl | string| `string` |  | |  |  |
| memo | string| `string` |  | |  |  |
| publishStatus | string| `string` |  | |  |  |
| publishTime | string| `string` |  | |  |  |
| publishType | string| `string` |  | |  |  |
| rejectReason | string| `string` |  | |  |  |
| releaseId | int64 (formatted integer)| `int64` |  | |  |  |
| reviser | string| `string` |  | |  |  |
| scope | [PbstrategyScope](#pbstrategy-scope)| `PbstrategyScope` |  | |  |  |
| updatedAt | string| `string` |  | |  |  |



### <span id="pbstrategy-revision"></span> pbstrategyRevision


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| createdAt | string| `string` |  | |  |  |
| creator | string| `string` |  | |  |  |
| reviser | string| `string` |  | |  |  |
| updatedAt | string| `string` |  | |  |  |



### <span id="pbstrategy-scope"></span> pbstrategyScope


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| groups | \[\][PbgroupGroup](#pbgroup-group)| `[]*PbgroupGroup` |  | |  |  |



### <span id="pbstrategy-strategy"></span> pbstrategyStrategy


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| app | [PbstrategyAppSpec](#pbstrategy-app-spec)| `PbstrategyAppSpec` |  | |  |  |
| attachment | [PbstrategyStrategyAttachment](#pbstrategy-strategy-attachment)| `PbstrategyStrategyAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| revision | [PbstrategyRevision](#pbstrategy-revision)| `PbstrategyRevision` |  | |  |  |
| spec | [PbstrategyStrategySpec](#pbstrategy-strategy-spec)| `PbstrategyStrategySpec` |  | |  |  |
| status | [PbstrategyStrategyState](#pbstrategy-strategy-state)| `PbstrategyStrategyState` |  | |  |  |



### <span id="pbstrategy-strategy-attachment"></span> pbstrategyStrategyAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | |  |  |
| bizId | int64 (formatted integer)| `int64` |  | |  |  |
| strategySetId | int64 (formatted integer)| `int64` |  | |  |  |



### <span id="pbstrategy-strategy-spec"></span> pbstrategyStrategySpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| approver | string| `string` |  | |  |  |
| approverProgress | string| `string` |  | |  |  |
| asDefault | boolean| `bool` |  | |  |  |
| finalApprovalTime | string| `string` |  | |  |  |
| itsmTicketSn | string| `string` |  | |  |  |
| itsmTicketStateId | string| `string` |  | |  |  |
| itsmTicketStatus | string| `string` |  | |  |  |
| itsmTicketType | string| `string` |  | |  |  |
| itsmTicketUrl | string| `string` |  | |  |  |
| memo | string| `string` |  | |  |  |
| name | string| `string` |  | |  |  |
| namespace | string| `string` |  | |  |  |
| publishStatus | string| `string` |  | |  |  |
| publishTime | string| `string` |  | |  |  |
| publishType | string| `string` |  | |  |  |
| rejectReason | string| `string` |  | |  |  |
| releaseId | int64 (formatted integer)| `int64` |  | |  |  |
| scope | [PbstrategyScope](#pbstrategy-scope)| `PbstrategyScope` |  | |  |  |



### <span id="pbstrategy-strategy-state"></span> pbstrategyStrategyState


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pubState | string| `string` |  | |  |  |



### <span id="pbtb-chart-item"></span> pbtbChartItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| key | string| `string` |  | | 下钻标识：错误码 / created_by / biz_id |  |
| name | string| `string` |  | | 展示名 |  |
| value | int64 (formatted integer)| `int64` |  | | 数量 |  |



### <span id="pbtb-choice"></span> pbtbChoice


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | string| `string` |  | | 选项ID |  |
| name | string| `string` |  | | 选项名称 |  |



### <span id="pbtb-failure-task-item"></span> pbtbFailureTaskItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| batchId | int64 (formatted integer)| `int64` |  | | 批次ID |  |
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| bizName | string| `string` |  | | 业务名称，CMDB 映射失败时为空 |  |
| ccProcessId | int64 (formatted integer)| `int64` |  | | CC进程ID（取自任务 common_payload） |  |
| creator | string| `string` |  | | 操作人 |  |
| end | date-time (formatted string)| `strfmt.DateTime` |  | | 结束时间 |  |
| errorCode | int32 (formatted integer)| `int32` |  | | 错误码，解析不到时为 0，前端展示 -- |  |
| failedReason | string| `string` |  | | 失败原因 |  |
| start | date-time (formatted string)| `strfmt.DateTime` |  | | 开始时间 |  |
| status | string| `string` |  | | 执行状态 |  |
| taskId | string| `string` |  | | 任务ID |  |



### <span id="pbtb-filter-options"></span> pbtbFilterOptions


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| executorChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 执行帐户查询选项 |  |
| statusChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 执行状态查询选项 |  |
| taskActionChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 任务动作查询选项 |  |
| taskObjectChoices | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 任务对象查询选项 |  |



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



### <span id="pbtb-task-failure-filter-options"></span> pbtbTaskFailureFilterOptions


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizIds | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 业务ID选项 |  |
| bizNames | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 业务名称选项 |  |
| creators | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 创建人选项 |  |
| endTimes | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 结束时间选项，UTC，保留小数秒 |  |
| errorCodes | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 错误码选项，id 为 -- 表示无错误码 |  |
| startTimes | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 开始时间选项，UTC，保留小数秒 |  |
| statuses | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 执行状态选项 |  |
| taskIds | \[\][PbtbChoice](#pbtb-choice)| `[]*PbtbChoice` |  | | 任务ID选项，最多返回最新的 500 个 |  |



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



### <span id="pbtb-task-statistics-overview"></span> pbtbTaskStatisticsOverview


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| failed | int64 (formatted integer)| `int64` |  | | 执行失败实例数 |  |
| failureRate | float (formatted number)| `float32` |  | | 失败率（failed/total） |  |
| ignored | int64 (formatted integer)| `int64` |  | | 幂等忽略实例数 |  |
| notStarted | int64 (formatted integer)| `int64` |  | | 未执行实例数 |  |
| platformBugFailed | int64 (formatted integer)| `int64` |  | | 平台问题导致失败的实例数（依赖结构化错误码，未接入前固定为 0） |  |
| running | int64 (formatted integer)| `int64` |  | | 运行中实例数 |  |
| success | int64 (formatted integer)| `int64` |  | | 成功实例数 |  |
| total | int64 (formatted integer)| `int64` |  | | 执行实例总数 |  |



### <span id="pbtb-task-status-stat-item"></span> pbtbTaskStatusStatItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| count | int64 (formatted integer)| `int64` |  | | 数量 |  |
| message | string| `string` |  | | 状态描述 |  |
| status | string| `string` |  | | 任务状态：INIT、RUNNING、SUCCESS、IGNORED、FAILURE（五类，IGNORED 为任务框架原生终态） |  |



### <span id="pbtbr-latest-template-bound-unnamed-app-detail"></span> pbtbrLatestTemplateBoundUnnamedAppDetail


> LatestTemplateBoundUnnamedAppDetail is the latest template bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="pbtbr-multi-template-bound-template-set-detail"></span> pbtbrMultiTemplateBoundTemplateSetDetail


> MultiTemplateBoundTemplateSetDetail is multiple templates bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateName | string| `string` |  | | 模板文件名 |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="pbtbr-multi-template-set-bound-unnamed-app-detail"></span> pbtbrMultiTemplateSetBoundUnnamedAppDetail


> MultiTemplateSetBoundUnnamedAppDetail is template set bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| envDisplay | string| `string` |  | | 环境 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="pbtbr-template-bound-counts"></span> pbtbrTemplateBoundCounts


> TemplateBoundCounts is template bound counts.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundNamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定命名服务数 |  |
| boundTemplateSetCount | int64 (formatted integer)| `int64` |  | | 绑定模板套餐数 |  |
| boundUnnamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定未命名服务数 |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |



### <span id="pbtbr-template-bound-named-app-detail"></span> pbtbrTemplateBoundNamedAppDetail


> TemplateBoundNamedAppDetail is template bound named app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionName | string| `string` |  | | 模板文件版本名 |  |



### <span id="pbtbr-template-bound-template-set-detail"></span> pbtbrTemplateBoundTemplateSetDetail


> TemplateBoundTemplateSetDetail is template bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| templateSetName | string| `string` |  | | 模板套餐名 |  |



### <span id="pbtbr-template-bound-unnamed-app-detail"></span> pbtbrTemplateBoundUnnamedAppDetail


> TemplateBoundUnnamedAppDetail is template bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| envDisplay | string| `string` |  | | 环境 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |
| templateRevisionName | string| `string` |  | | 模板文件版本名 |  |



### <span id="pbtbr-template-revision-bound-counts"></span> pbtbrTemplateRevisionBoundCounts


> TemplateRevisionBoundCounts is template release bound counts.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundNamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定命名服务数 |  |
| boundUnnamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定未命名服务数 |  |
| templateRevisionId | int64 (formatted integer)| `int64` |  | | 模板文件版本ID |  |



### <span id="pbtbr-template-revision-bound-named-app-detail"></span> pbtbrTemplateRevisionBoundNamedAppDetail


> TemplateRevisionBoundNamedAppDetail is template release bound named app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| envDisplay | string| `string` |  | | 环境 |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |



### <span id="pbtbr-template-revision-bound-unnamed-app-detail"></span> pbtbrTemplateRevisionBoundUnnamedAppDetail


> TemplateRevisionBoundUnnamedAppDetail is template release bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| envDisplay | string| `string` |  | | 环境 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |



### <span id="pbtbr-template-set-bound-counts"></span> pbtbrTemplateSetBoundCounts


> TemplateSetBoundCounts is template set bound counts.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundNamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定命名服务数 |  |
| boundUnnamedAppCount | int64 (formatted integer)| `int64` |  | | 绑定未命名服务数 |  |
| templateSetId | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |



### <span id="pbtbr-template-set-bound-named-app-detail"></span> pbtbrTemplateSetBoundNamedAppDetail


> TemplateSetBoundUnnamedAppDetail is template set bound named app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| releaseId | int64 (formatted integer)| `int64` |  | | 服务版本ID |  |
| releaseName | string| `string` |  | | 服务版本名 |  |



### <span id="pbtbr-template-set-bound-unnamed-app-detail"></span> pbtbrTemplateSetBoundUnnamedAppDetail


> TemplateSetBoundUnnamedAppDetail is template set bound unnamed app detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appId | int64 (formatted integer)| `int64` |  | | 服务ID |  |
| appName | string| `string` |  | | 服务名 |  |
| envDisplay | string| `string` |  | | 环境 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |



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



### <span id="pbtr-template-revision-names-detail"></span> pbtrTemplateRevisionNamesDetail


> TemplateRevisionNamesDetail is template revision names Detail.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| latestByteSize | uint64 (formatted string)| `string` |  | | 最新文件的大小 |  |
| latestRevisionName | string| `string` |  | | 最新模板文件版本名 |  |
| latestSignature | string| `string` |  | | 最新文件的sha256 |  |
| latestTemplateRevisionId | int64 (formatted integer)| `int64` |  | | 最新模板文件版本ID |  |
| templateId | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| templateName | string| `string` |  | | 模板文件名 |  |
| templateRevisions | \[\][TemplateRevisionNamesDetailrevisionNames](#template-revision-names-detailrevision-names)| `[]*TemplateRevisionNamesDetailrevisionNames` |  | |  |  |



### <span id="pbtr-template-revision-spec"></span> pbtrTemplateRevisionSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| charset | string| `string` |  | |  |  |
| content | string| `string` |  | | 配置文件内容，仅列表接口 with_content=true 时返回 |  |
| contentSpec | [PbcontentContentSpec](#pbcontent-content-spec)| `PbcontentContentSpec` |  | |  |  |
| fileMode | string| `string` |  | `"unix"`| 文件模式 |  |
| fileType | string| `string` |  | | 配置文件格式：文本文件=file, 二进制文件=binary |  |
| isDraft | boolean| `bool` |  | | 该条版本记录是否为草稿（版本级），草稿版本不参与配置下发。与 ConfigTemplate.has_draft（模板级，表示该模板是否存在草稿）含义不同 |  |
| name | string| `string` |  | | 文件名 |  |
| path | string| `string` |  | | 文件路径 |  |
| permission | [PbciFilePermission](#pbci-file-permission)| `PbciFilePermission` |  | |  |  |
| revisionMemo | string| `string` |  | | 模板文件版本描述 |  |
| revisionName | string| `string` |  | | 模板文件版本号 |  |
| templateName | string| `string` |  | |  |  |



### <span id="pbts-template-space"></span> pbtsTemplateSpace


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbtsTemplateSpaceAttachment](#pbts-template-space-attachment)| `PbtsTemplateSpaceAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 模板文件ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbtsTemplateSpaceSpec](#pbts-template-space-spec)| `PbtsTemplateSpaceSpec` |  | |  |  |



### <span id="pbts-template-space-attachment"></span> pbtsTemplateSpaceAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



### <span id="pbts-template-space-spec"></span> pbtsTemplateSpaceSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| memo | string| `string` |  | | 模板文件描述 |  |
| name | string| `string` |  | | 模板文件名 |  |



### <span id="pbtset-env-apps"></span> pbtsetEnvApps


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| appIds | []int64 (formatted integer)| `[]int64` |  | | 服务ID列表 |  |
| envId | int64 (formatted integer)| `int64` |  | | 环境ID |  |



### <span id="pbtset-template-set"></span> pbtsetTemplateSet


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbtsetTemplateSetAttachment](#pbtset-template-set-attachment)| `PbtsetTemplateSetAttachment` |  | |  |  |
| envApps | \[\][PbtsetEnvApps](#pbtset-env-apps)| `[]*PbtsetEnvApps` |  | | 按环境分组的绑定服务 |  |
| id | int64 (formatted integer)| `int64` |  | | 模板套餐ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbtsetTemplateSetSpec](#pbtset-template-set-spec)| `PbtsetTemplateSetSpec` |  | |  |  |



### <span id="pbtset-template-set-attachment"></span> pbtsetTemplateSetAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |



### <span id="pbtset-template-set-of-biz-detail"></span> pbtsetTemplateSetOfBizDetail


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| templateSets | \[\][TemplateSetOfBizDetailTemplateSetOfBiz](#template-set-of-biz-detail-template-set-of-biz)| `[]*TemplateSetOfBizDetailTemplateSetOfBiz` |  | |  |  |
| templateSpaceId | int64 (formatted integer)| `int64` |  | | 模板空间ID |  |
| templateSpaceName | string| `string` |  | | 模板空间名 |  |



### <span id="pbtset-template-set-spec"></span> pbtsetTemplateSetSpec


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| boundApps | []int64 (formatted integer)| `[]int64` |  | | 绑定的服务 |  |
| memo | string| `string` |  | | 模板套餐描述 |  |
| name | string| `string` |  | | 模板套餐名 |  |
| public | boolean| `bool` |  | `true`| 服务可见范围，公开=true，指定服务=false |  |
| templateIds | []int64 (formatted integer)| `[]int64` |  | | 模板文件ID |  |



### <span id="pbtv-template-variable"></span> pbtvTemplateVariable


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| attachment | [PbtvTemplateVariableAttachment](#pbtv-template-variable-attachment)| `PbtvTemplateVariableAttachment` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | | 变量ID |  |
| revision | [PbbaseRevision](#pbbase-revision)| `PbbaseRevision` |  | |  |  |
| spec | [PbtvTemplateVariableSpec](#pbtv-template-variable-spec)| `PbtvTemplateVariableSpec` |  | |  |  |



### <span id="pbtv-template-variable-attachment"></span> pbtvTemplateVariableAttachment


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bizId | int64 (formatted integer)| `int64` |  | | 业务ID |  |
| projectId | int64 (formatted integer)| `int64` |  | | 项目ID |  |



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



### <span id="service-confirm-upload-req"></span> service.ConfirmUploadReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| sign | string| `string` |  | | Sign 配置内容的 sha256 |  |



### <span id="service-create-upload-url-req"></span> service.CreateUploadURLReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byte_size | integer| `int64` |  | | ByteSize 文件大小 |  |
| file_name | string| `string` |  | | FileName 文件名，kind=transfer 时必填 |  |
| kind | string| `string` |  | | Kind 上传类型：content 配置内容，transfer 导入压缩包 |  |
| sign | string| `string` |  | | Sign 配置内容的 sha256，kind=content 时必填 |  |



### <span id="service-create-upload-url-resp"></span> service.CreateUploadURLResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exists | boolean| `bool` |  | | Exists 配置内容是否已存在，已存在时不需要上传，直接调用确认接口 |  |
| expire_seconds | integer| `int64` |  | | ExpireSeconds 链接有效期 |  |
| headers | map of string| `map[string]string` |  | | Headers 上传时需要附带的请求头 |  |
| method | string| `string` |  | | Method 上传使用的 HTTP 方法 |  |
| transfer_id | string| `string` |  | | TransferID 中转文件 ID，kind=transfer 时返回，导入时传入 |  |
| upload_url | string| `string` |  | | UploadURL 临时上传链接，只能用 1 次 |  |



### <span id="service-download-url-response"></span> service.DownloadURLResponse


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| download_url | string| `string` |  | |  |  |
| expire_seconds | integer| `int64` |  | |  |  |



### <span id="service-enable-process-config-view-req"></span> service.EnableProcessConfigViewReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| biz_name | string| `string` |  | |  |  |



### <span id="service-enable-process-config-view-resp"></span> service.EnableProcessConfigViewResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| enabled | boolean| `bool` |  | |  |  |



### <span id="service-export-url-response"></span> service.ExportURLResponse


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| download_url | string| `string` |  | | DownloadURL 压缩包的临时下载链接，只能用 1 次 |  |
| expire_seconds | integer| `int64` |  | | ExpireSeconds 链接有效期 |  |
| file_name | string| `string` |  | | FileName 压缩包文件名 |  |



### <span id="service-feature-flags"></span> service.FeatureFlags


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| BIZ_VIEW | boolean| `bool` |  | | BizView 是否开启业务体验 |  |
| ENABLE_TENANT_MODE | boolean| `bool` |  | | EnableTenantMode 是否开启租户模式 |  |
| PROCESS_CONFIG_ENABLED | boolean| `bool` |  | | ProcessConfigEnabled 当前部署是否开放进程与配置管理。false 时菜单完全不展示。 |  |
| PROCESS_CONFIG_VIEW | boolean| `bool` |  | | ProcessConfigView 当前业务是否已加入进程与配置管理白名单 |  |
| RESOURCE_LIMIT | [ServiceFeatureFlags](#service-feature-flags)| `ServiceFeatureFlags` |  | | ResourceLimit 业务资源限制 |  |
| TENANT_MODE | string| `string` |  | | TenantMode 租户模式 |  |
| TRPC_GO_PLUGIN | [ServiceFeatureFlags](#service-feature-flags)| `ServiceFeatureFlags` |  | | TrpcGoPlugin trpc go plugin |  |



### <span id="service-import-by-transfer-req"></span> service.ImportByTransferReq


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| file_name | string| `string` |  | | FileName 原始文件名，不解压时作为导入后的文件名 |  |
| transfer_id | string| `string` |  | | TransferID 申请上传链接（kind=transfer）时返回的中转文件 ID |  |
| unzip | boolean| `bool` |  | | Unzip 是否自动解压，对应旧导入接口的请求头 X-Bscp-Unzip |  |



### <span id="service-trpc-go-plugin"></span> service.TrpcGoPlugin


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| bscp_module_domain | string| `string` |  | |  |  |
| enable | boolean| `bool` |  | |  |  |
| module_domain | string| `string` |  | |  |  |



### <span id="types-template-item"></span> types.TemplateItem


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| byte_size | integer| `int64` |  | |  |  |
| file_mode | string| `string` |  | |  |  |
| file_type | string| `string` |  | |  |  |
| id | integer| `int64` |  | |  |  |
| md5 | string| `string` |  | |  |  |
| memo | string| `string` |  | |  |  |
| name | string| `string` |  | |  |  |
| path | string| `string` |  | |  |  |
| privilege | string| `string` |  | |  |  |
| sign | string| `string` |  | |  |  |
| user | string| `string` |  | |  |  |
| user_group | string| `string` |  | |  |  |



### <span id="types-templates-import-resp"></span> types.TemplatesImportResp


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| exist | \[\][TypesTemplateItem](#types-template-item)| `[]*TypesTemplateItem` |  | |  |  |
| msg | string| `string` |  | |  |  |
| non_exist | \[\][TypesTemplateItem](#types-template-item)| `[]*TypesTemplateItem` |  | |  |  |


