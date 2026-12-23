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
	"context"
	"testing"

	"google.golang.org/grpc/metadata"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	daltypes "github.com/TencentBlueKing/bk-bscp/pkg/dal/types"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

type fakeBoundAtbDao struct {
	dao.AppTemplateBinding
	bindings []*table.AppTemplateBinding
	err      error
}

func (f *fakeBoundAtbDao) List(_ *kit.Kit, _, _ uint32, _ *types.BasePage) ([]*table.AppTemplateBinding,
	int64, error) {
	return f.bindings, int64(len(f.bindings)), f.err
}

type fakeBoundTmplSpaceDao struct {
	dao.TemplateSpace
	spaces []*table.TemplateSpace
}

func (f *fakeBoundTmplSpaceDao) ListByIDs(_ *kit.Kit, _, _ uint32, _ []uint32) ([]*table.TemplateSpace, error) {
	return f.spaces, nil
}

type fakeBoundTmplSetDao struct {
	dao.TemplateSet
	sets []*table.TemplateSet
}

func (f *fakeBoundTmplSetDao) ListByIDs(_ *kit.Kit, _ uint32, _ []uint32) ([]*table.TemplateSet, error) {
	return f.sets, nil
}

type fakeBoundTmplDao struct {
	dao.Template
	tmpls []*table.Template
}

func (f *fakeBoundTmplDao) ListByIDs(_ *kit.Kit, _ uint32, _ []uint32) ([]*table.Template, error) {
	return f.tmpls, nil
}

type fakeBoundTmplRevisionDao struct {
	dao.TemplateRevision
	revisions []*table.TemplateRevision
}

func (f *fakeBoundTmplRevisionDao) ListByIDs(_ *kit.Kit, _ uint32, _ []uint32) ([]*table.TemplateRevision, error) {
	return f.revisions, nil
}

type fakeBoundConfigItemDao struct {
	dao.ConfigItem
}

func (f *fakeBoundConfigItemDao) ListAllByAppID(_ *kit.Kit, _, _ uint32) ([]*table.ConfigItem, error) {
	return nil, nil
}

type fakeBoundReleasedCIDao struct {
	dao.ReleasedCI
}

func (f *fakeBoundReleasedCIDao) GetReleasedLately(_ *kit.Kit, _, _ uint32) ([]*table.ReleasedConfigItem, error) {
	return nil, nil
}

type fakeBoundCommitDao struct {
	dao.Commit
}

func (f *fakeBoundCommitDao) ListAppLatestCommits(_ *kit.Kit, _, _ uint32) ([]*table.Commit, error) {
	return nil, nil
}

type fakeBoundTmplSet struct {
	dao.Set
	atb    *fakeBoundAtbDao
	space  *fakeBoundTmplSpaceDao
	set    *fakeBoundTmplSetDao
	tmpl   *fakeBoundTmplDao
	revis  *fakeBoundTmplRevisionDao
	ci     *fakeBoundConfigItemDao
	relCI  *fakeBoundReleasedCIDao
	commit *fakeBoundCommitDao
}

func (f *fakeBoundTmplSet) AppTemplateBinding() dao.AppTemplateBinding { return f.atb }
func (f *fakeBoundTmplSet) TemplateSpace() dao.TemplateSpace           { return f.space }
func (f *fakeBoundTmplSet) TemplateSet() dao.TemplateSet               { return f.set }
func (f *fakeBoundTmplSet) Template() dao.Template                     { return f.tmpl }
func (f *fakeBoundTmplSet) TemplateRevision() dao.TemplateRevision     { return f.revis }
func (f *fakeBoundTmplSet) ConfigItem() dao.ConfigItem                 { return f.ci }
func (f *fakeBoundTmplSet) ReleasedCI() dao.ReleasedCI                 { return f.relCI }
func (f *fakeBoundTmplSet) Commit() dao.Commit                         { return f.commit }

func boundRevisionTestCtx() context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.MD{})
}

// TestListAppBoundTmplRevisionsDanglingBindings 绑定中残留已删除的版本、模板、模板集等脏 id 时，
// 不再因 map 缺行触发空指针崩溃，仅跳过缺失版本的绑定并保留有效数据。
func TestListAppBoundTmplRevisionsDanglingBindings(t *testing.T) {
	binding := &table.AppTemplateBinding{
		ID: 1,
		Spec: &table.AppTemplateBindingSpec{
			TemplateSpaceIDs:    daltypes.Uint32Slice{5, 6},
			TemplateSetIDs:      daltypes.Uint32Slice{7, 8},
			TemplateIDs:         daltypes.Uint32Slice{21, 22, 23},
			TemplateRevisionIDs: daltypes.Uint32Slice{10, 11, 7915},
			Bindings: table.TemplateBindings{
				{
					TemplateSetID: 7,
					TemplateRevisions: []*table.TemplateRevisionBinding{
						{TemplateID: 21, TemplateRevisionID: 7915},
						{TemplateID: 22, TemplateRevisionID: 10},
						{TemplateID: 23, TemplateRevisionID: 11},
					},
				},
				{
					TemplateSetID: 8,
					TemplateRevisions: []*table.TemplateRevisionBinding{
						{TemplateID: 21, TemplateRevisionID: 7916},
					},
				},
			},
		},
	}

	s := &Service{dao: &fakeBoundTmplSet{
		atb: &fakeBoundAtbDao{bindings: []*table.AppTemplateBinding{binding}},
		space: &fakeBoundTmplSpaceDao{spaces: []*table.TemplateSpace{{
			ID:   5,
			Spec: &table.TemplateSpaceSpec{Name: "space-a"},
		}}},
		set: &fakeBoundTmplSetDao{sets: []*table.TemplateSet{{
			ID:   7,
			Spec: &table.TemplateSetSpec{Name: "set-a"},
		}}},
		tmpl: &fakeBoundTmplDao{tmpls: []*table.Template{{
			ID:   23,
			Spec: &table.TemplateSpec{Name: "b.conf", Path: "/etc"},
		}}},
		revis: &fakeBoundTmplRevisionDao{revisions: []*table.TemplateRevision{
			{
				ID: 10,
				Spec: &table.TemplateRevisionSpec{
					RevisionName: "v1",
					Permission:   &table.FilePermission{User: "root"},
					ContentSpec:  &table.ContentSpec{Md5: "md5-v1"},
				},
				Attachment: &table.TemplateRevisionAttachment{TemplateSpaceID: 5, TemplateID: 22},
				Revision:   &table.CreatedRevision{Creator: "admin"},
			},
			{
				ID: 11,
				Spec: &table.TemplateRevisionSpec{
					RevisionName: "v2",
					Permission:   &table.FilePermission{User: "root"},
					ContentSpec:  &table.ContentSpec{Md5: "md5-v2"},
				},
				Attachment: &table.TemplateRevisionAttachment{TemplateSpaceID: 5, TemplateID: 23},
				Revision:   &table.CreatedRevision{Creator: "admin"},
			},
		}},
		ci:     &fakeBoundConfigItemDao{},
		relCI:  &fakeBoundReleasedCIDao{},
		commit: &fakeBoundCommitDao{},
	}}

	resp, err := s.ListAppBoundTmplRevisions(boundRevisionTestCtx(), &pbds.ListAppBoundTmplRevisionsReq{
		BizId:     3,
		ProjectId: 2,
		AppId:     45,
		All:       true,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(resp.Details) != 2 {
		t.Fatalf("details len = %d, want 2", len(resp.Details))
	}

	first := resp.Details[0]
	if first.TemplateRevisionId != 10 || first.TemplateSetName != "set-a" {
		t.Fatalf("first detail = %+v, want revision 10 in set-a", first)
	}
	if first.Name != "" {
		t.Fatalf("template name = %q, want empty for deleted template", first.Name)
	}

	second := resp.Details[1]
	if second.TemplateRevisionId != 11 || second.TemplateSpaceName != "space-a" ||
		second.Name != "b.conf" || second.Path != "/etc" {
		t.Fatalf("second detail = %+v, want revision 11 with space-a /etc/b.conf", second)
	}
}
