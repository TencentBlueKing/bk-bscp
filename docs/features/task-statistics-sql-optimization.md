# TaskStatistics 与 TaskFailureTasks SQL 优化方案

批次引用按 ID 游标分页，统计与失败明细最多并发 4 个分片。批次 ID 只包含十进制数字，关联时将其转为 ASCII 字符串，由 MySQL 按任务索引列的 Unicode 排序规则比较。失败明细逐行读取，分页堆仅保留排序键。第 9 节记录此次兼容性验证，前文原有耗时为改造前的历史测量值。

相关资料见[进程操作任务统计需求与历史测试](../reqs/进程操作任务统计.md)、[服务实现](../../cmd/data-service/service/task_statistics.go)、[任务记录 DAO](../../internal/dal/dao/task_record.go) 和[批次表迁移](../../cmd/data-service/db-migration/migrations/20251020111432_add_task_batch.go)。

## 0. 实测环境与结论

| 项 | 实测值 |
| --- | --- |
| 数据库 | MySQL 8.0.46，本地 `bk_bscp_admin` |
| 数据规模 | `task_batches` 149,060 行，`task_records` 1,114,883 行（失败状态约 45%） |
| 连接读超时 | 默认 `readTimeoutSec = 5` |
| 原测试库 `task_records.task_index` 排序规则 | `utf8mb4_unicode_ci` |
| 批次表现有索引 | `idx_tenantID_bizID_ccProcessID(tenant_id, biz_id, status, end_at, start_at)` |

复现样本：`biz_id = 2`，时间窗 `2026-12-22 00:00:00` 至 `2026-12-23 00:00:00`，命中 12,014 个批次。

| 查询 / 场景 | 修复前 | 修复后 | 执行计划变化 |
| --- | --- | --- | --- |
| `ListBatchRefs`（1 天） | 5.76s | 0.53s | `Hash semijoin` + `idx_task_records_deleted_at` 扫描 509,018 行 → `Nested loop semijoin` + `idx_task_index` 查找 |
| `ListBatchRefs`（7 天，94,379 个批次） | 6.2s 后超时；此前还受 50,000 批次上限直接拒绝 | 按 ID 游标每页 10,000 条，约 0.33s/页，10 页约 3.3s | `PRIMARY` 反向 range + `Nested loop semijoin` + `idx_task_index`，不再返回批次上限错误 |
| `ListFailureRows`（1 天） | >300s（验证时手动终止） | 0.92s | 驱动表批次表 + `idx_task_index` |
| `ListFailureRows`（7 天，全量扫描） | 单条 SQL 超时；此前还受 120,000 行上限直接拒绝 | 按 250 批次分片查询，单分片约 0.02s（`EXPLAIN ANALYZE` 实测） | `PRIMARY` range（`b.id IN (...)`）+ `idx_task_index` `ref` 查找，单片行数随批次大小变化 |
| `TaskFailureTasks` 全链路（7 天，`biz_id=2`） | 报 `too many failure tasks in the time range, max 120,000` | 成功返回 `count=351,840`、当前页 20 条及完整筛选选项，本地约 5.28s | 10 页批次引用 + 378 个 250 批次分片，`errgroup.SetLimit(4)` 并发查询，Go 流式聚合 |
| 状态计数 12,014 个批次（分片 250 / 500 / 1000） | 49 / 25 / 13 条 SQL | 均约 0.65s | 使用 `idx_task_index`，分片 1000 不改变执行计划 |
| 任务创建人全量 JOIN + DISTINCT（7 天） | 超过 5s 读超时，返回 `invalid connection` | 按 1000 批次分片直查 `task_records` 的去重创建人，单分片约 0.03s | 消除对全部批次的单次大范围 join 去重 |
| 单条 JOIN 状态计数 | 0.854s | 未采用 | 慢于分片查询（0.649s） |
| 失败聚合（带排序 / 不带排序） | 0.673s / 0.669s | 保留无排序快速路径 | 小结果集耗时接近，大分片时避免 `message` filesort |
| 临时增加 `task_records(task_index, task_index_type, deleted_at, status)` | 未改善 | 已删除，不纳入迁移 | 优化器仍选择 `idx_task_index` |
| `TaskStatistics` 全链路（7 天，`biz_id=2`，94,379 批次） | 超过 50,000 批次直接报错 | 成功返回 `total=752,839`、`failed=351,840`，本地约 11.08s | 批次引用分页 + 状态/创建人 1000 分片 + 失败聚合 250 分片，单条 SQL 均在 5s 读超时内 |

## 1. 根因与当前成本

### 1.1 根因

`task_records` 由任务框架建表，列的排序规则随环境字符集/连接默认值变化；旧实现把关联表达式写死为：

```sql
r.task_index = CAST(b.id AS CHAR) COLLATE utf8mb4_general_ci
```

当列实际为 `utf8mb4_unicode_ci` 时，MySQL 判定两边排序规则不一致，无法对 `idx_task_index` 做 `ref` 查找，只能退化为扫描 `idx_task_records_deleted_at` 或走 hash，1 天窗口即超过 5 秒 `readTimeout`，驱动返回 `invalid connection`。批次表候选索引只是次要因素；排序规则不一致时，统计的 `EXISTS`、创建人去重、失败明细 `JOIN` 三条链路同时受影响。在 general_ci 环境中写死 unicode_ci 也有同样风险。

### 1.2 当前链路成本

| 接口 | 已确认的行为 | 主要耗时来源 |
| --- | --- | --- |
| `TaskStatistics` | 批次引用按 ID 游标每页 10,000 条读取，不再限制总批次数；每页内状态计数与任务创建人按 1000 个批次分片，失败聚按 250 个批次分片；分片查询通过 `errgroup.SetLimit(4)` 限制并发 | 批次 `EXISTS` 分页扫描、分片往返、失败聚合逐行解析 `message` |
| `TaskFailureTasks` | 批次引用按 ID 游标每页 10,000 条读取，页内按 250 批次分片并发查询失败行（单分片 SQL 只带 `b.id IN (...)`）；Go 侧流式累计配置选项、筛选命中数与分页排序键，仅当前页回查明细与 `common_payload`，不再限制基础行数 | 批次 `EXISTS` 分页扫描、分片往返、JOIN 扫描、结果传输、错误码解析与 Go 侧流式聚合 |
| 两者 | 涉及失败业务时调用 CMDB 的 `ListAllBusiness` | 外部调用耗时及连接池等待需要与 SQL 执行时间分开记录 |

命中 N 个批次且每页 P 个批次时，统计主链路执行 `ceil(N / P)（批次引用） + 2 × ceil(N / 1000)（状态计数 + 创建人去重，实际按页内分片） + ceil(N / 250)（失败聚合）` 条 SQL 左右；命中 10000 个批次时，状态+创建人由各 10 条组成 20 条 SQL，失败聚合 40 条，不再被 50,000 批次上限拒绝。分片查询内部最多 4 条并发执行，降低单请求对数据库连接池的占用。

## 2. 本次修复内容

- **排序规则兼容。** `EXISTS` 和 `JOIN` 共用 `CAST(b.id AS CHAR CHARACTER SET ascii)`，保留索引列原始表达式。
- **状态计数与创建人分片。** `cmd/data-service/service/task_statistics.go` 状态计数分片保持 1000；失败聚合分片保持 250，避免单批内存与截断概率上升。任务创建人由原来对全部批次的一次 `JOIN + DISTINCT` 改为按同一 1000 批次分片直查 `task_records` 的 `DISTINCT creator`，避免 7 天窗口下单条 SQL 超过连接读超时。
- **失败聚合排序。** 常规分片先调用 `ListForStatisticsUnordered` 读取最多 120001 行，未超限直接聚合；超过 120000 行时记录日志并按 `created_at DESC, id DESC LIMIT 120000` 调用 `ListForStatistics` 重查，保持截断口径不变。
- **批次表索引验证。** 验证确认 `(tenant_id, biz_id, status, end_at, start_at)` 可覆盖统计过滤顺序；本次不新增索引迁移，线上如已有等价索引（如 `idx_tenantID_bizID_ccProcessID`）直接复用，如缺少等价索引再另行评估创建 `idx_tb_tenant_biz_status_time`。
- **大范围批次分页与并发控制。** 移除 `maxStatisticsBatches = 50000` 拒绝逻辑；新增 `ListBatchRefsPage`，按 `b.id DESC` 游标每页读取 10,000 个批次引用，不再使用会随数据量增长的 `OFFSET`，也不会一次性加载全部批次；页内状态+创建人按 1000 批次、失败聚按 250 批次分片，`errgroup.SetLimit(4)` 限制单请求并发查询数。失败业务统计在分片内按批次引用直接映射 `biz_id`，不再累积 `task_index` 到全部批次的映射表。
- **逐行扫描失败明细。** `ScanFailureRows` 每片最多关联 250 个批次，通过 `Rows()` 逐行消费，SQL 不排序、不截断。每个分片只在提交一行时获取聚合锁。统计和明细的分片与游标查询共享取消信号，任一查询失败即通知其他在途查询退出。
  - `filter_options` 基于全部基础行累计，任务 ID 与开始/结束时间只保留全局最新 500 个，其余集合全量去重；
  - 首轮累计扩展筛选命中数 `count`。最小堆只保存 `created_at` 与 `id`。当 `start < 200000` 时保留 `start + limit` 个键，逆序弹出当前页。偏移更大时每轮保留 20 万个键，以堆顶为排他边界，再扫描更旧的命中行。越界空页在首轮结束后直接返回。深分页可能多次扫描，跨轮查询不共享事务快照。
  - `ListFailureRowsByIDs` 在原基础范围内按主键回查当前页，按分页顺序组装，再通过 `ListFailurePayloads` 回填 `common_payload`。
- **测试。** 覆盖 15 万行单批次的首页、末页、越界页，以及跨窗口、跨分片、同一创建时间的排序和错误取消。

未纳入本次修复的文档项（均有验证依据，见下文）：单条 JOIN 状态计数、`task_records` 复合索引、`TaskFailureTasks` 缓存与 SQL 分页下推、生成列和错误码结构化。

## 3. 复核方法

在与目标库版本、排序规则、数据分布相近的测试库中，先核对真实表结构和列排序规则。

```sql
SHOW CREATE TABLE task_batches;
SHOW CREATE TABLE task_records;
SHOW INDEX FROM task_batches;
SHOW INDEX FROM task_records;
SELECT COLLATION_NAME
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'task_records' AND COLUMN_NAME = 'task_index';
```

从 DAO 获取带代表性参数的实际 SQL，分别对批次引用、创建人去重、状态计数、失败聚合、明细和分页回填运行 `EXPLAIN` / `EXPLAIN ANALYZE`。该命令会实际执行查询，大范围样本先在测试库验证。对照普通 `EXPLAIN` 检查所选索引、访问方式、临时表和排序。

| 维度 | 对照样本 |
| --- | --- |
| 范围 | 7 天、31 天，单业务、多业务，有无创建人 |
| 分布 | 无失败、低失败率、高失败率，少量大批次、大量小批次 |
| 明细 | 首页、深分页、按状态或任务 ID、按错误码或失败原因检索 |
| 负载 | 单请求与固定并发，分别记录冷缓存和热缓存 |

对相同数据和参数逐项变更。记录每条 SQL 的实际行数、循环次数、返回行数、耗时，以及接口 P50/P95、连接池等待、Go 内存分配和 CMDB 耗时。并行阶段按请求实际经过时间计量，避免把并发耗时相加。

## 4. 索引验证结果

### 4.1 批次表

现有实现迁移只保证 `(tenant_id, biz_id)`；验证库已经存在等价候选 B 索引 `idx_tenantID_bizID_ccProcessID(tenant_id, biz_id, status, end_at, start_at)`。

- 候选 A `(tenant_id, biz_id, end_at, start_at)` 在已有 B 索引时未被优化器选中，1 天 / 7 天 / 31 天样本耗时与 B 基本持平（约 0.53~0.72s），不新增冗余索引。
- 候选 B 更贴合统计过滤顺序；如缺少等价索引可另行评估创建 `idx_tb_tenant_biz_status_time`，本次不新增迁移，本地已有 B 索引时直接复用。
- 若创建人筛选频繁且选择性高，再单独评估 `creator` 前移索引。

### 4.2 任务记录表

任务框架已有 `idx_task_index (task_index, task_index_type)`。应在实际环境核验索引访问方式，详见第 9 节。

在本地临时创建 `idx_tr_index_type_deleted_status (task_index, task_index_type, deleted_at, status)` 后：

- `ListBatchRefs` 与 `ListFailureRows` 的 `EXPLAIN` 仍选择 `idx_task_index`；
- 耗时与创建索引前基本持平（差异在噪声范围），且该索引体积和任务写入/状态更新的维护成本不低；
- 当前数据失败占比约 45%，`status NOT IN (...)` 选择性不足。验证后已删除临时索引，不纳入迁移。

## 5. TaskStatistics 改造记录

1. **状态计数分片已完成。** 12,014 个批次下 250 / 500 / 1000 分片分别为 49 / 25 / 13 条 SQL，总耗时约 0.65s，执行计划均为 `idx_task_index` 范围查找。
2. **单条 JOIN 计数已验证但不采用。** 复用 `batchTaskQuery` 条件按 `r.status` 分组实测 0.854s，慢于当前分片 0.649s；保留分片查询。
3. **失败聚合排序已优化。** 常规分片改用 `ListForStatisticsUnordered`，超限时切回按 `created_at DESC, id DESC` 的 `ListForStatistics` 重查，避免 `message` text 列在未截断分片上做 filesort，同时保持超限截断取最新记录的语义。
4. **大范围查询已放开并分页。** 原文按 `maxStatisticsBatches = 50000` 直接拒绝；现改为 `ListBatchRefsPage` 按 `b.id DESC` 游标每页 10,000 条读取批次引用，页内状态与创建人按 1000、失败聚合按 250 分片。默认 7 天、业务 2、94,379 个批次的真实本地数据下成功返回，未触发 5s 连接读超时。
5. **并发已限制。** `TaskStatistics` 使用 `errgroup.WithContext` + `SetLimit(4)` 统一限制页内分片查询并发；分页查询在页间串行以复用游标，和分片 worker 短暂重叠。单请求最多约 4 个分片 SQL 并发，外加当前页批次引用查询，避免大范围统计同时占用过多连接。
6. **失败明细流式分页。** 分片按行交给聚合器，分页候选占用与消息长度无关，超过窗口后通过再次扫描控制空间。

## 6. TaskFailureTasks 流式分片改造与后续候选

失败明细已从「单条全范围 JOIN + 120,000 行上限」改为「批次游标分页 + 250 批次分片并发 + 流式聚合」：

- 本地真实 MySQL 实测 `EXPLAIN ANALYZE`：250 批次分片查询走 `b` 表 `PRIMARY` range + `r` 表 `idx_task_index` `ref` 查找，单分片约 0.02s。单片行数取决于任务分布。
- 7 天窗口、`biz_id=2`、94,379 个批次、351,840 条失败任务下，`TaskFailureTasks` 成功返回 `count=351,840`、当前页 20 条与完整筛选选项（任务 ID 500、开始/结束时间各 500、创建人 6、状态 3、错误码 8 等），总耗时约 5.28s；第二页约 5.58s。`count` 与 `TaskStatistics` 的 `failed=351,840` 一致。
- 分片最多同时打开 4 个明细结果集。统计选项中的创建人、状态和错误码等集合按不同值数量增长。

以下文档方案暂不实施，需在目标环境取得重复翻页占比、接口 P50/P95 和业务对短时陈旧的接受度后再评估：

- 基础范围决定 `filter_options`，扩展筛选决定 `count` 和当前页；直接对原查询加分页会丢失其他页的筛选选项。
- 若重复翻页占比高，再评估短期复用基础总数与选项；缓存键包含租户、授权后的业务集合、基础创建人、解析后的时间边界及统计口径版本。每次请求仍执行鉴权；滚动时间窗可能导致缓存无法命中。任务新增、更新、删除和业务更名需考虑失效；无法判断数据是否变化时回到原路径，避免使用旧总数绕过口径。
- 若需下推分页，先只查询 `r.id, r.created_at`，按 `r.created_at DESC, r.id DESC` 稳定排序并应用 `LIMIT/OFFSET`，随后按页回查明细和载荷，按首条查询的 ID 顺序组装；下推前对照 Go 的匹配规则，尤其是任务 ID 大小写、空创建人映射为 `-`、业务名称回退、时间精度和哨兵值。计数与分页需要同一快照时，使用短只读事务，避免在事务内请求 CMDB。

## 7. 后续结构改造（未实施）

- **有效时间。** 当前两侧 `CASE` 分别要求有效开始时间不早于下界、有效结束时间不晚于上界。开始时间依次取有效的 `start`、`end`、`created_at`，结束时间交换前两项。只有前两项严格晚于 UTC 的 `1970-01-02 00:00:00` 才采用。本次修复后时间表达式仍未成为超时主因；若后续目标环境基线显示仍为主要开销，再验证两个生成列的时区、小数秒、NULL 和零日期行为后选择索引。仅按 `created_at` 预筛可能漏数。
- **错误码。** 与任务框架维护方确认写入和迁移方式。结构化保存错误码，兼容历史 `errorCode=`、结构化错误段及无错误码选项 `--`。历史数据回填并完成一致性校验后，再切换选项聚合与错误码筛选。失败原因仍按现有可读文本规则匹配。

## 8. 验收与回退

已完成本地数据验证：

- 固定数据下对比修复前后的批次引用、状态计数、失败聚合、失败明细查询计划与耗时；批次引用分页查询执行计划为 `PRIMARY` 反向 range + `idx_task_index`，失败明细分片查询计划为 `PRIMARY` range + `idx_task_index`。
- 真实本地库 7 天窗口、`biz_id=2`、94,379 个批次、752,839 条任务记录下 `TaskStatistics` 成功返回，总耗时约 11.08s，`failed=351,840`，未触发 `invalid connection`；单条查询均在连接 5s 读超时内。
- 真实本地库同窗口同业务下 `TaskFailureTasks` 不再返回 `too many failure tasks`，返回 `count=351,840`（与统计失败数一致）、`list=20` 与完整筛选选项，首页约 5.28s、第二页约 5.58s；单分片 SQL 均在读超时内。
- 现有测试覆盖批次引用游标、分片过滤、全量计数、分页与选项。实际执行计划需单独检查。
- 迁移在无等价索引的临时表上验证可创建索引，在已有等价索引的库上验证判定为已存在并跳过。

上线前仍建议在目标环境完成：

- 对固定数据逐字段比对概览、图表、创建人、明细总数、分页顺序和全部筛选选项。覆盖空业务、默认租户、同时间不同 ID、无错误码、历史时间哨兵和 CMDB 降级。
- 验证 250/251 个批次、50000/50001 个批次与超过 120,000 条失败记录。统计按游标分页与失败聚合分片截断口径完整统计；失败明细按批次游标分页 + 分片流式聚合，不再因行数超限拒绝，`count` 与 `filter_options` 仍覆盖全部基础行。
- 采集相同负载下两个接口 7 天查询 P50/P95、31 天扫描量、超时率、连接池等待和写入延迟，确认达到既定目标后再评估 5.1/5.2 与结构改造；大范围统计与明细耗时随批次数与任务记录数线性增长，必要时评估结果缓存或并发参数调整。
- 发生结果差异、超时增加或写入延迟明显上升时，恢复对应旧查询并停用相关缓存。如后续新增统计索引迁移，可单独回退：`ALTER TABLE task_batches DROP INDEX idx_tb_tenant_biz_status_time`，仅删除确认无其他依赖的索引。

## 9. 线上排序规则核对与调整

核对 `task_records.task_index` 的字符集/排序规则：

```sql
SELECT
  COLUMN_NAME,
  DATA_TYPE,
  CHARACTER_MAXIMUM_LENGTH,
  CHARACTER_SET_NAME,
  COLLATION_NAME,
  IS_NULLABLE,
  COLUMN_DEFAULT
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME = 'task_records'
  AND COLUMN_NAME = 'task_index';

SHOW FULL COLUMNS FROM task_records LIKE 'task_index';
SHOW CREATE TABLE task_records;

SELECT TABLE_SCHEMA, TABLE_NAME, TABLE_COLLATION
FROM information_schema.TABLES
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME = 'task_records';

SELECT @@character_set_database, @@collation_database;
```

本次在隔离 MySQL 8.0.46 使用简化表结构、12,000 个批次和 120,000 条任务记录，分别设置 `task_index` 的两种排序规则。固定 `biz_id=2` 和同一时间窗，对首批、续页（`b.id < 2001`）和明细（250 个批次）分别运行 `EXPLAIN` 后立即运行 `SHOW WARNINGS`。

| 排序规则 | 首批 / 续页 / 明细的任务表访问方式 | 索引 | 每次查找估计行数 | Warning 1739 |
| --- | --- | --- | --- | --- |
| utf8mb4_general_ci | ref / ref / ref | idx_task_index | 10 / 10 / 10 | 无 |
| utf8mb4_unicode_ci | ref / ref / ref | idx_task_index | 9 / 9 / 9 | 无 |

上线前仍需在各目标库使用实际 DAO SQL 和代表性参数复核上述三种计划。检查任务表的 `type`、`key`、`rows` 及排序规则转换警告。

## 10. 明细内存复测

Go 1.25.0 临时测试桩逐行生成 150,000 个不同 ID，每条消息单独分配 1 KiB，全部命中，`limit=20`。扫描前和提取页面后触发 GC，保留聚合器和结果页，比较 `HeapAlloc` 增量。下表为单次本地测量，排除了数据库、网络和载荷回填。

| start | 返回行数 | 弹出前候选键数 | GC 后堆增量 |
| ---: | ---: | ---: | ---: |
| 0 | 20 | 20 | 0.17 MiB |
| 149980 | 20 | 150000 | 5.71 MiB |
| 150000 | 0 | 150000 | 5.74 MiB |

同样的总行数和首页参数下，按 1,000 个批次引用分 4 片，每 1,000 行采样一次。平均分布在 1,000 个批次时，堆增量采样最大值约 8.2 MiB。每片集中到 1 个大批次时约 13.6 MiB。采样受 GC 时机影响，不能作为进程峰值上限。

另在隔离 MySQL 实例用真实 DAO 扫描单批次 121,000 行，每行消息 1 KiB，校验读取数量、业务 ID、消息长度和当前页主键回查。该验证仅覆盖 DAO。
