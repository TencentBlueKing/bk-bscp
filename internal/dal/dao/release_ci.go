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
	"fmt"

	rawgen "gorm.io/gen"
	"gorm.io/gen/field"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/utils"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// ReleasedCI supplies all the released config item related operations.
type ReleasedCI interface {
	// BulkCreateWithTx bulk create released config items with tx.
	BulkCreateWithTx(kit *kit.Kit, tx *gen.QueryTx, items []*table.ReleasedConfigItem) error
	// Get released config item.
	Get(kit *kit.Kit, bizID, appID, releasedID, configItemID uint32) (*table.ReleasedConfigItem, error)
	// GetReleasedLately get released config items lately.
	GetReleasedLately(kit *kit.Kit, bizID, appId uint32) ([]*table.ReleasedConfigItem, error)
	// List released config items with options.
	List(kit *kit.Kit, bizID, appID, releaseID uint32, opt *types.BasePage) (
		[]*table.ReleasedConfigItem, int64, error)
	// ListAll list all released config items in biz.
	ListAll(kit *kit.Kit, bizID uint32) ([]*table.ReleasedConfigItem, error)
	// ListAllByAppID list all released config items by appID.
	ListAllByAppID(kit *kit.Kit, appID, bizID uint32) ([]*table.ReleasedConfigItem, error)
	// ListAllByAppIDs batch list released config items by appIDs.
	ListAllByAppIDs(kit *kit.Kit, appIDs []uint32, bizID uint32) ([]*table.ReleasedConfigItem, error)
	// ListAllByReleaseIDs batch list released config items by releaseIDs.
	ListAllByReleaseIDs(kit *kit.Kit, releasedIDs []uint32, bizID uint32) ([]*table.ReleasedConfigItem, error)
	// BatchDeleteByReleaseIDWithTx batch delete by release id with transaction.
	BatchDeleteByReleaseIDWithTx(kit *kit.Kit, tx *gen.QueryTx, bizID, appID, releaseID uint32) error
	// ListAllCISigns lists all released non-template ci signatures of one biz, and only belongs to existing apps
	ListAllCISigns(kit *kit.Kit, bizID uint32) ([]string, error)
	// CheckSignExists 检查摘要是否命中该服务已发布配置项的渲染摘要或原文摘要。
	CheckSignExists(kit *kit.Kit, bizID, appID uint32, sign string) (bool, error)
}

var _ ReleasedCI = new(releasedCIDao)

type releasedCIDao struct {
	genQ     *gen.Query
	idGen    IDGenInterface
	auditDao AuditDao
}

// BulkCreateWithTx bulk create released config items.
func (dao *releasedCIDao) BulkCreateWithTx(kit *kit.Kit, tx *gen.QueryTx, items []*table.ReleasedConfigItem) error {
	if len(items) == 0 {
		return nil
	}

	// validate released config item field.
	for _, item := range items {
		if err := item.Validate(kit); err != nil {
			return err
		}
	}

	// generate released config items id.
	ids, err := dao.idGen.Batch(kit, table.ReleasedConfigItemTable, len(items))
	if err != nil {
		return err
	}

	start := 0
	for _, item := range items {
		item.ID = ids[start]
		start++
	}
	batchSize := 100

	q := tx.ReleasedConfigItem.WithContext(kit.Ctx)
	if err := q.CreateInBatches(items, batchSize); err != nil {
		return fmt.Errorf("create released config items in batch failed, err: %v", err)
	}

	return nil
}

// Get released config item.
func (dao *releasedCIDao) Get(kit *kit.Kit, bizID, appID, releaseID, configItemID uint32) (*table.ReleasedConfigItem,
	error) {
	m := dao.genQ.ReleasedConfigItem
	return m.WithContext(kit.Ctx).Where(
		m.BizID.Eq(bizID), m.AppID.Eq(appID), m.ReleaseID.Eq(releaseID), m.ConfigItemID.Eq(configItemID)).Take()
}

// List released config items with options.
func (dao *releasedCIDao) List(kit *kit.Kit, bizID, appID, releaseID uint32, opt *types.BasePage) (
	[]*table.ReleasedConfigItem, int64, error) {
	m := dao.genQ.ReleasedConfigItem
	q := dao.genQ.ReleasedConfigItem.WithContext(kit.Ctx)

	var conds []rawgen.Condition
	conds = dao.handleSearch(conds, opt.Search.AsMap())

	d := q.Where(m.BizID.Eq(bizID), m.AppID.Eq(appID), m.ReleaseID.Eq(releaseID), m.ConfigItemID.Neq(0)).
		Where(conds...)
	if opt.All {
		result, err := d.Find()
		if err != nil {
			return nil, 0, err
		}
		return result, int64(len(result)), err
	}

	return d.FindByPage(opt.Offset(), opt.LimitInt())
}

// 支持配置文件名、描述、更新人、创建人搜索
func (dao *releasedCIDao) handleSearch(conds []rawgen.Condition, search map[string]any) []rawgen.Condition {
	if len(search) == 0 {
		return conds
	}
	m := dao.genQ.ReleasedConfigItem

	if search["path_name"] != nil {
		pathName, _ := search["path_name"].(string)
		conds = append(conds, utils.RawCond(`CASE WHEN RIGHT(path, 1) = '/' THEN CONCAT(path,name)
			 ELSE CONCAT_WS('/', path, name) END LIKE ?`, "%"+pathName+"%"))
	}

	if search["memo"] != nil {
		memo, _ := search["memo"].(string)
		conds = append(conds, m.Memo.Like("%"+memo+"%"))
	}

	if search["creator"] != nil {
		creator, _ := search["creator"].(string)
		conds = append(conds, m.Creator.Like("%"+creator+"%"))
	}

	if search["reviser"] != nil {
		reviser, _ := search["reviser"].(string)
		conds = append(conds, m.Reviser.Like("%"+reviser+"%"))
	}

	return conds
}

// ListAll list all released config items in biz.
func (dao *releasedCIDao) ListAll(kit *kit.Kit, bizID uint32) ([]*table.ReleasedConfigItem, error) {
	if bizID == 0 {
		return nil, errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}

	m := dao.genQ.ReleasedConfigItem
	return m.WithContext(kit.Ctx).Where(m.BizID.Eq(bizID)).Find()
}

// ListAll list all released config items in biz.
func (dao *releasedCIDao) ListAllByAppID(kit *kit.Kit, appID, bizID uint32) ([]*table.ReleasedConfigItem, error) {
	if bizID == 0 {
		return nil, errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}

	m := dao.genQ.ReleasedConfigItem
	return m.WithContext(kit.Ctx).Where(m.AppID.Eq(appID), m.BizID.Eq(bizID)).Find()
}

// ListAllByAppIDs list all released config items by appIDs.
func (dao *releasedCIDao) ListAllByAppIDs(kit *kit.Kit,
	appIDs []uint32, bizID uint32) ([]*table.ReleasedConfigItem, error) {
	if bizID == 0 {
		return nil, errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}

	m := dao.genQ.ReleasedConfigItem
	return m.WithContext(kit.Ctx).Where(m.AppID.In(appIDs...), m.BizID.Eq(bizID)).Find()
}

// ListAllByReleaseIDs list all released config items by releaseIDs.
func (dao *releasedCIDao) ListAllByReleaseIDs(kit *kit.Kit,
	releaseIDs []uint32, bizID uint32) ([]*table.ReleasedConfigItem, error) {
	if bizID == 0 {
		return nil, errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}
	m := dao.genQ.ReleasedConfigItem
	return m.WithContext(kit.Ctx).Where(m.ReleaseID.In(releaseIDs...), m.BizID.Eq(bizID)).Find()
}

// GetReleasedLately get released config items lately.
func (dao *releasedCIDao) GetReleasedLately(kit *kit.Kit, bizID, appId uint32) ([]*table.ReleasedConfigItem, error) {
	if bizID == 0 {
		return nil, errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}

	m := dao.genQ.ReleasedConfigItem
	q := dao.genQ.ReleasedConfigItem.WithContext(kit.Ctx)

	// m.ConfigItemID.Neq(0) means not to match template config items
	query := q.Where(m.BizID.Eq(bizID), m.AppID.Eq(appId), m.ConfigItemID.Neq(0))
	subQuery := q.Where(m.BizID.Eq(bizID), m.AppID.Eq(appId)).Order(m.ReleaseID.Desc()).Limit(1).Select(m.ReleaseID)
	return query.Where(q.Columns(m.ReleaseID).Eq(subQuery)).Find()
}

// BatchDeleteByReleaseIDWithTx batch delete by release id with transaction.
func (dao *releasedCIDao) BatchDeleteByReleaseIDWithTx(kit *kit.Kit, tx *gen.QueryTx,
	bizID, appID, releaseID uint32) error {
	if bizID == 0 {
		return errf.New(errf.InvalidParameter, "biz_id can not be 0")
	}
	if appID == 0 {
		return errf.New(errf.InvalidParameter, "app_id can not be 0")
	}
	if releaseID == 0 {
		return errf.New(errf.InvalidParameter, "release_id can not be 0")
	}

	m := tx.ReleasedConfigItem
	_, err := m.WithContext(kit.Ctx).Where(m.BizID.Eq(bizID), m.AppID.Eq(appID), m.ReleaseID.Eq(releaseID)).Delete()
	return err
}

// ListAllCISigns lists all released non-template ci signatures of one biz, and only belongs to existing apps
func (dao *releasedCIDao) ListAllCISigns(kit *kit.Kit, bizID uint32) ([]string, error) {
	am := dao.genQ.App
	aq := dao.genQ.App.WithContext(kit.Ctx)
	var appIDs []uint32
	if err := aq.Select(am.ID.Distinct()).
		Where(am.BizID.Eq(bizID)).
		Pluck(am.ID, &appIDs); err != nil {
		return nil, err
	}

	m := dao.genQ.ReleasedConfigItem
	q := dao.genQ.ReleasedConfigItem.WithContext(kit.Ctx)
	var signs []string
	if err := q.Select(m.Signature.Distinct()).
		Where(m.BizID.Eq(bizID), m.AppID.In(appIDs...)).
		Pluck(m.Signature, &signs); err != nil {
		return nil, err
	}

	return signs, nil
}

// CheckSignExists 检查摘要是否命中该服务已发布配置项的渲染摘要或原文摘要。
func (dao *releasedCIDao) CheckSignExists(kit *kit.Kit, bizID, appID uint32, sign string) (bool, error) {
	if bizID == 0 || appID == 0 || sign == "" {
		return false, nil
	}

	m := dao.genQ.ReleasedConfigItem
	matches, err := m.WithContext(kit.Ctx).Select(m.ID).
		Where(m.BizID.Eq(bizID), m.AppID.Eq(appID),
			field.Or(m.Signature.Eq(sign), m.OriginSignature.Eq(sign))).
		Limit(1).Find()
	if err != nil {
		return false, err
	}
	return len(matches) > 0, nil
}
