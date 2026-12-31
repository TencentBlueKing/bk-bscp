/*
 * Tencent is pleased to support the open source community by making Blueking Container Service available.
 * Copyright (C) 2019 THL A29 Limited, a Tencent company. All rights reserved.
 * Licensed under the MIT License (the "License"); you may not use this file except
 * in compliance with the License. You may obtain a copy of the License at
 * http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software distributed under
 * the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dao

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/internal/task"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// 批次 ID 只有十进制数字。让 MySQL 将 ASCII 表达式转换到 task_index 的 Unicode
// 排序规则，避免强制转换索引列，兼容 utf8mb4_general_ci 和 utf8mb4_unicode_ci。
const batchIDExpr = "CAST(b.id AS CHAR CHARACTER SET ascii)"

// TaskRecordFilter 任务记录查询条件。
// 任务记录表由任务框架写入，字段与框架保持一致，此处只做只读查询。
// 人员多选是框架 store 的 ListOption 不具备的能力（其 Creator 为单值），
// 因此统计链路必须直接查询该表。
type TaskRecordFilter struct {
	// TaskIndexType 任务索引类型，统计链路固定为 task_batch，用于排除其它来源的任务
	TaskIndexType string
	// TaskIndexes 任务索引值列表，统计链路传入批次 ID，为空表示不限
	TaskIndexes []string
	// Creators 人员多选，为空表示不限
	Creators []string
	// Statuses 任务状态列表，为空表示不限
	Statuses []string
	// ExcludeStatuses 排除的任务状态列表：用于「除成功与幂等忽略外都算失败」的判定
	ExcludeStatuses []string
	// StartTime / EndTime 按任务执行时间过滤，区间包含语义，见 applyTaskTimeRange
	StartTime *time.Time
	EndTime   *time.Time
}

// TaskRecordBaseFilter 任务记录统计的基础筛选，以任务批次表为驱动表。
// 租户、业务、任务对象与批次终态都落在 task_batches 上，task_records 只按 task_index 被 join，
// 因此不存在批次 ID 的 IN 列表。概览的批次引用与失败明细共用这套条件，保证两者口径一致。
type TaskRecordBaseFilter struct {
	// TenantID 租户 ID，为空表示不限；平台级统计必须传入，否则会跨租户取数
	TenantID string
	// TaskIndexType 任务索引类型，固定 task_batch
	TaskIndexType string
	// TaskObjects 任务对象列表，为空表示不限
	TaskObjects []string
	// BatchStatuses 批次状态列表，为空表示不限
	BatchStatuses []string
	// StartTime / EndTime 按任务时间过滤，区间包含语义，见 applyTaskTimeRange
	StartTime *time.Time
	EndTime   *time.Time
	// Creators 批次创建人，为空表示不限
	Creators []string
	// RecordCreators 任务记录创建人，为空表示不限
	RecordCreators []string
	// BizIDs 业务 ID 列表，为空表示不限
	BizIDs []uint32
	// BatchIDs 批次 ID 列表，为空表示不限；失败明细分页时按批次分片传入
	BatchIDs []uint32
	// ExcludeStatuses 排除的任务状态：用于「除成功与幂等忽略外都算失败」的判定
	ExcludeStatuses []string
}

// TaskRecordTimeFloor 任务记录时间「未写入」的判定上界。
// 任务框架用 time.Unix(0,0) 作为零值哨兵写入 task_records.start / end，按 UTC 落库。
// 旧版可能按本地时区写入，例如 +08:00 写为 1970-01-01 08:00:00，也可能是零日期或 NULL。
// 真实的任务执行时间远晚于 1970，因此不晚于该时刻（含相等）一律按「没有时间」处理：
// 不作为实际执行时间参与比较或输出。
var TaskRecordTimeFloor = time.Date(1970, 1, 2, 0, 0, 0, 0, time.UTC)

// TaskFailureRow 失败明细基础行：只包含筛选与展示所需的轻量列，不含 common_payload。
// 明细的扩展筛选（错误码、失败信息、时间等）在服务层基于这批行计算，
// 因此这里不读取 payload 大字段，命中分页后再单独回填。
// id / created_at 仅用于返回前在内存中按 created_at DESC、id DESC 排序，不返回给调用方。
type TaskFailureRow struct {
	ID        uint64    `gorm:"column:id"`
	CreatedAt time.Time `gorm:"column:created_at"`
	TaskID    string    `gorm:"column:task_id"`
	TaskIndex string    `gorm:"column:task_index"`
	Status    string    `gorm:"column:status"`
	Message   string    `gorm:"column:message"`
	Creator   string    `gorm:"column:creator"`
	Start     time.Time `gorm:"column:start"`
	End       time.Time `gorm:"column:end"`
	BizID     uint32    `gorm:"column:biz_id"`
}

// TaskStatusCount 任务状态计数
type TaskStatusCount struct {
	Status string `gorm:"column:status"`
	Count  int64  `gorm:"column:count"`
}

// TaskRecord 任务记录只读 DAO
type TaskRecord interface {
	// StatusCount 按状态统计任务数，用于概览卡片
	StatusCount(kit *kit.Kit, filter *TaskRecordFilter) (map[string]int64, error)
	// ListForStatistics 查询用于图表聚合的轻量列（不含 payload / common_payload），按创建时间倒序
	ListForStatistics(kit *kit.Kit, filter *TaskRecordFilter, limit int) ([]*task.Record, error)
	// ListForStatisticsUnordered 查询用于图表聚合的轻量列但不排序，用于未超限时的快速聚合
	ListForStatisticsUnordered(kit *kit.Kit, filter *TaskRecordFilter, limit int) ([]*task.Record, error)
	// ListCreators 按任务记录过滤条件查询去重后的非空创建人，不区分任务状态
	ListCreators(kit *kit.Kit, filter *TaskRecordFilter) ([]string, error)
	// ListBatchRefs 查询基础筛选范围内存在任务记录的批次引用（批次 ID / 业务 ID）
	ListBatchRefs(kit *kit.Kit, filter *TaskRecordBaseFilter, limit int) ([]*table.TaskBatch, error)
	// ListBatchRefsPage 按批次 ID 倒序游标分页查询批次引用，cursor 为上一页最后一条批次 ID，0 表示第一页
	ListBatchRefsPage(kit *kit.Kit, filter *TaskRecordBaseFilter, cursor uint32,
		limit int) ([]*table.TaskBatch, error)
	// ListTaskCreators 查询基础筛选范围内全部任务记录的创建人（去重、不区分任务状态）
	ListTaskCreators(kit *kit.Kit, filter *TaskRecordBaseFilter) ([]string, error)
	// ScanFailureRows 逐行消费基础范围内的失败任务，不限制分片总行数。
	ScanFailureRows(kt *kit.Kit, filter *TaskRecordBaseFilter, visit func(*TaskFailureRow)) error
	// ListFailureRowsByIDs 按当前页的记录主键回查明细。
	ListFailureRowsByIDs(kt *kit.Kit, filter *TaskRecordBaseFilter, ids []uint64) ([]*TaskFailureRow, error)
	// ListFailurePayloads 按任务 ID 查询 common_payload，用于明细分页行回填
	ListFailurePayloads(kit *kit.Kit, taskIDs []string) (map[string]string, error)
}

type taskRecordDao struct {
	genQ *gen.Query
}

// taskRecordTable 返回指向 task_records 的查询入口。
// 任务记录表由任务框架维护，没有 gen 模型，这里借 TaskBatch 的 Query 再覆盖表名。
// 软删除条件（`task_records`.`deleted_at` IS NULL）由 GORM 依据模型的 DeletedAt 字段自动追加，
// 不要再手写 deleted_at IS NULL，否则同一条 SQL 里会出现两遍过滤。
func (dao *taskRecordDao) taskRecordTable(kit *kit.Kit) *gorm.DB {
	return dao.genQ.TaskBatch.WithContext(kit.Ctx).UnderlyingDB().WithContext(kit.Ctx).
		Table("task_records")
}

// StatusCount implements TaskRecord.
// 展开后的 SQL 形态（批次 ID 由调用方按分片传入）：
//
//	SELECT status, COUNT(*) AS count FROM `task_records`
//	WHERE task_index_type = 'task_batch'
//	  AND task_index IN ('1001','1002','1003')
//	  AND `task_records`.`deleted_at` IS NULL
//	GROUP BY `status`
func (dao *taskRecordDao) StatusCount(kit *kit.Kit, filter *TaskRecordFilter) (map[string]int64, error) {
	// 聚合结果扫描到自定义结构体时，GORM 不会追加模型的软删除条件（只有 dest 是带 DeletedAt
	// 的模型时才会），这里显式过滤，避免已删除记录被算进总数、与明细口径不一致。
	db := dao.applyFilter(dao.taskRecordTable(kit), filter).
		Where("`task_records`.`deleted_at` IS NULL")

	var rows []TaskStatusCount
	if err := db.Select("status, COUNT(*) AS count").Group("status").Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make(map[string]int64, len(rows))
	for _, row := range rows {
		result[row.Status] = row.Count
	}
	return result, nil
}

// ListForStatistics implements TaskRecord.
// 只返回聚合所需的 task_index / message / creator，不读 payload / common_payload。
// limit <= 0 表示不限，由调用方按批次分片保证单次结果集大小。
// 按创建时间倒序用于超限时取最新记录，常规未超限聚合走 ListForStatisticsUnordered 避免排序。
//
//	SELECT task_index, message, creator
//	FROM `task_records`
//	WHERE task_index_type = 'task_batch'
//	  AND task_index IN ('1001','1002','1003')
//	  AND status NOT IN ('SUCCESS','IGNORED')
//	  AND `task_records`.`deleted_at` IS NULL
//	ORDER BY created_at DESC, id DESC
func (dao *taskRecordDao) ListForStatistics(kit *kit.Kit, filter *TaskRecordFilter,
	limit int) ([]*task.Record, error) {
	return dao.listForStatistics(kit, filter, limit, true)
}

// ListForStatisticsUnordered implements TaskRecord.
// 与 ListForStatistics 查询同样的轻量列但不排序；调用方确认未超出扫描上限后直接聚合，
// 避免为 message 等 text 列做无谓的 filesort。
func (dao *taskRecordDao) ListForStatisticsUnordered(kit *kit.Kit, filter *TaskRecordFilter,
	limit int) ([]*task.Record, error) {
	return dao.listForStatistics(kit, filter, limit, false)
}

func (dao *taskRecordDao) listForStatistics(kit *kit.Kit, filter *TaskRecordFilter,
	limit int, ordered bool) ([]*task.Record, error) {
	db := dao.applyFilter(dao.taskRecordTable(kit), filter)

	records := make([]*task.Record, 0)
	db = db.Select(aggregationColumns)
	if ordered {
		db = db.Order("created_at DESC, id DESC")
	}
	if limit > 0 {
		db = db.Limit(limit)
	}
	if err := db.Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// ListCreators implements TaskRecord.
// 按任务记录过滤条件查询去重后的非空创建人，用于统计响应的 task_creators。
// 统计主链路会按批次分片传入 task_index IN 列表，避免对全部批次做一次大范围 join + DISTINCT。
// 结果扫描到自定义结构体，GORM 不会自动追加软删除条件，这里显式过滤。
func (dao *taskRecordDao) ListCreators(kit *kit.Kit, filter *TaskRecordFilter) ([]string, error) {
	db := dao.applyFilter(dao.taskRecordTable(kit), filter).
		Where("`task_records`.`deleted_at` IS NULL").
		Where("creator <> ''").
		Select("DISTINCT creator")

	var rows []struct {
		Creator string `gorm:"column:creator"`
	}
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.Creator)
	}
	return result, nil
}

// ListBatchRefs implements TaskRecord.
// 返回基础筛选范围内「存在任务记录」的批次引用，结果规模由批次数量决定。
// 存在性判定用 EXISTS 半连接而不是 join + DISTINCT：每个批次命中第一条任务记录即可短路，
// 不必把该批次下所有任务记录都 join 出来再去重，省掉了 DISTINCT 的临时表与收敛代价
// （大时间窗下这条查询会超过连接 readTimeout，驱动直接返回 invalid connection）。
// 展开后的 SQL 形态：
//
//	SELECT b.id, b.biz_id
//	FROM task_batches AS b
//	WHERE b.tenant_id = 'default'
//	  AND b.task_object IN ('process','config_file')
//	  AND b.status IN ('succeed','failed','partly_failed')
//	  AND b.creator IN ('admin')
//	  AND EXISTS (
//	        SELECT 1 FROM task_records AS r
//	        WHERE r.task_index = CAST(b.id AS CHAR CHARACTER SET ascii)
//	          AND r.task_index_type = 'task_batch'
//	          AND r.deleted_at IS NULL
//	          AND <有效起止时间落在窗口内>
//	      )
//	ORDER BY b.id DESC
//	LIMIT ?
func (dao *taskRecordDao) ListBatchRefs(kit *kit.Kit, filter *TaskRecordBaseFilter,
	limit int) ([]*table.TaskBatch, error) {
	return dao.ListBatchRefsPage(kit, filter, 0, limit)
}

// ListBatchRefsPage implements TaskRecord.
// 按批次 ID 倒序游标分页，继续沿用 ListBatchRefs 的 EXISTS 半连接与筛选条件：
//
//	SELECT b.id, b.biz_id FROM task_batches AS b
//	WHERE ... AND EXISTS (...) AND b.id < ?
//	ORDER BY b.id DESC
//	LIMIT ?
//
// cursor 为上一页最后一条批次 ID（0 表示第一页），下一页只取更小的 ID。
// 这样大时间范围内无需一次取回全部批次，也不会因为 OFFSET 深分页反复扫描前面的数据。
func (dao *taskRecordDao) ListBatchRefsPage(kit *kit.Kit, filter *TaskRecordBaseFilter,
	cursor uint32, limit int) ([]*table.TaskBatch, error) {
	db := dao.batchSideQuery(kit, filter).
		Where("EXISTS (?)", dao.taskRecordExistsQuery(kit, filter)).
		Select("b.id, b.biz_id").
		Order("b.id DESC")
	if cursor > 0 {
		db = db.Where("b.id < ?", cursor)
	}
	if limit > 0 {
		db = db.Limit(limit)
	}

	refs := make([]*table.TaskBatch, 0)
	if err := db.Find(&refs).Error; err != nil {
		return nil, err
	}
	return refs, nil
}

// ListTaskCreators implements TaskRecord.
// 返回基础筛选范围内全部任务记录的创建人（去重、不区分任务状态），用于统计接口返回可选人员。
// 展开后的 SQL 形态：
//
//	SELECT DISTINCT r.creator AS creator
//	FROM task_batches AS b
//	JOIN task_records AS r ON r.task_index = CAST(b.id AS CHAR CHARACTER SET ascii) ...
//	WHERE r.deleted_at IS NULL AND r.creator <> '' AND ...
func (dao *taskRecordDao) ListTaskCreators(kit *kit.Kit, filter *TaskRecordBaseFilter) ([]string, error) {
	db := dao.batchTaskQuery(kit, filter).
		Where("r.creator <> ''").
		Select("DISTINCT r.creator AS creator")

	var rows []struct {
		Creator string `gorm:"column:creator"`
	}
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.Creator)
	}
	return result, nil
}

// ScanFailureRows 不在 SQL 中排序 text 列，也不在内存中累积分片结果。
func (dao *taskRecordDao) ScanFailureRows(kt *kit.Kit, filter *TaskRecordBaseFilter,
	visit func(*TaskFailureRow)) error {
	db := dao.batchTaskQuery(kt, filter).Select(failureRowColumns)
	rows, err := db.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row TaskFailureRow
		if err := db.ScanRows(rows, &row); err != nil {
			return err
		}
		visit(&row)
	}
	return rows.Err()
}

// ListFailureRowsByIDs 回查时仍应用租户、业务、人员等基础范围限制。
func (dao *taskRecordDao) ListFailureRowsByIDs(kt *kit.Kit, filter *TaskRecordBaseFilter,
	ids []uint64) ([]*TaskFailureRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []*TaskFailureRow
	err := dao.batchTaskQuery(kt, filter).Select(failureRowColumns).Where("r.id IN ?", ids).Find(&rows).Error
	return rows, err
}

// ListFailurePayloads implements TaskRecord.
// 只在明细分页命中后调用，避免为全量筛选扫描 common_payload（配置快照数 KB~十几 KB）。
// 结果扫描到自定义结构体，GORM 不会自动追加软删除条件，这里显式过滤。
func (dao *taskRecordDao) ListFailurePayloads(kit *kit.Kit, taskIDs []string) (map[string]string, error) {
	result := make(map[string]string, len(taskIDs))
	if len(taskIDs) == 0 {
		return result, nil
	}

	rows := make([]*taskFailurePayload, 0, len(taskIDs))
	err := dao.taskRecordTable(kit).
		Select("task_id, common_payload").
		Where("task_id IN ?", taskIDs).
		Where("`task_records`.`deleted_at` IS NULL").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.TaskID] = row.CommonPayload
	}
	return result, nil
}

// batchSideQuery 构造批次表侧的基础条件：租户、任务对象、批次终态与创建人。
// 批次引用（EXISTS 半连接）与失败明细（join）都先用这套条件收窄批次表。
func (dao *taskRecordDao) batchSideQuery(kit *kit.Kit, filter *TaskRecordBaseFilter) *gorm.DB {
	// Unscoped 关闭 GORM 的软删除注入：这里用 Table 指定了别名，模型自带的软删除条件会
	// 拼到 task_batches 上（该表无 deleted_at 列），记录表的软删除条件改为显式书写。
	db := dao.genQ.TaskBatch.WithContext(kit.Ctx).UnderlyingDB().Unscoped().
		Table("task_batches AS b")
	// 默认租户在历史数据里存在空串与 "default" 两种写法，两者都要匹配。
	switch filter.TenantID {
	case "", constant.DefaultTenantID:
		db = db.Where("b.tenant_id IN ?", []string{"", constant.DefaultTenantID})
	default:
		db = db.Where("b.tenant_id = ?", filter.TenantID)
	}
	if len(filter.TaskObjects) > 0 {
		db = db.Where("b.task_object IN ?", filter.TaskObjects)
	}
	if len(filter.BatchStatuses) > 0 {
		db = db.Where("b.status IN ?", filter.BatchStatuses)
	}
	if len(filter.Creators) > 0 {
		db = db.Where("b.creator IN ?", filter.Creators)
	}
	if len(filter.BizIDs) > 0 {
		db = db.Where("b.biz_id IN ?", filter.BizIDs)
	}
	if len(filter.BatchIDs) > 0 {
		db = db.Where("b.id IN ?", filter.BatchIDs)
	}
	// 批次执行区间预筛：批次的 start_at / end_at 包住其下任务的执行时间，
	// 先用批次起止区间与查询窗口求交，把历史批次挡在 join / EXISTS 之前。
	// 否则统计时间窗只作用在 r 上（CASE 表达式无法走索引），MySQL 必须先把该业务
	// 全部历史批次的 task_records 都 join 出来再过滤，大时间窗下会超过连接 readTimeout，
	// 驱动直接返回 invalid connection。精确时间口径仍由 applyTaskTimeRange 作用在 r 上。
	// end_at 为空（运行中批次或异常数据）不能按区间排除，因此保留 IS NULL 分支。
	if filter.StartTime != nil {
		db = db.Where("(b.end_at IS NULL OR b.end_at >= ?)", *filter.StartTime)
	}
	if filter.EndTime != nil {
		db = db.Where("b.start_at <= ?", *filter.EndTime)
	}
	return db
}

// taskRecordExistsQuery 构造 ListBatchRefs 使用的相关子查询：判断该批次下是否存在命中基础筛选的任务记录。
// 时间条件与失败明细共用 applyTaskTimeRange，保证两个统计接口的时间口径一致。
//
// 租户条件由外层的 task_batches 承担：task_records 没有 tenant_id 列，而 set_tenant_id 回调会
// 按表别名（这里是 r）自动拼出 "r.tenant_id"，查询在真实库上会报 Error 1054 Unknown column。
// 因此子查询必须带上跳过租户过滤的上下文。
func (dao *taskRecordDao) taskRecordExistsQuery(kit *kit.Kit, filter *TaskRecordBaseFilter) *gorm.DB {
	skipTenantCtx := kit.WithSkipTenantFilter().Ctx
	sub := dao.genQ.TaskBatch.WithContext(skipTenantCtx).UnderlyingDB().Unscoped().
		Table("task_records AS r").
		Select("1").
		Where("r.task_index = " + batchIDExpr).
		Where("r.deleted_at IS NULL")
	if filter.TaskIndexType != "" {
		sub = sub.Where("r.task_index_type = ?", filter.TaskIndexType)
	}
	sub = applyTaskTimeRange(sub, "r", filter.StartTime, filter.EndTime)
	if len(filter.RecordCreators) > 0 {
		sub = sub.Where("r.creator IN ?", filter.RecordCreators)
	}
	if len(filter.ExcludeStatuses) > 0 {
		sub = sub.Where("r.status NOT IN ?", filter.ExcludeStatuses)
	}
	return sub
}

// batchTaskQuery 构造「批次表驱动 + 任务记录 join」的基础查询，只服务需要任务记录行的失败明细。
// join 用 CAST(b.id AS CHAR CHARACTER SET ascii)：批次表先按租户、任务对象与批次终态收窄，再由批次主键
// 驱动 task_records，task_index 侧因此能走 idx_task_index，一条 SQL 完成 join。
// 时间窗按 applyTaskTimeRange 约束任务记录的有效起止时间。
// 只需要批次引用时不要走这条 join（见 ListBatchRefs 的 EXISTS 半连接）。
// 展开后的 SQL 形态：
//
//	SELECT r.id, r.created_at, r.task_id, r.task_index, ... , b.biz_id
//	FROM task_batches AS b
//	JOIN task_records AS r
//	  ON r.task_index = CAST(b.id AS CHAR CHARACTER SET ascii)
//	 AND r.task_index_type = 'task_batch'
//	WHERE r.deleted_at IS NULL
//	  AND b.tenant_id = 'default'
//	  AND b.task_object IN ('process','config_file')
//	  AND b.status IN ('succeed','failed','partly_failed')
//	  AND (b.end_at IS NULL OR b.end_at >= <窗口起点>)
//	  AND b.start_at <= <窗口终点>
func (dao *taskRecordDao) batchTaskQuery(kit *kit.Kit, filter *TaskRecordBaseFilter) *gorm.DB {
	joinCond := "JOIN task_records AS r ON r.task_index = " + batchIDExpr
	joinArgs := make([]interface{}, 0, 1)
	if filter.TaskIndexType != "" {
		joinCond += " AND r.task_index_type = ?"
		joinArgs = append(joinArgs, filter.TaskIndexType)
	}

	db := dao.batchSideQuery(kit, filter).
		Joins(joinCond, joinArgs...).
		Where("r.deleted_at IS NULL")
	db = applyTaskTimeRange(db, "r", filter.StartTime, filter.EndTime)
	if len(filter.RecordCreators) > 0 {
		db = db.Where("r.creator IN ?", filter.RecordCreators)
	}
	if len(filter.ExcludeStatuses) > 0 {
		db = db.Where("r.status NOT IN ?", filter.ExcludeStatuses)
	}
	return db
}

// applyTaskTimeRange 要求任务的有效起止时间都落在窗口内。
// 缺少一端时用另一端作为时间点（如未启动的阻断任务用 end），两端都缺失时用创建时间。
// 回退仅用于筛选，明细仍展示实际写入的 start / end。
// 有效性判定必须严格大于 TaskRecordTimeFloor：等于该时刻同样属于「未写入」，
// 否则优先级级联阻断等未执行任务会带着 1970 年的时间参与比较而永远落在窗口外。
func applyTaskTimeRange(db *gorm.DB, tableName string, start, end *time.Time) *gorm.DB {
	startColumn := clause.Column{Table: tableName, Name: "start"}
	endColumn := clause.Column{Table: tableName, Name: "end"}
	createdAt := clause.Column{Table: tableName, Name: "created_at"}
	const effectiveTime = "CASE WHEN ? > ? THEN ? WHEN ? > ? THEN ? ELSE ? END"
	if start != nil {
		db = db.Where(effectiveTime+" >= ?",
			startColumn, TaskRecordTimeFloor, startColumn, endColumn, TaskRecordTimeFloor, endColumn, createdAt, *start)
	}
	if end != nil {
		db = db.Where(effectiveTime+" <= ?",
			endColumn, TaskRecordTimeFloor, endColumn, startColumn, TaskRecordTimeFloor, startColumn, createdAt, *end)
	}
	return db
}

// aggregationColumns 图表聚合所需的最小列集合：只用于算错误码、人员与业务计数。
// 含 message（错误码来源）与 creator，其余列不返回，减少内存占用；
// 刻意不包含 payload / common_payload，后者含配置快照（数 KB~十几 KB）。
const aggregationColumns = "task_index, message, creator"

// failureRowColumns 失败明细基础行所需列，带 join 别名。
// task_index 用于还原批次 ID；id / created_at 只用于内存排序；
// common_payload 不在基础扫描中读取，分页命中后按任务 ID 回填。
// task_name、task_index_type、execution_time 不返回。
const failureRowColumns = "r.id, r.created_at, r.task_id, r.task_index, r.status, r.message, " +
	"r.creator, r.start, r.end, b.biz_id"

// taskFailurePayload 明细分页行回填所需的 common_payload。
type taskFailurePayload struct {
	TaskID        string `gorm:"column:task_id"`
	CommonPayload string `gorm:"column:common_payload"`
}

// applyFilter 应用过滤条件。
// 时间条件与批次引用查询、失败明细共享 applyTaskTimeRange。
func (dao *taskRecordDao) applyFilter(db *gorm.DB, filter *TaskRecordFilter) *gorm.DB {
	if filter == nil {
		return db
	}
	if filter.TaskIndexType != "" {
		db = db.Where("task_index_type = ?", filter.TaskIndexType)
	}
	if len(filter.TaskIndexes) > 0 {
		db = db.Where("task_index IN ?", filter.TaskIndexes)
	}
	if len(filter.Creators) > 0 {
		db = db.Where("creator IN ?", filter.Creators)
	}
	if len(filter.Statuses) > 0 {
		db = db.Where("status IN ?", filter.Statuses)
	}
	if len(filter.ExcludeStatuses) > 0 {
		db = db.Where("status NOT IN ?", filter.ExcludeStatuses)
	}
	return applyTaskTimeRange(db, "task_records", filter.StartTime, filter.EndTime)
}
