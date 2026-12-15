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
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// directRouteAuthorizer 在 recordAuthorizer 基础上记录统一认证，并放行鉴权
type directRouteAuthorizer struct {
	recordAuthorizer
}

func (a *directRouteAuthorizer) UnifiedAuthentication(next http.Handler) http.Handler {
	return a.record("UnifiedAuthentication", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kt := &kit.Kit{Ctx: r.Context(), BizID: 2, AppID: 3, User: "user"}
		next.ServeHTTP(w, r.WithContext(kit.WithKit(r.Context(), kt)))
	}))
}

func (a *directRouteAuthorizer) Authorize(kt *kit.Kit, res ...*meta.ResourceAttribute) error {
	return nil
}

func newContentRouter(a *directRouteAuthorizer) http.Handler {
	p := &proxy{authorizer: a, repo: &repoService{authorizer: a, provider: &uploadStubProvider{}}}
	upload := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	r := chi.NewRouter()
	r.Route("/api/v1/biz/{biz_id}/content", func(r chi.Router) {
		p.contentUploadRoutes(r, contentUploadHandlers{
			upload:            upload,
			initMultipart:     p.repo.InitMultipartUploadFile,
			multipartUpload:   p.repo.MultipartUploadFile,
			completeMultipart: p.repo.CompleteMultipartUploadFile,
		})
		p.contentAccessRoutes(r)
	})
	return r
}

// TestContentDirectRoutes 直传接口走统一认证，且不影响同前缀的 /upload 整文件上传
func TestContentDirectRoutes(t *testing.T) {
	cases := []struct {
		method    string
		path      string
		wantCode  int
		wantCalls []string
	}{
		// 存储不支持直连，到达处理函数后返回 400
		{http.MethodPost, "/content/upload_url", http.StatusBadRequest,
			[]string{"UnifiedAuthentication", "BizVerified", "ContentVerified"}},
		{http.MethodPost, "/content/upload/confirm", http.StatusBadRequest,
			[]string{"UnifiedAuthentication", "BizVerified", "ContentVerified"}},
		{http.MethodPut, "/content/upload", http.StatusOK,
			[]string{"AppKeyAuthentication", "BizVerified", "ContentVerified"}},
	}
	for _, c := range cases {
		a := &directRouteAuthorizer{}
		req := httptest.NewRequest(c.method, "/api/v1/biz/2"+c.path, strings.NewReader("{}"))
		req.Header.Set(constant.ContentIDHeaderKey, validSign)
		req = req.WithContext(context.Background())

		rr := httptest.NewRecorder()
		newContentRouter(a).ServeHTTP(middleware.NewWrapResponseWriter(rr, req.ProtoMajor), req)
		if rr.Code != c.wantCode {
			t.Fatalf("%s %s: expected %d, got %d, body=%s", c.method, c.path, c.wantCode, rr.Code,
				rr.Body.String())
		}
		if c.wantCode == http.StatusBadRequest && !strings.Contains(rr.Body.String(), "direct access") {
			t.Fatalf("%s %s: expected to reach direct handler, body=%s", c.method, c.path, rr.Body.String())
		}
		if !reflect.DeepEqual(a.calls, c.wantCalls) {
			t.Fatalf("%s %s: expected middlewares %v, got %v", c.method, c.path, c.wantCalls, a.calls)
		}
	}
}
