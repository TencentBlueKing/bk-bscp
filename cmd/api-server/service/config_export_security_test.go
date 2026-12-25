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

func TestSafeZipEntryName(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  string
		err   bool
	}{
		{name: "rooted config path", parts: []string{"/etc", "app.conf"}, want: "etc/app.conf"},
		{name: "backslash normalized", parts: []string{"etc\\app", "config.ini"}, want: "etc/app/config.ini"},
		{name: "parent traversal", parts: []string{"/etc/../../.ssh", "authorized_keys"}, err: true},
		{name: "name traversal", parts: []string{"/etc", "../../secret"}, err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := safeZipEntryName(tt.parts...)
			if (err != nil) != tt.err || got != tt.want {
				t.Fatalf("safeZipEntryName() = %q, %v, want %q, error %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestContentDisposition(t *testing.T) {
	header := contentDisposition("服务\r\nname.zip")
	if strings.ContainsAny(header, "\r\n") {
		t.Fatalf("content disposition contains CR/LF: %q", header)
	}
	if !strings.Contains(header, `filename="__name.zip"`) {
		t.Fatalf("missing safe fallback filename: %q", header)
	}
	if !strings.Contains(header, "filename*=UTF-8''") {
		t.Fatalf("missing RFC 5987 filename: %q", header)
	}
}
