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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

func signKey(bizID, scopeID uint32, sign string) string {
	return fmt.Sprintf("%d/%d/%s", bizID, scopeID, sign)
}

type contentSignFixture struct {
	contents              map[string]bool
	releasedCI            map[string]bool
	releasedTpl           map[string]bool
	releasedTplOrigin     map[string]bool
	spaceBiz              map[uint32]uint32
	revisions             map[string]bool
	seenSigns             []string
	releasedTplCalls      int
	releasedTplSpaceCalls int
	revisionCalls         int
}

func newContentSignFixture() *contentSignFixture {
	return &contentSignFixture{
		contents:          map[string]bool{},
		releasedCI:        map[string]bool{},
		releasedTpl:       map[string]bool{},
		releasedTplOrigin: map[string]bool{},
		spaceBiz:          map[uint32]uint32{},
		revisions:         map[string]bool{},
	}
}

type fakeSignContentDao struct {
	dao.Content
	f *contentSignFixture
}

func (d *fakeSignContentDao) CheckSignExists(_ *kit.Kit, bizID, appID uint32, sign string) (bool, error) {
	d.f.seenSigns = append(d.f.seenSigns, sign)
	return d.f.contents[signKey(bizID, appID, sign)], nil
}

type fakeSignReleasedCIDao struct {
	dao.ReleasedCI
	f *contentSignFixture
}

func (d *fakeSignReleasedCIDao) CheckSignExists(_ *kit.Kit, bizID, appID uint32, sign string) (bool, error) {
	d.f.seenSigns = append(d.f.seenSigns, sign)
	return d.f.releasedCI[signKey(bizID, appID, sign)], nil
}

type fakeSignReleasedAppTemplateDao struct {
	dao.ReleasedAppTemplate
	f *contentSignFixture
}

func (d *fakeSignReleasedAppTemplateDao) CheckSignExists(_ *kit.Kit, bizID, appID uint32, sign string) (bool, error) {
	d.f.releasedTplCalls++
	d.f.seenSigns = append(d.f.seenSigns, sign)
	return d.f.releasedTpl[signKey(bizID, appID, sign)], nil
}

func (d *fakeSignReleasedAppTemplateDao) CheckOriginSignExistsByTemplateSpace(
	_ *kit.Kit, bizID, templateSpaceID uint32, sign string) (bool, error) {
	d.f.releasedTplSpaceCalls++
	d.f.seenSigns = append(d.f.seenSigns, sign)
	return d.f.releasedTplOrigin[signKey(bizID, templateSpaceID, sign)], nil
}

type fakeSignTemplateSpaceDao struct {
	dao.TemplateSpace
	f *contentSignFixture
}

func (d *fakeSignTemplateSpaceDao) CheckBizExists(_ *kit.Kit, bizID, spaceID uint32) (bool, error) {
	return d.f.spaceBiz[spaceID] == bizID, nil
}

type fakeSignTemplateRevisionDao struct {
	dao.TemplateRevision
	f *contentSignFixture
}

func (d *fakeSignTemplateRevisionDao) CheckSignExists(_ *kit.Kit, bizID, spaceID uint32, sign string) (bool, error) {
	d.f.revisionCalls++
	d.f.seenSigns = append(d.f.seenSigns, sign)
	return d.f.revisions[signKey(bizID, spaceID, sign)], nil
}

type fakeContentSignSet struct {
	dao.Set
	f *contentSignFixture
}

func (s *fakeContentSignSet) Content() dao.Content {
	return &fakeSignContentDao{f: s.f}
}

func (s *fakeContentSignSet) ReleasedCI() dao.ReleasedCI {
	return &fakeSignReleasedCIDao{f: s.f}
}

func (s *fakeContentSignSet) ReleasedAppTemplate() dao.ReleasedAppTemplate {
	return &fakeSignReleasedAppTemplateDao{f: s.f}
}

func (s *fakeContentSignSet) TemplateSpace() dao.TemplateSpace {
	return &fakeSignTemplateSpaceDao{f: s.f}
}

func (s *fakeContentSignSet) TemplateRevision() dao.TemplateRevision {
	return &fakeSignTemplateRevisionDao{f: s.f}
}

func checkContentSign(t *testing.T, f *contentSignFixture, req *pbds.CheckContentSignReq) bool {
	t.Helper()
	svc := &Service{dao: &fakeContentSignSet{f: f}}
	resp, err := svc.CheckContentSign(context.Background(), req)
	require.NoError(t, err)
	return resp.GetExists()
}

func TestCheckContentSignAppScope(t *testing.T) {
	contentSign := strings.Repeat("a", 64)
	renderedSign := strings.Repeat("b", 64)
	originSign := strings.Repeat("c", 64)
	tplRenderedSign := strings.Repeat("d", 64)

	t.Run("contents.signature belongs to app", func(t *testing.T) {
		f := newContentSignFixture()
		f.contents[signKey(2, 3, contentSign)] = true

		require.True(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, AppId: 3, Sign: strings.ToUpper(contentSign),
		}))
		require.Equal(t, []string{contentSign}, f.seenSigns)
	})

	t.Run("released config item accepts both rendered and origin signatures", func(t *testing.T) {
		f := newContentSignFixture()
		f.releasedCI[signKey(2, 3, renderedSign)] = true
		f.releasedCI[signKey(2, 3, originSign)] = true

		for _, sign := range []string{renderedSign, originSign} {
			require.True(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
				BizId: 2, AppId: 3, Sign: sign,
			}))
		}
		require.Contains(t, f.seenSigns, renderedSign)
		require.Contains(t, f.seenSigns, originSign)
		require.Zero(t, f.releasedTplCalls)
	})

	t.Run("released template rendered signature belongs to app", func(t *testing.T) {
		f := newContentSignFixture()
		f.releasedTpl[signKey(2, 3, tplRenderedSign)] = true

		require.True(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, AppId: 3, Sign: tplRenderedSign,
		}))
		require.Equal(t, 1, f.releasedTplCalls)
		require.Zero(t, f.revisionCalls)
	})

	for _, tc := range []struct {
		name  string
		setup func(*contentSignFixture, string)
	}{
		{
			name: "signed contents of another app rejected",
			setup: func(f *contentSignFixture, sign string) {
				f.contents[signKey(2, 4, sign)] = true
			},
		},
		{
			name: "released config items of another biz rejected",
			setup: func(f *contentSignFixture, sign string) {
				f.releasedCI[signKey(8, 3, sign)] = true
			},
		},
		{
			name: "released templates of another app rejected",
			setup: func(f *contentSignFixture, sign string) {
				f.releasedTpl[signKey(2, 4, tplRenderedSign)] = true
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newContentSignFixture()
			sign := renderedSign
			if tc.name == "released templates of another app rejected" {
				sign = tplRenderedSign
			}
			tc.setup(f, sign)
			require.False(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
				BizId: 2, AppId: 3, Sign: sign,
			}))
		})
	}
}

func TestCheckContentSignTemplateSpaceScope(t *testing.T) {
	originalSign := strings.Repeat("e", 64)
	tplRenderedSign := strings.Repeat("f", 64)

	t.Run("template revision original signature belongs to space", func(t *testing.T) {
		f := newContentSignFixture()
		f.spaceBiz[7] = 2
		f.revisions[signKey(2, 7, originalSign)] = true

		require.True(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, TemplateSpaceId: 7, Sign: originalSign,
		}))
		require.Equal(t, 1, f.revisionCalls)
	})

	t.Run("rendered signature of another app cannot download via template space", func(t *testing.T) {
		f := newContentSignFixture()
		f.spaceBiz[7] = 2
		f.releasedTpl[signKey(2, 3, tplRenderedSign)] = true

		require.False(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, TemplateSpaceId: 7, Sign: tplRenderedSign,
		}))
		require.Zero(t, f.releasedTplCalls, "template space path must not query app-scoped released templates")
		require.Equal(t, 1, f.releasedTplSpaceCalls)
		require.Equal(t, 1, f.revisionCalls)
	})

	t.Run("historical released origin signature remains downloadable after template revision deleted", func(t *testing.T) {
		f := newContentSignFixture()
		f.spaceBiz[7] = 2
		f.releasedTplOrigin[signKey(2, 7, originalSign)] = true

		require.True(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, TemplateSpaceId: 7, Sign: originalSign,
		}))
		require.Equal(t, 1, f.revisionCalls)
		require.Equal(t, 1, f.releasedTplSpaceCalls)
		require.Zero(t, f.releasedTplCalls)
	})

	t.Run("historical released origin signature of another space rejected", func(t *testing.T) {
		f := newContentSignFixture()
		f.spaceBiz[7] = 2
		f.releasedTplOrigin[signKey(2, 8, originalSign)] = true

		require.False(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, TemplateSpaceId: 7, Sign: originalSign,
		}))
		require.Equal(t, 1, f.releasedTplSpaceCalls)
	})

	t.Run("space of another biz rejected before revision lookup", func(t *testing.T) {
		f := newContentSignFixture()
		f.spaceBiz[7] = 8
		f.revisions[signKey(8, 7, originalSign)] = true
		f.releasedTplOrigin[signKey(8, 7, originalSign)] = true

		require.False(t, checkContentSign(t, f, &pbds.CheckContentSignReq{
			BizId: 2, TemplateSpaceId: 7, Sign: originalSign,
		}))
		require.Zero(t, f.revisionCalls)
		require.Zero(t, f.releasedTplSpaceCalls)
	})
}
