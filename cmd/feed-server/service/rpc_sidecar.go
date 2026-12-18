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
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	prm "github.com/prometheus/client_golang/prometheus"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/TencentBlueKing/bk-bscp/cmd/feed-server/bll/types"
	"github.com/TencentBlueKing/bk-bscp/internal/components/bcs"
	"github.com/TencentBlueKing/bk-bscp/internal/components/bkcmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/ratelimiter"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/cache-service"
	pbbase "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/base"
	pbkv "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/kv"
	pbfs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/feed-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/runtime/jsoni"
	sfs "github.com/TencentBlueKing/bk-bscp/pkg/sf-share"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
	pkgtypes "github.com/TencentBlueKing/bk-bscp/pkg/types"
)

// Handshake received handshake from sidecar to validate the app instance's authorization and legality.
func (s *Service) Handshake(ctx context.Context, hm *pbfs.HandshakeMessage) (*pbfs.HandshakeResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err = hm.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid handshake message, "+err.Error())
	}

	// 验证业务是否存在
	if !s.bll.AppCache().HasBiz(im.Kit, hm.Spec.BizId) {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("invalid handshake message, "+
			"biz id %d does not exist", hm.Spec.BizId))
	}

	// check if the sidecar's version can be accepted.
	if !sfs.IsAPIVersionMatch(hm.ApiVersion) {
		return nil, status.Error(codes.InvalidArgument, "sdk's api version is too low, should be upgraded")
	}

	// check if the sidecar's version can be accepted.
	if !sfs.IsSidecarVersionMatch(hm.Spec.Version) {
		return nil, status.Error(codes.InvalidArgument, "sdk's version is too low, should be upgraded")
	}

	ra := &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Sidecar, Action: meta.Access}, BizID: hm.Spec.BizId}
	authorized, err := s.bll.Auth().Authorize(im.Kit, ra)
	if err != nil {
		return nil, status.Error(codes.Aborted, err.Error())
	}

	if !authorized {
		return nil, status.Errorf(codes.PermissionDenied, "no permission to access bscp server")
	}

	// Note:
	// 1. get the basic configurations for sidecar if necessary, and send it back to sidecar later.
	// 2. collect the basic info for the app with biz dimension.

	decorator := s.provider.URIDecorator(hm.Spec.BizId)
	payload := &sfs.SidecarHandshakePayload{
		ServiceInfo: &sfs.ServiceInfo{
			Name: s.name,
		},
		RuntimeOption: &sfs.SidecarRuntimeOption{
			BounceIntervalHour: cc.FeedServer().Downstream.BounceIntervalHour,
			Repository: &sfs.RepositoryV1{
				Root: decorator.Root(),
				Url:  decorator.Url(),
			},
			EnableAsyncDownload: cc.FeedServer().GSE.Enabled,
		},
	}

	payloadBytes, err := jsoni.Marshal(payload)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "encode payload failed, err: %v", err)
	}

	return &pbfs.HandshakeResp{ApiVersion: sfs.CurrentAPIVersion, Payload: payloadBytes}, nil
}

// Watch the change message from feed server for sidecar.
func (s *Service) Watch(swm *pbfs.SideWatchMeta, fws pbfs.Upstream_WatchServer) error {

	// check if the sidecar's version can be accepted.
	if !sfs.IsAPIVersionMatch(swm.ApiVersion) {
		return status.Error(codes.InvalidArgument, "sidecar's api version is too low, should be upgraded")
	}

	im, err := sfs.ParseFeedIncomingContext(fws.Context())
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	ra := &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Sidecar, Action: meta.Access}, BizID: im.Meta.BizID}
	authorized, err := s.bll.Auth().Authorize(im.Kit, ra)
	if err != nil {
		return status.Errorf(codes.Aborted, "do authorization failed, %s", err.Error())
	}

	if !authorized {
		return status.Error(codes.PermissionDenied, "no permission to access bscp server")
	}

	// parse the payload according the different api version.
	payload := new(sfs.SideWatchPayload)
	if err := jsoni.Unmarshal(swm.Payload, payload); err != nil {
		return status.Errorf(codes.Aborted, "parse request payload failed, %s", err.Error())
	}

	for i := range payload.Applications {
		appID, err := s.bll.AppCache().GetAppID(im.Kit, payload.BizID, projectID, envID, payload.Applications[i].App)
		if err != nil {
			if isNotFoundErr(err) {
				return status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
			}
			return status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		payload.Applications[i].AppID = appID
		payload.Applications[i].ProjectID = projectID
		payload.Applications[i].EnvID = envID
	}

	if err := payload.Validate(); err != nil {
		return status.Errorf(codes.Aborted, "invalid payload, err: %s", err.Error())
	}

	var msg strings.Builder
	for _, one := range payload.Applications {
		fmt.Fprintf(&msg, "app: %s, uid: %s, labels: %s; ", one.App, one.Uid, one.Labels)
	}

	logs.Infof("received sidecar watch request, biz: %d, applications: [%s], fingerprint: %s, rid: %s.",
		im.Meta.BizID, msg.String(), im.Meta.Fingerprint, im.Kit.Rid)

	s.mc.watchTotal.With(prm.Labels{"biz": tools.Itoa(im.Meta.BizID)}).Inc()
	defer s.mc.watchTotal.With(prm.Labels{"biz": tools.Itoa(im.Meta.BizID)}).Dec()
	s.mc.watchCounter.With(prm.Labels{"biz": tools.Itoa(im.Meta.BizID)}).Inc()

	if err := s.bll.Release().Watch(im, payload, fws); err != nil {
		logs.Errorf("sidecar watch failed, err: %v, rid: %s.", err, im.Kit.Rid)
		return status.Errorf(codes.Aborted, "do watch job failed, err: %v", err)
	}

	logs.Infof("finished watch job from sidecar, rid: %s", im.Kit.Rid)

	return nil
}

// Messaging received messages delivered from sidecar.
// nolint:funlen
func (s *Service) Messaging(ctx context.Context, msg *pbfs.MessagingMeta) (*pbfs.MessagingResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	ra := &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Sidecar, Action: meta.Access}, BizID: im.Meta.BizID}
	authorized, err := s.bll.Auth().Authorize(im.Kit, ra)
	if err != nil {
		return nil, status.Error(codes.Aborted, err.Error())
	}

	if !authorized {
		return nil, status.Errorf(codes.PermissionDenied, "no permission to access bscp server")
	}

	clientMetricData := make(map[uint32]*sfs.ClientMetricData)
	// 按照服务级别上报数据
	// 上报的事件分两种 心跳事件、变更事件
	switch sfs.MessagingType(msg.Type) {
	case sfs.VersionChangeMessage:
		vc := new(sfs.VersionChangePayload)
		if err = vc.Decode(msg.Payload); err != nil {
			logs.Errorf("version change message decoding failed, %s", err.Error())
			return nil, err
		}

		if vc.BasicData.BizID != 0 {
			appID, errApp := s.bll.AppCache().GetAppID(im.Kit, im.Meta.BizID, projectID, envID, vc.Application.App)
			if errApp != nil {
				logs.Errorf("get app id failed, %s", errApp.Error())
				return nil, errApp
			}
			vc.Application.AppID = appID
			vc.Application.ProjectID = projectID
			vc.Application.EnvID = envID
			// pull 首次是需要获取app meta, 会出现权限等问题导致失败，
			// 因此TargetReleaseID会出现0的情况，
			// 获取TargetReleaseID时出现错误直接忽略
			if vc.Application.TargetReleaseID == 0 {
				meta := &types.AppInstanceMeta{
					BizID:     vc.BasicData.BizID,
					App:       vc.Application.App,
					AppID:     appID,
					Uid:       vc.Application.Uid,
					Labels:    vc.Application.Labels,
					ProjectID: projectID,
					EnvID:     envID,
				}
				cancel := im.Kit.CtxWithTimeoutMS(1500)
				defer cancel()
				metas, _ := s.bll.Release().ListAppLatestReleaseMeta(im.Kit, meta)
				// 忽略错误。比如某个服务没有上线过任何版本，就查询不到数据，但依然可以上报到服务端
				if metas != nil {
					vc.Application.TargetReleaseID = metas.ReleaseId
				}
			}

			// 处理 心跳时间和在线状态
			vc.BasicData.HeartbeatTime = time.Now().Local().UTC()
			vc.BasicData.OnlineStatus = sfs.Online
			payload, errE := vc.Encode()
			if errE != nil {
				logs.Errorf("version change message encoding failed, %s", errE.Error())
				return nil, err
			}
			s.handleResourceUsageMetrics(vc.BasicData.BizID, vc.Application.App, vc.ResourceUsage)
			clientMetricData[appID] = &sfs.ClientMetricData{
				MessagingType: msg.Type,
				Payload:       payload,
			}

			s.clientEventChangeRecord(vc.BasicData, vc.Application)
		}
	case sfs.Heartbeat:
		hb := new(sfs.HeartbeatPayload)
		if err = hb.Decode(msg.Payload); err != nil {
			return nil, err
		}

		if hb.BasicData.BizID != 0 {
			heartbeatTime := time.Now().UTC()
			onlineStatus := sfs.Online
			for _, item := range hb.Applications {
				if item.CursorID != "" {
					appID, errApp := s.bll.AppCache().GetAppID(im.Kit, im.Meta.BizID, projectID, envID, item.App)
					if errApp != nil {
						logs.Errorf("heartbeat get app id failed, biz: %d, app: %s, err: %s",
							im.Meta.BizID, item.App, errApp.Error())
						return nil, errApp
					}
					item.AppID = appID
					item.ProjectID = projectID
					item.EnvID = envID
					s.handleResourceUsageMetrics(hb.BasicData.BizID, item.App, hb.ResourceUsage)
					hb.BasicData.HeartbeatTime = heartbeatTime
					hb.BasicData.OnlineStatus = onlineStatus
					oneData := sfs.HeartbeatItem{
						BasicData:     hb.BasicData,
						Application:   item,
						ResourceUsage: hb.ResourceUsage,
					}
					marshal, errHb := oneData.Encode()
					if errHb != nil {
						logs.Errorf("heartbeat encode failed, biz: %d, app: %s, err: %s",
							im.Meta.BizID, item.App, errHb.Error())
						return nil, errHb
					}
					clientMetricData[appID] = &sfs.ClientMetricData{
						MessagingType: msg.Type,
						Payload:       marshal,
					}
				}
			}
		}
	}
	for appID, v := range clientMetricData {
		payload, err := jsoni.Marshal(v)
		if err != nil {
			logs.Errorf("failed to serialize clientMetricData, err: %s", err.Error())
			continue
		}
		if im.Meta.BizID != 0 && len(payload) != 0 {
			err = s.bll.ClientMetric().Set(im.Kit, im.Meta.BizID, projectID, envID, appID, payload)
			if err != nil {
				logs.Errorf("send %d biz %s proj %d env %d message, payload: %s, rid: %s", im.Meta.BizID,
					im.Meta.Fingerprint, projectID, envID, payload, msg.Rid)
				continue
			}
		}
	}
	logs.V(3).Infof("receive %d biz %s proj %d env %d sidecar %s message, payload: %s, rid: %s",
		im.Meta.BizID, im.Meta.Fingerprint, projectID, envID, sfs.MessagingType(msg.Type).String(), msg.Payload, msg.Rid)
	return new(pbfs.MessagingResp), nil
}

// PullAppFileMeta pull an app's latest release metadata only when the app's configures is file type.
// nolint:funlen
func (s *Service) PullAppFileMeta(ctx context.Context, req *pbfs.PullAppFileMetaReq) (
	*pbfs.PullAppFileMetaResp, error) {

	// check if the sidecar's version can be accepted.
	if !sfs.IsAPIVersionMatch(req.ApiVersion) {
		st := status.New(codes.FailedPrecondition, "sdk's api version is too low, should be upgraded")
		st, err := st.WithDetails(&pbbase.ErrDetails{
			PrimaryError:   uint32(sfs.VersionIsTooLowFailed),
			SecondaryError: uint32(sfs.SDKVersionIsTooLowFailed),
		})
		if err != nil {
			return nil, status.Error(codes.Internal, "grpc status with details failed")
		}
		return nil, st.Err()
	}

	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnvFromReq(im, s.bll.AppCache(), req.GetAppMeta())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	ra := &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Sidecar, Action: meta.Access}, BizID: im.Meta.BizID}
	authorized, err := s.bll.Auth().Authorize(im.Kit, ra)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "do authorization failed, %s", err.Error())
	}

	if !authorized {
		return nil, status.Error(codes.PermissionDenied, "no permission to access bscp server")
	}

	if req.AppMeta == nil {
		return nil, status.Error(codes.InvalidArgument, "app meta is empty")
	}

	appID, err := s.bll.AppCache().GetAppID(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}
	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.GetAppMeta().App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	cancel := im.Kit.CtxWithTimeoutMS(1500)
	defer cancel()

	metas, err := s.bll.Release().ListAppLatestReleaseMeta(im.Kit, meta)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
		}
		return nil, err
	}

	fileMetas := make([]*pbfs.FileMeta, 0, len(metas.ConfigItems))
	// 支持req.Match多个匹配，且兼容原有req.Key单个匹配，当req.Match和req.Key都未设置时则获取全部配置项
	match := req.Match
	if req.Key != "" {
		match = append(match, req.Key)
	}
	for _, ci := range metas.ConfigItems {
		if len(match) > 0 {
			isMatch := lo.SomeBy(match, func(scope string) bool {
				ok, _ := tools.MatchConfigItem(scope, ci.ConfigItemSpec.Path, ci.ConfigItemSpec.Name)
				return ok
			})
			if !isMatch {
				continue
			}
		}

		app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, ci.ConfigItemAttachment.AppId)
		if err != nil {
			logs.Errorf("PullAppFileMeta get app meta failed, biz: %d, app_id: %d, file: %s/%s, err: %s, rid: %s",
				req.BizId, ci.ConfigItemAttachment.AppId, ci.ConfigItemSpec.Path, ci.ConfigItemSpec.Name,
				err.Error(), im.Kit.Rid)
			continue
		}
		canMatch, err := s.bll.Auth().CanMatchCI(im.Kit, req.BizId, projectID, app.Name, req.Token,
			ci.ConfigItemSpec.Path, ci.ConfigItemSpec.Name)
		if err != nil {
			logs.Errorf("PullAppFileMeta authorization failed, biz: %d, app: %s, file: %s/%s, err: %s, rid: %s",
				req.BizId, app.Name, ci.ConfigItemSpec.Path, ci.ConfigItemSpec.Name, err.Error(), im.Kit.Rid)
			return nil, status.Errorf(codes.InvalidArgument, "do authorization failed, %s", err.Error())
		}

		if !canMatch {
			logs.Warnf("PullAppFileMeta permission denied, biz: %d, app: %s, file: %s/%s, rid: %s",
				req.BizId, app.Name, ci.ConfigItemSpec.Path, ci.ConfigItemSpec.Name, im.Kit.Rid)
			continue
		}

		fileMetas = append(fileMetas, &pbfs.FileMeta{
			Id:                   ci.RciId,
			CommitId:             ci.CommitID,
			CommitSpec:           ci.CommitSpec,
			ConfigItemSpec:       ci.ConfigItemSpec,
			ConfigItemAttachment: ci.ConfigItemAttachment,
			ConfigItemRevision:   ci.ConfigItemRevision,
			RepositorySpec: &pbfs.RepositorySpec{
				Path: ci.RepositorySpec.Path,
			},
		})
	}
	resp := &pbfs.PullAppFileMetaResp{
		ReleaseId:   metas.ReleaseId,
		ReleaseName: metas.ReleaseName,
		Repository: &pbfs.Repository{
			Root: metas.Repository.Root,
		},
		FileMetas: fileMetas,
		PreHook:   metas.PreHook,
		PostHook:  metas.PostHook,
	}

	return resp, nil
}

// AppCacheInterface 定义 AppCache 的 ResolveProjectEnvByName 方法抽象，用于解耦 resolveProjectEnv 辅助函数。
type AppCacheInterface interface {
	ResolveProjectEnvByName(kt *kit.Kit, bizID uint32, projectName, envName string) (uint32, uint32, error)
}

// resolveProjectEnv 解析项目和环境 ID，通过 sidecar-meta 头部中的项目名称和环境名称查询对应 ID。
// 返回最终的 projectID 和 envID，方便后续使用。
func resolveProjectEnv(im *sfs.IncomingMeta, appCache AppCacheInterface) (uint32, uint32, error) {
	return resolveProjectEnvFromReq(im, appCache, nil)
}

// resolveProjectEnvFromReq 解析项目和环境 ID。AppMeta 携带的是请求级显式维度，优先级高于
// sidecar-meta 头部；最终通过项目 key 和环境名称向 cache-service 查询对应的 ID。
func resolveProjectEnvFromReq(im *sfs.IncomingMeta, appCache AppCacheInterface, appMeta *pbfs.AppMeta) (uint32, uint32, error) {
	projectKey, envName := im.Meta.ProjectKey, im.Meta.EnvName
	if appMeta.GetProjectKey() != "" {
		projectKey = appMeta.GetProjectKey()
	}
	if appMeta.GetEnvName() != "" {
		envName = appMeta.GetEnvName()
	}
	projectID, envID, err := appCache.ResolveProjectEnvByName(im.Kit, im.Meta.BizID, projectKey, envName)
	if err != nil {
		return 0, 0, err
	}
	return projectID, envID, nil
}

// getWaitTimeMil 流量控制
func (s *Service) getWaitTimeMil(req *pbfs.GetDownloadURLReq, app *pkgtypes.AppCacheMeta, size uint64) int64 {
	if !s.rl.Enable() {
		return 0
	}

	// 对于单个大文件下载，受限于单个客户端和服务端之间的带宽（比如为10MB/s=80Mb/s），而在存储服务端支持更高带宽的情况下（比如100MB/s），
	// 哪怕单个文件2GB，在限流器阈值比单个客户端下载带宽高的情况下，还是应该允许其他客户端去存储服务端下载，
	// 超过客户端下载带宽的大文件暂且按客户端带宽计入流控
	// 多个大文件的持续下载，会影响到限流器流控的精确性，当前暂时只计入每个大文件首次一秒内的流控情况，后续的流量消耗不计入
	var gWaitTimeMil, bWaitTimeMil int64
	bandwidth := int(s.rl.ClientBandwidth()) * ratelimiter.MB
	if int(size) > bandwidth {
		gWaitTimeMil = s.rl.Global().WaitTimeMil(bandwidth)
		bWaitTimeMil = s.rl.UseBiz(uint(req.BizId)).WaitTimeMil(bandwidth)
	} else {
		gWaitTimeMil = s.rl.Global().WaitTimeMil(int(size))
		bWaitTimeMil = s.rl.UseBiz(uint(req.BizId)).WaitTimeMil(int(size))
	}

	// 分别统计全局和业务粒度流控情况
	gs := s.rl.Global().Stats()
	s.mc.collectDownload("0", gs.TotalByteSize, gs.DelayCnt, gs.DelayMilliseconds)
	bs := s.rl.UseBiz(uint(req.BizId)).Stats()
	s.mc.collectDownload(fmt.Sprintf("%d", req.BizId), bs.TotalByteSize, bs.DelayCnt, bs.DelayMilliseconds)

	// 优先使用流控时间长的
	wt := max(bWaitTimeMil, gWaitTimeMil)
	if wt <= 0 {
		return 0
	}

	logs.Warnf("rateLimiter: biz[%d] app[%s] download is limited, file name=%s, size=%s, waitTimeMil=%d, globalCount=%d, bizCount=%d", // nolint
		req.BizId, app.Name,
		req.FileMeta.ConfigItemSpec.Name,
		humanize.Bytes(size),
		wt,
		gs.DelayCnt,
		bs.DelayCnt,
	)

	return wt
}

// GetDownloadURL get the download url of the file.
func (s *Service) GetDownloadURL(ctx context.Context, req *pbfs.GetDownloadURLReq) (*pbfs.GetDownloadURLResp, error) {
	if req.GetFileMeta().GetConfigItemAttachment() == nil || req.GetFileMeta().GetConfigItemSpec() == nil ||
		req.GetFileMeta().GetCommitSpec().GetContent().GetSignature() == "" {
		return nil, status.Error(codes.InvalidArgument, "missing download file metadata")
	}

	// check if the sidecar's version can be accepted.
	if !sfs.IsAPIVersionMatch(req.ApiVersion) {
		st := status.New(codes.FailedPrecondition, "sdk's api version is too low, should be upgraded")
		st, err := st.WithDetails(&pbbase.ErrDetails{
			PrimaryError:   uint32(sfs.VersionIsTooLowFailed),
			SecondaryError: uint32(sfs.SDKVersionIsTooLowFailed),
		})
		if err != nil {
			return nil, status.Error(codes.Internal, "grpc status with details failed")
		}
		return nil, st.Err()
	}

	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, req.FileMeta.ConfigItemAttachment.AppId)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "get app meta failed, %s", err.Error())
	}

	req.FileMeta.ConfigItemSpec.Path = tools.ConvertBackslashes(req.FileMeta.ConfigItemSpec.Path)

	// validate can file be downloaded by credential.
	match, err := s.bll.Auth().CanMatchCI(
		im.Kit, req.BizId, projectID, app.Name, req.Token, req.FileMeta.ConfigItemSpec.Path, req.FileMeta.ConfigItemSpec.Name)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "do authorization failed, %s", err.Error())
	}

	if !match {
		return nil, status.Error(codes.PermissionDenied, "no permission to download file")
	}

	commit, err := s.bll.Release().DownloadCommit(im.Kit, req.BizId, projectID, envID, req.FileMeta)
	if err != nil {
		return nil, err
	}

	// range download swap buffer size is 2MB, so we need to set the permits to byteSize / 2MB,
	// and then set permits to twice to left space for retry.
	fetchLimit := uint32(commit.ByteSize/1024) + 1

	// 生成下载链接
	im.Kit.BizID = req.BizId
	downloadLink, err := s.provider.DownloadLink(im.Kit, commit.Signature, fetchLimit)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "generate temp download url failed, %s", err.Error())
	}

	// 流量控制
	waitTimeMil := s.getWaitTimeMil(req, app, commit.ByteSize)

	resp := &pbfs.GetDownloadURLResp{
		Url:         downloadLink[0], // 保留Url兼容老版客户端，DownloadLink方法返回无错误则downloadLink长度必大于0，无需判断
		Urls:        downloadLink,
		WaitTimeMil: waitTimeMil,
	}

	return resp, nil
}

// PullKvMeta pull an app's latest release metadata only when the app's configures is kv type.
func (s *Service) PullKvMeta(ctx context.Context, req *pbfs.PullKvMetaReq) (*pbfs.PullKvMetaResp, error) {
	kt := kit.FromGrpcContext(ctx)

	if req.GetAppMeta() == nil || req.GetAppMeta().App == "" {
		return nil, status.Error(codes.InvalidArgument, "app_meta is required")
	}

	credential := getCredential(ctx)
	if !credential.MatchApp(req.AppMeta.App) {
		return nil, status.Errorf(codes.PermissionDenied, "not have app %s permission", req.AppMeta.App)
	}

	projectID, envID, ok := getProjectEnv(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authorized project/env")
	}

	appID, err := s.bll.AppCache().GetAppID(kt, req.BizId, projectID, envID, req.AppMeta.App)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}

	app, err := s.bll.AppCache().GetMeta(kt, req.BizId, projectID, envID, appID)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app failed, %s", err.Error()))
	}

	if app.ConfigType != table.KV {
		return nil, status.Errorf(codes.Aborted, "app not %s type", table.KV)
	}

	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.AppMeta.App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	metas, err := s.bll.Release().ListAppLatestReleaseKvMeta(kt, meta)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(kt, req.BizId, projectID, envID, req.AppMeta.App)
		}
		return nil, err
	}

	kvMetas := make([]*pbfs.KvMeta, 0, len(metas.Kvs))
	for _, kv := range metas.Kvs {
		// 只返回有权限的kv
		if !credential.MatchKv(req.AppMeta.App, kv.Key) {
			continue
		}

		// 客户端匹配
		if !tools.MatchPattern(kv.Key, req.Match) {
			continue
		}

		kvMetas = append(kvMetas, &pbfs.KvMeta{
			Key:      kv.Key,
			KvType:   kv.KvType,
			Revision: kv.Revision,
			KvAttachment: &pbkv.KvAttachment{
				BizId: kv.KvAttachment.BizId,
				AppId: kv.KvAttachment.AppId,
			},
			ContentSpec: kv.ContentSpec,
		})
	}

	resp := &pbfs.PullKvMetaResp{
		ReleaseId: metas.ReleaseId,
		KvMetas:   kvMetas,
	}

	return resp, nil
}

// GetKvValue get kv value
func (s *Service) GetKvValue(ctx context.Context, req *pbfs.GetKvValueReq) (*pbfs.GetKvValueResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if req.GetAppMeta() == nil || req.GetAppMeta().App == "" {
		return nil, status.Error(codes.InvalidArgument, "app_meta is required")
	}

	credential := getCredential(ctx)
	if !credential.MatchApp(req.AppMeta.App) {
		return nil, status.Errorf(codes.PermissionDenied, "not have app %s permission", req.AppMeta.App)
	}

	if !credential.MatchKv(req.AppMeta.App, req.Key) {
		return nil, status.Error(codes.PermissionDenied, "no permission get value")
	}

	projectID, envID, ok := getProjectEnv(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authorized project/env")
	}

	appID, err := s.bll.AppCache().GetAppID(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, appID)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app failed, %s", err.Error()))
	}

	if app.ConfigType != table.KV {
		return nil, status.Errorf(codes.Aborted, "app not %s type", table.KV)
	}

	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.GetAppMeta().App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	metas, err := s.bll.Release().ListAppLatestReleaseKvMeta(im.Kit, meta)
	if err != nil {
		return nil, err
	}

	rkv, err := s.bll.RKvCache().GetKvValue(im.Kit, req.BizId, appID, metas.ReleaseId, req.Key)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
			return nil, status.Errorf(codes.NotFound, "get rkv failed, %s", err.Error())
		}

		return nil, status.Errorf(codes.Aborted, "get rkv failed, %s", err.Error())
	}

	kv := &pbfs.GetKvValueResp{
		KvType: rkv.KvType,
		Value:  rkv.Value,
	}

	return kv, nil
}

func isNotFoundErr(err error) bool {
	return status.Code(err) == codes.NotFound
}

// ListApps 获取服务列表
func (s *Service) ListApps(ctx context.Context, req *pbfs.ListAppsReq) (*pbfs.ListAppsResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	resp, err := s.bll.AppCache().ListApps(im.Kit, &pbcs.ListAppsReq{BizId: req.BizId, ProjectId: projectID, EnvId: envID})
	if err != nil {
		return nil, err
	}

	credential := getCredential(ctx)
	apps := make([]*pbfs.App, 0, len(resp.Details))
	for _, d := range resp.Details {
		// 过滤无权限的 app
		if !credential.MatchApp(d.Spec.Name) {
			continue
		}

		// 客户端匹配
		if !tools.MatchPattern(d.Spec.Name, req.Match) {
			continue
		}

		apps = append(apps, &pbfs.App{
			Id:         d.Id,
			Name:       d.Spec.Name,
			ConfigType: d.Spec.ConfigType,
			Revision:   d.Revision,
		})
	}

	r := &pbfs.ListAppsResp{Apps: apps}
	return r, nil
}

// AsyncDownload 异步 p2p 下载，文件名为 sha256
func (s *Service) AsyncDownload(ctx context.Context, req *pbfs.AsyncDownloadReq) (*pbfs.AsyncDownloadResp, error) {
	if req.GetFileMeta().GetConfigItemAttachment() == nil || req.GetFileMeta().GetConfigItemSpec() == nil ||
		req.GetFileMeta().GetCommitSpec().GetContent().GetSignature() == "" {
		return nil, status.Error(codes.InvalidArgument, "missing download file metadata")
	}

	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	start := time.Now()
	logs.CtxInfof(im.Kit.Ctx, "async download request started, biz_id: %d, app_id: %d, file: %s/%s, file_dir: %s",
		req.BizId, req.FileMeta.ConfigItemAttachment.AppId, req.FileMeta.ConfigItemSpec.Path,
		req.FileMeta.ConfigItemSpec.Name, req.FileDir)

	// 鉴权
	credential := getCredential(ctx)

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, req.FileMeta.ConfigItemAttachment.AppId)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download get app meta failed, biz_id: %d, app_id: %d, duration_ms: %d, err: %v",
			req.BizId, req.FileMeta.ConfigItemAttachment.AppId, time.Since(start).Milliseconds(), err)
		return nil, status.Errorf(codes.Aborted, "get app %d metadata failed, %s",
			req.FileMeta.ConfigItemAttachment.AppId, err.Error())
	}
	if !credential.MatchApp(app.Name) {
		logs.CtxErrorf(im.Kit.Ctx, "async download app permission denied, biz_id: %d, app: %s, duration_ms: %d",
			req.BizId, app.Name, time.Since(start).Milliseconds())
		return nil, status.Errorf(codes.PermissionDenied, "not have app %s permission", app.Name)
	}

	req.FileMeta.ConfigItemSpec.Path = tools.ConvertBackslashes(req.FileMeta.ConfigItemSpec.Path)

	if !credential.MatchConfigItem(app.Name, req.FileMeta.ConfigItemSpec.Path, req.FileMeta.ConfigItemSpec.Name) {
		logs.CtxErrorf(im.Kit.Ctx, "async download file permission denied, biz_id: %d, app: %s, file: %s/%s, duration_ms: %d",
			req.BizId, app.Name, req.FileMeta.ConfigItemSpec.Path, req.FileMeta.ConfigItemSpec.Name,
			time.Since(start).Milliseconds())
		return nil, status.Error(codes.PermissionDenied, "no permission download file")
	}

	gseConf := cc.FeedServer().GSE
	if !gseConf.Enabled {
		logs.CtxErrorf(im.Kit.Ctx, "async download rejected because p2p is disabled, biz_id: %d, app_id: %d, duration_ms: %d",
			req.BizId, req.FileMeta.ConfigItemAttachment.AppId, time.Since(start).Milliseconds())
		return nil, status.Error(codes.FailedPrecondition, "p2p download is disabled in server")
	}

	// 获取客户端信息，check 是否支持 p2p 下载
	agentInfoStart := time.Now()
	clientAgentID, clientContainerID, err := s.getAsyncDownloadAgentInfo(im.Kit.Ctx, req)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download get client agent info failed, biz_id: %d, app_id: %d, duration_ms: %d, step_duration_ms: %d, err: %v",
			req.BizId, req.FileMeta.ConfigItemAttachment.AppId, time.Since(start).Milliseconds(),
			time.Since(agentInfoStart).Milliseconds(), err)
		return nil, err
	}
	logs.CtxInfof(im.Kit.Ctx, "async download resolved client agent info, biz_id: %d, app_id: %d, agent_id: %s, container_id: %s, step_duration_ms: %d",
		req.BizId, req.FileMeta.ConfigItemAttachment.AppId, clientAgentID, clientContainerID,
		time.Since(agentInfoStart).Milliseconds())

	// 验证agentID是否属于指定的业务
	verifyStart := time.Now()
	if err = s.verifyAgentBelongsToBiz(
		im.Kit,
		clientAgentID,
		req.BizId,
		req.FileMeta.ConfigItemAttachment.AppId,
		app.Name,
	); err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download verify agent belongs failed, biz_id: %d, app_id: %d, agent_id: %s, duration_ms: %d, step_duration_ms: %d, err: %v",
			req.BizId, req.FileMeta.ConfigItemAttachment.AppId, clientAgentID, time.Since(start).Milliseconds(),
			time.Since(verifyStart).Milliseconds(), err)
		return nil, err
	}
	logs.CtxInfof(im.Kit.Ctx, "async download verified agent belongs to biz, biz_id: %d, app_id: %d, agent_id: %s, step_duration_ms: %d",
		req.BizId, req.FileMeta.ConfigItemAttachment.AppId, clientAgentID, time.Since(verifyStart).Milliseconds())

	commit, err := s.bll.Release().DownloadCommit(im.Kit, req.BizId, projectID, envID, req.FileMeta)
	if err != nil {
		return nil, err
	}

	// 创建下载任务
	createTaskStart := time.Now()
	taskID, err := s.bll.AsyncDownload().CreateAsyncDownloadTask(im.Kit, req.BizId,
		req.FileMeta.ConfigItemAttachment.AppId, req.FileMeta.ConfigItemSpec.Path, req.FileMeta.ConfigItemSpec.Name,
		clientAgentID, clientContainerID, req.FileMeta.ConfigItemSpec.GetPermission().GetUser(), req.FileDir,
		commit.Signature)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download create task failed, biz_id: %d, app_id: %d, agent_id: %s, duration_ms: %d, step_duration_ms: %d, err: %v",
			req.BizId, req.FileMeta.ConfigItemAttachment.AppId, clientAgentID, time.Since(start).Milliseconds(),
			time.Since(createTaskStart).Milliseconds(), err)
		return nil, err
	}
	logs.CtxInfof(im.Kit.Ctx, "async download request finished, biz_id: %d, app_id: %d, task_id: %s, duration_ms: %d, create_task_duration_ms: %d",
		req.BizId, req.FileMeta.ConfigItemAttachment.AppId, taskID, time.Since(start).Milliseconds(),
		time.Since(createTaskStart).Milliseconds())

	r := &pbfs.AsyncDownloadResp{
		TaskId: taskID,
	}
	return r, nil
}

// TODO: 优化点
// 1. AgentID 和 ContainerID 的值可以缓存起来，一个客户端多次文件下载不用重复查询
// 2. 客户端 AgentID 和 ContainerID 也可以在客户端注册的时候就获取到，不用每次请求都去查
func (s *Service) getAsyncDownloadAgentInfo(ctx context.Context, req *pbfs.AsyncDownloadReq) (
	agentID string, containerID string, err error) {
	if req.BkAgentId != "" {
		// target is node
		return req.BkAgentId, "", nil
	}
	// target is container
	if req.ClusterId == "" || req.PodId == "" {
		return "", "", status.Error(codes.InvalidArgument, "client agnet_id or (cluster_id and pod_id) is required")
	}
	pod, qErr := bcs.QueryPod(ctx, req.ClusterId, req.PodId)
	if qErr != nil {
		return "", "", qErr
	}
	for _, initContainer := range pod.Status.InitContainerStatuses {
		if initContainer.Name == req.ContainerName {
			containerID = tools.SplitContainerID(initContainer.ContainerID)
		}
	}
	for _, container := range pod.Status.ContainerStatuses {
		if container.Name == req.ContainerName {
			containerID = tools.SplitContainerID(container.ContainerID)
		}
	}
	if containerID == "" {
		return "", "", status.Errorf(codes.InvalidArgument, "client container %s not found in pod %s/%s",
			req.ContainerName, req.ClusterId, req.PodId)
	}
	node, qErr := bcs.QueryNode(ctx, req.ClusterId, pod.Spec.NodeName)
	if qErr != nil {
		return "", "", qErr
	}
	agentID = node.Labels[constant.LabelKeyAgentID]
	if agentID == "" {
		return "", "", status.Errorf(codes.InvalidArgument, "bk-agent-id not found in client node %s/%s",
			req.ClusterId, pod.Spec.NodeName)
	}
	return agentID, containerID, nil
}

// AsyncDownloadStatus 查询异步 p2p 下载任务状态
func (s *Service) AsyncDownloadStatus(ctx context.Context, req *pbfs.AsyncDownloadStatusReq) (
	*pbfs.AsyncDownloadStatusResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	start := time.Now()
	logs.CtxInfof(im.Kit.Ctx, "async download status request started, biz_id: %d, task_id: %s",
		req.BizId, req.TaskId)

	// 1.1 从 Redis 获取到任务对应的服务、文件信息，用token鉴权
	task, err := s.bll.AsyncDownload().GetAsyncDownloadTask(im.Kit, req.BizId, req.TaskId)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download status get task failed, biz_id: %d, task_id: %s, duration_ms: %d, err: %v",
			req.BizId, req.TaskId, time.Since(start).Milliseconds(), err)
		return nil, err
	}
	// 1. 鉴权
	credential := getCredential(ctx)

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, task.BizID, projectID, envID, task.AppID)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download status get app meta failed, biz_id: %d, app_id: %d, task_id: %s, duration_ms: %d, err: %v",
			task.BizID, task.AppID, req.TaskId, time.Since(start).Milliseconds(), err)
		return nil, status.Errorf(codes.Aborted, "get app %d metadata failed, %s",
			task.AppID, err.Error())
	}
	if !credential.MatchApp(app.Name) {
		logs.CtxErrorf(im.Kit.Ctx, "async download status app permission denied, biz_id: %d, app: %s, task_id: %s, duration_ms: %d",
			task.BizID, app.Name, req.TaskId, time.Since(start).Milliseconds())
		return nil, status.Errorf(codes.PermissionDenied, "have not app %s permission", app.Name)
	}

	if !credential.MatchConfigItem(app.Name, task.FilePath, task.FileName) {
		logs.CtxErrorf(im.Kit.Ctx, "async download status file permission denied, biz_id: %d, app: %s, task_id: %s, file: %s/%s, duration_ms: %d",
			task.BizID, app.Name, req.TaskId, task.FilePath, task.FileName, time.Since(start).Milliseconds())
		return nil, status.Error(codes.PermissionDenied, "no permission download file")
	}

	taskStatus, err := s.bll.AsyncDownload().GetAsyncDownloadTaskStatus(im.Kit, req.BizId, req.TaskId)
	if err != nil {
		logs.CtxErrorf(im.Kit.Ctx, "async download status query failed, biz_id: %d, task_id: %s, duration_ms: %d, err: %v",
			req.BizId, req.TaskId, time.Since(start).Milliseconds(), err)
		return nil, err
	}

	logs.CtxInfof(im.Kit.Ctx, "async download status request finished, biz_id: %d, task_id: %s, status: %s, duration_ms: %d",
		req.BizId, req.TaskId, taskStatus, time.Since(start).Milliseconds())

	var status pbfs.AsyncDownloadStatus

	switch taskStatus {
	case types.AsyncDownloadJobStatusSuccess:
		status = pbfs.AsyncDownloadStatus_SUCCESS
	case types.AsyncDownloadJobStatusPending, types.AsyncDownloadJobStatusRunning:
		status = pbfs.AsyncDownloadStatus_DOWNLOADING
	case types.AsyncDownloadJobStatusFailed, types.AsyncDownloadJobStatusTimeout:
		status = pbfs.AsyncDownloadStatus_FAILED
	}
	resp := &pbfs.AsyncDownloadStatusResp{
		Status: status,
	}
	return resp, nil
}

// GetSingleKvMeta 获取单个kv mate data
func (s *Service) GetSingleKvMeta(ctx context.Context, req *pbfs.GetSingleKvValueReq) (
	*pbfs.GetSingleKvMetaResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if req.GetAppMeta() == nil || req.GetAppMeta().App == "" {
		return nil, status.Error(codes.InvalidArgument, "app_meta is required")
	}

	credential := getCredential(ctx)
	if !credential.MatchApp(req.AppMeta.App) {
		return nil, status.Errorf(codes.PermissionDenied, "not have app %s permission", req.AppMeta.App)
	}

	if !credential.MatchKv(req.AppMeta.App, req.Key) {
		return nil, status.Error(codes.PermissionDenied, "no permission get value")
	}

	projectID, envID, ok := getProjectEnv(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authorized project/env")
	}

	appID, err := s.bll.AppCache().GetAppID(im.Kit, req.BizId, projectID, envID, req.AppMeta.App)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, appID)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app failed, %s", err.Error()))
	}

	if app.ConfigType != table.KV {
		return nil, status.Errorf(codes.Aborted, "app not %s type", table.KV)
	}

	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.AppMeta.App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	metas, err := s.bll.Release().ListAppLatestReleaseKvMeta(im.Kit, meta)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(im.Kit, req.BizId, projectID, envID, req.AppMeta.App)
		}
		return nil, err
	}

	var kvMetas *pbfs.KvMeta
	for _, kv := range metas.Kvs {
		if kv.Key != req.GetKey() {
			continue
		}
		kvMetas = &pbfs.KvMeta{
			Key:      req.GetKey(),
			KvType:   kv.KvType,
			Revision: kv.Revision,
			KvAttachment: &pbkv.KvAttachment{
				BizId: kv.KvAttachment.BizId,
				AppId: kv.KvAttachment.AppId,
			},
			ContentSpec: kv.ContentSpec,
		}
	}

	resp := &pbfs.GetSingleKvMetaResp{
		Data: kvMetas,
	}

	return resp, nil
}

// GetSingleKvValue 获取单个kv
func (s *Service) GetSingleKvValue(ctx context.Context, req *pbfs.GetSingleKvValueReq) (*pbfs.GetSingleKvValueResp, error) {
	im, err := sfs.ParseFeedIncomingContext(ctx)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.GetAppMeta() == nil || req.GetAppMeta().App == "" {
		return nil, status.Error(codes.InvalidArgument, "app_meta is required")
	}

	credential := getCredential(ctx)
	if !credential.MatchApp(req.AppMeta.App) {
		return nil, status.Errorf(codes.PermissionDenied, "not have app %s permission", req.AppMeta.App)
	}

	if !credential.MatchKv(req.AppMeta.App, req.Key) {
		return nil, status.Error(codes.PermissionDenied, "no permission get value")
	}
	projectID, envID, ok := getProjectEnv(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authorized project/env")
	}
	appID, err := s.bll.AppCache().GetAppID(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}

	app, err := s.bll.AppCache().GetMeta(im.Kit, req.BizId, projectID, envID, appID)
	if err != nil {
		if isNotFoundErr(err) {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("get app failed, %s", err.Error()))
		}
		return nil, status.Error(codes.Aborted, fmt.Sprintf("get app failed, %s", err.Error()))
	}

	if app.ConfigType != table.KV {
		return nil, status.Errorf(codes.Aborted, "app not %s type", table.KV)
	}

	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.GetAppMeta().App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	metas, err := s.bll.Release().ListAppLatestReleaseKvMeta(im.Kit, meta)
	if err != nil {
		return nil, err
	}

	rkv, err := s.bll.RKvCache().GetKvValue(im.Kit, req.BizId, appID, metas.ReleaseId, req.Key)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
			return nil, status.Errorf(codes.NotFound, "get rkv failed, %s", err.Error())
		}

		return nil, status.Errorf(codes.Aborted, "get rkv failed, %s", err.Error())
	}

	kv := &pbfs.GetSingleKvValueResp{
		Data: rkv.Value,
	}

	return kv, nil
}

// GetSingleFileContent 获取单文件内容
// nolint:funlen
func (s *Service) GetSingleFileContent(req *pbfs.GetSingleFileContentReq, stream pbfs.Upstream_GetSingleFileContentServer) error {
	// check if the sidecar's version can be accepted.
	if !sfs.IsAPIVersionMatch(req.ApiVersion) {
		st := status.New(codes.FailedPrecondition, "sdk's api version is too low, should be upgraded")
		st, err := st.WithDetails(&pbbase.ErrDetails{
			PrimaryError:   uint32(sfs.VersionIsTooLowFailed),
			SecondaryError: uint32(sfs.SDKVersionIsTooLowFailed),
		})
		if err != nil {
			return status.Errorf(codes.Internal, "grpc status with details failed %s", err.Error())
		}
		return st.Err()
	}

	im, err := sfs.ParseFeedIncomingContext(stream.Context())
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	projectID, envID, err := resolveProjectEnv(im, s.bll.AppCache())
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	ra := &meta.ResourceAttribute{Basic: meta.Basic{Type: meta.Sidecar, Action: meta.Access}, BizID: im.Meta.BizID}
	authorized, err := s.bll.Auth().Authorize(im.Kit, ra)
	if err != nil {
		return status.Errorf(codes.Aborted, "do authorization failed, %s", err.Error())
	}

	if !authorized {
		return status.Error(codes.PermissionDenied, "no permission to access bscp server")
	}

	if req.GetAppMeta() == nil || req.GetAppMeta().App == "" {
		return status.Error(codes.InvalidArgument, "app_meta is required")
	}

	appID, err := s.bll.AppCache().GetAppID(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
	if err != nil {
		if isNotFoundErr(err) {
			return status.Error(codes.NotFound, fmt.Sprintf("get app id failed, %s", err.Error()))
		}
		return status.Error(codes.Aborted, fmt.Sprintf("get app id failed, %s", err.Error()))
	}

	// path.Clean 会处理所有的 .. 和冗余的斜杠
	// 确保 "/app/dir/../secret/file" 变成 "/app/secret/file"
	cleanedPath := path.Clean(req.FilePath)

	// 如果 Clean 后的路径试图跳出根目录(变成 "..")，直接拦截
	if strings.HasPrefix(cleanedPath, "..") {
		return status.Error(codes.InvalidArgument, "invalid file path")
	}

	// 使用规范化后的路径进行拆分
	filePath, fileName := tools.SplitPathAndName(cleanedPath)
	if fileName == "" {
		return status.Error(codes.InvalidArgument, "file name is required")
	}

	// validate can file be downloaded by credential.
	match, err := s.bll.Auth().CanMatchCI(
		im.Kit, req.BizId, projectID, req.AppMeta.App, req.Token, filePath, fileName)
	if err != nil {
		return status.Errorf(codes.InvalidArgument, "do authorization failed, %s", err.Error())
	}

	if !match {
		return status.Error(codes.PermissionDenied, "no permission to download file")
	}

	meta := &types.AppInstanceMeta{
		BizID:     req.BizId,
		App:       req.GetAppMeta().App,
		AppID:     appID,
		Uid:       req.AppMeta.Uid,
		Labels:    req.AppMeta.Labels,
		ProjectID: projectID,
		EnvID:     envID,
	}

	metas, err := s.bll.Release().ListAppLatestReleaseMeta(im.Kit, meta)
	if err != nil {
		// appid等未找到, 刷新缓存, 客户端重试请求
		if isNotFoundErr(err) {
			s.bll.AppCache().RemoveCache(im.Kit, req.BizId, projectID, envID, req.GetAppMeta().App)
		}
		return err
	}

	data := findMatchingConfigItem(filePath, fileName, metas.ConfigItems)
	if data == nil {
		return status.Errorf(codes.NotFound, "file does not exist")
	}
	im.Kit.BizID = req.BizId
	body, contentLength, err := s.provider.Download(im.Kit, data.CommitSpec.GetContent().GetSignature())
	if err != nil {
		return status.Errorf(codes.Internal, "download file failed: %v", err)
	}
	defer body.Close()

	buffer := make([]byte, 1024)

	for {
		n, err := body.Read(buffer)
		if n > 0 {
			chunk := &pbfs.SingleFileChunk{Content: buffer[:n], ContentLength: contentLength}
			if err = stream.Send(chunk); err != nil {
				return status.Errorf(codes.Internal, "send chunk failed: %v", err)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return status.Errorf(codes.Internal, "reading file failed: %v", err)
		}
	}

	return nil
}

func (s *Service) handleResourceUsageMetrics(bizID uint32, appName string, resource sfs.ResourceUsage) {
	if !s.mc.shouldReport(bizID) {
		return
	}
	s.mc.clientMaxCPUUsage.WithLabelValues(strconv.Itoa(int(bizID)), appName).Set(resource.CpuMaxUsage)
	s.mc.clientCurrentCPUUsage.WithLabelValues(strconv.Itoa(int(bizID)), appName).Set(resource.CpuUsage)
	s.mc.clientMaxMemUsage.WithLabelValues(strconv.Itoa(int(bizID)), appName).Set(float64(resource.MemoryMaxUsage))
	s.mc.clientCurrentMemUsage.WithLabelValues(strconv.Itoa(int(bizID)), appName).Set(float64(resource.MemoryUsage))
}

// verifyAgentBelongsToBiz 验证 agent 是否属于指定的业务
// nolint
func (s *Service) verifyAgentBelongsToBiz(kt *kit.Kit, agentID string, bizID uint32, appID uint32, appName string) error {
	start := time.Now()
	if agentID == "" {
		logs.CtxWarnf(kt.Ctx, "verify agent id belongs to biz skipped, agentID is empty, appID: %d, appName: %s, duration_ms: %d",
			appID, appName, time.Since(start).Milliseconds())
		return nil
	}

	verifyAgentIDBelongs := cc.FeedServer().VerifyAgentIDBelongs
	// 检查 app 是否在白名单中
	isInWhitelist := verifyAgentIDBelongs.IsAppAllowed(appID)
	if isInWhitelist {
		logs.CtxWarnf(kt.Ctx, "verify agent id belongs to biz skipped because app is in whitelist, appID: %d, appName: %s, duration_ms: %d",
			appID, appName, time.Since(start).Milliseconds())
		return nil
	}

	// app 不在白名单中，需要验证 agentID 是否属于当前业务
	getAgentBizReq := &pbcs.GetAgentBizReq{
		AgentId: agentID,
	}
	getAgentBizResp, err := s.bll.Client().CS().GetAgentBiz(kt.RpcCtx(), getAgentBizReq)
	// 查询一次，但是不判断结果，只用作日志记录
	if !verifyAgentIDBelongs.Enabled {
		if err != nil {
			logs.CtxErrorf(kt.Ctx, "[log verify agent id]get agent biz failed, agent: %s, app: %s, duration_ms: %d, err: %s",
				agentID, appName, time.Since(start).Milliseconds(), err.Error())
			return nil
		}
		if getAgentBizResp == nil {
			logs.CtxErrorf(kt.Ctx, "[log verify agent id]get agent biz not found, agent: %s, app: %s, duration_ms: %d",
				agentID, appName, time.Since(start).Milliseconds())
			return nil
		}
		if !getAgentBizResp.Found {
			logs.CtxErrorf(kt.Ctx, "[log verify agent id]get agent biz not found, agent: %s, app: %s, duration_ms: %d",
				agentID, appName, time.Since(start).Milliseconds())
			return nil
		}
		if getAgentBizResp.BizId != bizID {
			logs.CtxErrorf(kt.Ctx, "[log verify agent id]agent biz mismatch, agent: %s, app: %s, expected biz: %d, actual biz: %d, duration_ms: %d",
				agentID, appName, bizID, getAgentBizResp.BizId, time.Since(start).Milliseconds())
			return nil
		}
		logs.CtxInfof(kt.Ctx, "[log verify agent id]verify agent id belongs to biz, agent belongs to biz, agent: %s, app: %s, duration_ms: %d",
			agentID, appName, time.Since(start).Milliseconds())
		return nil
	}

	// 检查是否需要使用 CMDB 兜底验证（加上开关和条件判断）
	needFallback := err != nil || getAgentBizResp == nil || !getAgentBizResp.Found
	if verifyAgentIDBelongs.NeedFallbackToCmdb && needFallback {
		fallbackReason := s.getFallbackReason(err, getAgentBizResp)
		logs.CtxWarnf(kt.Ctx, "get agent biz %s, trying CMDB fallback, agent: %s", fallbackReason, agentID)

		// 验证 agent 是否属于当前业务
		if err = s.validateAgentIsInBiz(kt.Ctx, agentID, bizID); err != nil {
			logs.CtxErrorf(kt.Ctx, "validate agent belongs to biz failed, use cmdb fallback, duration_ms: %d, err: %s",
				time.Since(start).Milliseconds(), err.Error())
			return err
		}
		logs.CtxInfof(kt.Ctx, "verify agent belongs to biz success with CMDB fallback, agent: %s, biz_id: %d, duration_ms: %d",
			agentID, bizID, time.Since(start).Milliseconds())
		return nil
	}

	// agent 属于其他业务，拒绝访问
	if getAgentBizResp == nil {
		return status.Errorf(codes.PermissionDenied,
			"agent %s business info not found, cannot verify belongs to business %d, and app %s is not in cross-business whitelist",
			agentID, bizID, appName)
	}
	if getAgentBizResp.BizId != bizID {
		return status.Errorf(codes.PermissionDenied,
			"agent %s belongs to business %d, not %d, and app %s is not in cross-business whitelist",
			agentID, getAgentBizResp.BizId, bizID, appName)
	}

	logs.CtxInfof(kt.Ctx, "verify agent belongs to biz success, agent: %s, biz_id: %d, duration_ms: %d",
		agentID, bizID, time.Since(start).Milliseconds())

	return nil
}

// getFallbackReason returns the reason for using CMDB fallback
func (s *Service) getFallbackReason(err error, resp *pbcs.GetAgentBizResp) string {
	if err != nil {
		return fmt.Sprintf("failed, err: %v", err)
	}
	if resp == nil {
		return "response is nil"
	}
	if !resp.Found {
		return "not found in cache"
	}
	return "unknown reason"
}

// validateAgentIsInBiz validates agent business relationship using CMDB as fallback
func (s *Service) validateAgentIsInBiz(ctx context.Context, agentID string, bizID uint32) error {
	if s.cmdbService == nil {
		return status.Errorf(codes.Internal, "CMDB service not available")
	}

	hostResult, err := s.cmdbService.ListBizHosts(ctx, &bkcmdb.ListBizHostsRequest{
		BkBizID: int(bizID),
		Page: bkcmdb.PageParam{
			Start: 0,
			Limit: 1,
		},
		Fields: []string{"bk_host_id", "bk_agent_id", "bk_host_innerip"},
		HostPropertyFilter: &bkcmdb.HostPropertyFilter{
			Condition: bkcmdb.HostPropertyConditionAnd,
			Rules: []bkcmdb.HostPropertyRule{
				{Field: "bk_agent_id", Operator: bkcmdb.HostPropertyOperatorEqual, Value: agentID},
			},
		},
	})
	if err != nil {
		logs.CtxErrorf(ctx, "failed to query CMDB for agent %s in business %d, err: %v", agentID, bizID, err)
		return status.Errorf(codes.Internal, "CMDB fallback failed for agent %s in business %d: %v", agentID, bizID, err)
	}

	if len(hostResult.Info) == 0 {
		return status.Errorf(codes.PermissionDenied, "agent %s not found in business %d", agentID, bizID)
	}

	return nil
}

// 暴露客户端版本变更事件到metrics
func (s *Service) clientEventChangeRecord(basicData *sfs.BasicData, appMeta *sfs.SideAppMeta) {
	if !s.mc.shouldReport(basicData.BizID) {
		return
	}
	if basicData == nil && appMeta == nil {
		return
	}

	versionChange := prm.Labels{
		"biz":                 fmt.Sprint(basicData.BizID),
		"app":                 appMeta.App,
		"clientType":          string(basicData.ClientType),
		"clientMode":          basicData.ClientMode.String(),
		"originalReleaseID":   fmt.Sprint(appMeta.CurrentReleaseID),
		"targetReleaseID":     fmt.Sprint(appMeta.TargetReleaseID),
		"releaseChangeStatus": appMeta.ReleaseChangeStatus.String(),
	}

	s.mc.changeTotalNumber.With(versionChange).Inc()
	s.mc.changeTotalFileNumber.With(versionChange).Add(float64(appMeta.TotalFileNum))
	s.mc.changeTotalFileSize.With(versionChange).Observe(float64(appMeta.TotalFileSize))
	s.mc.changeTotalSeconds.With(versionChange).Observe(float64(appMeta.TotalSeconds))

}
