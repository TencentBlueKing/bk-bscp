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

	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	_ "github.com/TencentBlueKing/bk-bscp/internal/i18n/translations"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

type fakeLatestRevisionDao struct {
	dao.TemplateRevision
	revision *table.TemplateRevision
	err      error

	gotBizID, gotTemplateID uint32
}

func (f *fakeLatestRevisionDao) GetLatestTemplateRevision(_ *kit.Kit, bizID, templateID uint32) (
	*table.TemplateRevision, error) {
	f.gotBizID, f.gotTemplateID = bizID, templateID
	return f.revision, f.err
}

type fakeLatestRevisionSet struct {
	dao.Set
	tr *fakeLatestRevisionDao
}

func (f *fakeLatestRevisionSet) TemplateRevision() dao.TemplateRevision {
	return f.tr
}

func TestLatestConfigTemplateRevision(t *testing.T) {
	configTemplate := func(ccProcessIDs ...uint32) *table.ConfigTemplate {
		return &table.ConfigTemplate{
			ID:   7,
			Spec: &table.ConfigTemplateSpec{Name: "gamesvr.conf"},
			Attachment: &table.ConfigTemplateAttachment{
				BizID:        100,
				TemplateID:   21,
				CcProcessIDs: ccProcessIDs,
			},
		}
	}

	t.Run("返回最新版本并带上模板名和绑定状态", func(t *testing.T) {
		tr := &fakeLatestRevisionDao{revision: &table.TemplateRevision{
			ID:         35,
			Spec:       &table.TemplateRevisionSpec{RevisionName: "v3"},
			Attachment: &table.TemplateRevisionAttachment{BizID: 100, TemplateID: 21},
		}}
		s := &Service{dao: &fakeLatestRevisionSet{tr: tr}}

		resp, err := s.latestConfigTemplateRevision(kit.New(), 100, configTemplate(9))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if tr.gotBizID != 100 || tr.gotTemplateID != 21 {
			t.Fatalf("queried biz %d template %d, want biz 100 template 21", tr.gotBizID, tr.gotTemplateID)
		}
		if resp.GetCount() != 1 || len(resp.GetDetails()) != 1 {
			t.Fatalf("count = %d, details = %d, want 1 and 1", resp.GetCount(), len(resp.GetDetails()))
		}
		d := resp.GetDetails()[0]
		if d.GetId() != 35 || d.GetSpec().GetRevisionName() != "v3" {
			t.Fatalf("got revision %d %q, want 35 \"v3\"", d.GetId(), d.GetSpec().GetRevisionName())
		}
		if d.GetSpec().GetTemplateName() != "gamesvr.conf" {
			t.Fatalf("template name = %q, want gamesvr.conf", d.GetSpec().GetTemplateName())
		}
		if !d.GetIsProcBound() {
			t.Fatal("isProcBound = false, want true")
		}
	})

	t.Run("模板还没有版本时返回空列表", func(t *testing.T) {
		tr := &fakeLatestRevisionDao{err: gorm.ErrRecordNotFound}
		s := &Service{dao: &fakeLatestRevisionSet{tr: tr}}

		resp, err := s.latestConfigTemplateRevision(kit.New(), 100, configTemplate())
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if resp.GetCount() != 0 || resp.GetDetails() == nil || len(resp.GetDetails()) != 0 {
			t.Fatalf("count = %d, details = %v, want 0 and empty", resp.GetCount(), resp.GetDetails())
		}
	})

	t.Run("查询失败时返回错误", func(t *testing.T) {
		tr := &fakeLatestRevisionDao{err: errors.New("db down")}
		s := &Service{dao: &fakeLatestRevisionSet{tr: tr}}

		if _, err := s.latestConfigTemplateRevision(kit.New(), 100,
			configTemplate()); err == nil {
			t.Fatal("err = nil, want error")
		}
	})
}
