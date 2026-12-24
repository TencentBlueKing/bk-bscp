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

package bkcmdb

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCMDBRequestBodyOmitsBkSupplierAccount(t *testing.T) {
	cases := []struct {
		name string
		body any
	}{
		{
			name: "resource watch",
			body: &WatchResourceRequest{
				BkResource:   "host",
				BkEventTypes: []string{"update"},
				BkFields:     []string{"bk_host_id", "bk_agent_id"},
			},
		},
		{
			name: "search set",
			body: SearchSetReq{
				BkBizID: 2,
				Fields:  []string{"bk_set_id", "bk_set_name"},
				Page:    &PageParam{Start: 0, Limit: 20},
			},
		},
		{
			name: "search module",
			body: SearchModuleReq{
				BkBizID: 2,
				BkSetID: 3,
				Fields:  []string{"bk_module_id", "bk_module_name"},
				Page:    &PageParam{Start: 0, Limit: 20},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.body)
			if err != nil {
				t.Fatalf("marshal request body failed: %v", err)
			}
			if strings.Contains(string(raw), "bk_supplier_account") {
				t.Fatalf("request body must not contain bk_supplier_account, got %s", raw)
			}
			assertNoBkSupplierAccountJSONTag(t, tc.body)
		})
	}
}

func assertNoBkSupplierAccountJSONTag(t *testing.T, body any) {
	t.Helper()

	typ := reflect.TypeOf(body)
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		t.Fatalf("request body must be a struct, got %s", typ.Kind())
	}

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if name == "bk_supplier_account" {
			t.Fatalf("%s.%s still declares json tag bk_supplier_account", typ.Name(), field.Name)
		}
	}
}
