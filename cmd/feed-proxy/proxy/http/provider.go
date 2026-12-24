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

// Package http NOTES
package http

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
)

// ProxyDownloadPrefix is the prefix for download proxy.
var ProxyDownloadPrefix = "/proxy/download"

// ProviderProxyHandler returns a http.Handler for proxying download requests to the provider
func ProviderProxyHandler() http.Handler {
	upstream := cc.FeedProxy().Upstream
	return newProviderProxyHandler(upstream.StorageType, upstream.BkRepoHost, upstream.CosHost)
}

var (
	bkRepoDownloadPath = regexp.MustCompile(`^/generic/temporary/download/[^/]+/bscp-v1-biz-[0-9]+/file/[0-9a-f]{64}$`)
	cosDownloadPath    = regexp.MustCompile(`^/bscp-v1-biz-[0-9]+/file/[0-9a-f]{64}$`)
)

func newProviderProxyHandler(storageType cc.StorageMode, bkRepoHost, cosHost string) http.Handler {
	targetHost := bkRepoHost
	if storageType == cc.S3 {
		targetHost = cosHost
	}
	target, err := url.Parse(targetHost)
	if err != nil {
		panic(err)
	}

	proxy := &httputil.ReverseProxy{Rewrite: func(req *httputil.ProxyRequest) {
		pathValue, query, _ := validateDownloadRequest(req.In, storageType)
		req.SetURL(target)
		req.Out.URL.Path = pathValue
		req.Out.URL.RawPath = ""
		req.Out.URL.RawQuery = query
		req.Out.Header = allowedDownloadHeaders(req.In.Header)
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := validateDownloadRequest(r, storageType); !ok {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

func validateDownloadRequest(r *http.Request, storageType cc.StorageMode) (string, string, bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return "", "", false
	}
	if r.ContentLength > 0 || len(r.TransferEncoding) != 0 {
		return "", "", false
	}
	if r.URL.RawPath != "" || strings.ContainsAny(r.URL.Path, "\\\x00") || !strings.HasPrefix(r.URL.Path, ProxyDownloadPrefix) {
		return "", "", false
	}
	path := strings.TrimPrefix(r.URL.Path, ProxyDownloadPrefix)
	if path == "" || !strings.HasPrefix(path, "/") || path != cleanPath(path) {
		return "", "", false
	}
	if storageType == cc.BkRepo && !bkRepoDownloadPath.MatchString(path) {
		return "", "", false
	}
	if storageType == cc.S3 && !cosDownloadPath.MatchString(path) {
		return "", "", false
	}

	allowed := url.Values{}
	query := r.URL.Query()
	if storageType == cc.BkRepo {
		if len(query["token"]) != 1 || query.Get("token") == "" {
			return "", "", false
		}
		allowed.Set("token", query.Get("token"))
	} else {
		for _, name := range []string{
			"q-sign-algorithm", "q-ak", "q-sign-time", "q-key-time", "q-signature", "q-header-list",
		} {
			if len(query[name]) != 1 || query.Get(name) == "" {
				return "", "", false
			}
			allowed.Set(name, query.Get(name))
		}
		// q-url-param-list 的值可能为空字符串，仅要求参数存在且唯一。
		if len(query["q-url-param-list"]) != 1 {
			return "", "", false
		}
		allowed.Set("q-url-param-list", query.Get("q-url-param-list"))
	}
	return path, allowed.Encode(), true
}

func cleanPath(pathValue string) string {
	return path.Clean(pathValue)
}

func allowedDownloadHeaders(src http.Header) http.Header {
	dst := make(http.Header)
	for _, name := range []string{"Range", "If-Range", "If-Match", "If-None-Match", "Accept", "User-Agent"} {
		for _, value := range src.Values(name) {
			dst.Add(name, value)
		}
	}
	return dst
}
