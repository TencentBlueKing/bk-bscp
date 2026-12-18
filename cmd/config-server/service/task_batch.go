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

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

// ListTaskBatch implements pbcs.ConfigServer.
func (s *Service) ListTaskBatch(ctx context.Context, req *pbcs.ListTaskBatchReq) (*pbcs.ListTaskBatchResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	res := []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: req.BizId},
	}
	if err := s.authorizer.Authorize(grpcKit, res...); err != nil {
		return nil, err
	}

	var sortRule *pbds.SortRule
	if req.GetSort() != nil {
		sortRule = &pbds.SortRule{
			Field: req.GetSort().GetField(),
			Order: req.GetSort().GetOrder(),
		}
	}

	resp, err := s.client.DS.ListTaskBatch(grpcKit.RpcCtx(), &pbds.ListTaskBatchReq{
		BizId:          req.GetBizId(),
		TaskObjects:    req.GetTaskObjects(),
		Start:          req.GetStart(),
		Limit:          req.GetLimit(),
		TaskActions:    req.GetTaskActions(),
		Statuses:       req.GetStatuses(),
		Executors:      req.GetExecutors(),
		Sort:           sortRule,
		TimeRangeStart: req.GetTimeRangeStart(),
		TimeRangeEnd:   req.GetTimeRangeEnd(),
	})
	if err != nil {
		return nil, err
	}

	return &pbcs.ListTaskBatchResp{
		Count:         resp.Count,
		List:          resp.GetList(),
		FilterOptions: resp.GetFilterOptions(),
	}, nil
}

// GetTaskBatchDetail implements pbcs.ConfigServer.
func (s *Service) GetTaskBatchDetail(ctx context.Context, req *pbcs.GetTaskBatchDetailReq) (*pbcs.GetTaskBatchDetailResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	res := []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: req.BizId},
	}
	if err := s.authorizer.Authorize(grpcKit, res...); err != nil {
		return nil, err
	}

	resp, err := s.client.DS.GetTaskBatchDetail(grpcKit.RpcCtx(), &pbds.GetTaskBatchDetailReq{
		BizId:            req.GetBizId(),
		BatchId:          req.GetBatchId(),
		Start:            req.GetStart(),
		Limit:            req.GetLimit(),
		SetNames:         req.GetSetNames(),
		ModuleNames:      req.GetModuleNames(),
		ServiceNames:     req.GetServiceNames(),
		ProcessAliases:   req.GetProcessAliases(),
		CcProcessIds:     req.GetCcProcessIds(),
		InstIds:          req.GetInstIds(),
		Status:           req.GetStatus(),
		IgnoreErrorCodes: req.GetIgnoreErrorCodes(),
	})
	if err != nil {
		return nil, err
	}

	return &pbcs.GetTaskBatchDetailResp{
		Tasks:         resp.GetTasks(),
		Count:         resp.Count,
		Statistics:    resp.GetStatistics(),
		FilterOptions: resp.GetFilterOptions(),
		TaskBatch:     resp.GetTaskBatch(),
	}, nil
}

// RetryTasks implements pbcs.ConfigServer.
func (s *Service) RetryTasks(ctx context.Context, req *pbcs.RetryTasksReq) (*pbcs.RetryTasksResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 鉴权动作必须来自服务端持久化的任务批次，不能使用请求声明的 task_action。
	batchResp, err := s.client.DS.GetTaskBatchDetail(grpcKit.RpcCtx(), &pbds.GetTaskBatchDetailReq{
		BizId:   req.GetBizId(),
		BatchId: req.GetBatchId(),
		Limit:   1,
	})
	if err != nil {
		return nil, err
	}
	taskBatch := batchResp.GetTaskBatch()
	if taskBatch == nil {
		return nil, errf.Errorf(errf.RecordNotFound, "%s",
			i18n.T(grpcKit, "task batch %d does not exist", req.GetBatchId()))
	}

	authAction, ok := retryTaskAuthAction(taskBatch.GetTaskAction())
	if !ok {
		return nil, errors.New(i18n.T(grpcKit, "undefined task action"))
	}

	res := []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: req.BizId},
		{
			Basic: meta.Basic{Type: meta.ProcConfigMgmt, Action: authAction},
			BizID: req.BizId,
		},
	}
	if errA := s.authorizer.Authorize(grpcKit, res...); errA != nil {
		return nil, errA
	}

	resp, err := s.client.DS.RetryTasks(grpcKit.RpcCtx(), &pbds.RetryTasksReq{
		BizId:      req.GetBizId(),
		BatchId:    req.GetBatchId(),
		TaskAction: req.GetTaskAction(),
	})
	if err != nil {
		return nil, err
	}

	return &pbcs.RetryTasksResp{
		RetryCount: resp.GetRetryCount(),
	}, nil
}

// retryTaskAuthAction 根据任务批次持久化的任务动作解析鉴权动作。
func retryTaskAuthAction(taskAction string) (meta.Action, bool) {
	action := table.TaskAction(taskAction)
	switch {
	case action == table.TaskActionConfigCheck, action == table.TaskActionConfigPublish:
		return meta.ReleaseConfig, true
	case action == table.TaskActionConfigGenerate:
		return meta.GenerateConfig, true
	case action.IsProcessOperate():
		return meta.ProcessOperate, true
	default:
		return "", false
	}
}
