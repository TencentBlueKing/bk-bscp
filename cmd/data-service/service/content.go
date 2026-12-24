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
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcontent "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/content"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

// CreateContent create content.
func (s *Service) CreateContent(ctx context.Context, req *pbds.CreateContentReq) (*pbds.CreateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	content := &table.Content{
		Spec:       req.Spec.ContentSpec(),
		Attachment: req.Attachment.ContentAttachment(),
		Revision: &table.CreatedRevision{
			Creator: grpcKit.User,
		},
	}
	id, err := s.dao.Content().Create(grpcKit, content)
	if err != nil {
		logs.Errorf("create content failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	resp := &pbds.CreateResp{Id: id}
	return resp, nil
}

// GetContent get content by id
func (s *Service) GetContent(ctx context.Context, req *pbds.GetContentReq) (*pbcontent.Content, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	content, err := s.dao.Content().Get(grpcKit, req.Id, req.BizId)
	if err != nil {
		logs.Errorf("list content failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	resp := pbcontent.PbContent(content)
	return resp, nil
}

// CheckContentSign checks whether the content sign belongs to the specified app or template space.
func (s *Service) CheckContentSign(ctx context.Context, req *pbds.CheckContentSignReq) (
	*pbds.CheckContentSignResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	appID, spaceID := req.GetAppId(), req.GetTemplateSpaceId()
	sign := strings.ToLower(req.GetSign())
	var exists bool
	var err error
	switch {
	case appID != 0 && spaceID == 0:
		exists, err = s.checkAppContentSign(grpcKit, req.GetBizId(), appID, sign)
	case spaceID != 0 && appID == 0:
		exists, err = s.checkTemplateSpaceContentSign(grpcKit, req.GetBizId(), spaceID, sign)
	default:
		return nil, status.Error(codes.InvalidArgument, "expected exactly one app or template space")
	}
	if err != nil {
		logs.Errorf("check content sign failed, biz_id: %d, app_id: %d, template_space_id: %d, err: %v, rid: %s",
			req.GetBizId(), req.GetAppId(), req.GetTemplateSpaceId(), err, grpcKit.Rid)
		return nil, err
	}

	return &pbds.CheckContentSignResp{Exists: exists}, nil
}

// checkAppContentSign 摘要可来自服务编辑态内容，也可来自服务已发布配置项/模板的渲染摘要或原文摘要。
func (s *Service) checkAppContentSign(grpcKit *kit.Kit, bizID, appID uint32, sign string) (bool, error) {
	exists, err := s.dao.Content().CheckSignExists(grpcKit, bizID, appID, sign)
	if err != nil || exists {
		return exists, err
	}

	exists, err = s.dao.ReleasedCI().CheckSignExists(grpcKit, bizID, appID, sign)
	if err != nil || exists {
		return exists, err
	}

	return s.dao.ReleasedAppTemplate().CheckSignExists(grpcKit, bizID, appID, sign)
}

// checkTemplateSpaceContentSign 只认模板空间版本表或历史已发布应用模板中的原文摘要；
// 渲染结果按服务归属校验，不能仅凭空间放行。模板版本删除后，历史发布记录仍保留原文摘要。
func (s *Service) checkTemplateSpaceContentSign(grpcKit *kit.Kit, bizID, spaceID uint32, sign string) (
	bool, error) {
	belongs, err := s.dao.TemplateSpace().CheckBizExists(grpcKit, bizID, spaceID)
	if err != nil || !belongs {
		return false, err
	}

	exists, err := s.dao.TemplateRevision().CheckSignExists(grpcKit, bizID, spaceID, sign)
	if err != nil || exists {
		return exists, err
	}

	return s.dao.ReleasedAppTemplate().CheckOriginSignExistsByTemplateSpace(grpcKit, bizID, spaceID, sign)
}
