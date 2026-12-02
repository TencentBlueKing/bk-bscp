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

package bkuser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

func TestVirtualUserLoginName(t *testing.T) {
	cc.SetG(cc.GlobalSettings{})
	if got := VirtualUserLoginName("admin"); got != "admin" {
		t.Fatalf("login name = %q, want admin", got)
	}

	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{EnableMultiTenantMode: true}})
	if got := VirtualUserLoginName("admin"); got != BKAdminLoginName {
		t.Fatalf("login name = %q, want %s", got, BKAdminLoginName)
	}

	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{
		EnableMultiTenantMode: true, BkUserName: "vadmin"}})
	if got := VirtualUserLoginName("admin"); got != "vadmin" {
		t.Fatalf("login name = %q, want vadmin", got)
	}

	// 未开启租户模式时沿用调用方配置的登录名，虚拟管理员配置不生效
	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{BkUserName: "vadmin"}})
	if got := VirtualUserLoginName("admin"); got != "admin" {
		t.Fatalf("login name = %q, want admin", got)
	}
}

func TestGetTenantBKAdminUsesConfiguredUserName(t *testing.T) {
	resetVirtualUserCache()
	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{
		UseLegacyUsername: true, BkUserName: "vadmin"}})

	admin, err := GetTenantBKAdmin(context.Background())
	if err != nil {
		t.Fatalf("get tenant admin: %v", err)
	}
	if admin.LoginName != "vadmin" || admin.BkUsername != "vadmin" {
		t.Fatalf("admin = %+v, want login name and bk username vadmin", admin)
	}
}

func TestResolveVirtualBKUsernameLegacy(t *testing.T) {
	resetVirtualUserCache()
	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{UseLegacyUsername: true}})

	got, err := ResolveVirtualBKUsername(context.Background(), "admin")
	if err != nil {
		t.Fatalf("resolve legacy username: %v", err)
	}
	if got != "admin" {
		t.Fatalf("bk username = %q, want admin", got)
	}

	got, err = ResolveVirtualBKUsername(context.Background(), "")
	if err != nil {
		t.Fatalf("legacy empty login name: %v", err)
	}
	if got != "" {
		t.Fatalf("legacy empty login name = %q, want empty", got)
	}
}

func TestResolveVirtualBKUsernameRejectsEmptyLoginName(t *testing.T) {
	resetVirtualUserCache()
	cc.SetG(cc.GlobalSettings{})

	if _, err := ResolveVirtualBKUsername(context.Background(), ""); err == nil {
		t.Fatal("empty login name should fail")
	}
}

func TestResolveVirtualBKUsernameLookup(t *testing.T) {
	resetVirtualUserCache()

	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/bk-user/prod/api/v3/open/tenant/virtual-users/-/lookup/" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("lookup_field") != "login_name" {
			t.Errorf("lookup_field = %s", r.URL.Query().Get("lookup_field"))
		}
		if r.URL.Query().Get("lookups") != "admin" {
			t.Errorf("lookups = %s", r.URL.Query().Get("lookups"))
		}
		if r.Header.Get("X-Bk-Tenant-Id") != constant.DefaultTenantID {
			t.Errorf("tenant = %s", r.Header.Get("X-Bk-Tenant-Id"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"bk_username":"admin-7f3a","login_name":"admin","display_name":"admin"}]}`))
	}))
	defer server.Close()

	cc.SetG(cc.GlobalSettings{
		Esb: cc.Esb{Endpoints: []string{server.URL}, AppCode: "bk-bscp", AppSecret: "secret"},
	})

	ctx := kit.WithKit(context.Background(), &kit.Kit{})
	got, err := ResolveVirtualBKUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("resolve username: %v", err)
	}
	if got != "admin-7f3a" {
		t.Fatalf("bk username = %q, want admin-7f3a", got)
	}

	got, err = ResolveVirtualBKUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("cached resolve: %v", err)
	}
	if got != "admin-7f3a" {
		t.Fatalf("cached bk username = %q, want admin-7f3a", got)
	}
	if calls.Load() != 1 {
		t.Fatalf("lookup calls = %d, want 1", calls.Load())
	}
}

// 配置的可以是真实用户：查不到同名虚拟用户时按 bk_username 原样使用，结果同样缓存。
func TestResolveVirtualBKUsernameFallsBackWhenNotVirtualUser(t *testing.T) {
	resetVirtualUserCache()

	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	cc.SetG(cc.GlobalSettings{
		Esb: cc.Esb{Endpoints: []string{server.URL}, AppCode: "bk-bscp", AppSecret: "secret"},
	})

	ctx := kit.WithKit(context.Background(), &kit.Kit{})
	for i := 0; i < 2; i++ {
		got, err := ResolveVirtualBKUsername(ctx, "real-user-9k2f")
		if err != nil {
			t.Fatalf("resolve real user: %v", err)
		}
		if got != "real-user-9k2f" {
			t.Fatalf("bk username = %q, want real-user-9k2f", got)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("lookup calls = %d, want 1", calls.Load())
	}
}

func TestResolveVirtualBKUsernameLookupErrorIsNotFallback(t *testing.T) {
	resetVirtualUserCache()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cc.SetG(cc.GlobalSettings{
		Esb: cc.Esb{Endpoints: []string{server.URL}, AppCode: "bk-bscp", AppSecret: "secret"},
	})

	ctx := kit.WithKit(context.Background(), &kit.Kit{})
	if _, err := ResolveVirtualBKUsername(ctx, "vadmin"); err == nil {
		t.Fatal("lookup failure should be returned instead of falling back")
	}
}

func TestResolveVirtualBKUsernameRequiresTenantInMultiMode(t *testing.T) {
	resetVirtualUserCache()
	cc.SetG(cc.GlobalSettings{FeatureFlags: cc.FeatureFlags{
		EnableMultiTenantMode: true,
		TenantMode:            cc.TenantModeMulti,
	}})

	if _, err := ResolveVirtualBKUsername(context.Background(), BKAdminLoginName); err == nil {
		t.Fatal("multi tenant lookup without tenant id should fail")
	}
}
