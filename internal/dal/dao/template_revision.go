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

package dao

import (
	"errors"
	"fmt"
	"path"

	rawgen "gorm.io/gen"
	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/enumor"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// TemplateRevision supplies all the template revision related operations.
type TemplateRevision interface {
	// CheckSignExists 检查模板空间内任一版本是否引用该摘要。
	CheckSignExists(kit *kit.Kit, bizID, spaceID uint32, sign string) (bool, error)

	// Create one template revision instance.
	Create(kit *kit.Kit, templateRevision *table.TemplateRevision) (uint32, error)
	// CreateWithTx create one template revision instance with transaction.
	CreateWithTx(kit *kit.Kit, tx *gen.QueryTx, template *table.TemplateRevision, needAudit, validatePath bool) (uint32, error)
	// List templates with options.
	List(kit *kit.Kit, bizID, templateID uint32, opt *types.BasePage) ([]*table.TemplateRevision,
		int64, error)
	// Delete one template revision instance.
	Delete(kit *kit.Kit, templateRevision *table.TemplateRevision) error
	// GetByUniqueKey get template revision by unique key.
	GetByUniqueKey(kit *kit.Kit, bizID, templateID uint32, revisionName string) (*table.TemplateRevision, error)
	// ListByIDs list template revisions by template revision ids.
	ListByIDs(kit *kit.Kit, bizID uint32, ids []uint32) ([]*table.TemplateRevision, error)
	// ListByIDsWithTx list template revisions by template revision ids with transaction.
	ListByIDsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID uint32, ids []uint32) ([]*table.TemplateRevision, error)
	// ListByTemplateIDs list template revisions by template ids.
	ListByTemplateIDs(kit *kit.Kit, bizID uint32, templateIDs []uint32) ([]*table.TemplateRevision, error)
	// ListByTemplateIDsWithTx list template revisions by template ids with transaction.
	ListByTemplateIDsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID uint32, templateIDs []uint32) (
		[]*table.TemplateRevision, error)
	// DeleteForTmplWithTx delete template revision for one template with transaction.
	DeleteForTmplWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) error
	// BatchCreateWithTx batch create template revisions instances with transaction.
	BatchCreateWithTx(kit *kit.Kit, tx *gen.QueryTx, revisions []*table.TemplateRevision) error
	// ListLatestRevisionsGroupByTemplateIds Lists the latest version groups by template ids, drafts are excluded.
	ListLatestRevisionsGroupByTemplateIds(kit *kit.Kit, templateIDs []uint32) ([]*table.TemplateRevision, error)
	// GetLatestTemplateRevision get latest formal template revision, the draft revision is excluded.
	GetLatestTemplateRevision(kit *kit.Kit, bizID, templateID uint32) (*table.TemplateRevision, error)
	// GetDraftByTemplateID get the draft revision of one template, gorm.ErrRecordNotFound is returned if not exist.
	GetDraftByTemplateID(kit *kit.Kit, bizID, templateID uint32) (*table.TemplateRevision, error)
	// GetDraftByTemplateIDWithTx get the draft revision of one template with transaction.
	GetDraftByTemplateIDWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) (*table.TemplateRevision, error)
	// ListDraftsByTemplateIDs list the draft revisions of the given templates.
	ListDraftsByTemplateIDs(kit *kit.Kit, bizID uint32, templateIDs []uint32) ([]*table.TemplateRevision, error)
	// UpdateWithTx update one template revision instance in place with transaction.
	UpdateWithTx(kit *kit.Kit, tx *gen.QueryTx, revision *table.TemplateRevision) error
	// DeleteDraftForTmplWithTx delete the draft revision of one template with transaction.
	DeleteDraftForTmplWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) error
	// DeleteOtherDraftsWithTx delete the draft revisions of one template except the keep revision id with transaction.
	DeleteOtherDraftsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID, keepID uint32) error
	// GetTemplateRevisionById get template revision by id.
	GetTemplateRevisionById(kit *kit.Kit, bizID, id uint32) (*table.TemplateRevision, error)
	// ListLatestGroupByTemplateIdsWithTx Lists the latest version groups by template ids with transaction.
	ListLatestGroupByTemplateIdsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID uint32,
		templateIDs []uint32) ([]*table.TemplateRevision, error)
	// ListAllCISigns lists all template ci of one biz, no need care about apps for the unbound template ci
	ListAllCISigns(kit *kit.Kit, bizID uint32) ([]string, error)
}

var _ TemplateRevision = new(templateRevisionDao)

type templateRevisionDao struct {
	genQ     *gen.Query
	idGen    IDGenInterface
	auditDao AuditDao
}

// ListLatestGroupByTemplateIdsWithTx Lists the latest version groups by template ids with transaction,
// drafts are excluded.
func (dao *templateRevisionDao) ListLatestGroupByTemplateIdsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID uint32,
	templateIDs []uint32) ([]*table.TemplateRevision, error) {

	m := dao.genQ.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	// 根据templateIDs获取一列最大 templateRevisionIDs
	// 再通过最大 templateRevisionIDs 获取 templateRevision 数据
	var templateRevisionIDs []struct{ Id uint32 }
	if err := q.Select(m.ID.Max().As("id")).
		Where(m.BizID.Eq(bizID), m.TemplateID.In(templateIDs...), m.IsDraft.Is(false)).
		Group(m.TemplateID).
		Scan(&templateRevisionIDs); err != nil {
		return nil, err
	}
	ids := []uint32{}
	for _, item := range templateRevisionIDs {
		ids = append(ids, item.Id)
	}
	find, err := q.Where(m.ID.In(ids...)).Find()
	if err != nil {
		return nil, err
	}
	return find, nil
}

// GetTemplateRevisionById get template revision by id.
func (dao *templateRevisionDao) GetTemplateRevisionById(kit *kit.Kit, bizID uint32, id uint32) (
	*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.ID.Eq(id)).Take()
}

// GetLatestTemplateRevision get latest formal template revision, the draft revision is excluded.
func (dao *templateRevisionDao) GetLatestTemplateRevision(kit *kit.Kit, bizID uint32, templateID uint32) (
	*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID), m.IsDraft.Is(false)).
		Order(m.ID.Desc()).Take()
}

// GetDraftByTemplateID get the draft revision of one template.
// 一个配置模板最多只存在一个草稿版本，不存在草稿时返回 gorm.ErrRecordNotFound。
func (dao *templateRevisionDao) GetDraftByTemplateID(kit *kit.Kit, bizID, templateID uint32) (
	*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID), m.IsDraft.Is(true)).
		Order(m.ID.Desc()).Take()
}

// GetDraftByTemplateIDWithTx get the draft revision of one template with transaction.
// 用于在事务内（对模板行加锁后）重新确认草稿版本，避免并发暂存产生多条草稿。
func (dao *templateRevisionDao) GetDraftByTemplateIDWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) (
	*table.TemplateRevision, error) {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID), m.IsDraft.Is(true)).
		Order(m.ID.Desc()).Take()
}

// ListDraftsByTemplateIDs list the draft revisions of the given templates.
// 用于列表场景批量标记配置模板当前是否存在草稿版本。
func (dao *templateRevisionDao) ListDraftsByTemplateIDs(kit *kit.Kit, bizID uint32, templateIDs []uint32) (
	[]*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.In(templateIDs...), m.IsDraft.Is(true)).Find()
}

// UpdateWithTx update one template revision instance in place with transaction.
// 原地更新已存在的版本记录，用于草稿版本转正，不产生新的版本记录。
func (dao *templateRevisionDao) UpdateWithTx(kit *kit.Kit, tx *gen.QueryTx, g *table.TemplateRevision) error {
	if g == nil {
		return errors.New("template revision is nil")
	}

	if g.ID == 0 || g.Spec == nil || g.Attachment == nil {
		return errors.New("template revision id, spec and attachment should be set")
	}

	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)

	ts := tx.TemplateSpace
	tsRecord, err := tx.TemplateSpace.WithContext(kit.Ctx).Where(ts.ID.Eq(g.Attachment.TemplateSpaceID)).Take()
	if err != nil {
		return err
	}

	ad := dao.auditDao.Decorator(kit, g.Attachment.BizID, &table.AuditField{
		ResourceInstance: fmt.Sprintf(constant.TemplateSpaceName+constant.ResSeparator+constant.TemplateRevision+
			constant.ResSeparator+constant.TemplateAbsolutePath, tsRecord.Spec.Name, g.Spec.RevisionName,
			path.Join(g.Spec.Path, g.Spec.Name)),
		Status: enumor.Success,
		Detail: g.Spec.RevisionMemo,
	}).PrepareUpdate(g)
	if err = ad.Do(tx.Query); err != nil {
		return err
	}

	// 显式指定需要更新的列，确保 is_draft 等零值字段（如草稿转正时的 false）也能被正确写入
	if _, err = q.Select(m.RevisionName, m.RevisionMemo, m.Name, m.Path, m.FileType, m.FileMode,
		m.User, m.UserGroup, m.Privilege, m.Signature, m.ByteSize, m.Md5, m.Charset, m.ConfigTemplateName,
		m.IsDraft).
		Where(m.BizID.Eq(g.Attachment.BizID), m.ID.Eq(g.ID)).Updates(g); err != nil {
		return err
	}

	return nil
}

// DeleteDraftForTmplWithTx delete the draft revision of one template with transaction.
// 一个配置模板最多只保留一个草稿版本，保存版本前先清理已有草稿。
func (dao *templateRevisionDao) DeleteDraftForTmplWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) error {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	if _, err := q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID), m.IsDraft.Is(true)).Delete(); err != nil {
		return err
	}
	return nil
}

// DeleteOtherDraftsWithTx delete the draft revisions of one template except the keep revision id with transaction.
// 历史遗留的重复草稿（并发暂存产生）在本次保存时一并清理，保证一个配置模板最多一个草稿版本。
func (dao *templateRevisionDao) DeleteOtherDraftsWithTx(
	kit *kit.Kit, tx *gen.QueryTx, bizID, templateID, keepID uint32) error {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	if _, err := q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID), m.IsDraft.Is(true),
		m.ID.Neq(keepID)).Delete(); err != nil {
		return err
	}
	return nil
}

// Create one template revision instance.
func (dao *templateRevisionDao) Create(kit *kit.Kit, g *table.TemplateRevision) (uint32, error) {
	if err := g.ValidateCreate(kit, true); err != nil {
		return 0, err
	}

	if err := dao.validateAttachmentExist(kit, g.Attachment); err != nil {
		return 0, err
	}

	// generate a TemplateRevision id and update to TemplateRevision.
	id, err := dao.idGen.One(kit, table.Name(g.TableName()))
	if err != nil {
		return 0, err
	}
	g.ID = id

	ts := dao.genQ.TemplateSpace
	tsCtx := dao.genQ.TemplateSpace.WithContext(kit.Ctx)
	tsRecord, err := tsCtx.Where(ts.ID.Eq(g.Attachment.TemplateSpaceID)).Take()
	if err != nil {
		return 0, err
	}

	ad := dao.auditDao.Decorator(kit, g.Attachment.BizID, &table.AuditField{
		ResourceInstance: fmt.Sprintf(constant.TemplateSpaceName+constant.ResSeparator+constant.TemplateRevision+
			constant.ResSeparator+constant.TemplateAbsolutePath, tsRecord.Spec.Name, g.Spec.RevisionName,
			path.Join(g.Spec.Path, g.Spec.Name)),
		Status: enumor.Success,
		Detail: g.Spec.RevisionMemo,
	}).PrepareCreate(g)

	// 多个使用事务处理
	createTx := func(tx *gen.Query) error {
		q := tx.TemplateRevision.WithContext(kit.Ctx)
		if err := q.Create(g); err != nil {
			return err
		}

		if err := ad.Do(tx); err != nil {
			return err
		}

		return nil
	}
	if err := dao.genQ.Transaction(createTx); err != nil {
		return 0, err
	}

	return g.ID, nil
}

// CreateWithTx create one template revision instance with transaction.
func (dao *templateRevisionDao) CreateWithTx(
	kit *kit.Kit, tx *gen.QueryTx, g *table.TemplateRevision, needAudit, validatePath bool) (uint32, error) {
	if err := g.ValidateCreate(kit, validatePath); err != nil {
		return 0, err
	}

	// generate a TemplateRevision id and update to TemplateRevision.
	id, err := dao.idGen.One(kit, table.Name(g.TableName()))
	if err != nil {
		return 0, err
	}
	g.ID = id

	q := tx.TemplateRevision.WithContext(kit.Ctx)
	if err = q.Create(g); err != nil {
		return 0, err
	}

	ts := tx.TemplateSpace
	tsCtx := tx.TemplateSpace.WithContext(kit.Ctx)
	tsRecord, err := tsCtx.Where(ts.ID.Eq(g.Attachment.TemplateSpaceID)).Take()
	if err != nil {
		return 0, err
	}

	if !needAudit {
		return g.ID, nil
	}
	ad := dao.auditDao.Decorator(kit, g.Attachment.BizID, &table.AuditField{
		ResourceInstance: fmt.Sprintf(constant.TemplateSpaceName+constant.ResSeparator+constant.TemplateRevision+
			constant.ResSeparator+constant.TemplateAbsolutePath, tsRecord.Spec.Name, g.Spec.RevisionName,
			path.Join(g.Spec.Path, g.Spec.Name)),
		Status: enumor.Success,
		Detail: g.Spec.RevisionMemo,
	}).PrepareCreate(g)
	if err := ad.Do(tx.Query); err != nil {
		return 0, err
	}

	return g.ID, nil
}

// List template revisions with options.
func (dao *templateRevisionDao) List(kit *kit.Kit, bizID, templateID uint32, opt *types.BasePage) (
	[]*table.TemplateRevision, int64, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)

	var conds []rawgen.Condition
	// add search condition
	conds = dao.handleSearch(conds, opt.Search.AsMap())

	d := q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID)).Where(conds...).Order(m.ID.Desc())
	if opt.All {
		result, err := d.Find()
		if err != nil {
			return nil, 0, err
		}
		return result, int64(len(result)), err
	}

	return d.FindByPage(opt.Offset(), opt.LimitInt())
}

// 支持版本号、版本说明、创建人搜索
func (dao *templateRevisionDao) handleSearch(conds []rawgen.Condition, search map[string]any) []rawgen.Condition {
	if len(search) == 0 {
		return conds
	}
	m := dao.genQ.TemplateRevision

	if search["revision_name"] != nil {
		revisionName, _ := search["revision_name"].(string)
		conds = append(conds, m.RevisionName.Like("%"+revisionName+"%"))
	}

	if search["revision_memo"] != nil {
		revisionMemo, _ := search["revision_memo"].(string)
		conds = append(conds, m.RevisionMemo.Like("%"+revisionMemo+"%"))
	}

	if search["creator"] != nil {
		creator, _ := search["creator"].(string)
		conds = append(conds, m.Creator.Like("%"+creator+"%"))
	}

	return conds
}

// Delete one template revision instance.
func (dao *templateRevisionDao) Delete(kit *kit.Kit, g *table.TemplateRevision) error {
	// 参数校验
	if err := g.ValidateDelete(); err != nil {
		return err
	}

	// 删除操作, 获取当前记录做审计
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	oldOne, err := q.Where(m.ID.Eq(g.ID), m.BizID.Eq(g.Attachment.BizID)).Take()
	if err != nil {
		return err
	}
	ts := dao.genQ.TemplateSpace
	tsCtx := dao.genQ.TemplateSpace.WithContext(kit.Ctx)
	tsRecord, err := tsCtx.Where(ts.ID.Eq(g.Attachment.TemplateSpaceID)).Take()
	if err != nil {
		return err
	}

	ad := dao.auditDao.Decorator(kit, g.Attachment.BizID, &table.AuditField{
		ResourceInstance: fmt.Sprintf(constant.TemplateSpaceName+constant.ResSeparator+constant.TemplateRevision+
			constant.ResSeparator+constant.TemplateAbsolutePath, tsRecord.Spec.Name, oldOne.Spec.RevisionName,
			path.Join(oldOne.Spec.Path, oldOne.Spec.Name)),
		Status: enumor.Success,
		Detail: oldOne.Spec.RevisionMemo,
	}).PrepareDelete(oldOne)

	// 多个使用事务处理
	deleteTx := func(tx *gen.Query) error {
		q = tx.TemplateRevision.WithContext(kit.Ctx)
		if _, err := q.Where(m.BizID.Eq(g.Attachment.BizID)).Delete(g); err != nil {
			return err
		}

		if err := ad.Do(tx); err != nil {
			return err
		}
		return nil
	}
	if err := dao.genQ.Transaction(deleteTx); err != nil {
		return err
	}

	return nil
}

// GetByUniqueKey get template revision by unique key
func (dao *templateRevisionDao) GetByUniqueKey(kit *kit.Kit, bizID, templateID uint32, revisionName string) (
	*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)

	return q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID),
		m.RevisionName.Eq(revisionName)).Take()
}

// ListByIDs list template revisions by template revision ids.
func (dao *templateRevisionDao) ListByIDs(kit *kit.Kit, bizID uint32, ids []uint32) (
	[]*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.ID.In(ids...)).Find()
}

// ListByIDsWithTx list template revisions by template revision ids with transaction.
func (dao *templateRevisionDao) ListByIDsWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID uint32, ids []uint32) (
	[]*table.TemplateRevision, error) {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.ID.In(ids...)).Find()
}

// ListByTemplateIDs list template revisions by template ids.
func (dao *templateRevisionDao) ListByTemplateIDs(kit *kit.Kit, bizID uint32, templateIDs []uint32) (
	[]*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.In(templateIDs...)).Order(m.ID.Desc()).Find()
}

// ListByTemplateIDsWithTx list template revisions by template ids with transaction.
func (dao *templateRevisionDao) ListByTemplateIDsWithTx(
	kit *kit.Kit, tx *gen.QueryTx, bizID uint32, templateIDs []uint32) ([]*table.TemplateRevision, error) {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	return q.Where(m.BizID.Eq(bizID), m.TemplateID.In(templateIDs...)).Order(m.ID.Desc()).Find()
}

// DeleteForTmplWithTx delete template revision for one template with transaction.
func (dao *templateRevisionDao) DeleteForTmplWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, templateID uint32) error {
	m := tx.TemplateRevision
	q := tx.TemplateRevision.WithContext(kit.Ctx)
	if _, err := q.Where(m.BizID.Eq(bizID), m.TemplateID.Eq(templateID)).Delete(); err != nil {
		return err
	}
	return nil
}

// validateAttachmentExist validate if attachment resource exists before operating template revision
func (dao *templateRevisionDao) validateAttachmentExist(kit *kit.Kit, am *table.TemplateRevisionAttachment) error {
	m := dao.genQ.Template
	q := dao.genQ.Template.WithContext(kit.Ctx)

	if _, err := q.Where(m.BizID.Eq(am.BizID), m.ID.Eq(am.TemplateID)).Take(); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("template revision attached template %d is not exist", am.TemplateID)
		}
		return fmt.Errorf("get template revision attached template failed, err: %v", err)
	}

	return nil
}

// BatchCreateWithTx batch create template revision instances with transaction.
func (dao *templateRevisionDao) BatchCreateWithTx(kit *kit.Kit, tx *gen.QueryTx,
	revisions []*table.TemplateRevision) error {
	if len(revisions) == 0 {
		return nil
	}
	ids, err := dao.idGen.Batch(kit, table.TemplateRevisionsTable, len(revisions))
	if err != nil {
		return err
	}
	for i, item := range revisions {
		if err := item.ValidateCreate(kit, true); err != nil {
			return err
		}
		item.ID = ids[i]
	}
	return tx.Query.TemplateRevision.WithContext(kit.Ctx).CreateInBatches(revisions, 200)
}

// ListLatestRevisionsGroupByTemplateIds Lists the latest version groups by template ids, drafts are excluded.
func (dao *templateRevisionDao) ListLatestRevisionsGroupByTemplateIds(kit *kit.Kit,
	templateIDs []uint32) ([]*table.TemplateRevision, error) {
	m := dao.genQ.TemplateRevision
	// 根据templateIDs获取一列最大 templateRevisionIDs
	// 再通过最大 templateRevisionIDs 获取 templateRevision 数据
	var templateRevisionIDs []struct{ Id uint32 }
	if err := m.WithContext(kit.Ctx).Select(m.ID.Max().As("id")).Where(m.TemplateID.In(templateIDs...),
		m.IsDraft.Is(false)).
		Group(m.TemplateID).
		Scan(&templateRevisionIDs); err != nil {
		return nil, err
	}
	ids := []uint32{}
	for _, item := range templateRevisionIDs {
		ids = append(ids, item.Id)
	}
	find, err := m.WithContext(kit.Ctx).Where(m.ID.In(ids...)).Find()
	if err != nil {
		return nil, err
	}
	return find, nil
}

// ListAllCISigns lists all template ci of one biz, no need care about apps for the unbound template ci
func (dao *templateRevisionDao) ListAllCISigns(kit *kit.Kit, bizID uint32) ([]string, error) {
	m := dao.genQ.TemplateRevision
	q := dao.genQ.TemplateRevision.WithContext(kit.Ctx)
	var signs []string
	if err := q.Select(m.Signature.Distinct()).
		Where(m.BizID.Eq(bizID)).
		Pluck(m.Signature, &signs); err != nil {
		return nil, err
	}

	return signs, nil
}

// CheckSignExists 同时覆盖当前版本和历史版本。
func (dao *templateRevisionDao) CheckSignExists(kt *kit.Kit, bizID, spaceID uint32, sign string) (bool, error) {
	if bizID == 0 || spaceID == 0 || sign == "" {
		return false, nil
	}
	m := dao.genQ.TemplateRevision
	matches, err := m.WithContext(kt.Ctx).Select(m.ID).
		Where(m.BizID.Eq(bizID), m.TemplateSpaceID.Eq(spaceID), m.Signature.Eq(sign)).
		Limit(1).Find()
	if err != nil {
		return false, err
	}
	return len(matches) > 0, nil
}
