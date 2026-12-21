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

package itsm

import (
	"os"
	"testing"

	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
)

func TestMain(m *testing.M) {
	// BuildStateIDKey 会读取 dataservice 配置。测试进程里先放入无租户配置，
	// 保证原有 default 归一化用例仍按无前缀断言，且不会因 runtime 未初始化而 panic。
	cc.InitRuntime(&cc.DataServiceSetting{})
	os.Exit(m.Run())
}

func TestBuildStateIDKey(t *testing.T) {
	tests := []struct {
		name        string
		tenantID    string
		approveType table.ApproveType
		want        string
	}{
		{
			name:        "空租户不加前缀-或签",
			tenantID:    "",
			approveType: table.OrSign,
			want:        constant.CreateOrSignApproveItsmStateID,
		},
		{
			name:        "空租户不加前缀-会签",
			tenantID:    "",
			approveType: table.CountSign,
			want:        constant.CreateCountSignApproveItsmStateID,
		},
		{
			// 网关在非多租户上云环境默认注入 X-Bk-Tenant-Id: default，
			// 配置写入侧按空租户落库（无前缀），读取侧须把 default 归一化为无租户。
			name:        "default租户归一化为无租户-或签",
			tenantID:    constant.DefaultTenantID,
			approveType: table.OrSign,
			want:        constant.CreateOrSignApproveItsmStateID,
		},
		{
			name:        "default租户归一化为无租户-会签",
			tenantID:    constant.DefaultTenantID,
			approveType: table.CountSign,
			want:        constant.CreateCountSignApproveItsmStateID,
		},
		{
			name:        "真实租户保留前缀-或签",
			tenantID:    "tenant_a",
			approveType: table.OrSign,
			want:        "tenant_a-" + constant.CreateOrSignApproveItsmStateID,
		},
		{
			name:        "真实租户保留前缀-会签",
			tenantID:    "tenant_a",
			approveType: table.CountSign,
			want:        "tenant_a-" + constant.CreateCountSignApproveItsmStateID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildStateIDKey(tt.tenantID, tt.approveType); got != tt.want {
				t.Errorf("BuildStateIDKey(%q, %q) = %q, want %q", tt.tenantID, tt.approveType, got, tt.want)
			}
		})
	}
}

func TestBuildWorkflowIDKey(t *testing.T) {
	tests := []struct {
		name     string
		tenantID string
		want     string
	}{
		{
			name:     "空租户不加前缀",
			tenantID: "",
			want:     constant.CreateApproveItsmWorkflowID,
		},
		{
			// 与 stateID 同源问题：网关注入的 default 须归一化为无租户，
			// 否则拼出 default-create_approve_itsm_workflow_id 查不到注册时的无前缀 key。
			name:     "default租户归一化为无租户",
			tenantID: constant.DefaultTenantID,
			want:     constant.CreateApproveItsmWorkflowID,
		},
		{
			name:     "真实租户保留前缀",
			tenantID: "tenant_a",
			want:     "tenant_a-" + constant.CreateApproveItsmWorkflowID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildWorkflowIDKey(tt.tenantID); got != tt.want {
				t.Errorf("BuildWorkflowIDKey(%q) = %q, want %q", tt.tenantID, got, tt.want)
			}
		})
	}
}

func TestItsmConfigPrefix(t *testing.T) {
	noTenantV2 := itsmPrefixPolicy{}
	noTenantV4 := itsmPrefixPolicy{enableV4: true}
	singleV2 := itsmPrefixPolicy{enableTenantMode: true, tenantMode: cc.TenantModeSingle}
	singleV4 := itsmPrefixPolicy{enableV4: true, enableTenantMode: true, tenantMode: cc.TenantModeSingle}
	multiV4 := itsmPrefixPolicy{enableV4: true, enableTenantMode: true, tenantMode: cc.TenantModeMulti}

	tests := []struct {
		name     string
		tenantID string
		policy   itsmPrefixPolicy
		want     string
	}{
		{name: "空租户不加前缀", tenantID: "", policy: singleV4, want: ""},
		{name: "无租户V2的default不加前缀", tenantID: constant.DefaultTenantID, policy: noTenantV2, want: ""},
		{name: "无租户V4的default不加前缀", tenantID: constant.DefaultTenantID, policy: noTenantV4, want: ""},
		{name: "单租户V2的default不加前缀", tenantID: constant.DefaultTenantID, policy: singleV2, want: ""},
		{name: "单租户V4的default保留前缀", tenantID: constant.DefaultTenantID, policy: singleV4, want: "default-"},
		{name: "多租户真实租户保留前缀", tenantID: "tenant_a", policy: multiV4, want: "tenant_a-"},
		{name: "多租户default仍按无前缀兼容", tenantID: constant.DefaultTenantID, policy: multiV4, want: ""},
		{name: "无租户真实租户仍保留前缀", tenantID: "tenant_a", policy: noTenantV4, want: "tenant_a-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := itsmConfigPrefix(tt.tenantID, tt.policy); got != tt.want {
				t.Errorf("itsmConfigPrefix(%q) = %q, want %q", tt.tenantID, got, tt.want)
			}
		})
	}
}
