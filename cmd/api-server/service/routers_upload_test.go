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
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
)

// recordAuthorizer 记录上传路由经过的认证与校验中间件
type recordAuthorizer struct {
	auth.Authorizer

	calls []string
}

func (a *recordAuthorizer) record(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.calls = append(a.calls, name)
		next.ServeHTTP(w, r)
	})
}

func (a *recordAuthorizer) AppKeyAuthentication(next http.Handler) http.Handler {
	return a.record("AppKeyAuthentication", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kt := &kit.Kit{Ctx: r.Context(), BizID: 2, AppID: 3, User: "bk_app:test"}
		next.ServeHTTP(w, r.WithContext(kit.WithKit(r.Context(), kt)))
	}))
}

func (a *recordAuthorizer) BizVerified(next http.Handler) http.Handler {
	return a.record("BizVerified", next)
}

func (a *recordAuthorizer) ContentVerified(next http.Handler) http.Handler {
	return a.record("ContentVerified", next)
}

// uploadStubProvider 仅覆写上传相关方法
type uploadStubProvider struct {
	repository.Provider
}

func (s *uploadStubProvider) Upload(kt *kit.Kit, sign string, body io.Reader) (*repository.ObjectMetadata, error) {
	return &repository.ObjectMetadata{Sha256: sign}, nil
}

func (s *uploadStubProvider) InitMultipartUpload(kt *kit.Kit, sign string) (string, error) {
	return "upload-id", nil
}

func (s *uploadStubProvider) MultipartUpload(kt *kit.Kit, sign string, uploadID string, partNum uint32,
	body io.Reader) error {
	return nil
}

func (s *uploadStubProvider) CompleteMultipartUpload(kt *kit.Kit, sign string, uploadID string) (
	*repository.ObjectMetadata, error) {
	return &repository.ObjectMetadata{Sha256: sign}, nil
}

// newUploadRouter 整文件上传处理函数依赖全局上传配置, 这里替换为直接返回 200 的桩
func newUploadRouter(a *recordAuthorizer) http.Handler {
	p := &proxy{cfgClient: &stubCfgClient{ensureResp: &pbcs.EnsureDefaultProjectEnvResp{ProjectId: 4, EnvId: 5}}, authorizer: a, repo: &repoService{authorizer: a, provider: &uploadStubProvider{}}}
	upload := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	r := chi.NewRouter()
	r.Route("/api/v1/biz/{biz_id}/content", func(r chi.Router) {
		p.contentUploadRoutes(r, contentUploadHandlers{
			upload:            upload,
			initMultipart:     p.repo.InitMultipartUploadFile,
			multipartUpload:   p.repo.MultipartUploadFile,
			completeMultipart: p.repo.CompleteMultipartUploadFile,
		})
	})
	r.Route("/api/v1/inner/biz/{biz_id}/content", func(r chi.Router) {
		p.contentUploadRoutes(r, contentUploadHandlers{
			upload:            upload,
			initMultipart:     p.repo.InnerInitMultipartUploadFile,
			multipartUpload:   p.repo.InnerMultipartUploadFile,
			completeMultipart: p.repo.InnerCompleteMultipartUploadFile,
		})
	})
	return r
}

// TestInnerContentUploadRoutes inner 上传路由与原路由经过相同的中间件并到达处理函数
func TestInnerContentUploadRoutes(t *testing.T) {
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodPut, "/content/upload"},
		{http.MethodPost, "/content/multipart/init"},
		{http.MethodPut, "/content/multipart/upload"},
		{http.MethodPost, "/content/multipart/complete"},
	}
	for _, c := range cases {
		var calls [][]string
		for _, prefix := range []string{"/api/v1/biz/2", "/api/v1/inner/biz/2"} {
			a := &recordAuthorizer{}
			req := httptest.NewRequest(c.method, prefix+c.path, strings.NewReader("data"))
			req.Header.Set(constant.ContentIDHeaderKey, validSign)
			req.Header.Set(constant.UploadIDHeaderKey, "upload-id")
			req.Header.Set(constant.PartNumHeaderKey, "1")
			req = req.WithContext(context.Background())

			rr := httptest.NewRecorder()
			newUploadRouter(a).ServeHTTP(middleware.NewWrapResponseWriter(rr, req.ProtoMajor), req)
			if rr.Code != http.StatusOK {
				t.Fatalf("%s %s: expected 200, got %d, body=%s", c.method, prefix+c.path, rr.Code, rr.Body.String())
			}
			calls = append(calls, a.calls)
		}
		if !reflect.DeepEqual(calls[0], calls[1]) {
			t.Fatalf("%s %s: middleware mismatch, normal=%v inner=%v", c.method, c.path, calls[0], calls[1])
		}
	}
}

func (a *recordAuthorizer) Authorize(k *kit.Kit, resources ...*meta.ResourceAttribute) error {
	a.calls = append(a.calls, "Authorize")
	return nil
}
