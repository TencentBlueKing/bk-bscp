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

// Package apigw document sync gateway
package apigw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest/client"
)

var (
	syncApi                     = "%s/api/v1/apis/%s/sync/"
	syncStage                   = "%s/api/v1/apis/%s/stages/sync/"
	syncResources               = "%s/api/v1/apis/%s/resources/sync/"
	importResourceDocsBySwagger = "%s/api/v1/apis/%s/resource-docs/import/by-swagger/"
	createResourceVersion       = "%s/api/v1/apis/%s/resource_versions/"
	getLatestResourceVersion    = "%s/api/v1/apis/%s/resource_versions/latest/"
	release                     = "%s/api/v1/apis/%s/resource_versions/release/"
	applyPermissions            = "%s/api/v1/apis/%s/permissions/apply/"
	getApigwPublicKey           = "%s/api/v1/apis/%s/public_key/"
	syncStageMcpServers         = "%s/api/v2/sync/gateways/%s/stages/%s/mcp-servers/"
	grantPermissions            = "%s/api/v2/sync/gateways/%s/permissions/grant/"
)

// ApiGw document sync gateway interface
type ApiGw interface {
	// SyncApi 同步网关，如果网关不存在，创建网关，如果网关已存在，更新网关
	SyncApi(gwName string, req *SyncApiReq) (*SyncApiResp, error)
	// SyncStage 同步网关环境，如果环境不存在，创建环境，如果已存在，则更新
	SyncStage(gwName string, req *SyncStageReq) (*SyncStageResp, error)
	// SyncResources 同步资源
	SyncResources(gwName string, req *SyncResourcesReq) (*SyncResourcesResp, error)
	// ImportResourceDocsBySwagger 根据 swagger 描述文件，导入资源文档
	ImportResourceDocsBySwagger(gwName string, req *ImportResourceDocsBySwaggerReq) (
		*ImportResourceDocsBySwaggerResp, error)
	// CreateResourceVersion 创建资源版本
	CreateResourceVersion(gwName string, req *CreateResourceVersionReq) (*CreateResourceVersionResp, error)
	// GetLatestResourceVersion 获取网关最新的资源版本
	GetLatestResourceVersion(gwName string) (*GetLatestResourceVersionResp, error)
	// Release 发布版本
	Release(gwName string, req *ReleaseReq) (*ReleaseResp, error)
	// ApplyPermissions 申请网关API访问权限
	ApplyPermissions(gwName string, req *ApplyPermissionsReq) (*ApplyPermissionsResp, error)
	// GetApigwPublicKey 获取网关公钥
	GetApigwPublicKey(gwName string) (*GetApigwPublicKeyResp, error)
	// SyncStageMcpServers 同步网关环境下的 MCP Server，不存在则创建，已存在则更新
	SyncStageMcpServers(gwName, stageName string, req *SyncStageMcpServersReq) (*SyncStageMcpServersResp, error)
	// GrantPermissions 网关主动为应用授予资源访问权限
	GrantPermissions(gwName string, req *GrantPermissionsReq) (*GrantPermissionsResp, error)
}

// NewApiGw 初始化网关
func NewApiGw(esbOpt cc.Esb, apiGwOpt cc.ApiGateway) (ApiGw, error) {

	c, err := client.NewClient(nil)
	if err != nil {
		return nil, err
	}
	return &apiGw{
		client:   c,
		esbOpt:   esbOpt,
		apiGwOpt: apiGwOpt,
	}, nil

}

type apiGw struct {
	client   *http.Client
	esbOpt   cc.Esb
	apiGwOpt cc.ApiGateway
}

// SyncApi 同步网关，如果网关不存在，创建网关，如果网关已存在，更新网关
func (a *apiGw) SyncApi(gwName string, req *SyncApiReq) (*SyncApiResp, error) {
	url := fmt.Sprintf(syncApi, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("sync api serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(SyncApiResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}
	return result, nil
}

// SyncStage 同步网关环境，如果环境不存在，创建环境，如果已存在，则更新
func (a *apiGw) SyncStage(gwName string, req *SyncStageReq) (*SyncStageResp, error) {
	url := fmt.Sprintf(syncStage, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("sync stage serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(SyncStageResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// SyncResources 同步资源
func (a *apiGw) SyncResources(gwName string, req *SyncResourcesReq) (*SyncResourcesResp, error) {

	url := fmt.Sprintf(syncResources, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("sync resources serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(SyncResourcesResp)
	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("sync resources returned HTTP %s: %s", resp.Status, result.Message)
	}

	return result, nil
}

// ImportResourceDocsBySwagger 根据 swagger 描述文件，导入资源文档
func (a *apiGw) ImportResourceDocsBySwagger(gwName string, req *ImportResourceDocsBySwaggerReq) (
	*ImportResourceDocsBySwaggerResp, error) {
	url := fmt.Sprintf(importResourceDocsBySwagger, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("import resource docs by swagger serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 代理超时可能返回非 JSON 内容，先按 HTTP 状态判断能否重试。
	result := &ImportResourceDocsBySwaggerResp{Code: -1}
	decodeErr := json.NewDecoder(resp.Body).Decode(result)
	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return nil, fmt.Errorf("%w: HTTP %s: %s", errTemporaryDocImport, resp.Status, result.Message)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("import swagger docs returned HTTP %s: %s", resp.Status, result.Message)
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("decode swagger import response: %w", decodeErr)
	}

	return result, nil
}

// CreateResourceVersion implements ApiGw.
func (a *apiGw) CreateResourceVersion(gwName string, req *CreateResourceVersionReq) (
	*CreateResourceVersionResp, error) {

	url := fmt.Sprintf(createResourceVersion, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("create resource version serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(CreateResourceVersionResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetLatestResourceVersion implements ApiGw.
func (a *apiGw) GetLatestResourceVersion(gwName string) (*GetLatestResourceVersionResp, error) {

	url := fmt.Sprintf(getLatestResourceVersion, a.apiGwOpt.Host, gwName)

	request, err := a.newRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(GetLatestResourceVersionResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// Release 发布版本
func (a *apiGw) Release(gwName string, req *ReleaseReq) (*ReleaseResp, error) {

	url := fmt.Sprintf(release, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("release serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(ReleaseResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// ApplyPermissions implements ApiGw.
func (a *apiGw) ApplyPermissions(gwName string, req *ApplyPermissionsReq) (*ApplyPermissionsResp, error) {
	url := fmt.Sprintf(applyPermissions, a.apiGwOpt.Host, gwName)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("apply permissions serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest("POST", url, jsonData)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(ApplyPermissionsResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetApigwPublicKey implements ApiGw.
func (a *apiGw) GetApigwPublicKey(gwName string) (*GetApigwPublicKeyResp, error) {
	url := fmt.Sprintf(getApigwPublicKey, a.apiGwOpt.Host, gwName)

	request, err := a.newRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result := new(GetApigwPublicKeyResp)

	// 将响应体解析为结构体
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, err
	}

	return result, nil
}

// SyncStageMcpServers implements ApiGw.
func (a *apiGw) SyncStageMcpServers(gwName, stageName string, req *SyncStageMcpServersReq) (
	*SyncStageMcpServersResp, error) {
	url := fmt.Sprintf(syncStageMcpServers, a.apiGwOpt.Host, gwName, stageName)

	result := new(SyncStageMcpServersResp)
	if err := a.doV2("POST", url, req, result); err != nil {
		return nil, fmt.Errorf("sync stage mcp servers failed: %s", err.Error())
	}
	return result, nil
}

// GrantPermissions implements ApiGw.
func (a *apiGw) GrantPermissions(gwName string, req *GrantPermissionsReq) (*GrantPermissionsResp, error) {
	url := fmt.Sprintf(grantPermissions, a.apiGwOpt.Host, gwName)

	result := new(GrantPermissionsResp)
	if err := a.doV2("POST", url, req, result); err != nil {
		return nil, fmt.Errorf("grant permissions failed: %s", err.Error())
	}
	return result, nil
}

// doV2 调用网关 v2 接口：成功返回 2xx 和 {"data": ...}，失败返回非 2xx 和 {"error": {...}}
func (a *apiGw) doV2(method, url string, req, result any) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("serialization JSON failed: %s", err.Error())
	}

	request, err := a.newRequest(method, url, jsonData)
	if err != nil {
		return err
	}

	resp, err := a.client.Do(request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("status code: %d, body: %s", resp.StatusCode, string(body))
	}

	if err = json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decode response failed: %s, body: %s", err.Error(), string(body))
	}
	return nil
}

func (a *apiGw) newRequest(method, url string, body []byte) (*http.Request, error) {

	var req *http.Request
	var err error

	if len(body) > 0 {
		fmt.Printf("[apigw request] method=%s, url=%s, bytes=%d\n", method, url, len(body))
		req, err = http.NewRequest(method, url, bytes.NewBuffer(body))
	} else {
		fmt.Printf("[apigw request] method=%s, url=%s, body=<empty>\n", method, url)
		req, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("X-Bkapi-Authorization", fmt.Sprintf(`{"bk_app_code": "%s", "bk_app_secret": "%s"}`,
		a.esbOpt.AppCode, a.esbOpt.AppSecret))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Bk-Tenant-Id", constant.SystemTenantID)

	return req, nil
}

// ImportResourceDocsBySwaggerReq 输入参数
type ImportResourceDocsBySwaggerReq struct {
	// Language 文档语言，可选值：zh 表示中文，en 表示英文
	Language string `json:"language"`
	// Swagger 描述文件的内容
	Swagger string `json:"swagger"`
}

// ImportResourceDocsBySwaggerResp 输出参数
type ImportResourceDocsBySwaggerResp struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
	Result  bool        `json:"result"`
	Message string      `json:"message"`
}

// apiTypeOfficial 官方网关。蓝鲸 API 网关约定 1 为官方、10 为普通云 API。
// 网关名需以 bk- 开头；同步接口对已存在的网关同样会按该字段更新官方标记。
const apiTypeOfficial = 1

// SyncApiReq 输入参数
type SyncApiReq struct {
	// Description 网关描述
	Description string `json:"description"`
	// Maintainers 网关管理员
	Maintainers []string `json:"maintainers"`
	// IsPublic 网关是否公开
	IsPublic bool `json:"is_public"`
	// ApiType 网关类型，1 表示官方网关
	ApiType int `json:"api_type"`
}

// SyncApiResp 输出参数
type SyncApiResp struct {
	Data    SyncData `json:"data"`
	Code    int      `json:"code"`
	Result  bool     `json:"result"`
	Message string   `json:"message"`
}

// SyncData xxx
type SyncData struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// SyncStageReq 输入参数
type SyncStageReq struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Vars        map[string]string `json:"vars"`
	ProxyHttp   ProxyHttp         `json:"proxy_http"`
}

// ProxyHttp xxx
type ProxyHttp struct {
	Timeout          int       `json:"timeout"`
	Upstreams        Upstreams `json:"upstreams"`
	TransformHeaders `json:"transform_headers"`
}

// Upstreams xxx
type Upstreams struct {
	Loadbalance string `json:"loadbalance"`
	Hosts       []Host `json:"hosts"`
}

// Host xx
type Host struct {
	Host   string `json:"host"`
	Weight int    `json:"weight"`
}

// TransformHeaders xxx
type TransformHeaders struct {
	Set    map[string]string `json:"set"`
	Delete []string          `json:"delete"`
}

// SyncResourcesReq 输入参数
type SyncResourcesReq struct {
	Content          string `json:"content"`
	Delete           bool   `json:"delete"`
	AllowRouteChange bool   `json:"allow_route_change,omitempty"`
}

// SyncStageResp 输出参数
type SyncStageResp struct {
	Data    SyncData `json:"data"`
	Code    int      `json:"code"`
	Result  bool     `json:"result"`
	Message string   `json:"message"`
}

// SyncResourcesResp 输出参数
type SyncResourcesResp struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    SyncResourcesData `json:"data"`
}

// SyncResourcesData xxx
type SyncResourcesData struct {
	Added   []Added   `json:"added"`
	Updated []Updated `json:"updated"`
	Deleted []Deleted `json:"deleted"`
}

// Added xxx
type Added struct {
	ID int `json:"id"`
}

// Updated xxx
type Updated struct {
	ID int `json:"id"`
}

// Deleted xxx
type Deleted struct {
	ID int `json:"id"`
}

// ReleaseReq 输入参数
type ReleaseReq struct {
	Version    string   `json:"version"`
	StageNames []string `json:"stage_names"`
	Comment    string   `json:"comment"`
}

// ReleaseResp 输出参数
type ReleaseResp struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    ReleaseData `json:"data"`
}

// ReleaseData xxx
type ReleaseData struct {
	Version    string   `json:"version"`
	StageNames []string `json:"stage_names"`
}

// CreateResourceVersionReq 输入参数
type CreateResourceVersionReq struct {
	Version string `json:"version"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
}

// CreateResourceVersionResp 输出参数
type CreateResourceVersionResp struct {
	Code    int                       `json:"code"`
	Message string                    `json:"message"`
	Data    CreateResourceVersionData `json:"data"`
}

// CreateResourceVersionData xxx
type CreateResourceVersionData struct {
	ID      int    `json:"id"`
	Version string `json:"version"`
	Title   string `json:"title"`
}

// ApplyPermissionsReq 输入参数
type ApplyPermissionsReq struct {
	TargetAppCode  string `json:"target_app_code"`
	ExpireDays     int    `json:"expire_days"`
	GrantDimension string `json:"grant_dimension"`
	Reason         string `json:"reason"`
}

// ApplyPermissionsResp 输出参数
type ApplyPermissionsResp struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    ApplyPermissionData `json:"data"`
}

// ApplyPermissionData xxx
type ApplyPermissionData struct {
	RecordID int `json:"record_id"`
}

// GetApigwPublicKeyResp 输出参数
type GetApigwPublicKeyResp struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Data    GetApigwPublicKeyData `json:"data"`
}

// GetApigwPublicKeyData xxx
type GetApigwPublicKeyData struct {
	Issuer    string `json:"issuer"`
	PublicKey string `json:"public_key"`
}

// GetLatestResourceVersionResp 输出参数
type GetLatestResourceVersionResp struct {
	Code    int                          `json:"code"`
	Message string                       `json:"message"`
	Data    GetLatestResourceVersionData `json:"data"`
}

// GetLatestResourceVersionData xxx
type GetLatestResourceVersionData struct {
	Version string `json:"version"`
}

// McpServer 网关环境下的 MCP Server 声明，网关生成的全名为 {网关名}-{环境名}-{name}
type McpServer struct {
	Name                        string   `json:"name" yaml:"name"`
	Title                       string   `json:"title,omitempty" yaml:"title"`
	Description                 string   `json:"description" yaml:"description"`
	Labels                      []string `json:"labels,omitempty" yaml:"labels"`
	CategoryNames               []string `json:"category_names,omitempty" yaml:"category_names"`
	ResourceNames               []string `json:"resource_names" yaml:"resource_names"`
	IsPublic                    *bool    `json:"is_public" yaml:"is_public"`
	Status                      *int     `json:"status" yaml:"status"`
	ProtocolType                string   `json:"protocol_type" yaml:"protocol_type"`
	OAuth2PublicClientEnabled   bool     `json:"oauth2_public_client_enabled" yaml:"oauth2_public_client_enabled"`
	OAuth2PersonalClientEnabled bool     `json:"oauth2_personal_client_enabled" yaml:"oauth2_personal_client_enabled"`
	RawResponseEnabled          bool     `json:"raw_response_enabled" yaml:"raw_response_enabled"`
	TargetAppCodes              []string `json:"target_app_codes" yaml:"-"`
}

// SyncStageMcpServersReq 输入参数
type SyncStageMcpServersReq struct {
	// Name 网关环境名
	Name       string      `json:"name"`
	McpServers []McpServer `json:"mcp_servers"`
}

// SyncStageMcpServersResp 输出参数
type SyncStageMcpServersResp struct {
	Data []SyncStageMcpServerData `json:"data"`
}

// SyncStageMcpServerData xxx
type SyncStageMcpServerData struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Action string `json:"action"`
}

// grantDimensionResource 按资源授权，被授权应用只能访问指定资源
const grantDimensionResource = "resource"

// GrantPermissionsReq 输入参数
type GrantPermissionsReq struct {
	TargetAppCode  string   `json:"target_app_code"`
	GrantDimension string   `json:"grant_dimension"`
	ResourceNames  []string `json:"resource_names,omitempty"`
}

// GrantPermissionsResp 输出参数
type GrantPermissionsResp struct {
	Data any `json:"data"`
}
