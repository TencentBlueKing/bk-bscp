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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/render"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
)

const (
	// uploadKindContent 配置内容，按 sha256 存放在业务仓库
	uploadKindContent = "content"
	// uploadKindTransfer 导入压缩包，存放在中转仓库
	uploadKindTransfer = "transfer"

	// uploadURLExpire 上传链接有效期，与整文件上传接口的超时一致
	uploadURLExpire = uploadTimeout

	// expireSecondsParam 下载链接有效期的查询参数
	expireSecondsParam         = "expire_seconds"
	minDownloadURLExpireSecond = 60
	maxDownloadURLExpireSecond = 3600
)

var signPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// CreateUploadURLReq 申请上传链接的请求
type CreateUploadURLReq struct {
	// Kind 上传类型：content 配置内容，transfer 导入压缩包
	Kind string `json:"kind"`
	// Sign 配置内容的 sha256，kind=content 时必填
	Sign string `json:"sign"`
	// ByteSize 文件大小
	ByteSize int64 `json:"byte_size"`
	// FileName 文件名，kind=transfer 时必填
	FileName string `json:"file_name"`
}

// UploadTarget 浏览器直传的目标
type UploadTarget struct {
	// UploadURL 临时上传链接，只能用 1 次
	UploadURL string `json:"upload_url"`
	// Method 上传使用的 HTTP 方法
	Method string `json:"method"`
	// Headers 上传时需要附带的请求头
	Headers map[string]string `json:"headers"`
	// ExpireSeconds 链接有效期
	ExpireSeconds int `json:"expire_seconds"`
}

// CreateUploadURLResp 申请上传链接的响应，配置内容已存在时只返回 exists=true
type CreateUploadURLResp struct {
	// Exists 配置内容是否已存在，已存在时不需要上传，直接调用确认接口
	Exists bool `json:"exists"`
	// TransferID 中转文件 ID，kind=transfer 时返回，导入时传入
	TransferID string `json:"transfer_id,omitempty"`
	*UploadTarget
}

// ConfirmUploadReq 确认上传的请求
type ConfirmUploadReq struct {
	// Sign 配置内容的 sha256
	Sign string `json:"sign"`
}

// contentViewResources 与下载接口相同：业务访问 + 服务查看，模板空间场景下 AppID 为 0
func contentViewResources(kt *kit.Kit) []*meta.ResourceAttribute {
	return []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: kt.BizID},
		{Basic: meta.Basic{Type: meta.App, Action: meta.View, ResourceID: kt.AppID}, BizID: kt.BizID},
	}
}

// directAccessor 鉴权并返回存储的直连能力，失败时已写入响应
func (s *repoService) directAccessor(w http.ResponseWriter, r *http.Request, kt *kit.Kit) (
	repository.DirectAccessor, bool) {
	if err := s.authorizer.Authorize(kt, contentViewResources(kt)...); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return nil, false
	}
	direct, ok := repository.AsDirectAccessor(s.provider)
	if !ok {
		_ = render.Render(w, r, rest.BadRequest(repository.ErrDirectAccessUnsupported))
		return nil, false
	}
	return direct, true
}

func parseSign(sign string) (string, error) {
	sign = strings.ToLower(sign)
	if !signPattern.MatchString(sign) {
		return "", errors.New("sign must be sha256 in hex")
	}
	return sign, nil
}

// CreateContentUploadURL 申请浏览器直传存储的临时上传链接
// CreateContentUploadURL godoc
//
//	@Summary	申请文件内容上传链接
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int											true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int											false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int											false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		data						body		CreateUploadURLReq							true	"上传信息"
//	@Success	200							{object}	rest.OKResponse{data=CreateUploadURLResp}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/upload_url [post]
//	@ID			create_content_upload_url
func (s *repoService) CreateContentUploadURL(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	direct, ok := s.directAccessor(w, r, kt)
	if !ok {
		return
	}

	req := new(CreateUploadURLReq)
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	if req.ByteSize < 0 {
		_ = render.Render(w, r, rest.BadRequest(errors.New("byte_size must not be negative")))
		return
	}

	switch req.Kind {
	case uploadKindContent:
		s.createContentUploadURL(w, r, kt, direct, req)
	case uploadKindTransfer:
		s.createTransferUploadURL(w, r, kt, direct, req)
	default:
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("kind must be %s or %s", uploadKindContent,
			uploadKindTransfer)))
	}
}

func (s *repoService) createContentUploadURL(w http.ResponseWriter, r *http.Request, kt *kit.Kit,
	direct repository.DirectAccessor, req *CreateUploadURLReq) {
	sign, err := parseSign(req.Sign)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	_, singleContentLength := getUploadConfig(kt.BizID)
	if err = checkUploadSize(kt, req.ByteSize, singleContentLength); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	obj, err := repository.ContentObject(kt.BizID, sign)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	metadata, err := direct.Stat(kt, obj)
	switch {
	case err == nil && metadata.Sha256 == sign:
		_ = render.Render(w, r, rest.OKRender(&CreateUploadURLResp{Exists: true}))
		return
	case err == nil:
		// 上传链接不覆盖已存在的对象，内容不一致时无法通过直传修复
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf(
			"content %s already exists but its sha256 is %s, please contact the administrator", sign,
			metadata.Sha256)))
		return
	case !errors.Is(err, errf.ErrFileContentNotFound):
		renderRepoErr(w, r, kt, err)
		return
	}

	uploadURL, err := direct.TempUploadURL(kt, obj, uploadURLExpire)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}
	_ = render.Render(w, r, rest.OKRender(&CreateUploadURLResp{UploadTarget: newUploadTarget(uploadURL)}))
}

func (s *repoService) createTransferUploadURL(w http.ResponseWriter, r *http.Request, kt *kit.Kit,
	direct repository.DirectAccessor, req *CreateUploadURLReq) {
	if err := tools.ValidateFileName(kt, req.FileName); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	totalContentLength, _ := getUploadConfig(kt.BizID)
	if err := checkUploadSize(kt, req.ByteSize, totalContentLength); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	obj, transferID, err := repository.NewTransferObject(kt.BizID, time.Now())
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	uploadURL, err := direct.TempUploadURL(kt, obj, uploadURLExpire)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}
	_ = render.Render(w, r, rest.OKRender(&CreateUploadURLResp{
		TransferID:   transferID,
		UploadTarget: newUploadTarget(uploadURL),
	}))
}

func newUploadTarget(uploadURL string) *UploadTarget {
	return &UploadTarget{
		UploadURL:     uploadURL,
		Method:        http.MethodPut,
		Headers:       map[string]string{},
		ExpireSeconds: int(uploadURLExpire.Seconds()),
	}
}

// ConfirmContentUpload 确认浏览器直传的配置内容，校验 sha256 和大小
// ConfirmContentUpload godoc
//
//	@Summary	确认文件内容上传
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		data						body		ConfirmUploadReq								true	"上传的内容"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/upload/confirm [post]
//	@ID			confirm_content_upload
func (s *repoService) ConfirmContentUpload(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	direct, ok := s.directAccessor(w, r, kt)
	if !ok {
		return
	}

	req := new(ConfirmUploadReq)
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	sign, err := parseSign(req.Sign)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	obj, err := repository.ContentObject(kt.BizID, sign)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	metadata, err := direct.Stat(kt, obj)
	if err != nil {
		if errors.Is(err, errf.ErrFileContentNotFound) {
			_ = render.Render(w, r, rest.BadRequest(errors.New("file content not uploaded")))
			return
		}
		renderRepoErr(w, r, kt, err)
		return
	}

	// 路径即 sha256，内容不一致只可能来自本次直传，删除后可重新上传
	if metadata.Sha256 != sign {
		if err = direct.Delete(kt, obj); err != nil {
			logs.Errorf("delete mismatched content %s failed, err: %v, rid: %s", sign, err, kt.Rid)
		}
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf(
			"uploaded content sha256 %s does not match sign %s, please upload again", metadata.Sha256, sign)))
		return
	}

	// 对象可能早已存在并被其他配置引用，超过上限时只拒绝，不删除
	_, singleContentLength := getUploadConfig(kt.BizID)
	if metadata.ByteSize > singleContentLength*constant.MB {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt,
			"upload failed, please make sure the file size does not exceed %s",
			tools.BytesToHumanReadable(uint64(singleContentLength*constant.MB))))))
		return
	}

	if syncMgr := s.provider.SyncManager(); syncMgr != nil {
		_ = syncMgr.PushToQueue(kt, sign)
	}

	_ = render.Render(w, r, rest.OKRender(metadata))
}

// parseDownloadURLExpire 解析下载链接有效期，未传时返回 0
func parseDownloadURLExpire(r *http.Request) (time.Duration, error) {
	raw := r.URL.Query().Get(expireSecondsParam)
	if raw == "" {
		return 0, nil
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds < minDownloadURLExpireSecond || seconds > maxDownloadURLExpireSecond {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", expireSecondsParam,
			minDownloadURLExpireSecond, maxDownloadURLExpireSecond)
	}
	return time.Duration(seconds) * time.Second, nil
}
