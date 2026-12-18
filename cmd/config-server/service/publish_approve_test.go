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
	"strings"
	"testing"

	"google.golang.org/grpc/metadata"

	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
)

// recordingAuthorizer 记录鉴权资源并固定返回无权限
type recordingAuthorizer struct {
	auth.Authorizer

	resources []*meta.ResourceAttribute
}

func (a *recordingAuthorizer) Authorize(_ *kit.Kit, resources ...*meta.ResourceAttribute) error {
	a.resources = resources
	return errors.New("no permission")
}

func approveCtx(user string) context.Context {
	return metadata.NewIncomingContext(context.Background(),
		metadata.Pairs(strings.ToLower(constant.UserKey), user))
}

// TestApproveRequiresBizAccess 审批与驳回也必须校验调用方的业务访问资格
func TestApproveRequiresBizAccess(t *testing.T) {
	a := &recordingAuthorizer{}
	s := &Service{authorizer: a}

	req := &pbcs.ApproveReq{
		BizId:         100,
		AppId:         1,
		ReleaseId:     2,
		PublishStatus: string(table.PendingPublish),
	}
	if _, err := s.Approve(approveCtx("alice"), req); err == nil {
		t.Fatal("approve without biz access must be rejected")
	}

	if len(a.resources) != 1 {
		t.Fatalf("approve should only require biz access, got %d resources", len(a.resources))
	}
	got := a.resources[0]
	if got.Basic.Type != meta.Biz || got.Basic.Action != meta.FindBusinessResource {
		t.Fatalf("expect biz/find_business_resource, got %s/%s", got.Basic.Type, got.Basic.Action)
	}
	if got.BizID != 100 {
		t.Fatalf("expect biz 100, got %d", got.BizID)
	}
}

// TestRevokeApproveRequiresPublish 撤销与上线沿用上线版本权限
func TestRevokeApproveRequiresPublish(t *testing.T) {
	a := &recordingAuthorizer{}
	s := &Service{authorizer: a}

	req := &pbcs.ApproveReq{
		BizId:         100,
		AppId:         1,
		ReleaseId:     2,
		PublishStatus: string(table.RevokedPublish),
	}
	if _, err := s.Approve(approveCtx("alice"), req); err == nil {
		t.Fatal("revoke without publish permission must be rejected")
	}

	got := a.resources[len(a.resources)-1]
	if got.Basic.Type != meta.App || got.Basic.Action != meta.Publish {
		t.Fatalf("expect app/publish, got %s/%s", got.Basic.Type, got.Basic.Action)
	}
}
