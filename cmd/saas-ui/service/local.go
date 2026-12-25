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
	"net/url"
	"regexp"
	"strings"
)

// fileStreamPaths 文件字节经过网关的接口, SaaS 下文件内容走浏览器直连存储
var fileStreamPaths = []*regexp.Regexp{
	regexp.MustCompile(`^/api/v1/(inner/)?biz/[^/]+/content/(upload|download)/?$`),
	regexp.MustCompile(`^/api/v1/(inner/)?biz/[^/]+/content/multipart(/.*)?$`),
	regexp.MustCompile(`^/api/v1/api/(create/content/upload|get/content/download)/?$`),
	regexp.MustCompile(`^/api/v1/config/biz/.+/import/[^/]+$`),
	regexp.MustCompile(`^/api/v1/config/biz/.+/config_item/export/?$`),
	regexp.MustCompile(`^/api/v1/config/biz/.+/templates/[^/]+/export/?$`),
}

func isFileStreamPath(p string) bool {
	for _, re := range fileStreamPaths {
		if re.MatchString(p) {
			return true
		}
	}
	return false
}

// blockFileStream 文件流接口直接返回 400, 其余交给 next
func blockFileStream(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isFileStreamPath(r.URL.Path) {
			writeJSON(w, http.StatusBadRequest, errorBody("INVALID_REQUEST",
				"SaaS 下文件内容通过存储直连上传下载，不支持该接口", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// logoutHandler 与 api-server 的 LogoutHandler 返回结构一致
func logoutHandler(cfg *Config) http.HandlerFunc {
	body, _ := json.Marshal(map[string]*loginData{"data": newLoginData(cfg)})
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, body)
	}
}

func hasLoginCookie(r *http.Request) bool {
	for _, name := range []string{"bk_ticket", "bk_token"} {
		if c, err := r.Cookie(name); err == nil && strings.TrimSpace(c.Value) != "" {
			return true
		}
	}
	return false
}

// requireLogin 页面请求没有登录态 Cookie 时跳转登录页; Cookie 是否有效由网关在接口调用时校验
func requireLogin(cfg *Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hasLoginCookie(r) {
				next.ServeHTTP(w, r)
				return
			}
			http.Redirect(w, r, cfg.LoginURL()+url.QueryEscape(requestURL(r, cfg.AppCode)), http.StatusFound)
		})
	}
}

// requestURL 浏览器访问的完整地址, PaaS 入口转发时以 X-Forwarded-* 为准
func requestURL(r *http.Request, appCode string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := firstHeaderValue(r.Header.Get("X-Forwarded-Proto")); p == "http" || p == "https" {
		scheme = p
	}
	host := r.Host
	if h := firstHeaderValue(r.Header.Get("X-Forwarded-Host")); h != "" {
		host = h
	}
	return scheme + "://" + host + sitePrefix(r, appCode) + r.URL.RequestURI()
}

func firstHeaderValue(v string) string {
	if i := strings.IndexByte(v, ','); i >= 0 {
		v = v[:i]
	}
	return strings.TrimSpace(v)
}
