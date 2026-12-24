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
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
)

type fileScopeClient struct{ stubCfgClient }

func (c *stubCfgClient) CheckFileScope(_ context.Context, r *pbcs.CheckFileScopeReq, _ ...grpc.CallOption) (*pbcs.CheckFileScopeResp, error) {
	matches := r.BizId == 2 && (r.AppId == 3 || r.TemplateSpaceId == 9)
	if r.TemplateSpaceId == 10 {
		return &pbcs.CheckFileScopeResp{Matches: r.BizId == 2, ResourceType: pbcs.CheckFileScopeResp_PROCESS_TEMPLATE}, nil
	}
	kind := pbcs.CheckFileScopeResp_APP
	if r.TemplateSpaceId != 0 {
		kind = pbcs.CheckFileScopeResp_TEMPLATE
	}
	return &pbcs.CheckFileScopeResp{Matches: matches, ResourceType: kind, ProjectId: 4, EnvId: 5}, nil
}

func TestFileScope(t *testing.T) {
	client := &fileScopeClient{stubCfgClient{ensureErr: status.Error(codes.Internal, "unexpected default project lookup")}}
	p := &proxy{cfgClient: client}
	for _, tc := range []struct {
		name            string
		biz, app, space uint32
		code            int
	}{
		{"app without scope", 2, 3, 0, 200},
		{"template without scope", 2, 0, 9, 200},
		{"other biz", 3, 0, 9, 403},
		{"no resource", 2, 0, 0, 403},
		{"ambiguous resource", 2, 3, 9, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := newDownloadURLReq(validSign)
			k := kit.MustGetKit(req.Context())
			k.BizID, k.AppID, k.TmplSpaceID = tc.biz, tc.app, tc.space
			rr := httptest.NewRecorder()
			p.fileScope(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if k.ProjectID != 4 || (tc.app != 0 && k.EnvID != 5) {
					t.Fatal("incorrect scope")
				}
				w.WriteHeader(200)
			})).ServeHTTP(rr, req)
			if rr.Code != tc.code {
				t.Fatalf("got %d, want %d: %s", rr.Code, tc.code, rr.Body)
			}
		})
	}
}

func TestFileIAMDenial(t *testing.T) {
	s := &repoService{authorizer: &stubAuthorizer{authErr: status.Error(codes.PermissionDenied, "denied")}}
	for _, handler := range []http.HandlerFunc{s.UploadFile, s.InitMultipartUploadFile, s.MultipartUploadFile, s.CompleteMultipartUploadFile, s.FileMetadata, s.DownloadFile, s.DownloadFileURL} {
		rr := httptest.NewRecorder()
		handler(rr, newDownloadURLReq(validSign))
		if rr.Code != 403 {
			t.Fatalf("expected IAM denial, got %d", rr.Code)
		}
	}
}

type writeOnlyAuth struct{ stubAuthorizer }

func (a *writeOnlyAuth) Authorize(k *kit.Kit, res ...*meta.ResourceAttribute) error {
	for _, r := range res {
		if r.Action == meta.View && (r.Type == meta.App || (k.TmplSpaceID != 0 && r.Type == meta.Project)) {
			return status.Error(codes.PermissionDenied, "read denied")
		}
	}
	return nil
}
func TestFileWriteOnly(t *testing.T) {
	svc := repoService{authorizer: &writeOnlyAuth{}}
	for _, k := range []*kit.Kit{{BizID: 2, ProjectID: 4, EnvID: 5, AppID: 3}, {BizID: 2, ProjectID: 4, TmplSpaceID: 9}} {
		if err := svc.authorizeFile(k, meta.Update); err != nil {
			t.Fatal(err)
		}
		if err := svc.authorizeFile(k, meta.View); err == nil {
			t.Fatal("read should be denied")
		}
	}
}

type processFileAuthorizer struct {
	stubAuthorizer
	resources []*meta.ResourceAttribute
}

func (a *processFileAuthorizer) Authorize(_ *kit.Kit, res ...*meta.ResourceAttribute) error {
	a.resources = res
	return nil
}

func TestProcessFileScope(t *testing.T) {
	p := &proxy{cfgClient: &stubCfgClient{ensureErr: status.Error(codes.Internal, "unexpected default project lookup")}}
	req := newDownloadURLReq(validSign)
	k := kit.MustGetKit(req.Context())
	k.AppID, k.TmplSpaceID = 0, 10
	called := false
	p.fileScope(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if k.ProjectID != 0 || k.EnvID != 0 {
			t.Fatal("unexpected process project scope")
		}
		auth := &processFileAuthorizer{}
		svc := repoService{authorizer: auth}
		for action, want := range map[meta.Action]meta.Action{meta.Update: meta.Create, meta.View: meta.View} {
			if err := svc.authorizeFile(k, action); err != nil {
				t.Fatal(err)
			}
			res := auth.resources
			if len(res) != 2 || res[0].Action != meta.FindBusinessResource || res[1].Type != meta.ProcConfigMgmt ||
				res[1].Action != want || res[1].BizID != k.BizID {
				t.Fatalf("wrong IAM resources for %v", action)
			}
		}
	})).ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Fatal("process request rejected")
	}
}
