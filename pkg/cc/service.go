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

package cc

import (
	"errors"
	"net"
	"net/url"
	"sync"

	"github.com/TencentBlueKing/bk-bscp/pkg/config"
)

var (
	initOnce sync.Once

	// serviceName is the runtime service's name.
	serviceName Name
)

// InitService set the initial service.
func InitService(sn Name) {
	initOnce.Do(func() {
		serviceName = sn
	})
}

// ServiceName return the current runtime service's name.
func ServiceName() Name {
	return serviceName
}

// Name is the name of the service
type Name string

const (
	// APIServerName is api server's name
	APIServerName Name = "api-server"
	// DataServiceName is data service's name
	DataServiceName Name = "data-service"
	// CacheServiceName is cache service's name
	CacheServiceName Name = "cache-service"
	// ConfigServerName is the config server's service name
	ConfigServerName Name = "config-server"
	// FeedServerName is the feed server's service name
	FeedServerName Name = "feed-server"
	// FeedProxyName is the feed proxy's service name
	FeedProxyName Name = "feed-proxy"
	// AuthServerName is the auth server's service name
	AuthServerName Name = "auth-server"
	// VaultServerName is the vault server's service name
	VaultServerName Name = "vault-server"
	// VaultSidecarName is the vault sidecar's service name
	VaultSidecarName Name = "vault-sidecar"
	// UIName is the ui service name
	UIName Name = "ui"
)

// Setting defines all service Setting interface.
type Setting interface {
	trySetFlagBindIP(ip net.IP) error
	trySetFlagPort(port, grpcPort int) error
	trySetDefault()
	Validate() error
}

// GlobalSettings 全局配置, 配置所有模块可访问
type GlobalSettings struct {
	BaseConf      BaseConf          `yaml:"baseConf"`
	LoginAuth     LoginAuthSettings `yaml:"loginAuth"`
	IAM           IAM               `yaml:"iam"`
	Esb           Esb               `yaml:"esb"` // esb 配置逐步废弃
	FeatureFlags  FeatureFlags      `yaml:"featureFlags"`
	GSE           GSE               `yaml:"gse"`
	CMDB          CMDBConfig        `yaml:"cmdb"`
	BCS           BCS               `yaml:"bcs"`
	PushProvider  PushProvider      `yaml:"pushProvider"`
	TaskFramework TaskFramework     `yaml:"taskFramework"`
}

// BaseConf 基础配置
type BaseConf struct {
	AppCode   string `yaml:"app_code"`
	AppSecret string `yaml:"app_secret"`
	RunEnv    string `yaml:"run_env"`
}

func (b *BaseConf) trySetDefault() {
	if b.RunEnv == "" {
		b.RunEnv = config.ProdEnv
	}
}

// ApiServerSetting defines api server used setting options.
type ApiServerSetting struct {
	Network            Network            `yaml:"network"`
	Service            Service            `yaml:"service"`
	Log                LogOption          `yaml:"log"`
	Repo               Repository         `yaml:"repository"`
	BKNotice           BKNotice           `yaml:"bkNotice"`
	Esb                Esb                `yaml:"esb"`
	ApiGateway         ApiGateway         `yaml:"apiGateway"`
	FeatureFlags       FeatureFlags       `yaml:"featureFlags"`
	ComponentRateLimit ComponentRateLimit `yaml:"componentRateLimit"`
	CORSAllowedOrigins []string           `yaml:"corsAllowedOrigins"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *ApiServerSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *ApiServerSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the ApiServerSetting default value if user not configured.
func (s *ApiServerSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.Repo.trySetDefault()
	s.FeatureFlags.trySetDefault()
	s.ComponentRateLimit.trySetDefault()
	s.ApiGateway.trySetDefault()
}

// Validate ApiServerSetting option.
func (s ApiServerSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Repo.validate(); err != nil {
		return err
	}

	if err := s.FeatureFlags.validate(); err != nil {
		return err
	}

	if err := s.ComponentRateLimit.validate(); err != nil {
		return err
	}

	return nil
}

// AuthServerSetting defines auth server used setting options.
type AuthServerSetting struct {
	Network            Network            `yaml:"network"`
	Service            Service            `yaml:"service"`
	Log                LogOption          `yaml:"log"`
	LoginAuth          LoginAuthSettings  `yaml:"loginAuth"`
	IAM                IAM                `yaml:"iam"`
	Esb                Esb                `yaml:"esb"`
	ApiGateway         ApiGateway         `yaml:"apiGateway"`
	FeatureFlags       FeatureFlags       `yaml:"featureFlags"`
	ComponentRateLimit ComponentRateLimit `yaml:"componentRateLimit"`
}

// LoginAuthSettings login conf
type LoginAuthSettings struct {
	Host      string `yaml:"host"`
	InnerHost string `yaml:"innerHost"`
	Provider  string `yaml:"provider"`
	UseESB    bool   `yaml:"useEsb"`
}

// ApiGateway gateway conf
type ApiGateway struct {
	// AutoRegister 是否自动注册：同步网关、环境与资源并发布版本，随后同步 MCP Server
	AutoRegister bool `yaml:"autoRegister"`
	// AutoRegisterMcp autoRegister 关闭时仍同步 MCP Server，不改动网关、环境与资源；
	// MCP 所用资源须已在该环境发布，否则同步失败
	AutoRegisterMcp bool `yaml:"autoRegisterMcp"`
	// Host apigateway host
	Host        string   `yaml:"host"`
	GWPubKey    string   `yaml:"gwPubkey"`
	Name        string   `yaml:"name"`
	Env         string   `yaml:"env"`
	Description string   `yaml:"description"`
	Maintainers []string `yaml:"maintainers"`
	// Mcp 网关 MCP Server 同步配置
	Mcp ApiGatewayMcp `yaml:"mcp"`
}

// ApiGatewayMcp 网关 MCP Server 同步配置
type ApiGatewayMcp struct {
	// GrantAppCodes 除 esb.appCode 外，额外授予 MCP 权限与 MCP 所用资源权限的应用
	GrantAppCodes []string `yaml:"grantAppCodes"`
}

const (
	DefaultName        = "bk-bscp"
	DefaultEnv         = "prod"
	DefaultDescription = "服务配置中心（bk_bscp）API 网关，包含了服务、配置项/模板、版本、分组、发布等相关资源的查询和操作接口"
)

func (a *ApiGateway) trySetDefault() {
	if a.Name == "" {
		a.Name = DefaultName
	}

	if a.Env == "" {
		a.Env = DefaultEnv
	}

	if a.Description == "" {
		a.Description = DefaultDescription
	}

}

// trySetFlagBindIP try set flag bind ip.
func (s *AuthServerSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *AuthServerSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the AuthServerSetting default value if user not configured.
func (s *AuthServerSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.FeatureFlags.trySetDefault()
	s.ComponentRateLimit.trySetDefault()
	s.ApiGateway.trySetDefault()
	s.IAM.trySetDefault()
}

// Validate AuthServerSetting option.
func (s AuthServerSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.IAM.validate(); err != nil {
		return err
	}

	if err := s.FeatureFlags.validate(); err != nil {
		return err
	}

	if err := s.ComponentRateLimit.validate(); err != nil {
		return err
	}

	return nil
}

// CacheServiceSetting defines cache service used setting options.
type CacheServiceSetting struct {
	Network Network   `yaml:"network"`
	Service Service   `yaml:"service"`
	Log     LogOption `yaml:"log"`

	Credential   Credential   `yaml:"credential"`
	Sharding     Sharding     `yaml:"sharding"`
	RedisCluster RedisCluster `yaml:"redisCluster"`
	Gorm         Gorm         `yaml:"gorm"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *CacheServiceSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *CacheServiceSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the CacheServiceSetting default value if user not configured.
func (s *CacheServiceSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.Sharding.trySetDefault()
	s.RedisCluster.trySetDefault()
	s.Gorm.trySetDefault()
}

// Validate CacheServiceSetting option.
func (s CacheServiceSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Sharding.validate(); err != nil {
		return err
	}

	if err := s.RedisCluster.validate(); err != nil {
		return err
	}

	if err := s.Gorm.validate(); err != nil {
		return err
	}

	return nil
}

// ConfigServerSetting defines config server used setting options.
type ConfigServerSetting struct {
	Network      Network      `yaml:"network"`
	Service      Service      `yaml:"service"`
	Credential   Credential   `yaml:"credential"`
	Log          LogOption    `yaml:"log"`
	Repo         Repository   `yaml:"repository"`
	Esb          Esb          `yaml:"esb"`
	FeatureFlags FeatureFlags `yaml:"featureFlags"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *ConfigServerSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *ConfigServerSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the ConfigServerSetting default value if user not configured.
func (s *ConfigServerSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.FeatureFlags.trySetDefault()
}

// Validate ConfigServerSetting option.
func (s ConfigServerSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Repo.validate(); err != nil {
		return err
	}

	if err := s.Credential.validate(); err != nil {
		return err
	}

	if err := s.FeatureFlags.validate(); err != nil {
		return err
	}

	return nil
}

// DataServiceSetting defines cache service used setting options.
type DataServiceSetting struct {
	Network Network   `yaml:"network"`
	Service Service   `yaml:"service"`
	Log     LogOption `yaml:"log"`

	Credential         Credential         `yaml:"credential"`
	Sharding           Sharding           `yaml:"sharding"`
	Esb                Esb                `yaml:"esb"`
	Repo               Repository         `yaml:"repository"`
	Vault              Vault              `yaml:"vault"`
	FeatureFlags       FeatureFlags       `yaml:"featureFlags"`
	Gorm               Gorm               `yaml:"gorm"`
	CMDB               CMDBConfig         `yaml:"cmdb"`
	ITSM               ITSMConfig         `yaml:"itsm"`
	Crontab            CrontabConfig      `yaml:"crontab"`
	GSE                GSE                `yaml:"gse"`
	PushProvider       PushProvider       `yaml:"pushProvider"`
	TaskFramework      TaskFramework      `yaml:"taskFramework"`
	ComponentRateLimit ComponentRateLimit `yaml:"componentRateLimit"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *DataServiceSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *DataServiceSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the DataServiceSetting default value if user not configured.
func (s *DataServiceSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.Sharding.trySetDefault()
	s.Repo.trySetDefault()
	s.Vault.getConfigFromEnv()
	s.FeatureFlags.trySetDefault()
	s.Gorm.trySetDefault()
	s.Crontab.trySetDefault()
	s.GSE.getFromEnv()
	s.GSE.trySetDefault()
	s.CMDB.trySetDefault()
	s.TaskFramework.trySetDefault()
	s.ComponentRateLimit.trySetDefault()
}

// Validate DataServiceSetting option.
func (s DataServiceSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Sharding.validate(); err != nil {
		return err
	}

	if err := s.Esb.validate(); err != nil {
		return err
	}

	if err := s.Repo.validate(); err != nil {
		return err
	}

	if err := s.Vault.validate(); err != nil {
		return err
	}

	if err := s.FeatureFlags.validate(); err != nil {
		return err
	}

	if err := s.Gorm.validate(); err != nil {
		return err
	}

	if err := s.Crontab.validate(); err != nil {
		return err
	}

	if err := s.CMDB.validate(); err != nil {
		return err
	}

	if err := s.TaskFramework.validate(); err != nil {
		return err
	}

	if err := s.ComponentRateLimit.validate(); err != nil {
		return err
	}

	return nil
}

// FeedServerSetting defines feed server used setting options.
type FeedServerSetting struct {
	Network Network   `yaml:"network"`
	Service Service   `yaml:"service"`
	Log     LogOption `yaml:"log"`

	Repository         Repository          `yaml:"repository"`
	Esb                Esb                 `yaml:"esb"`
	BCS                BCS                 `yaml:"bcs"`
	GSE                GSE                 `yaml:"gse"`
	RedisCluster       RedisCluster        `yaml:"redisCluster"`
	FSLocalCache       FSLocalCache        `yaml:"fsLocalCache"`
	Downstream         Downstream          `yaml:"downstream"`
	MRLimiter          MatchReleaseLimiter `yaml:"matchReleaseLimiter"`
	RateLimiter        RateLimiter         `yaml:"rateLimiter"`
	Metric             Metric              `yaml:"metrics"`
	CMDB               CMDBConfig          `yaml:"cmdb"`
	ComponentRateLimit ComponentRateLimit  `yaml:"componentRateLimit"`
	// VerifyAgentIDBelongs defines apps that can download across different businesses
	VerifyAgentIDBelongs VerifyAgentIDBelongs `yaml:"verifyAgentIDBelongs"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *FeedServerSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *FeedServerSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the FeedServerSetting default value if user not configured.
func (s *FeedServerSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.FSLocalCache.trySetDefault()
	s.Downstream.trySetDefault()
	s.GSE.getFromEnv()
	// GSE defaults include async download v2 runtime defaults.
	s.GSE.trySetDefault()
	s.RedisCluster.trySetDefault()
	s.MRLimiter.trySetDefault()
	s.RateLimiter.trySetDefault()
	s.VerifyAgentIDBelongs.trySetDefault()
	s.ComponentRateLimit.trySetDefault()
}

// Validate FeedServerSetting option.
func (s FeedServerSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Repository.validate(); err != nil {
		return err
	}

	if err := s.FSLocalCache.validate(); err != nil {
		return err
	}

	if err := s.Downstream.validate(); err != nil {
		return err
	}

	if err := s.MRLimiter.validate(); err != nil {
		return err
	}

	if err := s.RateLimiter.validate(); err != nil {
		return err
	}

	if err := s.Esb.validate(); err != nil {
		return err
	}

	if err := s.GSE.validate(); err != nil {
		return err
	}

	if err := s.RedisCluster.validate(); err != nil {
		return err
	}

	if err := s.ComponentRateLimit.validate(); err != nil {
		return err
	}

	return nil
}

// FeedProxySetting defines feed proxy used setting options.
type FeedProxySetting struct {
	Network Network   `yaml:"network"`
	Log     LogOption `yaml:"log"`

	Upstream Upstream `yaml:"upstream"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *FeedProxySetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *FeedProxySetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the FeedProxySetting default value if user not configured.
func (s *FeedProxySetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Log.trySetDefault()
	s.Upstream.trySetDefault()
}

// Validate FeedProxySetting option.
func (s FeedProxySetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Upstream.validate(); err != nil {
		return err
	}

	return nil
}

// Upstream defines feed proxy upstream setting.
type Upstream struct {
	FeedServerHost string      `yaml:"feedServerHost"`
	BkRepoHost     string      `yaml:"bkRepoHost"`
	CosHost        string      `yaml:"cosHost"`
	StorageType    StorageMode `yaml:"storageType"`
}

func (u *Upstream) trySetDefault() {
	if u.StorageType == "" {
		u.StorageType = BkRepo
	}
}

func (u *Upstream) validate() error {
	if u.FeedServerHost == "" {
		return errors.New("feedServerHost can not be empty")
	}
	switch u.StorageType {
	case BkRepo:
		if u.BkRepoHost == "" {
			return errors.New("bkRepoHost can not be empty")
		}
		if err := validateFeedProxyHost(u.BkRepoHost, "bkRepoHost"); err != nil {
			return err
		}
	case S3:
		if u.CosHost == "" {
			return errors.New("cosHost can not be empty")
		}
		if err := validateFeedProxyHost(u.CosHost, "cosHost"); err != nil {
			return err
		}
	default:
		return errors.New("invalid storageType")
	}
	return nil
}

func validateFeedProxyHost(raw, name string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return errors.New(name + " must contain only scheme and host")
	}
	return nil
}

// VaultServerSetting defines cache service used setting options.
type VaultServerSetting struct {
	Network    Network    `yaml:"network"`
	Service    Service    `yaml:"service"`
	Log        LogOption  `yaml:"log"`
	Credential Credential `yaml:"credential"`
	Sharding   Sharding   `yaml:"sharding"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *VaultServerSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *VaultServerSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the VaultServerSetting default value if user not configured.
func (s *VaultServerSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.Sharding.trySetDefault()
}

// Validate VaultServerSetting option.
func (s VaultServerSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	if err := s.Sharding.validate(); err != nil {
		return err
	}

	return nil
}

// VaultSidecarSetting defines vault sidecar used setting options.
type VaultSidecarSetting struct {
	Network Network   `yaml:"network"`
	Service Service   `yaml:"service"`
	Log     LogOption `yaml:"log"`
	Vault   Vault     `yaml:"vault"`
}

// trySetFlagBindIP try set flag bind ip.
func (s *VaultSidecarSetting) trySetFlagBindIP(ip net.IP) error {
	return s.Network.trySetFlagBindIP(ip)
}

// trySetFlagPort set http and grpc port
func (s *VaultSidecarSetting) trySetFlagPort(port, grpcPort int) error {
	return s.Network.trySetFlagPort(port, grpcPort)
}

// trySetDefault set the VaultSidecarSetting default value if user not configured.
func (s *VaultSidecarSetting) trySetDefault() {
	s.Network.trySetDefault()
	s.Service.trySetDefault()
	s.Log.trySetDefault()
	s.Vault.getConfigFromEnv()
}

// Validate VaultSidecarSetting option.
func (s VaultSidecarSetting) Validate() error {

	if err := s.Network.validate(); err != nil {
		return err
	}

	if err := s.Service.validate(); err != nil {
		return err
	}

	return nil
}
