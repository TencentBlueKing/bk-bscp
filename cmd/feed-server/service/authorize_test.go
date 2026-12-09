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
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbfs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/feed-server"
	sfs "github.com/TencentBlueKing/bk-bscp/pkg/sf-share"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

const testBizID uint32 = 10

type fakeProjectEnvResolver struct{}

func (fakeProjectEnvResolver) ResolveProjectEnvByName(_ *kit.Kit, bizID uint32, projectKey, envName string) (
	uint32, uint32, error) {
	if bizID != testBizID {
		return 0, 0, status.Error(codes.NotFound, "biz not found")
	}
	projects := map[string]uint32{"project_alpha": 101, "project_beta": 202}
	envs := map[string]uint32{"dev": 11, "prod": 22}
	projectID, ok := projects[projectKey]
	if !ok {
		return 0, 0, status.Errorf(codes.NotFound, "project %q not found", projectKey)
	}
	envID, ok := envs[envName]
	if !ok {
		return 0, 0, status.Errorf(codes.NotFound, "env %q not found", envName)
	}
	return projectID, envID, nil
}

// fakeCredentials 中每个 token 只在一个项目内有效
type fakeCredentials map[string]uint32

func (f fakeCredentials) GetCred(_ *kit.Kit, bizID, projectID uint32, token string) (*types.CredentialCache, error) {
	if pid, ok := f[token]; ok && bizID == testBizID && pid == projectID {
		return &types.CredentialCache{Enabled: true, Scope: []string{"shared-cfg/*"}}, nil
	}
	return nil, status.Error(codes.NotFound, "credential not found in project")
}

func incomingCtx(t *testing.T, token string, header *sfs.SidecarMetaHeader) context.Context {
	md := metadata.Pairs("authorization", "Bearer "+token)
	if header != nil {
		raw, err := header.Encode()
		require.NoError(t, err)
		md.Set(constant.SidecarMetaKey, raw)
	}
	return metadata.NewIncomingContext(context.Background(), md)
}

func kvReq(projectKey, envName string) *pbfs.PullKvMetaReq {
	return &pbfs.PullKvMetaReq{
		BizId:   testBizID,
		AppMeta: &pbfs.AppMeta{App: "shared-cfg", ProjectKey: projectKey, EnvName: envName},
	}
}

func sidecarHeader(projectKey, envName string) *sfs.SidecarMetaHeader {
	return &sfs.SidecarMetaHeader{BizID: testBizID, Fingerprint: "fp", ProjectKey: projectKey, EnvName: envName}
}

func TestAuthorizeRejectsBodyProjectOutsideCredential(t *testing.T) {
	creds := fakeCredentials{"tok-alpha": 101}
	ctx := incomingCtx(t, "tok-alpha", sidecarHeader("project_alpha", "dev"))

	_, err := authorizeRequest(ctx, kvReq("project_beta", "prod"), testBizID, fakeProjectEnvResolver{}, creds)

	require.Error(t, err)
	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestAuthorizeBindsResolvedProjectEnv(t *testing.T) {
	creds := fakeCredentials{"tok-alpha": 101, "tok-beta": 202}

	cases := []struct {
		name          string
		token         string
		header        *sfs.SidecarMetaHeader
		req           *pbfs.PullKvMetaReq
		wantProjectID uint32
		wantEnvID     uint32
		wantHeaderKey string
		wantHeaderEnv string
	}{
		{
			name:          "sidecar header only",
			token:         "tok-alpha",
			header:        sidecarHeader("project_alpha", "dev"),
			req:           kvReq("", ""),
			wantProjectID: 101, wantEnvID: 11,
			wantHeaderKey: "project_alpha", wantHeaderEnv: "dev",
		},
		{
			name:          "legacy sidecar header filled from body",
			token:         "tok-alpha",
			header:        sidecarHeader("", ""),
			req:           kvReq("project_alpha", "dev"),
			wantProjectID: 101, wantEnvID: 11,
			wantHeaderKey: "project_alpha", wantHeaderEnv: "dev",
		},
		{
			name:          "http gateway without sidecar header",
			token:         "tok-alpha",
			header:        nil,
			req:           kvReq("project_alpha", "dev"),
			wantProjectID: 101, wantEnvID: 11,
			wantHeaderKey: "project_alpha", wantHeaderEnv: "dev",
		},
		{
			name:          "body overrides header with credential of body project",
			token:         "tok-beta",
			header:        sidecarHeader("project_alpha", "dev"),
			req:           kvReq("project_beta", "prod"),
			wantProjectID: 202, wantEnvID: 22,
			wantHeaderKey: "project_beta", wantHeaderEnv: "prod",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, err := authorizeRequest(incomingCtx(t, c.token, c.header), c.req, testBizID,
				fakeProjectEnvResolver{}, creds)
			require.NoError(t, err)

			projectID, envID, ok := getProjectEnv(ctx)
			require.True(t, ok)
			require.Equal(t, c.wantProjectID, projectID)
			require.Equal(t, c.wantEnvID, envID)

			im, err := sfs.ParseFeedIncomingContext(ctx)
			require.NoError(t, err)
			require.Equal(t, c.wantHeaderKey, im.Meta.ProjectKey)
			require.Equal(t, c.wantHeaderEnv, im.Meta.EnvName)
		})
	}
}
