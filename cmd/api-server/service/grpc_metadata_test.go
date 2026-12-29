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
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/metadata"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

func TestAPIServerMuxIgnoresClientGrpcMetadataIdentity(t *testing.T) {
	assertMuxIgnoresClientGrpcMetadata(t, newGrpcMux())
}

func assertMuxIgnoresClientGrpcMetadata(t *testing.T, mux *runtime.ServeMux) {
	t.Helper()

	kt := &kit.Kit{
		Ctx:      context.Background(),
		User:     "wei.alpha",
		TenantID: "default",
		Rid:      "rid-1234567890123456",
		AppCode:  "bk-bscp",
	}
	ctx := kit.WithKit(context.Background(), kt)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/biz/2/apps/1/publish", nil)
	req.Header.Set("Grpc-Metadata-X-Bkapi-User-Name", "zhao.alpha")
	req.Header.Set("Grpc-Metadata-X-Bk-Tenant-Id", "forged-tenant")
	req.Header.Set("Grpc-Metadata-X-Bkapi-Biz-Id", "999")

	annotated, err := runtime.AnnotateContext(ctx, mux, req, "/bk.bscp.Config/GenerateReleaseAndPublish")
	if err != nil {
		t.Fatalf("annotate context: %v", err)
	}

	md, ok := metadata.FromOutgoingContext(annotated)
	if !ok {
		t.Fatal("missing outgoing metadata")
	}

	assertSingleMetadata(t, md, constant.UserKey, "wei.alpha")
	assertSingleMetadata(t, md, constant.BkTenantID, "default")
	assertSingleMetadata(t, md, constant.BizIDKey, "0")
}

func assertSingleMetadata(t *testing.T, md metadata.MD, key, want string) {
	t.Helper()
	got := md.Get(strings.ToLower(key))
	if len(got) != 1 || got[0] != want {
		t.Fatalf("metadata %s = %v, want [%s]", key, got, want)
	}
}
