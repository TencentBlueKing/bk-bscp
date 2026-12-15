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
	"time"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/shutdown"
	"github.com/TencentBlueKing/bk-bscp/internal/serviced"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
)

const (
	cleanupTransferInterval = time.Hour
	// transferKeepDays 保留今天和昨天的目录，跨零点仍在使用的中转文件不会被删除
	transferKeepDays = 2
	// transferCleanupWindowDays 每次往前检查的天数，覆盖服务停机期间未清理的目录
	transferCleanupWindowDays = 30
)

// NewCleanupTransfer init cleanup transfer files task
func NewCleanupTransfer(set dao.Set, sd serviced.Service, direct repository.DirectAccessor) *CleanupTransfer {
	return &CleanupTransfer{
		set:    set,
		state:  sd,
		direct: direct,
	}
}

// CleanupTransfer 清理中转仓库中过期的导入导出文件
type CleanupTransfer struct {
	set    dao.Set
	state  serviced.Service
	direct repository.DirectAccessor
}

// Run start cleanup task
func (c *CleanupTransfer) Run() {
	logs.Infof("start cleanup transfer task")
	notifier := shutdown.AddNotifier()

	go func() {
		ticker := time.NewTicker(cleanupTransferInterval)
		defer ticker.Stop()
		for {
			select {
			case <-notifier.Signal:
				logs.Infof("stop cleanup transfer success")
				notifier.Done()
				return
			case <-ticker.C:
				if !c.state.IsMaster() {
					logs.Infof("current service instance is slave, skip cleanup transfer")
					continue
				}
				c.cleanupByTenant(kit.New(), time.Now())
			}
		}
	}()
}

// cleanupByTenant 中转仓库按租户隔离在不同项目下，需要逐个租户清理
func (c *CleanupTransfer) cleanupByTenant(kt *kit.Kit, now time.Time) {
	if !cc.DataService().FeatureFlags.EnableMultiTenantMode {
		cleanupTransferDirs(kt, c.direct, now)
		return
	}

	apps, err := c.set.App().GetDistinctTenantIDs(kt)
	if err != nil {
		logs.Errorf("get distinct tenant IDs failed, err: %v", err)
		return
	}
	for _, app := range apps {
		if app.Spec.TenantID == "" {
			continue
		}
		tenantKit := *kt
		tenantKit.TenantID = app.Spec.TenantID
		tenantKit.Ctx = tenantKit.InternalRpcCtx()
		cleanupTransferDirs(&tenantKit, c.direct, now)
	}
}

// cleanupTransferDirs 删除过期的日期目录，目录不存在时 Delete 不报错。
// 遇到错误即停止，避免存储异常时每个目录都报错，下个周期会重试
func cleanupTransferDirs(kt *kit.Kit, direct repository.DirectAccessor, now time.Time) {
	for i := transferKeepDays; i < transferKeepDays+transferCleanupWindowDays; i++ {
		dir := repository.TransferDateDir(now.AddDate(0, 0, -i))
		if err := direct.Delete(kt, dir); err != nil {
			logs.Errorf("delete transfer dir %s failed, tenant: %s, err: %v, rid: %s", dir.Path, kt.TenantID,
				err, kt.Rid)
			return
		}
	}
}
