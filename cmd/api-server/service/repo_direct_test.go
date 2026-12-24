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
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/render"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

const testBizID = 2

// uploadLimits 上传上限来自全局配置。cc 运行时只能初始化一次，可能已被其他测试加载，
// 这里只在未初始化时补上，并按实际生效的值构造用例
func uploadLimits() (totalBytes, singleBytes int64) {
	cc.InitRuntime(&cc.ApiServerSetting{FeatureFlags: cc.FeatureFlags{
		ResourceLimit: cc.FeatureResourceLimit{Default: cc.ResourceLimit{MaxFileSize: 1, MaxUploadContentLength: 2}},
	}})
	total, single := getUploadConfig(testBizID)
	return total * constant.MB, single * constant.MB
}

type tempURLCall struct {
	obj    repository.DirectObject
	expire time.Duration
}

// directStubProvider 在 stubProvider 基础上实现 DirectAccessor，对象保存在内存中
type directStubProvider struct {
	stubProvider

	objects map[string][]byte
	// sha256s 覆盖 Stat 返回的 sha256，未设置时返回路径中的 sign
	sha256s map[string]string
	// sizes 覆盖 Stat 返回的大小，避免用例分配大文件
	sizes   map[string]int64
	statErr error
	putErr  error

	uploadURLCalls   []tempURLCall
	downloadURLCalls []tempURLCall
	puts             []repository.DirectObject
	deletes          []repository.DirectObject
}

func newDirectStubProvider() *directStubProvider {
	return &directStubProvider{objects: map[string][]byte{}, sha256s: map[string]string{}, sizes: map[string]int64{}}
}

func objKey(obj repository.DirectObject) string {
	return obj.Repo + obj.Path
}

func (s *directStubProvider) SyncManager() *repository.SyncManager {
	return nil
}

func (s *directStubProvider) TempUploadURL(kt *kit.Kit, obj repository.DirectObject, expire time.Duration) (
	string, error) {
	s.uploadURLCalls = append(s.uploadURLCalls, tempURLCall{obj: obj, expire: expire})
	return "https://repo/upload" + obj.Path, nil
}

func (s *directStubProvider) TempDownloadURL(kt *kit.Kit, obj repository.DirectObject, expire time.Duration) (
	string, error) {
	s.downloadURLCalls = append(s.downloadURLCalls, tempURLCall{obj: obj, expire: expire})
	return "https://repo/download" + obj.Path, nil
}

func (s *directStubProvider) Stat(kt *kit.Kit, obj repository.DirectObject) (*repository.ObjectMetadata, error) {
	if s.statErr != nil {
		return nil, s.statErr
	}
	data, ok := s.objects[objKey(obj)]
	if !ok {
		return nil, errf.ErrFileContentNotFound
	}
	sha, ok := s.sha256s[objKey(obj)]
	if !ok {
		sha = strings.TrimPrefix(obj.Path[strings.LastIndex(obj.Path, "/"):], "/")
	}
	size, ok := s.sizes[objKey(obj)]
	if !ok {
		size = int64(len(data))
	}
	return &repository.ObjectMetadata{ByteSize: size, Sha256: sha}, nil
}

func (s *directStubProvider) Open(kt *kit.Kit, obj repository.DirectObject) (io.ReadCloser, int64, error) {
	data, ok := s.objects[objKey(obj)]
	if !ok {
		return nil, 0, errf.ErrFileContentNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), int64(len(data)), nil
}

func (s *directStubProvider) Put(kt *kit.Kit, obj repository.DirectObject, body io.Reader, size int64) (
	*repository.ObjectMetadata, error) {
	if s.putErr != nil {
		return nil, s.putErr
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != size {
		return nil, fmt.Errorf("size mismatch, got %d, want %d", len(data), size)
	}
	s.objects[objKey(obj)] = data
	s.puts = append(s.puts, obj)
	return &repository.ObjectMetadata{ByteSize: size}, nil
}

func (s *directStubProvider) Delete(kt *kit.Kit, obj repository.DirectObject) error {
	s.deletes = append(s.deletes, obj)
	delete(s.objects, objKey(obj))
	return nil
}

func newDirectReq(method, target string, body any) *http.Request {
	var reader io.Reader = http.NoBody
	if body != nil {
		data, _ := json.Marshal(body)
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, target, reader)
	kt := &kit.Kit{Ctx: context.Background(), BizID: testBizID, AppID: 3}
	ctx := kit.WithKit(req.Context(), kt)
	ctx = context.WithValue(ctx, render.ContentTypeCtxKey, render.ContentTypeJSON)
	return req.WithContext(ctx)
}

func decodeData(t *testing.T, rr *httptest.ResponseRecorder, v any) {
	t.Helper()
	env := struct {
		Data json.RawMessage `json:"data"`
	}{}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v, body=%s", err, rr.Body.String())
	}
	if err := json.Unmarshal(env.Data, v); err != nil {
		t.Fatalf("decode data: %v, body=%s", err, rr.Body.String())
	}
}

func expectStatus(t *testing.T, rr *httptest.ResponseRecorder, code int, bodyContains string) {
	t.Helper()
	if rr.Code != code {
		t.Fatalf("expected %d, got %d, body=%s", code, rr.Code, rr.Body.String())
	}
	if bodyContains != "" && !strings.Contains(rr.Body.String(), bodyContains) {
		t.Fatalf("expected body to contain %q, got %s", bodyContains, rr.Body.String())
	}
}

func contentObj(t *testing.T, sign string) repository.DirectObject {
	t.Helper()
	obj, err := repository.ContentObject(testBizID, sign)
	if err != nil {
		t.Fatal(err)
	}
	return obj
}

func postUploadURL(svc *repoService, req CreateUploadURLReq) *httptest.ResponseRecorder {
	uploadLimits()
	rr := httptest.NewRecorder()
	svc.CreateContentUploadURL(rr, newDirectReq(http.MethodPost, "/api/v1/biz/2/content/upload_url", req))
	return rr
}

func TestCreateContentUploadURL_Rejected(t *testing.T) {
	totalBytes, singleBytes := uploadLimits()
	cases := []struct {
		name     string
		provider repository.Provider
		authErr  error
		req      CreateUploadURLReq
		contains string
	}{
		{name: "storage without direct access", provider: &stubProvider{},
			req: CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign}, contains: "direct access"},
		{name: "unauthorized", provider: newDirectStubProvider(), authErr: errors.New("no permission"),
			req: CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign}, contains: "no permission"},
		{name: "unknown kind", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: "other", Sign: validSign}, contains: "kind must be"},
		{name: "negative size", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign, ByteSize: -1}, contains: "byte_size"},
		{name: "invalid sign", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: uploadKindContent, Sign: "abc"}, contains: "sha256"},
		{name: "content too large", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign,
				ByteSize: singleBytes + 1}, contains: "file size"},
		{name: "transfer invalid file name", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: uploadKindTransfer, FileName: "../a.zip"}},
		{name: "transfer too large", provider: newDirectStubProvider(),
			req: CreateUploadURLReq{Kind: uploadKindTransfer, FileName: "a.zip",
				ByteSize: totalBytes + 1}, contains: "file size"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := &repoService{authorizer: &stubAuthorizer{authErr: c.authErr}, provider: c.provider}
			rr := postUploadURL(svc, c.req)
			if rr.Code == http.StatusOK {
				t.Fatalf("expected failure, got 200, body=%s", rr.Body.String())
			}
			expectStatus(t, rr, rr.Code, c.contains)
			if p, ok := c.provider.(*directStubProvider); ok && len(p.uploadURLCalls) != 0 {
				t.Fatalf("should not sign upload url, got %v", p.uploadURLCalls)
			}
		})
	}
}

func TestCreateContentUploadURL_Content(t *testing.T) {
	_, singleBytes := uploadLimits()
	provider := newDirectStubProvider()
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postUploadURL(svc, CreateUploadURLReq{Kind: uploadKindContent, Sign: strings.ToUpper(validSign),
		ByteSize: singleBytes})
	expectStatus(t, rr, http.StatusOK, "")
	resp := new(CreateUploadURLResp)
	decodeData(t, rr, resp)

	if resp.Exists || resp.TransferID != "" || resp.UploadTarget == nil {
		t.Fatalf("unexpected response: %s", rr.Body.String())
	}
	if resp.Method != http.MethodPut || resp.ExpireSeconds != 1800 || resp.Headers == nil {
		t.Fatalf("unexpected upload target: %+v", resp.UploadTarget)
	}
	if len(provider.uploadURLCalls) != 1 || provider.uploadURLCalls[0].obj != contentObj(t, validSign) ||
		provider.uploadURLCalls[0].expire != 30*time.Minute {
		t.Fatalf("unexpected upload url calls: %+v", provider.uploadURLCalls)
	}
}

func TestCreateContentUploadURL_ContentExists(t *testing.T) {
	provider := newDirectStubProvider()
	provider.objects[objKey(contentObj(t, validSign))] = []byte("data")
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postUploadURL(svc, CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign})
	expectStatus(t, rr, http.StatusOK, "")
	resp := new(CreateUploadURLResp)
	decodeData(t, rr, resp)
	if !resp.Exists || resp.UploadTarget != nil {
		t.Fatalf("expected exists only, got %s", rr.Body.String())
	}
	if len(provider.uploadURLCalls) != 0 {
		t.Fatalf("should not sign upload url for existing content")
	}
}

func TestCreateContentUploadURL_ContentExistsMismatch(t *testing.T) {
	provider := newDirectStubProvider()
	key := objKey(contentObj(t, validSign))
	provider.objects[key] = []byte("data")
	provider.sha256s[key] = strings.Repeat("b", 64)
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postUploadURL(svc, CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign})
	expectStatus(t, rr, http.StatusBadRequest, "already exists")
	if len(provider.uploadURLCalls) != 0 || len(provider.deletes) != 0 {
		t.Fatalf("should neither sign nor delete, uploads=%v deletes=%v", provider.uploadURLCalls, provider.deletes)
	}
}

func TestCreateContentUploadURL_StatErr(t *testing.T) {
	provider := newDirectStubProvider()
	provider.statErr = errors.New("repo down")
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postUploadURL(svc, CreateUploadURLReq{Kind: uploadKindContent, Sign: validSign})
	expectStatus(t, rr, http.StatusBadRequest, "repo down")
}

func TestCreateContentUploadURL_Transfer(t *testing.T) {
	totalBytes, _ := uploadLimits()
	provider := newDirectStubProvider()
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postUploadURL(svc, CreateUploadURLReq{Kind: uploadKindTransfer, FileName: "a.zip",
		ByteSize: totalBytes})
	expectStatus(t, rr, http.StatusOK, "")
	resp := new(CreateUploadURLResp)
	decodeData(t, rr, resp)

	pattern := regexp.MustCompile(`^` + time.Now().Format("20060102") + `-[0-9a-f-]{36}$`)
	if !pattern.MatchString(resp.TransferID) || resp.UploadTarget == nil {
		t.Fatalf("unexpected response: %s", rr.Body.String())
	}
	want, err := repository.TransferObject(testBizID, resp.TransferID)
	if err != nil {
		t.Fatal(err)
	}
	if len(provider.uploadURLCalls) != 1 || provider.uploadURLCalls[0].obj != want {
		t.Fatalf("expected upload url for %v, got %+v", want, provider.uploadURLCalls)
	}
}

func postConfirm(svc *repoService, sign string) *httptest.ResponseRecorder {
	uploadLimits()
	rr := httptest.NewRecorder()
	svc.ConfirmContentUpload(rr, newDirectReq(http.MethodPost, "/api/v1/biz/2/content/upload/confirm",
		ConfirmUploadReq{Sign: sign}))
	return rr
}

func TestConfirmContentUpload(t *testing.T) {
	provider := newDirectStubProvider()
	provider.objects[objKey(contentObj(t, validSign))] = []byte("data")
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	rr := postConfirm(svc, validSign)
	expectStatus(t, rr, http.StatusOK, "")
	metadata := new(repository.ObjectMetadata)
	decodeData(t, rr, metadata)
	if metadata.Sha256 != validSign || metadata.ByteSize != 4 {
		t.Fatalf("unexpected metadata: %+v", metadata)
	}
	if len(provider.deletes) != 0 {
		t.Fatalf("should not delete confirmed content")
	}
}

func TestConfirmContentUpload_NotUploaded(t *testing.T) {
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: newDirectStubProvider()}
	expectStatus(t, postConfirm(svc, validSign), http.StatusBadRequest, "not uploaded")
}

func TestConfirmContentUpload_InvalidSign(t *testing.T) {
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: newDirectStubProvider()}
	expectStatus(t, postConfirm(svc, "xyz"), http.StatusBadRequest, "sha256")
}

func TestConfirmContentUpload_MismatchDeletes(t *testing.T) {
	provider := newDirectStubProvider()
	obj := contentObj(t, validSign)
	provider.objects[objKey(obj)] = []byte("data")
	provider.sha256s[objKey(obj)] = strings.Repeat("b", 64)
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	expectStatus(t, postConfirm(svc, validSign), http.StatusBadRequest, "does not match")
	if len(provider.deletes) != 1 || provider.deletes[0] != obj {
		t.Fatalf("expected mismatched object deleted, got %v", provider.deletes)
	}
}

func TestConfirmContentUpload_TooLargeKeeps(t *testing.T) {
	provider := newDirectStubProvider()
	_, singleBytes := uploadLimits()
	key := objKey(contentObj(t, validSign))
	provider.objects[key] = []byte("data")
	provider.sizes[key] = singleBytes + 1
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider}

	expectStatus(t, postConfirm(svc, validSign), http.StatusBadRequest, "file size")
	if len(provider.deletes) != 0 {
		t.Fatalf("oversized content may be referenced elsewhere and must not be deleted")
	}
}

func getDownloadURL(svc *repoService, query string) *httptest.ResponseRecorder {
	req := newDownloadURLReq(validSign)
	req.URL.RawQuery = query
	rr := httptest.NewRecorder()
	svc.DownloadFileURL(rr, req)
	return rr
}

func TestDownloadFileURL_ExpireInvalid(t *testing.T) {
	for _, q := range []string{"expire_seconds=59", "expire_seconds=3601", "expire_seconds=abc"} {
		provider := newDirectStubProvider()
		svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider, cfgsvr: allowedContentSignClient()}
		expectStatus(t, getDownloadURL(svc, q), http.StatusBadRequest, "expire_seconds")
		if len(provider.downloadURLCalls) != 0 || provider.downloadLinkCall != 0 {
			t.Fatalf("%s: should not sign download url", q)
		}
	}
}

func TestDownloadFileURL_ExpireDirect(t *testing.T) {
	provider := newDirectStubProvider()
	svc := &repoService{authorizer: &stubAuthorizer{}, provider: provider, cfgsvr: allowedContentSignClient()}

	rr := getDownloadURL(svc, "expire_seconds=300")
	expectStatus(t, rr, http.StatusOK, "")
	resp := new(DownloadURLResponse)
	decodeData(t, rr, resp)
	if resp.ExpireSeconds != 300 || resp.DownloadURL != "https://repo/download/file/"+validSign {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if provider.downloadLinkCall != 0 || len(provider.downloadURLCalls) != 1 ||
		provider.downloadURLCalls[0].obj != contentObj(t, validSign) ||
		provider.downloadURLCalls[0].expire != 300*time.Second {
		t.Fatalf("unexpected calls, link=%d direct=%+v", provider.downloadLinkCall, provider.downloadURLCalls)
	}
}

// TestDownloadFileURL_ExpireIgnored 不支持直连的存储忽略 expire_seconds；未传时仍走原逻辑
func TestDownloadFileURL_ExpireIgnored(t *testing.T) {
	direct := newDirectStubProvider()
	direct.links = []string{"https://x/y"}
	cases := []struct {
		name     string
		provider repository.Provider
		query    string
	}{
		{name: "storage without direct access", provider: &stubProvider{links: []string{"https://x/y"}},
			query: "expire_seconds=300"},
		{name: "expire not set", provider: direct},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := &repoService{authorizer: &stubAuthorizer{}, provider: c.provider, cfgsvr: allowedContentSignClient()}
			rr := getDownloadURL(svc, c.query)
			expectStatus(t, rr, http.StatusOK, "")
			resp := new(DownloadURLResponse)
			decodeData(t, rr, resp)
			if resp.DownloadURL != "https://x/y" || resp.ExpireSeconds != repository.TempDownloadURLExpireSeconds {
				t.Fatalf("unexpected response: %+v", resp)
			}
		})
	}
	if len(direct.downloadURLCalls) != 0 {
		t.Fatalf("should not sign direct url without expire_seconds")
	}
}

type importCall struct {
	body string
	size int64
	req  *ImportByTransferReq
}

func runImportByTransfer(provider repository.Provider, body any) (*httptest.ResponseRecorder, []importCall) {
	svc := &configImport{provider: provider}
	req := newDirectReq(http.MethodPost, "/import_by_transfer", body)
	rr := httptest.NewRecorder()
	var calls []importCall
	svc.importByTransfer(rr, req, kit.MustGetKit(req.Context()),
		func(body io.Reader, size int64, req *ImportByTransferReq) {
			data, _ := io.ReadAll(body)
			calls = append(calls, importCall{body: string(data), size: size, req: req})
			rr.WriteHeader(http.StatusOK)
		})
	return rr, calls
}

func TestImportByTransfer(t *testing.T) {
	provider := newDirectStubProvider()
	transferID := "20261215-" + "0123abcd-0000-4000-8000-0123456789ab"
	obj, err := repository.TransferObject(testBizID, transferID)
	if err != nil {
		t.Fatal(err)
	}
	provider.objects[objKey(obj)] = []byte("zip-data")

	rr, calls := runImportByTransfer(provider, ImportByTransferReq{TransferID: transferID, FileName: "a.zip",
		Unzip: true})
	expectStatus(t, rr, http.StatusOK, "")
	if len(calls) != 1 || calls[0].body != "zip-data" || calls[0].size != 8 || calls[0].req.FileName != "a.zip" ||
		!calls[0].req.Unzip {
		t.Fatalf("unexpected import calls: %+v", calls)
	}
	if len(provider.deletes) != 1 || provider.deletes[0] != obj {
		t.Fatalf("expected transfer file deleted after import, got %v", provider.deletes)
	}
}

func TestImportByTransfer_NotFoundStillDeletes(t *testing.T) {
	provider := newDirectStubProvider()
	transferID := "20261215-0123abcd-0000-4000-8000-0123456789ab"

	rr, calls := runImportByTransfer(provider, ImportByTransferReq{TransferID: transferID, FileName: "a.zip"})
	expectStatus(t, rr, http.StatusBadRequest, "upload again")
	if len(calls) != 0 || len(provider.deletes) != 1 {
		t.Fatalf("expected no import and one delete, calls=%v deletes=%v", calls, provider.deletes)
	}
}

func TestImportByTransfer_Rejected(t *testing.T) {
	cases := []struct {
		name     string
		provider repository.Provider
		body     any
		contains string
	}{
		{name: "storage without direct access", provider: &stubProvider{},
			body: ImportByTransferReq{TransferID: "x", FileName: "a.zip"}, contains: "direct access"},
		{name: "invalid json", provider: newDirectStubProvider(), body: "not-an-object"},
		{name: "invalid file name", provider: newDirectStubProvider(),
			body: ImportByTransferReq{TransferID: "20261215-0123abcd-0000-4000-8000-0123456789ab",
				FileName: "a/b.zip"}},
		{name: "invalid transfer id", provider: newDirectStubProvider(),
			body:     ImportByTransferReq{TransferID: "20261215-../../31/x", FileName: "a.zip"},
			contains: "transfer_id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr, calls := runImportByTransfer(c.provider, c.body)
			expectStatus(t, rr, http.StatusBadRequest, c.contains)
			if len(calls) != 0 {
				t.Fatalf("should not import")
			}
			if p, ok := c.provider.(*directStubProvider); ok && len(p.deletes) != 0 {
				t.Fatalf("should not delete when request is invalid")
			}
		})
	}
}

// exportStubProvider 导出时从存储下载配置内容
type exportStubProvider struct {
	*directStubProvider
	contents map[string]string
}

func (s *exportStubProvider) Download(kt *kit.Kit, sign string) (io.ReadCloser, int64, error) {
	data, ok := s.contents[sign]
	if !ok {
		return nil, 0, errf.ErrFileContentNotFound
	}
	return io.NopCloser(strings.NewReader(data)), int64(len(data)), nil
}

func newDownload(path, name, sign string) *download {
	return &download{
		commitSpec:     &table.CommitSpec{Content: &table.ContentSpec{Signature: sign}},
		configItemSpec: &table.ConfigItemSpec{Path: path, Name: name},
	}
}

func TestConfigItemsExportURL(t *testing.T) {
	direct := newDirectStubProvider()
	provider := &exportStubProvider{directStubProvider: direct, contents: map[string]string{
		"s1": "hello", "s2": "world!",
	}}
	svc := &configExport{provider: provider}
	req := newDirectReq(http.MethodGet, "/export_url", nil)
	kt := kit.MustGetKit(req.Context())
	downloads := []*download{newDownload("/etc", "a.conf", "s1"), newDownload("/", "b.conf", "s2")}

	rr := httptest.NewRecorder()
	svc.renderExportURL(rr, req, kt, direct, "app.zip", func(out io.Writer) error {
		return svc.writeConfigItemsZip(kt, downloads, out)
	})
	expectStatus(t, rr, http.StatusOK, "")
	resp := new(ExportURLResponse)
	decodeData(t, rr, resp)

	if len(direct.puts) != 1 || len(direct.downloadURLCalls) != 1 {
		t.Fatalf("expected one put and one download url, puts=%v urls=%v", direct.puts, direct.downloadURLCalls)
	}
	obj := direct.puts[0]
	if obj.Repo != repository.TransferRepoName || direct.downloadURLCalls[0].obj != obj ||
		direct.downloadURLCalls[0].expire != exportURLExpire {
		t.Fatalf("unexpected transfer object or url: %v %+v", obj, direct.downloadURLCalls)
	}
	if resp.FileName != "app.zip" || resp.ExpireSeconds != 300 || resp.DownloadURL != "https://repo/download"+obj.Path {
		t.Fatalf("unexpected response: %+v", resp)
	}

	data := direct.objects[objKey(obj)]
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("uploaded object is not a zip: %v", err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		content, _ := io.ReadAll(rc)
		_ = rc.Close()
		got[f.Name] = string(content)
	}
	if len(got) != 2 || got["etc/a.conf"] != "hello" || got["b.conf"] != "world!" {
		t.Fatalf("unexpected zip entries: %v", got)
	}
}

func TestExportURL_Failures(t *testing.T) {
	cases := []struct {
		name     string
		putErr   error
		zipErr   error
		contains string
	}{
		{name: "zip failed", zipErr: errors.New("content missing"), contains: "content missing"},
		{name: "put failed", putErr: errors.New("repo down"), contains: "repo down"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			direct := newDirectStubProvider()
			direct.putErr = c.putErr
			svc := &configExport{provider: direct}
			req := newDirectReq(http.MethodGet, "/export_url", nil)
			rr := httptest.NewRecorder()
			svc.renderExportURL(rr, req, kit.MustGetKit(req.Context()), direct, "app.zip",
				func(out io.Writer) error {
					_, _ = out.Write([]byte("partial"))
					return c.zipErr
				})
			expectStatus(t, rr, http.StatusBadRequest, c.contains)
			if len(direct.downloadURLCalls) != 0 {
				t.Fatalf("should not sign download url on failure")
			}
		})
	}
}

func TestParseSign(t *testing.T) {
	got, err := parseSign(strings.ToUpper(validSign))
	if err != nil || got != validSign {
		t.Fatalf("expected lower-case sign, got %q, err=%v", got, err)
	}
	for _, s := range []string{"", validSign[:63], validSign + "a", strings.Repeat("g", 64)} {
		if _, err := parseSign(s); err == nil {
			t.Fatalf("expected error for %q", s)
		}
	}
}
