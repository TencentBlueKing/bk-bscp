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

// Package crontab example Synchronize the online status of the client
package crontab

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/TencentBlueKing/bk-bscp/cmd/data-service/service"
	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm"
	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm/api"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/shutdown"
	"github.com/TencentBlueKing/bk-bscp/internal/serviced"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

const (
	defaultSyncTicketStatusInterval = 30 * time.Second
)

// NewSyncTicketStatus init sync ticket status
func NewSyncTicketStatus(set dao.Set, sd serviced.Service, srv *service.Service) SyncTicketStatus {
	return SyncTicketStatus{
		set:   set,
		state: sd,
		srv:   srv,
		itsm:  itsm.NewITSMService(),
	}
}

// SyncTicketStatus xxx
type SyncTicketStatus struct {
	set   dao.Set
	state serviced.Service
	mutex sync.Mutex
	srv   *service.Service
	itsm  itsm.Service
}

// Run the sync ticket status
func (c *SyncTicketStatus) Run() {
	logs.Infof("start synchronization task for the itsm tickets")
	notifier := shutdown.AddNotifier()
	go func() {
		ticker := time.NewTicker(defaultSyncTicketStatusInterval)
		defer ticker.Stop()
		for {
			kt := kit.New()
			ctx, cancel := context.WithCancel(kt.Ctx)
			kt.Ctx = ctx

			select {
			case <-notifier.Signal:
				logs.Infof("stop sync tickets status success")
				cancel()
				notifier.Done()
				return
			case <-ticker.C:
				if !c.state.IsMaster() {
					logs.Infof("current service instance is slave, skip sync tickets status")
					continue
				}
				logs.Infof("starts to synchronize the tickets status")
				c.syncTicketStatus(kt)
			}
		}
	}()
}

// sync the ticket status
// nolint: funlen
func (c *SyncTicketStatus) syncTicketStatus(kt *kit.Kit) {
	c.mutex.Lock()
	defer func() {
		c.mutex.Unlock()
	}()

	// 获取CREATED、待上线，待审批状态的strategy记录
	strategys, err := c.set.Strategy().ListStrategyByItsm(kt)
	if err != nil {
		logs.Errorf("list strategy by itsm failed: %s", err.Error())
		return
	}
	for _, strategy := range strategys {
		err := c.processTicket(kt, strategy)
		if err != nil {
			logs.Errorf("process ticket failed: %s", err.Error())
			continue
		}
	}
}

func (c *SyncTicketStatus) processTicket(kit *kit.Kit, strategy *table.Strategy) error {
	logs.Infof("process ticket %s", strategy.Spec.ItsmTicketSn)
	// 获取单据状态，只处理已结束的单据
	kit.TenantID = strategy.Attachment.TenantID
	kit.User = strategy.Revision.Creator
	kit.Ctx = kit.InternalRpcCtx()

	ticksetStatus, err := c.itsm.GetTicketStatus(kit.Ctx, api.GetTicketStatusReq{
		TicketID: strategy.Spec.ItsmTicketSn,
	})
	if err != nil {
		logs.Errorf("get itsm ticket status failed: %s", err.Error())
		return nil
	}

	if ticksetStatus.CurrentStatus == constant.TicketRunningStatus {
		if !cc.DataService().ITSM.EnableV4 {
			// V2 版本 running 也要去查审批结果，因为v2版本的回调是在流程中加上的，所以需要查一下审批结果
			return c.handleApprove(kit, strategy)
		}
		logs.Warnf("ticket %s is running, ignore", strategy.Spec.ItsmTicketSn)
		return nil
	}
	// 查看单据审批状态，最终是拒绝还是同步

	return c.handleApprove(kit, strategy)
}

// handleApprove 统一处理审批逻辑。
// 工单状态（通过/驳回/撤销/结束）与审批结论都由内部同步入口回查 ITSM 后决定，
// 这里只负责定位发布单，避免两处判断逻辑不一致。
func (c *SyncTicketStatus) handleApprove(kit *kit.Kit, strategy *table.Strategy) error {
	app, err := c.set.App().GetByID(kit, strategy.Attachment.AppID)
	if err != nil {
		logs.Errorf("get app failed: %s", err.Error())
		return err
	}

	if app == nil {
		return errors.New("app not found")
	}

	approveReq := &pbds.ApproveReq{
		BizId:         strategy.Attachment.BizID,
		AppId:         strategy.Attachment.AppID,
		ReleaseId:     strategy.Spec.ReleaseID,
		PublishStatus: string(table.PendingPublish),
		StrategyId:    strategy.ID,
		ProjectId:     app.ProjID,
		EnvId:         app.EnvID,
	}

	// 定时同步属于系统内部调用，走独立入口，审批结论由该入口重新回查 ITSM 确认
	if _, err = c.srv.ApproveByItsm(kit.Ctx, approveReq); err != nil {
		logs.Errorf("approve failed, err=%v, rid=%s", err, kit.Rid)
		return err
	}
	return nil
}
