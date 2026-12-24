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

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbapp "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/app"
	pbts "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/template-space"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

type fileSpaceData struct {
	pbds.DataClient
	space *pbts.TemplateSpace
	app   *pbapp.App
	err   error
}

func (d *fileSpaceData) GetFileTemplateSpace(_ context.Context, _ *pbds.GetTemplateSpaceByIDReq,
	_ ...grpc.CallOption) (*pbds.GetTemplateSpaceByIDResp, error) {
	return &pbds.GetTemplateSpaceByIDResp{Data: d.space}, d.err
}

func TestFileSpaceClassification(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		biz, owner, requested uint32
		spaceName             string
		want                  pbcs.CheckFileScopeResp_ResourceType
	}{
		{"legacy process", 2, 0, 0, constant.CONFIG_DELIVERY, pbcs.CheckFileScopeResp_PROCESS_TEMPLATE},
		{"process with project", 2, 0, 4, constant.CONFIG_DELIVERY, pbcs.CheckFileScopeResp_PROCESS_TEMPLATE},
		{"other business", 3, 0, 4, constant.CONFIG_DELIVERY, pbcs.CheckFileScopeResp_UNKNOWN},
		{"same name in project", 2, 4, 4, constant.CONFIG_DELIVERY, pbcs.CheckFileScopeResp_TEMPLATE},
		{"other global space", 2, 0, 4, "other", pbcs.CheckFileScopeResp_UNKNOWN},
		{"project inferred", 2, 5, 0, "ordinary", pbcs.CheckFileScopeResp_TEMPLATE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ds := &fileSpaceData{space: &pbts.TemplateSpace{Id: 9, Spec: &pbts.TemplateSpaceSpec{Name: tc.spaceName},
				Attachment: &pbts.TemplateSpaceAttachment{BizId: tc.biz, ProjectId: tc.owner}}}
			svc := Service{client: &ClientSet{DS: ds}}
			resp, err := svc.CheckFileScope(projectGRPCContext("alice"), &pbcs.CheckFileScopeReq{
				BizId: 2, ProjectId: tc.requested, TemplateSpaceId: 9,
			})
			require.NoError(t, err)
			require.Equal(t, tc.want, resp.ResourceType)
			require.Equal(t, tc.want != pbcs.CheckFileScopeResp_UNKNOWN, resp.Matches)
			if tc.want == pbcs.CheckFileScopeResp_TEMPLATE {
				require.Equal(t, tc.owner, resp.ProjectId)
				require.Zero(t, resp.EnvId)
			}
		})
	}
}

func (d *fileSpaceData) GetAppByID(_ context.Context, _ *pbds.GetAppByIDReq,
	_ ...grpc.CallOption) (*pbapp.App, error) {
	return d.app, d.err
}

func TestFileAppScope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		app     *pbapp.App
		matches bool
	}{
		{"actual scope", &pbapp.App{Id: 3, BizId: 2, ProjectId: 6, EnvId: 7}, true},
		{"other business", &pbapp.App{Id: 3, BizId: 8, ProjectId: 6, EnvId: 7}, false},
		{"other app", &pbapp.App{Id: 4, BizId: 2, ProjectId: 6, EnvId: 7}, false},
		{"missing project", &pbapp.App{Id: 3, BizId: 2, EnvId: 7}, false},
		{"missing env", &pbapp.App{Id: 3, BizId: 2, ProjectId: 6}, false},
		{"missing app", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := Service{client: &ClientSet{DS: &fileSpaceData{app: tc.app}}}
			resp, err := svc.CheckFileScope(projectGRPCContext("alice"), &pbcs.CheckFileScopeReq{BizId: 2, AppId: 3})
			require.NoError(t, err)
			require.Equal(t, tc.matches, resp.Matches)
			if tc.matches {
				require.Equal(t, uint32(6), resp.ProjectId)
				require.Equal(t, uint32(7), resp.EnvId)
			}
		})
	}
}
