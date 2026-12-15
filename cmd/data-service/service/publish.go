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
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/structpb"
	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm"
	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm/api"
	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/enumor"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/uuid"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/cache-service"
	pbgroup "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/group"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/runtime/selector"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// Publish exec publish strategy.
// nolint: funlen
func (s *Service) Publish(ctx context.Context, req *pbds.PublishReq) (*pbds.PublishResp, error) {
	// 只给流水线插件做兼容，该接口暂时还不能去除
	grpcKit := kit.FromGrpcContext(ctx)

	app, err := s.dao.App().Get(grpcKit, req.BizId, req.ProjectId, req.EnvId, req.AppId)
	if err != nil {
		return nil, err
	}
	// 要么不审批立即上线，要么审批后自动上线
	publishType := table.Immediately
	if app.Spec.IsApprove {
		publishType = table.Automatically
	}
	return s.SubmitPublishApprove(ctx, &pbds.SubmitPublishApproveReq{
		BizId:           req.BizId,
		AppId:           req.AppId,
		ReleaseId:       req.ReleaseId,
		Memo:            req.Memo,
		All:             req.All,
		GrayPublishMode: req.GrayPublishMode,
		Default:         req.Default,
		Groups:          req.Groups,
		Labels:          req.Labels,
		GroupName:       req.GroupName,
		PublishType:     string(publishType),
		PublishTime:     "",
		IsCompare:       false,
		ProjectId:       req.ProjectId,
		EnvId:           req.EnvId,
	})
}

// SubmitPublishApprove submit publish strategy.
// nolint funlen
func (s *Service) SubmitPublishApprove(ctx context.Context, req *pbds.SubmitPublishApproveReq) (*pbds.PublishResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	app, err := s.dao.App().Get(grpcKit, req.BizId, req.ProjectId, req.EnvId, req.AppId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errf.Errorf(
				errf.RecordNotFound,
				"%s",
				i18n.T(grpcKit, "app does not exist"),
			)
		}

		return nil, errf.Errorf(
			errf.DBOpFailed,
			"%s: %v",
			i18n.T(grpcKit, "app query failed"),
			err,
		)
	}

	release, err := s.dao.Release().Get(grpcKit, req.BizId, req.AppId, req.ReleaseId)
	if err != nil {
		return nil, err
	}
	if release.Spec.Deprecated {
		return nil, fmt.Errorf("%s", i18n.T(grpcKit, "release %s is deprecated, can not be submited", release.Spec.Name))
	}

	// 获取最近的上线版本
	strategy, err := s.dao.Strategy().GetLast(grpcKit, req.BizId, req.AppId, 0, 0)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		strategy = &table.Strategy{
			Spec: &table.StrategySpec{},
		}
	}

	// 有在上线的版本则提示不能上线
	if strategy.Spec.PublishStatus == table.PendingApproval || strategy.Spec.PublishStatus == table.PendingPublish {
		return nil, errors.New(i18n.T(grpcKit, "there is a release in publishing currently"))
	}

	tx := s.dao.GenQuery().Begin()
	committed := false
	defer func() {
		if !committed {
			if rErr := tx.Rollback(); rErr != nil {
				logs.Errorf("transaction rollback failed, err: %v, rid: %s", rErr, grpcKit.Rid)
			}
		}
	}()

	// group name
	var groupIDs []uint32
	var groupName []string
	// group 解析处理, 通过label创建
	groupIDs, groupName, err = s.parseGroup(grpcKit, req, tx)
	if err != nil {
		logs.Errorf("parse group failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	// parse publish option
	opt := s.parsePublishOption(req, app)
	opt.Groups = groupIDs
	opt.Revision = &table.CreatedRevision{
		Creator: grpcKit.User,
	}

	pshID, err := s.dao.Publish().SubmitWithTx(grpcKit, tx, opt)
	if err != nil {
		logs.Errorf("publish strategy failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	if req.All {
		groupName = []string{"ALL"}
	}

	resInstance := fmt.Sprintf(constant.ConfigReleaseName+constant.ResSeparator+constant.ConfigReleaseScope,
		release.Spec.Name, strings.Join(groupName, constant.NameSeparator))

	// audit this to create strategy details
	ad := s.dao.AuditDao().Decorator(grpcKit, opt.BizID, &table.AuditField{
		ResourceInstance: resInstance,
		Status:           enumor.AuditStatus(opt.PublishStatus),
		AppId:            app.AppID(),
		StrategyId:       pshID,
		IsCompare:        req.IsCompare,
		Detail:           req.Memo,
	}).PreparePublish(strategy)
	if err = ad.Do(tx.Query); err != nil {
		return nil, err
	}

	// 定时上线
	err = s.setPublishTime(grpcKit, pshID, req)
	if err != nil {
		return nil, err
	}

	// itsm流程创建ticket
	if app.Spec.IsApprove {
		scope := strings.Join(groupName, constant.NameSeparator)
		ticketData, errCreate := s.submitCreateApproveTicket(
			grpcKit, app, release.Spec.Name, scope, req.Memo, ad.GetAuditID(), release.ID)
		if errCreate != nil {
			logs.Errorf("submit create approve ticket, err: %v, rid: %s", errCreate, grpcKit.Rid)
			return nil, errCreate
		}

		err = s.dao.Strategy().UpdateByID(grpcKit, tx, pshID, map[string]interface{}{
			"itsm_ticket_type":     constant.ItsmTicketTypeCreate,
			"itsm_ticket_url":      ticketData.TicketURL,
			"itsm_ticket_sn":       ticketData.SN,
			"itsm_ticket_status":   constant.ItsmTicketStatusCreated,
			"itsm_ticket_state_id": ticketData.StateID,
			"itsm_callback_token":  ticketData.CallbackToken,
		})

		if err != nil {
			logs.Errorf("update strategy by id err: %v, rid: %s", err, grpcKit.Rid)
			return nil, err
		}
	}

	// 不是空值表示被客户端拉取过
	var havePull bool
	if app.Spec.LastConsumedTime != nil {
		havePull = true
	}

	haveCredentials, err := s.checkAppHaveCredentials(grpcKit, req.BizId, req.ProjectId, req.EnvId, req.AppId)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		logs.Errorf("commit transaction failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}
	committed = true

	resp := &pbds.PublishResp{
		PublishedStrategyHistoryId: pshID,
		HaveCredentials:            haveCredentials,
		HavePull:                   havePull,
	}
	return resp, nil
}

// approveMode 审批状态迁移的来源。
// 历史实现用请求头 X-Bscp-Operate-Way 区分人工操作与 ITSM 回调：该头由调用方控制且缺省为空，
// 空值会被当作系统内部调用，从而跳过审批人、会签与 ITSM 回写校验。现在改由显式 mode 区分，
// 请求头只保留为审计标签，任何鉴权与状态迁移都不得依赖它。
type approveMode int

const (
	// approveModeHuman 人工入口（页面/API），必须有登录用户且是当前审批人
	approveModeHuman approveMode = iota
	// approveModeItsm 系统内部同步（ITSM 回调、定时任务），状态迁移只认 ITSM 回查结论
	approveModeItsm
)

// Approve publish approve.
// nolint: funlen
func (s *Service) Approve(ctx context.Context, req *pbds.ApproveReq) (*pbds.ApproveResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 公共入口只允许人工审批，系统内部同步固定走 ApproveByItsm，不再用空 OperateWay 判定内部调用
	if grpcKit.User == "" {
		return nil, errors.New(i18n.T(grpcKit, "user is required to approve"))
	}

	return s.approve(grpcKit, req, approveModeHuman)
}

// ApproveByItsm ITSM 回调与定时同步的专用入口：调用方只能给出定位信息，
// 审批结论一律回查 ITSM 权威结果，避免用请求体或请求头伪造审批结果。
func (s *Service) ApproveByItsm(ctx context.Context, req *pbds.ApproveReq) (*pbds.ApproveResp, error) {
	return s.approve(kit.FromGrpcContext(ctx), req, approveModeItsm)
}

// approve 审批状态迁移的统一实现。
// nolint:funlen,gocyclo
func (s *Service) approve(grpcKit *kit.Kit, req *pbds.ApproveReq, mode approveMode) (
	*pbds.ApproveResp, error) {

	logs.Infof("start approve, user: %s, mode: %d, req: %v", grpcKit.User, mode, req)

	release, err := s.dao.Release().Get(grpcKit, req.BizId, req.AppId, req.ReleaseId)
	if err != nil {
		return nil, err
	}
	if release.Spec.Deprecated {
		return nil, errors.New(i18n.T(grpcKit, "release %s is deprecated, can not be revoke", release.Spec.Name))
	}

	strategy, err := s.dao.Strategy().GetLast(grpcKit, req.BizId, req.AppId, req.ReleaseId, req.StrategyId)
	if err != nil {
		return nil, err
	}

	app, err := s.dao.App().GetByID(grpcKit, req.AppId)
	if err != nil {
		return nil, err
	}

	// 系统内部同步幂等：已处于终态或已收敛到目标状态时直接返回。
	// 该判断只对系统入口生效，人工入口必须走完整的审批人与 ITSM 校验。
	if mode == approveModeItsm && (strategy.Spec.PublishStatus == table.PublishStatus(req.PublishStatus) ||
		strategy.Spec.PublishStatus == table.PendingPublish ||
		strategy.Spec.PublishStatus == table.AlreadyPublish) {
		return &pbds.ApproveResp{}, nil
	}

	var message string
	// 获取itsm ticket状态，不审批的不查
	// message 不为空的情况：itsm操作后数据不正常的message皆不为空，但数据库需要更新
	if app.Spec.IsApprove {
		var skip bool
		req, message, skip, err = s.resolveItsmDecision(grpcKit, app, strategy, req, mode)
		if err != nil {
			return nil, err
		}
		if skip {
			return &pbds.ApproveResp{Message: message}, nil
		}

		logs.Infof("check ticket status, mode: %d, kit user: %s, approved by: %v, message: %s",
			mode, grpcKit.User, req.ApprovedBy, message)
	}

	// 默认要回滚，除非已经提交
	tx := s.dao.GenQuery().Begin()
	committed := false
	defer func() {
		if !committed {
			if rErr := tx.Rollback(); rErr != nil {
				logs.Errorf("transaction rollback failed, err: %v, rid: %s", rErr, grpcKit.Rid)
			}
		}
	}()

	var updateContent map[string]interface{}
	itsmUpdata := api.ApprovalTicketReq{}
	switch req.PublishStatus {
	case string(table.RevokedPublish):
		updateContent, err = s.revokeApprove(grpcKit, req, strategy)
		if err != nil {
			return nil, err
		}
		itsmUpdata = api.ApprovalTicketReq{
			TicketID:      strategy.Spec.ItsmTicketSn,
			Operator:      strategy.Revision.Creator,
			ActionMessage: fmt.Sprintf("BSCP 代理用户 %s 撤回: %s", grpcKit.User, req.Reason),
			ActionType:    "WITHDRAW",
		}
	case string(table.RejectedApproval):
		updateContent, err = s.rejectApprove(grpcKit, req, strategy, mode)
		if err != nil {
			return nil, err
		}
		itsmUpdata = api.ApprovalTicketReq{
			TicketID: strategy.Spec.ItsmTicketSn,
			StateId:  strategy.Spec.ItsmTicketStateID,
			Approver: grpcKit.User,
			Action:   "false",
			Desc:     req.Reason,
		}
	case string(table.PendingPublish):
		updateContent, err = s.passApprove(grpcKit, tx, req, strategy, mode)
		if err != nil {
			return nil, err
		}
		itsmUpdata = api.ApprovalTicketReq{
			TicketID: strategy.Spec.ItsmTicketSn,
			StateId:  strategy.Spec.ItsmTicketStateID,
			Approver: grpcKit.User,
			Action:   "true",
		}
	case string(table.AlreadyPublish):
		updateContent, err = s.publishApprove(grpcKit, tx, req, strategy)
		if err != nil {
			return nil, err
		}
	default:
		return nil, errors.New(i18n.T(grpcKit, "invalid publish_status: %s", req.PublishStatus))
	}

	updateContent["reviser"] = grpcKit.User
	updateContent["final_approval_time"] = time.Now().UTC()
	err = s.dao.Strategy().UpdateByID(grpcKit, tx, strategy.ID, updateContent)
	if err != nil {
		return nil, err
	}

	// update audit details
	err = s.dao.AuditDao().UpdateByStrategyID(grpcKit, tx, strategy.ID, map[string]interface{}{
		"status": updateContent["publish_status"],
	})
	if err != nil {
		return nil, err
	}
	// 仅人工操作才需要反向同步 ITSM：用户在 BSCP 页面审批/撤销后，将结果推给 ITSM。
	// 系统内部同步（ITSM 回调、定时任务）已经由 ITSM 侧发起，无需反向同步。
	// message 非空说明 ITSM 状态已变更（如已结束/已撤销），也无需再同步。
	if app.Spec.IsApprove && mode == approveModeHuman && message == "" &&
		strategy.Spec.ItsmTicketStatus == constant.ItsmTicketStatusCreated {
		// [v4] 补充 taskID、Operator、systemID，用于调用 ITSM 审批/撤销接口。
		// ItsmTicketStateID 在 V4 中存储的是 JSON 格式的 map[审批人]taskID，
		// 页面操作时 grpcKit.User 就是当前登录用户（审批人），可直接查找。
		if cc.DataService().ITSM.EnableV4 {
			if req.PublishStatus != string(table.RevokedPublish) {
				taskIdUser := map[string]string{}
				err = json.Unmarshal([]byte(strategy.Spec.ItsmTicketStateID), &taskIdUser)
				if err != nil {
					logs.Errorf("unmarshal itsm ticket state id failed, err: %v, rid: %s", err, grpcKit.Rid)
					return nil, err
				}
				if taskIdUser[grpcKit.User] == "" {
					logs.Errorf("no permission to approve this ticket, user: %s", grpcKit.User)
					return nil, errors.New(i18n.T(grpcKit, "no permission to approve this ticket"))
				}
				itsmUpdata.TaskID = taskIdUser[grpcKit.User]
			}
			itsmUpdata.Operator = grpcKit.User
			itsmUpdata.SystemID = cc.DataService().ITSM.SystemId
		}

		// 撤销状态下，直接撤销
		if req.PublishStatus == string(table.RevokedPublish) {
			_, err = s.itsm.RevokedTicket(grpcKit.Ctx, itsmUpdata)
			if err != nil {
				return nil, err
			}
		}

		if req.PublishStatus == string(table.RejectedApproval) || req.PublishStatus == string(table.PendingPublish) {
			err = s.itsm.ApprovalTicket(grpcKit.Ctx, itsmUpdata)
			if err != nil {
				return nil, err
			}
		}
	}

	// 不是空值表示被客户端拉取过
	var havePull bool
	if app.Spec.LastConsumedTime != nil {
		havePull = true
	}

	haveCredentials, err := s.checkAppHaveCredentials(grpcKit, req.BizId, req.ProjectId, req.EnvId, req.AppId)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		logs.Errorf("commit transaction failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}
	committed = true
	return &pbds.ApproveResp{
		HaveCredentials: haveCredentials,
		HavePull:        havePull,
		Message:         message,
	}, nil
}

// GenerateReleaseAndPublish generate release and publish.
// nolint: funlen
func (s *Service) GenerateReleaseAndPublish(ctx context.Context, req *pbds.GenerateReleaseAndPublishReq) (
	*pbds.PublishResp, error) {

	grpcKit := kit.FromGrpcContext(ctx)

	app, err := s.dao.App().GetByID(grpcKit, req.AppId)
	if err != nil {
		logs.Errorf("get app failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	if _, e := s.dao.Release().GetByName(grpcKit, req.BizId, req.AppId, req.ReleaseName); e == nil {
		return nil, errors.New(i18n.T(grpcKit, "release name %s already exists", req.ReleaseName))
	}

	// 获取最近的上线版本
	strategy, err := s.dao.Strategy().GetLast(grpcKit, req.BizId, req.AppId, 0, 0)
	if err != nil {
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			strategy = &table.Strategy{
				Spec: &table.StrategySpec{},
			}
		}
	}

	// 有在上线的版本则提示不能上线
	if strategy.Spec.PublishStatus == table.PendingApproval || strategy.Spec.PublishStatus == table.PendingPublish {
		return nil, errors.New(i18n.T(grpcKit, "there is a release in publishing currently"))
	}

	// 默认要回滚，除非已经提交
	tx := s.dao.GenQuery().Begin()
	committed := false
	defer func() {
		if !committed {
			if rErr := tx.Rollback(); rErr != nil {
				logs.Errorf("transaction rollback failed, err: %v, rid: %s", rErr, grpcKit.Rid)
			}
		}
	}()

	groupIDs, groupName, err := s.genReleaseAndPublishGroupID(grpcKit, tx, req)
	if err != nil {
		return nil, err
	}

	// create release.
	release := &table.Release{
		Spec: &table.ReleaseSpec{
			Name: req.ReleaseName,
			Memo: req.ReleaseMemo,
		},
		Attachment: &table.ReleaseAttachment{
			BizID: req.BizId,
			AppID: req.AppId,
		},
		Revision: &table.CreatedRevision{
			Creator: grpcKit.User,
		},
	}
	releaseID, err := s.dao.Release().CreateWithTx(grpcKit, tx, release)
	if err != nil {
		logs.Errorf("create release failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}
	// create released hook.
	if err = s.createReleasedHook(grpcKit, tx, req.BizId, req.AppId, releaseID); err != nil {
		logs.Errorf("create released hook failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	switch app.Spec.ConfigType {
	case table.File:

		// Note: need to change batch operator to query config item and it's commit.
		// query app's all config items.
		cfgItems, e := s.getAppConfigItems(grpcKit, req.ProjectId, req.EnvId, req.AppId)
		if e != nil {
			logs.Errorf("query app config item list failed, err: %v, rid: %s", e, grpcKit.Rid)
			return nil, e
		}

		// get app template revisions which are template config items
		tmplRevisions, e := s.getAppTmplRevisions(grpcKit, req.AppId)
		if e != nil {
			logs.Errorf("get app template revisions failed, err: %v, rid: %s", e, grpcKit.Rid)
			return nil, e
		}

		// if no config item, return directly.
		if len(cfgItems) == 0 && len(tmplRevisions) == 0 {
			return nil, errors.New("app config items is empty")
		}

		// do template and non-template config item related operations for create release.
		if err = s.doConfigItemOperations(grpcKit, req.Variables, tx, req.ProjectId, release.ID, tmplRevisions, cfgItems); err != nil {
			logs.Errorf("do template action for create release failed, err: %v, rid: %s", err, grpcKit.Rid)
			return nil, err
		}
	case table.KV:
		if err = s.doKvOperations(grpcKit, tx, req.AppId, req.BizId, release.ID); err != nil {
			logs.Errorf("do kv action for create release failed, err: %v, rid: %s", err, grpcKit.Rid)
			return nil, err
		}
	}

	// publish with transaction.
	kt := kit.FromGrpcContext(ctx)

	opt := &types.PublishOption{
		BizID:     req.BizId,
		AppID:     req.AppId,
		ReleaseID: releaseID,
		All:       req.All,
		Memo:      req.ReleaseMemo,
		Groups:    groupIDs,
		Revision: &table.CreatedRevision{
			Creator: kt.User,
		},
		PublishType:   table.Immediately,
		PublishStatus: table.AlreadyPublish,
		PubState:      string(table.Publishing),
		ApproveType:   string(app.Spec.ApproveType),
		ProjectID:     req.ProjectId,
		EnvID:         req.EnvId,
	}

	// if approval required, current approver required, pub_state unpublished
	if app.Spec.IsApprove {
		opt.PublishType = table.Automatically
		opt.PublishStatus = table.PendingApproval
		opt.Approver = app.Spec.Approver
		opt.ApproverProgress = app.Spec.Approver
		opt.PubState = string(table.Unpublished)
	}

	pshID, err := s.dao.Publish().SubmitWithTx(grpcKit, tx, opt)
	if err != nil {
		logs.Errorf("submit with tx failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	if req.All {
		groupName = []string{"ALL"}
	}

	resInstance := fmt.Sprintf(constant.ConfigReleaseName+constant.ResSeparator+constant.ConfigReleaseScope,
		release.Spec.Name, strings.Join(groupName, constant.NameSeparator))

	// audit this to create strategy details
	ad := s.dao.AuditDao().Decorator(grpcKit, opt.BizID, &table.AuditField{
		ResourceInstance: resInstance,
		Status:           enumor.AuditStatus(opt.PublishStatus),
		StrategyId:       pshID,
	}).PreparePublish(strategy)
	if err = ad.Do(tx.Query); err != nil {
		return nil, err
	}

	// itsm流程创建ticket
	if app.Spec.IsApprove {
		scope := strings.Join(groupName, constant.NameSeparator)
		ticketData, errCreate := s.submitCreateApproveTicket(
			grpcKit, app, release.Spec.Name, scope, req.ReleaseMemo, ad.GetAuditID(), release.ID)
		if errCreate != nil {
			logs.Errorf("submit create approve ticket, err: %v, rid: %s", errCreate, grpcKit.Rid)
			return nil, errCreate
		}

		err = s.dao.Strategy().UpdateByID(grpcKit, tx, pshID, map[string]interface{}{
			"itsm_ticket_type":     constant.ItsmTicketTypeCreate,
			"itsm_ticket_url":      ticketData.TicketURL,
			"itsm_ticket_sn":       ticketData.SN,
			"itsm_ticket_status":   constant.ItsmTicketStatusCreated,
			"itsm_ticket_state_id": ticketData.StateID,
			"itsm_callback_token":  ticketData.CallbackToken,
		})

		if err != nil {
			logs.Errorf("update strategy by id err: %v, rid: %s", err, grpcKit.Rid)
			return nil, err
		}
	}
	// commit transaction.
	if err = tx.Commit(); err != nil {
		logs.Errorf("commit transaction failed, err: %v, rid: %s", err, kt.Rid)
		return nil, err
	}
	committed = true
	return &pbds.PublishResp{PublishedStrategyHistoryId: pshID}, nil
}

// revokeApprove revoke publish approve.
func (s *Service) revokeApprove(
	kit *kit.Kit, req *pbds.ApproveReq, strategy *table.Strategy) (map[string]interface{}, error) {

	// 只有待上线以及待审批的类型才允许撤回
	if strategy.Spec.PublishStatus != table.PendingPublish && strategy.Spec.PublishStatus != table.PendingApproval {
		return nil, errors.New(i18n.T(kit, "revoked not allowed, current publish status is: %s",
			strategy.Spec.PublishStatus))
	}

	return map[string]interface{}{
		"publish_status":     table.RevokedPublish,
		"reject_reason":      req.Reason,
		"approver_progress":  strategy.Revision.Creator,
		"itsm_ticket_status": constant.ItsmTicketStatusRevoked,
	}, nil
}

// matchProgressUser 判断用户是否在当前审批人队列中，返回匹配到的审批人。
func matchProgressUser(progress, user string) string {
	if user == "" {
		return ""
	}
	for _, v := range strings.Split(progress, ",") {
		if v == user {
			return v
		}
	}
	return ""
}

// rejectApprove reject publish approve.
func (s *Service) rejectApprove(
	kit *kit.Kit, req *pbds.ApproveReq, strategy *table.Strategy, mode approveMode) (
	map[string]interface{}, error) {

	if strategy.Spec.PublishStatus != table.PendingApproval {
		return nil, errors.New(i18n.T(kit, "rejected not allowed, current publish status is: %s",
			strategy.Spec.PublishStatus))
	}

	if req.Reason == "" {
		return nil, errors.New(i18n.T(kit, "reason can not empty"))
	}

	// 需要审批但不是审批人的情况返回无权限审批。
	// 人工入口只认当前登录用户；系统同步的审批人来自 ITSM 结论，不接受人工传入。
	rejector := matchProgressUser(strategy.Spec.ApproverProgress, kit.User)
	if rejector == "" && mode == approveModeItsm {
		for _, user := range req.ApprovedBy {
			if rejector = matchProgressUser(strategy.Spec.ApproverProgress, user); rejector != "" {
				break
			}
		}
	}
	if rejector == "" {
		return nil, errors.New(i18n.T(kit, "no permission to approve"))
	}

	return map[string]interface{}{
		"publish_status":     table.RejectedApproval,
		"reject_reason":      req.Reason,
		"approver_progress":  rejector,
		"itsm_ticket_status": constant.ItsmTicketStatusRejected,
	}, nil
}

// passApprove pass publish approve.
func (s *Service) passApprove(
	kit *kit.Kit, tx *gen.QueryTx, req *pbds.ApproveReq, strategy *table.Strategy, mode approveMode) (
	map[string]interface{}, error) {

	if strategy.Spec.PublishStatus != table.PendingApproval {
		return nil, errors.New(i18n.T(kit, "pass not allowed, current publish status is: %s",
			strategy.Spec.PublishStatus))
	}

	// 人工入口必须是当前审批人；系统同步的审批人由 ITSM 结论给出
	if mode == approveModeHuman && matchProgressUser(strategy.Spec.ApproverProgress, kit.User) == "" {
		return nil, errors.New(i18n.T(kit, "no permission to approve"))
	}

	// 新的审批人列表：移除当前操作人与 ITSM 已经通过的审批人
	var newProgressUsers []string
	for _, v := range strings.Split(strategy.Spec.ApproverProgress, ",") {
		if v == "" {
			continue
		}
		if v == kit.User || slices.Contains(req.ApprovedBy, v) {
			continue
		}
		newProgressUsers = append(newProgressUsers, v)
	}

	result := make(map[string]interface{})
	publishStatus := table.PendingApproval
	// 或签通过或者是只有一个审批人的情况
	if strategy.Spec.ApproveType == string(table.OrSign) || strategy.Spec.Approver == kit.User {
		publishStatus = table.PendingPublish
		result["approver_progress"] = kit.User // 需要更新下给前端展示
		result["itsm_ticket_status"] = constant.ItsmTicketStatusPassed
	} else {
		// 会签通过：系统同步以 ITSM 终态结论为准，人工操作按剩余审批人推进
		if len(newProgressUsers) == 0 || mode == approveModeItsm {
			publishStatus = table.PendingPublish
			result["approver_progress"] = strategy.Spec.Approver
			result["itsm_ticket_status"] = constant.ItsmTicketStatusPassed
		} else {
			// 审批人列表更新
			result["approver_progress"] = strings.Join(newProgressUsers, constant.NameSeparator)
		}
	}

	// 自动上线则直接上线
	if publishStatus == table.PendingPublish && strategy.Spec.PublishType == table.Automatically {
		opt := types.PublishOption{
			BizID:     req.BizId,
			AppID:     req.AppId,
			ReleaseID: req.ReleaseId,
			All:       false,
			ProjectID: req.ProjectId,
			EnvID:     req.EnvId,
		}

		if len(strategy.Spec.Scope.Groups) == 0 {
			opt.All = true
		}

		err := s.dao.Publish().UpsertPublishWithTx(kit, tx, &opt, strategy)

		if err != nil {
			return nil, err
		}
		publishStatus = table.AlreadyPublish
	}

	result["publish_status"] = publishStatus
	return result, nil
}

// publishApprove publish approve.
func (s *Service) publishApprove(
	kit *kit.Kit, tx *gen.QueryTx, req *pbds.ApproveReq, strategy *table.Strategy) (map[string]interface{}, error) {

	if strategy.Spec.PublishStatus != table.PendingPublish {
		return nil, errors.New(i18n.T(kit, "publish not allowed, current publish status is: %s",
			strategy.Spec.PublishStatus))
	}

	opt := types.PublishOption{
		BizID:     req.BizId,
		AppID:     req.AppId,
		ReleaseID: req.ReleaseId,
		All:       false,
		ProjectID: req.ProjectId,
		EnvID:     req.EnvId,
	}

	if len(strategy.Spec.Scope.Groups) == 0 {
		opt.All = true
	}

	err := s.dao.Publish().UpsertPublishWithTx(kit, tx, &opt, strategy)

	if err != nil {
		return nil, err
	}
	publishStatus := table.AlreadyPublish

	return map[string]interface{}{
		"pub_state":      table.Publishing,
		"publish_status": publishStatus,
	}, nil
}

// parse publish option
func (s *Service) parsePublishOption(req *pbds.SubmitPublishApproveReq, app *table.App) *types.PublishOption {

	opt := &types.PublishOption{
		BizID:         req.BizId,
		AppID:         req.AppId,
		ReleaseID:     req.ReleaseId,
		All:           req.All,
		Default:       req.Default,
		Memo:          req.Memo,
		PublishType:   table.PublishType(req.PublishType),
		PublishTime:   req.PublishTime,
		PublishStatus: table.PendingPublish,
		PubState:      string(table.Publishing),
		ApproveType:   string(app.Spec.ApproveType),
		ProjectID:     req.ProjectId,
		EnvID:         req.EnvId,
	}

	// if approval required, current approver required, pub_state unpublished
	if app.Spec.IsApprove {
		opt.PublishStatus = table.PendingApproval
		opt.Approver = app.Spec.Approver
		opt.ApproverProgress = app.Spec.Approver
		opt.PubState = string(table.Unpublished)
	}

	// publish immediately
	if req.PublishType == string(table.Immediately) {
		opt.PublishStatus = table.AlreadyPublish
	}

	return opt
}

// checkAppHaveCredentials check if there is available credential for app.
// 1. credential scope can match app name.
// 2. credential is enabled.
func (s *Service) checkAppHaveCredentials(grpcKit *kit.Kit, bizID, projectID, envID, appID uint32) (bool, error) {
	app, err := s.dao.App().Get(grpcKit, bizID, projectID, envID, appID)
	if err != nil {
		return false, err
	}
	matchedCredentials := make([]uint32, 0)
	scopes, err := s.dao.CredentialScope().ListAll(grpcKit, bizID)
	if err != nil {
		return false, err
	}
	if len(scopes) == 0 {
		return false, nil
	}
	for _, scope := range scopes {
		match, e := scope.Spec.CredentialScope.MatchApp(app.Spec.Name)
		if e != nil {
			return false, e
		}
		if match {
			matchedCredentials = append(matchedCredentials, scope.Attachment.CredentialId)
		}
	}
	credentials, e := s.dao.Credential().BatchListByIDs(grpcKit, bizID, projectID, matchedCredentials)
	if e != nil {
		return false, e
	}
	for _, credential := range credentials {
		if credential.Spec.Enable {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) genReleaseAndPublishGroupID(grpcKit *kit.Kit, tx *gen.QueryTx,
	req *pbds.GenerateReleaseAndPublishReq) ([]uint32, []string, error) {

	groupIDs := make([]uint32, 0)
	groupNames := make([]string, 0)

	if !req.All {
		if req.GrayPublishMode == "" {
			// !NOTE: Compatible with previous pipelined plugins version
			req.GrayPublishMode = table.PublishByGroups.String()
		}
		publishMode := table.GrayPublishMode(req.GrayPublishMode)
		if e := publishMode.Validate(); e != nil {
			return groupIDs, groupNames, e
		}
		// validate and query group ids.
		if publishMode == table.PublishByGroups {
			for _, name := range req.Groups {
				group, e := s.dao.Group().GetByName(grpcKit, req.BizId, req.ProjectId, name)
				if e != nil {
					return groupIDs, groupNames, fmt.Errorf("group %s not exist", name)
				}
				groupIDs = append(groupIDs, group.ID)
				groupNames = append(groupNames, group.Spec.Name)
			}
		}
		if publishMode == table.PublishByLabels {
			groupID, e := s.getOrCreateGroupByLabels(grpcKit, tx, req.BizId, req.ProjectId, req.AppId, req.GroupName, req.Labels)
			if e != nil {
				logs.Errorf("create group by labels failed, err: %v, rid: %s", e, grpcKit.Rid)
				return groupIDs, groupNames, e
			}
			groupIDs = append(groupIDs, groupID)
			groupNames = append(groupNames, req.GroupName)
		}
	}

	return groupIDs, groupNames, nil
}

func (s *Service) getOrCreateGroupByLabels(grpcKit *kit.Kit, tx *gen.QueryTx, bizID, projectID, appID uint32, groupName string,
	labels []*structpb.Struct) (uint32, error) {
	elements := make([]selector.Element, 0)
	for _, label := range labels {
		element, err := pbgroup.UnmarshalElement(label)
		if err != nil {
			return 0, fmt.Errorf("unmarshal group label failed, err: %v", err)
		}
		elements = append(elements, *element)
	}
	sel := &selector.Selector{
		LabelsAnd: elements,
	}
	groups, err := s.dao.Group().ListAppValidGroups(grpcKit, bizID, projectID, appID)
	if err != nil {
		return 0, err
	}
	exists := make([]*table.Group, 0)
	for _, group := range groups {
		if group.Spec.Selector.Equal(sel) {
			exists = append(exists, group)
		}
	}
	// if same labels group exists, return it's id.
	if len(exists) > 0 {
		return exists[0].ID, nil
	}
	// else create new one.
	if groupName != "" {
		// if group name is not empty, use it as group name.
		_, err = s.dao.Group().GetByName(grpcKit, bizID, projectID, groupName)
		// if group name already exists, return error.
		if err == nil {
			return 0, fmt.Errorf("group %s already exists", groupName)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}
	} else {
		// generate group name by time.
		groupName = time.Now().Format("20060102150405.000")
		groupName = fmt.Sprintf("g_%s", strings.ReplaceAll(groupName, ".", ""))
	}
	group := table.Group{
		Spec: &table.GroupSpec{
			Name:     groupName,
			Public:   false,
			Mode:     table.GroupModeCustom,
			Selector: sel,
		},
		Attachment: &table.GroupAttachment{
			BizID:     bizID,
			ProjectID: projectID,
		},
		Revision: &table.Revision{
			Creator: grpcKit.User,
			Reviser: grpcKit.User,
		},
	}
	groupID, err := s.dao.Group().CreateWithTx(grpcKit, tx, &group)
	if err != nil {
		return 0, err
	}
	if err := s.dao.GroupAppBind().BatchCreateWithTx(grpcKit, tx, []*table.GroupAppBind{
		{
			GroupID: groupID,
			AppID:   appID,
			BizID:   bizID,
		},
	}); err != nil {
		return 0, err
	}
	return groupID, nil
}

func (s *Service) createReleasedHook(grpcKit *kit.Kit, tx *gen.QueryTx, bizID, appID, releaseID uint32) error {
	pre, err := s.dao.ReleasedHook().Get(grpcKit, bizID, appID, 0, table.PreHook)
	if err == nil {
		pre.ID = 0
		pre.ReleaseID = releaseID
		if _, e := s.dao.ReleasedHook().CreateWithTx(grpcKit, tx, pre); e != nil {
			logs.Errorf("create released pre-hook failed, err: %v, rid: %s", e, grpcKit.Rid)
			return e
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		logs.Errorf("query released pre-hook failed, err: %v, rid: %s", err, grpcKit.Rid)
		return err
	}
	post, err := s.dao.ReleasedHook().Get(grpcKit, bizID, appID, 0, table.PostHook)
	if err == nil {
		post.ID = 0
		post.ReleaseID = releaseID
		if _, e := s.dao.ReleasedHook().CreateWithTx(grpcKit, tx, post); e != nil {
			logs.Errorf("create released post-hook failed, err: %v, rid: %s", e, grpcKit.Rid)
			return e
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		logs.Errorf("query released post-hook failed, err: %v, rid: %s", err, grpcKit.Rid)
		return err
	}
	return nil
}

// submitCreateApproveTicket create new itsm create approve ticket
// nolint: funlen
func (s *Service) submitCreateApproveTicket(kt *kit.Kit, app *table.App, releaseName, scope, memo string,
	aduitId, releaseID uint32) (*api.CreateTicketData, error) {

	// 根据版本和审批类型获取 stateIDKey 和 approveType
	stateIDKey := itsm.BuildStateIDKey(kt.TenantID, app.Spec.ApproveType)

	// 获取 ITSM 配置
	itsmSign, err := s.dao.Config().GetConfig(kt, stateIDKey)
	if err != nil {
		return nil, err
	}

	// 获取业务名
	bizName, err := s.getBizName(kt, app.BizID)
	if err != nil {
		return nil, err
	}

	// 组装字段
	approveTypeCH := table.OrSignCH
	if app.Spec.ApproveType == table.CountSign {
		approveTypeCH = table.CountSignCH
	}
	fields := buildFields(bizName, app, releaseName, scope, aduitId, releaseID, approveTypeCH, memo)
	key := itsm.BuildWorkflowIDKey(kt.TenantID)
	workFlowKey, err := s.dao.Config().GetConfig(kt, key)
	if err != nil {
		return nil, err
	}
	callbackUrl := strings.TrimRight(cc.DataService().ITSM.BscpGateway, "/") +
		"/api/v1/inner/config/biz_id/%d/app_id/%d/release_id/%d/approval_callback"
	callbackUrl = fmt.Sprintf(callbackUrl, app.BizID, app.ID, releaseID)
	callbackToken := uuid.UUID()
	createTicketReq := api.CreateTicketReq{
		WorkFlowKey: workFlowKey.Value,
		Fields:      fields,
		Operator:    kt.User,
		Meta: map[string]any{
			"state_processors": map[string]any{itsmSign.Value: app.Spec.Approver},
		},
		// v4 需要ActivityKey 用于获取任务ID
		ActivityKey:   itsmSign.Value,
		CallbackUrl:   callbackUrl,
		CallbackToken: callbackToken,
	}

	useV2 := !cc.DataService().ITSM.EnableV4
	if useV2 {
		itsmService, err1 := s.dao.Config().GetConfig(kt, constant.CreateApproveItsmServiceID)
		if err1 != nil {
			return nil, err1
		}
		createTicketReq.ServiceID = itsmService.Value
	}
	// 创建工单
	resp, err := s.itsm.CreateTicket(kt.Ctx, createTicketReq)
	if err != nil {
		return nil, err
	}
	if useV2 {
		resp.StateID = itsmSign.Value
	}
	resp.CallbackToken = callbackToken
	return resp, nil
}

// 获取业务名
func (s *Service) getBizName(kt *kit.Kit, bizID uint32) (string, error) {
	bizList, err := s.cmdb.ListAllBusiness(kt.Ctx)
	if err != nil {
		return "", err
	}
	for _, biz := range bizList.Info {
		if biz.BizID == int64(bizID) {
			return biz.BizName, nil
		}
	}
	return "", fmt.Errorf("biz %d not found", bizID)
}

// 构建 fields
func buildFields(bizName string, app *table.App, releaseName, scope string, aduitId, releaseID uint32,
	approveType table.ApproveType, memo string) []map[string]any {
	return []map[string]any{
		{"key": "title", "value": "服务配置中心(BSCP)版本上线审批"},
		{"key": "BIZ", "value": fmt.Sprintf("%s(%d)", bizName, app.BizID)},
		{"key": "APP", "value": app.Spec.Name},
		{"key": "RELEASE_NAME", "value": releaseName},
		{"key": "SCOPE", "value": scope},
		{"key": "COMPARE", "value": fmt.Sprintf("%s/space/%d/records/all?limit=1&id=%d",
			cc.DataService().ITSM.BscpPageUrl, app.BizID, aduitId)},
		{"key": "BIZ_ID", "value": fmt.Sprintf("%d", app.BizID)}, // v4 校验字符串
		{"key": "APP_ID", "value": fmt.Sprintf("%d", app.ID)},
		{"key": "RELEASE_ID", "value": fmt.Sprintf("%d", releaseID)},
		{"key": "APPROVE_TYPE", "value": approveType},
		{"key": "MEMO", "value": memo},
		{"key": "approve", "value": strings.Split(app.Spec.Approver, ",")},
	}
}

// 定时上线
func (s *Service) setPublishTime(kt *kit.Kit, pshID uint32, req *pbds.SubmitPublishApproveReq) error {
	if req.PublishType == string(table.Scheduled) {
		publishTime, err := time.Parse(time.DateTime, req.PublishTime)
		if err != nil {
			logs.Errorf("parse time failed, err: %v, rid: %s", err, kt.Rid)
			return err
		}

		_, err = s.cs.SetPublishTime(kt.RpcCtx(), &pbcs.SetPublishTimeReq{
			BizId:       req.BizId,
			StrategyId:  pshID,
			PublishTime: publishTime.Unix(),
			AppId:       req.AppId,
		})
		if err != nil {
			logs.Errorf("set publish time failed, err: %v, rid: %s", err, kt.Rid)
			return err
		}
	}
	return nil
}

// group 解析处理, 通过label创建
func (s *Service) parseGroup(grpcKit *kit.Kit, req *pbds.SubmitPublishApproveReq, tx *gen.QueryTx) ([]uint32, []string, error) {
	// group name
	groupIDs := make([]uint32, 0)
	groupName := []string{}
	if !req.All {
		if req.GrayPublishMode == "" {
			// !NOTE: Compatible with previous pipelined plugins version
			req.GrayPublishMode = table.PublishByGroups.String()
		}
		publishMode := table.GrayPublishMode(req.GrayPublishMode)
		if e := publishMode.Validate(); e != nil {
			return groupIDs, groupName, e
		}
		// validate and query group ids.
		if publishMode == table.PublishByGroups {
			for _, groupID := range req.Groups {
				if groupID == 0 {
					groupIDs = append(groupIDs, groupID)
					continue
				}
				group, e := s.dao.Group().Get(grpcKit, groupID, req.BizId, req.ProjectId)
				if e != nil {
					return groupIDs, groupName, fmt.Errorf("group %d not exist", groupID)
				}
				groupIDs = append(groupIDs, group.ID)
				groupName = append(groupName, group.Spec.Name)
			}
		}
		if publishMode == table.PublishByLabels {
			groupID, gErr := s.getOrCreateGroupByLabels(grpcKit, tx, req.BizId, req.ProjectId, req.AppId, req.GroupName, req.Labels)
			if gErr != nil {
				logs.Errorf("create group by labels failed, err: %v, rid: %s", gErr, grpcKit.Rid)
				return groupIDs, groupName, fmt.Errorf("get group by labels failed: %s", gErr)
			}
			groupIDs = append(groupIDs, groupID)
			groupName = append(groupName, req.GroupName)
		}
	}
	return groupIDs, groupName, nil
}

// resolveItsmDecision 回查 ITSM 的权威结论，决定本次调用应迁移到的审批状态。
// skip 为 true 表示本次不迁移状态，message 为返回给调用方的说明。
// nolint:funlen
func (s *Service) resolveItsmDecision(kt *kit.Kit, app *table.App, strategy *table.Strategy,
	req *pbds.ApproveReq, mode approveMode) (*pbds.ApproveReq, string, bool, error) {

	// 上线动作不改变审批结论
	if req.PublishStatus == string(table.AlreadyPublish) {
		return req, "", false, nil
	}

	// 历史数据没有 ITSM 工单时退化为审批人队列校验
	if strategy.Spec.ItsmTicketSn == "" {
		return req, "", false, nil
	}

	statusResp, err := s.itsm.GetTicketStatus(kt.Ctx, api.GetTicketStatusReq{TicketID: strategy.Spec.ItsmTicketSn})
	if err != nil {
		return req, "", false, err
	}

	switch statusResp.CurrentStatus {
	case constant.TicketRunningStatus:
		// 页面发起的审批/撤回，单据就是 Running 状态
		if mode == approveModeHuman && req.PublishStatus == string(table.RevokedPublish) {
			return req, "", false, nil
		}

		return s.resolveRunningDecision(kt, app, strategy, req, mode)
	case constant.TicketRevokedStatus:
		req.PublishStatus = string(table.RevokedPublish)
		return req, i18n.T(kt, "this ticket has been revoked, no further processing is required"), false, nil
	case constant.TicketFinishedStatus:
		if req.PublishStatus == string(table.RevokedPublish) {
			return req, "", false, nil
		}

		// 单据已结束：结论必须来自 ITSM，不能用调用方给出的状态
		approveResult, e := s.getItsmApproveResult(kt, app, strategy)
		if e != nil {
			return req, "", false, e
		}
		if approveResult.Result == nil {
			return req, i18n.T(kt, "this ticket has been finished, no authoritative result"), true, nil
		}
		return applyItsmVerdict(kt, req, mode, approveResult)
	default:
		req.PublishStatus = string(table.RevokedPublish)
		req.Reason = "invalid tikcet status: " + statusResp.CurrentStatus
		return req, i18n.T(kt, "approval has been revoked, invalid tikcet status: %s", statusResp.CurrentStatus),
			false, nil
	}
}

// resolveRunningDecision 单据运行中时的结论判定。
func (s *Service) resolveRunningDecision(kt *kit.Kit, app *table.App, strategy *table.Strategy,
	req *pbds.ApproveReq, mode approveMode) (*pbds.ApproveReq, string, bool, error) {

	approveResult, err := s.getItsmApproveResult(kt, app, strategy)
	if err != nil {
		return req, "", false, err
	}

	if approveResult.Result == nil {
		// ITSM 还没有结论：系统同步必须等待，人工入口继续校验审批人身份后反写 ITSM
		if mode == approveModeItsm {
			return req, i18n.T(kt, "itsm ticket is still in approving, no authoritative result"), true, nil
		}
		return req, "", false, nil
	}

	return applyItsmVerdict(kt, req, mode, approveResult)
}

// getItsmApproveResult 从 ITSM 获取审批结论，结论是审批状态迁移唯一可信的来源。
func (s *Service) getItsmApproveResult(kt *kit.Kit, app *table.App, strategy *table.Strategy) (
	*api.ApproveResultData, error) {

	// v4 需要按审批类型取 activity_key，v2 使用 state_id
	activityKey := ""
	if cc.DataService().ITSM.EnableV4 {
		stateIDKey := itsm.BuildStateIDKey(kt.TenantID, app.Spec.ApproveType)
		itsmSign, err := s.dao.Config().GetConfig(kt, stateIDKey)
		if err != nil {
			return nil, err
		}
		activityKey = itsmSign.Value
	}

	return s.itsm.GetApproveResult(kt.Ctx, api.GetApproveResultReq{
		TicketID:    strategy.Spec.ItsmTicketSn,
		StateID:     strategy.Spec.ItsmTicketStateID,
		ActivityKey: activityKey,
	})
}

// applyItsmVerdict 用 ITSM 结论重写请求中的审批状态，忽略调用方传入的状态、审批人与原因。
func applyItsmVerdict(kt *kit.Kit, req *pbds.ApproveReq, mode approveMode,
	approveResult *api.ApproveResultData) (*pbds.ApproveReq, string, bool, error) {

	// 已有审批拒绝
	if !*approveResult.Result {
		if mode == approveModeHuman && req.PublishStatus == string(table.RejectedApproval) {
			return req, "", false, nil
		}
		req.PublishStatus = string(table.RejectedApproval)
		req.ApprovedBy = approveResult.RejectUsers
		req.Reason = strings.Join(approveResult.Reasons, ",")
		return req, i18n.T(kt, "this ticket has been rejected, no further processing is required"), false, nil
	}

	// 已有审批通过
	if mode == approveModeHuman && req.PublishStatus == string(table.RejectedApproval) {
		return req, "", false, nil
	}
	req.PublishStatus = string(table.PendingPublish)
	req.ApprovedBy = approveResult.PassUsers

	if mode == approveModeItsm {
		// 系统同步时以 ITSM 通过的审批人作为操作人
		if len(approveResult.PassUsers) != 0 {
			kt.User = approveResult.PassUsers[0]
		}
		return req, i18n.T(kt, "this ticket has been approved, no further processing is required"), false, nil
	}

	for _, user := range approveResult.PassUsers {
		if user == kt.User {
			kt.User = user
			return req, i18n.T(kt, "this ticket has been approved, no further processing is required"), false, nil
		}
	}
	return req, "", false, nil
}

// matchItsmTicketStrategy 按工单号匹配发布策略：v4 回调用 ticket.id，v2 回调用 ticket.sn，
// 两者都与策略上记录的 ITSM 工单号比对。
func matchItsmTicketStrategy(strategies []*table.Strategy, ticketID, ticketSN string) *table.Strategy {
	for _, strategy := range strategies {
		if strategy.Spec.ItsmTicketSn == "" {
			continue
		}
		if strategy.Spec.ItsmTicketSn == ticketID || strategy.Spec.ItsmTicketSn == ticketSN {
			return strategy
		}
	}
	return nil
}

// validateCallbackToken 校验 ITSM 回调来源。
// v4 工单创建时会把 token 交给 ITSM，回调必须原样带回；v2 的 webhook 由 ITSM 服务配置定义，
// 没有回传 token 的通道，因此不做强制校验，其状态迁移仍以回查 ITSM 结论为准。
func validateCallbackToken(enableV4 bool, strategy *table.Strategy, token string) error {
	if !enableV4 {
		return nil
	}
	// 兼容存量数据：token 为空时跳过校验
	if strategy.Spec.ItsmCallbackToken == "" || strategy.Spec.ItsmCallbackToken == token {
		return nil
	}
	return errors.New("invalid callback token")
}

// ApprovalCallback implements pbds.DataServer.
func (s *Service) ApprovalCallback(ctx context.Context, req *pbds.ApprovalCallbackReq) (*pbds.ApprovalCallbackResp, error) {
	kit := kit.FromGrpcContext(ctx)
	result := &pbds.ApprovalCallbackResp{
		// 默认就是true 因为后面即便再重试也有问题，除非err级别错误
		Result:  true,
		Message: "ok",
	}
	// 审批回调接口，
	// 查询策略
	strategies, err := s.dao.Strategy().ListStrategyByReleasesIDs(kit, []uint32{req.ReleaseId})
	if err != nil {
		logs.Errorf("get strategy failed, err=%v, rid=%s", err, kit.Rid)
		return nil, err
	}
	// 匹配ticket id
	if req.Ticket == nil {
		result.Result = false
		result.Message = "ticket id is empty"
		return result, nil
	}
	matchedStrategy := matchItsmTicketStrategy(strategies, req.Ticket.Id, req.Ticket.Sn)
	if matchedStrategy == nil {
		result.Message = "ticket id not match"
		return result, nil
	}
	// 校验 callback_token 防止伪造回调
	if err = validateCallbackToken(cc.DataService().ITSM.EnableV4, matchedStrategy, req.CallbackToken); err != nil {
		result.Result = false
		result.Message = err.Error()
		logs.Warnf("approval callback token mismatch for ticket %s, rid=%s", req.Ticket.Id, kit.Rid)
		return result, nil
	}
	// 非created状态，表明都已经被处理过了
	if matchedStrategy.Spec.ItsmTicketStatus != constant.ItsmTicketStatusCreated {
		result.Message = "ticket status has been processed"
		return result, nil
	}

	// ITSM 回调走旧版 URL,不携带 project/env,req 中的维度值是经中间件回退的业务默认值;
	// 必须以策略关联 App 的实际维度为准,避免发布事件(EventAttachment)写入错误的 project/env
	app, err := s.dao.App().GetByID(kit, matchedStrategy.Attachment.AppID)
	if err != nil {
		logs.Errorf("get app failed, err=%v, rid=%s", err, kit.Rid)
		return nil, err
	}
	if app == nil {
		logs.Errorf("app %d not found, rid=%s", matchedStrategy.Attachment.AppID, kit.Rid)
		return nil, errors.New("app not found")
	}

	// 查看状态是审批通过还是拒绝
	approveReq := &pbds.ApproveReq{
		BizId:         req.BizId,
		AppId:         req.AppId,
		ReleaseId:     req.ReleaseId,
		PublishStatus: string(table.PendingPublish),
		StrategyId:    matchedStrategy.ID,
		ProjectId:     app.ProjID,
		EnvId:         app.EnvID,
	}

	// v4 按 activity_key、v2 按 state_id 回查审批结论
	approveResult, err := s.getItsmApproveResult(kit, app, matchedStrategy)
	if err != nil {
		logs.Errorf("get itsm approve result failed, err=%v, rid=%s", err, kit.Rid)
		return nil, err
	}
	logs.Infof("itsm approve result: %v", approveResult)
	if approveResult.Result == nil {
		// 还没有结果， 等待
		logs.Errorf("itsm state is in processing,ticket %s", req.Ticket.Id)
		return result, nil
	}
	// 审批结论以 ApproveByItsm 内部重新回查 ITSM 的结果为准，这里只用于标识本次回调的发布单
	approveReq.PublishStatus = string(table.PendingPublish)
	if !*approveResult.Result {
		approveReq.PublishStatus = string(table.RejectedApproval)
	}
	logs.Infof("itsm approve req: %v", approveReq)
	// 补充user： 回调是不带user的
	kit.User = matchedStrategy.Revision.Creator
	// ITSM 回调走独立的系统内部入口，不能复用对外的人工审批入口
	_, err = s.ApproveByItsm(kit.InternalRpcCtx(), approveReq)
	if err != nil {
		logs.Errorf("sync ticket status approve failed, err: %s", err.Error())
		result.Result = false
		return result, nil
	}
	return result, nil
}
