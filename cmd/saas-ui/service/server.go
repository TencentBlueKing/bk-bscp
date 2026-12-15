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
	r.Get("/403.html", web.Render403Handler(cfg.Index).ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/logout", logoutHandler(cfg))
		r.Handle("/*", blockFileStream(newGatewayProxy(cfg, logger)))
	})

	index := requireLogin(cfg)(web.RenderIndexHandler(cfg.Index))
	r.Get("/", index.ServeHTTP)
	r.NotFound(index.ServeHTTP)

	return r
}
