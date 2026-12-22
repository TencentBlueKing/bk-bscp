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

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/internal/runtime/ctl"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/ctl/cmd"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/config"
	"github.com/TencentBlueKing/bk-bscp/pkg/metrics"
)

func TestMain(m *testing.M) {
	metrics.InitMetrics("127.0.0.1:0")
	m.Run()
}

func setRunEnv(runEnv string) {
	cc.SetG(cc.GlobalSettings{BaseConf: cc.BaseConf{RunEnv: runEnv}})
}

func requestStatus(t *testing.T, h http.Handler, path string) int {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	h.ServeHTTP(rec, req)

	return rec.Code
}

// 生产默认只暴露 metrics，pprof 与 ctl 不注册，避免未认证调试端点暴露。
func TestRegisterCommonToolHandlerProdMode(t *testing.T) {
	setRunEnv(config.ProdEnv)

	h := RegisterCommonToolHandler()
	require.Equal(t, http.StatusOK, requestStatus(t, h, "/metrics"))
	require.Equal(t, http.StatusNotFound, requestStatus(t, h, "/debug/pprof/"))
	require.Equal(t, http.StatusNotFound, requestStatus(t, h, "/ctl"))
}

// 开发模式下允许 pprof；ctl 仅在 LoadCtl 初始化后注册，避免 handler 为 nil 时注册导致 panic。
func TestRegisterCommonToolHandlerDevMode(t *testing.T) {
	setRunEnv(config.DevEnv)

	h := RegisterCommonToolHandler()
	require.Equal(t, http.StatusOK, requestStatus(t, h, "/metrics"))
	require.Equal(t, http.StatusOK, requestStatus(t, h, "/debug/pprof/"))
	require.Equal(t, http.StatusNotFound, requestStatus(t, h, "/ctl"))

	require.NoError(t, ctl.LoadCtl(cmd.WithLog()))
	h = RegisterCommonToolHandler()
	require.Equal(t, http.StatusOK, requestStatus(t, h, "/ctl"))
}
