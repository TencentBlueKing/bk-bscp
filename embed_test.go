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

package bscp

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIndexTemplateDataContentDirectAccess(t *testing.T) {
	data := indexTemplateData(&IndexConfig{ContentDirectAccess: true, APIURL: "https://api"}, "{}")
	if data["CONTENT_DIRECT_ACCESS"] != true || data["BK_BCS_BSCP_API"] != "https://api" {
		t.Fatalf("unexpected template data: %v", data)
	}
	if data := indexTemplateData(&IndexConfig{ProxyAPI: true}, "{}"); data["CONTENT_DIRECT_ACCESS"] != false ||
		data["BK_BCS_BSCP_API"] != "/bscp" {
		t.Fatalf("unexpected template data: %v", data)
	}
}

// TestMergeConfigUsesCallerDocs 文档链接由调用方传入并覆盖 config.json
func TestMergeConfigUsesCallerDocs(t *testing.T) {
	e := NewEmbedWeb()
	base, err := e.mergeConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	merged, err := e.mergeConfig(map[string]string{"help": "https://docs/help", "extra": "x"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(merged, &got); err != nil {
		t.Fatal(err)
	}
	if got["help"] != "https://docs/help" || got["extra"] != "x" {
		t.Fatalf("docs not merged: %s (base %s)", merged, base)
	}
}

// TestUIIndexRendersContentDirectAccess 前端源模板 ui/index.html 下发直连开关
func TestUIIndexRendersContentDirectAccess(t *testing.T) {
	tpl := template.Must(template.ParseFiles("ui/index.html"))
	for _, enabled := range []bool{true, false} {
		var out strings.Builder
		if err := tpl.Execute(&out, indexTemplateData(&IndexConfig{ContentDirectAccess: enabled}, "{}")); err != nil {
			t.Fatal(err)
		}
		want := "var CONTENT_DIRECT_ACCESS = 'false';"
		if enabled {
			want = "var CONTENT_DIRECT_ACCESS = 'true';"
		}
		if !strings.Contains(out.String(), want) {
			t.Fatalf("expected %q in rendered index.html", want)
		}
	}
}

func TestParseFrontendVariant(t *testing.T) {
	cases := []struct {
		in      string
		want    FrontendVariant
		wantErr bool
	}{
		{in: "", want: FrontendNew},
		{in: "new", want: FrontendNew},
		{in: "old", want: FrontendOld},
		{in: "invalid", wantErr: true},
	}

	for _, c := range cases {
		got, err := ParseFrontendVariant(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseFrontendVariant(%q) expected error, got nil", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseFrontendVariant(%q) unexpected err: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseFrontendVariant(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNewEmbedWebWithVariantSelectsAssets(t *testing.T) {
	renderBody := func(v FrontendVariant) string {
		web := NewEmbedWebWithVariant(v)
		rr := httptest.NewRecorder()
		web.RenderIndexHandler(&IndexConfig{}).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		return rr.Body.String()
	}

	if body := renderBody(FrontendNew); !strings.Contains(body, "new-ui") {
		t.Errorf("new variant index body = %q, want contain %q", body, "new-ui")
	}
	if body := renderBody(FrontendOld); !strings.Contains(body, "old-ui") {
		t.Errorf("old variant index body = %q, want contain %q", body, "old-ui")
	}
}

// TestNewEmbedWebDefaultsToNew 确保保留无参构造的向后兼容行为（默认新 UI）。
func TestNewEmbedWebDefaultsToNew(t *testing.T) {
	web := NewEmbedWeb()
	rr := httptest.NewRecorder()
	web.RenderIndexHandler(&IndexConfig{}).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if body := rr.Body.String(); !strings.Contains(body, "new-ui") {
		t.Errorf("NewEmbedWeb index body = %q, want contain %q", body, "new-ui")
	}
}
