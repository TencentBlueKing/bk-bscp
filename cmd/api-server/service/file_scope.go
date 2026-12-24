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
	"net/http"

	"github.com/go-chi/render"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

var errFileScope = status.Error(codes.PermissionDenied, "file resource does not belong to this scope")

type processFileKey struct{}

// fileScope 反查文件所属资源的项目和环境，供后续 IAM 校验使用。
func (p *proxy) fileScope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := p.verifyFileScope(kit.MustGetKit(r.Context())); err != nil {
			_ = render.Render(w, r, rest.GRPCErr(err))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// verifyFileScope 通过内部 RPC 反查服务或模板空间的项目和环境归属。
func (p *proxy) verifyFileScope(k *kit.Kit) error {
	if k.BizID == 0 || (k.AppID == 0) == (k.TmplSpaceID == 0) {
		return errFileScope
	}
	resp, err := p.cfgClient.CheckFileScope(k.RpcCtx(), &pbcs.CheckFileScopeReq{
		BizId: k.BizID, AppId: k.AppID, TemplateSpaceId: k.TmplSpaceID,
	})
	if err != nil {
		return err
	}
	if !resp.GetMatches() {
		return errFileScope
	}
	switch resp.GetResourceType() {
	case pbcs.CheckFileScopeResp_APP:
		if k.AppID == 0 || resp.ProjectId == 0 || resp.EnvId == 0 {
			return errFileScope
		}
		k.ProjectID, k.EnvID = resp.ProjectId, resp.EnvId
	case pbcs.CheckFileScopeResp_TEMPLATE:
		if k.TmplSpaceID == 0 || resp.ProjectId == 0 {
			return errFileScope
		}
		k.ProjectID, k.EnvID = resp.ProjectId, 0
	case pbcs.CheckFileScopeResp_PROCESS_TEMPLATE:
		if k.TmplSpaceID == 0 {
			return errFileScope
		}
		// 已有页面可能携带当前项目，业务级进程模板不继承该范围。
		k.ProjectID, k.EnvID = 0, 0
		k.Ctx = context.WithValue(k.Ctx, processFileKey{}, k.TmplSpaceID)
	default:
		return errFileScope
	}
	return nil
}

// authorizeFile 按文件操作校验 IAM 权限。服务文件按服务鉴权，普通模板按项目鉴权，进程模板按业务级进程配置权限鉴权。
func (s *repoService) authorizeFile(k *kit.Kit, action meta.Action) error {
	if k.AppID != 0 {
		return s.authorizer.Authorize(k, meta.AppAuthResources(k.BizID, k.ProjectID, k.EnvID, k.AppID, action)...)
	}
	if k.TmplSpaceID == 0 {
		return errFileScope
	}
	if k.Ctx != nil && k.Ctx.Value(processFileKey{}) == k.TmplSpaceID {
		// 文件上传时进程模板可能还未创建，所有上传步骤都校验创建权限。
		if action == meta.Update {
			action = meta.Create
		}
		return s.authorizer.Authorize(k,
			&meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: k.BizID},
			&meta.ResourceAttribute{Basic: meta.Basic{Type: meta.ProcConfigMgmt, Action: action}, BizID: k.BizID})
	}
	project := meta.ProjectViewResource(k.BizID, k.ProjectID)
	if action == meta.Update {
		project = meta.ProjectEditResource(k.BizID, k.ProjectID)
	}
	return s.authorizer.Authorize(k, &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: k.BizID}, project)
}
