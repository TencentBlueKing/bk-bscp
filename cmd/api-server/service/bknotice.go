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
	"net/http"

	"github.com/go-chi/render"

	"github.com/TencentBlueKing/bk-bscp/internal/components/bknotice"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

// bkNoticeService is http handler for bknotice service.
type bkNoticeService struct {
	client *bknotice.Client
}

// GetCurrentAnnouncements get current announcements
// GetCurrentAnnouncements godoc
//
//	@Summary	获取通知中心的当前公告
//	@Tags		系统相关
//	@Produce	json
//	@Success	200	{object}	rest.OKResponse	"desc"
//	@Router		/api/v1/announcements [get]
//	@ID			list_announcements
func (s *bkNoticeService) GetCurrentAnnouncements(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	announcements, err := s.client.GetCurrentAnnouncements(r.Context(), kt.TenantID, kt.Lang)
	if err != nil {
		logs.Errorf("get current announcements failed, rid: %s, err: %v", kt.Rid, err)
		_ = render.Render(w, r, &rest.ErrorResponse{
			HTTPStatusCode: http.StatusBadGateway,
			Error:          &rest.ErrorPayload{Code: "BAD_GATEWAY", Message: "failed to get current announcements"},
		})
		return
	}
	_ = render.Render(w, r, rest.OKRender(announcements))
}

func newBKNoticeService() (*bkNoticeService, error) {
	return &bkNoticeService{client: bknotice.NewClient(cc.ApiServer())}, nil
}
