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
	"fmt"

	"github.com/TencentBlueKing/bk-bscp/docs"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/v4/model"
)

// ReleaseSwagger 按配置同步网关：autoRegister 同步网关、环境与资源并发布版本，随后同步 MCP Server；
// 仅开启 autoRegisterMcp 时只同步 MCP Server
func ReleaseSwagger(esbOpt cc.Esb, apiGwOpt cc.ApiGateway, language, version string, iamV4 bool) error {
	if !apiGwOpt.AutoRegister && !apiGwOpt.AutoRegisterMcp {
		fmt.Println("api gateway auto register disabled, skip")
		return nil
	}

	gw, err := NewApiGw(esbOpt, apiGwOpt)
	if err != nil {
		return fmt.Errorf("init api gateway failed, err: %s", err.Error())
	}

	if apiGwOpt.AutoRegister {
		if err = releaseResources(gw, esbOpt, apiGwOpt, language, version); err != nil {
			return err
		}
		if iamV4 {
			if err = grantIAMCallback(gw, apiGwOpt.Name); err != nil {
				return err
			}
		}
	} else {
		fmt.Println("only sync mcp servers, skip gateway, stage and resources")
	}

	// MCP 同步要求资源已在该环境生效，因此在发布之后执行；失败不回滚已发布的资源版本
	if err = syncMcpServers(gw, apiGwOpt.Name, apiGwOpt.Env, esbOpt, apiGwOpt.Mcp); err != nil {
		return fmt.Errorf("%w: %s", ErrMcpSync, err.Error())
	}

	return nil
}

// releaseResources 同步网关、环境、资源与文档，并发布资源版本
// nolint:funlen
func releaseResources(gw ApiGw, esbOpt cc.Esb, apiGwOpt cc.ApiGateway, language, version string) error {
	fmt.Printf("release swagger docs, language: %s, version: %s\n", language, version)

	// 创建或者更新网关
	syncApiResp, err := gw.SyncApi(apiGwOpt.Name, &SyncApiReq{
		Description: apiGwOpt.Description,
		Maintainers: apiGwOpt.Maintainers,
		IsPublic:    true,
		ApiType:     apiTypeOfficial,
	})
	if err != nil {
		return fmt.Errorf("create or update gateway failed, err: %s", err.Error())
	}
	if syncApiResp.Code != 0 && syncApiResp.Data.ID == 0 {
		return fmt.Errorf("create or update gateway failed, err: %s", syncApiResp.Message)
	}

	// 同步环境
	syncStageResp, errS := gw.SyncStage(syncApiResp.Data.Name, &SyncStageReq{
		Name: apiGwOpt.Env,
		Vars: map[string]string{},
		ProxyHttp: ProxyHttp{
			Timeout: 600,
			Upstreams: Upstreams{
				Loadbalance: "roundrobin",
				Hosts: []Host{{
					Host:   esbOpt.BscpHost,
					Weight: 100,
				}},
			},
			TransformHeaders: TransformHeaders{
				Set:    map[string]string{},
				Delete: []string{},
			},
		},
	})
	if errS != nil {
		return fmt.Errorf("sync stage failed, err: %s", errS.Error())
	}
	if syncStageResp.Code != 0 && syncStageResp.Data.ID == 0 {
		return fmt.Errorf("sync stage failed, err: %s", syncStageResp.Message)
	}

	// 定义需要同步的 swagger 文件路径（使用 mixin + inject 后的最终产物）
	swaggerFiles := []string{
		"swagger/bkapigw/swagger.json",
	}

	// 同步资源和文档导入
	for _, file := range swaggerFiles {
		data, errF := docs.Assets.ReadFile(file)
		if errF != nil {
			return fmt.Errorf("read swagger file %s failed, err: %s", file, errF.Error())
		}

		// 路由变更时按同名 operationId 原地更新，保留网关资源 ID 和已有授权。
		syncResourcesResp, errS := gw.SyncResources(syncApiResp.Data.Name, &SyncResourcesReq{
			Content:          string(data),
			Delete:           false,
			AllowRouteChange: true,
		})
		if errS != nil {
			return fmt.Errorf("sync resource from %s failed, err: %s", file, errS.Error())
		}
		if syncResourcesResp.Code != 0 {
			return fmt.Errorf("sync resource from %s failed, err: %s", file, syncResourcesResp.Message)
		}

		importResp, errI := gw.ImportResourceDocsBySwagger(syncApiResp.Data.Name, &ImportResourceDocsBySwaggerReq{
			Language: language,
			Swagger:  string(data),
		})
		if errI != nil {
			return fmt.Errorf("import swagger docs from %s failed, err: %s", file, errI.Error())
		}
		if importResp.Code != 0 {
			return fmt.Errorf("import swagger docs from %s failed, err: %s", file, importResp.Message)
		}
	}

	// 获取资源最新版本
	lrvResp, err := gw.GetLatestResourceVersion(syncApiResp.Data.Name)
	if err != nil {
		return fmt.Errorf("get latest resource version failed, err: %s", err.Error())
	}
	if lrvResp.Code != 0 {
		return fmt.Errorf("get latest resource version failed, err: %s", lrvResp.Message)
	}

	// 如果版本为空或者自定义版本和当前版本不一致时创建版本
	if version == "" || version != lrvResp.Data.Version {
		// 创建资源版本
		createResourceVersionResp, cErr := gw.CreateResourceVersion(syncApiResp.Data.Name, &CreateResourceVersionReq{
			Version: version,
			Title:   fmt.Sprintf("%s 版本", version),
			Comment: "正式环境",
		})
		if cErr != nil {
			return fmt.Errorf("create resource version failed, err: %s", cErr.Error())
		}
		if createResourceVersionResp.Code != 0 && createResourceVersionResp.Data.ID == 0 {
			return fmt.Errorf("create resource version failed, err: %s", createResourceVersionResp.Message)
		}
		version = createResourceVersionResp.Data.Version
	}

	// 发布版本
	releaseResp, err := gw.Release(syncApiResp.Data.Name, &ReleaseReq{
		Version:    version,
		StageNames: []string{apiGwOpt.Env},
		Comment:    fmt.Sprintf("发布 %s 版本", version),
	})
	if err != nil {
		return fmt.Errorf("release failed, err: %s", err.Error())
	}
	if releaseResp.Code != 0 {
		return fmt.Errorf("release failed, err: %s", releaseResp.Message)
	}

	fmt.Println("swagger sync successful")
	return nil
}

// grantIAMCallback 只授予资源回调，不复用 MCP 的应用名单或资源集合。
func grantIAMCallback(gw ApiGw, name string) error {
	for _, app := range model.CallbackAppCodes() {
		_, err := gw.GrantPermissions(name, &GrantPermissionsReq{
			TargetAppCode:  app,
			GrantDimension: grantDimensionResource,
			ResourceNames:  []string{"Auth_PullResource"},
		})
		if err != nil {
			return fmt.Errorf("grant IAM callback to %s: %w", app, err)
		}
	}
	return nil
}
