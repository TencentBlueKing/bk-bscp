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
	"container/heap"
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	itypes "github.com/Tencent/bk-bcs/bcs-common/common/task/types"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbtb "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/task_batch"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/taskerr"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

const (
	// statisticsBatchChunk 单次 IN 查询携带的批次 ID 数量，避免 SQL 过长。
	statisticsBatchChunk = 250
	// statisticsStatusBatchChunk 状态计数分片的批次数量。
	// 状态计数只返回分组聚合结果、不占大内存，放宽到 1000 减少 SQL 往返；
	// 10000 个批次时状态计数从 40 条 SQL 降到 10 条。
	statisticsStatusBatchChunk = 1000
	// statisticsBatchPageSize 批次引用按 ID 游标分页的每页数量。
	// 每页只保留批次 ID 与业务 ID，10,000 条引用内存很小；相比逐条批次页查询，
	// 可减少大时间范围下的批次引用 SQL 往返。
	statisticsBatchPageSize = 10000
	// statisticsQueryConcurrency 单次统计请求内并发执行的分片查询上限，
	// 避免大范围统计同时占用过多数据库连接与内存。
	statisticsQueryConcurrency = 4
	// errorCodeTopN 错误码分布 Top N，其余归"其他"
	errorCodeTopN = 10
	// creatorTopN 人员分布 Top N，与原型一致固定为 3
	creatorTopN = 3
	// bizTopN 业务分布 Top N，与原型一致固定为 5
	bizTopN = 5
	// failedReasonMaxLen 失败原因展示长度上限，避免超长 message 撑爆页面
	failedReasonMaxLen = 500
	// defaultStatisticsRange 未传时间范围时的默认窗口
	defaultStatisticsRange = 7 * 24 * time.Hour
	// maxStatisticsRange 单次统计允许的最大时间跨度
	maxStatisticsRange = 31 * 24 * time.Hour
	// taskIndexTypeBatch 任务记录按批次索引，统计只取这类记录
	taskIndexTypeBatch = "task_batch"
	// maxStatisticsCreators 人员筛选允许的最大人数，超出直接拒绝，避免 IN 列表过长
	maxStatisticsCreators = 500
	// statisticsFailureRowLimit 单批（statisticsBatchChunk 个批次）失败记录的最大扫描行数，
	// 超出时截断并记录日志。按 250 个批次、每批 400 条任务记录估算，单批最多 10 万行，
	// 这里留 20% 余量取 12 万，单批内存峰值约 60~85MB。
	statisticsFailureRowLimit = 120000
	// defaultFailureTaskLimit 失败明细默认分页条数
	defaultFailureTaskLimit = 20
	// failureNoErrorCodeOption 错误码筛选中表示「无错误码」的特殊选项
	failureNoErrorCodeOption = "--"
	// failureTimeLayout 时间筛选使用的秒级格式（UTC）
	failureTimeLayout = "2006-01-02 15:04:05"
	// failureTimeOptionLayout 保留已写入的小数秒，保证选项回传时仍能命中对应任务。
	failureTimeOptionLayout = failureTimeLayout + ".999999999"
	// failureMinuteLayout 时间筛选精确到分钟时使用的格式
	failureMinuteLayout = "2006-01-02 15:04"
	// failureHourLayout 时间筛选精确到小时时使用的格式
	failureHourLayout = "2006-01-02 15"
	// failureDateLayout 时间筛选精确到天时使用的格式
	failureDateLayout = "2006-01-02"
	// maxFailureTaskIDOptions 任务 ID 选项数量上限。
	// 时间范围最长 31 天，失败任务可达数万，逐条返回会让响应撑爆 gRPC 默认 4MB 接收上限，
	// 前端也无法渲染，因此只返回最新的 N 个任务 ID。
	maxFailureTaskIDOptions = 500
	// maxFailureTimeOptions 开始/结束时间选项数量上限。
	// 时间选项几乎逐任务唯一，因此只保留最新的 N 个以限制响应体积。
	maxFailureTimeOptions = 500
)

// nonFailedStatuses 不算失败的任务状态：成功、幂等忽略，以及尚未结束的 INIT / RUNNING / NOT_STARTED。
// 统计范围虽已限定终态批次，历史数据仍可能残留未收敛的任务，这些任务既不算成功也不算失败，
// 在概览里通过 running / not_started 单独展示，失败明细也不会出现它们。
// 其余状态（FAILURE / TIMEOUT / REVOKED）一律计入失败。
var nonFailedStatuses = []string{
	itypes.TaskStatusSuccess,
	itypes.TaskStatusIgnored,
	itypes.TaskStatusInit,
	itypes.TaskStatusRunning,
	itypes.TaskStatusNotStarted,
}

// finishedBatchStatuses 参与统计的批次状态：只统计已终态的批次，
// 避免运行中的任务被按「非成功即失败」计入，导致失败数随查询时刻跳变。
var finishedBatchStatuses = []string{
	string(table.TaskBatchStatusSucceed),
	string(table.TaskBatchStatusFailed),
	string(table.TaskBatchStatusPartlyFailed),
}

// statisticsTaskObjects 参与统计的任务对象：进程操作与配置文件下发。
var statisticsTaskObjects = []string{
	string(table.TaskObjectProcess),
	string(table.TaskObjectConfigFile),
}

var (
	// errorCodeRegexp 兼容改造前历史数据：从自由文本中提取 errorCode= 错误码。
	// 新数据优先走 [BSCP-ERR] 结构化段，见 errorCodeOf。
	errorCodeRegexp = regexp.MustCompile(`errorCode=(-?\d+)`)
)

// TaskStatistics implements pbds.DataServer.
// 概览与三个图表一次扫描完成：它们都依赖失败任务的 message 解析结果，
// 拆成多次查询会让同一批数据被重复扫描，并因两次查询之间落库的新任务导致数字对不上。
//
// 筛选口径：业务必选，时间范围决定统计范围，人员可选（为空时不限人员）；
// 业务为空时返回空结果，避免默认把整个租户的任务拉出来。
func (s *Service) TaskStatistics(ctx context.Context, req *pbds.TaskStatisticsReq) (*pbds.TaskStatisticsResp,
	error) {
	kt := kit.FromGrpcContext(ctx)

	start, end, err := buildStatisticsTimeRange(kt, req.TimeRangeStart, req.TimeRangeEnd)
	if err != nil {
		return nil, err
	}

	// 业务必选：未选择业务时不下发任何查询，直接返回空概览。
	if len(req.GetBizIds()) == 0 {
		return emptyStatisticsResp(), nil
	}

	if len(req.GetCreators()) > maxStatisticsCreators {
		return nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(kt, "creators cannot exceed %d", maxStatisticsCreators))
	}

	batchFilter := statisticsTaskBaseFilter(kt, req.GetCreators(), req.GetBizIds(), start, end)
	firstPage, err := s.listStatisticsBatchRefsPage(kt, batchFilter, 0)
	if err != nil {
		return nil, err
	}
	// 人员筛选项必须基于「业务 + 时间范围」的全部任务生成，不能叠加本次请求的 creators，
	// 否则选中某个人员后，下拉列表中其他可选人员会消失。
	// 未选人员时统计范围与筛选范围一致，可直接复用同一次扫描结果；已选人员时需单独汇总。
	collectTaskCreators := len(req.GetCreators()) == 0
	if len(firstPage) == 0 {
		// 时间窗内没有符合条件的批次时直接返回空结果，避免退化成全表扫描
		resp := emptyStatisticsResp()
		if !collectTaskCreators {
			taskCreators, creatorErr := s.collectStatisticsTaskCreators(kt, req.GetBizIds(), start, end)
			if creatorErr != nil {
				return nil, creatorErr
			}
			resp.TaskCreators = taskCreators
		}
		return resp, nil
	}

	agg, err := s.collectStatistics(kt, req.GetCreators(), start, end, batchFilter, firstPage,
		collectTaskCreators)
	if err != nil {
		return nil, err
	}

	bizNameMap := s.listBizNames(kt, agg.businesses)

	var taskCreators []string
	if collectTaskCreators {
		taskCreators = make([]string, 0, len(agg.taskCreatorSet))
		for name := range agg.taskCreatorSet {
			taskCreators = append(taskCreators, name)
		}
		sort.Strings(taskCreators)
	} else {
		taskCreators, err = s.collectStatisticsTaskCreators(kt, req.GetBizIds(), start, end)
		if err != nil {
			return nil, err
		}
	}

	return &pbds.TaskStatisticsResp{
		Overview:     buildStatisticsOverview(agg.statusCounts),
		ErrorCodes:   buildChartItems(agg.errorCodes, errorCodeTopN),
		Creators:     buildChartItems(agg.creators, creatorTopN),
		Businesses:   buildChartItemsUint32(agg.businesses, bizTopN, bizNameMap),
		TaskCreators: taskCreators,
	}, nil
}

// statisticsAggregate 保存 TaskStatistics 并发扫描后的聚合结果。
type statisticsAggregate struct {
	statusCounts   map[string]int64
	errorCodes     map[string]uint32
	creators       map[string]uint32
	businesses     map[uint32]uint32
	taskCreatorSet map[string]struct{}
}

// collectStatistics 按批次引用分页扫描任务记录，分片查询并发执行并汇总统计结果。
// 状态计数与失败聚合互不依赖，并行执行以缩短数据库等待；聚合更新仍由互斥锁串行化。
func (s *Service) collectStatistics(kt *kit.Kit, creators []string, start, end *time.Time,
	batchFilter *dao.TaskRecordBaseFilter, firstPage []*table.TaskBatch,
	collectTaskCreators bool) (*statisticsAggregate, error) {
	agg := &statisticsAggregate{
		statusCounts:   make(map[string]int64),
		errorCodes:     make(map[string]uint32),
		creators:       make(map[string]uint32),
		businesses:     make(map[uint32]uint32),
		taskCreatorSet: make(map[string]struct{}),
	}
	var mu sync.Mutex

	err := s.runStatisticsPages(kt, batchFilter, firstPage, func(kt *kit.Kit, g *errgroup.Group, page []*table.TaskBatch) {
		gCtx := kt.Ctx
		// 状态计数与任务创建人去重按同一分片查询，避免对全部批次做一次大范围 join + DISTINCT
		for _, refChunk := range chunkTaskBatches(page, statisticsStatusBatchChunk) {
			if gCtx.Err() != nil {
				break
			}
			chunk := refChunk
			g.Go(func() error {
				if cancelErr := gCtx.Err(); cancelErr != nil {
					return cancelErr
				}
				counts, names, queryErr := s.countStatisticsStatusChunk(kt, chunk, creators, start, end,
					collectTaskCreators)
				if queryErr != nil {
					return queryErr
				}
				mu.Lock()
				for status, count := range counts {
					agg.statusCounts[status] += count
				}
				for _, name := range names {
					agg.taskCreatorSet[name] = struct{}{}
				}
				mu.Unlock()
				return nil
			})
		}

		// 失败聚合按批次引用分片，聚合后只保留计数，不保留任务记录
		for _, refChunk := range chunkTaskBatches(page, statisticsBatchChunk) {
			if gCtx.Err() != nil {
				break
			}
			chunk := refChunk
			g.Go(func() error {
				if cancelErr := gCtx.Err(); cancelErr != nil {
					return cancelErr
				}
				codes, creatorCounts, businessCounts, queryErr := s.aggregateFailureChunk(
					kt, chunk, creators, start, end)
				if queryErr != nil {
					return queryErr
				}
				mu.Lock()
				for code, count := range codes {
					agg.errorCodes[code] += count
				}
				for creator, count := range creatorCounts {
					agg.creators[creator] += count
				}
				for bizID, count := range businessCounts {
					agg.businesses[bizID] += count
				}
				mu.Unlock()
				return nil
			})
		}
	})
	if err != nil {
		return nil, err
	}
	return agg, nil
}

// runStatisticsPages 让游标查询和各分片共享取消信号。游标先失败时保留其错误，
// 分片先失败时由 Wait 返回触发取消的分片错误。
func (s *Service) runStatisticsPages(kt *kit.Kit, filter *dao.TaskRecordBaseFilter, page []*table.TaskBatch,
	schedule func(*kit.Kit, *errgroup.Group, []*table.TaskBatch)) error {
	ctx, cancel := context.WithCancel(kt.Ctx)
	defer cancel()
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(statisticsQueryConcurrency)
	groupKit := kt.Clone()
	groupKit.Ctx = gCtx
	var pageErr error
	for gCtx.Err() == nil && len(page) > 0 {
		schedule(groupKit, g, page)
		if gCtx.Err() != nil || len(page) < statisticsBatchPageSize {
			break
		}
		cursor := page[len(page)-1].ID
		if cursor == 0 {
			break
		}
		next, err := s.listStatisticsBatchRefsPage(groupKit, filter, cursor)
		if err != nil {
			if gCtx.Err() == nil {
				pageErr = err
				cancel()
			}
			break
		}
		page = next
	}
	err := g.Wait()
	if pageErr != nil {
		return pageErr
	}
	if err != nil {
		return err
	}
	return kt.Ctx.Err()
}

// countStatisticsStatusChunk 统计一个批次分片的状态计数与任务创建人。
func (s *Service) countStatisticsStatusChunk(kt *kit.Kit, chunk []*table.TaskBatch, creators []string,
	start, end *time.Time, collectTaskCreators bool) (map[string]int64, []string, error) {
	indexes := batchIndexes(chunk)
	counts, err := s.countStatisticsStatuses(kt, indexes, creators, start, end)
	if err != nil {
		logs.Errorf("count task status failed, err: %v, rid: %s", err, kt.Rid)
		return nil, nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kt, "count task status failed, err: %v", err))
	}
	if !collectTaskCreators {
		// 人员筛选开启时批次范围已被收窄，任务创建人改由不含人员条件的范围单独汇总
		return counts, nil, nil
	}
	names, err := s.listStatisticsTaskCreators(kt, indexes, start, end)
	if err != nil {
		logs.Errorf("list task creators failed, err: %v, rid: %s", err, kt.Rid)
		return nil, nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kt, "list task creators failed, err: %v", err))
	}
	return counts, names, nil
}

// aggregateFailureChunk 聚合一个批次分片的失败任务分布。
func (s *Service) aggregateFailureChunk(kt *kit.Kit, chunk []*table.TaskBatch, creators []string,
	start, end *time.Time) (map[string]uint32, map[string]uint32, map[uint32]uint32, error) {
	codes, creatorCounts, businessCounts, err := s.aggregateStatisticsFailures(
		kt, chunk, creators, start, end)
	if err != nil {
		logs.Errorf("list failed task for statistics failed, err: %v, rid: %s", err, kt.Rid)
		return nil, nil, nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kt, "list failed task for statistics failed, err: %v", err))
	}
	return codes, creatorCounts, businessCounts, nil
}

// TaskFailureTasks implements pbds.DataServer.
// 筛选分两层：
//  1. 基础范围（time_range_start/time_range_end + creators）在 SQL 侧收敛，同时决定 filter_options；
//     time_range_start / time_range_end 约束任务记录的有效起止时间，缺失时按 DAO 规则回退；
//  2. 扩展筛选（任务 ID、状态、业务、时间、错误码、失败信息）在内存中按行计算——
//     错误码与失败原因需要解析 message，无法下推到 SQL；且 filter_options 必须基于
//     基础范围生成（选择某个维度后其他维度不能收缩），因此首轮扫描全部基础行。
//
// 基础失败行不再一次性加载：批次引用按 ID 游标分页，页内按批次分片（statisticsBatchChunk）
// 并发查询失败行，用互斥锁顺序送入流式聚合器，累计筛选选项、扩展筛选命中数与
// 分页排序键（created_at DESC、id DESC）。仅当前页回查明细及 common_payload。
//
// 筛选口径与 TaskStatistics 一致：业务必选，时间范围决定范围，人员可选；
// 业务为空时返回空结果。
func (s *Service) TaskFailureTasks(ctx context.Context, req *pbds.TaskFailureTasksReq) (*pbds.TaskFailureTasksResp, error) {
	kt := kit.FromGrpcContext(ctx)

	start, end, err := buildStatisticsTimeRange(kt, req.GetTimeRangeStart(), req.GetTimeRangeEnd())
	if err != nil {
		return nil, err
	}

	// 业务必选：未选择业务时返回空结果（含空的 filter_options），不下发查询
	if len(req.GetBizIds()) == 0 {
		return &pbds.TaskFailureTasksResp{}, nil
	}

	if len(req.GetCreators()) > maxStatisticsCreators {
		return nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(kt, "creators cannot exceed %d", maxStatisticsCreators))
	}

	search, err := buildFailureSearch(kt, req.GetSearch(), *start, *end, req.GetCreators())
	if err != nil {
		return nil, err
	}

	limit := req.GetLimit()
	if limit == 0 {
		limit = defaultFailureTaskLimit
	}
	opt := &types.BasePage{Start: req.GetStart(), Limit: uint(limit)}
	if err = opt.Validate(types.DefaultPageOption); err != nil {
		return nil, errf.Errorf(errf.InvalidParameter, "%s", i18n.T(kt, "validate page parameters failed, err: %v", err))
	}

	baseFilter := &dao.TaskRecordBaseFilter{
		TenantID:        kt.TenantID,
		TaskIndexType:   taskIndexTypeBatch,
		TaskObjects:     statisticsTaskObjects,
		BatchStatuses:   finishedBatchStatuses,
		StartTime:       start,
		EndTime:         end,
		Creators:        req.GetCreators(),
		RecordCreators:  req.GetCreators(),
		BizIDs:          req.GetBizIds(),
		ExcludeStatuses: nonFailedStatuses,
	}

	// 不再一次性拉取全部失败行：按批次 ID 游标分页读取批次引用，页内再按批次分片并发查询失败行，
	// 流式累计筛选选项、扩展筛选命中数和分页排序键，避免单条 SQL 超时与全量行内存膨胀。
	pageRefs, err := s.listStatisticsBatchRefsPage(kt, baseFilter, 0)
	if err != nil {
		return nil, err
	}

	bizNameMap := make(map[uint32]string)
	if len(pageRefs) > 0 {
		bizIDs := make(map[uint32]uint32, len(req.GetBizIds()))
		for _, bizID := range req.GetBizIds() {
			bizIDs[bizID] = bizID
		}
		bizNameMap = s.listBizNames(kt, bizIDs)
	}

	aggregate, err := s.scanFailureTasks(kt, baseFilter, search, bizNameMap, opt, pageRefs)
	if err != nil {
		return nil, err
	}

	page, err := s.failurePageRows(kt, baseFilter, aggregate.pageIDs())
	if err != nil {
		return nil, err
	}
	list, err := s.buildFailureTaskItems(kt, page, bizNameMap)
	if err != nil {
		return nil, err
	}

	return &pbds.TaskFailureTasksResp{
		Count:         uint32(aggregate.matched),
		List:          list,
		FilterOptions: aggregate.filterOptions(bizNameMap),
	}, nil
}

// failurePageWindow 限制单次扫描保留的排序键数量，20 万个键约 6.1 MiB。
const failurePageWindow = 200000

// scanFailureTasks 超深分页按排序键分窗口推进，只有首轮收集选项、计算总数。
// 越界空页无需再次扫描。重复扫描延用统计接口的最终一致性语义。
func (s *Service) scanFailureTasks(kt *kit.Kit, baseFilter *dao.TaskRecordBaseFilter,
	search *failureSearch, bizNameMap map[uint32]string, opt *types.BasePage,
	pageRefs []*table.TaskBatch) (*failureRowAggregator, error) {
	aggregate := newFailureRowAggregator(opt.Start, opt.Limit)
	var aggregateMu sync.Mutex
	schedule := func(kt *kit.Kit, g *errgroup.Group, pageRefs []*table.TaskBatch) {
		gCtx := kt.Ctx
		for _, refChunk := range chunkTaskBatches(pageRefs, statisticsBatchChunk) {
			if gCtx.Err() != nil {
				break
			}
			chunk := refChunk
			g.Go(func() error {
				if cancelErr := gCtx.Err(); cancelErr != nil {
					return cancelErr
				}
				batchIDs := make([]uint32, 0, len(chunk))
				for _, ref := range chunk {
					batchIDs = append(batchIDs, ref.ID)
				}
				chunkFilter := *baseFilter
				chunkFilter.BatchIDs = batchIDs
				queryErr := s.dao.TaskRecord().ScanFailureRows(kt, &chunkFilter, func(row *dao.TaskFailureRow) {
					aggregateMu.Lock()
					aggregate.addRow(row, search, bizNameMap)
					aggregateMu.Unlock()
				})
				if queryErr != nil {
					logs.Errorf("list failed task detail failed, err: %v, rid: %s", queryErr, kt.Rid)
					return errf.Errorf(errf.DBOpFailed, "%s",
						i18n.T(kt, "list failed task detail failed, err: %v", queryErr))
				}
				return nil
			})
		}
	}
	for {
		if err := s.runStatisticsPages(kt, baseFilter, pageRefs, schedule); err != nil {
			return nil, err
		}
		if uint64(opt.Start) >= uint64(aggregate.matched) || aggregate.start < failurePageWindow ||
			aggregate.pageRows.Len() < failurePageWindow {
			return aggregate, nil
		}
		boundary := aggregate.pageRows.rows[0]
		aggregate.before = &boundary
		aggregate.start -= failurePageWindow
		aggregate.pageRows.rows = aggregate.pageRows.rows[:0]
		aggregate.pageRows.limit = failureHeapLimit(aggregate.start, opt.Limit)
	}
}

// failurePageRows 仅回查当前页，并按堆选出的顺序恢复 SQL IN 的无序结果。
func (s *Service) failurePageRows(kt *kit.Kit, filter *dao.TaskRecordBaseFilter,
	ids []uint64) ([]*dao.TaskFailureRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.dao.TaskRecord().ListFailureRowsByIDs(kt, filter, ids)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kt, "list failed task detail failed, err: %v", err))
	}
	byID := make(map[uint64]*dao.TaskFailureRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	page := make([]*dao.TaskFailureRow, 0, len(ids))
	for _, id := range ids {
		if row := byID[id]; row != nil {
			page = append(page, row)
		}
	}
	return page, nil
}

// failureSearch 失败明细扩展筛选条件（解析态）。
// 同一维度内为 OR 关系，不同维度之间为 AND 关系，空维度不参与过滤。
type failureSearch struct {
	taskIDs        map[string]struct{}
	creators       map[string]struct{}
	statuses       map[string]struct{}
	bizNames       map[string]struct{}
	bizIDs         map[uint32]struct{}
	startTime      *failureTimeFilter
	endTime        *failureTimeFilter
	errorCodes     map[string]struct{}
	noErrorCode    bool
	failureMessage string
}

// failureTimeFilter 单个时间边界条件，与 TimeRangeStart/TimeRangeEnd 一样是区间语义：
// start_time 是任务开始时间的下界（>=），end_time 是任务结束时间的上界（<=）。
// 入参只给到某一段（如只给日期）时，下界取该段起点、上界取该段末尾。
type failureTimeFilter struct {
	value    time.Time
	dateOnly bool
}

// buildFailureSearch 解析扩展筛选条件，入参为空时返回空条件（不过滤任何行）。
// 扩展的时间与人员必须落在基础筛选范围（time range + creators）内，允许与边界相等，
// 避免出现「扩展条件选了一条基础范围外的数据，结果却为空」的歧义。
func buildFailureSearch(kt *kit.Kit, search *pbds.TaskFailureSearch, start, end time.Time,
	creators []string) (*failureSearch, error) {
	result := &failureSearch{
		taskIDs:        stringSet(search.GetTaskIds()),
		creators:       stringSet(search.GetCreators()),
		statuses:       stringSet(search.GetStatuses()),
		bizNames:       stringSet(search.GetBizNames()),
		bizIDs:         make(map[uint32]struct{}),
		errorCodes:     make(map[string]struct{}),
		failureMessage: strings.ToLower(strings.TrimSpace(search.GetFailureMessage())),
	}

	if err := validateFailureCreators(kt, result.creators, creators); err != nil {
		return nil, err
	}

	for _, code := range search.GetErrorCodes() {
		code = strings.TrimSpace(code)
		switch code {
		case "":
			continue
		case failureNoErrorCodeOption:
			result.noErrorCode = true
		default:
			result.errorCodes[code] = struct{}{}
		}
	}

	for _, id := range search.GetBizIds() {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		parsed, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			return nil, errf.Errorf(errf.InvalidParameter, "%s", i18n.T(kt, "invalid biz_id: %s", id))
		}
		result.bizIDs[uint32(parsed)] = struct{}{}
	}

	var err error
	if search.GetStartTime() != "" {
		if result.startTime, err = parseFailureTimeFilter(kt, search.GetStartTime(), "start_time", false); err != nil {
			return nil, err
		}
		if !result.startTime.withinBaseRange(start, end) {
			return nil, errf.Errorf(errf.InvalidParameter, "%s",
				i18n.T(kt, "start_time must be within the time range, range end: %s",
					end.UTC().Format(failureTimeLayout)))
		}
	}
	if search.GetEndTime() != "" {
		if result.endTime, err = parseFailureTimeFilter(kt, search.GetEndTime(), "end_time", true); err != nil {
			return nil, err
		}
		if !result.endTime.withinBaseRange(start, end) {
			return nil, errf.Errorf(errf.InvalidParameter, "%s",
				i18n.T(kt, "end_time must be within the time range, range start: %s",
					start.UTC().Format(failureTimeLayout)))
		}
	}
	if result.startTime != nil && result.endTime != nil && result.startTime.value.After(result.endTime.value) {
		return nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(kt, "end_time must not be earlier than start_time"))
	}

	return result, nil
}

// validateFailureCreators 校验扩展人员必须包含在基础筛选人员内。
// 基础人员为空时表示不限人员，这里保持宽松不做校验；
// 空创建人与 "-" 视为同一取值（与明细展示口径一致）。
func validateFailureCreators(kt *kit.Kit, searchCreators map[string]struct{}, baseCreators []string) error {
	if len(searchCreators) == 0 || len(baseCreators) == 0 {
		return nil
	}

	allowed := make(map[string]struct{}, len(baseCreators))
	for _, creator := range baseCreators {
		allowed[failureCreatorOf(strings.TrimSpace(creator))] = struct{}{}
	}

	invalid := make([]string, 0)
	for creator := range searchCreators {
		if _, ok := allowed[failureCreatorOf(creator)]; !ok {
			invalid = append(invalid, creator)
		}
	}
	if len(invalid) == 0 {
		return nil
	}
	sort.Strings(invalid)
	return errf.Errorf(errf.InvalidParameter, "%s",
		i18n.T(kt, "creators must be within the base filter range: %s", strings.Join(invalid, ",")))
}

// parseFailureTimeFilter 解析单个时间边界条件：
// 支持 yyyy-MM-dd、yyyy-MM-dd HH、yyyy-MM-dd HH:mm、yyyy-MM-dd HH:mm:ss（可带小数秒）与 RFC3339。
// upper 为 true（end_time）时取入参精度的末尾，例如只给日期取当天 23:59:59，
// 避免「结束时间 = 2026-11-20」把当天数据全部排除。
func parseFailureTimeFilter(kt *kit.Kit, value, fieldName string, upper bool) (*failureTimeFilter, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{
		failureDateLayout, failureHourLayout, failureMinuteLayout, failureTimeLayout, time.RFC3339,
	} {
		parsed, err := time.Parse(layout, value)
		if err != nil {
			continue
		}
		utc := parsed.UTC()
		if upper {
			utc = endOfTimePeriod(utc, layout)
		}
		return &failureTimeFilter{value: utc, dateOnly: layout == failureDateLayout}, nil
	}
	return nil, errf.Errorf(errf.InvalidParameter, "%s",
		i18n.T(kt, "invalid %s format: %s", fieldName, value))
}

// endOfTimePeriod 返回入参精度对应区间的最后一秒。
func endOfTimePeriod(utc time.Time, layout string) time.Time {
	switch layout {
	case failureDateLayout:
		return utc.AddDate(0, 0, 1).Add(-time.Second)
	case failureHourLayout:
		return utc.Add(time.Hour - time.Second)
	case failureMinuteLayout:
		return utc.Add(time.Minute - time.Second)
	default:
		return utc
	}
}

// taskTimeUnset 判断任务记录的时间是否为「未写入」。
// start / end 的零值哨兵与历史零日期、NULL 统一按 dao.TaskRecordTimeFloor 判定。
// 等于该时刻同样按未写入处理，与 DAO 侧 SQL 的严格大于判定保持一致。
func taskTimeUnset(value time.Time) bool {
	return !value.After(dao.TaskRecordTimeFloor)
}

// matchLower 下界匹配：值必须不早于下界；没有开始时间的行不命中开始时间筛选。
func (f *failureTimeFilter) matchLower(value time.Time) bool {
	if f == nil {
		return true
	}
	if taskTimeUnset(value) {
		return false
	}
	return !value.Before(f.value)
}

// matchUpper 上界匹配：值必须不晚于上界；没有结束时间的行不命中结束时间筛选。
func (f *failureTimeFilter) matchUpper(value time.Time) bool {
	if f == nil {
		return true
	}
	if taskTimeUnset(value) {
		return false
	}
	return !value.After(f.value)
}

// withinBaseRange 判断时间条件是否落在基础时间范围内，允许与边界相等。
// 只给日期时与基础范围按日期比较，避免「选的当天有数据、但当天 00:00 早于范围内起点」被误拒。
func (f *failureTimeFilter) withinBaseRange(start, end time.Time) bool {
	if f.dateOnly {
		day := f.value.UTC().Format(failureDateLayout)
		return day >= start.UTC().Format(failureDateLayout) && day <= end.UTC().Format(failureDateLayout)
	}
	return !f.value.Before(start) && !f.value.After(end)
}

// matchFailureSearch 判断单行是否命中扩展筛选条件。
func matchFailureSearch(row *dao.TaskFailureRow, search *failureSearch, bizNames map[uint32]string) bool {
	if len(search.taskIDs) > 0 {
		if _, ok := search.taskIDs[row.TaskID]; !ok {
			return false
		}
	}
	if len(search.creators) > 0 {
		if _, ok := search.creators[failureCreatorOf(row.Creator)]; !ok {
			return false
		}
	}
	if len(search.statuses) > 0 {
		if _, ok := search.statuses[row.Status]; !ok {
			return false
		}
	}
	if len(search.bizIDs) > 0 {
		if _, ok := search.bizIDs[row.BizID]; !ok {
			return false
		}
	}
	if len(search.bizNames) > 0 {
		matched := false
		for _, name := range failureBizNameCandidates(row.BizID, bizNames) {
			if _, ok := search.bizNames[name]; ok {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if !search.startTime.matchLower(row.Start) {
		return false
	}
	if !search.endTime.matchUpper(row.End) {
		return false
	}
	if len(search.errorCodes) > 0 || search.noErrorCode {
		code := errorCodeKeyOf(row.Message)
		if code == "" {
			if !search.noErrorCode {
				return false
			}
		} else if _, ok := search.errorCodes[code]; !ok {
			return false
		}
	}
	if search.failureMessage != "" {
		if !strings.Contains(strings.ToLower(failedReasonOf(row.Message)), search.failureMessage) {
			return false
		}
	}
	return true
}

// buildFailureTaskItems 组装当前页明细。common_payload 只对本页任务回填，避免全量扫描大字段。
func (s *Service) buildFailureTaskItems(kt *kit.Kit, rows []*dao.TaskFailureRow,
	bizNames map[uint32]string) ([]*pbtb.FailureTaskItem, error) {
	taskIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		taskIDs = append(taskIDs, row.TaskID)
	}

	payloads, err := s.dao.TaskRecord().ListFailurePayloads(kt, taskIDs)
	if err != nil {
		logs.Errorf("list failed task payload failed, err: %v, rid: %s", err, kt.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kt, "list failed task payload failed, err: %v", err))
	}

	list := make([]*pbtb.FailureTaskItem, 0, len(rows))
	for _, row := range rows {
		item := &pbtb.FailureTaskItem{
			TaskId:       row.TaskID,
			Creator:      row.Creator,
			CcProcessId:  ccProcessIDOf(payloads[row.TaskID]),
			Status:       row.Status,
			ErrorCode:    errorCodeOf(row.Message),
			FailedReason: failedReasonOf(row.Message),
			BizId:        row.BizID,
			BizName:      bizNames[row.BizID],
			BatchId:      batchIDOf(row.TaskIndex),
		}
		// 未开始 / 未结束的任务时间字段是框架哨兵值，不能当作真实时间输出
		if !taskTimeUnset(row.Start) {
			item.Start = timestamppb.New(row.Start.UTC())
		}
		if !taskTimeUnset(row.End) {
			item.End = timestamppb.New(row.End.UTC())
		}
		list = append(list, item)
	}
	return list, nil
}

// failureRowOrder 用于失败明细的全局倒序（created_at DESC, id DESC）比较。
type failureRowOrder struct {
	createdAt time.Time
	rowID     uint64
}

func failureRowOrderOf(row *dao.TaskFailureRow) failureRowOrder {
	return failureRowOrder{createdAt: row.CreatedAt, rowID: row.ID}
}

func failureRowOrderBefore(a, b failureRowOrder) bool {
	if !a.createdAt.Equal(b.createdAt) {
		return a.createdAt.Before(b.createdAt)
	}
	return a.rowID < b.rowID
}

func failureRowOrderNewer(a, b failureRowOrder) bool {
	return failureRowOrderBefore(b, a)
}

// failurePageHeap 只保存创建时间和主键，避免持有消息正文。
// 堆顶为当前保留行中最旧的一条（created_at、id 最小），便于新行替换或丢弃。
type failurePageHeap struct {
	limit int
	rows  []failureRowOrder
}

func (h failurePageHeap) Len() int { return len(h.rows) }

func (h failurePageHeap) Less(i, j int) bool {
	return failureRowOrderBefore(h.rows[i], h.rows[j])
}

func (h failurePageHeap) Swap(i, j int) { h.rows[i], h.rows[j] = h.rows[j], h.rows[i] }

func (h *failurePageHeap) Push(x any) {
	h.rows = append(h.rows, x.(failureRowOrder))
}

func (h *failurePageHeap) Pop() any {
	old := h.rows
	n := len(old)
	item := old[n-1]
	h.rows = old[:n-1]
	return item
}

func (h *failurePageHeap) add(row failureRowOrder) {
	if h.limit <= 0 {
		return
	}
	if h.Len() < h.limit {
		heap.Push(h, row)
		return
	}
	if !failureRowOrderNewer(row, h.rows[0]) {
		return
	}
	h.rows[0] = row
	heap.Fix(h, 0)
}

// failureTaskIDOption 是任务 ID 选项及其所在行的全局排序键。
type failureTaskIDOption struct {
	taskID string
	order  failureRowOrder
}

// failureTaskIDTop 只保留全局最新的 maxFailureTaskIDOptions 个不同任务 ID。
type failureTaskIDTop struct {
	limit    int
	selected map[string]struct{}
	items    []failureTaskIDOption // 按 order 升序，末尾最新
}

func (t *failureTaskIDTop) add(row *dao.TaskFailureRow) {
	if t.limit <= 0 || row.TaskID == "" {
		return
	}
	if _, ok := t.selected[row.TaskID]; ok {
		return
	}
	order := failureRowOrderOf(row)
	if len(t.items) >= t.limit && !failureRowOrderNewer(order, t.items[0].order) {
		return
	}
	idx := sort.Search(len(t.items), func(i int) bool {
		return !failureRowOrderBefore(t.items[i].order, order)
	})
	t.items = append(t.items, failureTaskIDOption{})
	copy(t.items[idx+1:], t.items[idx:])
	t.items[idx] = failureTaskIDOption{taskID: row.TaskID, order: order}
	t.selected[row.TaskID] = struct{}{}
	if len(t.items) > t.limit {
		oldest := t.items[0]
		t.items = t.items[1:]
		delete(t.selected, oldest.taskID)
	}
}

func (t *failureTaskIDTop) sortedIDs() []string {
	ids := make([]string, 0, len(t.items))
	for _, item := range t.items {
		ids = append(ids, item.taskID)
	}
	sort.Strings(ids)
	return ids
}

// failureStringTop 只保留字典序最大的 maxFailureTimeOptions 个不同时间字符串。
// 时间格式定长且 UTC，字典序与时间序一致，与 latestChoices 的截断口径保持一致。
type failureStringTop struct {
	limit int
	items []string // 升序，末尾最新
}

func (t *failureStringTop) add(value string) {
	if t.limit <= 0 || value == "" {
		return
	}
	if len(t.items) >= t.limit && value <= t.items[0] {
		return
	}
	idx := sort.SearchStrings(t.items, value)
	if idx < len(t.items) && t.items[idx] == value {
		return
	}
	t.items = append(t.items, "")
	copy(t.items[idx+1:], t.items[idx:])
	t.items[idx] = value
	if len(t.items) > t.limit {
		t.items = t.items[1:]
	}
}

// failureRowAggregator 流式聚合失败明细：筛选选项覆盖全部基础行，分页只保留当前窗口的排序键。
type failureRowAggregator struct {
	start      uint32
	before     *failureRowOrder
	pageRows   failurePageHeap
	taskIDs    *failureTaskIDTop
	creators   map[string]struct{}
	statuses   map[string]struct{}
	bizNames   map[string]struct{}
	bizIDs     map[uint32]struct{}
	startTimes failureStringTop
	endTimes   failureStringTop
	errorCodes map[string]struct{}
	matched    int
}

func failureHeapLimit(start uint32, limit uint) int {
	if start >= failurePageWindow {
		return failurePageWindow
	}
	return int(start) + int(limit)
}

func newFailureRowAggregator(start uint32, limit uint) *failureRowAggregator {
	return &failureRowAggregator{
		start:    start,
		pageRows: failurePageHeap{limit: failureHeapLimit(start, limit)},
		taskIDs: &failureTaskIDTop{
			limit:    maxFailureTaskIDOptions,
			selected: make(map[string]struct{}, maxFailureTaskIDOptions),
		},
		creators:   make(map[string]struct{}),
		statuses:   make(map[string]struct{}),
		bizNames:   make(map[string]struct{}),
		bizIDs:     make(map[uint32]struct{}),
		startTimes: failureStringTop{limit: maxFailureTimeOptions},
		endTimes:   failureStringTop{limit: maxFailureTimeOptions},
		errorCodes: make(map[string]struct{}),
	}
}

func (a *failureRowAggregator) addRow(row *dao.TaskFailureRow, search *failureSearch,
	bizNames map[uint32]string) {
	order := failureRowOrderOf(row)
	if a.before == nil {
		a.addOptions(row, bizNames)
	} else if !failureRowOrderBefore(order, *a.before) {
		return
	}
	if !matchFailureSearch(row, search, bizNames) {
		return
	}
	if a.before == nil {
		a.matched++
	}
	a.pageRows.add(order)
}

func (a *failureRowAggregator) addOptions(row *dao.TaskFailureRow, bizNames map[uint32]string) {
	a.taskIDs.add(row)
	a.creators[failureCreatorOf(row.Creator)] = struct{}{}
	if row.Status != "" {
		a.statuses[row.Status] = struct{}{}
	}
	if row.BizID > 0 {
		a.bizIDs[row.BizID] = struct{}{}
	}
	// 业务名称缺失时回落业务 ID，保证 CMDB 映射失败也能产出可选项
	if name := failureBizName(row.BizID, bizNames); name != "" {
		a.bizNames[name] = struct{}{}
	}
	// 哨兵值（1970-01-01）不是真实执行时间，不作为筛选选项输出
	if !taskTimeUnset(row.Start) {
		a.startTimes.add(row.Start.UTC().Format(failureTimeOptionLayout))
	}
	if !taskTimeUnset(row.End) {
		a.endTimes.add(row.End.UTC().Format(failureTimeOptionLayout))
	}
	a.errorCodes[errorCodeKeyOf(row.Message)] = struct{}{}
}

// pageIDs 堆顶最旧，逆序弹出当前页即可，无需复制和排序整个堆。
func (a *failureRowAggregator) pageIDs() []uint64 {
	if uint64(a.start) >= uint64(a.pageRows.Len()) {
		return nil
	}
	ids := make([]uint64, a.pageRows.Len()-int(a.start))
	for i := len(ids) - 1; i >= 0; i-- {
		ids[i] = heap.Pop(&a.pageRows).(failureRowOrder).rowID
	}
	return ids
}

func (a *failureRowAggregator) filterOptions(bizNames map[uint32]string) *pbtb.TaskFailureFilterOptions {
	return &pbtb.TaskFailureFilterOptions{
		TaskIds:    choicesOf(a.taskIDs.sortedIDs()),
		Creators:   sortedChoices(a.creators),
		Statuses:   sortedChoices(a.statuses),
		BizNames:   sortedChoices(a.bizNames),
		BizIds:     sortedBizIDChoices(a.bizIDs, bizNames),
		StartTimes: choicesOf(a.startTimes.items),
		EndTimes:   choicesOf(a.endTimes.items),
		ErrorCodes: errorCodeChoices(a.errorCodes),
	}
}

// buildFailureFilterOptions 基于基础范围（未应用扩展筛选）的行生成各维度可选项。
// 开始/结束时间以 UTC 返回并保留小数秒，只保留最新的 maxFailureTimeOptions 个；任务 ID 只取最新的
// maxFailureTaskIDOptions 个，避免响应超过 gRPC 接收上限。
func buildFailureFilterOptions(rows []*dao.TaskFailureRow,
	bizNames map[uint32]string) *pbtb.TaskFailureFilterOptions {
	aggregate := newFailureRowAggregator(0, 0)
	for _, row := range rows {
		aggregate.addOptions(row, bizNames)
	}
	return aggregate.filterOptions(bizNames)
}

// failureCreatorOf 创建人为空时统一归 "-"，与人员分布口径一致。
func failureCreatorOf(creator string) string {
	if creator == "" {
		return "-"
	}
	return creator
}

// failureBizName 返回一行业务的展示名：业务名缺失时回落业务 ID 字符串，
// 保证 CMDB 映射失败时业务名称选项仍可用。
func failureBizName(bizID uint32, bizNames map[uint32]string) string {
	if bizID == 0 {
		return ""
	}
	if name := bizNames[bizID]; name != "" {
		return name
	}
	return strconv.FormatUint(uint64(bizID), 10)
}

// failureBizNameCandidates 返回一行业务在「业务名称」维度下可被选中的值：
// 业务名与业务 ID 字符串都接受，避免前端传 ID 或名称时匹配不到。
func failureBizNameCandidates(bizID uint32, bizNames map[uint32]string) []string {
	name := failureBizName(bizID, bizNames)
	if name == "" {
		return nil
	}
	id := strconv.FormatUint(uint64(bizID), 10)
	if name == id {
		return []string{id}
	}
	return []string{name, id}
}

// sortedChoices 将字符串集合转为按字典序升序的选项列表，id 与 name 相同。
func sortedChoices(values map[string]struct{}) []*pbtb.Choice {
	keys := make([]string, 0, len(values))
	for value := range values {
		if value == "" {
			continue
		}
		keys = append(keys, value)
	}
	sort.Strings(keys)
	return choicesOf(keys)
}

// choicesOf 将已排序的字符串列表转为选项列表，id 与 name 相同。
func choicesOf(values []string) []*pbtb.Choice {
	choices := make([]*pbtb.Choice, 0, len(values))
	for _, value := range values {
		choices = append(choices, &pbtb.Choice{Id: value, Name: value})
	}
	return choices
}

// sortedBizIDChoices 生成业务 ID 选项：id 为业务 ID，name 为业务名称（缺失时回落业务 ID）。
func sortedBizIDChoices(values map[uint32]struct{}, bizNames map[uint32]string) []*pbtb.Choice {
	ids := make([]uint32, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	choices := make([]*pbtb.Choice, 0, len(ids))
	for _, id := range ids {
		key := strconv.FormatUint(uint64(id), 10)
		name := bizNames[id]
		if name == "" {
			name = key
		}
		choices = append(choices, &pbtb.Choice{Id: key, Name: name})
	}
	return choices
}

// errorCodeChoices 生成错误码选项：无错误码固定为第一个选项（id 为 "--"），其余按数值升序。
func errorCodeChoices(values map[string]struct{}) []*pbtb.Choice {
	codes := make([]int64, 0, len(values))
	for value := range values {
		if value == "" {
			continue
		}
		code, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			continue
		}
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool { return codes[i] < codes[j] })

	choices := make([]*pbtb.Choice, 0, len(codes)+1)
	choices = append(choices, &pbtb.Choice{Id: failureNoErrorCodeOption, Name: failureNoErrorCodeOption})
	for _, code := range codes {
		key := strconv.FormatInt(code, 10)
		choices = append(choices, &pbtb.Choice{Id: key, Name: key})
	}
	return choices
}

// stringSet 将字符串切片转为集合，忽略空值。
func stringSet(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result[value] = struct{}{}
		}
	}
	return result
}

// statisticsTaskBaseFilter 构造统计与明细共用的基础筛选条件。
// 时间窗落在任务记录的有效起止时间上，业务、批次终态、任务对象与人员同时作用在批次侧和任务记录侧。
func statisticsTaskBaseFilter(kt *kit.Kit, creators []string, bizIDs []uint32, start, end *time.Time) *dao.TaskRecordBaseFilter {
	return &dao.TaskRecordBaseFilter{
		TenantID:       kt.TenantID,
		TaskIndexType:  taskIndexTypeBatch,
		TaskObjects:    statisticsTaskObjects,
		BatchStatuses:  finishedBatchStatuses,
		StartTime:      start,
		EndTime:        end,
		Creators:       creators,
		RecordCreators: creators,
		BizIDs:         bizIDs,
	}
}

// listStatisticsBatchRefsPage 查询一页参与统计的批次引用。
// 批次引用按批次 ID 倒序游标分页，避免大时间范围内一次取回全部批次；
// 时间窗与筛选条件落在「批次 × 任务记录」的 EXISTS 半连接里，
// 后续再按 statisticsStatusBatchChunk / statisticsBatchChunk 分片查询任务记录并在内存聚合。
func (s *Service) listStatisticsBatchRefsPage(kt *kit.Kit, filter *dao.TaskRecordBaseFilter,
	cursor uint32) ([]*table.TaskBatch, error) {
	refs, err := s.dao.TaskRecord().ListBatchRefsPage(kt, filter, cursor, statisticsBatchPageSize)
	if err != nil {
		logs.Errorf("list task batch refs failed, err: %v, rid: %s", err, kt.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kt, "list task batch refs failed, err: %v", err))
	}
	return refs, nil
}

// collectStatisticsTaskCreators 汇总「所选业务 + 时间范围」内全部任务记录的创建人（去重、按字典序排序），
// 用于前端人员筛选下拉选项。范围不包含人员筛选条件，避免选中某个人员后其他可选人员消失。
func (s *Service) collectStatisticsTaskCreators(kt *kit.Kit, bizIDs []uint32, start, end *time.Time) (
	[]string, error) {
	filter := statisticsTaskBaseFilter(kt, nil, bizIDs, start, end)
	creatorSet := make(map[string]struct{})

	page, err := s.listStatisticsBatchRefsPage(kt, filter, 0)
	if err != nil {
		return nil, err
	}
	for len(page) > 0 {
		for _, refChunk := range chunkTaskBatches(page, statisticsStatusBatchChunk) {
			names, queryErr := s.listStatisticsTaskCreators(kt, batchIndexes(refChunk), start, end)
			if queryErr != nil {
				logs.Errorf("list task creators failed, err: %v, rid: %s", queryErr, kt.Rid)
				return nil, errf.Errorf(errf.DBOpFailed, "%s",
					i18n.T(kt, "list task creators failed, err: %v", queryErr))
			}
			for _, name := range names {
				creatorSet[name] = struct{}{}
			}
		}
		if len(page) < statisticsBatchPageSize {
			break
		}
		cursor := page[len(page)-1].ID
		if cursor == 0 {
			break
		}
		page, err = s.listStatisticsBatchRefsPage(kt, filter, cursor)
		if err != nil {
			return nil, err
		}
	}

	result := make([]string, 0, len(creatorSet))
	for name := range creatorSet {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

// listStatisticsTaskCreators 查询一个批次分片内全部任务记录的创建人（去重），用于响应返回人员列表。
// 人员范围由所选业务与时间范围确定，不受请求 creators 筛选影响；
// 按批次分片直查任务记录表，避免对全部批次做一次大范围 join + DISTINCT 超过连接读超时。
func (s *Service) listStatisticsTaskCreators(kt *kit.Kit, indexes []string, start, end *time.Time) (
	[]string, error) {
	names, err := s.dao.TaskRecord().ListCreators(kt, &dao.TaskRecordFilter{
		TaskIndexType: taskIndexTypeBatch,
		TaskIndexes:   indexes,
		StartTime:     start,
		EndTime:       end,
	})
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

// countStatisticsStatuses 分片统计任务状态计数，避免单条 SQL 的 IN 列表过长。
// 时间条件与批次引用查询保持一致，保证概览与明细的时间口径相同。
func (s *Service) countStatisticsStatuses(kt *kit.Kit, indexes []string, creators []string,
	start, end *time.Time) (map[string]int64, error) {
	result := make(map[string]int64)
	for _, chunk := range chunkStrings(indexes, statisticsStatusBatchChunk) {
		counts, err := s.dao.TaskRecord().StatusCount(kt, &dao.TaskRecordFilter{
			TaskIndexes:   chunk,
			TaskIndexType: taskIndexTypeBatch,
			Creators:      creators,
			StartTime:     start,
			EndTime:       end,
		})
		if err != nil {
			return nil, err
		}
		for status, count := range counts {
			result[status] += count
		}
	}
	return result, nil
}

// aggregateStatisticsFailures 聚合一页中的一个失败任务分片。
// 返回错误码分布、人员分布与按业务维度累加的失败数；记录聚合后即丢弃，只保留计数。
// 时间条件与批次引用查询保持一致，保证概览与图表的时间口径相同。
func (s *Service) aggregateStatisticsFailures(kt *kit.Kit, refs []*table.TaskBatch, creators []string,
	start, end *time.Time) (map[string]uint32, map[string]uint32, map[uint32]uint32, error) {
	errorCodes := make(map[string]uint32)
	creatorCounts := make(map[string]uint32)
	businessCounts := make(map[uint32]uint32)
	if len(refs) == 0 {
		return errorCodes, creatorCounts, businessCounts, nil
	}

	indexes := batchIndexes(refs)
	batchBiz := batchBizIndex(refs)
	filter := &dao.TaskRecordFilter{
		TaskIndexes:     indexes,
		TaskIndexType:   taskIndexTypeBatch,
		Creators:        creators,
		StartTime:       start,
		EndTime:         end,
		ExcludeStatuses: nonFailedStatuses,
	}
	// 先无序扫描，未超过行数上限时直接聚合，避免为 message 等 text 列做无谓排序；
	// 超限时再按创建时间倒序重查，保证被截断的分布仍取最新记录。
	records, err := s.dao.TaskRecord().ListForStatisticsUnordered(
		kt, filter, statisticsFailureRowLimit+1)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(records) > statisticsFailureRowLimit {
		logs.Errorf("failure aggregation truncated at %d rows for one batch chunk, rid: %s",
			statisticsFailureRowLimit, kt.Rid)
		records, err = s.dao.TaskRecord().ListForStatistics(
			kt, filter, statisticsFailureRowLimit)
		if err != nil {
			return nil, nil, nil, err
		}
	}

	for _, record := range records {
		// 没有错误码（含错误码为 0）的失败不进入错误码分布
		if key := errorCodeKeyOf(record.Message); key != "" {
			errorCodes[key]++
		}

		creator := record.Creator
		if creator == "" {
			creator = "-"
		}
		creatorCounts[creator]++
		if bizID, ok := batchBiz[record.TaskIndex]; ok {
			businessCounts[bizID]++
		}
	}
	return errorCodes, creatorCounts, businessCounts, nil
}

// chunkTaskBatches 按固定大小切分批次引用分片。
// 空输入返回 nil，避免调用方拼出空的 IN 条件。
func chunkTaskBatches(refs []*table.TaskBatch, size int) [][]*table.TaskBatch {
	if len(refs) == 0 {
		return nil
	}
	if size <= 0 || len(refs) <= size {
		return [][]*table.TaskBatch{refs}
	}
	chunks := make([][]*table.TaskBatch, 0, (len(refs)+size-1)/size)
	for start := 0; start < len(refs); start += size {
		end := start + size
		if end > len(refs) {
			end = len(refs)
		}
		chunks = append(chunks, refs[start:end])
	}
	return chunks
}

// chunkStrings 按固定大小切分切片，避免单条 SQL 的 IN 列表过长。
// 空输入返回 nil，避免调用方拼出空的 IN () 条件。
func chunkStrings(values []string, size int) [][]string {
	if len(values) == 0 {
		return nil
	}
	if size <= 0 || len(values) <= size {
		return [][]string{values}
	}
	chunks := make([][]string, 0, (len(values)+size-1)/size)
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunks = append(chunks, values[start:end])
	}
	return chunks
}

// batchIndexes 提取批次 ID 字符串列表，用于任务记录过滤。
func batchIndexes(refs []*table.TaskBatch) []string {
	indexes := make([]string, 0, len(refs))
	for _, ref := range refs {
		indexes = append(indexes, strconv.FormatUint(uint64(ref.ID), 10))
	}
	return indexes
}

// batchBizIndex 构造批次 ID → 业务 ID 的映射，用于业务维度聚合。
func batchBizIndex(refs []*table.TaskBatch) map[string]uint32 {
	result := make(map[string]uint32, len(refs))
	for _, ref := range refs {
		if ref.Attachment == nil {
			continue
		}
		result[strconv.FormatUint(uint64(ref.ID), 10)] = ref.Attachment.BizID
	}
	return result
}

// listBizNames 查询业务名称映射。映射失败时降级为 biz_id，不影响主体数据。
func (s *Service) listBizNames(kt *kit.Kit, bizIDs map[uint32]uint32) map[uint32]string {
	result := make(map[uint32]string, len(bizIDs))
	if len(bizIDs) == 0 || s.cmdb == nil {
		return result
	}

	bizList, err := s.cmdb.ListAllBusiness(kt.Ctx)
	if err != nil {
		logs.Errorf("list all business for statistics failed, err: %v, rid: %s", err, kt.Rid)
		return result
	}

	for _, biz := range bizList.Info {
		if _, ok := bizIDs[uint32(biz.BizID)]; ok {
			result[uint32(biz.BizID)] = biz.BizName
		}
	}
	return result
}

// buildStatisticsTimeRange 构造时间范围，未传时默认最近 7 天。
func buildStatisticsTimeRange(kt *kit.Kit, startStr, endStr string) (*time.Time, *time.Time, error) {
	start, err := parseTimeIfNotEmpty(kt, startStr, "time_range_start")
	if err != nil {
		return nil, nil, err
	}
	end, err := parseTimeIfNotEmpty(kt, endStr, "time_range_end")
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	if start == nil && end == nil {
		defaultStart := now.Add(-defaultStatisticsRange)
		return &defaultStart, &now, nil
	}

	// 只传一端时补齐另一端，既保证查询生效，也把跨度限制在一个月内
	if end == nil {
		filledEnd := start.Add(maxStatisticsRange)
		if filledEnd.After(now) {
			filledEnd = now
		}
		end = &filledEnd
	}
	if start == nil {
		filledStart := end.Add(-maxStatisticsRange)
		start = &filledStart
	}

	if end.Before(*start) {
		return nil, nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(kt, "time_range_end must not be earlier than time_range_start"))
	}
	if end.Sub(*start) > maxStatisticsRange {
		return nil, nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(kt, "time range cannot exceed 31 days"))
	}
	return start, end, nil
}

// emptyStatisticsResp 构造空结果：概览全 0，三张图表返回空切片而不是 nil，
// 与「有数据但没有任何失败」时的返回结构保持一致，调用方不必区分两种空。
func emptyStatisticsResp() *pbds.TaskStatisticsResp {
	return &pbds.TaskStatisticsResp{
		Overview:     buildStatisticsOverview(nil),
		ErrorCodes:   []*pbtb.ChartItem{},
		Creators:     []*pbtb.ChartItem{},
		Businesses:   []*pbtb.ChartItem{},
		TaskCreators: []string{},
	}
}

// buildStatisticsOverview 由状态计数构造概览。
// 平台问题导致失败依赖结构化错误码（[BSCP-ERR]），写入侧改造完成前固定为 0。
func buildStatisticsOverview(counts map[string]int64) *pbtb.TaskStatisticsOverview {
	total := int64(0)
	for _, count := range counts {
		total += count
	}

	success := counts[itypes.TaskStatusSuccess]
	ignored := counts[itypes.TaskStatusIgnored]
	notStarted := counts[itypes.TaskStatusNotStarted]
	running := counts[itypes.TaskStatusRunning] + counts[itypes.TaskStatusInit]
	// 失败口径：除成功、幂等忽略与尚未结束（运行中 / 未开始）之外的状态都算失败（含超时、撤销）。
	// 运行中与未开始不算失败，但仍在 total 中，保证
	// total = success + ignored + failed + running + not_started。
	failed := total - success - ignored - running - notStarted

	failureRate := float32(0)
	if total > 0 {
		failureRate = float32(failed) / float32(total)
	}

	return &pbtb.TaskStatisticsOverview{
		PlatformBugFailed: 0,
		Failed:            uint32(failed),
		Total:             uint32(total),
		Success:           uint32(success),
		Ignored:           uint32(ignored),
		NotStarted:        uint32(notStarted),
		Running:           uint32(running),
		FailureRate:       failureRate,
	}
}

// buildChartItems 将 "名称→数量" 映射按数量倒序转为图表项，超出 TopN 归入"其他"。
func buildChartItems(data map[string]uint32, topN int) []*pbtb.ChartItem {
	type entry struct {
		key   string
		value uint32
	}
	entries := make([]entry, 0, len(data))
	for key, value := range data {
		entries = append(entries, entry{key: key, value: value})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].value == entries[j].value {
			return entries[i].key < entries[j].key
		}
		return entries[i].value > entries[j].value
	})

	items := make([]*pbtb.ChartItem, 0, topN+1)
	others := uint32(0)
	for i, item := range entries {
		if i >= topN {
			others += item.value
			continue
		}
		items = append(items, &pbtb.ChartItem{Key: item.key, Name: item.key, Value: item.value})
	}
	if others > 0 {
		items = append(items, &pbtb.ChartItem{Key: "other", Name: "其他", Value: others})
	}
	return items
}

// buildChartItemsUint32 业务维度图表，key 为业务 ID，展示名为业务名称。
func buildChartItemsUint32(data map[uint32]uint32, topN int, bizNames map[uint32]string) []*pbtb.ChartItem {
	type entry struct {
		key   uint32
		value uint32
	}
	entries := make([]entry, 0, len(data))
	for key, value := range data {
		entries = append(entries, entry{key: key, value: value})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].value == entries[j].value {
			return entries[i].key < entries[j].key
		}
		return entries[i].value > entries[j].value
	})

	items := make([]*pbtb.ChartItem, 0, topN+1)
	others := uint32(0)
	for i, item := range entries {
		if i >= topN {
			others += item.value
			continue
		}
		key := strconv.FormatUint(uint64(item.key), 10)
		name := bizNames[item.key]
		if name == "" {
			name = key
		}
		items = append(items, &pbtb.ChartItem{Key: key, Name: name, Value: item.value})
	}
	if others > 0 {
		items = append(items, &pbtb.ChartItem{Key: "other", Name: "其他", Value: others})
	}
	return items
}

// errorCodeOf 从 message 中提取错误码，解析不到返回 0（0 表示没有错误码，不是真实错误码）。
// 新数据优先取 [BSCP-ERR] 结构化段，历史数据回退 errorCode= 文本。
func errorCodeOf(message string) int32 {
	if info, ok := taskerr.Decode(message); ok {
		return info.Code
	}
	matches := errorCodeRegexp.FindStringSubmatch(message)
	if len(matches) < 2 {
		return 0
	}
	code, err := strconv.ParseInt(matches[1], 10, 32)
	if err != nil {
		return 0
	}
	return int32(code)
}

// errorCodeKeyOf 构造错误码分布的分组 key：直接使用错误码数值。
// 返回空串表示该失败没有错误码（含错误码为 0），不参与错误码分布。
func errorCodeKeyOf(message string) string {
	code := errorCodeOf(message)
	if code == 0 {
		return ""
	}
	return strconv.FormatInt(int64(code), 10)
}

// failedReasonOf 提取失败原因文本：剥离结构化错误段与框架模板，截断超长内容。
// 若剥离后为空（步骤返回的 error 只有结构段），回退到结构段的 msg，
// 避免页面展示无意义的 "step xxx running failed, err="。
func failedReasonOf(message string) string {
	reason := taskerr.Readable(message)
	// 按字符而非字节截断，避免把中文等多字节字符切断成非法 UTF-8
	if runes := []rune(reason); len(runes) > failedReasonMaxLen {
		return string(runes[:failedReasonMaxLen])
	}
	return reason
}

// taskRecordPayload 只声明统计需要的 common_payload 字段。
// 结构与 executor/common.TaskPayload 对应（该结构体无 json tag，序列化后 key 为 PascalCase）；
// 这里不声明 ConfigPayload 等大字段，避免把配置快照解码进内存。
type taskRecordPayload struct {
	ProcessPayload *taskRecordProcessPayload `json:"ProcessPayload"`
}

// taskRecordProcessPayload common_payload 中进程相关的字段
type taskRecordProcessPayload struct {
	CcProcessID uint32 `json:"CcProcessID"`
}

// ccProcessIDOf 从任务记录的 common_payload 解析 CC 进程 ID，解析不到返回 0。
// 历史任务可能没有该字段，统一按 0 返回。
func ccProcessIDOf(commonPayload string) uint32 {
	if commonPayload == "" {
		return 0
	}
	var payload taskRecordPayload
	if err := json.Unmarshal([]byte(commonPayload), &payload); err != nil {
		return 0
	}
	if payload.ProcessPayload == nil {
		return 0
	}
	return payload.ProcessPayload.CcProcessID
}

// batchIDOf 将任务记录的任务索引转为批次 ID。
// batchIDOf 从 task_index 还原批次 ID。批次 ID 为自增 uint32，解析失败或越界时返回 0。
func batchIDOf(taskIndex string) uint32 {
	id, err := strconv.ParseUint(taskIndex, 10, 32)
	if err != nil {
		return 0
	}
	return uint32(id)
}
