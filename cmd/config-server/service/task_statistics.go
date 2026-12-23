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

	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbtb "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/task_batch"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

// defaultFailureTasksLimit 失败明细分页默认条数
const defaultFailureTasksLimit = 20

// TaskStatistics implements pbcs.ConfigServer.
// 跨业务统计：按所选业务进行 IAM 业务维度授权，聚合所选业务范围内的任务，
// 并返回所选业务及时间范围内全部任务创建人（去重）。
func (s *Service) TaskStatistics(ctx context.Context, req *pbcs.TaskStatisticsReq) (*pbcs.TaskStatisticsResp,
	error) {
	grpcKit := kit.FromGrpcContext(ctx)

	bizIDs := req.GetBizIds()
	if len(bizIDs) == 0 {
		return emptyStatisticsResp(), nil
	}

	if err := s.authorizeStatisticsBizs(grpcKit, bizIDs); err != nil {
		return nil, err
	}

	resp, err := s.client.DS.TaskStatistics(grpcKit.RpcCtx(), &pbds.TaskStatisticsReq{
		TimeRangeStart: req.GetTimeRangeStart(),
		TimeRangeEnd:   req.GetTimeRangeEnd(),
		Creators:       req.GetCreators(),
		BizIds:         bizIDs,
	})
	if err != nil {
		return nil, err
	}

	return &pbcs.TaskStatisticsResp{
		Overview:     resp.GetOverview(),
		ErrorCodes:   resp.GetErrorCodes(),
		Creators:     resp.GetCreators(),
		Businesses:   resp.GetBusinesses(),
		TaskCreators: resp.GetTaskCreators(),
	}, nil
}

// TaskFailureTasks implements pbcs.ConfigServer.
// 跨业务失败明细：基础范围沿用统计接口的所选业务、时间范围与人员，另支持扩展筛选与动态筛选选项。
func (s *Service) TaskFailureTasks(ctx context.Context, req *pbcs.TaskFailureTasksReq) (*pbcs.TaskFailureTasksResp,
	error) {
	grpcKit := kit.FromGrpcContext(ctx)

	bizIDs := req.GetBizIds()
	if len(bizIDs) == 0 {
		return &pbcs.TaskFailureTasksResp{}, nil
	}

	if err := s.authorizeStatisticsBizs(grpcKit, bizIDs); err != nil {
		return nil, err
	}

	limit := req.GetLimit()
	if limit == 0 {
		limit = defaultFailureTasksLimit
	}

	resp, err := s.client.DS.TaskFailureTasks(grpcKit.RpcCtx(), &pbds.TaskFailureTasksReq{
		TimeRangeStart: req.GetTimeRangeStart(),
		TimeRangeEnd:   req.GetTimeRangeEnd(),
		Creators:       req.GetCreators(),
		BizIds:         bizIDs,
		Start:          req.GetStart(),
		Limit:          limit,
		Search:         convertFailureSearch(req.GetSearch()),
	})
	if err != nil {
		return nil, err
	}

	return &pbcs.TaskFailureTasksResp{
		Count:         resp.GetCount(),
		List:          resp.GetList(),
		FilterOptions: resp.GetFilterOptions(),
	}, nil
}

// authorizeStatisticsBizs 校验调用方对所选全部业务具备业务访问权限。
func (s *Service) authorizeStatisticsBizs(grpcKit *kit.Kit, bizIDs []uint32) error {
	resources := make([]*meta.ResourceAttribute, 0, len(bizIDs))
	for _, bizID := range bizIDs {
		resources = append(resources, &meta.ResourceAttribute{
			Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource},
			BizID: bizID,
		})
	}
	return s.authorizer.Authorize(grpcKit, resources...)
}

func emptyStatisticsResp() *pbcs.TaskStatisticsResp {
	return &pbcs.TaskStatisticsResp{
		Overview:     &pbtb.TaskStatisticsOverview{},
		ErrorCodes:   []*pbtb.ChartItem{},
		Creators:     []*pbtb.ChartItem{},
		Businesses:   []*pbtb.ChartItem{},
		TaskCreators: []string{},
	}
}

// convertFailureSearch 转换扩展筛选条件，未传时返回 nil 表示不过滤。
func convertFailureSearch(search *pbcs.TaskFailureSearch) *pbds.TaskFailureSearch {
	if search == nil {
		return nil
	}
	return &pbds.TaskFailureSearch{
		TaskIds:        search.GetTaskIds(),
		Creators:       search.GetCreators(),
		Statuses:       search.GetStatuses(),
		BizNames:       search.GetBizNames(),
		BizIds:         search.GetBizIds(),
		StartTime:      search.GetStartTime(),
		EndTime:        search.GetEndTime(),
		ErrorCodes:     search.GetErrorCodes(),
		FailureMessage: search.GetFailureMessage(),
	}
}
