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
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// TestFailureDetailQueryJoinByBatch 锁定失败明细的查询形态：
// 批次表做驱动表、join 任务记录表，不能退化成「先取批次 ID 再 IN 回查」，
// 因为批次与任务是一对多，分片 IN 后无法得到跨批次的全局有序分页。
// 时间窗使用任务记录的有效起止时间，不使用批次创建时间。
func TestFailureDetailQueryJoinByBatch(t *testing.T) {
	tx, _ := newDryRunQueryTx(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	query := d.batchTaskQuery(kit.New(), &TaskRecordBaseFilter{
		TenantID:        "default",
		TaskIndexType:   "task_batch",
		TaskObjects:     []string{"process"},
		BatchStatuses:   []string{"failed"},
		StartTime:       &start,
		EndTime:         &end,
		Creators:        []string{"admin"},
		BatchIDs:        []uint32{1001, 1002},
		ExcludeStatuses: []string{"SUCCESS", "IGNORED"},
	})

	var details []*TaskFailureRow
	db := query.Select(failureRowColumns).Order("r.created_at DESC, r.id DESC").Limit(10).
		Find(&details)
	if db.Error != nil {
		t.Fatalf("build failure detail sql failed: %v", db.Error)
	}

	got := db.Statement.SQL.String()
	for _, want := range []string{
		"JOIN task_records AS r ON r.task_index = CAST(b.id AS CHAR CHARACTER SET ascii)" +
			" AND r.task_index_type = ?",
		"r.deleted_at IS NULL",
		"b.tenant_id IN",
		"b.task_object IN",
		"b.status IN",
		"b.creator IN",
		"b.id IN",
		// 批次执行区间预筛：先挡掉时间窗外的历史批次，避免全量历史 task_records 参与 join
		"(b.end_at IS NULL OR b.end_at >= ?)",
		"b.start_at <= ?",
		"r.status NOT IN",
		"b.biz_id",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("sql should contain %q, got: %s", want, got)
		}
	}

	requireTaskTimeRangeSQL(t, got, "r")
	for _, unwanted := range []string{"task_index IN", "b.created_at", "COLLATE"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("sql should not contain %q, got: %s", unwanted, got)
		}
	}
}

// TestApplyTaskTimeRangeFallbacks 校验阻断任务的结束时间会同时接受窗口上下界约束。
func TestApplyTaskTimeRangeFallbacks(t *testing.T) {
	tx, _ := newDryRunQueryTx(t)
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	db := tx.Query.TaskBatch.WithContext(context.Background()).UnderlyingDB().Table("task_records AS r")
	db = applyTaskTimeRange(db, "r", &start, &end)

	var rows []*TaskFailureRow
	db = db.Find(&rows)
	if err := db.Error; err != nil {
		t.Fatalf("build sql failed: %v", err)
	}

	requireTaskTimeRangeSQL(t, db.Statement.SQL.String(), "r")
	want := []any{TaskRecordTimeFloor, TaskRecordTimeFloor, start, TaskRecordTimeFloor, TaskRecordTimeFloor, end}
	if !reflect.DeepEqual(db.Statement.Vars, want) {
		t.Fatalf("sql vars = %v, want %v", db.Statement.Vars, want)
	}
}

func requireTaskTimeRangeSQL(t *testing.T, sql, table string) {
	t.Helper()
	start := "`" + table + "`.`start`"
	end := "`" + table + "`.`end`"
	createdAt := "`" + table + "`.`created_at`"
	// 有效性判定是严格大于：等于 TaskRecordTimeFloor 也按「未写入」处理
	requireSQLContains(t, sql,
		"CASE WHEN "+start+" > ? THEN "+start+" WHEN "+end+" > ? THEN "+end+" ELSE "+createdAt+" END >= ?",
		"CASE WHEN "+end+" > ? THEN "+end+" WHEN "+start+" > ? THEN "+start+" ELSE "+createdAt+" END <= ?",
	)
}

// newDryRunQueryTxWithSQLCapture 在 dry-run 连接上挂 Query 回调捕获最终 SQL。
// ListBatchRefs / ScanFailureRows / StatusCount / ListForStatistics 内部自行执行查询，
// 外部拿不到 *gorm.DB，只能通过回调拿到 Statement.SQL 做形态断言，
// 这样测试断言的是方法实现，而不是测试里复制出来的查询。
func newDryRunQueryTxWithSQLCapture(t *testing.T) (*gen.QueryTx, *[]string) {
	t.Helper()

	tx, _ := newDryRunQueryTx(t)
	queries := make([]string, 0)
	err := tx.Query.TaskBatch.WithContext(context.Background()).UnderlyingDB().
		Callback().Query().After("gorm:query").
		Register("test:capture_sql", func(db *gorm.DB) {
			queries = append(queries, db.Statement.SQL.String())
		})
	if err != nil {
		t.Fatalf("register capture sql callback failed: %v", err)
	}
	err = tx.Query.TaskBatch.WithContext(context.Background()).UnderlyingDB().
		Callback().Row().After("gorm:row").Register("test:capture_rows", func(db *gorm.DB) {
		queries = append(queries, db.Statement.SQL.String())
	})
	if err != nil {
		t.Fatal(err)
	}
	return tx, &queries
}

// latestSQL 返回捕获到的最后一条查询 SQL。
func latestSQL(t *testing.T, queries []string) string {
	t.Helper()
	if len(queries) == 0 {
		t.Fatal("no sql captured")
	}
	return queries[len(queries)-1]
}

// requireSQLContains 断言 SQL 包含全部片段。
func requireSQLContains(t *testing.T, sql string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(sql, want) {
			t.Fatalf("sql should contain %q, got: %s", want, sql)
		}
	}
}

// requireSQLNotContains 断言 SQL 不包含任何片段。
func requireSQLNotContains(t *testing.T, sql string, unwanted ...string) {
	t.Helper()
	for _, item := range unwanted {
		if strings.Contains(sql, item) {
			t.Fatalf("sql should not contain %q, got: %s", item, sql)
		}
	}
}

// TestStatusCountAppliesTaskTimeRange 概览的状态计数必须与批次引用、失败明细同一时间口径：
// 按有效起止时间过滤，且软删除条件不能漏。
func TestStatusCountAppliesTaskTimeRange(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	counts, err := d.StatusCount(kit.New(), &TaskRecordFilter{
		TaskIndexType: "task_batch",
		TaskIndexes:   []string{"1001", "1002"},
		StartTime:     &start,
		EndTime:       &end,
	})
	if err != nil {
		t.Fatalf("build status count sql failed: %v", err)
	}
	if len(counts) != 0 {
		t.Fatalf("dry run should not return rows, got: %v", counts)
	}

	got := latestSQL(t, *queries)
	requireTaskTimeRangeSQL(t, got, "task_records")
	requireSQLContains(t, got,
		"`task_records`.`deleted_at` IS NULL",
		"task_index IN",
		"GROUP BY `status`",
	)
}

// TestListForStatisticsAppliesTaskTimeRange 图表聚合的时间口径必须与状态计数一致：
// 同一时间窗、同一哨兵判定，否则概览的失败数与图表分布会对不上。
func TestListForStatisticsAppliesTaskTimeRange(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	records, err := d.ListForStatistics(kit.New(), &TaskRecordFilter{
		TaskIndexType:   "task_batch",
		TaskIndexes:     []string{"1001"},
		StartTime:       &start,
		EndTime:         &end,
		ExcludeStatuses: []string{"SUCCESS", "IGNORED"},
	}, 10)
	if err != nil {
		t.Fatalf("build statistics sql failed: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("dry run should not return rows, got: %v", records)
	}

	got := latestSQL(t, *queries)
	requireTaskTimeRangeSQL(t, got, "task_records")
	requireSQLContains(t, got,
		"status NOT IN",
		"task_index, message, creator",
		"ORDER BY created_at DESC, id DESC",
	)
}

// TestListForStatisticsUnorderedSkipsOrderBy 常规聚合分片不排序，避免对 message 等
// text 列做 filesort；超限时调用方再走带排序的 ListForStatistics 重查最新记录。
func TestListForStatisticsUnorderedSkipsOrderBy(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	records, err := d.ListForStatisticsUnordered(kit.New(), &TaskRecordFilter{
		TaskIndexType:   "task_batch",
		TaskIndexes:     []string{"1001"},
		StartTime:       &start,
		EndTime:         &end,
		ExcludeStatuses: []string{"SUCCESS", "IGNORED"},
	}, 10)
	if err != nil {
		t.Fatalf("build statistics sql failed: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("dry run should not return rows, got: %v", records)
	}

	got := latestSQL(t, *queries)
	requireTaskTimeRangeSQL(t, got, "task_records")
	requireSQLContains(t, got,
		"status NOT IN",
		"task_index, message, creator",
		"LIMIT",
	)
	requireSQLNotContains(t, got, "ORDER BY")
}

// TestListCreatorsAppliesFilterAndSoftDelete 创建人去重按批次分片直查任务记录表：
// 必须走 task_index IN 与软删除过滤，不能退化成对全部批次做一次 join + DISTINCT。
func TestListCreatorsAppliesFilterAndSoftDelete(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	names, err := d.ListCreators(kit.New(), &TaskRecordFilter{
		TaskIndexType: "task_batch",
		TaskIndexes:   []string{"1001", "1002"},
		StartTime:     &start,
		EndTime:       &end,
	})
	if err != nil {
		t.Fatalf("build creators sql failed: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("dry run should not return rows, got: %v", names)
	}

	got := latestSQL(t, *queries)
	requireTaskTimeRangeSQL(t, got, "task_records")
	requireSQLContains(t, got,
		"DISTINCT creator",
		"`task_records`.`deleted_at` IS NULL",
		"creator <> ''",
		"task_index IN",
	)
	requireSQLNotContains(t, got, "JOIN task_records")
}

// TestListBatchRefsPageUsesIDCursor 批次引用分页必须用批次 ID 游标继续沿用 EXISTS 半连接：
// 第一页（cursor=0）不加 ID 条件，后续页只取 b.id < cursor，避免 OFFSET 深分页重复扫描。
func TestListBatchRefsPageUsesIDCursor(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}
	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	filter := &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
		StartTime:     &start,
		EndTime:       &end,
	}

	if _, err := d.ListBatchRefsPage(kit.New(), filter, 12345, 10000); err != nil {
		t.Fatalf("build batch refs page sql failed: %v", err)
	}
	got := latestSQL(t, *queries)
	requireSQLContains(t, got,
		"EXISTS (SELECT 1 FROM task_records AS r",
		"b.id < ?",
		"ORDER BY b.id DESC",
		"LIMIT",
	)

	if _, err := d.ListBatchRefsPage(kit.New(), filter, 0, 10); err != nil {
		t.Fatalf("build first batch refs page sql failed: %v", err)
	}
	got = latestSQL(t, *queries)
	requireSQLContains(t, got, "EXISTS (SELECT 1 FROM task_records AS r", "ORDER BY b.id DESC", "LIMIT")
	requireSQLNotContains(t, got, "b.id < ?")
}

// TestListBatchRefsUsesExistsSemiJoin 统计的批次引用按批次收敛，且必须用 EXISTS 半连接：
// join + DISTINCT 会把批次下的全部任务记录都取出来再去重，大时间窗下会跑过连接读超时，
// 驱动直接返回 invalid connection。这里直接调用 ListBatchRefs，保证断言覆盖方法实现本身。
func TestListBatchRefsUsesExistsSemiJoin(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	refs, err := d.ListBatchRefs(kit.New(), &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
		TaskObjects:   []string{"process"},
		BatchStatuses: []string{"failed"},
		StartTime:     &start,
		EndTime:       &end,
	}, 10)
	if err != nil {
		t.Fatalf("build batch refs sql failed: %v", err)
	}
	if len(refs) != 0 {
		t.Fatalf("dry run should not return rows, got: %v", refs)
	}

	got := latestSQL(t, *queries)
	requireTaskTimeRangeSQL(t, got, "r")
	requireSQLContains(t, got,
		"SELECT b.id, b.biz_id",
		"FROM task_batches AS b",
		"EXISTS (SELECT 1 FROM task_records AS r",
		"CAST(b.id AS CHAR CHARACTER SET ascii)",
		"ORDER BY b.id DESC",
		"LIMIT",
		// 批次侧条件留在外层，避免把批次表扫全后再由 EXISTS 过滤
		"b.task_object IN",
		"b.status IN",
		// 批次执行区间与窗口求交，数据库可先用批次侧过滤掉窗口外的历史批次
		"(b.end_at IS NULL OR b.end_at >= ?)",
		"b.start_at <= ?",
	)
	// 不再 join + DISTINCT：同一批次命中一条任务记录即可短路
	requireSQLNotContains(t, got, "DISTINCT", "JOIN task_records", "task_index IN", "b.created_at",
		"COLLATE")
}

// TestListBatchRefsExistsSubquerySkipsTenantFilter task_records 没有 tenant_id 列，
// set_tenant_id 回调会按表别名注入 "r.tenant_id"，真实库直接报 Error 1054；
// 租户隔离由外层的 task_batches 承担，EXISTS 子查询必须跳过该回调。
// 这里注册真实回调，避免测试连接未挂回调而漏掉这类只在真实库暴露的问题。
func TestListBatchRefsExistsSubquerySkipsTenantFilter(t *testing.T) {
	// set_tenant_id 回调读取全局配置，先给零值避免未初始化时取不到配置
	cc.SetG(cc.GlobalSettings{})

	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	registerCallbacks(tx.Query.TaskBatch.WithContext(context.Background()).UnderlyingDB())
	d := &taskRecordDao{genQ: tx.Query}

	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()
	if _, err := d.ListBatchRefs(kit.New(), &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
		TaskObjects:   []string{"process"},
		BatchStatuses: []string{"failed"},
		Creators:      []string{"caoqiwen"},
		StartTime:     &start,
		EndTime:       &end,
	}, 10); err != nil {
		t.Fatalf("build batch refs sql failed: %v", err)
	}

	got := latestSQL(t, *queries)
	subIdx := strings.Index(got, "EXISTS (")
	if subIdx < 0 {
		t.Fatalf("sql should contain exists subquery, got: %s", got)
	}
	requireSQLNotContains(t, got[subIdx:], "tenant_id")
	requireSQLContains(t, got[:subIdx], "tenant_id")
}

// TestListBatchRefsWithoutLimit limit <= 0 表示不限：不能生成 LIMIT 子句，
// 否则批次引用会被静默截断，批次上限校验随之失效。
func TestListBatchRefsWithoutLimit(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	if _, err := d.ListBatchRefs(kit.New(), &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
	}, 0); err != nil {
		t.Fatalf("build batch refs sql failed: %v", err)
	}

	got := latestSQL(t, *queries)
	requireSQLContains(t, got, "SELECT b.id, b.biz_id", "EXISTS (SELECT 1 FROM task_records AS r")
	requireSQLNotContains(t, got, "LIMIT", "CASE WHEN")
}

func TestScanFailureRowsUnsorted(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	err := d.ScanFailureRows(kit.New(), &TaskRecordBaseFilter{
		TenantID:        "default",
		TaskIndexType:   "task_batch",
		TaskObjects:     []string{"process"},
		BatchStatuses:   []string{"failed"},
		Creators:        []string{"admin"},
		ExcludeStatuses: []string{"SUCCESS", "IGNORED"},
	}, func(*TaskFailureRow) {})
	if err != gorm.ErrDryRunModeUnsupported {
		t.Fatalf("unexpected dry run result: %v", err)
	}
	got := latestSQL(t, *queries)
	requireSQLContains(t, got,
		"r.id, r.created_at",
		"r.status NOT IN",
		"b.creator IN",
	)
	requireSQLNotContains(t, got, "LIMIT", "ORDER BY", "common_payload", "b.created_at", "r.created_at >=")
	_, err = d.ListFailureRowsByIDs(kit.New(), &TaskRecordBaseFilter{BizIDs: []uint32{2}}, []uint64{5, 6})
	if err != nil {
		t.Fatal(err)
	}
	requireSQLContains(t, latestSQL(t, *queries), "r.id IN", "b.biz_id IN", "r.deleted_at IS NULL")
}

// TestBatchTaskQueryWithoutTimeRange 未传时间窗时不生成任何时间条件，
// 避免空窗口退化成恒假 / 恒真的谓词。
func TestBatchTaskQueryWithoutTimeRange(t *testing.T) {
	tx, _ := newDryRunQueryTx(t)
	d := &taskRecordDao{genQ: tx.Query}

	db := d.batchTaskQuery(kit.New(), &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
	})

	var rows []*TaskFailureRow
	if err := db.Select(failureRowColumns).Find(&rows).Error; err != nil {
		t.Fatalf("build sql failed: %v", err)
	}

	got := db.Statement.SQL.String()
	requireSQLNotContains(t, got, "CASE WHEN", "b.end_at", "b.start_at")
}

// TestStatisticsFiltersByBizAndRecordCreator 统计链路按业务与人员收窄：
// 批次侧同时限制创建人与业务 ID，任务记录侧限制创建人，保证服务层传入的筛选条件生效。
func TestStatisticsFiltersByBizAndRecordCreator(t *testing.T) {
	tx, queries := newDryRunQueryTxWithSQLCapture(t)
	d := &taskRecordDao{genQ: tx.Query}

	if _, err := d.ListBatchRefs(kit.New(), &TaskRecordBaseFilter{
		TenantID:       "default",
		TaskIndexType:  "task_batch",
		Creators:       []string{"alice"},
		RecordCreators: []string{"alice"},
		BizIDs:         []uint32{1, 2},
	}, 10); err != nil {
		t.Fatalf("build batch refs sql failed: %v", err)
	}
	got := latestSQL(t, *queries)
	requireSQLContains(t, got, "b.creator IN", "b.biz_id IN", "r.creator IN")

	if err := d.ScanFailureRows(kit.New(), &TaskRecordBaseFilter{
		TenantID:       "default",
		TaskIndexType:  "task_batch",
		Creators:       []string{"alice"},
		RecordCreators: []string{"alice"},
		BizIDs:         []uint32{2},
	}, func(*TaskFailureRow) {}); err != gorm.ErrDryRunModeUnsupported {
		t.Fatalf("build failure rows sql failed: %v", err)
	}
	got = latestSQL(t, *queries)
	requireSQLContains(t, got, "b.creator IN", "b.biz_id IN", "r.creator IN")

	if _, err := d.ListTaskCreators(kit.New(), &TaskRecordBaseFilter{
		TenantID:      "default",
		TaskIndexType: "task_batch",
		BizIDs:        []uint32{1, 2},
	}); err != nil {
		t.Fatalf("build task creators sql failed: %v", err)
	}
	got = latestSQL(t, *queries)
	requireSQLContains(t, got, "DISTINCT r.creator", "b.biz_id IN", "r.creator <> ''")
	requireSQLNotContains(t, got, "r.status NOT IN")
}
