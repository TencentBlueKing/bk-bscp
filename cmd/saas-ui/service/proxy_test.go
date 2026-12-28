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
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/render"

	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

func testConfig(t *testing.T, gateway string) *Config {
	t.Helper()
	u, err := url.Parse(gateway)
	if err != nil {
		t.Fatal(err)
	}
	return &Config{
		GatewayURL: u,
		AppCode:    "bk-bscp-saas",
		AppSecret:  "app-secret",
		LoginHost:  "https://login.example.com",
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// fakeGateway 记录收到的请求, 按 handler 返回
func fakeGateway(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *http.Request) {
	t.Helper()
	got := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r.Clone(r.Context())
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func decodeJSON(t *testing.T, body io.Reader) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.NewDecoder(body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestProxyInjectsCredentialsAndStripsBrowserHeaders(t *testing.T) {
	gw, got := fakeGateway(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerBkapiRequestID, "req-1")
		_, _ = w.Write([]byte(`{"data":{}}`))
	})
	h := newGatewayProxy(testConfig(t, gw.URL+"/prod"), discardLogger())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/biz/2/apps?x=1", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: "bk_ticket", Value: "ticket"})
	req.AddCookie(&http.Cookie{Name: "bk_token", Value: "token"})
	req.AddCookie(&http.Cookie{Name: "other", Value: "v"})
	for k, v := range map[string]string{
		"Origin":                          "https://evil",
		"Authorization":                   "Bearer x",
		"X-Bkapi-Authorization":           `{"bk_app_code":"forged"}`,
		"X-Bkapi-Jwt":                     "forged",
		"X-Bk-Tenant-Id":                  "forged",
		"X-Bscp-Operate-Way":              "WebUI",
		"X-Bscp-App-Id":                   "7",
		"X-Bscp-Template-Space-Id":        "8",
		"X-Bkapi-File-Content-Id":         "sha",
		"Accept-Language":                 "en",
		"Grpc-Metadata-X-Bkapi-User-Name": "zhao.alpha",
		"Grpc-Metadata-X-Bk-Tenant-Id":    "forged-tenant",
	} {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if got.URL.Path != "/prod/api/v1/config/biz/2/apps" || got.URL.RawQuery != "x=1" {
		t.Fatalf("upstream url = %s", got.URL)
	}
	for _, k := range []string{"Cookie", "Origin", "Authorization", "X-Bkapi-Jwt", "X-Bk-Tenant-Id",
		"Grpc-Metadata-X-Bkapi-User-Name", "Grpc-Metadata-X-Bk-Tenant-Id"} {
		if v := got.Header.Get(k); v != "" {
			t.Fatalf("header %s should be stripped, got %q", k, v)
		}
	}
	for k, v := range map[string]string{
		"X-Bscp-Operate-Way":       "WebUI",
		"X-Bscp-App-Id":            "7",
		"X-Bscp-Template-Space-Id": "8",
		"X-Bkapi-File-Content-Id":  "sha",
		"Accept-Language":          "en",
	} {
		if got.Header.Get(k) != v {
			t.Fatalf("header %s = %q, want %q", k, got.Header.Get(k), v)
		}
	}

	var auth map[string]string
	if err := json.Unmarshal([]byte(got.Header.Get(headerBkapiAuthorization)), &auth); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"bk_app_code": "bk-bscp-saas", "bk_app_secret": "app-secret",
		"bk_ticket": "ticket", "bk_token": "token"}
	if !reflect.DeepEqual(auth, want) {
		t.Fatalf("auth header = %v", auth)
	}
}

func TestProxyRewritesUnauthenticated(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"1640001": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(headerBkapiErrorCode, bkapiUserAuthFailedCode)
			w.Header().Set(headerBkapiErrorMessage, "user authentication failed")
			w.WriteHeader(http.StatusUnauthorized)
		},
		"302 to login host": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://login.example.com/?c_url=x", http.StatusFound)
		},
		"302 to passport": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://std.passport.woa.com/login", http.StatusFound)
		},
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			gw, _ := fakeGateway(t, handler)
			h := newGatewayProxy(testConfig(t, gw.URL), discardLogger())
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/user/info", nil))

			if rec.Code != http.StatusUnauthorized || rec.Header().Get("Location") != "" {
				t.Fatalf("status = %d, location = %q", rec.Code, rec.Header().Get("Location"))
			}
			body := decodeJSON(t, rec.Body)
			data := body["error"].(map[string]interface{})["data"].(map[string]interface{})
			if data["login_plain_url"] != "https://login.example.com/plain/?c_url=" {
				t.Fatalf("body = %v", body)
			}
		})
	}
}

// TestNotLoggedInBodyMatchesRest 401 响应体与 api-server 的 rest.NotLoggedInErr 一致
func TestNotLoggedInBodyMatchesRest(t *testing.T) {
	cfg := testConfig(t, "https://gw")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := render.Render(rec, req, rest.NotLoggedInErr(errors.New("user not logged in"),
		cfg.LoginURL(), cfg.LoginPlainURL())); err != nil {
		t.Fatal(err)
	}
	var mine map[string]interface{}
	if err := json.Unmarshal(notLoggedInBody(cfg), &mine); err != nil {
		t.Fatal(err)
	}
	if theirs := decodeJSON(t, rec.Body); !reflect.DeepEqual(mine, theirs) {
		t.Fatalf("body mismatch:\n saas-ui %v\n rest    %v", mine, theirs)
	}
}

func TestProxyRewritesGatewayError(t *testing.T) {
	gw, _ := fakeGateway(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerBkapiErrorCode, "1640401")
		w.Header().Set(headerBkapiErrorMessage, "app has no permission")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":1640401,"message":"raw"}`))
	})
	h := newGatewayProxy(testConfig(t, gw.URL), discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/x", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rec.Code)
	}
	e := decodeJSON(t, rec.Body)["error"].(map[string]interface{})
	if e["code"] != "1640401" || e["message"] != "网关错误：app has no permission" {
		t.Fatalf("error = %v", e)
	}
}

func TestProxyPassesBackendResponse(t *testing.T) {
	const backend = `{"error":{"code":"PERMISSION_DENIED","data":{"apply_url":"https://iam/apply"}}}`
	gw, _ := fakeGateway(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(backend))
	})
	h := newGatewayProxy(testConfig(t, gw.URL), discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/x", nil))

	if rec.Code != http.StatusForbidden || rec.Body.String() != backend {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestProxyGatewayUnavailable(t *testing.T) {
	gw := httptest.NewServer(http.NotFoundHandler())
	addr := gw.URL
	gw.Close()
	h := newGatewayProxy(testConfig(t, addr), discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/x", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d", rec.Code)
	}
}
