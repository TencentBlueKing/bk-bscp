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

package repo

import (
	"strings"
	"testing"
)

const validSign = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func TestGenNodeFullPath(t *testing.T) {
	got, err := GenNodeFullPath(validSign)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/file/"+validSign {
		t.Fatalf("unexpected path: %s", got)
	}

	// 大写十六进制字符属于合法字符集
	if _, err = GenNodeFullPath(strings.Repeat("A", 64)); err != nil {
		t.Fatalf("uppercase hex sign should be valid: %v", err)
	}

	invalidSigns := []string{
		"",
		"abc",
		strings.Repeat("g", 64),
		validSign + "/../evil",
	}
	for _, sign := range invalidSigns {
		if _, err = GenNodeFullPath(sign); err == nil {
			t.Fatalf("sign %q should be rejected", sign)
		}
	}
}

func TestGenNodePathValidateSign(t *testing.T) {
	opt := &NodeOption{Project: "bscp", BizID: 1, Sign: validSign}
	if _, err := GenNodePath(opt); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := GenBlockNodePath(opt); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	opt.Sign = strings.Repeat("z", 64)
	if _, err := GenNodePath(opt); err == nil {
		t.Fatal("GenNodePath should reject non-hex sign")
	}
	if _, err := GenBlockNodePath(opt); err == nil {
		t.Fatal("GenBlockNodePath should reject non-hex sign")
	}

	if _, err := GenS3NodeFullPath(1, strings.Repeat("z", 64)); err == nil {
		t.Fatal("GenS3NodeFullPath should reject non-hex sign")
	}
}
