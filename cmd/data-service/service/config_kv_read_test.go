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
	"errors"
	"testing"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// stubPcvConfig 只服务于 pcv_biz 读取测试。
type stubPcvConfig struct {
	value string
	err   error
}

func (s stubPcvConfig) GetConfig(*kit.Kit, string) (*table.Config, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &table.Config{Key: ConfigKeyPcvBiz, Value: s.value}, nil
}

func (stubPcvConfig) UpsertConfig(*kit.Kit, []*table.Config) error { return nil }
func (stubPcvConfig) ListConfigByKeys(*kit.Kit, []string) ([]*table.Config, error) {
	return nil, nil
}
func (stubPcvConfig) ListConfigByKeyPrefix(*kit.Kit, string) ([]*table.Config, error) {
	return nil, nil
}
func (stubPcvConfig) DeleteConfigByKey(*kit.Kit, string) error { return nil }

func boolPtr(v bool) *bool { return &v }

func TestIsProcessConfigViewEnabledPrefersDBOverCache(t *testing.T) {
	svc := &Service{
		processConfigOn: boolPtr(true),
		pcvBizReader:    stubPcvConfig{value: "2,3"},
		configKVCache: &ConfigKVCache{data: map[string]string{
			ConfigKeyPcvBiz: "1",
		}},
	}

	if !svc.IsProcessConfigViewEnabled(2) {
		t.Fatal("biz in database whitelist should be enabled")
	}
	if svc.IsProcessConfigViewEnabled(1) {
		t.Fatal("biz present only in the local cache should not be enabled")
	}
	got := svc.ListProcessConfigEnabledBizIDs()
	if len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("enabled biz ids = %v, want [2 3]", got)
	}
}

func TestIsProcessConfigViewEnabledCacheFallbackOnDBError(t *testing.T) {
	svc := &Service{
		processConfigOn: boolPtr(true),
		pcvBizReader:    stubPcvConfig{err: errors.New("db down")},
		configKVCache: &ConfigKVCache{data: map[string]string{
			ConfigKeyPcvBiz: "8",
		}},
	}
	if !svc.IsProcessConfigViewEnabled(8) {
		t.Fatal("database error should fall back to cache")
	}
}

func TestIsProcessConfigViewEnabledNotFoundIgnoresCache(t *testing.T) {
	svc := &Service{
		processConfigOn: boolPtr(true),
		pcvBizReader:    stubPcvConfig{err: dao.ErrRecordNotFound},
		configKVCache: &ConfigKVCache{data: map[string]string{
			ConfigKeyPcvBiz: "8",
		}},
	}
	if svc.IsProcessConfigViewEnabled(8) {
		t.Fatal("missing database row should not use a stale cache entry")
	}
}

func TestIsProcessConfigViewEnabledRespectsFeatureSwitch(t *testing.T) {
	svc := &Service{
		processConfigOn: boolPtr(false),
		pcvBizReader:    stubPcvConfig{value: "2"},
	}
	if svc.IsProcessConfigViewEnabled(2) {
		t.Fatal("disabled deployment should not enable any biz")
	}
	if got := svc.ListProcessConfigEnabledBizIDs(); got != nil {
		t.Fatalf("enabled biz ids = %v, want nil", got)
	}
}
