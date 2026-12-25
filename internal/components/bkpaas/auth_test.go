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

package bkpaas

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/internal/components"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// loginUserInfoPath 登入服务查询票据归属的接口路径，需与 GetUserInfoByToken 实现保持一致
const loginUserInfoPath = "/user/get_info/"

// mockIsLogin 模拟 bk_login 统一登入服务的用户信息接口返回
func mockIsLogin(t *testing.T, body string) {
	t.Helper()

	restyClient := components.GetClient()
	oldTransport := restyClient.GetClient().Transport
	restyClient.SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, loginUserInfoPath, r.URL.Path)
		require.Equal(t, "test-ticket", r.URL.Query().Get("bk_ticket"))

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}))
	t.Cleanup(func() { restyClient.SetTransport(oldTransport) })
}

// TestGetUserInfoByTokenUsesLoginRespUsername 身份必须以登入服务返回的用户名为准，而不是回显客户端 bk_uid
// 响应体取自真实 /user/is_login/ 返回样例
func TestGetUserInfoByTokenUsesLoginRespUsername(t *testing.T) {
	mockIsLogin(t, `{"ret":0,"msg":"ok","data":{"username":"ticket_user"}}`)

	client := NewAuthLoginClient(&cc.LoginAuthSettings{Provider: BKLoginProvider})
	username, err := client.GetUserInfoByToken(context.Background(), "https://bklogin.example.com",
		"Ticket_User", "test-ticket")
	require.NoError(t, err)
	// 返回值来自响应，而不是请求中携带的 uid 大小写形式
	require.Equal(t, "ticket_user", username)
}

// TestGetUserInfoByTokenRejectsMismatchedBkUID 合法票据 + 篡改的 bk_uid 不允许冒充他人身份
func TestGetUserInfoByTokenRejectsMismatchedBkUID(t *testing.T) {
	mockIsLogin(t, `{"ret":0,"msg":"ok","data":{"username":"admin"}}`)

	client := NewAuthLoginClient(&cc.LoginAuthSettings{Provider: BKLoginProvider})
	username, err := client.GetUserInfoByToken(context.Background(), "https://bklogin.example.com",
		"victim", "test-ticket")
	require.Error(t, err)
	require.True(t, errors.Is(err, errf.ErrPermissionDenied))
	require.Empty(t, username)
}

// TestGetUserInfoByTokenFailsClosedWithoutUsername 拿不到票据归属时 Fail-Closed，禁止回退到客户端 uid
func TestGetUserInfoByTokenFailsClosedWithoutUsername(t *testing.T) {
	mockIsLogin(t, `{"ret":0,"msg":"ok"}`)

	client := NewAuthLoginClient(&cc.LoginAuthSettings{Provider: BKLoginProvider})
	username, err := client.GetUserInfoByToken(context.Background(), "https://bklogin.example.com",
		"dummyUser", "test-ticket")
	require.Error(t, err)
	require.Empty(t, username)
	require.False(t, errors.Is(err, errf.ErrPermissionDenied))
}

func TestGetTenantUserInfoByTokenUsesUserInfoEndpoint(t *testing.T) {
	cc.SetG(cc.GlobalSettings{
		Esb: cc.Esb{
			Endpoints: []string{"https://bkapi.example.com"},
			AppCode:   "test-app-code",
			AppSecret: "test-app-secret",
		},
	})

	client := components.GetClient()
	oldTransport := client.GetClient().Transport
	client.SetTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/api/bk-login/prod/login/api/v3/open/bk-tokens/userinfo/", r.URL.Path)
		require.Equal(t, "test-token", r.URL.Query().Get("bk_token"))
		require.Equal(t, constant.DefaultTenantID, r.Header.Get("X-Bk-Tenant-Id"))
		require.NotEmpty(t, r.Header.Get("X-Bkapi-Authorization"))

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{
				"code": 0,
				"message": "ok",
				"data": {
					"bk_username": "test-user",
					"tenant_id": "tencent",
					"time_zone": "Asia/Shanghai"
				}
			}`)),
		}, nil
	}))
	defer client.SetTransport(oldTransport)

	authClient := NewAuthLoginClient(&cc.LoginAuthSettings{Provider: BKPaaSProvider})
	info, err := authClient.GetTenantUserInfoByToken(context.Background(), "test-token")
	require.NoError(t, err)
	require.Equal(t, "test-user", info.BkUsername)
	require.Equal(t, "tencent", info.TenantID)
	require.Equal(t, "Asia/Shanghai", info.TimeZone)
}

func TestBuildAbsoluteUriDoesNotUseRequestHost(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://attacker.example/path?q=1", nil)

	require.Equal(t, "/path?q=1", buildAbsoluteUri("", r))
	require.Equal(t, "https://configured.example/path?q=1", buildAbsoluteUri("https://configured.example/", r))
	require.Equal(t, "/path?q=1", buildAbsoluteUri("configured.example", r))
}
