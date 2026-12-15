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

package repository

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-bscp/internal/thirdparty/repo"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

const testSign = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestContentObject(t *testing.T) {
	obj, err := ContentObject(31, testSign)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if obj.Repo != "bscp-v1-biz-31" || obj.Path != "/file/"+testSign {
		t.Fatalf("unexpected object: %+v", obj)
	}

	if _, err := ContentObject(31, "abc"); err == nil {
		t.Fatal("expected error for invalid sign")
	}
	if _, err := ContentObject(0, testSign); err == nil {
		t.Fatal("expected error for biz 0")
	}
}

func TestTransferObject(t *testing.T) {
	now := time.Date(2026, 12, 15, 23, 59, 0, 0, time.Local)
	obj, transferID, err := NewTransferObject(31, now)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !strings.HasPrefix(transferID, "20261215-") {
		t.Fatalf("transfer_id should start with date, got %s", transferID)
	}
	uuidPart := strings.TrimPrefix(transferID, "20261215-")
	if obj.Repo != TransferRepoName || obj.Path != "/20261215/31/"+uuidPart {
		t.Fatalf("unexpected object: %+v", obj)
	}

	// 跨零点后导入，仍定位到上传当天的目录
	got, err := TransferObject(31, transferID)
	if err != nil || got != obj {
		t.Fatalf("TransferObject(%s) = %+v, %v, want %+v", transferID, got, err, obj)
	}

	// 路径中的业务 ID 取调用方传入的值，不能通过 transfer_id 访问其他业务
	other, _ := TransferObject(32, transferID)
	if other.Path != "/20261215/32/"+uuidPart {
		t.Fatalf("unexpected path for other biz: %s", other.Path)
	}

	invalid := []string{
		"",
		uuidPart,
		"2026121-" + uuidPart,
		"20261315-" + uuidPart,
		"20261215-" + uuidPart + "/../x",
		"20261215-../../file/" + testSign,
		"20261215-" + strings.ToUpper(uuidPart),
	}
	for _, id := range invalid {
		if _, err := TransferObject(31, id); err == nil {
			t.Errorf("TransferObject(%q) expected error", id)
		}
	}
	if _, err := TransferObject(0, transferID); err == nil {
		t.Error("expected error for biz 0")
	}
}

func TestTransferDateDir(t *testing.T) {
	got := TransferDateDir(time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local))
	if got.Repo != TransferRepoName || got.Path != "/20260102" {
		t.Fatalf("unexpected dir: %+v", got)
	}
}

// fakeBkrepo 模拟 bkrepo 的项目、仓库、临时链接和 generic 节点接口
type fakeBkrepo struct {
	mu           sync.Mutex
	repoCreated  []repo.CreateRepoReq
	tempURLReqs  []repo.GenerateTempDownloadURLReq
	putHeaders   http.Header
	putBody      string
	deleteStatus int
	deleteBody   string
	objects      map[string]string
}

func (f *fakeBkrepo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	switch {
	case strings.HasPrefix(r.URL.Path, "/repository/api/project/exist/"):
		_, _ = w.Write([]byte(`{"code":0,"data":true}`))
	case r.URL.Path == "/repository/api/repo/create":
		req := repo.CreateRepoReq{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.repoCreated = append(f.repoCreated, req)
		_, _ = w.Write([]byte(`{"code":0}`))
	case r.URL.Path == "/generic/temporary/url/create":
		req := repo.GenerateTempDownloadURLReq{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.tempURLReqs = append(f.tempURLReqs, req)
		_, _ = w.Write([]byte(`{"code":0,"data":[{"url":"https://bkrepo/generic/temporary/x?token=t"}]}`))
	case strings.HasPrefix(r.URL.Path, "/generic/"):
		f.serveNode(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeBkrepo) serveNode(w http.ResponseWriter, r *http.Request) {
	content, ok := f.objects[r.URL.Path]
	switch r.Method {
	case http.MethodHead, http.MethodGet:
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("X-Checksum-Sha256", "sha-of-"+content)
		w.Header().Set("X-Checksum-Md5", "md5-of-"+content)
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "5")
			return
		}
		_, _ = w.Write([]byte(content))
	case http.MethodPut:
		f.putHeaders = r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		f.putBody = string(b)
		_, _ = w.Write([]byte(`{"code":0,"data":{"sha256":"put-sha","size":0}}`))
	case http.MethodDelete:
		w.WriteHeader(f.deleteStatus)
		_, _ = w.Write([]byte(f.deleteBody))
	}
}

func newTestBkrepoClient(t *testing.T, f *fakeBkrepo) *bkrepoClient {
	t.Helper()
	cc.SetG(cc.GlobalSettings{})
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)

	p, err := newBKRepoClient(cc.BaseRepo{BkRepo: cc.BkRepoStorage{
		Endpoints: []string{srv.URL},
		Project:   "bk-bscp",
		Username:  "u",
		Password:  "p",
	}})
	if err != nil {
		t.Fatalf("new bkrepo client: %v", err)
	}
	return p.(*bkrepoClient)
}

func testKit() *kit.Kit {
	kt := kit.New()
	kt.Ctx = context.Background()
	kt.BizID = 31
	return kt
}

func TestBkrepoTempUploadURL(t *testing.T) {
	f := &fakeBkrepo{}
	c := newTestBkrepoClient(t, f)
	obj, _, _ := NewTransferObject(31, time.Now())

	for i := 0; i < 2; i++ {
		url, err := c.TempUploadURL(testKit(), obj, 30*time.Minute)
		if err != nil {
			t.Fatalf("TempUploadURL: %v", err)
		}
		if url != "https://bkrepo/generic/temporary/x?token=t" {
			t.Fatalf("unexpected url %s", url)
		}
	}

	if len(f.repoCreated) != 1 || f.repoCreated[0].Name != TransferRepoName ||
		f.repoCreated[0].ProjectID != "bk-bscp" || f.repoCreated[0].Type != repo.RepositoryType {
		t.Fatalf("transfer repo should be created once, got %+v", f.repoCreated)
	}
	req := f.tempURLReqs[0]
	if req.Type != "UPLOAD" || req.Permits != 1 || req.ExpireSeconds != 1800 || req.RepoName != TransferRepoName ||
		len(req.FullPathSet) != 1 || req.FullPathSet[0] != obj.Path || req.ProjectID != "bk-bscp" {
		t.Fatalf("unexpected temp url request: %+v", req)
	}
}

func TestBkrepoTempUploadURLContentEnsuresBizRepo(t *testing.T) {
	f := &fakeBkrepo{}
	c := newTestBkrepoClient(t, f)
	obj, _ := ContentObject(31, testSign)

	if _, err := c.TempUploadURL(testKit(), obj, 30*time.Minute); err != nil {
		t.Fatalf("TempUploadURL: %v", err)
	}
	if len(f.repoCreated) != 1 || f.repoCreated[0].Name != "bscp-v1-biz-31" {
		t.Fatalf("biz repo should be created, got %+v", f.repoCreated)
	}
}

func TestBkrepoTempDownloadURL(t *testing.T) {
	f := &fakeBkrepo{}
	c := newTestBkrepoClient(t, f)
	obj, _ := ContentObject(31, testSign)

	if _, err := c.TempDownloadURL(testKit(), obj, 5*time.Minute); err != nil {
		t.Fatalf("TempDownloadURL: %v", err)
	}
	req := f.tempURLReqs[0]
	if req.Type != "DOWNLOAD" || req.Permits != 1 || req.ExpireSeconds != 300 || req.RepoName != "bscp-v1-biz-31" {
		t.Fatalf("unexpected temp url request: %+v", req)
	}
	if len(f.repoCreated) != 0 {
		t.Fatalf("download should not create repo")
	}
}

func TestBkrepoStatAndOpen(t *testing.T) {
	obj := DirectObject{Repo: TransferRepoName, Path: "/20261215/31/x"}
	f := &fakeBkrepo{objects: map[string]string{"/generic/bk-bscp/bscp-transfer/20261215/31/x": "hello"}}
	c := newTestBkrepoClient(t, f)

	md, err := c.Stat(testKit(), obj)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if md.ByteSize != 5 || md.Sha256 != "sha-of-hello" || md.Md5 != "md5-of-hello" {
		t.Fatalf("unexpected metadata %+v", md)
	}

	body, size, err := c.Open(testKit(), obj)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer body.Close()
	b, _ := io.ReadAll(body)
	if string(b) != "hello" || size != 5 {
		t.Fatalf("unexpected content %q size %d", b, size)
	}

	missing := DirectObject{Repo: TransferRepoName, Path: "/20261215/31/missing"}
	if _, err := c.Stat(testKit(), missing); !errors.Is(err, errf.ErrFileContentNotFound) {
		t.Fatalf("Stat missing should return ErrFileContentNotFound, got %v", err)
	}
	if _, _, err := c.Open(testKit(), missing); !errors.Is(err, errf.ErrFileContentNotFound) {
		t.Fatalf("Open missing should return ErrFileContentNotFound, got %v", err)
	}
}

func TestBkrepoPutDoesNotOverwrite(t *testing.T) {
	f := &fakeBkrepo{}
	c := newTestBkrepoClient(t, f)
	obj := DirectObject{Repo: TransferRepoName, Path: "/20261215/31/x"}

	md, err := c.Put(testKit(), obj, strings.NewReader("zipdata"), 7)
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	if md.ByteSize != 7 || md.Sha256 != "put-sha" {
		t.Fatalf("unexpected metadata %+v", md)
	}
	if f.putBody != "zipdata" {
		t.Fatalf("unexpected body %q", f.putBody)
	}
	if f.putHeaders.Get(repo.HeaderKeyOverwrite) != "" {
		t.Fatalf("Put must not set %s", repo.HeaderKeyOverwrite)
	}
	if len(f.repoCreated) != 1 || f.repoCreated[0].Name != TransferRepoName {
		t.Fatalf("Put should ensure transfer repo, got %+v", f.repoCreated)
	}
}

func TestBkrepoDelete(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "ok", status: http.StatusOK, body: `{"code":0}`},
		{name: "ok empty body", status: http.StatusOK},
		{name: "not found", status: http.StatusNotFound},
		{name: "node not exist", status: http.StatusBadRequest, body: `{"code":251010,"message":"not exist"}`},
		{name: "other error", status: http.StatusBadRequest, body: `{"code":250001,"message":"bad"}`, wantErr: true},
		{name: "server error", status: http.StatusInternalServerError, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeBkrepo{deleteStatus: tc.status, deleteBody: tc.body}
			c := newTestBkrepoClient(t, f)
			err := c.Delete(testKit(), TransferDateDir(time.Now()))
			if (err != nil) != tc.wantErr {
				t.Fatalf("Delete err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// fakeDirect 只实现直连能力，记录被调用的方法
type fakeDirect struct {
	BaseProvider
	calls []string
}

func (f *fakeDirect) TempUploadURL(*kit.Kit, DirectObject, time.Duration) (string, error) {
	f.calls = append(f.calls, "TempUploadURL")
	return "up", nil
}

func (f *fakeDirect) TempDownloadURL(*kit.Kit, DirectObject, time.Duration) (string, error) {
	f.calls = append(f.calls, "TempDownloadURL")
	return "down", nil
}

func (f *fakeDirect) Stat(*kit.Kit, DirectObject) (*ObjectMetadata, error) {
	f.calls = append(f.calls, "Stat")
	return &ObjectMetadata{}, nil
}

func (f *fakeDirect) Open(*kit.Kit, DirectObject) (io.ReadCloser, int64, error) {
	f.calls = append(f.calls, "Open")
	return io.NopCloser(strings.NewReader("")), 0, nil
}

func (f *fakeDirect) Put(*kit.Kit, DirectObject, io.Reader, int64) (*ObjectMetadata, error) {
	f.calls = append(f.calls, "Put")
	return &ObjectMetadata{}, nil
}

func (f *fakeDirect) Delete(*kit.Kit, DirectObject) error {
	f.calls = append(f.calls, "Delete")
	return nil
}

func TestAsDirectAccessor(t *testing.T) {
	bk := &repoProvider{BaseProvider: &bkrepoClient{}}
	cos := &repoProvider{BaseProvider: &cosClient{}}

	if _, ok := AsDirectAccessor(bk); !ok {
		t.Error("bkrepo provider should support direct access")
	}
	if _, ok := AsDirectAccessor(cos); ok {
		t.Error("cos provider should not support direct access")
	}
	if _, ok := AsDirectAccessor(&repoProvider{BaseProvider: &haClient{master: bk, slave: cos}}); !ok {
		t.Error("ha provider with bkrepo master should support direct access")
	}
	if _, ok := AsDirectAccessor(&repoProvider{BaseProvider: &haClient{master: cos, slave: bk}}); ok {
		t.Error("ha provider with cos master should not support direct access")
	}
	if _, ok := AsDirectAccessor(nil); ok {
		t.Error("nil should not support direct access")
	}
}

func TestHADirectDelegatesToMaster(t *testing.T) {
	master := &fakeDirect{}
	slave := &fakeDirect{}
	ha := &haClient{master: &repoProvider{BaseProvider: master}, slave: &repoProvider{BaseProvider: slave}}

	d, ok := AsDirectAccessor(&repoProvider{BaseProvider: ha})
	if !ok {
		t.Fatal("ha should support direct access")
	}
	kt := testKit()
	obj := DirectObject{Repo: TransferRepoName, Path: "/x"}
	_, _ = d.TempUploadURL(kt, obj, time.Minute)
	_, _ = d.TempDownloadURL(kt, obj, time.Minute)
	_, _ = d.Stat(kt, obj)
	_, _, _ = d.Open(kt, obj)
	_, _ = d.Put(kt, obj, strings.NewReader(""), 0)
	_ = d.Delete(kt, obj)

	want := "TempUploadURL,TempDownloadURL,Stat,Open,Put,Delete"
	if got := strings.Join(master.calls, ","); got != want {
		t.Fatalf("master calls = %s, want %s", got, want)
	}
	if len(slave.calls) != 0 {
		t.Fatalf("slave should not be called, got %v", slave.calls)
	}
}

func TestHADirectUnsupportedMaster(t *testing.T) {
	ha := &haClient{master: &repoProvider{BaseProvider: &cosClient{}}}
	if _, err := ha.TempUploadURL(testKit(), DirectObject{}, time.Minute); !errors.Is(err, ErrDirectAccessUnsupported) {
		t.Fatalf("expected ErrDirectAccessUnsupported, got %v", err)
	}
}
