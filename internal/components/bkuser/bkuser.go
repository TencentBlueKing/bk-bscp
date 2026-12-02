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

package bkuser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/TencentBlueKing/bk-bscp/internal/components"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
)

const (
	// BKAdminLoginName 虚拟管理员的默认登录名。真实 bk_username 由用户管理 lookup 返回。
	BKAdminLoginName = "bk_admin"
)

var (
	virtualUserMu    sync.Mutex
	virtualUserCache = map[string]*UserInfo{}
)

// UserInfo 用户信息
type UserInfo struct {
	BkUsername  string `json:"bk_username"`
	LoginName   string `json:"login_name"`
	DispalyName string `json:"display_name"`
}

// TenantInfo 租户信息
type TenantInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// VirtualUserLoginName 返回当前模式下要解析的虚拟用户登录名。
// 开启租户模式时使用虚拟管理员登录名，否则使用调用方配置的登录名。
func VirtualUserLoginName(configured string) string {
	if cc.G().FeatureFlags.EnableMultiTenantMode {
		return AdminLoginName()
	}
	return configured
}

// AdminLoginName 返回租户模式下调用组件使用的用户名，未配置 featureFlags.bkUserName 时为 bk_admin。
func AdminLoginName() string {
	if name := cc.G().FeatureFlags.BkUserName; name != "" {
		return name
	}
	return BKAdminLoginName
}

// ResolveVirtualBKUsername 把登录名解析成网关调用使用的 bk_username。
// useLegacyUsername 为 true 时直接返回登录名；否则按当前租户查询用户管理虚拟用户，
// 查不到同名虚拟用户时视为调用方给的就是 bk_username，原样返回。
func ResolveVirtualBKUsername(ctx context.Context, loginName string) (string, error) {
	if cc.G().FeatureFlags.UseLegacyUsername {
		return loginName, nil
	}
	if loginName == "" {
		return "", fmt.Errorf("login name is empty")
	}

	tenantID, err := requestTenantID(ctx)
	if err != nil {
		return "", err
	}

	info, err := lookupCachedVirtualUser(ctx, tenantID, loginName)
	if err != nil {
		return "", err
	}
	return info.BkUsername, nil
}

// GetVirtualUsers 根据用户名列表获取虚拟用户信息
func GetVirtualUsers(ctx context.Context, usernames []string) ([]UserInfo, error) {
	kt := kit.MustGetKit(ctx)
	return listVirtualUsers(ctx, kt.TenantID, usernames)
}

// GetTenantBKAdmin 获取虚拟管理员的用户信息。useLegacyUsername 打开时不做查询。
func GetTenantBKAdmin(ctx context.Context) (*UserInfo, error) {
	loginName := AdminLoginName()
	username, err := ResolveVirtualBKUsername(ctx, loginName)
	if err != nil {
		return nil, err
	}
	return &UserInfo{BkUsername: username, LoginName: loginName}, nil
}

func requestTenantID(ctx context.Context) (string, error) {
	if kt, ok := ctx.Value(constant.KitKey).(*kit.Kit); ok && kt != nil && kt.TenantID != "" {
		return kt.TenantID, nil
	}
	if kt := kit.FromGrpcContext(ctx); kt != nil && kt.TenantID != "" {
		return kt.TenantID, nil
	}
	if cc.G().FeatureFlags.EnableMultiTenantMode && cc.G().FeatureFlags.TenantMode == cc.TenantModeMulti {
		return "", fmt.Errorf("tenant ID is empty")
	}
	return constant.DefaultTenantID, nil
}

func lookupCachedVirtualUser(ctx context.Context, tenantID, loginName string) (*UserInfo, error) {
	key := tenantID + "\x00" + loginName
	virtualUserMu.Lock()
	if cached, ok := virtualUserCache[key]; ok {
		info := *cached
		virtualUserMu.Unlock()
		return &info, nil
	}
	virtualUserMu.Unlock()

	users, err := listVirtualUsers(ctx, tenantID, []string{loginName})
	if err != nil {
		return nil, err
	}

	matched, err := matchVirtualUser(users, loginName)
	if err != nil {
		return nil, err
	}
	if matched == nil {
		logs.Warnf("virtual user not found, use %q as bk_username directly, tenant: %s", loginName, tenantID)
		matched = &UserInfo{BkUsername: loginName, LoginName: loginName}
	}

	virtualUserMu.Lock()
	virtualUserCache[key] = matched
	info := *matched
	virtualUserMu.Unlock()
	return &info, nil
}

// matchVirtualUser 从 lookup 结果中找出登录名完全一致的虚拟用户，找不到时返回 nil。
func matchVirtualUser(users []UserInfo, loginName string) (*UserInfo, error) {
	var (
		matched *UserInfo
		count   int
	)
	for i := range users {
		if users[i].LoginName != loginName {
			continue
		}
		count++
		if count > 1 {
			return nil, fmt.Errorf("multiple virtual users found, login-name(%s)", loginName)
		}
		info := users[i]
		matched = &info
	}
	if matched != nil && matched.BkUsername == "" {
		return nil, fmt.Errorf("virtual user bk username is empty, login-name(%s)", loginName)
	}
	return matched, nil
}

func listVirtualUsers(ctx context.Context, tenantID string, usernames []string) ([]UserInfo, error) {
	url := fmt.Sprintf("%s/api/bk-user/prod/api/v3/open/tenant/virtual-users/-/lookup/", cc.G().Esb.APIGWHost())

	authHeader := components.MakeBKAPIGWAuthHeader(cc.G().Esb.AppCode, cc.G().Esb.AppSecret)
	resp, err := components.GetClient().R().
		SetContext(ctx).
		SetHeader("X-Bkapi-Authorization", authHeader).
		SetHeader("X-Bk-Tenant-Id", tenantID).
		SetQueryParam("lookup_field", "login_name").
		SetQueryParam("lookups", strings.Join(usernames, ",")).
		Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("http code %d != 200, body: %s", resp.StatusCode(), resp.Body())
	}

	info := new([]UserInfo)
	bkResult := &components.BKResult{Data: info}
	if err := json.Unmarshal(resp.Body(), bkResult); err != nil {
		return nil, err
	}
	return *info, nil
}

func resetVirtualUserCache() {
	virtualUserMu.Lock()
	virtualUserCache = map[string]*UserInfo{}
	virtualUserMu.Unlock()
}

// ListEnabledTenants 获取所有启用状态的租户列表
func ListEnabledTenants(ctx context.Context) ([]TenantInfo, error) {
	url := fmt.Sprintf("%s/api/bk-user/prod/api/v3/open/tenants/", cc.G().Esb.APIGWHost())

	authHeader := components.MakeBKAPIGWAuthHeader(cc.G().Esb.AppCode, cc.G().Esb.AppSecret)
	resp, err := components.GetClient().R().
		SetContext(ctx).
		SetHeader("X-Bkapi-Authorization", authHeader).
		SetHeader("X-Bk-Tenant-Id", constant.DefaultTenantID). // 使用 system 租户调用
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("request list tenants failed: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("http code %d != 200, body: %s", resp.StatusCode(), resp.Body())
	}

	allTenants := new([]TenantInfo)
	bkResult := &components.BKResult{Data: allTenants}
	if err := json.Unmarshal(resp.Body(), bkResult); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	// 只返回 status=enabled 的租户
	enabledTenants := make([]TenantInfo, 0)
	for _, t := range *allTenants {
		if t.Status == "enabled" {
			enabledTenants = append(enabledTenants, t)
		}
	}

	return enabledTenants, nil
}
