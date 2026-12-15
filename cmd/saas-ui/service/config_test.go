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
	"strings"
	"testing"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("BK_APIGW_URL", "https://bk-bscp.apigw.example.com/prod")
	t.Setenv("BKPAAS_APP_ID", "bk-bscp-saas")
	t.Setenv("BKPAAS_APP_SECRET", "secret")
	t.Setenv("BKPAAS_LOGIN_URL", "https://login.example.com/")
	t.Setenv("BK_LOGIN_URL", "")
	t.Setenv("PORT", "")
}

func TestLoadConfigDefaults(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != ":5000" {
		t.Fatalf("address = %q", cfg.Address)
	}
	if cfg.GatewayURL.String() != "https://bk-bscp.apigw.example.com/prod" {
		t.Fatalf("gateway = %q", cfg.GatewayURL)
	}
	if cfg.AppCode != "bk-bscp-saas" || cfg.AppSecret != "secret" {
		t.Fatalf("credentials not loaded")
	}
	if cfg.LoginURL() != "https://login.example.com/?c_url=" ||
		cfg.LoginPlainURL() != "https://login.example.com/plain/?c_url=" {
		t.Fatalf("login urls = %q %q", cfg.LoginURL(), cfg.LoginPlainURL())
	}

	idx := cfg.Index
	if !idx.ContentDirectAccess || idx.SiteURL != "/" || idx.StaticURL != "/web" || idx.APIURL != "" || idx.ProxyAPI {
		t.Fatalf("unexpected index config: %+v", idx)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("PORT", "8080")
	t.Setenv("BK_LOGIN_URL", "http://login.o.example.com")
	t.Setenv("BK_IAM_HOST", "https://iam")
	t.Setenv("BK_CC_HOST", "https://cmdb")
	t.Setenv("USER_MAN_USE_ESB", "true")
	t.Setenv("ENABLE_BK_NOTICE", "1")
	t.Setenv("GRPC_ADDR", "feed:9510")
	t.Setenv("BK_BSCP_DOCS", `{"help":"https://docs/help"}`)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != ":8080" {
		t.Fatalf("address = %q", cfg.Address)
	}
	if cfg.LoginHost != "http://login.o.example.com" {
		t.Fatalf("BK_LOGIN_URL should override BKPAAS_LOGIN_URL, got %q", cfg.LoginHost)
	}
	idx := cfg.Index
	if idx.IAMHost != "https://iam" || idx.CMDBHost != "https://cmdb" || !idx.UserManUseESB ||
		!idx.EnableBKNotice || idx.GrpcAddr != "feed:9510" || idx.Docs["help"] != "https://docs/help" {
		t.Fatalf("unexpected index config: %+v", idx)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	cases := map[string]struct {
		key, value, want string
	}{
		"gateway missing":  {"BK_APIGW_URL", "", "BK_APIGW_URL"},
		"gateway relative": {"BK_APIGW_URL", "/prod", "BK_APIGW_URL"},
		"secret missing":   {"BKPAAS_APP_SECRET", "", "BKPAAS_APP_SECRET"},
		"login missing":    {"BKPAAS_LOGIN_URL", "", "BK_LOGIN_URL"},
		"bad bool":         {"USER_MAN_USE_ESB", "yes-please", "USER_MAN_USE_ESB"},
		"bad docs":         {"BK_BSCP_DOCS", `["x"]`, "BK_BSCP_DOCS"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv(c.key, c.value)
			_, err := LoadConfig()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want mention of %s", err, c.want)
			}
		})
	}
}
