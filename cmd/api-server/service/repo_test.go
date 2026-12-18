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
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/render"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
)

// stubProvider 嵌入 repository.Provider 接口, 仅覆写 handler 依赖的 Metadata/DownloadLink/Download,
// 其余方法保持接口零值(不会被调用)。
type stubProvider struct {
	repository.Provider

	metaErr          error
	links            []string
	linkErr          error
	downloadLinkCall int
	downloadCall     int
	body             string
}

func (s *stubProvider) Metadata(kt *kit.Kit, sign string) (*repository.ObjectMetadata, error) {
	if s.metaErr != nil {
		return nil, s.metaErr
	}
	return &repository.ObjectMetadata{Sha256: sign}, nil
}

func (s *stubProvider) DownloadLink(kt *kit.Kit, sign string, fetchLimit uint32) ([]string, error) {
	s.downloadLinkCall++
	if s.linkErr != nil {
		return nil, s.linkErr
	}
	return s.links, nil
}

func (s *stubProvider) Download(kt *kit.Kit, sign string) (io.ReadCloser, int64, error) {
	s.downloadCall++
	body := s.body
	return io.NopCloser(strings.NewReader(body)), int64(len(body)), nil
}

// stubConfigClient 嵌入 pbcs.ConfigClient 接口, 仅覆写 CheckContentSign, 其余方法不会被调用。
type stubConfigClient struct {
	pbcs.ConfigClient

	exists     bool
	err        error
	checkCalls int
	lastReq    *pbcs.CheckContentSignReq
}

func (s *stubConfigClient) CheckContentSign(ctx context.Context, in *pbcs.CheckContentSignReq,
	opts ...grpc.CallOption) (*pbcs.CheckContentSignResp, error) {
	s.checkCalls++
	s.lastReq = in
	if s.err != nil {
		return nil, s.err
	}
	return &pbcs.CheckContentSignResp{Exists: s.exists}, nil
}

func newDownloadTestService(provider repository.Provider, authorizer auth.Authorizer) (*repoService,
	*stubConfigClient) {
	cfgClient := &stubConfigClient{exists: true}
	return &repoService{authorizer: authorizer, provider: provider, cfgsvr: cfgClient}, cfgClient
}

// stubAuthorizer 嵌入 auth.Authorizer 接口, 仅覆写 Authorize; 其余方法不会被 handler 调用。
type stubAuthorizer struct {
	auth.Authorizer

	authErr error
}

func (s *stubAuthorizer) Authorize(kt *kit.Kit, res ...*meta.ResourceAttribute) error {
	return s.authErr
}

const validSign = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 64 位

func newDownloadURLReq(sign string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/biz/2/content/download_url", nil)
	if sign != "" {
		req.Header.Set(constant.ContentIDHeaderKey, sign)
	}
	kt := &kit.Kit{Ctx: context.Background(), BizID: 2, AppID: 3}
	ctx := kit.WithKit(req.Context(), kt)
	ctx = context.WithValue(ctx, render.ContentTypeCtxKey, render.ContentTypeJSON)
	return req.WithContext(ctx)
}

type downloadURLEnvelope struct {
	Data DownloadURLResponse `json:"data"`
}

// TestDownloadFileURL_OK 正常: Metadata 命中 + DownloadLink 返回单条 URL, 响应只含 URL 与有效期。
func TestDownloadFileURL_OK(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", rr.Code, rr.Body.String())
	}

	var env downloadURLEnvelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v, body=%s", err, rr.Body.String())
	}
	if env.Data.DownloadURL != "https://x/y" {
		t.Fatalf("expected download_url=https://x/y, got %q", env.Data.DownloadURL)
	}
	if env.Data.ExpireSeconds != repository.TempDownloadURLExpireSeconds {
		t.Fatalf("expected expire_seconds=%d, got %d",
			repository.TempDownloadURLExpireSeconds, env.Data.ExpireSeconds)
	}
}

// TestDownloadFileURL_SignMissing sign 缺失 → GetFileSign 报错 → 400, 不调用 DownloadLink。
func TestDownloadFileURL_SignMissing(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(""))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on missing sign, got %d", rr.Code)
	}
	if provider.downloadLinkCall != 0 {
		t.Fatalf("DownloadLink must not be called when sign invalid")
	}
}

// TestDownloadFileURL_SignInvalid sign 非法(非 64 位) → 400。
func TestDownloadFileURL_SignInvalid(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq("bad-sign"))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid sign, got %d", rr.Code)
	}
}

// TestDownloadFileURL_ContentNotUploaded 内容未上传 → 报错且不调用 DownloadLink, 不泄露 URL。
func TestDownloadFileURL_ContentNotUploaded(t *testing.T) {
	provider := &stubProvider{metaErr: errf.ErrFileContentNotFound, links: []string{"https://x/y"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code == http.StatusOK {
		t.Fatalf("expected error status on content not uploaded, got 200")
	}
	if provider.downloadLinkCall != 0 {
		t.Fatalf("DownloadLink must not be called when content not uploaded (AC-T01)")
	}
	if strings.Contains(rr.Body.String(), "https://x/y") {
		t.Fatalf("must not leak download url when content not uploaded")
	}
}

// TestDownloadFileURL_DownloadLinkErr DownloadLink 返回 error → 400。
func TestDownloadFileURL_DownloadLinkErr(t *testing.T) {
	provider := &stubProvider{linkErr: errors.New("boom")}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on DownloadLink error, got %d", rr.Code)
	}
}

// TestDownloadFileURL_MultiLinks 多副本 → 取首个 URL, 有效期 3600。
func TestDownloadFileURL_MultiLinks(t *testing.T) {
	provider := &stubProvider{links: []string{"u1", "u2"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", rr.Code, rr.Body.String())
	}
	var env downloadURLEnvelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if env.Data.DownloadURL != "u1" {
		t.Fatalf("expected first url u1, got %q", env.Data.DownloadURL)
	}
	if env.Data.ExpireSeconds != repository.TempDownloadURLExpireSeconds {
		t.Fatalf("expected expire_seconds=%d, got %d",
			repository.TempDownloadURLExpireSeconds, env.Data.ExpireSeconds)
	}
}

// TestDownloadFileURL_EmptyLinks 空切片 → 报错(防越界), 不 panic。
func TestDownloadFileURL_EmptyLinks(t *testing.T) {
	provider := &stubProvider{links: []string{}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty links, got %d", rr.Code)
	}
}

// TestDownloadFileURL_Unauthorized 鉴权失败 → 非 200, 不调用 DownloadLink, 不泄露 URL(AC-S01)。
func TestDownloadFileURL_Unauthorized(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{authErr: errors.New("no permission")})

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code == http.StatusOK {
		t.Fatalf("expected non-200 on authorize failure, got 200")
	}
	if provider.downloadLinkCall != 0 {
		t.Fatalf("DownloadLink must not be called when unauthorized")
	}
	if strings.Contains(rr.Body.String(), "https://x/y") {
		t.Fatalf("must not leak download url when unauthorized")
	}
}

// TestDownloadFileURL_SignNotBelongToApp sign 不属于当前 App → 403, 不查询元数据也不生成 URL。
func TestDownloadFileURL_SignNotBelongToApp(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, cfgClient := newDownloadTestService(provider, &stubAuthorizer{})
	cfgClient.exists = false

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when sign does not belong to app, got %d, body=%s",
			rr.Code, rr.Body.String())
	}
	if cfgClient.checkCalls != 1 {
		t.Fatalf("expected one content sign check, got %d", cfgClient.checkCalls)
	}
	if cfgClient.lastReq.GetBizId() != 2 || cfgClient.lastReq.GetAppId() != 3 ||
		cfgClient.lastReq.GetSign() != validSign {
		t.Fatalf("unexpected check request: %+v", cfgClient.lastReq)
	}
	if provider.downloadLinkCall != 0 {
		t.Fatalf("DownloadLink must not be called when sign does not belong to app")
	}
	if strings.Contains(rr.Body.String(), "https://x/y") {
		t.Fatalf("must not leak download url when sign does not belong to app")
	}
}

// TestDownloadFileURL_CheckSignErr 归属校验失败 → 非 200, 不生成 URL。
func TestDownloadFileURL_CheckSignErr(t *testing.T) {
	provider := &stubProvider{links: []string{"https://x/y"}}
	svc, cfgClient := newDownloadTestService(provider, &stubAuthorizer{})
	cfgClient.err = errors.New("check sign failed")

	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, newDownloadURLReq(validSign))

	if rr.Code == http.StatusOK {
		t.Fatalf("expected non-200 on check sign error, got 200")
	}
	if provider.downloadLinkCall != 0 {
		t.Fatalf("DownloadLink must not be called when check sign failed")
	}
}

func newDownloadReq(sign string) *http.Request {
	req := newDownloadURLReq(sign)
	req.URL.Path = "/api/v1/biz/2/content/download"
	return req
}

// TestDownloadFile_SignNotBelongToApp sign 不属于当前 App → 403, 不读取文件内容。
func TestDownloadFile_SignNotBelongToApp(t *testing.T) {
	provider := &stubProvider{body: "secret"}
	svc, cfgClient := newDownloadTestService(provider, &stubAuthorizer{})
	cfgClient.exists = false

	rr := httptest.NewRecorder()
	svc.DownloadFile(rr, newDownloadReq(validSign))

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when sign does not belong to app, got %d, body=%s",
			rr.Code, rr.Body.String())
	}
	if provider.downloadCall != 0 {
		t.Fatalf("Download must not be called when sign does not belong to app")
	}
	if strings.Contains(rr.Body.String(), "secret") {
		t.Fatalf("must not leak file content when sign does not belong to app")
	}
}

// TestDownloadFile_OK sign 归属当前 App 时正常下载文件内容。
func TestDownloadFile_OK(t *testing.T) {
	provider := &stubProvider{body: "hello"}
	svc, _ := newDownloadTestService(provider, &stubAuthorizer{})

	rr := httptest.NewRecorder()
	svc.DownloadFile(rr, newDownloadReq(validSign))

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", rr.Code, rr.Body.String())
	}
	if rr.Body.String() != "hello" {
		t.Fatalf("expected body hello, got %q", rr.Body.String())
	}
}

func TestTemplateDownloadSignScope(t *testing.T) {
	for _, link := range []bool{false, true} {
		for _, allowed := range []bool{false, true} {
			provider := &stubProvider{links: []string{"https://example.org/file"}, body: "content"}
			svc, client := newDownloadTestService(provider, &stubAuthorizer{})
			client.exists = allowed
			req := newDownloadReq(validSign)
			handler := svc.DownloadFile
			if link {
				req = newDownloadURLReq(validSign)
				handler = svc.DownloadFileURL
			}
			kt := kit.MustGetKit(req.Context())
			kt.AppID, kt.TmplSpaceID = 0, 9
			rr := httptest.NewRecorder()
			handler(rr, req)
			got := client.lastReq
			if client.checkCalls != 1 || got.GetBizId() != kt.BizID || got.GetAppId() != 0 || got.GetTemplateSpaceId() != 9 || got.GetSign() != validSign {
				t.Fatalf("unexpected scope: %v", got)
			}
			wantStatus, wantCalls := http.StatusForbidden, 0
			if allowed {
				wantStatus, wantCalls = http.StatusOK, 1
			}
			if rr.Code != wantStatus || provider.downloadCall+provider.downloadLinkCall != wantCalls {
				t.Fatalf("link=%v allowed=%v: status=%d downloads=%d links=%d", link, allowed, rr.Code, provider.downloadCall, provider.downloadLinkCall)
			}
		}
	}
}

func TestDownloadRejectsAmbiguousScope(t *testing.T) {
	svc, client := newDownloadTestService(&stubProvider{}, &stubAuthorizer{})
	for _, id := range []uint32{0, 3} {
		if svc.verifyContentSign(&kit.Kit{BizID: 2, AppID: id, TmplSpaceID: id}, validSign) == nil || client.checkCalls != 0 {
			t.Fatal("expected invalid scope to be rejected before RPC")
		}
	}
}
