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

package pbcs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

type routeRecorder struct {
	ConfigServer
	called string
}

func (r *routeRecorder) GetConfigItem(context.Context, *GetConfigItemReq) (*GetConfigItemResp, error) {
	r.called = "GetConfigItem"
	return &GetConfigItemResp{}, nil
}

func (r *routeRecorder) CompareConfigItemConflicts(context.Context, *CompareConfigItemConflictsReq) (
	*CompareConfigItemConflictsResp, error) {
	r.called = "CompareConfigItemConflicts"
	return &CompareConfigItemConflictsResp{}, nil
}

func (r *routeRecorder) GetConfigTemplate(context.Context, *GetConfigTemplateReq) (*GetConfigTemplateResp, error) {
	r.called = "GetConfigTemplate"
	return &GetConfigTemplateResp{}, nil
}

func (r *routeRecorder) ConfigTemplateVariable(context.Context, *ConfigTemplateVariableReq) (
	*ConfigTemplateVariableResp, error) {
	r.called = "ConfigTemplateVariable"
	return &ConfigTemplateVariableResp{}, nil
}

// 蓝鲸网关上这几组资源的静态段和参数段重叠，网关按静态段优先转发；后端 grpc-gateway 后注册的路由优先，
// 因此静态段路由的 rpc 必须在 proto 中排在参数段路由的 rpc 之后。
func TestOverlappingRoutesPreferStaticSegment(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/api/v1/config/biz/1/apps/2/config_items/compare_conflicts", "CompareConfigItemConflicts"},
		{"/api/v1/config/biz/1/apps/2/config_items/3", "GetConfigItem"},
		{"/api/v1/config/biz_id/1/config_template/variable", "ConfigTemplateVariable"},
		{"/api/v1/config/biz_id/1/config_template/2", "GetConfigTemplate"},
	}

	for _, c := range cases {
		recorder := &routeRecorder{}
		mux := runtime.NewServeMux()
		if err := RegisterConfigHandlerServer(context.Background(), mux, recorder); err != nil {
			t.Fatalf("register handler: %v", err)
		}

		resp := httptest.NewRecorder()
		mux.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, c.path, nil))

		if recorder.called != c.want {
			t.Errorf("GET %s routed to %q (status %d), want %q", c.path, recorder.called, resp.Code, c.want)
		}
	}
}
