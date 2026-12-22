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

package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	itypes "github.com/Tencent/bk-bcs/bcs-common/common/task/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/internal/task"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbtb "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/task_batch"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/taskerr"
)

func TestErrorCodeOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    int32
	}{
		{
			name:    "structured bscp error",
			message: taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("script exit failed")).Error(),
			want:    taskerr.CodeProcessMismatch,
		},
		{
			name:    "structured bscp error with original code",
			message: taskerr.New(1015000, taskerr.WithMsg("gse operate failed")).Error(),
			want:    1015000,
		},
		{
			name:    "structured gse error",
			message: taskerr.New(791001, taskerr.WithMsg("request failed")).Error(),
			want:    791001,
		},
		{
			name:    "historical message fallback",
			message: "[Operate STEP]: process operate failed, task_id=t, errorCode=828, errorMsg=dup",
			want:    828,
		},
		{
			name:    "no error code",
			message: "task exec timeout",
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, errorCodeOf(tt.message))
		})
	}
}

func TestErrorCodeKeyOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    string
	}{
		{
			name:    "structured bscp error",
			message: taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("script exit failed")).Error(),
			want:    "4100500",
		},
		{
			name:    "structured gse error",
			message: taskerr.New(791001, taskerr.WithMsg("request failed")).Error(),
			want:    "791001",
		},
		{
			name:    "structured error without code is excluded",
			message: taskerr.New(0).Error(),
			want:    "",
		},
		{
			name:    "historical message with gse code",
			message: "[Operate STEP]: errorCode=828, errorMsg=dup",
			want:    "828",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, errorCodeKeyOf(tt.message))
		})
	}
}

func TestFailedReasonOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    string
	}{
		{
			name: "structured error without cause falls back to msg",
			message: "step ValidateOperateProcess running failed, err=" +
				taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("the register command does not exist")).Error(),
			want: "the register command does not exist",
		},
		{
			name: "structured error with cause keeps cause text",
			message: "step Operate running failed, err=" +
				taskerr.New(1015000, taskerr.WithMsg("wait gse operate task finish failed")).
					WithCause(errors.New("context deadline exceeded")).Error(),
			want: "context deadline exceeded",
		},
		{
			name:    "historical message strips framework prefix",
			message: "step Operate running failed, err=get gse task result failed, timeout",
			want:    "get gse task result failed, timeout",
		},
		{
			name: "retry suffix is converted to readable text",
			message: "step Operate running failed, err=" +
				taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("script execution failed")).Error() + ", retried=1, maxRetries=3",
			want: "script execution failed（已重试 1/3 次）",
		},
		{
			name:    "non step message is kept",
			message: "task exec timeout",
			want:    "task exec timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, failedReasonOf(tt.message))
		})
	}
}

// TestBuildStatisticsOverviewExcludesPending 运行中与未开始不算失败，但仍计入总数，
// 保证 total = success + ignored + failed + running + not_started。
func TestBuildStatisticsOverviewExcludesPending(t *testing.T) {
	counts := map[string]int64{
		itypes.TaskStatusSuccess:    60,
		itypes.TaskStatusIgnored:    5,
		itypes.TaskStatusFailure:    20,
		itypes.TaskStatusTimeout:    5,
		itypes.TaskStatusRevoked:    2,
		itypes.TaskStatusRunning:    6,
		itypes.TaskStatusInit:       1,
		itypes.TaskStatusNotStarted: 1,
	}

	got := buildStatisticsOverview(counts)
	// 失败只含 FAILURE + TIMEOUT + REVOKED
	assert.Equal(t, uint32(27), got.GetFailed())
	assert.Equal(t, uint32(100), got.GetTotal())
	assert.Equal(t, uint32(60), got.GetSuccess())
	assert.Equal(t, uint32(5), got.GetIgnored())
	assert.Equal(t, uint32(7), got.GetRunning())
	assert.Equal(t, uint32(1), got.GetNotStarted())
	assert.InDelta(t, 0.27, got.GetFailureRate(), 1e-6)
}

func TestChunkStrings(t *testing.T) {
	cases := []struct {
		name   string
		values []string
		size   int
		want   int
	}{
		{name: "empty", values: nil, size: 2, want: 0},
		{name: "smaller than chunk", values: []string{"1", "2"}, size: 5, want: 1},
		{name: "exact multiple", values: []string{"1", "2", "3", "4"}, size: 2, want: 2},
		{name: "remainder", values: []string{"1", "2", "3"}, size: 2, want: 2},
		{name: "invalid size falls back to one chunk", values: []string{"1", "2"}, size: 0, want: 1},
	}
	for _, c := range cases {
		chunks := chunkStrings(c.values, c.size)
		if len(chunks) != c.want {
			t.Fatalf("%s: got %d chunks, want %d", c.name, len(chunks), c.want)
		}
		total := 0
		for _, chunk := range chunks {
			total += len(chunk)
		}
		if total != len(c.values) {
			t.Fatalf("%s: lost elements, got %d want %d", c.name, total, len(c.values))
		}
	}
}

// failureRow 构造一条失败明细基础行，便于筛选与选项用例复用。
func failureRow(taskID, creator, status string, bizID uint32, message string,
	start, end time.Time) *dao.TaskFailureRow {
	return &dao.TaskFailureRow{
		TaskID:  taskID,
		Creator: creator,
		Status:  status,
		BizID:   bizID,
		Message: message,
		Start:   start,
		End:     end,
	}
}

// TestBuildFailureSearchParsesOptions 覆盖扩展筛选项的解析：空值忽略、-- 表示无错误码、
// 业务 ID 必须为数字、时间格式非法时报错。
func TestBuildFailureSearchParsesOptions(t *testing.T) {
	kt := kit.New()
	baseStart := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	baseEnd := time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)

	search, err := buildFailureSearch(kt, &pbds.TaskFailureSearch{
		TaskIds:        []string{" t1 ", ""},
		Creators:       []string{"admin"},
		Statuses:       []string{"FAILURE"},
		BizNames:       []string{"bscp"},
		BizIds:         []string{"2"},
		ErrorCodes:     []string{"--", "4100500", " "},
		FailureMessage: "  Timeout  ",
		StartTime:      "2026-11-01 10:00:00",
		EndTime:        "2026-11-02",
	}, baseStart, baseEnd, []string{"admin"})
	assert.NoError(t, err)
	assert.Contains(t, search.taskIDs, "t1")
	assert.NotContains(t, search.taskIDs, "")
	assert.True(t, search.noErrorCode)
	assert.Contains(t, search.errorCodes, "4100500")
	assert.Contains(t, search.bizIDs, uint32(2))
	assert.Equal(t, "timeout", search.failureMessage)
	assert.False(t, search.startTime.dateOnly)
	assert.True(t, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC).Equal(search.startTime.value))
	// 只给日期时上界取当天 23:59:59，保证当天数据不被排除
	assert.True(t, search.endTime.dateOnly)
	assert.True(t, time.Date(2026, 11, 2, 23, 59, 59, 0, time.UTC).Equal(search.endTime.value))

	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{BizIds: []string{"not-a-number"}},
		baseStart, baseEnd, nil)
	assert.Error(t, err)

	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{StartTime: "2026/11/01"},
		baseStart, baseEnd, nil)
	assert.Error(t, err)

	empty, err := buildFailureSearch(kt, nil, baseStart, baseEnd, nil)
	assert.NoError(t, err)
	assert.Empty(t, empty.taskIDs)
}

// TestBuildFailureSearchValidatesBaseRange 扩展的时间与人员必须落在基础范围内（允许相等）。
func TestBuildFailureSearchValidatesBaseRange(t *testing.T) {
	kt := kit.New()
	baseStart := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	baseEnd := time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC)

	// 与基础范围边界相等允许
	_, err := buildFailureSearch(kt, &pbds.TaskFailureSearch{
		StartTime: "2026-11-01 00:00:00",
		EndTime:   "2026-11-30 23:00:00",
	}, baseStart, baseEnd, nil)
	assert.NoError(t, err)

	// 开始时间早于基础范围、结束时间晚于基础范围都拒绝
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{StartTime: "2026-10-31"},
		baseStart, baseEnd, nil)
	assert.Error(t, err)
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{EndTime: "2026-12-01"},
		baseStart, baseEnd, nil)
	assert.Error(t, err)

	// 按天条件只比较日期：范围内任意一天都允许
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{StartTime: "2026-11-30"},
		baseStart, baseEnd, nil)
	assert.NoError(t, err)

	// 人员必须在基础人员范围内
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{Creators: []string{"admin"}},
		baseStart, baseEnd, []string{"admin", "ops"})
	assert.NoError(t, err)
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{Creators: []string{"unknown"}},
		baseStart, baseEnd, []string{"admin"})
	assert.Error(t, err)

	// 基础人员为空表示不限，不做校验
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{Creators: []string{"anyone"}},
		baseStart, baseEnd, nil)
	assert.NoError(t, err)

	// 结束时间早于开始时间
	_, err = buildFailureSearch(kt, &pbds.TaskFailureSearch{
		StartTime: "2026-11-20 10:00:00",
		EndTime:   "2026-11-20 09:00:00",
	}, baseStart, baseEnd, nil)
	assert.Error(t, err)
}

// TestMatchFailureSearch 覆盖维度内 OR、维度间 AND、错误码特殊选项与失败信息模糊匹配。
func TestMatchFailureSearch(t *testing.T) {
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 20, 10, 0, 3, 0, time.UTC)
	rows := []*dao.TaskFailureRow{
		failureRow("t1", "admin", itypes.TaskStatusFailure, 2,
			taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("script exit failed")).Error(), start, end),
		failureRow("t2", "", itypes.TaskStatusTimeout, 3, "task exec timeout", start, time.Time{}),
		failureRow("t3", "admin", itypes.TaskStatusFailure, 2, "task exec timeout",
			start.Add(30*time.Second), end),
	}
	bizNames := map[uint32]string{2: "bscp"}
	baseStart := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	baseEnd := time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)

	newSearch := func(t *testing.T, req *pbds.TaskFailureSearch) *failureSearch {
		t.Helper()
		search, err := buildFailureSearch(kit.New(), req, baseStart, baseEnd, nil)
		assert.NoError(t, err)
		return search
	}

	// 任务 ID 多选内部为 OR
	search := newSearch(t, &pbds.TaskFailureSearch{TaskIds: []string{"t1", "t2"}})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[1], search, bizNames))

	search = newSearch(t, &pbds.TaskFailureSearch{TaskIds: []string{"t2"}})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))

	// 不同维度之间为 AND：任务 ID 命中但状态不命中时不保留
	search = newSearch(t, &pbds.TaskFailureSearch{TaskIds: []string{"t1", "t2"}, Statuses: []string{"TIMEOUT"}})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[1], search, bizNames))

	// 创建人为空时归 "-"
	search = newSearch(t, &pbds.TaskFailureSearch{Creators: []string{"-"}})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[1], search, bizNames))

	// 业务名称与业务 ID 都能命中同一行
	search = newSearch(t, &pbds.TaskFailureSearch{BizNames: []string{"bscp"}})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{BizNames: []string{"2"}})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{BizIds: []string{"3"}})
	assert.True(t, matchFailureSearch(rows[1], search, bizNames))

	// 错误码多选：-- 表示无错误码
	search = newSearch(t, &pbds.TaskFailureSearch{ErrorCodes: []string{"4100500"}})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.False(t, matchFailureSearch(rows[1], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{ErrorCodes: []string{"--"}})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[1], search, bizNames))

	// 失败信息模糊匹配，大小写不敏感
	search = newSearch(t, &pbds.TaskFailureSearch{FailureMessage: "EXIT"})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.False(t, matchFailureSearch(rows[1], search, bizNames))

	// 开始时间是下界（>=）：等于边界也命中，晚于边界的同样命中
	search = newSearch(t, &pbds.TaskFailureSearch{StartTime: "2026-11-20 10:00:00"})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[2], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{StartTime: "2026-11-20 10:00:01"})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	assert.True(t, matchFailureSearch(rows[2], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{StartTime: "2026-11-20 10:01"})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{StartTime: "2026-11-20"})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))

	// 结束时间是上界（<=）：等于边界也命中，超出边界的不命中；结束时间为空的行不命中
	search = newSearch(t, &pbds.TaskFailureSearch{EndTime: "2026-11-20 10:00:03"})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.False(t, matchFailureSearch(rows[1], search, bizNames))
	search = newSearch(t, &pbds.TaskFailureSearch{EndTime: "2026-11-20 10:00:02"})
	assert.False(t, matchFailureSearch(rows[0], search, bizNames))
	// 只给日期时上界取当天 23:59:59
	search = newSearch(t, &pbds.TaskFailureSearch{EndTime: "2026-11-20"})
	assert.True(t, matchFailureSearch(rows[0], search, bizNames))
	assert.False(t, matchFailureSearch(rows[1], search, bizNames))
}

// TestBuildFailureFilterOptions 覆盖选项来源：基础行集去重、排序稳定、
// 错误码固定包含无码选项、业务名缺失时回落业务 ID。
func TestBuildFailureFilterOptions(t *testing.T) {
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	rows := []*dao.TaskFailureRow{
		failureRow("t2", "", itypes.TaskStatusTimeout, 0, "task exec timeout", start, start),
		failureRow("t1", "admin", itypes.TaskStatusFailure, 2,
			taskerr.New(828, taskerr.WithMsg("dup")).Error(), start, start),
		failureRow("t1", "admin", itypes.TaskStatusFailure, 2,
			taskerr.New(taskerr.CodeProcessMismatch, taskerr.WithMsg("mismatch")).Error(), start, start),
	}

	options := buildFailureFilterOptions(rows, map[uint32]string{2: "bscp"})

	assert.Equal(t, []string{"t1", "t2"}, choiceIDs(options.GetTaskIds()))
	assert.Equal(t, []string{"-", "admin"}, choiceIDs(options.GetCreators()))
	assert.Equal(t, []string{itypes.TaskStatusFailure, itypes.TaskStatusTimeout}, choiceIDs(options.GetStatuses()))
	assert.Equal(t, []string{"bscp"}, choiceIDs(options.GetBizNames()))
	assert.Equal(t, []string{"2"}, choiceIDs(options.GetBizIds()))
	// 整秒的时间选项沿用原有 UTC 格式
	assert.Equal(t, []string{"2026-11-20 10:00:00"}, choiceIDs(options.GetStartTimes()))
	assert.Equal(t, []string{"2026-11-20 10:00:00"}, choiceIDs(options.GetEndTimes()))
	// 无错误码固定第一个，其余按错误码数值升序
	assert.Equal(t, []string{"--", "828", "4100500"}, choiceIDs(options.GetErrorCodes()))
	assert.Equal(t, "bscp", options.GetBizIds()[0].GetName())
}

func TestFailureTimeOptionsRoundTrip(t *testing.T) {
	start := time.Date(2026, 11, 20, 18, 0, 0, 100_000_000, time.FixedZone("UTC+8", 8*60*60))
	end := start.Add(400 * time.Millisecond)
	row := failureRow("t1", "admin", itypes.TaskStatusFailure, 1, "failed", start, end)

	options := buildFailureFilterOptions([]*dao.TaskFailureRow{row}, nil)
	require.Equal(t, []string{"2026-11-20 10:00:00.1"}, choiceIDs(options.GetStartTimes()))
	require.Equal(t, []string{"2026-11-20 10:00:00.5"}, choiceIDs(options.GetEndTimes()))

	search, err := buildFailureSearch(kit.New(), &pbds.TaskFailureSearch{
		StartTime: options.GetStartTimes()[0].GetId(),
		EndTime:   options.GetEndTimes()[0].GetId(),
	}, start, end, nil)
	require.NoError(t, err)
	assert.True(t, matchFailureSearch(row, search, nil))

	later := *row
	later.End = end.Add(time.Millisecond)
	assert.False(t, matchFailureSearch(&later, search, nil))
}

// TestBuildFailureFilterOptionsCapsTaskIDs 任务 ID 选项只保留最新的 maxFailureTaskIDOptions 个，
// 避免大范围查询把响应撑到 gRPC 接收上限以上。
func TestBuildFailureFilterOptionsCapsTaskIDs(t *testing.T) {
	rows := make([]*dao.TaskFailureRow, 0, maxFailureTaskIDOptions+100)
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	for i := 0; i < maxFailureTaskIDOptions+100; i++ {
		rows = append(rows, failureRow(fmt.Sprintf("t%05d", i), "admin", itypes.TaskStatusFailure, 1,
			"failed", start, start))
	}

	options := buildFailureFilterOptions(rows, nil)
	assert.Len(t, options.GetTaskIds(), maxFailureTaskIDOptions)
	// 行按 created_at 倒序，取到的是最新的一批，排序后首项为 t00000
	assert.Equal(t, "t00000", options.GetTaskIds()[0].GetId())
	assert.Equal(t, fmt.Sprintf("t%05d", maxFailureTaskIDOptions-1), options.GetTaskIds()[maxFailureTaskIDOptions-1].GetId())
}

// TestBuildFailureFilterOptionsCapsTimeOptions 时间选项只保留最新的 maxFailureTimeOptions 个，
// 避免大范围查询把响应撑到 gRPC 接收上限以上。
func TestBuildFailureFilterOptionsCapsTimeOptions(t *testing.T) {
	total := maxFailureTimeOptions + 100
	rows := make([]*dao.TaskFailureRow, 0, total)
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	for i := 0; i < total; i++ {
		at := start.Add(time.Duration(i) * time.Second)
		rows = append(rows, failureRow(fmt.Sprintf("t%05d", i), "admin", itypes.TaskStatusFailure, 1,
			"failed", at, at))
	}

	options := buildFailureFilterOptions(rows, nil)
	assert.Len(t, options.GetStartTimes(), maxFailureTimeOptions)
	// 选项按时间升序截断，保留最新的尾部
	latest := start.Add(time.Duration(total-1) * time.Second).Format(failureTimeLayout)
	assert.Equal(t, latest, options.GetStartTimes()[maxFailureTimeOptions-1].GetId())
}

// TestBuildFailureFilterOptionsFallsBackToBizID 业务名映射失败时，业务名称选项回落为业务 ID。
func TestBuildFailureFilterOptionsFallsBackToBizID(t *testing.T) {
	row := failureRow("t1", "admin", itypes.TaskStatusFailure, 9, "failed", time.Time{}, time.Time{})
	options := buildFailureFilterOptions([]*dao.TaskFailureRow{row}, nil)

	assert.Equal(t, []string{"9"}, choiceIDs(options.GetBizNames()))
	assert.Equal(t, []string{"9"}, choiceIDs(options.GetBizIds()))
	assert.Empty(t, options.GetStartTimes())
	assert.Empty(t, options.GetEndTimes())
}

// TestPageFailureRows 覆盖内存分页边界。
func TestPageFailureRows(t *testing.T) {
	rows := []*dao.TaskFailureRow{{TaskID: "t1"}, {TaskID: "t2"}, {TaskID: "t3"}}

	assert.Len(t, pageFailureRows(rows, 0, 2), 2)
	assert.Equal(t, "t3", pageFailureRows(rows, 2, 2)[0].TaskID)
	assert.Empty(t, pageFailureRows(rows, 3, 2))
	assert.Len(t, pageFailureRows(rows, 1, 100), 2)
	assert.Empty(t, pageFailureRows(nil, 0, 10))
}

// TestBuildStatisticsTimeRangeDefault 未传时间范围时默认最近 7 天；
// 只传一端时补齐另一端；跨度超过 31 天直接拒绝。
func TestBuildStatisticsTimeRangeDefault(t *testing.T) {
	kt := kit.New()

	start, end, err := buildStatisticsTimeRange(kt, "", "")
	assert.NoError(t, err)
	assert.InDelta(t, defaultStatisticsRange.Seconds(), end.Sub(*start).Seconds(), 1)
	assert.False(t, end.After(time.Now()))

	// 只传起点：终点补到当前时间，跨度 1 天
	from := time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	start, end, err = buildStatisticsTimeRange(kt, from, "")
	assert.NoError(t, err)
	assert.InDelta(t, (24 * time.Hour).Seconds(), end.Sub(*start).Seconds(), 60)

	// 跨度超过 31 天
	_, _, err = buildStatisticsTimeRange(kt,
		time.Now().AddDate(0, 0, -40).UTC().Format(time.RFC3339),
		time.Now().UTC().Format(time.RFC3339))
	assert.Error(t, err)
}

// TestBuildStatisticsTimeRangeBoundaries 只传终点时起点回补到 31 天前；
// 终点早于起点直接拒绝，避免生成恒空的时间窗。
func TestBuildStatisticsTimeRangeBoundaries(t *testing.T) {
	kt := kit.New()

	start, end, err := buildStatisticsTimeRange(kt, "", time.Now().UTC().Format(time.RFC3339))
	assert.NoError(t, err)
	assert.InDelta(t, maxStatisticsRange.Seconds(), end.Sub(*start).Seconds(), 60)

	_, _, err = buildStatisticsTimeRange(kt,
		time.Now().UTC().Format(time.RFC3339),
		time.Now().Add(-time.Hour).UTC().Format(time.RFC3339))
	assert.Error(t, err)
}

// TestTaskTimeUnset 任务框架用 time.Unix(0,0) 当零值哨兵，按 +08:00 落库即
// 1970-01-01 08:00:00；历史数据还可能是零日期或 NULL（扫描回 Go 零值）。
// 这些值都表示「时间没有写入」，不能当成真实执行时间参与比较或展示。
// 恰好等于 TaskRecordTimeFloor 的边界值同样按未写入处理，与 DAO 侧 SQL 的严格大于判定一致。
func TestTaskTimeUnset(t *testing.T) {
	assert.True(t, taskTimeUnset(time.Time{}))
	assert.True(t, taskTimeUnset(time.Unix(0, 0)))
	assert.True(t, taskTimeUnset(time.Unix(0, 0).UTC()))
	assert.True(t, taskTimeUnset(time.Date(1970, 1, 1, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))))
	assert.True(t, taskTimeUnset(dao.TaskRecordTimeFloor))
	assert.False(t, taskTimeUnset(dao.TaskRecordTimeFloor.Add(time.Second)))
	assert.False(t, taskTimeUnset(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)))
}

// TestBuildFailureFilterOptionsSkipsUnsetTime start 为哨兵值或恰好等于 TaskRecordTimeFloor 的任务
// 不产出 1970 时间选项，显式的时间筛选也不会把它当成真实开始时间命中。
func TestBuildFailureFilterOptionsSkipsUnsetTime(t *testing.T) {
	sentinel := time.Unix(0, 0)
	floor := dao.TaskRecordTimeFloor
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	rows := []*dao.TaskFailureRow{
		failureRow("t1", "admin", itypes.TaskStatusFailure, 2, "blocked", sentinel, start),
		failureRow("t2", "admin", itypes.TaskStatusFailure, 2, "blocked", floor, floor),
	}

	options := buildFailureFilterOptions(rows, nil)
	assert.Empty(t, options.GetStartTimes())
	assert.Equal(t, []string{"2026-11-20 10:00:00"}, choiceIDs(options.GetEndTimes()))

	search, err := buildFailureSearch(kit.New(), &pbds.TaskFailureSearch{StartTime: "2026-11-01"},
		time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC), nil)
	assert.NoError(t, err)
	assert.False(t, matchFailureSearch(rows[0], search, nil))
	assert.False(t, matchFailureSearch(rows[1], search, nil))
}

// choiceIDs 提取选项 ID 列表，用于断言选项内容与顺序。
func choiceIDs(choices []*pbtb.Choice) []string {
	ids := make([]string, 0, len(choices))
	for _, choice := range choices {
		ids = append(ids, choice.GetId())
	}
	return ids
}

// fakeTaskRecord 是统计链路 TaskRecord DAO 的假实现：记录调用次数与入参，
// 用于断言「人员未选择不下发查询」「概览与图表同一时间窗」「上限校验」等无法靠纯函数测试覆盖的行为。
type fakeTaskRecord struct {
	statusCounts map[string]int64

	statusCountCalls   int
	statusCountFilters []*dao.TaskRecordFilter
	listStatFilters    []*dao.TaskRecordFilter
	listStatLimits     []int
	batchRefsCalls     int
	batchRefsLimits    []int
	batchRefsFilters   []*dao.TaskRecordBaseFilter
	taskCreatorFilters []*dao.TaskRecordBaseFilter
	taskCreatorsFn     func() ([]string, error)
	failureRowLimits   []int
	failureRowFilters  []*dao.TaskRecordBaseFilter

	batchRefsFn   func(limit int) ([]*table.TaskBatch, error)
	failureRowsFn func(limit int) ([]*dao.TaskFailureRow, error)
}

var _ dao.TaskRecord = (*fakeTaskRecord)(nil)

// StatusCount 记录状态计数的入参，返回预置计数。
func (f *fakeTaskRecord) StatusCount(_ *kit.Kit, filter *dao.TaskRecordFilter) (map[string]int64, error) {
	f.statusCountCalls++
	f.statusCountFilters = append(f.statusCountFilters, filter)
	if f.statusCounts == nil {
		return map[string]int64{}, nil
	}
	return f.statusCounts, nil
}

// ListForStatistics 记录图表聚合的入参与 limit，返回空记录集（服务层只关心口径与上限）。
func (f *fakeTaskRecord) ListForStatistics(_ *kit.Kit, filter *dao.TaskRecordFilter, limit int) (
	[]*task.Record, error) {
	f.listStatFilters = append(f.listStatFilters, filter)
	f.listStatLimits = append(f.listStatLimits, limit)
	return nil, nil
}

// ListBatchRefs 默认返回一个批次引用，使统计主流程可以继续往下走。
func (f *fakeTaskRecord) ListBatchRefs(_ *kit.Kit, filter *dao.TaskRecordBaseFilter, limit int) (
	[]*table.TaskBatch, error) {
	f.batchRefsCalls++
	f.batchRefsLimits = append(f.batchRefsLimits, limit)
	f.batchRefsFilters = append(f.batchRefsFilters, filter)
	if f.batchRefsFn != nil {
		return f.batchRefsFn(limit)
	}
	return []*table.TaskBatch{{ID: 1, Attachment: &table.TaskBatchAttachment{BizID: 2}}}, nil
}

// ListTaskCreators 记录统计范围内全部任务创建人的过滤条件。
func (f *fakeTaskRecord) ListTaskCreators(_ *kit.Kit, filter *dao.TaskRecordBaseFilter) ([]string, error) {
	f.taskCreatorFilters = append(f.taskCreatorFilters, filter)
	if f.taskCreatorsFn != nil {
		return f.taskCreatorsFn()
	}
	return nil, nil
}

// ListFailureRows 记录明细基础扫描的 limit 与过滤条件，默认返回空结果集。
func (f *fakeTaskRecord) ListFailureRows(_ *kit.Kit, filter *dao.TaskRecordBaseFilter, limit int) (
	[]*dao.TaskFailureRow, error) {
	f.failureRowLimits = append(f.failureRowLimits, limit)
	f.failureRowFilters = append(f.failureRowFilters, filter)
	if f.failureRowsFn != nil {
		return f.failureRowsFn(limit)
	}
	return nil, nil
}

// ListFailurePayloads 用于明细分页回填，本层测试不涉及。
func (f *fakeTaskRecord) ListFailurePayloads(_ *kit.Kit, _ []string) (map[string]string, error) {
	return map[string]string{}, nil
}

// fakeDaoSet 只覆写 TaskRecord()，其余 dao.Set 方法通过内嵌接口留空。
type fakeDaoSet struct {
	dao.Set
	record *fakeTaskRecord
}

// TaskRecord 返回统计链路使用的假 DAO。
func (f *fakeDaoSet) TaskRecord() dao.TaskRecord { return f.record }

// statisticsTestCtx 构造带 gRPC 元数据的 ctx：kit.FromGrpcContext 读不到 metadata 时会打告警日志，
// 这里补一份空 metadata，让测试输出保持干净。
func statisticsTestCtx() context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.MD{})
}

// newStatisticsTestService 构造只注入 TaskRecord 假实现的服务实例。
// 统计链路用到的 cmdb 为空时按空映射降级，无需额外桩。
func newStatisticsTestService(record *fakeTaskRecord) *Service {
	return &Service{dao: &fakeDaoSet{record: record}}
}

// TestTaskStatisticsAppliesBizAndCreators 业务与授权人员过滤需同时下推到批次引用、
// 状态计数与图表聚合，避免只过滤批次而漏掉任务记录维度的越权数据。
func TestTaskStatisticsAppliesBizAndCreators(t *testing.T) {
	record := &fakeTaskRecord{}
	_, err := newStatisticsTestService(record).TaskStatistics(statisticsTestCtx(), &pbds.TaskStatisticsReq{
		Creators: []string{"alice"},
		BizIds:   []uint32{1, 2},
	})
	assert.NoError(t, err)

	if !assert.Len(t, record.batchRefsFilters, 1) || !assert.Len(t, record.statusCountFilters, 1) ||
		!assert.Len(t, record.listStatFilters, 1) {
		return
	}
	assert.Equal(t, []uint32{1, 2}, record.batchRefsFilters[0].BizIDs)
	assert.Equal(t, []string{"alice"}, record.batchRefsFilters[0].Creators)
	assert.Equal(t, []string{"alice"}, record.batchRefsFilters[0].RecordCreators)
	assert.Equal(t, []string{"alice"}, record.statusCountFilters[0].Creators)
	assert.Equal(t, []string{"alice"}, record.listStatFilters[0].Creators)
	if assert.Len(t, record.taskCreatorFilters, 1) {
		assert.Equal(t, []uint32{1, 2}, record.taskCreatorFilters[0].BizIDs)
		assert.Empty(t, record.taskCreatorFilters[0].Creators)
		assert.Empty(t, record.taskCreatorFilters[0].RecordCreators)
	}
}

// TestTaskStatisticsBizEmptyCreatorsQueriesAll 按业务统计时人员为空表示不过滤人员，
// 仍需查询全部任务并返回任务创建人列表。
func TestTaskStatisticsBizEmptyCreatorsQueriesAll(t *testing.T) {
	record := &fakeTaskRecord{
		taskCreatorsFn: func() ([]string, error) {
			return []string{"bob", "alice", "bob", " "}, nil
		},
	}
	resp, err := newStatisticsTestService(record).TaskStatistics(statisticsTestCtx(), &pbds.TaskStatisticsReq{
		BizIds: []uint32{1, 2},
	})
	assert.NoError(t, err)
	assert.Equal(t, 1, record.batchRefsCalls)
	assert.NotEmpty(t, record.statusCountFilters)
	assert.NotEmpty(t, record.listStatFilters)
	assert.Equal(t, []string{"alice", "bob"}, resp.GetTaskCreators())
}

// TestTaskFailureTasksBizEmptyCreatorsQueriesAll 失败明细按业务筛选时人员为空同样不过滤人员。
func TestTaskFailureTasksBizEmptyCreatorsQueriesAll(t *testing.T) {
	record := &fakeTaskRecord{}
	_, err := newStatisticsTestService(record).TaskFailureTasks(statisticsTestCtx(),
		&pbds.TaskFailureTasksReq{BizIds: []uint32{2}})
	assert.NoError(t, err)
	assert.Len(t, record.failureRowFilters, 1)
}

// TestTaskFailureTasksAppliesBizAndCreators 失败明细的基础范围同步下推业务与人员过滤。
func TestTaskFailureTasksAppliesBizAndCreators(t *testing.T) {
	record := &fakeTaskRecord{}
	_, err := newStatisticsTestService(record).TaskFailureTasks(statisticsTestCtx(),
		&pbds.TaskFailureTasksReq{
			Creators: []string{"alice"},
			BizIds:   []uint32{2},
		})
	assert.NoError(t, err)

	if !assert.Len(t, record.failureRowFilters, 1) {
		return
	}
	assert.Equal(t, []uint32{2}, record.failureRowFilters[0].BizIDs)
	assert.Equal(t, []string{"alice"}, record.failureRowFilters[0].Creators)
	assert.Equal(t, []string{"alice"}, record.failureRowFilters[0].RecordCreators)
}

// TestTaskStatisticsBizRequiredSkipsQuery 未选择业务时直接返回空结果，不下发任何查询，
// 即使传了人员也不会返回人员列表。
func TestTaskStatisticsBizRequiredSkipsQuery(t *testing.T) {
	record := &fakeTaskRecord{}
	resp, err := newStatisticsTestService(record).TaskStatistics(statisticsTestCtx(),
		&pbds.TaskStatisticsReq{Creators: []string{"admin"}})
	assert.NoError(t, err)

	assert.Equal(t, 0, record.batchRefsCalls)
	assert.Equal(t, 0, record.statusCountCalls)
	assert.Empty(t, record.listStatLimits)
	assert.Empty(t, record.failureRowLimits)
	assert.Empty(t, record.taskCreatorFilters)

	if assert.NotNil(t, resp.GetOverview()) {
		assert.EqualValues(t, 0, resp.GetOverview().GetTotal())
	}
	// 三张图表返回空切片而不是 nil，与「有数据但无失败」时的结构一致
	assert.NotNil(t, resp.GetErrorCodes())
	assert.NotNil(t, resp.GetCreators())
	assert.NotNil(t, resp.GetBusinesses())
	assert.Empty(t, resp.GetTaskCreators())
}

// TestTaskStatisticsBatchLimitExceeded 批次超过上限时返回 InvalidParameter，要求调用方收窄时间范围。
func TestTaskStatisticsBatchLimitExceeded(t *testing.T) {
	record := &fakeTaskRecord{
		batchRefsFn: func(limit int) ([]*table.TaskBatch, error) {
			return make([]*table.TaskBatch, limit), nil
		},
	}

	_, err := newStatisticsTestService(record).TaskStatistics(statisticsTestCtx(),
		&pbds.TaskStatisticsReq{Creators: []string{"admin"}, BizIds: []uint32{1}})

	var bscpErr *errf.ErrorF
	if assert.ErrorAs(t, err, &bscpErr) {
		assert.EqualValues(t, errf.InvalidParameter, bscpErr.Code)
	}
	assert.Equal(t, maxStatisticsBatches+1, record.batchRefsLimits[0])
}

// TestTaskStatisticsTimeRangeConsistent 概览计数与图表聚合是两次独立查询，
// 必须使用同一时间窗，否则概览失败数与图表分布会对不上。
func TestTaskStatisticsTimeRangeConsistent(t *testing.T) {
	record := &fakeTaskRecord{statusCounts: map[string]int64{itypes.TaskStatusSuccess: 3}}
	_, err := newStatisticsTestService(record).TaskStatistics(statisticsTestCtx(), &pbds.TaskStatisticsReq{
		TimeRangeStart: "2026-11-18T00:00:00+08:00",
		TimeRangeEnd:   "2026-11-25T00:00:00+08:00",
		Creators:       []string{"admin"},
		BizIds:         []uint32{1},
	})
	assert.NoError(t, err)

	if !assert.Len(t, record.statusCountFilters, 1) || !assert.Len(t, record.listStatFilters, 1) {
		return
	}
	statusFilter := record.statusCountFilters[0]
	statFilter := record.listStatFilters[0]
	if statusFilter.StartTime == nil || statusFilter.EndTime == nil ||
		statFilter.StartTime == nil || statFilter.EndTime == nil {
		t.Fatalf("time range should be applied to both queries, status: %+v, statistics: %+v",
			statusFilter, statFilter)
	}
	assert.True(t, statusFilter.StartTime.Equal(*statFilter.StartTime))
	assert.True(t, statusFilter.EndTime.Equal(*statFilter.EndTime))
	// 单批扫描上限一并锁定，避免聚合静默少算
	assert.Equal(t, statisticsFailureRowLimit, record.listStatLimits[0])
}

// TestTaskFailureTasksBizRequiredSkipsQuery 未选择业务时明细接口同样不下发查询。
func TestTaskFailureTasksBizRequiredSkipsQuery(t *testing.T) {
	record := &fakeTaskRecord{}
	resp, err := newStatisticsTestService(record).TaskFailureTasks(statisticsTestCtx(),
		&pbds.TaskFailureTasksReq{Creators: []string{"admin"}})
	assert.NoError(t, err)

	assert.Empty(t, record.failureRowLimits)
	assert.EqualValues(t, 0, resp.GetCount())
	assert.Empty(t, resp.GetList())
}

// TestTaskFailureTasksRowLimitExceeded 基础行数超过扫描上限时返回 InvalidParameter，
// 不能静默截断，否则总数与筛选选项都会不完整。
func TestTaskFailureTasksRowLimitExceeded(t *testing.T) {
	record := &fakeTaskRecord{
		failureRowsFn: func(limit int) ([]*dao.TaskFailureRow, error) {
			return make([]*dao.TaskFailureRow, limit), nil
		},
	}

	_, err := newStatisticsTestService(record).TaskFailureTasks(statisticsTestCtx(),
		&pbds.TaskFailureTasksReq{Creators: []string{"admin"}, BizIds: []uint32{1}})

	var bscpErr *errf.ErrorF
	if assert.ErrorAs(t, err, &bscpErr) {
		assert.EqualValues(t, errf.InvalidParameter, bscpErr.Code)
	}
	assert.Equal(t, maxFailureTaskRows+1, record.failureRowLimits[0])
}

// TestTaskFailureTasksReturnsPage 明细在内存中分页：count 是筛选后的全量，
// list 只返回当前页；未开始任务的 start 是框架哨兵值，不能当真实时间输出。
func TestTaskFailureTasksReturnsPage(t *testing.T) {
	sentinel := time.Unix(0, 0)
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	rows := []*dao.TaskFailureRow{
		failureRow("t1", "admin", itypes.TaskStatusFailure, 2, "boom", sentinel, start),
		failureRow("t2", "admin", itypes.TaskStatusFailure, 2, "boom", start, start),
		failureRow("t3", "admin", itypes.TaskStatusFailure, 2, "boom", start, start),
	}
	record := &fakeTaskRecord{
		failureRowsFn: func(int) ([]*dao.TaskFailureRow, error) { return rows, nil },
	}

	resp, err := newStatisticsTestService(record).TaskFailureTasks(statisticsTestCtx(),
		&pbds.TaskFailureTasksReq{Creators: []string{"admin"}, BizIds: []uint32{2}, Limit: 2})
	assert.NoError(t, err)

	assert.EqualValues(t, len(rows), resp.GetCount())
	if assert.Len(t, resp.GetList(), 2) {
		assert.Nil(t, resp.GetList()[0].GetStart())
		assert.NotNil(t, resp.GetList()[0].GetEnd())
	}
}
