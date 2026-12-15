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

// Package service SaaS ui-server: 页面渲染、静态资源, 接口反代到 bk-bscp 网关
package service

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	bscp "github.com/TencentBlueKing/bk-bscp"
)

const readTimeout = 30 * time.Second

// NewServer 创建 HTTP 服务
func NewServer(cfg *Config, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              cfg.Address,
		Handler:           NewRouter(cfg, bscp.NewEmbedWeb(), logger),
		ReadHeaderTimeout: readTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      gatewayTimeout,
	}
}

// NewRouter 路由
func NewRouter(cfg *Config, web bscp.EmbedWebServer, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})

	r.Get("/favicon.ico", web.FaviconHandler)
	r.Get("/web/*", web.StaticFileHandler("/web").ServeHTTP)
	r.Get("/login_success.html", web.StaticFileHandler("").ServeHTTP)
	r.Get("/403.html", pageHandler(cfg, web.Render403Handler).ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/logout", logoutHandler(cfg))
		r.Handle("/*", blockFileStream(newGatewayProxy(cfg, logger)))
	})

	index := requireLogin(cfg)(pageHandler(cfg, web.RenderIndexHandler))
	r.Get("/", index.ServeHTTP)
	r.NotFound(index.ServeHTTP)

	return r
}

// pageHandler 按请求的访问前缀渲染页面, 无前缀时复用启动时创建的 handler
func pageHandler(cfg *Config, render func(*bscp.IndexConfig) http.Handler) http.Handler {
	root := render(cfg.Index)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prefix := sitePrefix(r, cfg.AppCode)
		if prefix == "" {
			root.ServeHTTP(w, r)
			return
		}
		render(indexWithPrefix(cfg.Index, prefix)).ServeHTTP(w, r)
	})
}

// indexWithPrefix 页面变量里的静态资源、路由、接口地址加上访问前缀
func indexWithPrefix(index *bscp.IndexConfig, prefix string) *bscp.IndexConfig {
	c := *index
	c.StaticURL = prefix + index.StaticURL
	c.SiteURL = prefix + index.SiteURL
	c.APIURL = prefix + index.APIURL
	return &c
}

var scriptNamePattern = regexp.MustCompile(`^/[a-z0-9-]+$`)

// sitePrefix PaaS 子路径访问时的前缀, 如 /bk-bscp-saas、/prod--bk-bscp-saas;
// 入口转发前已去掉前缀, 并通过 X-Script-Name 传入。独立域名访问时该头可被伪造, 只接受本应用的子路径
func sitePrefix(r *http.Request, appCode string) string {
	v := strings.TrimRight(strings.TrimSpace(r.Header.Get("X-Script-Name")), "/")
	if appCode == "" || !scriptNamePattern.MatchString(v) {
		return ""
	}
	if v == "/"+appCode || strings.HasSuffix(v, "--"+appCode) {
		return v
	}
	return ""
}
