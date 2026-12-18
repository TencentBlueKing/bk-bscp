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
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/components/bkcmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/internal/processor/cmdb"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbct "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/config-template"
	pbproc "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/process"
	pbtr "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/template-revision"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// ListConfigTemplate implements pbds.DataServer.
func (s *Service) ListConfigTemplate(ctx context.Context, req *pbds.ListConfigTemplateReq) (
	*pbds.ListConfigTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	now := time.Now().UTC()
	// 1. 确保 config_delivery 模板空间存在
	templateSpace, err := s.getOrCreateTemplateSpace(grpcKit, req.GetBizId(), now)
	if err != nil {
		logs.Errorf("getOrCreateTemplateSpace failed, err=%v, rid=%s", err, grpcKit.Rid)
		return nil, err
	}

	// 3. 确保默认套餐存在
	templateSet, err := s.getOrCreateDefaultTemplateSet(grpcKit, req.GetBizId(), templateSpace.ID, now)
	if err != nil {
		logs.Errorf("[ConfigTemplate] getOrCreateDefaultTemplateSet failed, err=%v, rid=%s", err, grpcKit.Rid)
		return nil, err
	}

	if templateSpace == nil || templateSet == nil {
		return nil, errors.New(i18n.T(grpcKit, "no available space or packages"))
	}

	resp := &pbds.ListConfigTemplateResp{
		TemplateSpace: &pbds.ListConfigTemplateResp_Item{
			Id:   templateSpace.ID,
			Name: templateSpace.Spec.Name,
		},
		TemplateSet: &pbds.ListConfigTemplateResp_Item{
			Id:   templateSet.ID,
			Name: templateSet.Spec.Name,
		},
	}

	// 3. 根据业务查询配置模板
	configTemplates, count, err := s.dao.ConfigTemplate().List(grpcKit, req.GetBizId(), templateSpace.ID, req.GetSearch(),
		&types.BasePage{
			Start: req.Start,
			Limit: uint(req.Limit),
			All:   req.GetAll(),
		})
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "list config templates failed, err: %v", err))
	}

	if count == 0 {
		return resp, nil
	}

	idSet := make(map[uint32]struct{}, len(configTemplates))
	configTemplateIDs := []uint32{}
	templateIDs := make([]uint32, 0, len(configTemplates))
	for _, v := range configTemplates {
		id := v.Attachment.TemplateID
		if _, ok := idSet[id]; ok {
			continue
		}
		idSet[id] = struct{}{}
		templateIDs = append(templateIDs, id)
		configTemplateIDs = append(configTemplateIDs, v.ID)
	}

	// 获取配置实例
	ci, er := s.dao.ConfigInstance().ListConfigInstancesByTemplateID(grpcKit, req.GetBizId(), configTemplateIDs)
	if er != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "list config instances by template ID failed, err: %v", er))
	}
	// 标记配置模板是否已下发过配置实例
	releasedMap := make(map[uint32]bool, len(ci))
	for _, inst := range ci {
		releasedMap[inst.Attachment.ConfigTemplateID] = true
	}

	templates, err := s.dao.Template().ListByIDs(grpcKit, req.GetBizId(), templateIDs)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "list templates by IDs failed, err: %v", err))
	}

	fullPaths := make(map[uint32]string, len(templates))
	for _, template := range templates {
		fullPaths[template.ID] = fmt.Sprintf("%s%s", template.Spec.Path, template.Spec.Name)
	}

	// 标记配置模板当前是否存在草稿版本，供前端提示存在未发布的草稿修改
	draftRevisions, err := s.dao.TemplateRevision().ListDraftsByTemplateIDs(grpcKit, req.GetBizId(), templateIDs)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "list draft template revisions failed, err: %v", err))
	}
	draftMap := make(map[uint32]bool, len(draftRevisions))
	for _, revision := range draftRevisions {
		draftMap[revision.Attachment.TemplateID] = true
	}

	resp.Count = uint32(count)
	resp.Details = pbct.PbConfigTemplates(configTemplates, fullPaths, releasedMap, draftMap)

	return resp, nil
}

// ListConfigTemplateRevisions implements pbds.DataServer.
// 根据配置模板 ID 获取其版本列表，该接口不依赖模板空间信息
func (s *Service) ListConfigTemplateRevisions(ctx context.Context,
	req *pbds.ListConfigTemplateRevisionsReq) (*pbds.ListConfigTemplateRevisionsResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	if req.GetLatest() && req.GetDraft() {
		return nil, errf.Errorf(errf.InvalidParameter, "%s",
			i18n.T(grpcKit, "latest and draft cannot both be true"))
	}

	// 配置模板关联模板文件，转换为已有的模板版本查询
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by ID failed, err: %v", err))
	}

	var r *pbds.ListTemplateRevisionsResp
	if req.GetLatest() {
		r, err = s.latestConfigTemplateRevision(grpcKit, req.GetBizId(), configTemplate)
	} else if req.GetDraft() {
		r, err = s.draftConfigTemplateRevision(grpcKit, req.GetBizId(), configTemplate)
	} else {
		r, err = s.ListTemplateRevisions(ctx, &pbds.ListTemplateRevisionsReq{
			BizId:      req.GetBizId(),
			TemplateId: configTemplate.Attachment.TemplateID,
			Search:     req.GetSearch(),
			Start:      req.GetStart(),
			Limit:      req.GetLimit(),
			All:        req.GetAll(),
		})
	}
	if err != nil {
		return nil, err
	}

	// 按需返回配置文件内容
	if req.GetWithContent() {
		details := r.GetDetails()
		tmplRevisions := make([]*table.TemplateRevision, 0, len(details))
		for _, d := range details {
			tmplRevisions = append(tmplRevisions, d.TemplateRevision())
		}
		contents, err := s.downloadTmplContent(grpcKit, tmplRevisions)
		if err != nil {
			return nil, err
		}
		for i := range details {
			if details[i].GetSpec() != nil {
				details[i].Spec.Content = string(contents[i])
			}
		}
	}

	return &pbds.ListConfigTemplateRevisionsResp{
		Count:   r.GetCount(),
		Details: r.GetDetails(),
	}, nil
}

// latestConfigTemplateRevision 返回配置模板最新的正式版本，草稿版本不参与生成、检查与下发。
// 生成、检查、下发都以它为准（见 runConfigTask），两处必须用同一个查询，
// 否则返回的版本和实际生效的版本可能不一致。模板还没有正式版本时返回空列表。
func (s *Service) latestConfigTemplateRevision(kt *kit.Kit, bizID uint32, configTemplate *table.ConfigTemplate) (
	*pbds.ListTemplateRevisionsResp, error) {
	templateID := configTemplate.Attachment.TemplateID
	revision, err := s.dao.TemplateRevision().GetLatestTemplateRevision(kt, bizID, templateID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pbds.ListTemplateRevisionsResp{Details: []*pbtr.TemplateRevision{}}, nil
		}
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kt, "get latest template revision failed, err: %v", err))
	}

	isProcBound := len(configTemplate.Attachment.CcProcessIDs) > 0 ||
		len(configTemplate.Attachment.CcTemplateProcessIDs) > 0
	return &pbds.ListTemplateRevisionsResp{
		Count:   1,
		Details: []*pbtr.TemplateRevision{pbtr.PbTemplateRevision(revision, configTemplate.Spec.Name, isProcBound)},
	}, nil
}

// draftConfigTemplateRevision 返回配置模板当前的草稿版本。
// 一个模板最多一条草稿，草稿不参与生成、检查与下发。没有草稿时返回空列表。
func (s *Service) draftConfigTemplateRevision(kt *kit.Kit, bizID uint32, configTemplate *table.ConfigTemplate) (
	*pbds.ListTemplateRevisionsResp, error) {
	templateID := configTemplate.Attachment.TemplateID
	revision, err := s.dao.TemplateRevision().GetDraftByTemplateID(kt, bizID, templateID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pbds.ListTemplateRevisionsResp{Details: []*pbtr.TemplateRevision{}}, nil
		}
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kt, "get draft template revision failed, err: %v", err))
	}

	isProcBound := len(configTemplate.Attachment.CcProcessIDs) > 0 ||
		len(configTemplate.Attachment.CcTemplateProcessIDs) > 0
	return &pbds.ListTemplateRevisionsResp{
		Count:   1,
		Details: []*pbtr.TemplateRevision{pbtr.PbTemplateRevision(revision, configTemplate.Spec.Name, isProcBound)},
	}, nil
}

// BizTopo implements pbds.DataServer.
func (s *Service) BizTopo(ctx context.Context, req *pbds.BizTopoReq) (*pbds.BizTopoResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)
	// 1. 查询业务拓扑简要信息
	topo, err := s.cmdb.FindTopoBrief(grpcKit.Ctx, int(req.GetBizId()))
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(grpcKit, "find topo brief failed, err: %v", err))
	}
	if len(topo.Nodes) == 0 {
		return nil, errf.Errorf(errf.InvalidParameter, "%s", i18n.T(grpcKit, "no available topo nodes"))
	}

	// 2. 查询表获取进程数并回填到拓扑树中
	topoNodes, err := s.enrichTopoNodes(grpcKit, int(req.GetBizId()), topo.Nodes)
	if err != nil {
		return nil, err
	}

	return &pbds.BizTopoResp{
		BizTopoNodes: topoNodes,
	}, nil
}

func (s *Service) enrichTopoNodes(kit *kit.Kit, bizID int, nodes []*bkcmdb.TopoBriefNode) (
	[]*pbct.BizTopoNode, error) {
	topo := pbct.ConvertTopoBriefNodes(nodes)
	// 收集所有 ModuleID
	var modIDs []int
	s.traverseTopo(nodes, func(node *bkcmdb.TopoBriefNode) {
		if node.Obj == constant.BK_MODULE_OBJ_ID {
			modIDs = append(modIDs, node.ID)
		}
	})

	if len(modIDs) == 0 {
		return nil, errf.Errorf(errf.RecordNotFound, "%s", i18n.T(kit, "no valid module IDs found"))
	}

	// 查询模块详情
	modDetails, err := s.fetchAllModuleDetails(kit.Ctx, bizID, modIDs)
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(kit, "fetch all module details failed, err: %v", err))
	}

	// moduleID -> serviceTemplateID
	modInfoMap := make(map[uint32]uint32)
	for _, m := range modDetails {
		modInfoMap[uint32(m.BkModuleID)] = uint32(m.ServiceTemplateID)
	}

	// 查询业务下所有进程，统计每个模块的进程数并回填到拓扑树中
	processes, _, err := s.dao.Process().List(kit, uint32(bizID), nil, &types.BasePage{All: true})
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "list processes failed, err: %v", err))
	}

	// moduleID -> CcProcessID set
	moduleProcessSet := make(map[uint32]map[uint32]struct{})

	// moduleID -> processTemplateID list
	processTemplateIDs := make(map[uint32][]uint32)

	for _, proc := range processes {
		modID := proc.Attachment.ModuleID
		procID := proc.Attachment.CcProcessID

		// 初始化
		if _, ok := moduleProcessSet[modID]; !ok {
			moduleProcessSet[modID] = make(map[uint32]struct{})
		}

		// 去重 CcProcessID
		moduleProcessSet[modID][procID] = struct{}{}

		// process template
		if proc.Attachment.ProcessTemplateID != 0 {
			processTemplateIDs[modID] = append(
				processTemplateIDs[modID],
				proc.Attachment.ProcessTemplateID,
			)
		}
	}

	// 回填 ServiceTemplateID
	s.fillServiceTemplateIDToTopo(topo, modInfoMap)
	// 回填 ProcessTemplateIDs
	s.fillProcessTemplateIDsToTopo(topo, processTemplateIDs)
	// 递归统计 ProcessCount
	s.fillProcessCountToTopo(topo, moduleProcessSet)

	return topo, nil
}

func (s *Service) fillServiceTemplateIDToTopo(nodes []*pbct.BizTopoNode, modInfoMap map[uint32]uint32) {
	for _, node := range nodes {
		if node.BkObjId == constant.BK_MODULE_OBJ_ID {
			if templateID, ok := modInfoMap[node.BkInstId]; ok {
				node.ServiceTemplateId = templateID
			}
		}

		if len(node.Child) > 0 {
			s.fillServiceTemplateIDToTopo(node.Child, modInfoMap)
		}
	}
}

func (s *Service) fillProcessTemplateIDsToTopo(nodes []*pbct.BizTopoNode, processTemplateIDs map[uint32][]uint32) {
	for _, node := range nodes {
		if node.BkObjId == constant.BK_MODULE_OBJ_ID {
			if ids, ok := processTemplateIDs[node.BkInstId]; ok {
				node.ProcessTemplateIds = ids
			}
		}

		if len(node.Child) > 0 {
			s.fillProcessTemplateIDsToTopo(node.Child, processTemplateIDs)
		}
	}
}

// fillProcessCountToTopo
//
// 递归统计整个拓扑树的进程数量。
//
//	模块:
//	    process_count = 当前模块下去重后的 processID 数量
//
//	父节点:
//	    process_count = 所有子节点 processID 的并集数量
//
// 返回值：
// 当前节点下所有 processID 的去重集合
func (s *Service) fillProcessCountToTopo(nodes []*pbct.BizTopoNode, moduleProcessSet map[uint32]map[uint32]struct{}) map[uint32]struct{} {

	totalProcessSet := make(map[uint32]struct{})

	for _, node := range nodes {

		// 当前节点 process 集合
		currentProcessSet := make(map[uint32]struct{})

		// module 节点
		if node.BkObjId == constant.BK_MODULE_OBJ_ID {

			if procSet, ok := moduleProcessSet[node.BkInstId]; ok {

				for pid := range procSet {
					currentProcessSet[pid] = struct{}{}
				}
			}

		} else {
			// 非 module 节点递归聚合 child
			currentProcessSet = s.fillProcessCountToTopo(
				node.Child,
				moduleProcessSet,
			)
		}

		// 当前节点 process_count
		node.ProcessCount = uint32(len(currentProcessSet))

		// 向上聚合
		for pid := range currentProcessSet {
			totalProcessSet[pid] = struct{}{}
		}
	}

	return totalProcessSet
}

// traverseTopo 遍历 CMDB 原始拓扑树
func (s *Service) traverseTopo(nodes []*bkcmdb.TopoBriefNode, fn func(node *bkcmdb.TopoBriefNode)) {
	for _, node := range nodes {
		fn(node)
		if len(node.Nodes) > 0 {
			s.traverseTopo(node.Nodes, fn)
		}
	}
}

// fetchAllModuleDetails 由于cmdb限制一次查询模块详情的数量，故此处做批量查询
func (s *Service) fetchAllModuleDetails(ctx context.Context, bizID int, modIDs []int) ([]*bkcmdb.ModuleInfo, error) {
	return batchSliceFetcher(modIDs, 500,
		func(batch []int) ([]*bkcmdb.ModuleInfo, error) {

			resp, err := s.cmdb.FindModuleBatch(ctx, &bkcmdb.ModuleReq{
				BkBizID: bizID,
				BkIDs:   batch,
				Fields:  []string{"service_template_id", "bk_module_id"},
			})
			if err != nil {
				return nil, err
			}

			return resp, nil
		},
	)
}

// batchSliceFetcher 批量切片查询通用函数
func batchSliceFetcher[T any, R any](ids []T, batchSize int, fetch func(batch []T) ([]R, error)) ([]R, error) {
	var all []R
	for start := 0; start < len(ids); start += batchSize {
		end := start + batchSize
		if end > len(ids) {
			end = len(ids)
		}
		batchIDs := ids[start:end]

		data, err := fetch(batchIDs)
		if err != nil {
			return nil, err
		}

		all = append(all, data...)
	}

	return all, nil
}

// fetchAllServiceTemplate 由于cmdb限制一次查询服务模板的数量，故此处做批量查询
func (s *Service) fetchAllServiceTemplate(ctx context.Context, bizID int) ([]*bkcmdb.ServiceTemplate, error) {
	return cmdb.PageFetcher(func(page *bkcmdb.PageParam) ([]*bkcmdb.ServiceTemplate, int, error) {
		resp, err := s.cmdb.ListServiceTemplate(ctx, &bkcmdb.ListServiceTemplateReq{
			BkBizID: bizID,
			Page:    page,
		})
		if err != nil {
			return nil, 0, err
		}

		return resp.Info, resp.Count, nil
	})
}

// CreateConfigTemplate implements pbds.DataServer.
func (s *Service) CreateConfigTemplate(ctx context.Context, req *pbds.CreateConfigTemplateReq) (*pbds.CreateConfigTemplateResp, error) {
	kit := kit.FromGrpcContext(ctx)

	// 同一业务下不能出现同名的模板
	ct, err := s.dao.ConfigTemplate().GetByUniqueKey(kit, req.GetBizId(), 0, req.GetTemplateName())
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "get config template by unique key failed, err: %v", err))
	}

	if ct != nil {
		return nil, errf.Errorf(errf.AlreadyExists, "%s",
			i18n.T(kit, "the same template name already exists under this %d business: %s",
				req.GetBizId(), req.GetTemplateName()))
	}

	// 1. 开启事务
	tx := s.dao.GenQuery().Begin()
	committed := false
	defer func() {
		if !committed {
			if rErr := tx.Rollback(); rErr != nil {
				logs.Errorf("transaction rollback failed, err: %v, rid: %s", rErr, kit.Rid)
			}
		}
	}()

	now := time.Now().UTC()

	// 2. 通过空间和名称查询套餐
	templateSet, err := s.dao.TemplateSet().GetByUniqueKey(kit, req.GetBizId(), req.GetTemplateSpaceId(), constant.DefaultTmplSetName)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "get template set failed, err: %v", err))
	}

	// 3. 创建模板和模板版本，并添加至默认套餐中
	templateId, err := s.createTemplateAndRevision(kit, tx, req.GetTemplateSpaceId(), templateSet, req, now)
	if err != nil {
		logs.Errorf("[ConfigTemplate] createTemplateAndRevision failed, err=%v, rid=%s", err, kit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "create template and revision failed, err: %v", err))
	}

	// 4. 创建配置模板
	configTemplate := &table.ConfigTemplate{
		Spec: &table.ConfigTemplateSpec{
			Name:           req.GetTemplateName(),
			HighlightStyle: table.HighlightStyle(req.GetHighlightStyle()),
		},
		Attachment: &table.ConfigTemplateAttachment{
			BizID:                req.GetBizId(),
			TemplateID:           templateId,
			TenantID:             kit.TenantID,
			CcTemplateProcessIDs: []uint32{},
			CcProcessIDs:         []uint32{},
		},
		Revision: &table.Revision{
			Creator:   kit.User,
			CreatedAt: now,
			Reviser:   kit.User,
			UpdatedAt: now,
		},
	}
	id, err := s.dao.ConfigTemplate().CreateWithTx(kit, tx, configTemplate)
	if err != nil {
		logs.Errorf("[ConfigTemplate] create config template failed, err: %v, rid: %s", err, kit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "create config template failed, err: %v", err))
	}

	// 5. 提交事务
	if e := tx.Commit(); e != nil {
		logs.Errorf("[ConfigTemplate] commit transaction failed, err: %v, rid: %s", e, kit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "create config template failed, err: %v", e))
	}
	committed = true

	return &pbds.CreateConfigTemplateResp{
		Id: id,
	}, nil
}

// createTemplateAndRevision 创建模板和模板版本以及把模板移入指定的套餐中
func (s *Service) createTemplateAndRevision(kit *kit.Kit, tx *gen.QueryTx, templateSpaceID uint32,
	templateSet *table.TemplateSet, req *pbds.CreateConfigTemplateReq, now time.Time) (uint32, error) {

	if err := validatePath(kit, req.GetFullPath()); err != nil {
		return 0, err
	}

	filePath, fileName := splitFullPath(req.GetFullPath())

	// 1. 创建模板文件
	template := &table.Template{
		Spec: &table.TemplateSpec{
			Name:               fileName,
			Path:               filePath,
			Memo:               req.GetTemplateMemo(),
			ConfigTemplateName: req.GetTemplateName(),
		},
		Attachment: &table.TemplateAttachment{
			BizID:           req.GetBizId(),
			TemplateSpaceID: templateSpaceID,
			TenantID:        kit.TenantID,
		},
		Revision: &table.Revision{
			Creator:   kit.User,
			CreatedAt: now,
			Reviser:   kit.User,
			UpdatedAt: now,
		},
	}
	templateID, err := s.dao.Template().CreateWithTx(kit, tx, template, false, false)
	if err != nil {
		logs.Errorf("create template failed, err: %v, rid: %s", err, kit.Rid)
		return 0, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "create template failed, err: %v", err))
	}
	// 2. 创建模板版本
	var revisionName = req.GetRevisionName()
	if revisionName == "" {
		revisionName = tools.GenerateRevisionName()
	}
	templateRevision := &table.TemplateRevision{
		Spec: &table.TemplateRevisionSpec{
			RevisionName:       revisionName,
			RevisionMemo:       req.GetTemplateMemo(),
			Name:               fileName,
			Path:               filePath,
			ConfigTemplateName: req.GetTemplateName(),
			FileType:           table.Text,
			FileMode:           table.FileMode(req.GetFileMode()),
			Permission: &table.FilePermission{
				User:      req.GetUser(),
				UserGroup: req.GetUserGroup(),
				Privilege: req.GetPrivilege(),
			},
			ContentSpec: &table.ContentSpec{
				Signature: req.GetSign(),
				ByteSize:  req.GetByteSize(),
				Md5:       req.GetMd5(),
			},
			Charset: table.FileCharset(req.GetCharset()),
			IsDraft: req.GetIsDraft(),
		},
		Attachment: &table.TemplateRevisionAttachment{
			BizID:           req.GetBizId(),
			TemplateSpaceID: templateSpaceID,
			TemplateID:      templateID,
		},
		Revision: &table.CreatedRevision{
			Creator:   kit.User,
			CreatedAt: now,
		},
	}
	if _, err = s.dao.TemplateRevision().CreateWithTx(kit, tx, templateRevision, false, false); err != nil {
		logs.Errorf("create template revision failed, err: %v, rid: %s", err, kit.Rid)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return 0, errf.Errorf(errf.AlreadyExists, "%s",
				i18n.T(kit, "version number %s already exists. Please change it and try again.",
					templateRevision.Spec.RevisionName))
		}
		return 0, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kit, "create template revision failed, err: %v", err))
	}

	// 3. 添加至模板套餐中, 审计仅记录本次新增的模板
	if err := s.dao.TemplateSet().AddTmplsToTmplSetsWithAuditTx(kit, tx, []uint32{templateID},
		[]*table.TemplateSet{templateSet}); err != nil {
		logs.Errorf("add template to template sets failed, err: %v, rid: %s", err, kit.Rid)
		return 0, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kit, "batch add templates to template sets failed, err: %s", err))
	}

	return templateID, nil
}

// getOrCreateTemplateSpace 获取或创建 config_delivery 模板空间
func (s *Service) getOrCreateTemplateSpace(kit *kit.Kit, bizID uint32, now time.Time) (*table.TemplateSpace, error) {

	space, err := s.dao.TemplateSpace().GetBizTemplateSpaceByName(kit, bizID, constant.CONFIG_DELIVERY)
	if err == nil {
		return space, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kit, "get default template configuration space failed, err: %v", err))
	}

	// create
	spec := &table.TemplateSpace{
		Spec: &table.TemplateSpaceSpec{Name: constant.CONFIG_DELIVERY},
		Attachment: &table.TemplateSpaceAttachment{
			BizID: bizID, TenantID: kit.TenantID,
			// 业务级共享，不归属任何项目
			ProjectID: constant.GlobalProjectID,
		},
		Revision: &table.Revision{
			Creator: kit.User, CreatedAt: now,
			Reviser: kit.User, UpdatedAt: now,
		},
	}

	_, err = s.dao.TemplateSpace().Create(kit, spec)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kit, "create default template configuration space failed, err: %v", err))
	}

	return spec, nil
}

// getOrCreateDefaultTemplateSet 获取或创建默认模板套餐
func (s *Service) getOrCreateDefaultTemplateSet(kit *kit.Kit, bizID, spaceID uint32, now time.Time) (
	*table.TemplateSet, error) {

	set, err := s.dao.TemplateSet().GetSetBySpaceID(kit, bizID, spaceID)
	if err == nil {
		return set, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kit, "get default template set failed, err: %v", err))
	}

	set = &table.TemplateSet{
		Spec: &table.TemplateSetSpec{
			Name: constant.DefaultTmplSetName,
		},
		Attachment: &table.TemplateSetAttachment{
			BizID: bizID, TemplateSpaceID: spaceID, TenantID: kit.TenantID,
		},
		Revision: &table.Revision{
			Creator: kit.User, CreatedAt: now,
			Reviser: kit.User, UpdatedAt: now,
		},
	}
	_, err = s.dao.TemplateSet().Create(kit, set)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s", i18n.T(kit, "create default template set failed, err: %v", err))
	}

	return set, nil
}

// ServiceTemplate implements pbds.DataServer.
func (s *Service) ServiceTemplate(ctx context.Context, req *pbds.ServiceTemplateReq) (*pbds.ServiceTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	resp, err := s.fetchAllServiceTemplate(grpcKit.Ctx, int(req.GetBizId()))
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(grpcKit, "fetch all service template failed, err: %v", err))
	}

	// 收集所有模板 ID，批量查询进程数
	var tplIDs []uint32
	for _, v := range resp {
		if v.ID != 0 {
			tplIDs = append(tplIDs, uint32(v.ID))
		}
	}

	// serviceTemplateID -> process count
	processCountMap := make(map[uint32]uint32)

	// serviceTemplateID -> processTemplateIDs
	processTemplateIDs := make(map[uint32][]uint32)
	if len(tplIDs) == 0 {
		return &pbds.ServiceTemplateResp{
			ServiceTemplates: []*pbct.ServiceTemplate{},
		}, nil
	}

	processes, err := s.dao.Process().BatchProcessByServiceTemplates(grpcKit, req.GetBizId(), tplIDs)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "batch process by service templates failed, err: %v", err))
	}

	// serviceTemplateID -> processID set
	serviceProcessSet := make(map[uint32]map[uint32]struct{})

	// serviceTemplateID -> processTemplateID set
	serviceProcessTemplateSet := make(map[uint32]map[uint32]struct{})

	for _, proc := range processes {

		serviceTplID := proc.Attachment.ServiceTemplateID

		// 初始化 process set
		if _, ok := serviceProcessSet[serviceTplID]; !ok {
			serviceProcessSet[serviceTplID] = make(map[uint32]struct{})
		}

		// process 去重
		serviceProcessSet[serviceTplID][proc.Attachment.CcProcessID] = struct{}{}

		// process template 去重
		if proc.Attachment.ProcessTemplateID != 0 {

			if _, ok := serviceProcessTemplateSet[serviceTplID]; !ok {
				serviceProcessTemplateSet[serviceTplID] = make(map[uint32]struct{})
			}

			serviceProcessTemplateSet[serviceTplID][proc.Attachment.ProcessTemplateID] = struct{}{}
		}
	}

	// 计算 process count
	for serviceTplID, procSet := range serviceProcessSet {
		processCountMap[serviceTplID] = uint32(len(procSet))
	}

	// 转换 process template ids
	for serviceTplID, templateSet := range serviceProcessTemplateSet {

		ids := make([]uint32, 0, len(templateSet))

		for templateID := range templateSet {
			ids = append(ids, templateID)
		}

		processTemplateIDs[serviceTplID] = ids
	}

	return &pbds.ServiceTemplateResp{
		ServiceTemplates: pbct.ConvertServiceTemplates(resp, processCountMap, processTemplateIDs),
	}, nil
}

// ProcessTemplate implements pbds.DataServer.
func (s *Service) ProcessTemplate(ctx context.Context, req *pbds.ProcessTemplateReq) (*pbds.ProcessTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	resp, err := s.cmdb.ListProcTemplate(grpcKit.Ctx, &bkcmdb.ListProcTemplateReq{
		BkBizID:           int(req.GetBizId()),
		ServiceTemplateID: int(req.GetServiceTemplateId()),
		ProcessTemplateIDs: func() []uint32 {
			if ids := req.GetProcessTemplateIds(); len(ids) > 0 {
				return ids
			}
			return []uint32{0}
		}(),
	})
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(grpcKit, "list proc template failed, err: %v", err))
	}

	return &pbds.ProcessTemplateResp{
		ProcessTemplates: pbct.ConvertProcTemplates(resp.Info),
	}, nil
}

// ServiceInstance 根据业务ID和模块ID查询服务实例列表
func (s *Service) ServiceInstance(ctx context.Context, req *pbds.ServiceInstanceReq) (*pbds.ServiceInstanceResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	svcInstances, err := s.processCountByServiceInstance(grpcKit, int(req.GetBizId()), int(req.GetModuleId()))
	if err != nil {
		return nil, err
	}

	return &pbds.ServiceInstanceResp{
		ServiceInstances: svcInstances,
	}, nil
}

// 根据 ServiceInstanceID 统计模块进程数
func (s *Service) processCountByServiceInstance(kit *kit.Kit, bizID, moduleID int) ([]*pbct.ServiceInstanceInfo, error) {

	svcInstances, err := s.cmdb.ListServiceInstance(kit.Ctx, &bkcmdb.ServiceInstanceListReq{
		BkBizID:    bizID,
		BkModuleID: moduleID,
	})
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(kit, "list service instance failed, err: %v", err))
	}

	svcInsts := pbct.ConvertServiceInstances(svcInstances.Info)

	// 批量查询所有服务实例的进程数
	if len(svcInsts) > 0 {
		var instIDs []uint32
		for _, inst := range svcInsts {
			instIDs = append(instIDs, uint32(inst.Id))
		}
		counts, err := s.dao.Process().BatchProcessCountByServiceInstances(kit, uint32(bizID), instIDs)
		if err != nil {
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(kit, "batch process count by service instances failed, err: %v", err))
		}
		for _, inst := range svcInsts {
			inst.ProcessCount = counts[uint32(inst.Id)]
		}
	}

	return svcInsts, nil
}

// ProcessInstance implements pbds.DataServer.
func (s *Service) ProcessInstance(ctx context.Context, req *pbds.ProcessInstanceReq) (*pbds.ProcessInstanceResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	resp, err := s.cmdb.ListProcessInstance(grpcKit.Ctx, &bkcmdb.ListProcessInstanceReq{
		BkBizID:           int(req.GetBizId()),
		ServiceInstanceID: int(req.GetServiceInstanceId()),
	})
	if err != nil {
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(grpcKit, "list process instance failed, err: %v", err))
	}

	return &pbds.ProcessInstanceResp{
		ProcessInstances: pbct.ConvertProcessInstances(resp),
	}, nil
}

// ConfigTemplateVariable implements pbds.DataServer.
func (s *Service) ConfigTemplateVariable(ctx context.Context, req *pbds.ConfigTemplateVariableReq) (*pbds.ConfigTemplateVariableResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 获取业务ID
	bizID := int(req.GetBizId())
	if bizID == 0 {
		return nil, errf.Errorf(errf.RecordNotFound, "%s",
			i18n.T(grpcKit, "biz_id is required"))
	}

	// 使用 CCTopoXMLService 获取业务对象属性（复用 cc_topo.go 中的逻辑）
	topoService := cmdb.NewCCTopoXMLServiceWithTenant(grpcKit.TenantID, bizID, s.cmdb, s.cmdbRenderCache)
	objectAttrs, err := topoService.GetBizObjectAttributes(grpcKit.Ctx)
	if err != nil {
		logs.Errorf("get biz object attributes failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.ThirdPartyAPIError, "%s",
			i18n.T(grpcKit, "get biz object attributes failed, err: %v", err))
	}

	// 转换为 ConfigTemplateVariable 格式
	configTemplateVariables := make([]*pbct.ConfigTemplateVariable, 0)

	// 按顺序处理 Set、Module、Host、Global 对象属性
	objIDs := []string{cmdb.BK_SET_OBJ_ID, cmdb.BK_MODULE_OBJ_ID, cmdb.BK_HOST_OBJ_ID, "global"}
	for _, objID := range objIDs {
		if attrs, ok := objectAttrs[objID]; ok {
			for _, attr := range attrs {
				configTemplateVariables = append(configTemplateVariables, &pbct.ConfigTemplateVariable{
					Key:   attr.BkPropertyName, // bk_property_name 作为 Key
					Value: attr.BkPropertyID,   // bk_property_id 作为 Value
				})
			}
		}
	}

	return &pbds.ConfigTemplateVariableResp{
		ConfigTemplateVariables: configTemplateVariables,
	}, nil
}

// BindProcessInstance implements pbds.DataServer.
func (s *Service) BindProcessInstance(ctx context.Context, req *pbds.BindProcessInstanceReq) (*pbds.BindProcessInstanceResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 1. 获取配置模板
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by ID failed, err: %v", err))
	}

	configTemplate.Attachment.CcTemplateProcessIDs = req.GetCcTemplateProcessIds()
	configTemplate.Attachment.CcProcessIDs = req.GetCcProcessIds()

	// 2. 更新配置模板
	if err = s.dao.ConfigTemplate().Update(grpcKit, configTemplate); err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "update config template failed, err: %v", err))
	}

	return &pbds.BindProcessInstanceResp{
		Id: configTemplate.ID,
	}, nil
}

// PreviewBindProcessInstance implements pbds.DataServer.
func (s *Service) PreviewBindProcessInstance(ctx context.Context, req *pbds.PreviewBindProcessInstanceReq) (*pbds.PreviewBindProcessInstanceResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 1. 获取配置模板
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by ID failed, err: %v", err))
	}

	instanceProcesses := make([]*pbct.BindProcessInstance, 0)
	if len(configTemplate.Attachment.CcProcessIDs) != 0 {
		process, _, err := s.dao.Process().List(grpcKit, req.GetBizId(), &pbproc.ProcessSearchCondition{
			CcProcessIds: configTemplate.Attachment.CcProcessIDs,
		}, &types.BasePage{
			All:    true,
			TopIds: []uint32{},
		})
		if err != nil {
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "list processes by cc process IDs failed, err: %v", err))
		}
		for _, v := range process {
			instanceProcesses = append(instanceProcesses, &pbct.BindProcessInstance{
				Name:        v.Spec.ServiceName,
				Id:          v.Attachment.CcProcessID,
				ProcessName: v.Spec.Alias,
			})
		}
	}

	templateProcesses := make([]*pbct.BindProcessInstance, 0)
	ids := configTemplate.Attachment.CcTemplateProcessIDs
	if len(ids) != 0 {
		processes, _, err := s.dao.Process().List(grpcKit, req.GetBizId(), &pbproc.ProcessSearchCondition{
			ProcessTemplateIds: ids,
		}, &types.BasePage{
			All:    true,
			TopIds: []uint32{},
		})
		if err != nil {
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "list processes by process template IDs failed, err: %v", err))
		}
		// 已查到的 ID，用于去重
		foundIDs := make(map[uint32]struct{})
		for _, p := range processes {
			// 跳过已经添加的进程模板ID，避免重复
			if _, ok := foundIDs[p.Attachment.ProcessTemplateID]; ok {
				continue
			}
			templateProcesses = append(templateProcesses, &pbct.BindProcessInstance{
				Name:        p.Spec.ModuleName,
				Id:          p.Attachment.ProcessTemplateID,
				ProcessName: p.Spec.Alias,
			})
			foundIDs[p.Attachment.ProcessTemplateID] = struct{}{}
		}
		// 查找缺失的 ID
		missing := make([]uint32, 0)
		for _, id := range ids {
			if _, ok := foundIDs[id]; !ok {
				missing = append(missing, id)
			}
		}
		if len(missing) > 0 {
			// 对于缺失 ID 调用cc接口补全
			for _, v := range missing {
				// 获取进程模板信息
				procTemplate, err := s.cmdb.GetProcTemplate(grpcKit.Ctx, bkcmdb.GetProcTemplateReq{
					BkBizID:           int(req.GetBizId()),
					ProcessTemplateID: int(v),
				})
				if err != nil {
					logs.Warnf("get proc template %d from cmdb failed (may have been deleted), skip, err: %v",
						v, err)
					templateProcesses = append(templateProcesses, &pbct.BindProcessInstance{
						Id: v,
					})
					continue
				}
				// 获取服务模板信息
				svcTemplate, err := s.cmdb.GetServiceTemplate(grpcKit.Ctx, bkcmdb.ServiceTemplateReq{
					ServiceTemplateID: procTemplate.ServiceTemplateID,
				})
				if err != nil {
					logs.Warnf("get service template %d from cmdb failed (may have been deleted), skip, err: %v",
						procTemplate.ServiceTemplateID, err)
					templateProcesses = append(templateProcesses, &pbct.BindProcessInstance{
						Id:          v,
						ProcessName: procTemplate.BkProcessName,
					})
					continue
				}
				templateProcesses = append(templateProcesses, &pbct.BindProcessInstance{
					Id:          v,
					ProcessName: procTemplate.BkProcessName,
					Name:        svcTemplate.Name,
				})
			}
		}

	}

	return &pbds.PreviewBindProcessInstanceResp{
		TemplateProcesses: templateProcesses,
		InstanceProcesses: instanceProcesses,
	}, nil
}

// UpdateConfigTemplate implements pbds.DataServer.
// nolint:funlen
func (s *Service) UpdateConfigTemplate(ctx context.Context, req *pbds.UpdateConfigTemplateReq) (*pbds.UpdateConfigTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)
	// 同一业务下不能出现同名的模板
	ct, err := s.dao.ConfigTemplate().GetByUniqueKey(grpcKit, req.GetBizId(), req.GetConfigTemplateId(), req.GetTemplateName())
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by unique key failed, err: %v", err))
	}
	if ct != nil {
		return nil, errf.Errorf(errf.AlreadyExists, "%s",
			i18n.T(grpcKit, "the same template name already exists under this %d business: %s",
				req.GetBizId(), req.GetTemplateName()))
	}

	now := time.Now().UTC()
	// 1. 获取配置模板
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template failed, err: %v", err))
	}

	// 2. 查询模板文件
	template, err := s.dao.Template().GetByID(grpcKit, req.GetBizId(), configTemplate.Attachment.TemplateID)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get template failed, err: %v", err))
	}

	if err = validatePath(grpcKit, req.GetFullPath()); err != nil {
		return nil, err
	}

	filePath, fileName := splitFullPath(req.GetFullPath())

	tx := s.dao.GenQuery().Begin()

	// Use defer to ensure transaction is properly handled
	committed := false
	defer func() {
		if !committed {
			if rErr := tx.Rollback(); rErr != nil {
				logs.Errorf("transaction rollback failed, err: %v, rid: %s", rErr, grpcKit.Rid)
			}
		}
	}()

	// 3. 锁定模板行，串行化同一模板的保存。
	//    "一个配置模板最多一个草稿版本" 没有唯一索引兜底，必须在事务内先锁定再判断，
	//    否则并发暂存会各自判定为「无草稿」而各插入一条草稿。
	if _, err = s.dao.Template().LockByIDWithTx(grpcKit, tx, req.GetBizId(), template.ID); err != nil {
		logs.Errorf("lock template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get template failed, err: %v", err))
	}

	// 4. 事务内查询草稿版本：一个配置模板最多只存在一个草稿版本
	draft, err := s.dao.TemplateRevision().GetDraftByTemplateIDWithTx(grpcKit, tx, req.GetBizId(), template.ID)
	hasDraft := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logs.Errorf("get draft template revision failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get draft template revision failed, err: %v", err))
	}

	// 5. 确定版本保存方式：不存在草稿时可保存正式版本或暂存草稿，已存在草稿时针对当前草稿版本原地更新
	action := resolveDraftSaveAction(hasDraft, req.GetIsDraft())

	// 6. 确定本次编辑的基准版本：存在草稿版本时基于草稿版本，否则基于最新的正式版本
	base := draft
	if !hasDraft {
		base, err = s.dao.TemplateRevision().GetLatestTemplateRevision(grpcKit, req.GetBizId(), template.ID)
		if err != nil {
			logs.Errorf("get latest template revision failed, err: %v, rid: %s", err, grpcKit.Rid)
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "get latest template revision failed, err: %v", err))
		}
	}

	spec := newConfigTemplateRevisionSpec(req, base, filePath, fileName, action)

	// 7. 版本记录落库：草稿版本转正时原地更新草稿版本，保存草稿时新增草稿版本
	if err = s.saveConfigTemplateRevision(grpcKit, tx, action, base, spec); err != nil {
		logs.Errorf("save template revision failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, err
	}

	// 8. 主表回写：名称、路径只在正式版本上生效（新增正式版本或草稿转正），
	//    暂存草稿只落在版本记录上，避免主表提前变成草稿里的名称和路径，
	//    否则 ginclude 按名称查找模板、列表展示路径都会与真正下发的内容错位。
	if action.isFormal() {
		template.Revision.Reviser = grpcKit.User
		template.Revision.UpdatedAt = now
		// 更新模板文件
		err = s.dao.Template().UpdateWithTx(grpcKit, tx, &table.Template{
			ID: template.ID,
			Spec: &table.TemplateSpec{
				Memo:               req.GetRevisionMemo(),
				Path:               filePath,
				Name:               fileName,
				ConfigTemplateName: spec.ConfigTemplateName,
			},
			Attachment: template.Attachment,
			Revision:   template.Revision,
		})
		if err != nil {
			logs.Errorf("update template failed, err: %v, rid: %s", err, grpcKit.Rid)
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "update template failed, err: %v", err))
		}
	}

	// 更新配置模板：名称只随正式版本回写，草稿态仅保留高亮风格这类编辑偏好。
	// 草稿态沿用主表现有名称，既不改名也不清空，同时保证审计记录里的资源名称可用。
	configTemplateSpec := &table.ConfigTemplateSpec{
		Name:           configTemplate.Spec.Name,
		HighlightStyle: table.HighlightStyle(req.GetHighlightStyle()),
	}
	if action.isFormal() {
		configTemplateSpec.Name = spec.ConfigTemplateName
	}
	err = s.dao.ConfigTemplate().UpdateWithTx(grpcKit, tx, &table.ConfigTemplate{
		ID:         configTemplate.ID,
		Spec:       configTemplateSpec,
		Attachment: configTemplate.Attachment,
		Revision: &table.Revision{
			Reviser:   grpcKit.User,
			UpdatedAt: now,
		},
	})
	if err != nil {
		logs.Errorf("update config template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "update config template failed, err: %v", err))
	}

	if e := tx.Commit(); e != nil {
		logs.Errorf("commit transaction failed, err: %v, rid: %s", e, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "update config template failed, err: %v", e))
	}
	committed = true

	return &pbds.UpdateConfigTemplateResp{}, nil
}

// draftSaveAction 描述本次保存动作对版本记录的处理方式
type draftSaveAction int

const (
	// draftSaveActionCreateFormal 当前配置模板不存在草稿版本，直接保存新增一条正式版本记录
	draftSaveActionCreateFormal draftSaveAction = iota
	// draftSaveActionCreateDraft 当前配置模板不存在草稿版本，暂存草稿新增一条草稿版本记录
	draftSaveActionCreateDraft
	// draftSaveActionPromote 当前配置模板已存在草稿版本，保存时原地将草稿版本转为正式版本
	draftSaveActionPromote
	// draftSaveActionUpdateDraft 当前配置模板已存在草稿版本，暂存草稿时原地更新当前草稿版本
	draftSaveActionUpdateDraft
)

// resolveDraftSaveAction 结合草稿版本是否存在以及本次保存类型，确定版本记录的处理方式。
// 不存在草稿版本时，新建版本既可以直接保存为正式版本，也可以暂存为草稿版本；
// 已存在草稿版本时，保存与暂存草稿都针对当前草稿版本原地更新，区别仅在于是否将草稿转为正式版本。
func resolveDraftSaveAction(hasDraft, saveAsDraft bool) draftSaveAction {
	if hasDraft {
		if saveAsDraft {
			return draftSaveActionUpdateDraft
		}
		return draftSaveActionPromote
	}

	if saveAsDraft {
		return draftSaveActionCreateDraft
	}

	return draftSaveActionCreateFormal
}

// isFormal 本次保存是否产出正式版本，只有正式版本才回写配置模板主表的名称与路径。
func (a draftSaveAction) isFormal() bool {
	return a == draftSaveActionCreateFormal || a == draftSaveActionPromote
}

// newConfigTemplateRevisionSpec 构建本次保存的模板版本内容。
// 草稿版本转正时未指定版本号则沿用草稿版本原有版本号，避免产生新的版本号。
func newConfigTemplateRevisionSpec(req *pbds.UpdateConfigTemplateReq, base *table.TemplateRevision,
	filePath, fileName string, action draftSaveAction) *table.TemplateRevisionSpec {

	spec := *base.Spec
	spec.Path = filePath
	spec.Name = fileName
	spec.RevisionMemo = req.GetRevisionMemo()
	spec.Charset = table.FileCharset(req.GetCharset())
	spec.FileMode = table.FileMode(req.GetFileMode())
	// 配置模板名称只记录在版本上，转正时才回写主表；请求未指定时沿用基准版本的名称，避免把已有名称清空
	if req.GetTemplateName() != "" {
		spec.ConfigTemplateName = req.GetTemplateName()
	}
	spec.ContentSpec = &table.ContentSpec{Signature: req.GetSign(), ByteSize: req.GetByteSize(), Md5: req.GetMd5()}
	spec.Permission = &table.FilePermission{User: req.GetUser(), UserGroup: req.GetUserGroup(), Privilege: req.GetPrivilege()}
	spec.IsDraft = req.GetIsDraft()

	// 草稿版本原地更新（转正或继续暂存）时沿用草稿版本原有版本号；新增版本记录时未指定版本号则由系统生成
	if req.GetRevisionName() != "" {
		spec.RevisionName = req.GetRevisionName()
	} else if action == draftSaveActionCreateFormal || action == draftSaveActionCreateDraft {
		spec.RevisionName = tools.GenerateRevisionName()
	}

	return &spec
}

// saveConfigTemplateRevision 保存模板版本：草稿版本转正或继续暂存时原地更新草稿版本，不产生新的版本记录；
// 其余场景新增版本记录，新增前先清理历史草稿，保证一个配置模板最多只有一个草稿版本。
func (s *Service) saveConfigTemplateRevision(kt *kit.Kit, tx *gen.QueryTx, action draftSaveAction,
	base *table.TemplateRevision, spec *table.TemplateRevisionSpec) error {

	if err := spec.ValidateCreate(kt, false); err != nil {
		return errf.Errorf(errf.InvalidParameter, "%s", i18n.T(kt, "%s", err.Error()))
	}

	if action == draftSaveActionPromote || action == draftSaveActionUpdateDraft {
		// 原地更新草稿版本（转正或继续暂存），保留原有版本记录、版本号与创建信息
		revision := &table.TemplateRevision{
			ID:         base.ID,
			Spec:       spec,
			Attachment: base.Attachment,
			Revision:   base.Revision,
		}
		if err := s.dao.TemplateRevision().UpdateWithTx(kt, tx, revision); err != nil {
			logs.Errorf("update template revision failed, err: %v, rid: %s", err, kt.Rid)
			if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
				return errf.Errorf(errf.AlreadyExists, "%s",
					i18n.T(kt, "version number %s already exists. Please change it and try again.", spec.RevisionName))
			}
			return errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(kt, "update template revision failed, err: %v", err))
		}

		// 清理历史遗留的重复草稿：正常路径只会有一个草稿，并发暂存过的模板可能残留多条，
		// 转正只更新当前这条，更早的草稿会一直留着并可能被当成编辑态版本。
		if err := s.dao.TemplateRevision().DeleteOtherDraftsWithTx(kt, tx, base.Attachment.BizID,
			base.Attachment.TemplateID, base.ID); err != nil {
			logs.Errorf("delete other draft template revisions failed, err: %v, rid: %s", err, kt.Rid)
			return errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(kt, "delete template revision failed, err: %v", err))
		}
		return nil
	}

	if err := s.dao.TemplateRevision().DeleteDraftForTmplWithTx(kt, tx, base.Attachment.BizID,
		base.Attachment.TemplateID); err != nil {
		logs.Errorf("delete template revision draft failed, err: %v, rid: %s", err, kt.Rid)
		return errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kt, "delete template revision failed, err: %v", err))
	}

	revision := &table.TemplateRevision{
		Spec:       spec,
		Attachment: base.Attachment,
		Revision:   &table.CreatedRevision{Creator: kt.User, CreatedAt: time.Now().UTC()},
	}
	if _, err := s.dao.TemplateRevision().CreateWithTx(kt, tx, revision, true, false); err != nil {
		logs.Errorf("create template revision failed, err: %v, rid: %s", err, kt.Rid)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return errf.Errorf(errf.AlreadyExists, "%s",
				i18n.T(kt, "version number %s already exists. Please change it and try again.", spec.RevisionName))
		}
		return errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(kt, "create template revision failed, err: %v", err))
	}

	return nil
}

// resolveDisplayRevision 确定配置模板详情展示用的版本。
// 展示内容始终以最新的正式版本为准，草稿版本不参与展示与配置下发；
// 模板仅暂存过草稿、尚无正式版本时，退化为展示草稿版本内容，保证详情可用。
// hasDraft 表示模板当前是否存在草稿版本，两者都不存在时返回错误。
func resolveDisplayRevision(draft, formal *table.TemplateRevision) (
	revision *table.TemplateRevision, hasDraft bool, err error) {

	hasDraft = draft != nil
	if formal != nil {
		return formal, hasDraft, nil
	}
	if draft != nil {
		return draft, hasDraft, nil
	}

	return nil, false, errors.New("no template revision to display")
}

// GetConfigTemplate implements pbds.DataServer.
func (s *Service) GetConfigTemplate(ctx context.Context, req *pbds.GetConfigTemplateReq) (*pbds.GetConfigTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 1. 获取配置模板
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by ID failed, err: %v", err))
	}

	// 2. 查询模板文件
	template, err := s.dao.Template().GetByID(grpcKit, req.GetBizId(), configTemplate.Attachment.TemplateID)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get template by ID failed, err: %v", err))
	}

	// 3. 查询草稿版本：草稿版本不参与配置下发，仅用于标识模板当前是否存在未发布的修改
	draft, err := s.dao.TemplateRevision().GetDraftByTemplateID(grpcKit, req.GetBizId(), template.ID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "get draft template revision failed, err: %v", err))
		}
		draft = nil
	}

	// 4. 查询最新正式版本：展示内容以最新的正式版本为准
	formal, formalErr := s.dao.TemplateRevision().GetLatestTemplateRevision(grpcKit, req.GetBizId(), template.ID)
	if formalErr != nil {
		if !errors.Is(formalErr, gorm.ErrRecordNotFound) {
			return nil, errf.Errorf(errf.DBOpFailed, "%s",
				i18n.T(grpcKit, "get latest template revision failed, err: %v", formalErr))
		}
		formal = nil
	}

	revision, hasDraft, rErr := resolveDisplayRevision(draft, formal)
	if rErr != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get latest template revision failed, err: %v", formalErr))
	}

	resp := &pbct.BindTemplate{
		TemplateSpaceName:    constant.CONFIG_DELIVERY,
		TemplateSetName:      constant.DefaultTmplSetName,
		FullPath:             fmt.Sprintf("%s%s", template.Spec.Path, template.Spec.Name),
		TemplateName:         configTemplate.Spec.Name,
		TemplateMemo:         template.Spec.Memo,
		RevisionName:         revision.Spec.RevisionName,
		User:                 revision.Spec.Permission.User,
		UserGroup:            revision.Spec.Permission.UserGroup,
		Privilege:            revision.Spec.Permission.Privilege,
		Sign:                 revision.Spec.ContentSpec.Signature,
		ByteSize:             revision.Spec.ContentSpec.ByteSize,
		Md5:                  revision.Spec.ContentSpec.Md5,
		Charset:              string(revision.Spec.Charset),
		HighlightStyle:       string(configTemplate.Spec.HighlightStyle),
		FileMode:             string(revision.Spec.FileMode),
		CcTemplateProcessIds: configTemplate.Attachment.CcTemplateProcessIDs,
		CcProcessIds:         configTemplate.Attachment.CcProcessIDs,
		// has_draft 表示该配置模板是否存在未发布的草稿版本，供前端提示，不是"这条版本是草稿"
		HasDraft: hasDraft,
	}

	return &pbds.GetConfigTemplateResp{
		BindTemplate: resp,
	}, nil
}

// DeleteConfigTemplate implements pbds.DataServer.
func (s *Service) DeleteConfigTemplate(ctx context.Context, req *pbds.DeleteConfigTemplateReq) (*pbds.DeleteConfigTemplateResp, error) {
	grpcKit := kit.FromGrpcContext(ctx)

	// 1. 获取配置模板
	configTemplate, err := s.dao.ConfigTemplate().GetByID(grpcKit, req.GetBizId(), req.GetConfigTemplateId())
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get config template by ID failed, err: %v", err))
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

	// 2. 删除模板文件
	template, err := s.dao.Template().GetByID(grpcKit, req.GetBizId(), configTemplate.Attachment.TemplateID)
	if err != nil {
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "get template by ID failed, err: %v", err))
	}

	if err = s.dao.Template().DeleteWithTx(grpcKit, tx, template); err != nil {
		logs.Errorf("delete template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "delete template failed, err: %v", err))
	}

	// 3. 删除模板版本
	if err = s.dao.TemplateRevision().DeleteForTmplWithTx(grpcKit, tx, req.GetBizId(), template.ID); err != nil {
		logs.Errorf("delete template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "delete template revision failed, err: %v", err))
	}

	// 4. 从套餐中删除
	if err = s.dao.TemplateSet().DeleteTmplFromAllTmplSetsWithTx(grpcKit, tx, req.GetBizId(), template.ID); err != nil {
		logs.Errorf("delete template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "delete template from all sets failed, err: %v", err))
	}

	// 5. 删除配置模板
	if err = s.dao.ConfigTemplate().DeleteWithTx(grpcKit, tx, configTemplate); err != nil {
		logs.Errorf("delete template failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "delete config template failed, err: %v", err))
	}

	if err := tx.Commit(); err != nil {
		logs.Errorf("commit transaction failed, err: %v, rid: %s", err, grpcKit.Rid)
		return nil, errf.Errorf(errf.DBOpFailed, "%s",
			i18n.T(grpcKit, "commit transaction failed, err: %v", err))
	}
	committed = true

	return &pbds.DeleteConfigTemplateResp{}, nil
}

// validatePath 校验用户提交的 fullPath 是否包含危险字符，防止目录遍历攻击。
// 允许的格式示例：a/b/c, /etc/nginx.conf, C:\Windows\temp, D:/app/conf
// 禁止的格式示例：../etc/passwd, ./foo, ..\windows, 含 \x00
func validatePath(kit *kit.Kit, fullPath string) error {
	if fullPath == "" {
		return errf.Errorf(errf.InvalidParameter, "%s", i18n.T(kit, "path cannot be empty"))
	}

	// 1. 禁止空字节注入
	if strings.Contains(fullPath, "\x00") {
		return errf.Errorf(errf.InvalidParameter, "%s", i18n.T(kit, "path cannot contain null character"))
	}

	// 2. 统一转换为正斜杠并按片段拆分
	// 注意：如果是虚拟路径校验，统一使用正斜杠处理
	checkPath := strings.ReplaceAll(fullPath, `\`, `/`)
	segments := strings.Split(checkPath, "/")

	for _, seg := range segments {
		// 核心修复：拒绝任何等于 "." 或 ".." 的路径片段
		if seg == ".." || seg == "." {
			return errf.Errorf(errf.InvalidParameter, "%s",
				i18n.T(kit, "path contains invalid segment: %s", seg))
		}
	}

	return nil
}

// splitFullPath 将完整路径拆分为目录和文件名，兼容 Windows 和 Unix 风格路径
func splitFullPath(fullPath string) (string, string) {

	// 判断是否为 Windows 风格路径（含盘符 或 反斜杠）
	isWindows := strings.Contains(fullPath, `\`) ||
		(len(fullPath) >= 2 && fullPath[1] == ':')

	if isWindows {
		// 统一用反斜杠处理
		fullPath = strings.ReplaceAll(fullPath, "/", `\`)
		lastIdx := strings.LastIndex(fullPath, `\`)
		if lastIdx == -1 {
			return "", fullPath
		}
		dir := fullPath[:lastIdx+1] // +1 保留末尾的 \
		file := fullPath[lastIdx+1:]
		return dir, file
	}

	// Unix 路径
	dir, file := path.Split(fullPath)
	// path.Split 本身就会保留末尾的 /，无需额外处理
	return dir, file
}
