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

package apigw

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/docs"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/v4/model"
)

const (
	pathSyncApi          = "/api/v1/apis/bk-bscp/sync/"
	pathSyncStage        = "/api/v1/apis/bk-bscp/stages/sync/"
	pathSyncResources    = "/api/v1/apis/bk-bscp/resources/sync/"
	pathImportDocs       = "/api/v1/apis/bk-bscp/resource-docs/import/by-swagger/"
	pathLatestVersion    = "/api/v1/apis/bk-bscp/resource_versions/latest/"
	pathCreateVersion    = "/api/v1/apis/bk-bscp/resource_versions/"
	pathRelease          = "/api/v1/apis/bk-bscp/resource_versions/release/"
	pathSyncMcpServers   = "/api/v2/sync/gateways/bk-bscp/stages/prod/mcp-servers/"
	pathGrantPermissions = "/api/v2/sync/gateways/bk-bscp/permissions/grant/"
)

func releaseSwaggerWith(t *testing.T, f *fakeGateway, opt cc.ApiGateway, iamV4 bool) error {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)

	opt.Host = srv.URL
	opt.Name = "bk-bscp"
	opt.Env = "prod"
	esbOpt := cc.Esb{AppCode: "bk-bscp", AppSecret: "secret", BscpHost: "http://bscp-api.example.com"}
	return ReleaseSwagger(esbOpt, opt, "zh", "1.0.0+20261207000000", iamV4)
}

// requestPaths 用于校验发布步骤，多批连续的文档导入视为同一步。
func requestPaths(f *fakeGateway) []string {
	paths := make([]string, 0, len(f.requests))
	for _, r := range f.requests {
		if r.path == pathImportDocs && len(paths) > 0 && paths[len(paths)-1] == pathImportDocs {
			continue
		}
		paths = append(paths, r.path)
	}
	return paths
}

func TestReleaseSwagger(t *testing.T) {
	cases := []struct {
		name      string
		opt       cc.ApiGateway
		wantPaths []string
	}{
		{
			name:      "all disabled",
			opt:       cc.ApiGateway{},
			wantPaths: []string{},
		},
		{
			name: "auto register syncs gateway, resources and mcp",
			opt:  cc.ApiGateway{AutoRegister: true},
			wantPaths: []string{pathSyncApi, pathSyncStage, pathSyncResources, pathImportDocs, pathLatestVersion,
				pathCreateVersion, pathRelease, pathSyncMcpServers, pathGrantPermissions},
		},
		{
			name:      "auto register mcp only syncs mcp",
			opt:       cc.ApiGateway{AutoRegisterMcp: true},
			wantPaths: []string{pathSyncMcpServers, pathGrantPermissions},
		},
		{
			name: "auto register takes precedence over auto register mcp",
			opt:  cc.ApiGateway{AutoRegister: true, AutoRegisterMcp: true},
			wantPaths: []string{pathSyncApi, pathSyncStage, pathSyncResources, pathImportDocs, pathLatestVersion,
				pathCreateVersion, pathRelease, pathSyncMcpServers, pathGrantPermissions},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeGateway{}
			if err := releaseSwaggerWith(t, f, c.opt, false); err != nil {
				t.Fatalf("release swagger: %v", err)
			}
			if got := requestPaths(f); !reflect.DeepEqual(got, c.wantPaths) {
				t.Fatalf("request paths = %v, want %v", got, c.wantPaths)
			}
		})
	}
}

func TestReleaseSwaggerAllowsRouteChange(t *testing.T) {
	f := &fakeGateway{}
	require.NoError(t, releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegister: true}, false))

	for _, r := range f.requests {
		if r.path != pathSyncResources {
			continue
		}
		var body map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(r.body, &body))
		require.JSONEq(t, "true", string(body["allow_route_change"]))
		require.JSONEq(t, "false", string(body["delete"]))
		swagger, err := docs.Assets.ReadFile("swagger/bkapigw/swagger.json")
		require.NoError(t, err)
		var content string
		require.NoError(t, json.Unmarshal(body["content"], &content))
		require.Equal(t, string(swagger), content)
		return
	}
	t.Fatal("missing resource sync request")
}

func TestSyncResourcesRejectsHTTPError(t *testing.T) {
	gw, _ := newTestApiGw(t, &fakeGateway{status: http.StatusBadRequest})
	_, err := gw.SyncResources("bk-bscp", &SyncResourcesReq{})
	require.ErrorContains(t, err, "400")
}

func TestReleaseSwaggerMcpOnlyGatewayError(t *testing.T) {
	f := &fakeGateway{status: http.StatusBadRequest}
	err := releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegisterMcp: true}, false)
	if !errors.Is(err, ErrMcpSync) {
		t.Fatalf("err = %v, want ErrMcpSync", err)
	}
	if got := requestPaths(f); !reflect.DeepEqual(got, []string{pathSyncMcpServers}) {
		t.Fatalf("request paths = %v, want only mcp sync", got)
	}
}

func TestReleaseIAMV4Callback(t *testing.T) {
	f := &fakeGateway{}
	require.NoError(t, releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegister: true}, true))
	require.Equal(t, []string{pathSyncApi, pathSyncStage, pathSyncResources, pathImportDocs, pathLatestVersion,
		pathCreateVersion, pathRelease, pathGrantPermissions, pathGrantPermissions,
		pathSyncMcpServers, pathGrantPermissions}, requestPaths(f))
	release := slices.IndexFunc(f.requests, func(r recordedRequest) bool { return r.path == pathRelease })
	for i, app := range []string{"bk_iam_v4", "bk_audit"} {
		var grant GrantPermissionsReq
		require.NoError(t, json.Unmarshal(f.requests[release+1+i].body, &grant))
		require.Equal(t, GrantPermissionsReq{
			TargetAppCode: app, GrantDimension: "resource", ResourceNames: []string{"Auth_PullResource"},
		}, grant)
	}
}

func TestIAMCallbackGrantFailure(t *testing.T) {
	f := &fakeGateway{status: http.StatusForbidden}
	gw, _ := newTestApiGw(t, f)
	require.ErrorContains(t, grantIAMCallback(gw, "bk-bscp"), "bk_iam_v4")
	require.Equal(t, []string{pathGrantPermissions}, requestPaths(f))
}

func TestIAMCallbackGatewayPolicy(t *testing.T) {
	data, err := docs.Assets.ReadFile("swagger/bkapigw/swagger.json")
	require.NoError(t, err)
	var doc struct {
		Paths map[string]map[string]struct {
			ID     string          `json:"operationId"`
			Policy json.RawMessage `json:"x-bk-apigateway-resource"`
		} `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))
	op := doc.Paths[model.CallbackPath]["post"]
	require.Equal(t, "Auth_PullResource", op.ID)
	require.JSONEq(t, `{
		"isPublic": false, "allowApplyPermission": false,
		"authConfig":{"appVerifiedRequired":true,"userVerifiedRequired":false,"resourcePermissionRequired":true}
	}`, string(op.Policy))
}
