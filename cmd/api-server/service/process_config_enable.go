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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/render"
	"google.golang.org/grpc"

	pushmanager "github.com/TencentBlueKing/bk-bscp/internal/components/push_manager"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

// processConfigViewBizKey 与 data-service ConfigKeyPcvBiz 保持一致。
const processConfigViewBizKey = "pcv_biz"

type processConfigViewAPI interface {
	GetProcessConfigView(ctx context.Context, in *pbcs.GetProcessConfigViewReq, opts ...grpc.CallOption) (
		*pbcs.GetProcessConfigViewResp, error)
	ManageConfigKV(ctx context.Context, in *pbcs.ManageConfigKVReq, opts ...grpc.CallOption) (
		*pbcs.ManageConfigKVResp, error)
	SyncCmdbGseStatus(ctx context.Context, in *pbcs.SyncCmdbGseStatusReq, opts ...grpc.CallOption) (
		*pbcs.SyncCmdbGseStatusResp, error)
}

type pushEventSender interface {
	CreatePushEvent(ctx context.Context, req *pushmanager.CreatePushEventRequest) (
		*pushmanager.CreatePushEventResponse, error)
}

type processConfigEnableInput struct {
	BizID     uint32
	BizName   string
	Operator  string
	Receivers string
	Domain    string
}

// EnableProcessConfigViewReq 业务自助开启进程与配置管理请求
type EnableProcessConfigViewReq struct {
	BizName string `json:"biz_name"`
}

// EnableProcessConfigViewResp 业务自助开启进程与配置管理响应
type EnableProcessConfigViewResp struct {
	Enabled bool `json:"enabled"`
}

// EnableProcessConfigView 业务用户自助开启进程与配置管理。
// 已在白名单中时直接返回。首次写入成功后触发一次该业务的 CMDB/GSE 全量同步，
// 并按配置给平台管理员发 RTX。同步或通知失败都不影响开通。
// EnableProcessConfigView godoc
//
//	@Summary	业务自助开启进程与配置管理
//	@Tags		进程配置
//	@Accept		json
//	@Produce	json
//	@Param		biz_id	path		int													true	"业务ID"
//	@Param		data	body		EnableProcessConfigViewReq							false	"业务名，用于通知平台管理员"
//	@Success	200		{object}	rest.OKResponse{data=EnableProcessConfigViewResp}	"成功开启进程与配置管理"
//	@Router		/api/v1/config/biz_id/{biz_id}/process_config_view/enable [post]
//	@ID			enable_process_config_view
func (p *proxy) EnableProcessConfigView(w http.ResponseWriter, r *http.Request) {
	if !cc.ApiServer().FeatureFlags.ProcessConfigView.IsEnabled() {
		_ = render.Render(w, r, rest.BadRequest(errors.New("process config management is disabled")))
		return
	}

	kt := kit.MustGetKit(r.Context())
	if err := p.authorizer.Authorize(kt, &meta.ResourceAttribute{
		Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource},
		BizID: kt.BizID,
	}); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	var body EnableProcessConfigViewReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	var sender pushEventSender
	pm, err := pushmanager.New(cc.G().PushProvider)
	if err != nil {
		logs.Errorf("init push manager failed, skip notify, biz: %d, err: %v", kt.BizID, err)
	} else {
		sender = pm
	}

	err = enableProcessConfigView(kt.RpcCtx(), p.cfgClient, sender, processConfigEnableInput{
		BizID:     kt.BizID,
		BizName:   strings.TrimSpace(body.BizName),
		Operator:  kt.User,
		Receivers: cc.ApiServer().FeatureFlags.ProcessConfigView.NotifyReceivers,
		Domain:    cc.G().PushProvider.Config.Domain,
	})
	if err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}
	_ = render.Render(w, r, rest.OKRender(EnableProcessConfigViewResp{Enabled: true}))
}

func enableProcessConfigView(ctx context.Context, api processConfigViewAPI, push pushEventSender,
	in processConfigEnableInput) error {

	view, err := api.GetProcessConfigView(ctx, &pbcs.GetProcessConfigViewReq{BizId: in.BizID})
	if err != nil {
		return err
	}
	if view.GetEnabled() {
		return nil
	}

	_, err = api.ManageConfigKV(ctx, &pbcs.ManageConfigKVReq{
		Action: "append",
		Kvs: []*pbcs.ConfigKVItem{{
			Key:   processConfigViewBizKey,
			Value: strconv.FormatUint(uint64(in.BizID), 10),
		}},
	})
	if err != nil {
		return err
	}

	if _, syncErr := api.SyncCmdbGseStatus(ctx, &pbcs.SyncCmdbGseStatusReq{BizId: in.BizID}); syncErr != nil {
		logs.Errorf("trigger process config sync failed, biz: %d, err: %v", in.BizID, syncErr)
	}

	receivers := normalizeReceivers(in.Receivers)
	if receivers == "" || push == nil || strings.TrimSpace(in.Domain) == "" {
		return nil
	}
	resp, err := push.CreatePushEvent(ctx, &pushmanager.CreatePushEventRequest{
		Event: pushmanager.PushEvent{
			Domain: in.Domain,
			EventDetail: pushmanager.PushEventDetail{
				Fields: pushmanager.PushEventFields{
					Types:        string(pushmanager.PushTypeRTX),
					RTXReceivers: receivers,
					RTXTitle:     "业务开启进程与配置管理",
					RTXContent:   processConfigEnableContent(in),
				},
			},
			PushLevel: pushmanager.PushLevelReminder,
			BkBizName: strings.TrimSpace(in.BizName),
		},
	})
	if err != nil || (resp != nil && resp.Code != 0) {
		msg := ""
		if resp != nil {
			msg = resp.Message
		}
		logs.Errorf("notify process config view enabled failed, biz: %d, err: %v, message: %s",
			in.BizID, err, msg)
	}
	return nil
}

func processConfigEnableContent(in processConfigEnableInput) string {
	name := strings.TrimSpace(in.BizName)
	if name == "" {
		name = strconv.FormatUint(uint64(in.BizID), 10)
	}
	return fmt.Sprintf("业务 %s（ID: %d）已由 %s 开启进程与配置管理功能。", name, in.BizID, in.Operator)
}

func normalizeReceivers(raw string) string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		out = append(out, part)
	}
	return strings.Join(out, ",")
}
