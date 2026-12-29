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

package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/internal/runtime/gwparser"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/v4/model"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbas "github.com/TencentBlueKing/bk-bscp/pkg/protocol/auth-server"
)

// fakeVerifyClient 模拟 auth-server 的 IAMVerify，返回固定的下游错误或判定结果。
type fakeVerifyClient struct {
	pbas.AuthClient

	err        error
	authorized bool
}

func (f *fakeVerifyClient) IAMVerify(_ context.Context, _ *pbas.IAMVerifyReq,
	_ ...grpc.CallOption) (*pbas.IAMVerifyResp, error) {

	if f.err != nil {
		return nil, f.err
	}

	return &pbas.IAMVerifyResp{IsAuthorized: f.authorized}, nil
}

// 回调鉴权失败时响应必须是稳定文案：下游错误（auth-server 地址、连接细节）只落日志，
// 不能顺着响应体回给权限中心。
func TestIAMVerifyHidesDownstreamError(t *testing.T) {
	cc.SetG(cc.GlobalSettings{})
	downstream := errors.New(
		"rpc error: code = Unavailable desc = dial tcp 10.0.0.1:9513: connect: connection refused")
	a := authorizer{authClient: &fakeVerifyClient{err: downstream}}

	nextCalled := false
	h := a.IAMVerify(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { nextCalled = true }))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/iam/find/resource", nil)
	req.SetBasicAuth("bk_iam", "token")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	require.False(t, nextCalled, "failed verification must not reach the next handler")
	require.Equal(t, http.StatusBadRequest, rr.Code)

	body := rr.Body.String()
	require.Contains(t, body, "authorized failed")
	require.NotContains(t, body, "9513")
	require.NotContains(t, body, "10.0.0.1")
	require.NotContains(t, body, "connection refused")
}

// 凭证不匹配与下游错误返回同一句文案，调用方无法据此区分内部状态。
func TestIAMVerifyRejectsBadCredentialWithStableMessage(t *testing.T) {
	cc.SetG(cc.GlobalSettings{})
	a := authorizer{authClient: &fakeVerifyClient{}}

	h := a.IAMVerify(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("request with bad credential must not pass")
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/iam/find/resource", nil)
	// V3 沿用 SystemIDIAM。
	req.SetBasicAuth("other", "token")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	require.Contains(t, rr.Body.String(), "authorized failed")
}

func TestIAMV3BasicCallback(t *testing.T) {
	cc.SetG(cc.GlobalSettings{IAM: cc.IAM{Version: cc.IAMVersionV3}})
	t.Cleanup(func() { cc.SetG(cc.GlobalSettings{}) })
	a := authorizer{authClient: &fakeVerifyClient{authorized: true}}
	for _, name := range []string{"iam", "bk_iam"} {
		called := false
		req := httptest.NewRequest(http.MethodPost, model.CallbackPath, nil)
		req.SetBasicAuth(name, "token")
		a.IAMVerify(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			called = true
		})).ServeHTTP(httptest.NewRecorder(), req)
		require.Equal(t, name == "bk_iam", called)
	}
}

func TestIAMV4GatewayCallback(t *testing.T) {
	t.Cleanup(func() { cc.SetG(cc.GlobalSettings{}) })
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	parser, err := gwparser.NewJWTParser(string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub})))
	require.NoError(t, err)
	sign := func(app string, verified bool, ttl time.Duration) string {
		claims := jwt.MapClaims{"app": map[string]any{"app_code": app, "verified": verified}}
		if ttl != 0 {
			claims["exp"] = time.Now().Add(ttl).Unix()
		}
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		signed, signErr := token.SignedString(key)
		require.NoError(t, signErr)
		return signed
	}
	iam := sign("bk_iam_v4", true, time.Minute)
	audit := sign("bk_audit", true, time.Minute)
	for _, tc := range []struct {
		name, token, tenant, wantApp string
		single, noKey, appOnly       bool
	}{
		{name: "IAM app only", token: iam, tenant: "t1", appOnly: true, wantApp: "bk_iam_v4"},
		{name: "IAM app only single tenant", token: iam, single: true, appOnly: true, wantApp: "bk_iam_v4"},
		{name: "audit app only", token: audit, tenant: "t2", appOnly: true, wantApp: "bk_audit"},
		{name: "IAM", token: iam, tenant: "t1", wantApp: "bk_iam_v4"},
		{name: "audit", token: audit, tenant: "t2", wantApp: "bk_audit"},
		{name: "single tenant", token: iam, single: true, wantApp: "bk_iam_v4"},
		{name: "missing tenant", token: iam},
		{name: "ambiguous tenant", token: iam, tenant: "t1,t2"},
		{name: "missing key", token: audit, tenant: "t1", noKey: true},
		{name: "Basic only", tenant: "t1"},
		{name: "bad signature", token: iam + "invalid", tenant: "t1"},
		{name: "no expiration", token: sign("bk_iam_v4", true, 0), tenant: "t1"},
		{name: "expired", token: sign("bk_iam_v4", true, -time.Minute), tenant: "t1"},
		{name: "other app", token: sign("other", true, time.Minute), tenant: "t1"},
		{name: "unverified", token: sign("bk_audit", false, time.Minute), tenant: "t2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cc.SetG(cc.GlobalSettings{IAM: cc.IAM{Version: cc.IAMVersionV4},
				FeatureFlags: cc.FeatureFlags{EnableMultiTenantMode: !tc.single}})
			a := authorizer{gwParser: parser}
			if tc.noKey {
				a.gwParser = nil
			}
			req := httptest.NewRequest(http.MethodPost, model.CallbackPath, nil)
			req.Header.Set(constant.BKGWJWTTokenKey, tc.token)
			if tc.tenant != "" {
				req.Header.Set(constant.BkTenantID, tc.tenant)
			}
			// 纯应用态回调只携带网关 JWT 和多租户所需的租户头。
			if !tc.appOnly {
				req.SetBasicAuth("bk_iam", "legacy")
				req.Header.Set(constant.AppCodeKey, "bk_iam_v4")
				req.Header.Set(constant.UserKey, "admin")
				req.Header.Set("Grpc-Metadata-X-Bk-Tenant-Id", "other")
			}
			rr := httptest.NewRecorder()
			var got *kit.Kit
			a.IAMVerify(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = kit.MustGetKit(r.Context())
				require.Empty(t, r.Header.Get("Grpc-Metadata-X-Bk-Tenant-Id"))
				require.Equal(t, tc.wantApp, r.Header.Get(constant.AppCodeKey))
				require.Equal(t, "auth", r.Header.Get(constant.UserKey))
			})).ServeHTTP(rr, req)
			if tc.wantApp == "" {
				require.Nil(t, got)
				require.Equal(t, http.StatusBadRequest, rr.Code)
				require.Contains(t, rr.Body.String(), "authorized failed")
				return
			}
			require.Equal(t, http.StatusOK, rr.Code)
			require.NotNil(t, got)
			require.Equal(t, tc.wantApp, got.AppCode)
			require.Equal(t, "auth", got.User)
			require.NotEmpty(t, got.Rid)
			if tc.single {
				require.Equal(t, constant.DefaultTenantID, got.TenantID)
			} else {
				require.Equal(t, tc.tenant, got.TenantID)
			}
			downstream := kit.FromGrpcContext(got.InternalRpcCtx())
			require.NoError(t, downstream.Validate(true))
			require.Equal(t, "auth", downstream.User)
			require.Equal(t, tc.wantApp, downstream.AppCode)
			require.Equal(t, got.TenantID, downstream.TenantID)
		})
	}
}
