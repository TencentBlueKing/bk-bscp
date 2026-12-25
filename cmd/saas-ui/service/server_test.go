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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	bscp "github.com/TencentBlueKing/bk-bscp"
)

// fakeWeb 用请求路径区分页面, 并回显渲染时拿到的 IndexConfig
type fakeWeb struct{}

func (fakeWeb) RenderIndexHandler(conf *bscp.IndexConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"page": "index", "conf": conf})
	})
}

func (fakeWeb) Render403Handler(conf *bscp.IndexConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("403 page"))
	})
}

func (fakeWeb) FaviconHandler(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("favicon"))
}

func (fakeWeb) StaticFileHandler(prefix string) http.Handler {
	return http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("static:" + r.URL.Path))
	}))
}

func newTestRouter(t *testing.T) (http.Handler, *http.Request) {
	t.Helper()
	gw, got := fakeGateway(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":"from-gateway"}`))
	})
	cfg := testConfig(t, gw.URL)
	cfg.Index = &bscp.IndexConfig{SiteURL: "/", StaticURL: "/web", ContentDirectAccess: true}
	return NewRouter(cfg, fakeWeb{}, discardLogger()), got
}

func serve(h http.Handler, method, target string, withLogin bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if withLogin {
		req.AddCookie(&http.Cookie{Name: "bk_ticket", Value: "ticket"})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRouterLocalRoutesNeedNoLogin(t *testing.T) {
	h, _ := newTestRouter(t)
	for target, want := range map[string]string{
		"/healthz":                       "OK",
		"/favicon.ico":                   "favicon",
		"/web/static/js/index.js":        "static:/static/js/index.js",
		"/web/login_success.html":        "static:/login_success.html",
		"/login_success.html":            "static:/login_success.html",
		"/403.html?msg=bm8gcGVybQ%3D%3D": "403 page",
	} {
		rec := serve(h, http.MethodGet, target, false)
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Fatalf("%s: status = %d, body = %q", target, rec.Code, rec.Body)
		}
	}
}

func TestRouterLogout(t *testing.T) {
	h, _ := newTestRouter(t)
	rec := serve(h, http.MethodGet, "/api/v1/logout", false)
	want := `{"data":{"login_url":"https://login.example.com/?c_url=",` +
		`"login_plain_url":"https://login.example.com/plain/?c_url="}}`
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestRouterBlocksFileStream(t *testing.T) {
	h, _ := newTestRouter(t)
	blocked := []string{
		"PUT /api/v1/biz/2/content/upload",
		"GET /api/v1/biz/2/content/download",
		"POST /api/v1/biz/2/content/multipart/init",
		"PUT /api/v1/biz/2/content/multipart/upload",
		"PUT /api/v1/api/create/content/upload",
		"POST /api/v1/config/biz/2/projects/p/template_spaces/3/templates/import/a.zip",
		"POST /api/v1/config/biz/2/projects/p/envs/e/apps/4/config_item/import/a.zip",
		"GET /api/v1/config/biz/2/projects/p/envs/e/apps/4/releases/5/config_item/export",
		"GET /api/v1/config/biz/2/projects/p/template_spaces/3/templates/6/export",
	}
	for _, c := range blocked {
		method, target, _ := strings.Cut(c, " ")
		rec := serve(h, method, target, true)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_REQUEST") {
			t.Fatalf("%s: status = %d, body = %s", c, rec.Code, rec.Body)
		}
	}

	allowed := []string{
		"POST /api/v1/biz/2/content/upload_url",
		"POST /api/v1/biz/2/content/upload/confirm",
		"GET /api/v1/biz/2/content/download_url",
		"GET /api/v1/biz/2/content/metadata",
		"POST /api/v1/config/biz/2/projects/p/envs/e/apps/4/config_item/import_by_transfer",
		"GET /api/v1/config/biz/2/projects/p/envs/e/apps/4/releases/5/config_item/export_url",
		"GET /api/v1/config/biz/2/projects/p/template_spaces/3/templates/6/export_url",
		"GET /api/v1/biz/2/projects/p/envs/e/apps/4/releases/5/kvs/export",
	}
	for _, c := range allowed {
		method, target, _ := strings.Cut(c, " ")
		rec := serve(h, method, target, true)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "from-gateway") {
			t.Fatalf("%s: status = %d, body = %s", c, rec.Code, rec.Body)
		}
	}
}

func TestRouterPageRedirectsToLogin(t *testing.T) {
	h, _ := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/space/2/service/all?tab=1", nil)
	req.Host = "internal:5000"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "bk-bscp-saas.example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d", rec.Code)
	}
	want := "https://login.example.com/?c_url=" +
		url.QueryEscape("https://bk-bscp-saas.example.com/space/2/service/all?tab=1")
	if loc := rec.Header().Get("Location"); loc != want {
		t.Fatalf("location = %q, want %q", loc, want)
	}

	rec = serve(h, http.MethodGet, "/", false)
	if rec.Code != http.StatusFound ||
		rec.Header().Get("Location") != "https://login.example.com/?c_url="+url.QueryEscape("http://example.com/") {
		t.Fatalf("status = %d, location = %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRouterRendersIndexWhenLoggedIn(t *testing.T) {
	h, _ := newTestRouter(t)
	for _, target := range []string{"/", "/space/2/service/all"} {
		rec := serve(h, http.MethodGet, target, true)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d", target, rec.Code)
		}
		var got struct {
			Page string
			Conf bscp.IndexConfig
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Page != "index" || !got.Conf.ContentDirectAccess || got.Conf.SiteURL != "/" || got.Conf.APIURL != "" {
			t.Fatalf("%s: unexpected render %+v", target, got)
		}
	}
}

func TestRouterRendersIndexWithSubPath(t *testing.T) {
	h, _ := newTestRouter(t)
	for scriptName, prefix := range map[string]string{
		"/bk-bscp-saas":                "/bk-bscp-saas",
		"/bk-bscp-saas/":               "/bk-bscp-saas",
		"/prod--bk-bscp-saas":          "/prod--bk-bscp-saas",
		"/prod--default--bk-bscp-saas": "/prod--default--bk-bscp-saas",
		"":                             "",
		"/other-app":                   "",
		"/evil.com/bk-bscp-saas":       "",
		"//evil.com--bk-bscp-saas":     "",
		"/bk-bscp-saas-x":              "",
		"/x';alert(1);'--bk-bscp-saas": "",
	} {
		req := httptest.NewRequest(http.MethodGet, "/space/2/service/all", nil)
		req.AddCookie(&http.Cookie{Name: "bk_ticket", Value: "ticket"})
		req.Header.Set("X-Script-Name", scriptName)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		var got struct{ Conf bscp.IndexConfig }
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Conf.StaticURL != prefix+"/web" || got.Conf.SiteURL != prefix+"/" || got.Conf.APIURL != prefix {
			t.Fatalf("%q: unexpected render %+v", scriptName, got.Conf)
		}
	}
}

func TestRouterPageRedirectsToLoginWithSubPath(t *testing.T) {
	h, _ := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/space/2/service/all?tab=1", nil)
	req.Header.Set("X-Forwarded-Proto", "http")
	req.Header.Set("X-Forwarded-Host", "apps.example.com")
	req.Header.Set("X-Script-Name", "/bk-bscp-saas")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	want := "https://login.example.com/?c_url=" +
		url.QueryEscape("http://apps.example.com/bk-bscp-saas/space/2/service/all?tab=1")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
		t.Fatalf("status = %d, location = %q, want %q", rec.Code, rec.Header().Get("Location"), want)
	}
}
