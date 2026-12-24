# CMDB 请求体移除 bk_supplier_account

## 基本信息

| 字段 | 值 |
|------|-----|
| 需求 ID | 1020451610141607271（短 ID 141607271） |
| 需求名称 | CMDB 请求体移除 bk_supplier_account |
| 优先级 | High |
| 处理人 | xiaolnwang |
| 父需求 | 无 |
| 创建时间 | 2026-12-24 |
| 原始需求文档 | docs/reqs/CMDB请求体去供应商账号.md |
| 需求类型 | 开发需求 |
| 分类 ID | 1020451610002855631 |
| 分类原始值 | 技术架构升级 |
| 预估工时 | 6.0h |
| 工时估算 | 开发需求，命中单模块逻辑基线 4–12h；改动集中在 CMDB 请求结构与契约测试。PERT（O=3.0h / M=6.0h / P=10.0h / E=6.0h） |
| 规模（size） | 2（规模维度：范围 2 / 复杂度 2 / 依赖 3 / 风险 2 / 验证成本 2） |
| 业务价值（RICE） | 128（Reach=40, Impact=3, Confidence=80%, Effort=0.75 人天） |

## 需求背景

### 业务背景

CMDB 即将升级：请求体中的 `bk_supplier_account` 将被废弃。升级后由 ESB / API 网关在请求头注入供应商账号（默认 `0`，WOA 默认 `tencent`）。调用方若继续在 body 中传递或依赖该参数，CMDB 升级后接口会失败。

BSCP 通过 `internal/components/bkcmdb` 调用 CMDB，用于业务查询、主机/关系监听、集群与模块查询、进程配置同步等。当前实现里：

- `WatchResourceRequest` 含 `BkSupplierAccount`，且 JSON tag 没有 `omitempty`。业务调用从未赋值，序列化后 body 固定带 `"bk_supplier_account":""`。生产环境已开启 `watchHostUpdates`、`watchBizHostRelation`、`watchCmdbResource`。
- `SearchSetReq`、`SearchModuleReq` 含该字段且带 `omitempty`。业务调用未赋值，空值不会进入 body；测试代码曾显式传入 `"0"`。
- `SearchSet` / `SearchModule` / `SearchBusinessByAccount` 的 URL path 仍包含供应商账号，本次按升级通知保留。
- 响应结构、配置项 `bkSupplierAccount`、模板关系 proto 字段只用于解析或 URL 拼装，不作为请求 body 参数。

目标用户：依赖 BSCP 主机同步、拓扑渲染和进程配置管理的业务运维与研发。使用场景：CMDB 升级后，BSCP 继续调用 CMDB 查询与监听接口。

不做的影响：CMDB 升级后，资源监听请求因 body 携带 `bk_supplier_account` 失败，主机与关系同步中断；集群/模块查询若误传该字段也会失败。

### 用户故事

作为 BSCP 平台维护者，
我想要 CMDB 请求 body 不再出现 `bk_supplier_account`，
以便 CMDB 升级后主机监听、关系监听和集群/模块查询继续可用。

作为使用进程配置管理和主机同步的业务运维，
我想要 CMDB 升级后 BSCP 仍能同步主机、集群、模块和进程，
以便页面上的主机与进程数据保持准确。

### 需求来源

- **需求渠道**：CMDB 升级自查 / 技术优化
- **关联需求**：无
- **参考资料**：CMDB 第二次升级方案验证通知（body 禁止传递 `bk_supplier_account`，由网关在 header 注入）

## 功能需求

### 核心功能点

| 功能编号 | 功能描述 | 优先级 | 涉及角色 | 备注 |
|---------|---------|--------|---------|------|
| F-001 | CMDB 请求 body 不得包含 `bk_supplier_account` | P0 | 系统 | 必须 |
| F-002 | 保留 URL path 中的供应商账号及响应解析字段 | P0 | 系统 | 必须 |
| F-003 | 用自动化测试锁定请求 body 不含该字段 | P0 | 系统 | 必须 |

### 详细功能描述

#### [F-001] 请求 body 去掉 bk_supplier_account

- **输入**：BSCP 调用 CMDB 的资源监听、集群查询、模块查询请求
- **处理逻辑**：
  1. 从 `WatchResourceRequest`、`SearchSetReq`、`SearchModuleReq` 删除 `BkSupplierAccount` 字段。
  2. 业务调用与测试不再给请求 body 赋值该字段。
  3. 序列化后的 JSON body 中不得出现 `bk_supplier_account`。
- **输出**：上述三类请求 body 不含 `bk_supplier_account`。
- **边界条件**：字段值为空字符串时也不得序列化进 body。
- **异常处理**：CMDB 调用失败时保持现有错误返回，不因本次改动改变错误语义。

#### [F-002] 保留 path、配置与响应字段

- **输入**：现有 CMDB 客户端配置与响应解析
- **处理逻辑**：
  1. `SearchSet`、`SearchModule`、`SearchBusinessByAccount` 的 URL path 继续使用配置中的 `bkSupplierAccount`（默认 `"0"`）。
  2. 响应结构中的 `bk_supplier_account` 继续用于反序列化。
  3. 配置项 `bkSupplierAccount` 与模板关系 proto 字段保持不变。
- **输出**：除请求 body 外，现有 CMDB 调用路径与解析行为不变。
- **边界条件**：配置为空时仍回落到默认 `"0"`，仅用于 URL path。
- **异常处理**：无新增异常分支。

#### [F-003] 自动化测试锁定 body 契约

- **输入**：`WatchResourceRequest`、`SearchSetReq`、`SearchModuleReq` 的典型请求对象
- **处理逻辑**：序列化后断言 JSON 不含 `bk_supplier_account`，并断言结构体不再声明该 JSON tag。
- **输出**：`go test ./internal/components/bkcmdb/` 覆盖该契约。
- **边界条件**：零值请求对象同样不得带出该字段。
- **异常处理**：断言失败则测试失败。

## 非功能需求

### 性能需求

- 本次只删除请求字段，不新增 CMDB 调用。主机监听与查询的请求次数、超时保持现状。

### 安全需求

- 不新增对外接口，不改变现有 CMDB 鉴权方式。供应商账号改由网关 header 注入。

### 可用性与稳定性

- CMDB 升级后，资源监听、集群查询、模块查询应继续成功。失败时沿用现有重试与错误日志。

### 兼容性

- 兼容 CMDB 升级后“body 禁止 `bk_supplier_account`”的约束。
- URL path 中的供应商账号本次不改，待 CMDB 同步调整路由后再评估。

## 业务规则

### 业务逻辑规则

- **规则 R-001**：CMDB 请求 body 禁止出现 `bk_supplier_account`，无论值为空还是 `"0"`。
- **规则 R-002**：URL path 中的供应商账号不属于本次 body 清理范围。

### 数据校验规则

- **必填字段**：无新增
- **格式要求**：请求 JSON 不得包含键 `bk_supplier_account`
- **取值范围**：不适用

### 权限规则

- 无变化

## 外部依赖与集成

### 外部系统集成

| 系统名称 | 交互方式 | 接口说明 | 认证方式 | 文档链接 |
|---------|---------|---------|---------|---------|
| CMDB | HTTP | 资源监听 `/api/v3/event/watch/resource/{bk_resource}`；集群查询 `/api/v3/set/search/{bk_supplier_account}/{bk_biz_id}`；模块查询 `/api/v3/module/search/{bk_supplier_account}/{bk_biz_id}/{bk_set_id}` | 蓝鲸网关 / ESB | CMDB 升级通知 |

### 接口契约

资源监听请求 body 示例（修复后）：

```json
{
  "bk_resource": "host",
  "bk_event_types": ["update"],
  "bk_fields": ["bk_host_id", "bk_agent_id"],
  "bk_start_from": null,
  "bk_cursor": "",
  "bk_filter": null
}
```

集群查询请求 body 示例（修复后）：

```json
{
  "bk_biz_id": 2,
  "fields": ["bk_set_id", "bk_set_name"],
  "page": {"start": 0, "limit": 20}
}
```

### 数据模型

- 请求结构：`WatchResourceRequest`、`SearchSetReq`、`SearchModuleReq` 不再包含 `BkSupplierAccount`
- 响应结构：继续解析 `bk_supplier_account`
- 配置：`cmdb.bkSupplierAccount` 默认 `"0"`，仅用于 URL path

## 验收标准

### 功能验收

- [ ] **AC-001**：Given 构造 `WatchResourceRequest` 零值或业务赋值对象 When 序列化为 JSON Then body 不含 `bk_supplier_account`
- [ ] **AC-002**：Given 构造 `SearchSetReq` / `SearchModuleReq` When 序列化为 JSON Then body 不含 `bk_supplier_account`
- [ ] **AC-003**：Given 调用 `SearchSet` / `SearchModule` When 拼装 URL Then path 仍包含配置中的供应商账号
- [ ] **AC-004**：Given CMDB 返回含 `bk_supplier_account` 的响应 When 反序列化 Then 响应字段仍可解析
- [ ] **AC-005**：Given 请求结构仍声明 `json:"bk_supplier_account"` When 运行契约测试 Then 测试失败

### 性能验收

- [ ] **AC-P01**：本次不新增 CMDB 请求次数；以现有调用路径回归为准

### 安全验收

- [ ] **AC-S01**：不新增未鉴权接口；CMDB 调用仍走现有网关 / ESB 客户端

## 边界范围

### 本期包含

- 删除 CMDB 请求结构中的 `BkSupplierAccount`
- 修正相关测试赋值
- 增加请求 body 不含该字段的自动化测试
- 保留 URL path、配置项和响应解析字段

### 本期不包含

- 修改 `SearchSet` / `SearchModule` / `SearchBusinessByAccount` 的 URL path
- 删除响应结构、proto、前端展示中的 `bk_supplier_account`
- 变更 CMDB 网关 header 注入逻辑
- 生产环境 CMDB 升级操作本身

## 工时与规模评分

### 工时预估

- 需求类型：开发需求（分类 ID：1020451610002855631；分类原始值：技术架构升级）
- 估时依据：单模块逻辑基线 4–12h；改动集中在 `internal/components/bkcmdb` 请求结构、测试赋值和契约测试
- 调整因子：无
- 最乐观：3.0h / 最可能：6.0h / 最悲观：10.0h
- PERT：(3.0 + 4×6.0 + 10.0) / 6 = 6.0h
- 全量工作 1 位高级工程师完成工时预估：6.0h
- 全量工作 1 位中级工程师完成工时预估：8.0 人时

### 规模评分（size）

- 实现范围：2/5（少量文件，边界清晰）
- 技术复杂度：2/5（常规字段清理，无新算法）
- 依赖：3/5（需兼容 CMDB 升级后的请求约束）
- 风险：2/5（影响面小，业务从未给该字段赋有效值）
- 验证成本：2/5（已有契约单测，集成测试依赖 CMDB 环境）
- maxDim=3 / avgDim=2.2 → size=2

### 业务价值（RICE）

- Reach: 40（BSCP 为多团队日常使用的内部平台）
- Impact: 3（不做则 CMDB 升级后资源监听失败，主机与关系同步中断）
- Confidence: 80%（范围与升级约束清楚，尚无生产故障数据）
- Effort: 6.0/8 = 0.75 人天
- RICE = round((40 × 3 × 0.8) / 0.75) = 128

## 约束条件

- **技术限制**：必须在 CMDB 升级前合入；不得在请求 body 中以空字符串形式继续传递该字段
- **时间限制**：跟随 CMDB 第二次升级方案验证窗口
- **资源限制**：1 名熟悉 BSCP CMDB 客户端的高级工程师

## 假设与未决问题

### 假设（推进本需求所基于的判断）

- **假设 1**：CMDB 本次只禁止 body 传递 `bk_supplier_account`，URL path 中的供应商账号暂时保留 — 若不成立则影响：AC-003 与 F-002 范围需扩大到路由改造
- **假设 2**：网关会按升级方案注入供应商账号 header，BSCP 无需在 body 中补传 — 若不成立则影响：F-001 上线后 CMDB 调用失败

### 未决问题（暂未确认但不阻塞当前提交）

| 问题 ID | 问题描述 | 阻塞级别 | 影响的验收标准 / 范围 | 待谁确认 | 建议 Deadline |
|--------|---------|---------|---------------------|---------|--------------|
| Q-001 | CMDB 后续是否同步废弃 URL path 中的供应商账号 | 🟡 非阻塞 | F-002 / AC-003 | CMDB 接口负责人 | CMDB 下一轮升级通知 |

## 原需求描述

【需求】请自查代码的 body 里面是否用到 `bk_supplier_account` 这个参数。CMDB 升级后该参数由 ESB / 网关在 header 提供，body 中传递或使用会导致产品调用失败。

## 澄清记录

### 第 1 轮澄清

**提问时间**：2026-12-24

**用户确认**：
1. 去掉 body 中的 `bk_supplier_account` 不影响当前 BSCP 业务逻辑，因为业务从未给该字段赋有效值。
2. URL path 中的供应商账号本次保留。
3. 响应字段可继续解析。
4. 用户确认需求描述充分，无额外澄清交互。
