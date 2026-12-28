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

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/metadata"
)

func TestFeedServerMuxIgnoresClientGrpcMetadata(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/feed/v1/...", nil)
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Grpc-Metadata-X-Bkapi-User-Name", "zhao.alpha")
	req.Header.Set("Grpc-Metadata-Sidecar-Meta", `{"bid":1}`)

	annotated, err := runtime.AnnotateContext(context.Background(), newGrpcMux(), req, "/bk.bscp.Upstream/Handshake")
	if err != nil {
		t.Fatalf("annotate context: %v", err)
	}

	md, ok := metadata.FromOutgoingContext(annotated)
	if !ok {
		t.Fatal("missing outgoing metadata")
	}

	if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer token" {
		t.Fatalf("authorization metadata = %v, want Bearer token", got)
	}
	if got := md.Get("x-bkapi-user-name"); len(got) != 0 {
		t.Fatalf("client grpc metadata user should be dropped, got %v", got)
	}
	if got := md.Get("sidecar-meta"); len(got) != 0 {
		t.Fatalf("client grpc metadata sidecar-meta should be dropped, got %v", got)
	}
}
