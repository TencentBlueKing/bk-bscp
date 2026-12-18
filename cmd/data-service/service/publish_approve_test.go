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
	"testing"

	"google.golang.org/grpc/metadata"

	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm/api"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

func itsmBoolPtr(b bool) *bool {
	return &b
}

// pendingStrategy 构造会签中、待审批的策略
func pendingStrategy() *table.Strategy {
	return &table.Strategy{
		Spec: &table.StrategySpec{
			PublishStatus:    table.PendingApproval,
			PublishType:      table.Immediately,
			ApproveType:      string(table.CountSign),
			Approver:         "alice,bob",
			ApproverProgress: "alice,bob",
		},
	}
}

// TestApproveRejectsAnonymousCaller 公共审批入口不接受无登录用户的调用
func TestApproveRejectsAnonymousCaller(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(),
		metadata.Pairs(strings.ToLower(constant.UserKey), ""))

	if _, err := (&Service{}).Approve(ctx, &pbds.ApproveReq{}); err == nil {
		t.Fatal("anonymous approve must be rejected before touching any data")
	}
}

// TestPassApproveRejectsNonApprover 非当前审批人不能通过审批，伪造 approved_by 也无效
func TestPassApproveRejectsNonApprover(t *testing.T) {
	cases := []struct {
		name string
		kt   *kit.Kit
		req  *pbds.ApproveReq
	}{
		{
			name: "非审批人",
			kt:   &kit.Kit{User: "mallory"},
			req:  &pbds.ApproveReq{},
		},
		{
			name: "非审批人伪造审批人列表",
			kt:   &kit.Kit{User: "mallory"},
			req:  &pbds.ApproveReq{ApprovedBy: []string{"alice", "bob"}},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := (&Service{}).passApprove(c.kt, nil, c.req, pendingStrategy(), approveModeHuman); err == nil {
				t.Fatal("non approver must not pass the approval")
			}
		})
	}
}

// TestPassApproveCountersign 会签：人工审批按剩余审批人推进，ITSM 终态同步直接待上线
func TestPassApproveCountersign(t *testing.T) {
	content, err := (&Service{}).passApprove(&kit.Kit{User: "alice"}, nil, &pbds.ApproveReq{},
		pendingStrategy(), approveModeHuman)
	if err != nil {
		t.Fatalf("approver pass approval failed: %v", err)
	}
	if got := content["approver_progress"]; got != "bob" {
		t.Fatalf("expect remaining approver \"bob\", got %v", got)
	}
	if got := content["publish_status"]; got != table.PendingApproval {
		t.Fatalf("expect publish status %s, got %v", table.PendingApproval, got)
	}

	// ITSM 已经给出通过结论时由系统内部同步，直接进入待上线
	content, err = (&Service{}).passApprove(&kit.Kit{User: "itsm_sync"}, nil,
		&pbds.ApproveReq{ApprovedBy: []string{"alice"}}, pendingStrategy(), approveModeItsm)
	if err != nil {
		t.Fatalf("itsm sync pass approval failed: %v", err)
	}
	if got := content["publish_status"]; got != table.PendingPublish {
		t.Fatalf("expect publish status %s, got %v", table.PendingPublish, got)
	}
	if got := content["approver_progress"]; got != "alice,bob" {
		t.Fatalf("expect approver progress \"alice,bob\", got %v", got)
	}
}

// TestRejectApproveRejectsForgedApprovers 驳回只能由当前审批人发起，系统同步才认 ITSM 结论中的审批人
func TestRejectApproveRejectsForgedApprovers(t *testing.T) {
	if _, err := (&Service{}).rejectApprove(&kit.Kit{User: "mallory"},
		&pbds.ApproveReq{Reason: "not allowed", ApprovedBy: []string{"alice"}},
		pendingStrategy(), approveModeHuman); err == nil {
		t.Fatal("non approver must not reject the approval by forging approved_by")
	}

	content, err := (&Service{}).rejectApprove(&kit.Kit{User: "itsm_sync"},
		&pbds.ApproveReq{Reason: "rejected by itsm", ApprovedBy: []string{"alice"}},
		pendingStrategy(), approveModeItsm)
	if err != nil {
		t.Fatalf("itsm sync reject approval failed: %v", err)
	}
	if got := content["approver_progress"]; got != "alice" {
		t.Fatalf("expect rejector \"alice\", got %v", got)
	}
	if got := content["publish_status"]; got != table.RejectedApproval {
		t.Fatalf("expect publish status %s, got %v", table.RejectedApproval, got)
	}
}

// TestApplyItsmVerdict 审批状态必须由 ITSM 结论决定，调用方传入的状态与审批人不被采信
func TestApplyItsmVerdict(t *testing.T) {
	passed := &api.ApproveResultData{Result: itsmBoolPtr(true), PassUsers: []string{"alice"}}
	rejected := &api.ApproveResultData{
		Result:      itsmBoolPtr(false),
		RejectUsers: []string{"bob"},
		Reasons:     []string{"risk"},
	}

	t.Run("系统同步采信通过结论并覆盖伪造审批人", func(t *testing.T) {
		kt := &kit.Kit{User: "itsm_sync"}
		req := &pbds.ApproveReq{
			PublishStatus: string(table.RejectedApproval),
			ApprovedBy:    []string{"mallory"},
		}
		got, message, skip, err := applyItsmVerdict(kt, req, approveModeItsm, passed)
		if err != nil || skip {
			t.Fatalf("unexpected result, err: %v, skip: %v", err, skip)
		}
		if got.PublishStatus != string(table.PendingPublish) {
			t.Fatalf("expect %s, got %s", table.PendingPublish, got.PublishStatus)
		}
		if len(got.ApprovedBy) != 1 || got.ApprovedBy[0] != "alice" {
			t.Fatalf("expect approver from itsm, got %v", got.ApprovedBy)
		}
		if kt.User != "alice" {
			t.Fatalf("expect operator from itsm, got %s", kt.User)
		}
		if message == "" {
			t.Fatal("expect message for itsm sync")
		}
	})

	t.Run("系统同步采信拒绝结论", func(t *testing.T) {
		got, _, skip, err := applyItsmVerdict(&kit.Kit{User: "itsm_sync"},
			&pbds.ApproveReq{PublishStatus: string(table.PendingPublish)}, approveModeItsm, rejected)
		if err != nil || skip {
			t.Fatalf("unexpected result, err: %v, skip: %v", err, skip)
		}
		if got.PublishStatus != string(table.RejectedApproval) {
			t.Fatalf("expect %s, got %s", table.RejectedApproval, got.PublishStatus)
		}
		if got.Reason != "risk" {
			t.Fatalf("expect reason from itsm, got %s", got.Reason)
		}
	})

	t.Run("人工入口驳回不因 ITSM 已通过而改变动作", func(t *testing.T) {
		got, _, _, err := applyItsmVerdict(&kit.Kit{User: "alice"},
			&pbds.ApproveReq{PublishStatus: string(table.RejectedApproval)}, approveModeHuman, passed)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if got.PublishStatus != string(table.RejectedApproval) {
			t.Fatalf("expect %s, got %s", table.RejectedApproval, got.PublishStatus)
		}
	})
}

// TestMatchItsmTicketStrategy v4 回调按 ticket.id、v2 回调按 ticket.sn 匹配发布策略
func TestMatchItsmTicketStrategy(t *testing.T) {
	strategies := []*table.Strategy{
		{Spec: &table.StrategySpec{ItsmTicketSn: ""}},
		{Spec: &table.StrategySpec{ItsmTicketSn: "SN-1"}},
		{Spec: &table.StrategySpec{ItsmTicketSn: "SN-2"}},
	}

	if got := matchItsmTicketStrategy(strategies, "SN-1", ""); got == nil || got.Spec.ItsmTicketSn != "SN-1" {
		t.Fatalf("v4 ticket id match failed, got %v", got)
	}
	if got := matchItsmTicketStrategy(strategies, "", "SN-2"); got == nil || got.Spec.ItsmTicketSn != "SN-2" {
		t.Fatalf("v2 ticket sn match failed, got %v", got)
	}
	if got := matchItsmTicketStrategy(strategies, "unknown", ""); got != nil {
		t.Fatalf("unexpected strategy matched: %v", got)
	}
	if got := matchItsmTicketStrategy(strategies, "", ""); got != nil {
		t.Fatalf("empty ticket must not match strategy without sn: %v", got)
	}
}

// TestValidateCallbackToken v2 回调没有 token 通道不强制校验，v4 必须与工单记录一致
func TestValidateCallbackToken(t *testing.T) {
	strategy := &table.Strategy{Spec: &table.StrategySpec{ItsmCallbackToken: "token-a"}}

	if err := validateCallbackToken(false, strategy, ""); err != nil {
		t.Fatalf("v2 callback must skip token validate: %v", err)
	}
	if err := validateCallbackToken(true, strategy, "token-a"); err != nil {
		t.Fatalf("matched token must pass: %v", err)
	}
	if err := validateCallbackToken(true, strategy, "token-b"); err == nil {
		t.Fatal("mismatched token must be rejected")
	}
	// 兼容存量工单：未记录 token 时不校验
	if err := validateCallbackToken(true, &table.Strategy{Spec: &table.StrategySpec{}}, "any"); err != nil {
		t.Fatalf("legacy strategy without token must pass: %v", err)
	}
}

// TestMatchProgressUser 审批人队列匹配不允许空用户或子串误命中
func TestMatchProgressUser(t *testing.T) {
	cases := []struct {
		progress string
		user     string
		expect   string
	}{
		{"alice,bob", "bob", "bob"},
		{"alice,bob", "alic", ""},
		{"alice,bob", "", ""},
		{"", "alice", ""},
	}

	for _, c := range cases {
		if got := matchProgressUser(c.progress, c.user); got != c.expect {
			t.Fatalf("progress %q user %q: expect %q, got %q", c.progress, c.user, c.expect, got)
		}
	}
}
