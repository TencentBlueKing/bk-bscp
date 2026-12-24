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
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/render"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

// repoService is http handler for repo services.
type repoService struct {
	// authorizer auth related operations.
	authorizer auth.Authorizer
	provider   repository.Provider
	// cfgsvr 校验文件摘要是否归属于当前服务或模板空间。
	cfgsvr pbcs.ConfigClient
}

// verifyContentSign 校验摘要是否由当前服务或模板空间引用。
func (s *repoService) verifyContentSign(kt *kit.Kit, sign string) error {
	if (kt.AppID == 0) == (kt.TmplSpaceID == 0) {
		return status.Error(codes.InvalidArgument, "expected exactly one app or template space")
	}

	if s.cfgsvr == nil {
		return status.Error(codes.Internal, "config server client is not initialized")
	}

	resp, err := s.cfgsvr.CheckContentSign(kt.RpcCtx(), &pbcs.CheckContentSignReq{
		BizId:           kt.BizID,
		AppId:           kt.AppID,
		TemplateSpaceId: kt.TmplSpaceID,
		Sign:            sign,
	})
	if err != nil {
		return err
	}
	if !resp.GetExists() {
		return status.Error(codes.PermissionDenied, "file content does not belong to the requested resource")
	}
	return nil
}

// renderRepoErr 根据 provider 调用错误选择响应:
// 请求 context 已超时/取消(如命中上传超时中间件)→ 504; 其它 → 400。
func renderRepoErr(w http.ResponseWriter, r *http.Request, kt *kit.Kit, err error) {
	if errors.Is(kt.Ctx.Err(), context.DeadlineExceeded) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		_ = render.Render(w, r, rest.GatewayTimeout(err))
		return
	}
	_ = render.Render(w, r, rest.BadRequest(err))
}

// UploadFile upload to repo provider
// UploadFile godoc
//
//	@Summary	上传文件内容
//	@Tags		文件相关
//	@Accept		plain
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string											true	"上传文件内容的SHA256值"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/upload [put]
//	@ID			upload_content
func (s *repoService) UploadFile(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.Update); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	// 检测上传文件的大小
	_, singleContentLength := getUploadConfig(kt.BizID)
	if err := checkUploadSize(kt, r.ContentLength, singleContentLength); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	body, err := spoolVerifiedUploadBody(kt, r, sign, singleContentLength)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	defer func() {
		name := body.Name()
		_ = body.Close()
		_ = os.Remove(name)
	}()

	metadata, err := s.provider.Upload(kt, sign, body)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}

	render.Render(w, r, rest.OKRender(metadata))
}

// spoolVerifiedUploadBody 将上传内容流式落盘并计算服务端 SHA256，与请求头声明的摘要一致后才允许上传，
// 避免客户端用合法 sign 写入不匹配内容覆盖对象存储。
func spoolVerifiedUploadBody(kt *kit.Kit, r *http.Request, sign string, maxSizeMB int64) (*os.File, error) {
	maxSize := maxSizeMB * constant.MB
	tmp, err := os.CreateTemp("", "bscp-content-upload-*")
	if err != nil {
		return nil, err
	}
	cleanup := func() {
		name := tmp.Name()
		_ = tmp.Close()
		_ = os.Remove(name)
	}

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(r.Body, maxSize+1))
	if err != nil {
		cleanup()
		return nil, err
	}
	if err = checkUploadSize(kt, written, maxSizeMB); err != nil {
		cleanup()
		return nil, err
	}

	computed := hex.EncodeToString(hasher.Sum(nil))
	if computed != sign {
		cleanup()
		return nil, fmt.Errorf("upload content sha256 %s does not match X-Bkapi-File-Content-Id %s", computed, sign)
	}
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		cleanup()
		return nil, err
	}

	return tmp, nil
}

// InnerUploadFile 上传文件内容的 inner 接口, 供内部系统以应用身份调用。
// 与 upload_content 共用一个处理函数会使两个资源的 operationId 重复, 因此单独定义。
// InnerUploadFile godoc
//
//	@Summary	上传文件内容（内部调用）
//	@Tags		文件相关
//	@Accept		plain
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string											true	"上传文件内容的SHA256值"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/inner/biz/{biz_id}/content/upload [put]
//	@ID			inner_upload_content
func (s *repoService) InnerUploadFile(w http.ResponseWriter, r *http.Request) {
	s.UploadFile(w, r)
}

// InitMultipartUploadFile init multipart upload to repo provider
// InitMultipartUploadFile godoc
//
//	@Summary	初始化文件分块上传
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int								true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int								false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int								false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string							true	"上传文件内容的SHA256值"
//	@Success	200							{object}	rest.OKResponse{data=string}	"分块上传ID"
//	@Router		/api/v1/biz/{biz_id}/content/multipart/init [post]
//	@ID			init_multipart_upload
func (s *repoService) InitMultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.Update); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	uploadID, err := s.provider.InitMultipartUpload(kt, sign)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}

	render.Render(w, r, rest.OKRender(uploadID))
}

// MultipartUploadFile multipart upload to repo provider
// MultipartUploadFile godoc
//
//	@Summary	分块上传文件内容
//	@Tags		文件相关
//	@Accept		plain
//	@Produce	json
//	@Param		biz_id						path		int				true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int				false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int				false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string			true	"上传文件内容的SHA256值"
//	@Param		X-Bscp-Upload-Id			header		string			true	"分块上传ID，由初始化分块上传接口返回"
//	@Param		X-Bscp-Part-Num				header		int				true	"分块序号，从1开始"
//	@Success	200							{object}	rest.OKResponse	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/multipart/upload [put]
//	@ID			multipart_upload
func (s *repoService) MultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.Update); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	uploadID, err := repository.GetMultipartUploadID(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	partNum, err := repository.GetPartNum(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	if err := s.provider.MultipartUpload(kt, sign, uploadID, partNum, r.Body); err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}

	render.Render(w, r, rest.OKRender(nil))
}

// CompleteMultipartUploadFile complete multipart upload to repo provider
// CompleteMultipartUploadFile godoc
//
//	@Summary	完成文件分块上传
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string											true	"上传文件内容的SHA256值"
//	@Param		X-Bscp-Upload-Id			header		string											true	"分块上传ID，由初始化分块上传接口返回"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/multipart/complete [post]
//	@ID			complete_multipart_upload
func (s *repoService) CompleteMultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.Update); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	uploadID, err := repository.GetMultipartUploadID(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	metadata, err := s.provider.CompleteMultipartUpload(kt, sign, uploadID)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}
	if metadata == nil || metadata.Sha256 != sign {
		// 合并后的对象摘要与声明不一致时清理对象，避免非法内容占用 sign 路径。
		if direct, ok := repository.AsDirectAccessor(s.provider); ok {
			if obj, objErr := repository.ContentObject(kt.BizID, sign); objErr == nil {
				_ = direct.Delete(kt, obj)
			}
		}
		render.Render(w, r, rest.BadRequest(errors.New("uploaded content sha256 does not match X-Bkapi-File-Content-Id")))
		return
	}

	render.Render(w, r, rest.OKRender(metadata))
}

// InnerInitMultipartUploadFile 初始化文件分块上传的 inner 接口, 供内部系统以应用身份调用。
// 与 init_multipart_upload 共用一个处理函数会使两个资源的 operationId 重复, 因此单独定义。
// InnerInitMultipartUploadFile godoc
//
//	@Summary	初始化文件分块上传（内部调用）
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int								true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int								false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int								false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string							true	"上传文件内容的SHA256值"
//	@Success	200							{object}	rest.OKResponse{data=string}	"分块上传ID"
//	@Router		/api/v1/inner/biz/{biz_id}/content/multipart/init [post]
//	@ID			inner_init_multipart_upload
func (s *repoService) InnerInitMultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	s.InitMultipartUploadFile(w, r)
}

// InnerMultipartUploadFile 分块上传文件内容的 inner 接口, 供内部系统以应用身份调用。
// 与 multipart_upload 共用一个处理函数会使两个资源的 operationId 重复, 因此单独定义。
// InnerMultipartUploadFile godoc
//
//	@Summary	分块上传文件内容（内部调用）
//	@Tags		文件相关
//	@Accept		plain
//	@Produce	json
//	@Param		biz_id						path		int				true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int				false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int				false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string			true	"上传文件内容的SHA256值"
//	@Param		X-Bscp-Upload-Id			header		string			true	"分块上传ID，由初始化分块上传接口返回"
//	@Param		X-Bscp-Part-Num				header		int				true	"分块序号，从1开始"
//	@Success	200							{object}	rest.OKResponse	"desc"
//	@Router		/api/v1/inner/biz/{biz_id}/content/multipart/upload [put]
//	@ID			inner_multipart_upload
func (s *repoService) InnerMultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	s.MultipartUploadFile(w, r)
}

// InnerCompleteMultipartUploadFile 完成文件分块上传的 inner 接口, 供内部系统以应用身份调用。
// 与 complete_multipart_upload 共用一个处理函数会使两个资源的 operationId 重复, 因此单独定义。
// InnerCompleteMultipartUploadFile godoc
//
//	@Summary	完成文件分块上传（内部调用）
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string											true	"上传文件内容的SHA256值"
//	@Param		X-Bscp-Upload-Id			header		string											true	"分块上传ID，由初始化分块上传接口返回"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/inner/biz/{biz_id}/content/multipart/complete [post]
//	@ID			inner_complete_multipart_upload
func (s *repoService) InnerCompleteMultipartUploadFile(w http.ResponseWriter, r *http.Request) {
	s.CompleteMultipartUploadFile(w, r)
}

// DownloadFile download file from provider repo
// DownloadFile godoc
//
//	@Summary	下载文件内容
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int												true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int												false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int												false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string											true	"上传文件内容的SHA256值"
//	@Success	200							{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/download [get]
//	@ID			download_content
func (s *repoService) DownloadFile(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.View); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	if err = s.verifyContentSign(kt, sign); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	body, contentLength, err := s.provider.Download(kt, sign)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}
	defer body.Close()

	w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	w.Header().Set("Content-Type", "application/octet-stream")
	_, err = io.Copy(w, body)
	if err != nil {
		klog.ErrorS(err, "download file", "sign", sign)
	}
}

// DownloadURLResponse 下载 URL 接口响应体, 只含临时预签名下载 URL 与有效期, 不含文件字节。
type DownloadURLResponse struct {
	DownloadURL   string `json:"download_url"`
	ExpireSeconds int    `json:"expire_seconds"`
}

// DownloadFileURL 获取文件内容的临时预签名下载 URL, 只返回 URL 与有效期, 不透传文件字节。
// DownloadFileURL godoc
//
//	@Summary	获取文件内容下载URL
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id						path		int											true	"业务ID"
//	@Param		X-Bscp-App-Id				header		int											false	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bscp-Template-Space-Id	header		int											false	"如果是模版配置项，则设置该模版空间ID"
//	@Param		X-Bkapi-File-Content-Id		header		string										true	"上传文件内容的SHA256值"
//	@Param		expire_seconds				query		int											false	"链接有效期（秒），范围 60～3600，不传时为 3600。存储不支持直连时固定为 3600"
//	@Success	200							{object}	rest.OKResponse{data=DownloadURLResponse}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/download_url [get]
//	@ID			get_content_download_url
func (s *repoService) DownloadFileURL(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.View); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	if err = s.verifyContentSign(kt, sign); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	expire, err := parseDownloadURLExpire(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	// 生成预签名 URL 前先预检内容存在性: bkrepo/cos 的 DownloadLink 只拼接 URL 不校验对象是否存在,
	// 未预检会对未上传的 sign 返回指向空对象的 URL
	if _, err = s.provider.Metadata(kt, sign); err != nil {
		if errors.Is(err, errf.ErrFileContentNotFound) {
			render.Render(w, r, rest.BadRequest(
				errors.New("file content not uploaded, please upload via UI/SDK first")))
			return
		}
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	// DownloadLink 的有效期固定为 1 小时，指定有效期时改用直连能力签发；不支持直连的存储忽略该参数
	if direct, ok := repository.AsDirectAccessor(s.provider); ok && expire > 0 {
		s.renderDirectDownloadURL(w, r, kt, direct, sign, expire)
		return
	}

	links, err := s.provider.DownloadLink(kt, sign, 1)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	// 多副本(ha)可能返回多条, 取首个非空 URL; 空切片/全空则报错防越界。
	downloadURL := ""
	for _, link := range links {
		if link != "" {
			downloadURL = link
			break
		}
	}
	if downloadURL == "" {
		render.Render(w, r, rest.BadRequest(errors.New("no available download url")))
		return
	}

	render.Render(w, r, rest.OKRender(&DownloadURLResponse{
		DownloadURL:   downloadURL,
		ExpireSeconds: repository.TempDownloadURLExpireSeconds,
	}))
}

func (s *repoService) renderDirectDownloadURL(w http.ResponseWriter, r *http.Request, kt *kit.Kit,
	direct repository.DirectAccessor, sign string, expire time.Duration) {
	obj, err := repository.ContentObject(kt.BizID, sign)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}
	downloadURL, err := direct.TempDownloadURL(kt, obj, expire)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}
	render.Render(w, r, rest.OKRender(&DownloadURLResponse{
		DownloadURL:   downloadURL,
		ExpireSeconds: int(expire.Seconds()),
	}))
}

// FileMetadata get repo head data
// FileMetadata godoc
//
//	@Summary	获取文件内容元数据
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id					path		int												true	"业务ID"
//	@Param		app-id					query		int												true	"如果是应用配置项，则设置该应用ID"
//	@Param		X-Bkapi-File-Content-Id	header		string											true	"上传文件内容的SHA256值"
//	@Success	200						{object}	rest.OKResponse{data=repository.ObjectMetadata}	"desc"
//	@Router		/api/v1/biz/{biz_id}/content/metadata [get]
//	@ID			get_content_metadata
func (s *repoService) FileMetadata(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if err := s.authorizeFile(kt, meta.View); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	sign, err := repository.GetFileSign(r)
	if err != nil {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	var exists bool
	metadata, err := s.provider.Metadata(kt, sign)
	if err != nil && !errors.Is(err, errf.ErrFileContentNotFound) {
		render.Render(w, r, rest.BadRequest(err))
		return
	}

	if err == nil {
		exists = true
	}

	render.Render(w, r, rest.OKRender(
		&repository.MetadataResponse{
			Exists:   exists,
			Metadata: metadata,
		},
	))
}

func newRepoService(settings cc.Repository, authorizer auth.Authorizer, cfgsvr pbcs.ConfigClient) (
	*repoService, error) {
	provider, err := repository.NewProvider(settings)
	if err != nil {
		return nil, err
	}

	repo := &repoService{
		authorizer: authorizer,
		provider:   provider,
		cfgsvr:     cfgsvr,
	}

	return repo, nil
}
