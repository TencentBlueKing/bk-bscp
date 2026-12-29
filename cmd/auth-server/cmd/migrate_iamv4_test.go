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

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
)

// 租户 ID 必须落在 kit 上，客户端只从 kit 取值填充 X-Bk-Tenant-Id。
func TestNewIAMV4KitCarriesTenantID(t *testing.T) {
	origin := iamV4TenantID
	t.Cleanup(func() { iamV4TenantID = origin })

	iamV4TenantID = "tenant-x"

	kt := newIAMV4Kit()
	require.Equal(t, "tenant-x", kt.TenantID)
	require.NotNil(t, kt.Ctx)
}

// 模型注册命令都得能指定租户；默认值留空，由租户模式决定，避免多租户环境带上 IAM 不认的 default。
func TestModelCommandsRegisterTenantFlag(t *testing.T) {
	for _, sub := range []*cobra.Command{
		migrateInitCmd, migrateInitIAMV4Cmd, migrateDiffIAMV4Cmd, migratePruneIAMV4Cmd,
	} {
		flag := sub.Flags().Lookup("tenant-id")
		require.NotNilf(t, flag, "command %q should register --tenant-id", sub.Use)
		require.Emptyf(t, flag.DefValue, "command %q should leave --tenant-id empty by default", sub.Use)
	}
}

func TestIAMV4CallbackHost(t *testing.T) {
	const backend = "https://bscp-api.example.com"
	const management = "https://bkapi.example.com/api/bk-apigateway/prod/"
	for _, tc := range []struct {
		name, configured, management, want string
	}{
		{"old chart", backend + "/", management, "https://bkapi.example.com/api/bk-bscp/test"},
		{"empty", "", management, "https://bkapi.example.com/api/bk-bscp/test"},
		{"domain gateway", "", "https://bk-apigateway.apigw.example.com/prod", "https://bk-bscp.apigw.example.com/test"},
		{"explicit", "https://bk-bscp.custom.example.com/test/", management, "https://bk-bscp.custom.example.com/test"},
		{"explicit path", "https://custom.example.com/api/bk-bscp/test/", "", "https://custom.example.com/api/bk-bscp/test"},
		{"wrong gateway", "https://bkapi.example.com/api/bkiam/test", management, ""},
		{"wrong stage", "https://bk-bscp.example.com/prod", management, ""},
		{"no gateway", backend, "", ""},
		{"unknown format", backend, "https://admin.example.com/", ""},
		{"direct", "https://other-api.example.com", management, ""},
		{"query", "https://gw.example.com/test?x=y", management, ""},
		{"relative", "/test", management, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := iamV4CallbackHost(tc.configured, backend, cc.ApiGateway{
				Name: "bk-bscp", Env: "test", Host: tc.management,
			})
			if tc.want == "" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			spec := buildSystemSpec(cc.IAMV4{CallbackHost: got})
			require.Equal(t, tc.want+"/api/v1/auth/iam/find/resource", spec.CallbackURL)
		})
	}
}
