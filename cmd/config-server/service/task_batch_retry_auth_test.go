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
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbtb "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/task_batch"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

type fakeRetryTaskDataClient struct {
	pbds.DataClient
	taskBatch *pbtb.TaskBatch
	retryReq  *pbds.RetryTasksReq
	retryResp *pbds.RetryTasksResp
}

func (f *fakeRetryTaskDataClient) GetTaskBatchDetail(_ context.Context, _ *pbds.GetTaskBatchDetailReq,
	_ ...grpc.CallOption) (*pbds.GetTaskBatchDetailResp, error) {

	return &pbds.GetTaskBatchDetailResp{TaskBatch: f.taskBatch}, nil
}

func (f *fakeRetryTaskDataClient) RetryTasks(_ context.Context, req *pbds.RetryTasksReq,
	_ ...grpc.CallOption) (*pbds.RetryTasksResp, error) {

	f.retryReq = req
	return f.retryResp, nil
}

type recordingAuthorizer struct {
	auth.Authorizer
	resources []*meta.ResourceAttribute
}

func (a *recordingAuthorizer) Authorize(_ *kit.Kit, res ...*meta.ResourceAttribute) error {
	a.resources = append(a.resources, res...)
	return nil
}

func TestRetryTasksAuthUsesPersistedTaskAction(t *testing.T) {
	ds := &fakeRetryTaskDataClient{
		taskBatch: &pbtb.TaskBatch{TaskAction: "config_publish"},
		retryResp: &pbds.RetryTasksResp{RetryCount: 2},
	}
	authorizer := new(recordingAuthorizer)
	svc := &Service{client: &ClientSet{DS: ds}, authorizer: authorizer}

	resp, err := svc.RetryTasks(projectGRPCContext("alice"), &pbcs.RetryTasksReq{
		BizId:      2,
		BatchId:    100,
		TaskAction: "config_generate",
	})
	require.NoError(t, err)
	require.Equal(t, uint32(2), resp.GetRetryCount())
	require.Len(t, authorizer.resources, 2)
	require.Equal(t, meta.FindBusinessResource, authorizer.resources[0].Action)
	require.Equal(t, meta.ReleaseConfig, authorizer.resources[1].Action)
	require.NotNil(t, ds.retryReq)
	require.Equal(t, uint32(2), ds.retryReq.GetBizId())
	require.Equal(t, uint32(100), ds.retryReq.GetBatchId())
	require.Equal(t, "config_generate", ds.retryReq.GetTaskAction())
}

func TestRetryTaskAuthAction(t *testing.T) {
	cases := map[string]struct {
		taskAction string
		want       meta.Action
		ok         bool
	}{
		"配置下发":   {taskAction: "config_publish", want: meta.ReleaseConfig, ok: true},
		"配置检查":   {taskAction: "config_check", want: meta.ReleaseConfig, ok: true},
		"配置生成":   {taskAction: "config_generate", want: meta.GenerateConfig, ok: true},
		"启动进程":   {taskAction: "start", want: meta.ProcessOperate, ok: true},
		"取消托管":   {taskAction: "unregister", want: meta.ProcessOperate, ok: true},
		"更新托管信息": {taskAction: "update_register", want: meta.ProcessOperate, ok: true},
		"未知任务动作": {taskAction: "unknown", ok: false},
		"空任务动作":  {taskAction: "", ok: false},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := retryTaskAuthAction(c.taskAction)
			require.Equal(t, c.ok, ok)
			require.Equal(t, c.want, got)
		})
	}
}
