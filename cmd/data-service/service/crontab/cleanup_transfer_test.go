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

package crontab

import (
	"errors"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// fakeDirect 只记录 Delete 调用
type fakeDirect struct {
	repository.DirectAccessor

	deleted []repository.DirectObject
	failAt  int
}

func (f *fakeDirect) Delete(kt *kit.Kit, obj repository.DirectObject) error {
	f.deleted = append(f.deleted, obj)
	if f.failAt > 0 && len(f.deleted) == f.failAt {
		return errors.New("repo down")
	}
	return nil
}

func TestCleanupTransferDirs(t *testing.T) {
	now := time.Date(2026, 3, 2, 0, 30, 0, 0, time.Local)
	direct := &fakeDirect{}
	cleanupTransferDirs(kit.New(), direct, now)

	if len(direct.deleted) != transferCleanupWindowDays {
		t.Fatalf("expected %d dirs, got %d", transferCleanupWindowDays, len(direct.deleted))
	}
	// 跨月：今天 0302、昨天 0301 保留，从 0228 开始删除
	first, last := direct.deleted[0], direct.deleted[len(direct.deleted)-1]
	if first != (repository.DirectObject{Repo: repository.TransferRepoName, Path: "/20260228"}) {
		t.Fatalf("unexpected first dir: %v", first)
	}
	if last.Path != "/20260130" {
		t.Fatalf("unexpected last dir: %v", last)
	}
	for _, obj := range direct.deleted {
		if obj.Path == "/20260302" || obj.Path == "/20260301" {
			t.Fatalf("today and yesterday must be kept, deleted %s", obj.Path)
		}
	}
}

func TestCleanupTransferDirs_StopOnError(t *testing.T) {
	direct := &fakeDirect{failAt: 3}
	cleanupTransferDirs(kit.New(), direct, time.Now())
	if len(direct.deleted) != 3 {
		t.Fatalf("expected to stop after first error, deleted %d dirs", len(direct.deleted))
	}
}
