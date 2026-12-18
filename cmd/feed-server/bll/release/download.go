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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbfs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/feed-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// DownloadCommit 在凭证授权通过后核对发布记录。下载请求没有实例标签，必须保留原灰度版本的摘要。
func (rs *ReleasedService) DownloadCommit(kt *kit.Kit, bizID, projectID, envID uint32, file *pbfs.FileMeta) (*types.CommitSpecCache, error) {
	appID := file.GetConfigItemAttachment().GetAppId()
	groups, err := rs.cache.ReleasedGroup.Get(kt, bizID, projectID, envID, appID)
	if err != nil {
		return nil, err
	}
	return findDownloadCommit(bizID, file, groups, func(id uint32) ([]*types.ReleaseCICache, error) {
		return rs.cache.ReleasedCI.Get(kt, bizID, id)
	})
}

func findDownloadCommit(bizID uint32, file *pbfs.FileMeta, groups []*types.ReleasedGroupCache,
	load func(uint32) ([]*types.ReleaseCICache, error)) (*types.CommitSpecCache, error) {
	seen := make(map[uint32]bool, len(groups))
	for _, group := range groups {
		if group == nil || group.ReleaseID == 0 || seen[group.ReleaseID] {
			continue
		}
		seen[group.ReleaseID] = true
		records, err := load(group.ReleaseID)
		if err != nil {
			return nil, err
		}
		for _, ci := range records {
			if matchesDownload(bizID, file, ci) {
				return ci.CommitSpec, nil
			}
		}
	}
	return nil, status.Error(codes.PermissionDenied, "file does not match a published configuration item")
}

func matchesDownload(bizID uint32, file *pbfs.FileMeta, ci *types.ReleaseCICache) bool {
	if ci == nil || ci.Attachment == nil || ci.ConfigItemSpec == nil || ci.CommitSpec == nil {
		return false
	}
	target := file.GetConfigItemAttachment()
	if bizID == 0 || ci.Attachment.BizID != bizID || target.GetAppId() == 0 || ci.Attachment.AppID != target.GetAppId() {
		return false
	}
	if target.GetBizId() != 0 && target.GetBizId() != bizID {
		return false
	}
	// 兼容未携带记录 ID 的旧客户端，显式提供的 ID 必须同时命中同一条记录。
	if file.GetId() != 0 && file.GetId() != ci.ID || file.GetCommitId() != 0 && file.GetCommitId() != ci.CommitID {
		return false
	}
	spec := file.GetConfigItemSpec()
	sign := file.GetCommitSpec().GetContent().GetSignature()
	return sign != "" && ci.CommitSpec.Signature == sign && ci.ConfigItemSpec.Name == spec.GetName() &&
		tools.ConvertBackslashes(ci.ConfigItemSpec.Path) == tools.ConvertBackslashes(spec.GetPath())
}
