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
		exists, err = s.dao.Content().CheckSignExists(grpcKit, req.GetBizId(), appID, sign)
	case spaceID != 0 && appID == 0:
		exists, err = s.dao.TemplateRevision().CheckSignExists(grpcKit, req.GetBizId(), spaceID, sign)
	default:
		return nil, status.Error(codes.InvalidArgument, "expected exactly one app or template space")
	}
	if err != nil {
		logs.Errorf("check content sign failed, biz_id: %d, app_id: %d, err: %v, rid: %s",
			req.GetBizId(), req.GetAppId(), err, grpcKit.Rid)
		return nil, err
	}

	return &pbds.CheckContentSignResp{Exists: exists}, nil
}
