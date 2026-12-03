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

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestInitResBaseJSURL(t *testing.T) {
	conf := defaultUIConf()
	err := conf.initResBaseJSURL("bk-bscp")
	assert.NoError(t, err)
	assert.Equal(t, "", conf.Host.BKSharedResBaseJSURL)

	conf.Host.BKSharedResURL = "http://repo.test.com"
	err = conf.initResBaseJSURL("bk-bscp")
	assert.NoError(t, err)
	assert.Equal(t, "http://repo.test.com/bk_bscp/base.js", conf.Host.BKSharedResBaseJSURL)
}

func TestHostConfGetFromEnv(t *testing.T) {
	// 字段为空时, 从环境变量补充
	t.Run("fill from env when empty", func(t *testing.T) {
		t.Setenv(NewUIURLEnv, "https://new-ui.example.com")
		t.Setenv(OldUIURLEnv, "https://old-ui.example.com")

		h := &HostConf{}
		h.getFromEnv()
		assert.Equal(t, "https://new-ui.example.com", h.NewUIURL)
		assert.Equal(t, "https://old-ui.example.com", h.OldUIURL)
	})

	// 字段非空时, 显式配置优先, 不被环境变量覆盖
	t.Run("keep explicit config", func(t *testing.T) {
		t.Setenv(NewUIURLEnv, "https://new-ui.example.com")
		t.Setenv(OldUIURLEnv, "https://old-ui.example.com")

		h := &HostConf{
			NewUIURL: "https://explicit-new.example.com",
			OldUIURL: "https://explicit-old.example.com",
		}
		h.getFromEnv()
		assert.Equal(t, "https://explicit-new.example.com", h.NewUIURL)
		assert.Equal(t, "https://explicit-old.example.com", h.OldUIURL)
	})

	// iam 版本为空时, 从环境变量补充
	t.Run("fill iam version from env", func(t *testing.T) {
		t.Setenv(IAMVersionEnv, "v4")

		h := &HostConf{}
		h.getFromEnv()
		assert.Equal(t, "v4", h.IAMVersion)
		assert.True(t, h.IsIAMV4())
	})
}

func TestHostConfUserManBaseURL(t *testing.T) {
	h := &HostConf{UserManHost: "https://bkapi.example.com", BKUserWebURL: "https://bk-user.example.com"}

	// 开启开关走 esb, 使用 user_man_host
	t.Run("use esb host when enabled", func(t *testing.T) {
		h.UserManUseESB = true
		assert.Equal(t, "https://bkapi.example.com", h.UserManBaseURL())
	})

	// 关闭开关走网关, 使用 bk_user_web_url
	t.Run("use gateway url when disabled", func(t *testing.T) {
		h.UserManUseESB = false
		assert.Equal(t, "https://bk-user.example.com", h.UserManBaseURL())
	})

	// 关闭开关但未配置网关地址时返回空值, 由调用方告警, 不再静默回退
	t.Run("empty when gateway url missing", func(t *testing.T) {
		h.UserManUseESB = false
		h.BKUserWebURL = ""
		assert.Equal(t, "", h.UserManBaseURL())
	})
}

func TestUserManUseESBDefault(t *testing.T) {
	// 未配置 user_man_use_esb 时默认走 ESB, 保持存量行为
	conf := defaultUIConf()
	conf.Host.UserManHost = "https://bkapi.example.com"
	conf.Host.BKUserWebURL = "https://bk-user.example.com"
	assert.True(t, conf.Host.UserManUseESB)
	assert.Equal(t, "https://bkapi.example.com", conf.Host.UserManBaseURL())

	// 配置文件中显式 false 时覆盖默认值, 走网关
	yamlConf := "hosts:\n  user_man_host: https://bkapi.example.com\n  user_man_use_esb: false\n" +
		"  bk_user_web_url: https://bk-user.example.com\n"
	conf = defaultUIConf()
	assert.NoError(t, yaml.Unmarshal([]byte(yamlConf), conf))
	assert.False(t, conf.Host.UserManUseESB)
	assert.Equal(t, "https://bk-user.example.com", conf.Host.UserManBaseURL())

	// 配置文件中显式 true 时走 ESB
	yamlConf = "hosts:\n  user_man_host: https://bkapi.example.com\n  user_man_use_esb: true\n" +
		"  bk_user_web_url: https://bk-user.example.com\n"
	conf = defaultUIConf()
	assert.NoError(t, yaml.Unmarshal([]byte(yamlConf), conf))
	assert.True(t, conf.Host.UserManUseESB)
	assert.Equal(t, "https://bkapi.example.com", conf.Host.UserManBaseURL())
}

func TestHostConfIAMHost(t *testing.T) {
	h := &HostConf{BKIAMHost: "https://iam-v3.example.com"}

	// 未开启 v4 时, 即使配置了 bk_iam_v4_host 也使用 bk_iam_host
	t.Run("fallback when v4 disabled", func(t *testing.T) {
		h.BKIAMV4Host = "https://iam-v4.example.com"
		h.IAMVersion = ""
		assert.Equal(t, "https://iam-v3.example.com", h.IAMHost())
	})

	// 环境变量开启 v4 且配置了 bk_iam_v4_host 时使用 v4 地址
	t.Run("use v4 host when enabled by env", func(t *testing.T) {
		h.BKIAMV4Host = "https://iam-v4.example.com"
		h.IAMVersion = "v4"
		assert.Equal(t, "https://iam-v4.example.com", h.IAMHost())
	})

	// 开启 v4 但未配置 bk_iam_v4_host 时回退 bk_iam_host
	t.Run("fallback when v4 host missing", func(t *testing.T) {
		h.BKIAMV4Host = ""
		h.IAMVersion = "v4"
		assert.Equal(t, "https://iam-v3.example.com", h.IAMHost())
	})
}

func TestHostConfIAMApplyURL(t *testing.T) {
	tests := []struct {
		name string
		host HostConf
		want string
	}{
		{
			name: "v3",
			host: HostConf{BKIAMHost: "https://iam-v3.example.com", BKIAMV4Host: "https://iam-v4.example.com"},
			want: "https://iam-v3.example.com/apply-join-user-group",
		},
		{
			name: "v4",
			host: HostConf{BKIAMHost: "https://iam-v3.example.com", BKIAMV4Host: "https://iam-v4.example.com/",
				IAMVersion: "v4"},
			want: "https://iam-v4.example.com/permission/apply",
		},
		{
			// 回退到 V3 地址时，页面路径也使用 V3 的
			name: "v4 without v4 host",
			host: HostConf{BKIAMHost: "https://iam-v3.example.com", IAMVersion: "v4"},
			want: "https://iam-v3.example.com/apply-join-user-group",
		},
		{
			name: "no host",
			host: HostConf{IAMVersion: "v4"},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.host.IAMApplyURL())
		})
	}
}
