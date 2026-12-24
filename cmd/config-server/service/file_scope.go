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

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

// CheckFileScope 仅供文件接口查询归属，读写权限由 API Server 按操作校验。
func (s *Service) CheckFileScope(ctx context.Context, r *pbcs.CheckFileScopeReq) (*pbcs.CheckFileScopeResp, error) {
	k := kit.FromGrpcContext(ctx)
	result := &pbcs.CheckFileScopeResp{}
	if r.BizId == 0 || (r.AppId == 0) == (r.TemplateSpaceId == 0) {
		return result, nil
	}
	if r.AppId != 0 {
		app, err := s.client.DS.GetAppByID(k.RpcCtx(), &pbds.GetAppByIDReq{
			AppId: r.AppId,
		})
		if err != nil {
			return nil, err
		}
		result.ResourceType = pbcs.CheckFileScopeResp_APP
		result.Matches = app.GetId() == r.AppId && app.GetBizId() == r.BizId && app.GetProjectId() != 0 && app.GetEnvId() != 0
		result.ProjectId, result.EnvId = app.GetProjectId(), app.GetEnvId()
		return result, nil
	}
	// 先确认空间身份，避免进程模板触发默认项目创建或环境查询。
	resp, err := s.client.DS.GetFileTemplateSpace(k.RpcCtx(), &pbds.GetTemplateSpaceByIDReq{
		BizId: r.BizId, Id: r.TemplateSpaceId,
	})
	if err != nil {
		return nil, err
	}
	space := resp.GetData()
	if space.GetId() != r.TemplateSpaceId || space.GetAttachment().GetBizId() != r.BizId {
		return result, nil
	}
	project := space.GetAttachment().GetProjectId()
	if project == constant.GlobalProjectID {
		if space.GetSpec().GetName() == constant.CONFIG_DELIVERY {
			result.Matches = true
			result.ResourceType = pbcs.CheckFileScopeResp_PROCESS_TEMPLATE
		}
		return result, nil
	}
	result.Matches = true
	result.ResourceType = pbcs.CheckFileScopeResp_TEMPLATE
	result.ProjectId = project
	return result, nil
}
