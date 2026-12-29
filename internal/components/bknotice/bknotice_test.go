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

package bknotice

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
)

func TestRegisterSystem(t *testing.T) {
	for _, tc := range []struct {
		multiTenant bool
		wantTenant  string
	}{
		{true, "system"},
		{false, "default"},
	} {
		t.Run(tc.wantTenant, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/apigw/v1/register/", r.URL.Path)
				assert.Equal(t, tc.wantTenant, r.Header.Get(constant.BkTenantID))
				fmt.Fprint(w, `{"code":0,"data":{"id":1}}`)
			}))
			defer server.Close()
			client := NewClient(cc.ApiServerSetting{
				BKNotice:     cc.BKNotice{Host: server.URL},
				FeatureFlags: cc.FeatureFlags{EnableMultiTenantMode: tc.multiTenant},
			})
			require.NoError(t, client.RegisterSystem(t.Context()))
		})
	}
}

func TestAnnouncementTenantFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "default", r.Header.Get(constant.BkTenantID))
		fmt.Fprint(w, `{"code":0,"data":[]}`)
	}))
	defer server.Close()
	cfg := cc.ApiServerSetting{BKNotice: cc.BKNotice{Host: server.URL}}
	items, err := NewClient(cfg).GetCurrentAnnouncements(t.Context(), "", "zh-cn")
	require.NoError(t, err)
	require.Empty(t, items)

	cfg.FeatureFlags.EnableMultiTenantMode = true
	_, err = NewClient(cfg).GetCurrentAnnouncements(t.Context(), "", "zh-cn")
	require.ErrorContains(t, err, "missing tenant ID")
}

func TestAPIURLUsesCanonicalAPIGWPath(t *testing.T) {
	require.Equal(t,
		"https://bkapi.example.com/api/bk-notice/prod/apigw/v1/register/",
		apiURL("https://bkapi.example.com/api/bk-notice/prod", "/v1/register/"),
	)
	require.Equal(t,
		"https://bk-notice.apigw.o.woa.com/prod/apigw/v1/announcement/get_current_announcements/",
		apiURL("https://bk-notice.apigw.o.woa.com/prod", "/v1/announcement/get_current_announcements/"),
	)
}

func TestAPIURLTrimsHostTrailingSlash(t *testing.T) {
	require.Equal(t,
		"https://bkapi.example.com/api/bk-notice/prod/apigw/v1/register/",
		apiURL("https://bkapi.example.com/api/bk-notice/prod/", "/v1/register/"),
	)
}
