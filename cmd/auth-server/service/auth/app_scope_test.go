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

package auth

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	pbapp "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/app"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
)

// fakeAppDS 提供服务归属、环境路径与默认归属查询，其余方法由嵌入的接口兜底。
type fakeAppDS struct {
	pbds.DataClient

	apps  map[uint32]*pbapp.App
	calls int
	err   error

	environmentInfos map[uint32]*pbds.InstanceInfo
	environmentCalls int
	environmentErr   error

	projectInfos map[uint32]*pbds.InstanceInfo
	projectCalls int
	projectErr   error

	// defaults 是业务 ID 到默认项目/环境的映射
	defaults     map[uint32]*pbds.GetDefaultProjectEnvResp
	defaultCalls int

	// projectDefaultEnvs 是项目 ID 到该项目默认环境 ID 的映射
	projectDefaultEnvs     map[uint32]uint32
	projectDefaultEnvCalls int
}

func (f *fakeAppDS) GetDefaultEnvironment(_ context.Context, in *pbds.GetDefaultEnvironmentReq,
	_ ...grpc.CallOption) (*pbds.GetDefaultEnvironmentResp, error) {

	f.projectDefaultEnvCalls++
	return &pbds.GetDefaultEnvironmentResp{Id: f.projectDefaultEnvs[in.GetProjectId()]}, nil
}

func (f *fakeAppDS) GetDefaultProjectEnv(_ context.Context, in *pbds.GetDefaultProjectEnvReq,
	_ ...grpc.CallOption) (*pbds.GetDefaultProjectEnvResp, error) {

	f.defaultCalls++
	if resp, ok := f.defaults[in.BizId]; ok {
		return resp, nil
	}

	return &pbds.GetDefaultProjectEnvResp{}, nil
}

func (f *fakeAppDS) FetchInstanceInfo(_ context.Context, in *pbds.FetchInstanceInfoReq,
	_ ...grpc.CallOption) (*pbds.FetchInstanceInfoResp, error) {

	switch in.GetResourceType() {
	case string(meta.App):
		return f.fetchAppInfo(in)
	case string(meta.Project):
		return f.fetchProjectInfo(in)
	default:
		return f.fetchEnvironmentInfo(in)
	}
}

// fetchProjectInfo 按项目真实归属返回业务路径；项目不存在时不出现在返回结果里。
func (f *fakeAppDS) fetchProjectInfo(in *pbds.FetchInstanceInfoReq) (*pbds.FetchInstanceInfoResp, error) {
	f.projectCalls++
	if f.projectErr != nil {
		return nil, f.projectErr
	}

	resp := &pbds.FetchInstanceInfoResp{}
	for _, id := range in.GetIds() {
		projectID, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			continue
		}
		if info, ok := f.projectInfos[uint32(projectID)]; ok {
			resp.Details = append(resp.Details, info)
		}
	}

	return resp, nil
}

// fetchEnvironmentInfo 按环境真实归属返回业务/项目路径。
func (f *fakeAppDS) fetchEnvironmentInfo(in *pbds.FetchInstanceInfoReq) (*pbds.FetchInstanceInfoResp, error) {
	f.environmentCalls++
	if f.environmentErr != nil {
		return nil, f.environmentErr
	}

	resp := &pbds.FetchInstanceInfoResp{}
	for _, id := range in.GetIds() {
		envID, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			continue
		}
		if info, ok := f.environmentInfos[uint32(envID)]; ok {
			resp.Details = append(resp.Details, info)
		}
	}
	return resp, nil
}

// fetchAppInfo 按服务自身归属拼出三级 path；服务不存在时不出现在返回结果里。
func (f *fakeAppDS) fetchAppInfo(in *pbds.FetchInstanceInfoReq) (*pbds.FetchInstanceInfoResp, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}

	resp := &pbds.FetchInstanceInfoResp{}
	for _, id := range in.GetIds() {
		appID, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			continue
		}
		app, ok := f.apps[uint32(appID)]
		if !ok {
			continue
		}

		resp.Details = append(resp.Details, &pbds.InstanceInfo{
			Id: id,
			Path: []string{fmt.Sprintf("/biz,%d/project,%d/environment,%d/",
				app.GetBizId(), app.GetProjectId(), app.GetEnvId())},
		})
	}

	return resp, nil
}

// newAppScopeAuth 构造按新拓扑、开启项目/环境维度校验的 Auth，便于验证完整归属补齐。
func newAppScopeAuth(ds pbds.DataClient) *Auth {
	return &Auth{
		ds:             ds,
		projectEnvAuth: true,
		appScopes:      newAppScopeCache(),
		defaultScopes:  newDefaultScopeCache(),
	}
}

func appResource(action meta.Action, appID uint32) *meta.ResourceAttribute {
	return &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.App, Action: action, ResourceID: appID},
		BizID: 100001,
	}
}

// 服务维度鉴权必须补齐项目与环境归属，路径才能拼成三级。
func TestFillAppScope(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001, ProjectId: 40001, EnvId: 50001},
	}}
	a := newAppScopeAuth(ds)

	res := appResource(meta.View, 30001)
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, uint32(40001), res.ProjectID)
	require.Equal(t, uint32(50001), res.EnvironmentID)

	// 同一批内相同服务只回查一次
	require.Equal(t, 1, ds.calls)

	// 命中缓存后不再请求 data-service
	another := appResource(meta.Update, 30001)
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{another}))
	require.Equal(t, uint32(50001), another.EnvironmentID)
	require.Equal(t, 1, ds.calls)
}

// 服务创建与列表按业务维度授权，不针对具体实例，不需要回查归属。
func TestFillAppScopeSkipsBizScopedActions(t *testing.T) {
	ds := &fakeAppDS{}
	a := newAppScopeAuth(ds)

	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{
		appResource(meta.Create, 0),
		appResource(meta.Find, 0),
	}))
	require.Zero(t, ds.calls)
}

// 调用方声明的业务与服务归属不一致时直接拒绝：不得用服务归属覆盖后继续判定，
// 否则传入错误业务也能凭服务的真实业务授权放行。清空归属退化为无权限。
// 开启与关闭项目/环境维度校验时都必须拒绝，关闭时业务是唯一的鉴权维度。
func TestFillAppScopeDeniesMismatchedBiz(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
			30001: {Id: 30001, BizId: 100001, ProjectId: 40001, EnvId: 50001},
		}}
		a := newAppScopeAuth(ds)
		a.projectEnvAuth = enabled

		res := appResource(meta.View, 30001)
		res.BizID = 200002
		res.ProjectID = 40001
		res.EnvironmentID = 50001
		require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))

		require.Zero(t, res.BizID, "projectEnvAuth=%v", enabled)
		require.Zero(t, res.ProjectID, "projectEnvAuth=%v", enabled)
		require.Zero(t, res.EnvironmentID, "projectEnvAuth=%v", enabled)
	}
}

// 不一致的服务被清空归属后不能被 alignServiceScopedViews 当作有效服务归属，
// 同批正常服务的项目/环境查看资源仍需保留自身的业务归属。
func TestFillAppScopeMismatchedBizDoesNotPolluteBatch(t *testing.T) {
	ds := &fakeAppDS{
		apps: map[uint32]*pbapp.App{
			30001: {Id: 30001, BizId: 100002, ProjectId: 40002, EnvId: 50002},
			30002: {Id: 30002, BizId: 100001, ProjectId: 40001, EnvId: 50001},
		},
		projectInfos: map[uint32]*pbds.InstanceInfo{
			40001: {Id: "40001", Path: []string{"/biz,100001/"}},
		},
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50001: {Id: "50001", Path: []string{"/biz,100001/project,40001/"}},
		},
	}
	a := newAppScopeAuth(ds)

	mismatch := &meta.ResourceAttribute{
		Basic:         meta.Basic{Type: meta.App, Action: meta.Update, ResourceID: 30001},
		BizID:         100001,
		ProjectID:     40001,
		EnvironmentID: 50001,
	}
	normalApp := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.App, Action: meta.Update, ResourceID: 30002},
		BizID: 100001,
	}
	projectRes := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40001},
		BizID:     100001,
		ProjectID: 40001,
	}
	envRes := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(),
		[]*meta.ResourceAttribute{mismatch, normalApp, projectRes, envRes}))

	require.Zero(t, mismatch.BizID)
	require.Zero(t, mismatch.ProjectID)
	require.Zero(t, mismatch.EnvironmentID)
	require.Equal(t, uint32(100001), projectRes.BizID)
	require.Equal(t, uint32(40001), projectRes.ResourceID)
	require.Equal(t, uint32(100001), envRes.BizID)
	require.Equal(t, uint32(50001), envRes.ResourceID)
}

// 调用方传入的 project/env 不能作数：即使都有值，也必须按服务 ID 回查并用真实值覆盖。
// 否则 CheckPermission 这类由前端提交 resources 的接口可以伪造归属，让服务 X 命中环境 E 的授权。
func TestFillAppScopeOverridesRequestedScope(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001, ProjectId: 40001, EnvId: 50001},
	}}
	a := newAppScopeAuth(ds)

	res := appResource(meta.View, 30001)
	res.ProjectID = 40099
	res.EnvironmentID = 50099
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, 1, ds.calls, "带了归属也必须回查")
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, uint32(40001), res.ProjectID, "项目必须取自服务自身归属")
	require.Equal(t, uint32(50001), res.EnvironmentID, "环境必须取自服务自身归属")
}

// 服务不存在时清空归属，退化为无权限，而不是带着调用方给的值继续鉴权。
// 开启项目/环境维度校验时业务也要清空：只清项目/环境会拼出
// /biz,{请求的biz}/project,0/environment,0/，业务维度的授权仍会经路径继承放行。
func TestFillAppScopeDropsScopeWhenAppUnknown(t *testing.T) {
	a := newAppScopeAuth(&fakeAppDS{})

	res := appResource(meta.View, 39999)
	res.ProjectID = 40001
	res.EnvironmentID = 50001
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Zero(t, res.BizID)
	require.Zero(t, res.ProjectID)
	require.Zero(t, res.EnvironmentID)
}

// 关闭项目/环境维度校验时没有项目/环境模型，服务查不到归属只退化为业务维度，
// 保留调用方声明的业务，不能因此把业务维度也判死。
func TestFillAppScopeKeepsBizWhenAppUnknownAndDisabled(t *testing.T) {
	a := newAppScopeAuth(&fakeAppDS{})
	a.projectEnvAuth = false

	res := appResource(meta.View, 39999)
	res.ProjectID = 40001
	res.EnvironmentID = 50001
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(100001), res.BizID)
	require.Zero(t, res.ProjectID)
	require.Zero(t, res.EnvironmentID)
}

// 同一批次混入归属不同的多个服务时，项目/环境查看统一取第一个服务的归属（fail-closed），
// 不因批次混合而放开：服务内资源的鉴权主体仍是服务自身。
func TestAlignServiceScopedViewsUsesFirstAppScope(t *testing.T) {
	res := []*meta.ResourceAttribute{
		appResource(meta.View, 30001),
		meta.ProjectViewResource(100001, 40002),
		meta.EnvironmentViewResource(100001, 50002),
		appResource(meta.View, 30002),
		meta.ProjectViewResource(100001, 40002),
		meta.EnvironmentViewResource(100001, 50002),
	}
	// fillAppScope 已按服务自身归属写入
	res[0].ProjectID, res[0].EnvironmentID = 40001, 50001
	res[3].ProjectID, res[3].EnvironmentID = 40002, 50002

	alignServiceScopedViews(testKit(), res)

	require.Equal(t, uint32(40001), res[1].ResourceID, "项目查看取第一个服务的项目")
	require.Equal(t, uint32(50001), res[2].ResourceID, "环境查看取第一个服务的环境")
	require.Equal(t, uint32(100001), res[2].BizID)
	// 第二个服务对应的查看资源同样被收敛到第一个服务的归属，宁可少放行也不放开
	require.Equal(t, uint32(40001), res[4].ResourceID)
	require.Equal(t, uint32(50001), res[5].ResourceID)
}

// 只有查看动作会被收敛；写动作的项目/环境资源不参与服务内资源的附加收敛。
func TestAlignServiceScopedViewsSkipsNonViewResources(t *testing.T) {
	res := []*meta.ResourceAttribute{
		appResource(meta.View, 30001),
		{Basic: meta.Basic{Type: meta.Project, Action: meta.Update, ResourceID: 40002}, BizID: 100001},
	}
	res[0].ProjectID, res[0].EnvironmentID = 40001, 50001

	alignServiceScopedViews(testKit(), res)

	require.Equal(t, uint32(40002), res[1].ResourceID, "写动作保持调用方声明的实例")
}

// 批次里没有可用的服务归属时，项目/环境资源保持原样（如项目、环境自身的接口）。
func TestAlignServiceScopedViewsNoAppKeepsResources(t *testing.T) {
	projectRes := meta.ProjectViewResource(100001, 40002)

	alignServiceScopedViews(testKit(), []*meta.ResourceAttribute{projectRes})

	require.Equal(t, uint32(40002), projectRes.ResourceID)
	require.Equal(t, uint32(40002), projectRes.ProjectID)
}

// 同一批内的多个服务合并成一次批量回查，不逐个串行请求 data-service。
func TestFillAppScopeBatchLookup(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001, ProjectId: 40001, EnvId: 50001},
		30002: {Id: 30002, BizId: 100001, ProjectId: 40002, EnvId: 50002},
	}}
	a := newAppScopeAuth(ds)

	res := []*meta.ResourceAttribute{
		appResource(meta.View, 30001),
		appResource(meta.Update, 30002),
		appResource(meta.Delete, 30001),
	}
	require.NoError(t, a.fillAppScope(testKit(), res))

	require.Equal(t, 1, ds.calls)
	require.Equal(t, uint32(50001), res[0].EnvironmentID)
	require.Equal(t, uint32(40002), res[1].ProjectID)
	require.Equal(t, uint32(50001), res[2].EnvironmentID)
}

// 回查失败必须让鉴权失败，不能带着不完整路径放行。
func TestFillAppScopePropagatesError(t *testing.T) {
	ds := &fakeAppDS{err: context.Canceled}
	a := newAppScopeAuth(ds)

	require.Error(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{appResource(meta.View, 30001)}))
}

// 服务归属缺失时保持为空，由鉴权路径缺失退化为无权限，不能兜底到默认项目/环境。
func TestFillAppScopeKeepsEmptyWhenNoScope(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001},
	}}
	a := newAppScopeAuth(ds)

	res := appResource(meta.View, 30001)
	require.NoError(t, a.fillAppScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Zero(t, res.ProjectID)
	require.Zero(t, res.EnvironmentID)

	// 不再回查默认项目/环境
	require.Zero(t, ds.defaultCalls)
}

// 已知环境时按真实父项目补齐，未指定目标实例时才使用默认项目/环境。
func TestFillResourceScopeFillsDefaultsForEnvironment(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50001: {Id: "50001", Path: []string{"/biz,100001/project,40001/"}},
		},
		defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
			100001: {ProjectId: 40000, EnvId: 50000},
		},
	}
	a := newAppScopeAuth(ds)

	// 已知环境所属的项目不是业务默认项目。
	res := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Equal(t, uint32(40001), res.ProjectID)
	require.Equal(t, uint32(50001), res.ResourceID)

	// 项目与环境都没传时取默认项目与默认环境
	empty := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.Update},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{empty}))
	require.Equal(t, uint32(40000), empty.ProjectID)
	require.Equal(t, uint32(50000), empty.ResourceID)

	// 默认归属按业务缓存，同业务多次补齐只回查一次
	require.Equal(t, 1, ds.defaultCalls)
	require.Equal(t, 1, ds.environmentCalls)
}

func TestFillResourceScopeDoesNotDefaultParentForUnknownEnvironment(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)
	res := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001},
		BizID: 100001,
	}

	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Zero(t, res.ProjectID)
	require.Equal(t, uint32(50001), res.ResourceID)
	require.Zero(t, ds.defaultCalls)
}

// 请求同时带了业务与项目也要回查：权限中心不反查拓扑，路径若取请求里的项目，
// 拥有项目 40001 权限的调用方可以拿项目 40002 的环境 ID 拼出项目 40001 的路径。
func TestFillResourceScopeOverridesRequestedParentForExistingEnvironment(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Environment, Action: meta.Delete, ResourceID: 50002},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, 1, ds.environmentCalls, "已有环境实例必须按环境 ID 回查")
	require.Equal(t, uint32(40002), res.ProjectID, "父项目必须取自环境自身路径")
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, uint32(50002), res.ResourceID)
}

// 回查不到父级时，请求里声明的业务与项目必须丢掉，让鉴权路径缺失退化为无权限，
// 而不是按请求给出的项目拼出可以命中他人授权的路径。
func TestFillResourceScopeDropsRequestedParentWhenEnvironmentUnknown(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50099},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Zero(t, res.BizID)
	require.Zero(t, res.ProjectID)
	require.Zero(t, ds.defaultCalls, "已知实例解析不出父级时不能兜底到默认项目")
}

// 服务创建按目标环境授权：祖先取目标环境的真实项目，而不是请求里的 project_id。
func TestFillResourceScopeAppCreateUsesTargetEnvironmentParent(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.App, Action: meta.Create, ResourceID: 50002},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(40002), res.ProjectID)
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, uint32(50002), res.EnvironmentID, "环境 ID 即资源实例 ID")
}

// 服务创建只声明 environment_id 时必须按该环境鉴权：按「未指定目标环境」处理会被补成
// 业务默认环境，用户在默认环境有权限、在声明的环境没有权限时也会被判为有权限。
func TestFillResourceScopeAppCreateUsesDeclaredEnvironment(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
		defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
			100001: {ProjectId: 40001, EnvId: 50000},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:         meta.Basic{Type: meta.App, Action: meta.Create},
		BizID:         100001,
		ProjectID:     40001,
		EnvironmentID: 50002,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(50002), res.ResourceID, "environment_id 即目标环境")
	require.Equal(t, uint32(40002), res.ProjectID, "项目祖先取自目标环境的真实路径")
	require.Equal(t, uint32(100001), res.BizID)
	require.Zero(t, ds.defaultCalls, "不得回退到业务默认环境")
}

// 声明的环境回查不到父级时清空归属，不能悄悄换成默认环境放行。
func TestFillResourceScopeAppCreateDropsDeclaredEnvironmentWhenUnknown(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40001, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:         meta.Basic{Type: meta.App, Action: meta.Create},
		BizID:         100001,
		ProjectID:     40001,
		EnvironmentID: 50099,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(50099), res.ResourceID)
	require.Zero(t, res.BizID)
	require.Zero(t, res.ProjectID)
	require.Zero(t, ds.defaultCalls)
}

// 环境资源只声明 environment_id 时必须按该环境鉴权：按「未指定实例」处理会退回业务默认环境，
// 切换任意环境都拿默认环境（Default）去校验，申请链接里的资源名也永远停在默认环境。
func TestFillResourceScopeEnvironmentUsesDeclaredEnvironment(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
		defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
			100001: {ProjectId: 40001, EnvId: 50000},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:         meta.Basic{Type: meta.Environment, Action: meta.View},
		BizID:         100001,
		ProjectID:     40001,
		EnvironmentID: 50002,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(50002), res.ResourceID, "environment_id 即环境实例")
	require.Equal(t, uint32(40002), res.ProjectID, "项目祖先取自环境自身的真实路径")
	require.Equal(t, uint32(100001), res.BizID)
	require.Zero(t, ds.defaultCalls, "不得回退到业务默认环境")
}

// 开关关闭时项目/环境资源本身不参与鉴权，不做无谓的回查与默认归属补齐。
func TestFillResourceScopeSkipsProjectEnvironmentLookupWhenAuthDisabled(t *testing.T) {
	ds := &fakeAppDS{}
	a := newAppScopeAuth(ds)
	a.projectEnvAuth = false

	resources := []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40001}, BizID: 100001},
		{Basic: meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001}, BizID: 100001},
		{Basic: meta.Basic{Type: meta.Environment, Action: meta.Create}, BizID: 100001},
	}
	require.NoError(t, a.fillResourceScope(testKit(), resources))

	require.Zero(t, ds.environmentCalls)
	require.Zero(t, ds.defaultCalls)
	require.Zero(t, resources[0].ProjectID)
}

// 开关关闭时没有项目/环境模型，服务创建只按业务维度处理：不解析目标环境、不回查环境父级、
// 也不做默认环境补齐，请求声明的业务与归属保持原样。
func TestFillResourceScopeAppCreateSkipsEnvironmentWhenAuthDisabled(t *testing.T) {
	ds := &fakeAppDS{
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
		defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
			100001: {ProjectId: 40001, EnvId: 50000},
		},
	}
	a := newAppScopeAuth(ds)
	a.projectEnvAuth = false

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.App, Action: meta.Create, ResourceID: 50002},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Zero(t, ds.environmentCalls)
	require.Zero(t, ds.defaultCalls)
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, uint32(40001), res.ProjectID)
}

func TestFillResourceScopePropagatesEnvironmentLookupError(t *testing.T) {
	ds := &fakeAppDS{environmentErr: context.Canceled}
	a := newAppScopeAuth(ds)
	res := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001},
		BizID: 100001,
	}

	require.ErrorIs(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}), context.Canceled)
	require.Zero(t, ds.defaultCalls)
}

// 创建环境时资源实例就是所属项目，project_id 与 resource_id 必须同时有值。
func TestFillResourceScopeEnvironmentCreateKeepsProjectAsInstance(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.Create, ResourceID: 40001},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Equal(t, uint32(40001), res.ProjectID)
	require.Equal(t, uint32(40001), res.ResourceID)

	// 两侧都为空时取默认项目；资源实例仍是项目，不能退化成默认环境
	empty := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Environment, Action: meta.Create},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{empty}))
	require.Equal(t, uint32(40000), empty.ProjectID)
	require.Equal(t, uint32(40000), empty.ResourceID)
}

// 服务创建按目标环境授权：未传目标环境时按默认环境与默认项目补齐。
func TestFillResourceScopeAppCreateUsesDefaultEnvironment(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := appResource(meta.Create, 0)
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Equal(t, uint32(40000), res.ProjectID)
	require.Equal(t, uint32(50000), res.ResourceID)
	require.Equal(t, uint32(50000), res.EnvironmentID)
}

// 只声明项目、没声明环境时取该项目的默认环境，不能退回业务默认环境：
// 业务默认环境属于另一个项目，拼出来的「项目 A + 项目 B 的环境」会让在 B 有权限的用户
// 在 A 上被判为有权限（新建服务按钮放行、申请弹窗无数据、申请链接为空）。
func TestFillResourceScopeUsesDeclaredProjectDefaultEnvironment(t *testing.T) {
	for _, action := range []struct {
		name string
		res  func() *meta.ResourceAttribute
	}{
		{"app create", func() *meta.ResourceAttribute {
			return &meta.ResourceAttribute{
				Basic: meta.Basic{Type: meta.App, Action: meta.Create}, BizID: 100001, ProjectID: 40001}
		}},
		{"environment view", func() *meta.ResourceAttribute {
			return &meta.ResourceAttribute{
				Basic: meta.Basic{Type: meta.Environment, Action: meta.View}, BizID: 100001, ProjectID: 40001}
		}},
	} {
		t.Run(action.name, func(t *testing.T) {
			ds := &fakeAppDS{
				environmentInfos: map[uint32]*pbds.InstanceInfo{
					50011: {Id: "50011", Path: []string{"/biz,100001/project,40001/"}},
				},
				defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
					100001: {ProjectId: 40000, EnvId: 50000},
				},
				projectDefaultEnvs: map[uint32]uint32{40001: 50011},
			}
			a := newAppScopeAuth(ds)

			res := action.res()
			require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

			require.Equal(t, uint32(50011), res.ResourceID, "目标环境是声明项目的默认环境")
			require.Equal(t, uint32(40001), res.ProjectID)
			require.Equal(t, uint32(100001), res.BizID)
			require.Zero(t, ds.defaultCalls, "不得回退到业务默认环境")
		})
	}
}

// 声明的项目查不到默认环境时判为无权限，同样不能换成业务默认环境。
func TestFillResourceScopeDropsScopeWhenDeclaredProjectHasNoDefaultEnvironment(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.App, Action: meta.Create},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, 1, ds.projectDefaultEnvCalls)
	require.Zero(t, res.ResourceID)
	require.Zero(t, res.ProjectID)
	require.Zero(t, res.BizID)
	require.Zero(t, ds.defaultCalls)
}

// 项目按实例授权：project_id 与 resource_id 互补，都为空时取默认项目。
func TestFillResourceScopeProjectSyncsInstanceID(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40001},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))
	require.Equal(t, uint32(40001), res.ProjectID)
	require.Equal(t, uint32(40001), res.ResourceID)

	empty := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Project, Action: meta.Delete},
		BizID: 100001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{empty}))
	require.Equal(t, uint32(40000), empty.ProjectID)
	require.Equal(t, uint32(40000), empty.ResourceID)
}

// 服务归属缺失时不写缓存：历史服务还没绑定项目/环境时若把空归属固化下来，
// 补上归属后也要等 TTL 过期才恢复鉴权，期间会持续按空路径拒绝。
func TestLookupAppScopes_SkipsCachingEmptyScope(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001},
	}}
	a := newAppScopeAuth(ds)

	for i := 0; i < 2; i++ {
		scopes, err := a.lookupAppScopes(testKit(), []uint32{30001})
		require.NoError(t, err)
		require.Zero(t, scopes[30001].projectID)
		require.Zero(t, scopes[30001].envID)
	}

	require.Equal(t, 2, ds.calls, "empty scope must not be cached")
}

// 归属完整的服务写缓存，同一服务只回查一次。
func TestLookupAppScopes_CachesResolvedScope(t *testing.T) {
	ds := &fakeAppDS{apps: map[uint32]*pbapp.App{
		30001: {Id: 30001, BizId: 100001, ProjectId: 40001, EnvId: 50001},
	}}
	a := newAppScopeAuth(ds)

	for i := 0; i < 2; i++ {
		scopes, err := a.lookupAppScopes(testKit(), []uint32{30001})
		require.NoError(t, err)
		require.Equal(t, uint32(40001), scopes[30001].projectID)
		require.Equal(t, uint32(50001), scopes[30001].envID)
	}

	require.Equal(t, 1, ds.calls, "resolved scope should be cached")
}

// TestDefaultScopeOf_SkipsCachingEmptyScope 默认归属缺失时不写缓存，
// 否则一次异常会在整段 TTL 内把该业务的鉴权固化为无权限。
func TestDefaultScopeOf_SkipsCachingEmptyScope(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{}}
	a := newAppScopeAuth(ds)

	for i := 0; i < 2; i++ {
		scope, err := a.defaultScopeOf(testKit(), 100001)
		require.NoError(t, err)
		require.Zero(t, scope.projectID)
		require.Zero(t, scope.envID)
	}

	require.Equal(t, 2, ds.defaultCalls, "empty scope must not be cached")
}

// TestDefaultScopeOf_CachesResolvedScope 默认归属完整时写缓存，同一业务只回查一次。
func TestDefaultScopeOf_CachesResolvedScope(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	for i := 0; i < 2; i++ {
		scope, err := a.defaultScopeOf(testKit(), 100001)
		require.NoError(t, err)
		require.Equal(t, uint32(40000), scope.projectID)
		require.Equal(t, uint32(50000), scope.envID)
	}

	require.Equal(t, 1, ds.defaultCalls, "resolved scope should be cached")
}

// 项目维度与业务维度一样必须回查：权限中心不反查拓扑，路径若取请求里的 biz_id，
// 拥有业务 A 权限的调用方可以拿业务 B 的项目 ID 拼出业务 A 的路径。
func TestFillResourceScopeOverridesRequestedParentForProject(t *testing.T) {
	ds := &fakeAppDS{
		projectInfos: map[uint32]*pbds.InstanceInfo{
			40002: {Id: "40002", Path: []string{"/biz,100002/"}},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40002},
		BizID:     100001,
		ProjectID: 40002,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, 1, ds.projectCalls, "已有项目实例必须按项目 ID 回查")
	require.Equal(t, uint32(100002), res.BizID, "业务必须取自项目自身路径")
	require.Equal(t, uint32(40002), res.ResourceID)
}

// 回查不到项目时丢掉请求声明的业务，鉴权路径缺失退化为无权限，
// 而不是按请求里的业务拼出可以命中他人授权的路径。
func TestFillResourceScopeDropsRequestedBizWhenProjectUnknown(t *testing.T) {
	ds := &fakeAppDS{defaults: map[uint32]*pbds.GetDefaultProjectEnvResp{
		100001: {ProjectId: 40000, EnvId: 50000},
	}}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40099},
		BizID:     100001,
		ProjectID: 40099,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Zero(t, res.BizID)
	require.Zero(t, ds.defaultCalls, "已知实例解析不出父级时不能兜底到默认项目")
}

// 项目查看与环境查看必须跟服务的真实归属一致：
// 否则拥有项目 40001 查看权限的调用方可以拿项目 40002 下的服务 ID，
// 用 40001 的 project_view 放行对 40002 服务的配置操作。
func TestFillResourceScopeAlignsViewsToAppScope(t *testing.T) {
	ds := &fakeAppDS{
		apps: map[uint32]*pbapp.App{
			30001: {Id: 30001, BizId: 100001, ProjectId: 40002, EnvId: 50002},
		},
		projectInfos: map[uint32]*pbds.InstanceInfo{
			40001: {Id: "40001", Path: []string{"/biz,100001/"}},
			40002: {Id: "40002", Path: []string{"/biz,100001/"}},
		},
		environmentInfos: map[uint32]*pbds.InstanceInfo{
			50001: {Id: "50001", Path: []string{"/biz,100001/project,40001/"}},
			50002: {Id: "50002", Path: []string{"/biz,100001/project,40002/"}},
		},
	}
	a := newAppScopeAuth(ds)

	appRes := &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.App, Action: meta.Update, ResourceID: 30001},
		BizID: 100001,
	}
	projectRes := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40001},
		BizID:     100001,
		ProjectID: 40001,
	}
	envRes := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Environment, Action: meta.View, ResourceID: 50001},
		BizID:     100001,
		ProjectID: 40001,
	}

	require.NoError(t, a.fillResourceScope(testKit(),
		[]*meta.ResourceAttribute{appRes, projectRes, envRes}))

	require.Equal(t, uint32(40002), appRes.ProjectID, "服务归属必须回查到真实项目")
	require.Equal(t, uint32(50002), appRes.EnvironmentID, "服务归属必须回查到真实环境")
	require.Equal(t, uint32(40002), projectRes.ResourceID, "项目查看必须落在服务所属项目")
	require.Equal(t, uint32(50002), envRes.ResourceID, "环境查看必须落在服务所属环境")
	require.Equal(t, uint32(40002), envRes.ProjectID)
	require.Equal(t, uint32(100001), envRes.BizID)
}

// 批次内没有服务资源时（项目、环境自身的接口），视图资源保持回查结果，不被改写。
func TestFillResourceScopeKeepsProjectScopeWithoutApp(t *testing.T) {
	ds := &fakeAppDS{
		projectInfos: map[uint32]*pbds.InstanceInfo{
			40001: {Id: "40001", Path: []string{"/biz,100001/"}},
		},
	}
	a := newAppScopeAuth(ds)

	res := &meta.ResourceAttribute{
		Basic:     meta.Basic{Type: meta.Project, Action: meta.View, ResourceID: 40001},
		BizID:     100001,
		ProjectID: 40001,
	}
	require.NoError(t, a.fillResourceScope(testKit(), []*meta.ResourceAttribute{res}))

	require.Equal(t, uint32(40001), res.ResourceID)
	require.Equal(t, uint32(100001), res.BizID)
	require.Equal(t, 1, ds.projectCalls)
}
