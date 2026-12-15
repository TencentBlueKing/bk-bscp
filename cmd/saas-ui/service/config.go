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
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	bscp "github.com/TencentBlueKing/bk-bscp"
)

const defaultPort = "5000"

// Config SaaS ui-server 配置, 全部来自环境变量
type Config struct {
	// Address 监听地址
	Address string
	// GatewayURL bk-bscp 网关地址, 如 https://bk-bscp.apigw.o.woa.com/prod
	GatewayURL *url.URL
	// AppCode / AppSecret SaaS 应用凭证, 不落盘、不打日志
	AppCode   string
	AppSecret string
	// LoginHost 统一登录地址, 不带结尾的 /
	LoginHost string
	// Index 页面变量
	Index *bscp.IndexConfig
}

// LoginURL 接口未登录时前端跳转的登录地址
func (c *Config) LoginURL() string {
	return c.LoginHost + "/?c_url="
}

// LoginPlainURL 接口未登录时前端弹窗使用的登录地址
func (c *Config) LoginPlainURL() string {
	return c.LoginHost + "/plain/?c_url="
}

// LoadConfig 从环境变量读取配置
func LoadConfig() (*Config, error) {
	port := env("PORT")
	if port == "" {
		port = defaultPort
	}
	cfg := &Config{
		Address:   ":" + port,
		AppCode:   env("BKPAAS_APP_ID"),
		AppSecret: env("BKPAAS_APP_SECRET"),
		LoginHost: strings.TrimRight(firstNonEmpty(env("BK_LOGIN_URL"), env("BKPAAS_LOGIN_URL")), "/"),
	}

	var errs []error
	gw, err := url.Parse(env("BK_APIGW_URL"))
	if err != nil || gw.Scheme == "" || gw.Host == "" {
		errs = append(errs, errors.New("BK_APIGW_URL must be an absolute url"))
	}
	cfg.GatewayURL = gw
	if cfg.AppCode == "" || cfg.AppSecret == "" {
		errs = append(errs, errors.New("BKPAAS_APP_ID and BKPAAS_APP_SECRET are required"))
	}
	if cfg.LoginHost == "" {
		errs = append(errs, errors.New("BKPAAS_LOGIN_URL or BK_LOGIN_URL is required"))
	}

	index, err := loadIndexConfig()
	if err != nil {
		errs = append(errs, err)
	}
	cfg.Index = index

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}

// loadIndexConfig 页面变量, 环境变量名与页面变量同名
func loadIndexConfig() (*bscp.IndexConfig, error) {
	var errs []error
	boolEnv := func(key string) bool {
		v := env(key)
		if v == "" {
			return false
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be a bool, got %q", key, v))
		}
		return b
	}

	conf := &bscp.IndexConfig{
		RunEnv:               env("RUN_ENV"),
		StaticURL:            "/web",
		SiteURL:              "/",
		APIURL:               "",
		IAMHost:              env("BK_IAM_HOST"),
		IAMApplyURL:          env("BK_IAM_APPLY_URL"),
		CMDBHost:             env("BK_CC_HOST"),
		BKSharedResBaseJSURL: env("BK_SHARED_RES_BASE_JS_URL"),
		EnableBKNotice:       boolEnv("ENABLE_BK_NOTICE"),
		Helper:               env("HELPER"),
		GrpcAddr:             env("GRPC_ADDR"),
		HttpAddr:             env("HTTP_ADDR"),
		NodeManHost:          env("BK_NODE_HOST"),
		UserManHost:          env("USER_MAN_HOST"),
		UserManUseESB:        boolEnv("USER_MAN_USE_ESB"),
		UserCenterURL:        env("USER_CENTER_URL"),
		ContentDirectAccess:  true,
	}

	if raw := env("BK_BSCP_DOCS"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &conf.Docs); err != nil {
			errs = append(errs, fmt.Errorf("BK_BSCP_DOCS must be a json object of strings: %w", err))
		}
	}

	return conf, errors.Join(errs...)
}

func env(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
