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
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/internal/components/bknotice"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

func TestGetCurrentAnnouncements(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body       string
		wantStatus int
	}{
		{"success", http.StatusOK, `{"code":0,"data":[{"id":42,"title":"示例公告"}]}`, http.StatusOK},
		{"forbidden", http.StatusForbidden, `{"code":1640302,"data":null}`, http.StatusBadGateway},
		{"business error", http.StatusOK, `{"code":1,"message":"upstream error"}`, http.StatusBadGateway},
		{"invalid response", http.StatusOK, `not json`, http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/apigw/v1/announcement/get_current_announcements/", r.URL.Path)
				assert.Equal(t, "tenant-a", r.Header.Get(constant.BkTenantID))
				assert.Equal(t, "bk_bscp", r.URL.Query().Get("platform"))
				assert.Equal(t, "zh-cn", r.URL.Query().Get("language"))
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			svc := bkNoticeService{client: bknotice.NewClient(cc.ApiServerSetting{
				BKNotice:     cc.BKNotice{Host: server.URL},
				Esb:          cc.Esb{AppCode: "bk_bscp"},
				FeatureFlags: cc.FeatureFlags{EnableMultiTenantMode: true},
			})}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/announcements", nil)
			req.Header.Set(constant.BkTenantID, "tenant-b")
			ctx := kit.WithKit(req.Context(), &kit.Kit{TenantID: "tenant-a", Lang: "zh-cn"})
			recorder := httptest.NewRecorder()
			svc.GetCurrentAnnouncements(recorder, req.WithContext(ctx))

			require.Equal(t, tc.wantStatus, recorder.Code)
			if tc.wantStatus == http.StatusOK {
				require.Contains(t, recorder.Body.String(), `"title":"示例公告"`)
			} else {
				require.Contains(t, recorder.Body.String(), `"code":"BAD_GATEWAY"`)
				require.NotContains(t, recorder.Body.String(), "upstream error")
			}
		})
	}
}
