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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

const (
	headerBkapiAuthorization = "X-Bkapi-Authorization"
	headerBkapiErrorCode     = "X-Bkapi-Error-Code"
	headerBkapiErrorMessage  = "X-Bkapi-Error-Message"
	headerBkapiRequestID     = "X-Bkapi-Request-Id"
	headerBkapiFileContentID = "X-Bkapi-File-Content-Id"

	// bkapiUserAuthFailedCode 网关校验 bk_ticket/bk_token 失败
	bkapiUserAuthFailedCode = "1640001"

	// gatewayTimeout 略大于网关的后端超时 300 秒, 让网关先超时并把错误返回给浏览器
	gatewayTimeout = 310 * time.Second
)

// buildBkapiAuthorization 拼 X-Bkapi-Authorization: 服务端持有的应用凭证 + 浏览器的登录态 Cookie
func buildBkapiAuthorization(r *http.Request, appCode, appSecret string) string {
	payload := map[string]string{
		"bk_app_code":   appCode,
		"bk_app_secret": appSecret,
	}
	for _, name := range []string{"bk_ticket", "bk_token"} {
		if c, err := r.Cookie(name); err == nil && strings.TrimSpace(c.Value) != "" {
			payload[name] = strings.TrimSpace(c.Value)
		}
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

// stripBrowserHeaders 删除浏览器可以伪造或不该到达网关的请求头
func stripBrowserHeaders(h http.Header) {
	for _, k := range []string{"Cookie", "Origin", "Authorization", "X-Bk-Tenant-Id",
		"Access-Control-Request-Method", "Access-Control-Request-Headers"} {
		h.Del(k)
	}
	for k := range h {
		if strings.HasPrefix(k, "X-Bkapi-") && k != headerBkapiFileContentID {
			h.Del(k)
			continue
		}
		if strings.HasPrefix(k, "Grpc-Metadata-") {
			h.Del(k)
		}
	}
}

// newGatewayProxy /api/v1/* 原路径反代到网关
func newGatewayProxy(cfg *Config, logger *slog.Logger) http.Handler {
	target := cfg.GatewayURL
	basePath := strings.TrimRight(target.Path, "/")

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			auth := buildBkapiAuthorization(req, cfg.AppCode, cfg.AppSecret)
			stripBrowserHeaders(req.Header)
			req.Header.Set(headerBkapiAuthorization, auth)

			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = basePath + req.URL.Path
			req.URL.RawPath = ""
			req.Host = target.Host
		},
		ModifyResponse: func(resp *http.Response) error {
			rewriteGatewayResponse(resp, cfg, logger)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			status, msg := http.StatusBadGateway, "网关不可用"
			if errors.Is(err, context.DeadlineExceeded) {
				status, msg = http.StatusGatewayTimeout, "网关请求超时"
			}
			logger.Error("gateway proxy failed", slog.String("method", r.Method),
				slog.String("path", r.URL.Path), slog.Any("error", err))
			writeJSON(w, status, errorBody("BAD_GATEWAY", msg, nil))
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), gatewayTimeout)
		defer cancel()

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		proxy.ServeHTTP(ww, r.WithContext(ctx))

		logger.Info("gateway proxy access",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", ww.Status()),
			slog.String("latency", time.Since(start).String()),
			slog.String("bkapi_request_id", ww.Header().Get(headerBkapiRequestID)),
			slog.String("bkapi_error_code", ww.Header().Get(headerBkapiErrorCode)),
		)
	})
}

// rewriteGatewayResponse 改写网关自身的错误; 后端业务响应(含 IAM 403)原样透传
func rewriteGatewayResponse(resp *http.Response, cfg *Config, logger *slog.Logger) {
	errCode := resp.Header.Get(headerBkapiErrorCode)
	errMsg := resp.Header.Get(headerBkapiErrorMessage)
	loginRedirect := isLoginRedirect(resp, cfg.LoginHost)
	if errCode == "" && !loginRedirect {
		return
	}

	logger.Warn("gateway error response",
		slog.String("method", resp.Request.Method),
		slog.String("path", resp.Request.URL.Path),
		slog.Int("status", resp.StatusCode),
		slog.String("bkapi_request_id", resp.Header.Get(headerBkapiRequestID)),
		slog.String("bkapi_error_code", errCode),
		slog.String("bkapi_error_message", errMsg),
		slog.Bool("login_redirect", loginRedirect),
	)

	if errCode == bkapiUserAuthFailedCode || loginRedirect {
		replaceBody(resp, http.StatusUnauthorized, notLoggedInBody(cfg))
		return
	}
	replaceBody(resp, resp.StatusCode, errorBody(errCode, "网关错误："+errMsg, nil))
}

// isLoginRedirect 网关或其上游把请求重定向到登录页
func isLoginRedirect(resp *http.Response, loginHost string) bool {
	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return false
	}
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || loc.Hostname() == "" {
		return false
	}
	host := strings.ToLower(loc.Hostname())
	if lh, err := url.Parse(loginHost); err == nil && lh.Hostname() != "" && strings.EqualFold(lh.Hostname(), host) {
		return true
	}
	if host == "passport.woa.com" || strings.HasSuffix(host, ".passport.woa.com") {
		return true
	}
	return strings.Contains(host, "login") && (strings.HasSuffix(host, ".woa.com") || strings.HasSuffix(host, ".oa.com"))
}

// errorPayload / loginData 与 pkg/rest 的 ErrorPayload、UnauthorizedData 结构一致。
// 不直接引用 pkg/rest: 它会带进 pkg/config、pkg/cc 等后端依赖。
type errorPayload struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Data    interface{}   `json:"data"`
	Details []interface{} `json:"details"`
}

type loginData struct {
	LoginURL      string `json:"login_url"`
	LoginPlainURL string `json:"login_plain_url"`
}

func newLoginData(cfg *Config) *loginData {
	return &loginData{LoginURL: cfg.LoginURL(), LoginPlainURL: cfg.LoginPlainURL()}
}

// notLoggedInBody 与 rest.NotLoggedInErr 一致, 前端登录弹窗读取 error.data.login_plain_url
func notLoggedInBody(cfg *Config) []byte {
	return errorBody("UNAUTHENTICATED", "user not logged in", newLoginData(cfg))
}

func errorBody(code, message string, data interface{}) []byte {
	b, _ := json.Marshal(map[string]*errorPayload{
		"error": {Code: code, Message: message, Data: data, Details: []interface{}{}},
	})
	return b
}

func replaceBody(resp *http.Response, status int, body []byte) {
	if resp.Body != nil {
		_ = resp.Body.Close()
	}
	resp.StatusCode = status
	resp.Status = strconv.Itoa(status) + " " + http.StatusText(status)
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Location")
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
