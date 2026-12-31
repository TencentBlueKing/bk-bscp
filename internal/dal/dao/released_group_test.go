/*
 * Tencent is pleased to support the open source community by making Blueking Container Service available.
 * Copyright (C) 2026 THL A29 Limited, a Tencent company. All rights reserved.
 * Licensed under the MIT License (the "License"); you may not use this file except
 * in compliance with the License. You may obtain a copy of the License at
 * http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software distributed under
 * the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dao

import (
	"testing"

	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

// TestGroupEditPreservesPublishTime 未发布的选择器变更不能改变当前线上分组的先后顺序。
func TestGroupEditPreservesPublishTime(t *testing.T) {
	tx, _ := newDryRunQueryTx(t)
	kt := kit.New()
	var sql string
	err := tx.ReleasedGroup.WithContext(kt.Ctx).UnderlyingDB().Callback().Update().
		After("gorm:update").Register("test:capture_group_edit", func(db *gorm.DB) {
		sql = db.Statement.SQL.String()
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := (&releasedGroupDao{}).UpdateEditedStatusWithTx(kt, tx, true, 1, 2); err != nil {
		t.Fatal(err)
	}
	requireSQLContains(t, sql, "edited", "group_id", "biz_id")
	requireSQLNotContains(t, sql, "updated_at")
}
