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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbtb "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/task_batch"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

type statisticsTestAuthorizer struct {
	auth.Authorizer
	resources []*meta.ResourceAttribute
	err       error
}

func (a *statisticsTestAuthorizer) Authorize(_ *kit.Kit, resources ...*meta.ResourceAttribute) error {
	a.resources = resources
	return a.err
}

type statisticsTestDataClient struct {
	pbds.DataClient
	statsReq   *pbds.TaskStatisticsReq
	failureReq *pbds.TaskFailureTasksReq
}

func (c *statisticsTestDataClient) TaskStatistics(_ context.Context, req *pbds.TaskStatisticsReq,
	_ ...grpc.CallOption) (*pbds.TaskStatisticsResp, error) {
	c.statsReq = req
	return &pbds.TaskStatisticsResp{
		Overview:     &pbtb.TaskStatisticsOverview{Total: 7},
		TaskCreators: []string{"a", "b"},
	}, nil
}

func (c *statisticsTestDataClient) TaskFailureTasks(_ context.Context, req *pbds.TaskFailureTasksReq,
	_ ...grpc.CallOption) (*pbds.TaskFailureTasksResp, error) {
	c.failureReq = req
	return &pbds.TaskFailureTasksResp{Count: 3}, nil
}

func newStatisticsTestService(a *statisticsTestAuthorizer, ds *statisticsTestDataClient) *Service {
	return &Service{
		authorizer: a,
		client:     &ClientSet{DS: ds},
	}
}

// TestTaskStatisticsAuthorizesBizAndPassesScope 校验按所选业务鉴权并下传业务与人员筛选。
func TestTaskStatisticsAuthorizesBizAndPassesScope(t *testing.T) {
	a := &statisticsTestAuthorizer{}
	ds := &statisticsTestDataClient{}
	s := newStatisticsTestService(a, ds)

	resp, err := s.TaskStatistics(context.Background(), &pbcs.TaskStatisticsReq{
		BizIds:   []uint32{2, 1},
		Creators: []string{"alice"},
	})
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Len(t, a.resources, 2)
	assert.Equal(t, uint32(2), a.resources[0].BizID)
	assert.Equal(t, uint32(1), a.resources[1].BizID)
	for _, res := range a.resources {
		assert.Equal(t, meta.Biz, res.Basic.Type)
		assert.Equal(t, meta.FindBusinessResource, res.Basic.Action)
	}

	require.NotNil(t, ds.statsReq)
	assert.Equal(t, []uint32{2, 1}, ds.statsReq.GetBizIds())
	assert.Equal(t, []string{"alice"}, ds.statsReq.GetCreators())
	assert.Equal(t, []string{"a", "b"}, resp.GetTaskCreators())
	assert.Equal(t, uint32(7), resp.GetOverview().GetTotal())
}

// TestTaskStatisticsEmptyCreatorsPassedThrough 人员为空时不做拦截，交由 data-service 按业务统计全部任务。
func TestTaskStatisticsEmptyCreatorsPassedThrough(t *testing.T) {
	a := &statisticsTestAuthorizer{}
	ds := &statisticsTestDataClient{}
	s := newStatisticsTestService(a, ds)

	resp, err := s.TaskStatistics(context.Background(), &pbcs.TaskStatisticsReq{BizIds: []uint32{1}})
	require.NoError(t, err)
	require.NotNil(t, ds.statsReq)
	assert.Empty(t, ds.statsReq.GetCreators())
	assert.Equal(t, []string{"a", "b"}, resp.GetTaskCreators())
}

// TestTaskStatisticsDeniedWhenBizUnauthorized 校验所选业务无权限时直接拒绝且不查询下游。
func TestTaskStatisticsDeniedWhenBizUnauthorized(t *testing.T) {
	a := &statisticsTestAuthorizer{err: errors.New("no permission")}
	ds := &statisticsTestDataClient{}
	s := newStatisticsTestService(a, ds)

	_, err := s.TaskStatistics(context.Background(), &pbcs.TaskStatisticsReq{BizIds: []uint32{1}})
	require.Error(t, err)
	assert.Nil(t, ds.statsReq)
}

func TestTaskStatisticsEmptyBizIDsReturnsEmpty(t *testing.T) {
	a := &statisticsTestAuthorizer{}
	ds := &statisticsTestDataClient{}
	s := newStatisticsTestService(a, ds)

	resp, err := s.TaskStatistics(context.Background(), &pbcs.TaskStatisticsReq{})
	require.NoError(t, err)
	assert.Nil(t, a.resources)
	assert.Nil(t, ds.statsReq)
	assert.Equal(t, uint32(0), resp.GetOverview().GetTotal())
	assert.Empty(t, resp.GetTaskCreators())
}

// TestTaskFailureTasksAuthorizesBizAndPassesScope 校验失败明细沿用所选业务与人员筛选范围。
func TestTaskFailureTasksAuthorizesBizAndPassesScope(t *testing.T) {
	a := &statisticsTestAuthorizer{}
	ds := &statisticsTestDataClient{}
	s := newStatisticsTestService(a, ds)

	resp, err := s.TaskFailureTasks(context.Background(), &pbcs.TaskFailureTasksReq{
		BizIds:   []uint32{3, 2},
		Creators: []string{"alice"},
		Search:   &pbcs.TaskFailureSearch{BizIds: []string{"2"}},
	})
	require.NoError(t, err)
	require.NotNil(t, ds.failureReq)
	assert.Equal(t, []uint32{3, 2}, ds.failureReq.GetBizIds())
	assert.Equal(t, []string{"alice"}, ds.failureReq.GetCreators())
	assert.Equal(t, []string{"2"}, ds.failureReq.GetSearch().GetBizIds())
	assert.Equal(t, uint32(3), resp.GetCount())
}
