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

// Package kit NOTES
package kit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/metadata"
	"k8s.io/klog/v2"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/uuid"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
)

// New initial a kit with rid and context.
func New() *Kit {
	rid := uuid.UUID()
	return &Kit{
		Rid: rid,
		Ctx: context.WithValue(context.TODO(), constant.RidKey, rid), //nolint
	}
}

// NewWithTenant creates a Kit pre-populated with the given TenantID and
// a context that already carries the tenant metadata (via InternalRpcCtx).
func NewWithTenant(tenantID string) *Kit {
	kt := New()
	kt.TenantID = tenantID
	kt.Ctx = kt.InternalRpcCtx()
	return kt
}

var (
	lowRidKey         = strings.ToLower(constant.RidKey)
	lowLangKey        = strings.ToLower(constant.LangKey)
	lowUserKey        = strings.ToLower(constant.UserKey)
	lowTenantKey      = strings.ToLower(constant.BkTenantID)
	lowbkTokenKey     = strings.ToLower(constant.BkToken)
	lowACKey          = strings.ToLower(constant.AppCodeKey)
	lowSpaceIDKey     = strings.ToLower(constant.SpaceIDKey)
	lowSpaceTypeIDKey = strings.ToLower(constant.SpaceTypeIDKey)
	lowBizIDKey       = strings.ToLower(constant.BizIDKey)
	lowProjectIDKey   = strings.ToLower(constant.ProjectIDKey)
	lowEnvKey         = strings.ToLower(constant.EnvIDKey)
	lowAppIDKey       = strings.ToLower(constant.AppIDKey)
	lowOperateWayKey  = strings.ToLower(constant.OperateWayKey)
)

// FromGrpcContext used only to obtain Kit through grpc context.
func FromGrpcContext(ctx context.Context) *Kit {
	kit := &Kit{
		Ctx: ctx,
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		klog.Errorf("get rpc ctx failed, will ignore")
	}

	if ctxRid, ok := ctx.Value(constant.RidKey).(string); ok && ctxRid != "" { //nolint:staticcheck
		kit.Rid = ctxRid
	} else {
		rid := md[lowRidKey]
		if len(rid) != 0 {
			kit.Rid = rid[0]
		} else {
			kit.Rid = "bscp-" + uuid.UUID()
		}
	}

	lang := md[lowLangKey]
	if len(lang) != 0 {
		kit.Lang = lang[0]
	} else {
		kit.Lang = constant.DefaultLanguage
	}

	user := md[lowUserKey]
	if len(user) != 0 {
		kit.User = user[0]
	}

	tenantID := md[lowTenantKey]
	if len(tenantID) != 0 {
		kit.TenantID = tenantID[0]
	}

	bkToken := md[lowbkTokenKey]
	if len(bkToken) != 0 {
		kit.BkToken = bkToken[0]
	}

	appCode := md[lowACKey]
	if len(appCode) != 0 {
		kit.AppCode = appCode[0]
	}

	spaceID := md[lowSpaceIDKey]
	if len(spaceID) != 0 {
		kit.SpaceID = spaceID[0]
	}

	spaceTypeID := md[lowSpaceTypeIDKey]
	if len(spaceTypeID) != 0 {
		kit.SpaceTypeID = spaceTypeID[0]
	}

	bizIDs := md[lowBizIDKey]
	if len(bizIDs) != 0 {
		bizID, err := strconv.ParseUint(bizIDs[0], 10, 32)
		if err != nil {
			klog.ErrorS(err, "parse lowBizID %s", bizIDs[0])
		} else {
			kit.BizID = uint32(bizID)
		}
	}
	appIDs := md[lowAppIDKey]
	if len(appIDs) != 0 {
		appID, err := strconv.ParseUint(appIDs[0], 10, 32)
		if err != nil {
			klog.ErrorS(err, "parse lowBizID %s", appIDs[0])
		} else {
			kit.AppID = uint32(appID)
		}
	}

	projectIDs := md[lowProjectIDKey]
	if len(projectIDs) != 0 {
		projectID, err := strconv.ParseUint(projectIDs[0], 10, 32)
		if err != nil {
			klog.ErrorS(err, "parse lowProjectID %s", projectIDs[0])
		} else {
			kit.ProjectID = uint32(projectID)
		}
	}

	envIDs := md[lowEnvKey]
	if len(envIDs) != 0 {
		envID, err := strconv.ParseUint(envIDs[0], 10, 32)
		if err != nil {
			klog.ErrorS(err, "parse lowEnvID %s", envIDs[0])
		} else {
			kit.EnvID = uint32(envID)
		}
	}

	operateWay := md[lowOperateWayKey]
	if len(operateWay) != 0 {
		kit.OperateWay = operateWay[0]
	}

	// set bizID in feedserver middleware
	ctxBizID, ok := ctx.Value(constant.BizIDKey).(uint32)
	if ok && ctxBizID != 0 {
		kit.BizID = ctxBizID
	}

	kit.Ctx = context.WithValue(kit.Ctx, constant.RidKey, kit.Rid) //nolint

	// Note: need to add supplier id and authorization field.
	return kit
}

// User 用户信息
type User struct {
	Username  string `json:"username"`
	AvatarUrl string `json:"avatar_url"`
	TenantID  string `json:"tenant_id"`
	TimeZone  string `json:"time_zone"`
}

// Kit defines the basic metadata info within a task.
type Kit struct {
	// Ctx is request context.
	Ctx context.Context

	// User's name.
	User string

	// TenantID is user's tenant id.
	TenantID string

	// TimeZone is user's timezone.
	TimeZone string

	// BkToken is user's token.
	BkToken string

	// Rid is request id.
	Rid string

	// Lang is request language
	Lang string

	// OperateWay is request from web header, only for audit display.
	// NOTE: it is set by the caller and may be empty, never use it to decide whether a call is internal.
	OperateWay string

	// AppCode is app code.
	AppCode     string
	AppID       uint32 // 对应的应用ID
	BizID       uint32 // 对应的业务ID
	SpaceID     string // 应用对应的SpaceID
	SpaceTypeID string // 应用对应的SpaceTypeID
	TmplSpaceID uint32 // 配置模版对应的TemplateSpaceID
	ProjectID   uint32 // 项目ID
	EnvID       uint32 // 环境ID
}

// Clone clones a Kit
func (c *Kit) Clone() *Kit {
	return &Kit{
		Ctx:         c.Ctx,
		User:        c.User,
		TenantID:    c.TenantID,
		TimeZone:    c.TimeZone,
		BkToken:     c.BkToken,
		Rid:         c.Rid,
		Lang:        c.Lang,
		AppCode:     c.AppCode,
		AppID:       c.AppID,
		BizID:       c.BizID,
		SpaceID:     c.SpaceID,
		SpaceTypeID: c.SpaceTypeID,
		TmplSpaceID: c.TmplSpaceID,
		ProjectID:   c.ProjectID,
		EnvID:       c.EnvID,
	}
}

// ResolvedProjectID 返回有效的 ProjectID：优先使用请求传入的值，为 0 时 fallback 到 Kit 自身的值。
// 用于 config-server 等场景：URL/metadata 中携带了 ProjectID 时优先使用，否则使用中间件已注入的默认值。
func (k *Kit) ResolvedProjectID(fromReq uint32) uint32 {
	if fromReq != 0 {
		return fromReq
	}
	return k.ProjectID
}

// ResolvedEnvID 返回有效的 EnvID：优先使用请求传入的值，为 0 时 fallback 到 Kit 自身的值。
func (k *Kit) ResolvedEnvID(fromReq uint32) uint32 {
	if fromReq != 0 {
		return fromReq
	}
	return k.EnvID
}

// WithSkipTenantFilter returns a cloned Kit whose context carries the skip-tenant-filter flag,
// so that the GORM tenant_id callback will not inject any tenant_id condition.
// Use this only for cross-tenant lookups (e.g. resolving tenant by biz ID).
func (c *Kit) WithSkipTenantFilter() *Kit {
	clone := c.Clone()
	clone.Ctx = context.WithValue(clone.Ctx, constant.SkipTenantFilterKey, true)
	return clone
}

// GetKitForRepoTmpl get a kit for repo template operations
func (c *Kit) GetKitForRepoTmpl(tmplSpaceID uint32) *Kit {
	c2 := c.Clone()
	c2.TmplSpaceID = tmplSpaceID
	c2.AppID = 0
	return c2
}

// GetKitForRepoCfg get a kit for repo config item operations
func (c *Kit) GetKitForRepoCfg() *Kit {
	c2 := c.Clone()
	c2.TmplSpaceID = 0
	return c2
}

// ContextWithRid NOTES
func (c *Kit) ContextWithRid() context.Context {
	return context.WithValue(c.Ctx, constant.RidKey, c.Rid) //nolint
}

// RPCMetaData rpc 头部元数据
func (c *Kit) RPCMetaData() metadata.MD {
	m := map[string]string{
		constant.RidKey:         c.Rid,
		constant.LangKey:        c.Lang,
		constant.UserKey:        c.User,
		constant.BkTenantID:     c.TenantID,
		constant.BkToken:        c.BkToken,
		constant.AppCodeKey:     c.AppCode,
		constant.SpaceIDKey:     c.SpaceID,
		constant.SpaceTypeIDKey: c.SpaceTypeID,
		constant.BizIDKey:       strconv.FormatUint(uint64(c.BizID), 10),
		constant.AppIDKey:       strconv.FormatUint(uint64(c.AppID), 10),
		constant.ProjectIDKey:   strconv.FormatUint(uint64(c.ProjectID), 10),
		constant.EnvIDKey:       strconv.FormatUint(uint64(c.EnvID), 10),
		constant.OperateWayKey:  c.OperateWay,
	}

	md := metadata.New(m)
	return md
}

// RpcCtx create a new rpc request context, context's metadata is copied current context's metadata info.
func (c *Kit) RpcCtx() context.Context {
	return metadata.NewOutgoingContext(c.Ctx, c.RPCMetaData())
}

// InternalRpcCtx 同一进程内,仅传递values值使用,对应FromGrpcContext的值
func (c *Kit) InternalRpcCtx() context.Context {
	return metadata.NewIncomingContext(c.Ctx, c.RPCMetaData())
}

// CtxWithTimeoutMS create a new context with basic info and timout configuration.
func (c *Kit) CtxWithTimeoutMS(timeoutMS int) context.CancelFunc {
	ctx := context.WithValue(c.Ctx, constant.RidKey, c.Rid) //nolint
	var cancel context.CancelFunc
	c.Ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	return cancel
}

// Validate context kit.
func (c *Kit) Validate(validateUser bool) error {
	if c.Ctx == nil {
		return errors.New("context is required")
	}
	if validateUser {
		if len(c.User) == 0 {
			logs.Errorf("user is required")
			return errors.New("user is required")
		}
	}

	ridLen := len(c.Rid)
	if ridLen == 0 {
		return errors.New("rid is required")
	}

	if ridLen < 16 || ridLen > 48 {
		return errors.New("rid length not right, length should in 16~48")
	}

	if len(c.AppCode) == 0 {
		return errors.New("app code is required")
	}

	return nil
}

// ValidateBase validate basic kit info
func (c *Kit) ValidateBase() error {
	if c.Ctx == nil {
		return errors.New("context is required")
	}

	if len(c.User) == 0 {
		return errors.New("user is required")
	}

	ridLen := len(c.Rid)
	if ridLen == 0 {
		return errors.New("rid is required")
	}

	if ridLen < 16 || ridLen > 48 {
		return errors.New("rid length not right, length should in 16~48")
	}

	return nil
}

// Vas convert kit to vas
func (c *Kit) Vas() *Vas {
	return &Vas{
		Rid: c.Rid,
		Ctx: c.Ctx,
	}
}

// WithKit 封装 kit 到当前的 context
func WithKit(ctx context.Context, kit *Kit) context.Context {
	return context.WithValue(ctx, constant.KitKey, kit) //nolint
}

// MustGetKit 从 context 获取 kit, 注意: 如果没有, 会panic, 一般在中间件中使用
func MustGetKit(ctx context.Context) *Kit {
	k, ok := ctx.Value(constant.KitKey).(*Kit)
	if ok {
		return k
	}

	// fallback to grpc context
	k = FromGrpcContext(ctx)
	if k.Rid != "" {
		return k
	}

	panic(fmt.Errorf("ctx not found kit value"))
}
