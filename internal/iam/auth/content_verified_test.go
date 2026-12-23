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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbas "github.com/TencentBlueKing/bk-bscp/pkg/protocol/auth-server"
)

type fakeSpaceClient struct {
	pbas.AuthClient

	appSpace    *pbas.Space
	tmplSpace   *pbas.Space
	lastTmplReq *pbas.QuerySpaceByTemplateSpaceIDReq
}

func (f *fakeSpaceClient) QuerySpaceByAppID(ctx context.Context, in *pbas.QuerySpaceByAppIDReq,
	opts ...grpc.CallOption) (*pbas.Space, error) {
	return f.appSpace, nil
}

func (f *fakeSpaceClient) QuerySpaceByTemplateSpaceID(ctx context.Context,
	in *pbas.QuerySpaceByTemplateSpaceIDReq, opts ...grpc.CallOption) (*pbas.Space, error) {
	f.lastTmplReq = in
	return f.tmplSpace, nil
}

func contentReqWithKit(bizID uint32, headers map[string]string) *http.Request {
	req := httptest.NewRequest(http.MethodPut, "/api/v1/biz/2/content/upload", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	kt := &kit.Kit{Ctx: context.Background(), BizID: bizID, User: "user"}
	return req.WithContext(kit.WithKit(req.Context(), kt))
}

func TestContentVerifiedRejectsSpaceFromOtherBiz(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { nextCalled = true })

	t.Run("app belongs to another biz", func(t *testing.T) {
		nextCalled = false
		a := authorizer{authClient: &fakeSpaceClient{appSpace: &pbas.Space{SpaceId: "9"}}}
		req := contentReqWithKit(2, map[string]string{constant.AppIDHeaderKey: "3"})
		rr := httptest.NewRecorder()
		a.ContentVerified(next).ServeHTTP(rr, req)
		require.Equal(t, http.StatusForbidden, rr.Code)
		require.False(t, nextCalled)
	})

	t.Run("app belongs to current biz", func(t *testing.T) {
		nextCalled = false
		var gotKit *kit.Kit
		appNext := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			nextCalled = true
			gotKit = kit.MustGetKit(r.Context())
		})
		a := authorizer{authClient: &fakeSpaceClient{appSpace: &pbas.Space{SpaceId: "2"}}}
		req := contentReqWithKit(2, map[string]string{constant.AppIDHeaderKey: "3"})
		rr := httptest.NewRecorder()
		a.ContentVerified(appNext).ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)
		require.True(t, nextCalled)
		require.Equal(t, uint32(3), gotKit.AppID)
		require.Zero(t, gotKit.TmplSpaceID)
	})

	t.Run("template space belongs to another biz", func(t *testing.T) {
		nextCalled = false
		client := &fakeSpaceClient{tmplSpace: &pbas.Space{SpaceId: "9"}}
		a := authorizer{authClient: client}
		req := contentReqWithKit(2, map[string]string{constant.TmplSpaceIDHeaderKey: "7"})
		rr := httptest.NewRecorder()
		a.ContentVerified(next).ServeHTTP(rr, req)
		require.Equal(t, http.StatusForbidden, rr.Code)
		require.False(t, nextCalled)
		require.Equal(t, uint32(2), client.lastTmplReq.GetBizId())
		require.Equal(t, uint32(7), client.lastTmplReq.GetTemplateSpaceId())
	})

	t.Run("template space belongs to current biz", func(t *testing.T) {
		nextCalled = false
		var gotKit *kit.Kit
		spaceNext := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			nextCalled = true
			gotKit = kit.MustGetKit(r.Context())
		})
		a := authorizer{authClient: &fakeSpaceClient{tmplSpace: &pbas.Space{SpaceId: "2"}}}
		req := contentReqWithKit(2, map[string]string{constant.TmplSpaceIDHeaderKey: "7"})
		rr := httptest.NewRecorder()
		a.ContentVerified(spaceNext).ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)
		require.True(t, nextCalled)
		require.Zero(t, gotKit.AppID)
		require.Equal(t, uint32(7), gotKit.TmplSpaceID)
	})
}

func TestAppVerifiedRejectsAppFromOtherBiz(t *testing.T) {
	for _, tc := range []struct {
		name       string
		spaceID    string
		wantCode   int
		wantCalled bool
	}{
		{name: "mismatch", spaceID: "9", wantCode: http.StatusForbidden, wantCalled: false},
		{name: "match", spaceID: "2", wantCode: http.StatusOK, wantCalled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			a := authorizer{authClient: &fakeSpaceClient{appSpace: &pbas.Space{SpaceId: tc.spaceID}}}
			r := chi.NewRouter()
			r.With(a.AppVerified).Get("/apps/{app_id}", func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
			})
			req := httptest.NewRequest(http.MethodGet, "/apps/3", nil)
			kt := &kit.Kit{Ctx: context.Background(), BizID: 2, User: "user"}
			req = req.WithContext(kit.WithKit(req.Context(), kt))
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)
			require.Equal(t, tc.wantCode, rr.Code)
			require.Equal(t, tc.wantCalled, nextCalled)
		})
	}
}
