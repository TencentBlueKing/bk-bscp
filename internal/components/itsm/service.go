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

// Package itsm xxx
package itsm

import (
	"context"
	"fmt"

	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm/api"
	v2 "github.com/TencentBlueKing/bk-bscp/internal/components/itsm/v2"
	v4 "github.com/TencentBlueKing/bk-bscp/internal/components/itsm/v4"
	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
)

// NewITSMService new itsm service
func NewITSMService() Service {
	if cc.DataService().ITSM.EnableV4 {
		return &v4.ITSMV4Adapter{}
	}
	return &v2.ITSMV2Adapter{}
}

// Service xxx
type Service interface {
	CreateTicket(ctx context.Context, req api.CreateTicketReq) (*api.CreateTicketData, error)
	ApprovalTicket(ctx context.Context, req api.ApprovalTicketReq) error
	RevokedTicket(ctx context.Context, req api.ApprovalTicketReq) (*api.RevokedTicketResp, error)
	GetTicketStatus(ctx context.Context, req api.GetTicketStatusReq) (*api.GetTicketStatusDetail, error)
	GetApproveNodeResult(ctx context.Context, req api.GetApproveNodeResultReq) (*api.GetApproveNodeResultDetail, error)
	GetApproveResult(ctx context.Context, req api.GetApproveResultReq) (*api.ApproveResultData, error)
}

// itsmPrefixPolicy 描述当前部署下 ITSM 配置 key 的前缀规则。
type itsmPrefixPolicy struct {
	enableV4         bool
	enableTenantMode bool
	tenantMode       cc.TenantMode
}

// itsmConfigPrefix 按部署模式返回 ITSM 配置 key 的租户前缀。
func itsmConfigPrefix(tenantID string, policy itsmPrefixPolicy) string {
	if tenantID == "" {
		return ""
	}
	if tenantID == constant.DefaultTenantID {
		// 只有 ITSM V4 的有租户单租户部署，default 才是真实租户。
		// 注册任务按应用上的 default 写入 default- 前缀，读取必须使用同一前缀。
		// 无租户环境（prod、bkop）网关也会注入 default，继续按无前缀读取。
		if policy.enableV4 && policy.enableTenantMode && policy.tenantMode == cc.TenantModeSingle {
			return constant.DefaultTenantID + "-"
		}
		return ""
	}
	return tenantID + "-"
}

// tenantConfigPrefix 返回 ITSM 配置 key 的租户前缀。
func tenantConfigPrefix(tenantID string) string {
	setting := cc.DataService()
	return itsmConfigPrefix(tenantID, itsmPrefixPolicy{
		enableV4:         setting.ITSM.EnableV4,
		enableTenantMode: setting.FeatureFlags.EnableTenantMode,
		tenantMode:       setting.FeatureFlags.TenantMode,
	})
}

// BuildStateIDKey 获取stateID配置
func BuildStateIDKey(tenantID string, approveType table.ApproveType) string {
	prefix := tenantConfigPrefix(tenantID)

	if approveType == table.CountSign {
		return fmt.Sprintf("%s%s", prefix, constant.CreateCountSignApproveItsmStateID)
	}
	return fmt.Sprintf("%s%s", prefix, constant.CreateOrSignApproveItsmStateID)
}

// BuildWorkflowIDKey 获取创建审批单 workflow 配置 key
func BuildWorkflowIDKey(tenantID string) string {
	return fmt.Sprintf("%s%s", tenantConfigPrefix(tenantID), constant.CreateApproveItsmWorkflowID)
}
