package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
)

func TestProviderProxyDownload(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tests := []struct {
		name        string
		storageType cc.StorageMode
		path        string
		query       string
		wantStatus  int
	}{
		{"bkrepo get", cc.BkRepo, "/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/" + sha, "token=t", http.StatusOK},
		{"bkrepo head", cc.BkRepo, "/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/" + sha, "token=t", http.StatusOK},
		{"cos get", cc.S3, "/proxy/download/bscp-v1-biz-31/file/" + sha, "q-signature=s&q-sign-algorithm=a&q-ak=k&q-sign-time=t&q-key-time=t&q-header-list=host&q-url-param-list=", http.StatusOK},
		{"post denied", cc.BkRepo, "/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/" + sha, "token=t", http.StatusForbidden},
		{"path denied", cc.BkRepo, "/proxy/download/generic/repository/project/bscp-v1-biz-31/file/" + sha, "token=t", http.StatusForbidden},
		{"token denied", cc.BkRepo, "/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/" + sha, "", http.StatusForbidden},
		{"traversal denied", cc.BkRepo, "/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/../" + sha, "token=t", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r
				w.WriteHeader(http.StatusOK)
			}))
			defer upstream.Close()
			h := newProviderProxyHandler(tt.storageType, upstream.URL, upstream.URL)
			method := http.MethodGet
			if tt.name == "bkrepo head" {
				method = http.MethodHead
			} else if tt.name == "post denied" {
				method = http.MethodPost
			}
			req := httptest.NewRequest(method, "http://proxy"+tt.path+querySuffix(tt.query), strings.NewReader(""))
			req.Header.Set("Authorization", "secret")
			req.Header.Set("Range", "bytes=1-")
			resp := httptest.NewRecorder()
			h.ServeHTTP(resp, req)
			if resp.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", resp.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if got == nil || got.URL.Path != strings.TrimPrefix(tt.path, ProxyDownloadPrefix) || got.Header.Get("Authorization") != "" || got.Header.Get("Range") != "bytes=1-" {
					t.Fatalf("unexpected upstream request: %#v", got)
				}
			}
		})
	}
}

func querySuffix(query string) string {
	if query == "" {
		return ""
	}
	return "?" + query
}

func TestProviderProxyForwardCOSQuery(t *testing.T) {
	const (
		sha      = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		cosQuery = "q-sign-algorithm=sha1&q-ak=AKIDExample&q-sign-time=1700000000%3B1700003600&q-key-time=1700000000%3B1700003600&q-header-list=host&q-url-param-list=&q-signature=0123456789abcdef0123456789abcdef01234567"
	)
	want := map[string]string{
		"q-sign-algorithm": "sha1",
		"q-ak":             "AKIDExample",
		"q-sign-time":      "1700000000;1700003600",
		"q-key-time":       "1700000000;1700003600",
		"q-header-list":    "host",
		"q-url-param-list": "",
		"q-signature":      "0123456789abcdef0123456789abcdef01234567",
	}

	var got *http.Request
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	h := newProviderProxyHandler(cc.S3, upstream.URL, upstream.URL)
	req := httptest.NewRequest(http.MethodGet, "http://proxy"+ProxyDownloadPrefix+"/bscp-v1-biz-31/file/"+sha+"?"+cosQuery+"&extra=drop", nil)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}
	if got == nil {
		t.Fatal("upstream request was not received")
	}
	gotQuery := got.URL.Query()
	if len(gotQuery) != len(want) {
		t.Fatalf("forwarded query has %d params, want %d: %v", len(gotQuery), len(want), gotQuery)
	}
	for name, wantValue := range want {
		if values, ok := gotQuery[name]; !ok || len(values) != 1 || values[0] != wantValue {
			t.Errorf("param %s = %q, want single value %q", name, values, wantValue)
		}
	}
}

func TestProviderProxyDownloadRejectsBody(t *testing.T) {
	h := newProviderProxyHandler(cc.BkRepo, "http://repo.example", "http://cos.example")
	req := httptest.NewRequest(http.MethodGet, "http://proxy/proxy/download/generic/temporary/download/project/bscp-v1-biz-31/file/0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef?token=t", strings.NewReader("body"))
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusForbidden)
	}
}
