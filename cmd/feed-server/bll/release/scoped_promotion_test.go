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

package release

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/cmd/feed-server/bll/types"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/runtime/selector"
	ptypes "github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// TestScopedPromotion 验证每个实例只结束自己命中的普通分组发布之前的灰度。
func TestScopedPromotion(t *testing.T) {
	in := func(key string, values ...any) selector.Element {
		return selector.Element{Key: key, Op: &selector.InOperator, Value: values}
	}
	eq := func(key, value string) selector.Element {
		return selector.Element{Key: key, Op: &selector.EqualOperator, Value: value}
	}
	group := func(id, release uint32, published int64, rules ...selector.Element) *ptypes.ReleasedGroupCache {
		return &ptypes.ReleasedGroupCache{
			GroupID: id, ReleaseID: release, UpdatedAt: time.Unix(published, 0),
			Mode: table.GroupModeCustom, Selector: &selector.Selector{LabelsAnd: rules},
		}
	}

	// 固定测试 UID 对版本 352、362 分别落在 5.04%、15.54%，对 361 落在 74.53%。
	const uid = "test-4"
	a := in("abType", "game-a")
	ab := in("abType", "game-a", "game-b")
	game := in("app", "game")
	both := in("app", "game", "role-stub")
	p20 := eq(table.GrayPercentKey, "20")
	p50 := eq(table.GrayPercentKey, "50")
	old := group(1, 352, 1, p20, both, ab)
	promote := group(2, 360, 2, a)
	next := group(3, 362, 3, p20, game, a)
	expand := group(4, 362, 4, p50, game, a)
	finish := group(5, 362, 5, eq("abType", "game-a"))
	debug := &ptypes.ReleasedGroupCache{GroupID: 6, ReleaseID: 370, UpdatedAt: time.Unix(6, 0),
		Mode: table.GroupModeDebug, UID: uid}
	def := &ptypes.ReleasedGroupCache{ReleaseID: 350, UpdatedAt: time.Unix(7, 0), Mode: table.GroupModeDefault}

	for _, tc := range []struct {
		name, app, abType string
		groups            []*ptypes.ReleasedGroupCache
		want              *ptypes.ReleasedGroupCache
	}{
		{"old gray alone", "role-stub", "game-a", []*ptypes.ReleasedGroupCache{old}, old},
		{"promotion covers stub", "role-stub", "game-a", []*ptypes.ReleasedGroupCache{old, promote}, promote},
		{"other scope keeps gray", "role-stub", "game-b", []*ptypes.ReleasedGroupCache{old, promote}, old},
		{"next round hits", "game", "game-a", []*ptypes.ReleasedGroupCache{next, old, promote}, next},
		{"next round misses label", "role-stub", "game-a", []*ptypes.ReleasedGroupCache{old, next, promote}, promote},
		{"next round misses bucket", "game", "game-a", []*ptypes.ReleasedGroupCache{
			old, promote, group(7, 361, 3, p20, game, a),
		}, promote},
		{"earlier higher percentage expired", "game", "game-a", []*ptypes.ReleasedGroupCache{
			group(8, 352, 1, p50, game, a), next, promote,
		}, next},
		{"largest percentage within round", "game", "game-a", []*ptypes.ReleasedGroupCache{
			promote, expand, group(9, 352, 5, p20, game, a),
		}, expand},
		{"equal percentage prefers latest", "game", "game-a", []*ptypes.ReleasedGroupCache{
			group(11, 352, 2, p20, game, a), next,
		}, next},
		{"same timestamp keeps gray priority", "game", "game-a", []*ptypes.ReleasedGroupCache{
			group(12, 360, 3, a), next,
		}, next},
		{"next promotion", "game", "game-a", []*ptypes.ReleasedGroupCache{expand, old, finish, next, promote}, finish},
		{"newer ordinary wins on rollback", "game", "game-a", []*ptypes.ReleasedGroupCache{
			group(10, 370, 1, a), promote,
		}, promote},
		{"debug does not end gray", "game", "game-a", []*ptypes.ReleasedGroupCache{next, debug, promote}, next},
		{"newer debug wins over ordinary", "game", "game-a", []*ptypes.ReleasedGroupCache{old, debug, promote}, debug},
		{"default does not end gray", "game", "game-b", []*ptypes.ReleasedGroupCache{def, old}, old},
		{"default fallback", "game", "other", []*ptypes.ReleasedGroupCache{old, promote, def}, def},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := &types.AppInstanceMeta{Uid: uid, Labels: map[string]string{"app": tc.app, "abType": tc.abType}}
			before := slices.Clone(tc.groups)
			got, err := (&ReleasedService{}).matchReleasedGroupWithLabels(nil, tc.groups, meta)
			require.NoError(t, err)
			require.Equal(t, tc.want.GroupID, got.GroupID)
			require.Equal(t, tc.want.ReleaseID, got.ReleaseID)
			require.True(t, slices.Equal(before, tc.groups), "matching must not reorder the shared cache")
		})
	}
}
