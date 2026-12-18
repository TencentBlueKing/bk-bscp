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

package release

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	pbcommit "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/commit"
	pbci "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/config-item"
	pbcontent "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/content"
	pbfs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/feed-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

func TestFindDownloadCommit(t *testing.T) {
	groups := []*types.ReleasedGroupCache{{ReleaseID: 1}, {ReleaseID: 1}, {ReleaseID: 2}}
	file := &pbfs.FileMeta{Id: 102, CommitId: 202,
		ConfigItemAttachment: &pbci.ConfigItemAttachment{AppId: 3, BizId: 4},
		ConfigItemSpec:       &pbci.ConfigItemSpec{Path: "/etc", Name: "app.yaml"},
		CommitSpec:           &pbcommit.CommitSpec{Content: &pbcontent.ContentSpec{Signature: "BBB", ByteSize: 1}}}
	calls := 0
	load := func(id uint32) ([]*types.ReleaseCICache, error) {
		calls++
		return []*types.ReleaseCICache{{ID: 100 + id, CommitID: 200 + id, ReleaseID: id,
			Attachment:     &table.ConfigItemAttachment{AppID: 3, BizID: 4},
			ConfigItemSpec: &types.ConfigItemSpecCache{Path: "/etc", Name: "app.yaml"},
			CommitSpec:     &types.CommitSpecCache{Signature: map[uint32]string{1: "AAA", 2: "BBB"}[id], ByteSize: 4096}}}, nil
	}
	check := func(want codes.Code) {
		t.Helper()
		commit, err := findDownloadCommit(4, file, groups, load)
		require.Equal(t, want, status.Code(err))
		if err == nil {
			require.Equal(t, "BBB", commit.Signature)
			require.EqualValues(t, 4096, commit.ByteSize)
		}
	}
	check(codes.OK)
	require.Equal(t, 2, calls)
	file.CommitSpec.Content.Signature = "AAA"
	check(codes.PermissionDenied)
	file.CommitSpec.Content.Signature = "BBB"
	file.CommitId = 201
	check(codes.PermissionDenied)
	file.CommitId = 0
	file.Id = 101
	check(codes.PermissionDenied)
	file.Id = 0
	check(codes.OK)
	file.ConfigItemSpec.Name = "other"
	check(codes.PermissionDenied)
	file.ConfigItemSpec.Name = "app.yaml"
	file.ConfigItemAttachment.AppId = 9
	check(codes.PermissionDenied)
	file.ConfigItemAttachment.AppId = 3
	groups = groups[:1]
	check(codes.PermissionDenied)
	failure := errors.New("cache unavailable")
	_, err := findDownloadCommit(4, file, groups, func(uint32) ([]*types.ReleaseCICache, error) { return nil, failure })
	require.ErrorIs(t, err, failure)
}
