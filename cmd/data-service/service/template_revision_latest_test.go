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
	"testing"

	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
)

func newLatestTestRevision(id, templateID uint32, revisionName string, isDraft bool) *table.TemplateRevision {
	return &table.TemplateRevision{
		ID: id,
		Spec: &table.TemplateRevisionSpec{
			RevisionName: revisionName,
			IsDraft:      isDraft,
		},
		Attachment: &table.TemplateRevisionAttachment{BizID: 100, TemplateID: templateID},
	}
}

func TestGetLatestTmplRevisions(t *testing.T) {
	t.Run("草稿版本不参与最新版本判定", func(t *testing.T) {
		revisions := []*table.TemplateRevision{
			newLatestTestRevision(1, 10, "v1", false),
			// 草稿的 ID 最大，旧实现会把它当成最新版本
			newLatestTestRevision(3, 10, "draft", true),
			newLatestTestRevision(2, 11, "v2", false),
		}

		got := getLatestTmplRevisions(revisions)
		if got[10] == nil || got[10].ID != 1 {
			t.Fatalf("template 10 latest revision = %+v, want id 1", got[10])
		}
		if got[11] == nil || got[11].ID != 2 {
			t.Fatalf("template 11 latest revision = %+v, want id 2", got[11])
		}
	})

	t.Run("只有草稿的模板没有最新版本", func(t *testing.T) {
		revisions := []*table.TemplateRevision{
			newLatestTestRevision(5, 12, "draft", true),
		}

		got := getLatestTmplRevisions(revisions)
		if _, ok := got[12]; ok {
			t.Fatalf("template 12 latest revision = %+v, want none", got[12])
		}
	})

	t.Run("正式版本按最大 ID 选最新", func(t *testing.T) {
		revisions := []*table.TemplateRevision{
			newLatestTestRevision(6, 13, "v1", false),
			newLatestTestRevision(9, 13, "v2", false),
			newLatestTestRevision(7, 13, "v1.5", false),
		}

		got := getLatestTmplRevisions(revisions)
		if got[13] == nil || got[13].ID != 9 {
			t.Fatalf("template 13 latest revision = %+v, want id 9", got[13])
		}
	})
}
