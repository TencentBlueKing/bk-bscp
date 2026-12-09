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

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"

	"github.com/TencentBlueKing/bk-bscp/internal/runtime/brpc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbfs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/feed-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/runtime/jsoni"
	sfs "github.com/TencentBlueKing/bk-bscp/pkg/sf-share"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

var (
	// 老的请求,不使用中间件
	disabledMethod = map[string]struct{}{
		"/pbfs.Upstream/Handshake":            {},
		"/pbfs.Upstream/Messaging":            {},
		"/pbfs.Upstream/Watch":                {},
		"/pbfs.Upstream/PullAppFileMeta":      {},
		"/pbfs.Upstream/GetDownloadURL":       {},
		"/pbfs.Upstream/GetSingleFileContent": {},
	}
)

// ctxKey context key
type ctxKey int

const (
	credentialKey ctxKey = iota
	projectEnvKey
)

func withCredential(ctx context.Context, value *types.CredentialCache) context.Context {
	return context.WithValue(ctx, credentialKey, value)
}

// getCredential 包内私有方法断言, 认为一直可用
func getCredential(ctx context.Context) *types.CredentialCache {
	return ctx.Value(credentialKey).(*types.CredentialCache)
}

// projectEnv 凭据鉴权所在的项目和环境
type projectEnv struct {
	projectID uint32
	envID     uint32
}

func withProjectEnv(ctx context.Context, projectID, envID uint32) context.Context {
	return context.WithValue(ctx, projectEnvKey, projectEnv{projectID: projectID, envID: envID})
}

// getProjectEnv 获取鉴权阶段确定的项目和环境，下游读取数据必须使用该维度，不能再从请求中重新解析
func getProjectEnv(ctx context.Context) (uint32, uint32, bool) {
	pe, ok := ctx.Value(projectEnvKey).(projectEnv)
	return pe.projectID, pe.envID, ok
}

func getBearerToken(md metadata.MD) (string, error) {
	values := md.Get("authorization")
	if len(values) < 1 {
		return "", fmt.Errorf("missing authorization header")
	}

	authorizationHeader := values[0]
	authHeaderParts := strings.Split(authorizationHeader, " ")
	if len(authHeaderParts) != 2 || strings.ToLower(authHeaderParts[0]) != "bearer" {
		return "", fmt.Errorf("invalid authorization header format")
	}

	return authHeaderParts[1], nil
}

// httpGatewayFingerprint 是 HTTP 请求经 grpc-gateway 接入时合成的占位 fingerprint，
// 仅用于通过 SidecarMetaHeader.Validate 的非空校验，不参与任何鉴权逻辑。
const httpGatewayFingerprint = "http-gateway"

// authorize 鉴权并对 project/env 做来源归一化：
// RPC 请求的 project/env 来自 sidecar-meta header（项目名称和环境名称），请求体 AppMeta 显式携带时以 AppMeta 为准；
// HTTP 请求（grpc-gateway）没有该 header，则从请求的 AppMeta 中获取名称。
// 归一化后的名称会写回 sidecar-meta header，解析出的 projectID/envID 用于凭据查询并写入 ctx，
// 下游 handler 通过 getProjectEnv 读取，保证鉴权与读取数据使用同一项目/环境。
func (s *Service) authorize(ctx context.Context, req interface{}, bizID uint32) (context.Context, error) {
	return authorizeRequest(ctx, req, bizID, s.bll.AppCache(), s.bll.Auth())
}

// credentialGetter 按项目维度查询客户端凭据
type credentialGetter interface {
	GetCred(kt *kit.Kit, bizID, projectID uint32, token string) (*types.CredentialCache, error)
}

func authorizeRequest(ctx context.Context, req interface{}, bizID uint32, appCache AppCacheInterface,
	creds credentialGetter) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Aborted, "missing grpc metadata")
	}

	token, err := getBearerToken(md)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	kt := kit.FromGrpcContext(ctx)

	var (
		sm            *sfs.SidecarMetaHeader
		needWriteBack bool
	)

	if smHeaders := md.Get(constant.SidecarMetaKey); len(smHeaders) != 0 && len(smHeaders[0]) != 0 {
		metaHeader := smHeaders[0]
		sm = new(sfs.SidecarMetaHeader)
		if errJ := jsoni.UnmarshalFromString(metaHeader, sm); errJ != nil {
			return nil, fmt.Errorf("parse sidecar meta failed, err: %v", errJ)
		}

		// 请求体 AppMeta 中显式携带的 project_key/env_name 优先级高于 sidecar-meta header，
		// 凭据必须在最终读取数据的项目下校验，否则会出现按 header 项目鉴权、按 body 项目读数据的越权。
		if appMeta := extractAppMeta(req); appMeta != nil {
			if appMeta.GetProjectKey() != "" && appMeta.GetProjectKey() != sm.ProjectKey {
				sm.ProjectKey = appMeta.GetProjectKey()
				needWriteBack = true // 标记已被变更，避免后续二次 JSON 序列化对比
			}
			if appMeta.GetEnvName() != "" && appMeta.GetEnvName() != sm.EnvName {
				sm.EnvName = appMeta.GetEnvName()
				needWriteBack = true // 标记已被变更
			}
		}
	} else {
		// HTTP 请求无 sidecar-meta header，从 AppMeta 合成
		appMeta := extractAppMeta(req)
		if appMeta == nil {
			return nil, errors.New("invalid request without 'metadata' header from sidecar or valid AppMeta")
		}

		sm = &sfs.SidecarMetaHeader{
			BizID:       bizID,
			Fingerprint: httpGatewayFingerprint,
			ProjectKey:  appMeta.GetProjectKey(),
			EnvName:     appMeta.GetEnvName(),
			Token:       token,
		}
		needWriteBack = true
	}

	if errV := sm.Validate(); errV != nil {
		return nil, fmt.Errorf("invalid sidecar meta, err: %v", errV)
	}

	// 若补全了字段或本身无 header，则需要写回 incoming metadata，
	// 供后续 Interceptor 和 Handler 的 ParseFeedIncomingContext 使用。
	if needWriteBack {
		encoded, errE := sm.Encode()
		if errE != nil {
			return nil, fmt.Errorf("encode sidecar meta failed, err: %v", errE)
		}
		md = md.Copy()
		md.Set(constant.SidecarMetaKey, encoded)
		ctx = metadata.NewIncomingContext(ctx, md)
	}

	// 通过项目名称和环境名称解析出 projectID，用于凭据查询
	projectID, envID, err := appCache.ResolveProjectEnvByName(kt, bizID, sm.ProjectKey, sm.EnvName)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "resolve project/env by name failed, %v", err)
	}

	cred, err := creds.GetCred(kt, bizID, projectID, token)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, err
		}
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	if !cred.Enabled {
		return nil, status.Errorf(codes.PermissionDenied, "credential is disabled")
	}

	// 获取 scope 及鉴权所在的项目/环境，写到 ctx 供下一步处理
	ctx = withCredential(ctx, cred)
	ctx = withProjectEnv(ctx, projectID, envID)
	return ctx, nil
}

// 辅助函数：解耦并安全提取 AppMeta
func extractAppMeta(req interface{}) *pbfs.AppMeta {
	if am, ok := req.(interface{ GetAppMeta() *pbfs.AppMeta }); ok && am != nil {
		return am.GetAppMeta()
	}
	return nil
}

// FeedEnsureTenantInterceptor extracts biz_id from all requests (new + legacy) and resolves tenant_id.
func FeedEnsureTenantInterceptor(
	ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {

	svc, ok := info.Server.(*Service)
	if !ok {
		return handler(ctx, req)
	}

	bizID, _ := extractBizIDAndApp(req, info.FullMethod)
	if bizID != 0 {
		// 将 bizID 写入 context
		ctx = context.WithValue(ctx, constant.BizIDKey, bizID) //nolint:staticcheck
		// 用 rpc 请求的 context 构建 kit，此时的 kit 中没有 TenantID
		kt := kit.FromGrpcContext(ctx)
		// 通过业务id查询租户id
		if err := svc.bll.AppCache().EnsureTenantID(kt, bizID); err != nil {
			logs.Errorf("ensure tenant id failed, biz: %d, method: %s, err: %v", bizID, info.FullMethod, err)
			// non-fatal: allow handler to proceed, downstream will fail more explicitly if needed
		}

		// 将 TenantID 写入 incoming metadata，此时的 rpc 请求的 context 中已经包含了 TenantID
		if kt.TenantID != "" {
			md, _ := metadata.FromIncomingContext(ctx)
			md = md.Copy()
			md.Set(strings.ToLower(constant.BkTenantID), kt.TenantID)
			ctx = metadata.NewIncomingContext(ctx, md)
		}
	}

	return handler(ctx, req)
}

// FeedUnaryAuthInterceptor feed 鉴权中间件
func FeedUnaryAuthInterceptor(
	ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 兼容老的请求
	if _, ok := disabledMethod[info.FullMethod]; ok {
		return handler(ctx, req)
	}

	var bizID uint32
	switch r := req.(type) {
	case interface{ GetBizId() uint32 }: // 请求都必须有 uint32 biz_id 参数
		bizID = r.GetBizId()
	default:
		return nil, status.Error(codes.Aborted, "missing bizId in request")
	}

	ctx = context.WithValue(ctx, constant.BizIDKey, bizID) //nolint:staticcheck

	svc, ok := info.Server.(*Service)
	// 处理非业务 Service 时不鉴权，如 GRPC Reflection
	if !ok {
		return handler(ctx, req)
	}

	ctx, err := svc.authorize(ctx, req, bizID)
	if err != nil {
		return nil, err
	}

	return handler(ctx, req)
}

// LogUnaryServerInterceptor 添加请求日志
func LogUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (
		resp any, err error) {
		st := time.Now()
		kt := kit.FromGrpcContext(ctx)
		service := path.Dir(info.FullMethod)[1:]
		method := path.Base(info.FullMethod)
		realIP := brpc.MustGetRealIP(ctx)

		biz, app := extractBizIDAndApp(req, info.FullMethod)

		defer func() {
			if err != nil {
				klog.InfoS("grpc", "rid", kt.Rid, "ip", realIP, "biz", biz, "app", app,
					"service", service, "method", method, "grpc.duration", time.Since(st), "err", err)
				return
			}

			klog.InfoS("grpc", "rid", kt.Rid, "ip", realIP, "biz", biz, "app", app,
				"service", service, "method", method, "grpc.duration", time.Since(st))
		}()

		resp, err = handler(kt.Ctx, req)
		return resp, err
	}
}

// FeedUnaryUpdateLastConsumedTimeInterceptor feed 更新拉取时间中间件
func FeedUnaryUpdateLastConsumedTimeInterceptor(ctx context.Context, req interface{},
	info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {

	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	svc, ok := info.Server.(*Service)
	// 跳过非业务 Service，如 GRPC Reflection
	if !ok {
		return handler(ctx, req)
	}

	type lastConsumedTime struct {
		BizID    uint32
		AppNames []string
		AppIDs   []uint32
	}

	param := lastConsumedTime{
		BizID: im.Meta.BizID,
	}

	switch info.FullMethod {
	case pbfs.Upstream_GetKvValue_FullMethodName:
		request := req.(*pbfs.GetKvValueReq)
		param.AppNames = append(param.AppNames, request.GetAppMeta().GetApp())
	case pbfs.Upstream_PullKvMeta_FullMethodName:
		request := req.(*pbfs.PullKvMetaReq)
		param.AppNames = append(param.AppNames, request.GetAppMeta().GetApp())
	case pbfs.Upstream_Messaging_FullMethodName:
		request := req.(*pbfs.MessagingMeta)
		if sfs.MessagingType(request.Type) == sfs.VersionChangeMessage {
			vc := new(sfs.VersionChangePayload)
			if err := vc.Decode(request.Payload); err != nil {
				logs.Errorf("version change message decoding failed, %s", err.Error())
				return handler(ctx, req)
			}
			param.AppNames = append(param.AppNames, vc.Application.App)
		}
	case pbfs.Upstream_Watch_FullMethodName:
		request := req.(*pbfs.SideWatchMeta)
		payload := new(sfs.SideWatchPayload)
		if err := jsoni.Unmarshal(request.Payload, payload); err != nil {
			logs.Errorf("parse request payload failed, %s", err.Error())
			return handler(ctx, req)
		}
		for _, v := range payload.Applications {
			param.AppNames = append(param.AppNames, v.App)
		}
	case pbfs.Upstream_PullAppFileMeta_FullMethodName:
		request := req.(*pbfs.PullAppFileMetaReq)
		param.AppNames = append(param.AppNames, request.GetAppMeta().GetApp())
	case pbfs.Upstream_GetDownloadURL_FullMethodName:
		request := req.(*pbfs.GetDownloadURLReq)
		param.AppIDs = append(param.AppIDs, request.GetFileMeta().GetConfigItemAttachment().GetAppId())
	case pbfs.Upstream_GetSingleKvValue_FullMethodName, pbfs.Upstream_GetSingleKvMeta_FullMethodName:
		request := req.(*pbfs.GetSingleKvValueReq)
		param.AppNames = append(param.AppNames, request.GetAppMeta().GetApp())
	default:
		return handler(ctx, req)
	}

	if param.BizID != 0 {
		ctx = context.WithValue(ctx, constant.BizIDKey, param.BizID) //nolint:staticcheck

		// tenant_id is already set by FeedEnsureTenantInterceptor
		kt := kit.FromGrpcContext(ctx)

		if len(param.AppIDs) == 0 {
			projectID, envID, err := resolveProjectEnv(im, svc.bll.AppCache())
			if err != nil {
				logs.Errorf("resolve project/env failed, err: %v", err)
				return handler(ctx, req)
			}
			for _, appName := range param.AppNames {
				appID, err := svc.bll.AppCache().GetAppID(kt, param.BizID, projectID, envID, appName)
				if err != nil {
					logs.Errorf("get app id failed, err: %v", err)
					return handler(ctx, req)
				}
				param.AppIDs = append(param.AppIDs, appID)
			}
		}

		if err := svc.bll.AppCache().SetAppLastConsumedTime(kt, param.BizID, param.AppIDs); err != nil {
			logs.Errorf("set app last consumed time failed, err: %v", err)
			return handler(ctx, req)
		}
		logs.Infof("set app last consumed time success")
	}

	return handler(ctx, req)
}

// wrappedStream stream 封装, 可自定义 context 传值
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context 覆盖 context
func (s *wrappedStream) Context() context.Context {
	return s.ctx
}

// FeedStreamEnsureTenantInterceptor extracts biz_id from sidecar-meta header and resolves tenant_id for stream RPCs.
// This is the stream counterpart of FeedEnsureTenantInterceptor.
func FeedStreamEnsureTenantInterceptor(
	srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {

	svc, ok := srv.(*Service)
	if !ok {
		return handler(srv, ss)
	}

	ctx := ss.Context()
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return handler(srv, ss)
	}

	// bizID 在 sidecar-meta header 里，拦截器阶段就能拿到
	var metaHeader string
	if sm := md.Get(constant.SidecarMetaKey); len(sm) != 0 {
		metaHeader = sm[0]
	}
	if metaHeader == "" {
		return handler(srv, ss)
	}

	sm := new(sfs.SidecarMetaHeader)
	if err := jsoni.UnmarshalFromString(metaHeader, sm); err != nil {
		return handler(srv, ss)
	}

	if sm.BizID != 0 {
		ctx = context.WithValue(ctx, constant.BizIDKey, sm.BizID) //nolint:staticcheck
		kt := kit.FromGrpcContext(ctx)
		if err := svc.bll.AppCache().EnsureTenantID(kt, sm.BizID); err != nil {
			logs.Errorf("stream ensure tenant id failed, biz: %d, method: %s, err: %v",
				sm.BizID, info.FullMethod, err)
		}

		// 将 TenantID 写入 incoming metadata，下游 ParseFeedIncomingContext 可直接读取
		if kt.TenantID != "" {
			md = md.Copy()
			md.Set(strings.ToLower(constant.BkTenantID), kt.TenantID)
			ctx = metadata.NewIncomingContext(ctx, md)
		}
	}

	return handler(srv, &wrappedStream{ServerStream: ss, ctx: ctx})
}

// FeedStreamAuthInterceptor feed 鉴权中间件
func FeedStreamAuthInterceptor(
	srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	// 兼容老的请求
	if _, ok := disabledMethod[info.FullMethod]; ok {
		return handler(srv, ss)
	}

	var bizID uint32
	svc, ok := srv.(*Service)
	// 处理非业务 Service 时不鉴权，如 GRPC Reflection
	if !ok {
		return handler(srv, ss)
	}
	// stream 请求无 req 对象，传 nil；stream 方法均在 disabledMethod 中，不会走到这里
	ctx, err := svc.authorize(ss.Context(), nil, bizID)
	if err != nil {
		return err
	}

	w := &wrappedStream{ServerStream: ss, ctx: ctx}
	return handler(srv, w)
}

type bizAppParam struct {
	BizID uint32
	App   string
}

func extractBizAndApp(req any, fullMethod string) *bizAppParam {
	switch fullMethod {
	case pbfs.Upstream_Messaging_FullMethodName:
		if m, ok := req.(*pbfs.MessagingMeta); ok {
			switch sfs.MessagingType(m.Type) {
			case sfs.VersionChangeMessage:
				vc := new(sfs.VersionChangePayload)
				if err := vc.Decode(m.Payload); err != nil {
					logs.Errorf("version change message decoding failed: %v", err)
					break
				}
				return &bizAppParam{
					BizID: vc.BasicData.BizID,
					App:   vc.Application.App,
				}

			case sfs.Heartbeat:
				hb := new(sfs.HeartbeatPayload)
				if err := hb.Decode(m.Payload); err != nil {
					logs.Errorf("heartbeat payload decoding failed: %v", err)
					break
				}
				if len(hb.Applications) > 0 {
					var apps []string
					for _, v := range hb.Applications {
						apps = append(apps, v.App)
					}
					return &bizAppParam{
						BizID: hb.BasicData.BizID,
						App:   strings.Join(apps, ","),
					}
				}
				return &bizAppParam{
					BizID: hb.BasicData.BizID,
				}
			}

		}
	case pbfs.Upstream_Watch_FullMethodName:
		if m, ok := req.(*pbfs.SideWatchMeta); ok {
			payload := new(sfs.SideWatchPayload)
			if err := jsoni.Unmarshal(m.Payload, payload); err != nil {
				logs.Errorf("watch payload unmarshal failed: %v", err)
				return nil
			}
			var apps []string
			for _, app := range payload.Applications {
				apps = append(apps, app.App)
			}
			return &bizAppParam{
				BizID: payload.BizID,
				App:   strings.Join(apps, ","),
			}
		}
	case pbfs.Upstream_Handshake_FullMethodName:
		if m, ok := req.(*pbfs.HandshakeMessage); ok && m.Spec != nil {
			return &bizAppParam{
				BizID: m.Spec.BizId,
			}
		}
	}
	return nil
}

func extractBizIDAndApp(req any, fullMethod string) (uint32, string) {
	// 尝试接口断言提取
	if r, ok := req.(interface{ GetBizId() uint32 }); ok {
		biz := r.GetBizId()

		if am, ok := req.(interface {
			GetAppMeta() *pbfs.AppMeta
		}); ok && am.GetAppMeta() != nil {
			return biz, am.GetAppMeta().GetApp()
		}

		if fm, ok := req.(interface {
			GetFileMeta() *pbfs.FileMeta
		}); ok && fm.GetFileMeta() != nil && fm.GetFileMeta().GetConfigItemAttachment() != nil {
			app := fmt.Sprintf("%d", fm.GetFileMeta().GetConfigItemAttachment().GetAppId())
			return biz, app
		}

		return biz, ""
	}

	// payload 特殊提取逻辑
	if param := extractBizAndApp(req, fullMethod); param != nil {
		return param.BizID, param.App
	}

	return 0, ""
}
