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

// Package bknotice provides bknotice client.
package bknotice

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"

	"github.com/TencentBlueKing/bk-bscp/internal/components"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
)

// apiURL 按通知中心网关规范拼接地址。host 配到环境根，例如
// https://bkapi.example.com/api/bk-notice/prod，代码固定补上 /apigw。
func apiURL(host, apiPath string) string {
	return strings.TrimRight(strings.TrimSpace(host), "/") + "/apigw" + apiPath
}

type Client struct {
	host        string
	appCode     string
	authHeader  string
	multiTenant bool
}

func NewClient(cfg cc.ApiServerSetting) *Client {
	return &Client{
		host:        cfg.BKNotice.Host,
		appCode:     cfg.Esb.AppCode,
		authHeader:  components.MakeBKAPIGWAuthHeader(cfg.Esb.AppCode, cfg.Esb.AppSecret),
		multiTenant: cfg.FeatureFlags.EnableMultiTenantMode,
	}
}

func (c *Client) request(ctx context.Context, tenantID string) *resty.Request {
	return components.GetClient().R().SetContext(ctx).
		SetHeader(constant.BkTenantID, tenantID).
		SetHeader("X-Bkapi-Authorization", c.authHeader)
}

// Announcement 通知中心公告
type Announcement struct {
	ID           int                   `json:"id"`
	Title        string                `json:"title"`
	Content      string                `json:"content"`
	ContentList  []AnnouncementContent `json:"content_list"`
	AnnounceType string                `json:"announce_type"`
	StartTime    string                `json:"start_time"`
	EndTime      string                `json:"end_time"`
}

// AnnouncementContent 通知中心公告内容，包括语言和内容
type AnnouncementContent struct {
	Content  string `json:"content"`
	Language string `json:"language"`
}

// RegisterSystem 注册系统到通知中心
func (c *Client) RegisterSystem(ctx context.Context) error {
	tenantID := constant.DefaultTenantID
	if c.multiTenant {
		tenantID = constant.SystemTenantID
	}
	resp, err := c.request(ctx, tenantID).Post(apiURL(c.host, "/v1/register/"))
	if err != nil {
		return err
	}
	return components.UnmarshalBKResult(resp, nil)
}

// GetCurrentAnnouncements 获取系统当前通知
func (c *Client) GetCurrentAnnouncements(ctx context.Context, tenantID, lang string) ([]Announcement, error) {
	if !c.multiTenant {
		tenantID = constant.DefaultTenantID
	} else if strings.TrimSpace(tenantID) == "" {
		return nil, fmt.Errorf("missing tenant ID for BKNotice announcements")
	}
	resp, err := c.request(ctx, tenantID).
		SetQueryParam("platform", c.appCode).
		SetQueryParam("language", lang).
		Get(apiURL(c.host, "/v1/announcement/get_current_announcements/"))
	if err != nil {
		return nil, err
	}
	var announcements []Announcement
	if err := components.UnmarshalBKResult(resp, &announcements); err != nil {
		return nil, err
	}
	return announcements, nil
}
