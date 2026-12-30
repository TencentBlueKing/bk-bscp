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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/panjf2000/ants/v2"
	"github.com/saintfish/chardet"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/archive"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbci "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/config-item"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
	"github.com/TencentBlueKing/bk-bscp/pkg/types"
)

var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

type configImport struct {
	authorizer auth.Authorizer
	provider   repository.Provider
	cfgClient  pbcs.ConfigClient
	mc         *metric
}

// TemplateConfigFileImport Import template config file
// nolint:funlen
func (c *configImport) TemplateConfigFileImport(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	// Ensure r.Body is closed after reading
	defer r.Body.Close()

	unzipStr := r.Header.Get("X-Bscp-Unzip")
	unzip, _ := strconv.ParseBool(unzipStr)

	tmplSpaceID, ok := c.authorizeTemplateImport(w, r, kt)
	if !ok {
		return
	}

	fileName := chi.URLParam(r, "filename")

	// 对获取到的URL参数进行解码
	fileName, err := url.PathUnescape(fileName)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "invalid file name"))))
		return
	}

	// Validate file name
	if err = tools.ValidateFileName(kt, fileName); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	limitUploadBody(w, r, kt.BizID, unzip)

	c.importTemplates(w, r, kt, tmplSpaceID, r.Body, r.ContentLength, fileName, unzip)
}

// authorizeTemplateImport 校验模板空间 ID 和业务权限，失败时已写入响应
func (c *configImport) authorizeTemplateImport(w http.ResponseWriter, r *http.Request, kt *kit.Kit) (uint32, bool) {
	tmplSpaceID, _ := strconv.Atoi(chi.URLParam(r, "template_space_id"))
	if tmplSpaceID == 0 {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "id is required"))))
		return 0, false
	}

	// 模板只有业务权限
	res := []*meta.ResourceAttribute{
		{Basic: meta.Basic{Type: meta.Biz, Action: meta.FindBusinessResource}, BizID: kt.BizID},
	}
	if err := c.authorizer.Authorize(kt, res...); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return 0, false
	}
	return uint32(tmplSpaceID), true
}

// importTemplates 解包并导入模板文件，body 为整文件或压缩包内容，size 为其字节数
// nolint:funlen
func (c *configImport) importTemplates(w http.ResponseWriter, r *http.Request, kt *kit.Kit, tmplSpaceID uint32,
	body io.Reader, size int64, fileName string, unzip bool) {
	start := time.Now()
	tmplSpaceIdStr := strconv.FormatUint(uint64(tmplSpaceID), 10)

	// Validation size
	totleContentLength, singleContentLength := getUploadConfig(kt.BizID)

	var maxSize int64
	if unzip {
		maxSize = totleContentLength
	} else {
		maxSize = singleContentLength
	}

	if err := checkUploadSize(kt, size, maxSize); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	buffer, combinedReader, err := peekFileHeader(body)
	if err != nil {
		if isRequestBodyTooLarge(err) {
			_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
			return
		}
		_ = render.Render(w, r,
			rest.BadRequest(errors.New(i18n.T(kt, "read file failed, err: %v", err))))
		return
	}

	// 默认当文件处理
	identifyFileType := archive.Unknown
	// 自动解压
	if unzip {
		identifyFileType = archive.IdentifyFileType(buffer)
	}

	// 创建目录
	dirPath := filepath.Join(os.TempDir(), constant.UploadTemporaryDirectory)
	if err = createTemporaryDirectory(dirPath); err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "create directory failed, err: %v", err))))
		return
	}
	// 随机生成临时目录
	tempDir, err := os.MkdirTemp(dirPath, "templateConfigItem-")
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "create temporary directory failed, err: %v", err))))
		return
	}

	defer func() { _ = os.RemoveAll(tempDir) }()

	if identifyFileType != archive.Unknown {
		if err = archive.Unpack(combinedReader, identifyFileType, tempDir,
			singleContentLength*constant.MB, totleContentLength*constant.MB); err != nil {
			if isRequestBodyTooLarge(err) {
				_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
				return
			}
			compare := new(errf.ErrorF)
			if errors.As(err, &compare) {
				if compare.Code == int32(archive.FileTooLarge) ||
					compare.Code == int32(archive.TotalFileTooLarge) {
					limitMB := singleContentLength
					if compare.Code == int32(archive.TotalFileTooLarge) {
						limitMB = totleContentLength
					}
					_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt,
						"decompress the file. The size of file %s exceeds the maximum limit of %s", compare.Message,
						tools.BytesToHumanReadable(uint64(limitMB*constant.MB))))))
					return
				}
			}
			_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "decompression failed, err: %v", err))))
			return
		}
	} else {
		if err = tools.SecureSaveFile(kt, combinedReader, tempDir, fileName); err != nil {
			if isRequestBodyTooLarge(err) {
				_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
				return
			}
			_ = render.Render(w, r, rest.BadRequest(err))
			return
		}
	}

	// 先扫描一遍文件夹，获取路径和名称，
	fileItems, err := getFilePathsAndNames(tempDir)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "upload file failed, err: %v", err))))
		return
	}

	// 扫描某个目录大小
	// 暴露 metrics
	totalSize, _ := getDirSize(dirPath)
	c.uploadFileMetrics(kt.BizID, tmplSpaceIdStr, totalSize)

	if err = c.checkFileConfictsWithTemplates(kt, tmplSpaceID, fileItems); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	folder, err := c.processAndUploadDirectoryFiles(kt, tempDir, len(fileItems))
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "upload file failed, err: %v", err))))
		return
	}

	defer func() {
		c.reporMetrics(kt.BizID, float64(len(folder)), totalSize, start)
	}()

	templateItems := []*pbcs.ListTemplateByTupleReq_Item{}
	uploadErrCount := 0
	for _, item := range folder {
		if item.Err != nil {
			uploadErrCount++
		}
		templateItems = append(templateItems, &pbcs.ListTemplateByTupleReq_Item{
			Name: item.File.Name,
			Path: item.File.Path,
		})
	}

	// 压缩包里面文件过多会导致sql占位符不够, 需要分批处理
	batchSize := constant.UploadBatchSize
	templateItem := map[string]*pbcs.ListTemplateByTupleResp_Item{}
	for i := 0; i < len(templateItems); i += batchSize {
		end := min(i+batchSize, len(templateItems))
		batch := templateItems[i:end]
		// 批量验证biz_id、template_space_id、name、path是否存在
		tuple, err := c.cfgClient.ListTemplateByTuple(kt.RpcCtx(), &pbcs.ListTemplateByTupleReq{
			BizId:           kt.BizID,
			TemplateSpaceId: tmplSpaceID,
			ProjectId:       kt.ProjectID,
			Items:           batch,
		})
		if err != nil {
			_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "list template config failed, err: %v", err))))
			return
		}
		if len(tuple.Items) > 0 {
			for _, item := range tuple.Items {
				templateItem[path.Join(item.GetTemplateRevision().GetSpec().Path,
					item.GetTemplateRevision().GetSpec().GetName())] = item
			}
		}
	}

	exist := make([]*types.TemplateItem, 0)
	nonExist := make([]*types.TemplateItem, 0)
	for _, item := range folder {
		pathName := path.Join(item.File.Path, item.File.Name)
		data, ok := templateItem[pathName]
		newItem := &types.TemplateItem{
			Name:     item.File.Name,
			Path:     item.File.Path,
			FileType: item.File.FileType,
			Sign:     item.File.Sign,
			ByteSize: item.File.ByteSize,
			Md5:      item.File.Md5,
		}
		if !ok {
			newItem.FileMode = string(table.Unix)
			nonExist = append(nonExist, newItem)
		} else {
			newItem.Id = data.GetTemplate().GetId()
			newItem.FileMode = data.GetTemplateRevision().GetSpec().GetFileMode()
			newItem.Memo = data.GetTemplate().GetSpec().GetMemo()
			newItem.Privilege = data.GetTemplateRevision().GetSpec().GetPermission().GetPrivilege()
			newItem.User = data.GetTemplateRevision().GetSpec().GetPermission().GetUser()
			newItem.UserGroup = data.GetTemplateRevision().GetSpec().GetPermission().GetUserGroup()
			exist = append(exist, newItem)
		}
	}

	msg := i18n.T(kt, "upload completed")
	if uploadErrCount > 0 {
		msg = i18n.T(kt, "upload completed, %d failed", uploadErrCount)
	}
	sortByPathName(exist)
	sortByPathName(nonExist)
	_ = render.Render(w, r, rest.OKRender(&types.TemplatesImportResp{
		Exist:    exist,
		NonExist: nonExist,
		Msg:      msg,
	}))
}

// ConfigFileImport Import config file
func (c *configImport) ConfigFileImport(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	// Ensure r.Body is closed after reading
	defer r.Body.Close()

	unzipStr := r.Header.Get("X-Bscp-Unzip")
	unzip, _ := strconv.ParseBool(unzipStr)

	if !c.authorizeConfigImport(w, r, kt) {
		return
	}

	fileName := chi.URLParam(r, "filename")

	// 对获取到的URL参数进行解码
	fileName, err := url.PathUnescape(fileName)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "invalid file name"))))
		return
	}

	// Validate file name
	if err = tools.ValidateFileName(kt, fileName); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	limitUploadBody(w, r, kt.BizID, unzip)

	c.importConfigItems(w, r, kt, r.Body, r.ContentLength, fileName, unzip)
}

// authorizeConfigImport 校验服务 ID 和服务编辑权限，失败时已写入响应
func (c *configImport) authorizeConfigImport(w http.ResponseWriter, r *http.Request, kt *kit.Kit) bool {
	appId, _ := strconv.Atoi(chi.URLParam(r, "app_id"))
	if appId == 0 {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "id is required"))))
		return false
	}
	kt.AppID = uint32(appId)

	res := meta.AppAuthResources(kt.BizID, kt.ProjectID, kt.EnvID, kt.AppID, meta.Update)
	if err := c.authorizer.Authorize(kt, res...); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return false
	}
	return true
}

// importConfigItems 解包并导入服务配置文件，body 为整文件或压缩包内容，size 为其字节数
// nolint:funlen,gocyclo
func (c *configImport) importConfigItems(w http.ResponseWriter, r *http.Request, kt *kit.Kit, body io.Reader,
	size int64, fileName string, unzip bool) {
	start := time.Now()
	appIdStr := strconv.FormatUint(uint64(kt.AppID), 10)

	// Validation size
	totleContentLength, singleContentLength := getUploadConfig(kt.BizID)
	var maxSize int64
	if unzip {
		maxSize = totleContentLength
	} else {
		maxSize = singleContentLength
	}
	if err := checkUploadSize(kt, size, maxSize); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	buffer, combinedReader, err := peekFileHeader(body)
	if err != nil {
		if isRequestBodyTooLarge(err) {
			_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
			return
		}
		_ = render.Render(w, r,
			rest.BadRequest(errors.New(i18n.T(kt, "read file failed, err: %v", err))))
		return
	}

	// 默认当文件处理
	identifyFileType := archive.Unknown
	// 自动解压
	if unzip {
		identifyFileType = archive.IdentifyFileType(buffer)
	}

	// 创建目录
	dirPath := path.Join(os.TempDir(), constant.UploadTemporaryDirectory)
	if err = createTemporaryDirectory(dirPath); err != nil {
		_ = render.Render(w, r,
			rest.BadRequest(errors.New(i18n.T(kt, "create directory failed, err: %v", err))))
		return
	}

	// 随机生成临时目录
	tempDir, err := os.MkdirTemp(dirPath, "configItem-")
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "create temporary directory failed, err: %v", err))))
		return
	}

	defer func() { _ = os.RemoveAll(tempDir) }()

	if identifyFileType != archive.Unknown {
		if err = archive.Unpack(combinedReader, identifyFileType, tempDir,
			singleContentLength*constant.MB, totleContentLength*constant.MB); err != nil {
			if isRequestBodyTooLarge(err) {
				_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
				return
			}
			compare := new(errf.ErrorF)
			if errors.As(err, &compare) {
				if compare.Code == int32(archive.FileTooLarge) ||
					compare.Code == int32(archive.TotalFileTooLarge) {
					limitMB := singleContentLength
					if compare.Code == int32(archive.TotalFileTooLarge) {
						limitMB = totleContentLength
					}
					_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt,
						"decompress the file. The size of file %s exceeds the maximum limit of %s", compare.Message,
						tools.BytesToHumanReadable(uint64(limitMB*constant.MB))))))
					return
				}
			}
			_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "decompression failed, err: %v", err))))
			return
		}
	} else {
		if err = tools.SecureSaveFile(kt, combinedReader, tempDir, fileName); err != nil {
			if isRequestBodyTooLarge(err) {
				_ = render.Render(w, r, rest.BadRequest(uploadTooLargeErr(kt, maxSize)))
				return
			}
			_ = render.Render(w, r, rest.BadRequest(err))
			return
		}
	}

	// 先扫描一遍文件夹，获取路径和名称，
	fileItems, err := getFilePathsAndNames(tempDir)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "upload file failed, err: %v", err))))
		return
	}

	// 扫描某个目录大小
	// 暴露 metrics
	totalSize, _ := getDirSize(dirPath)
	c.uploadFileMetrics(kt.BizID, appIdStr, totalSize)

	if err = c.checkFileConfictsWithNonTemplates(kt, fileItems); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	defer func() {
		c.reporMetrics(kt.BizID, float64(len(fileItems)), totalSize, start)
	}()

	// 批量验证biz_id、app_id、name、path是否存在
	configItems := []*pbcs.ListConfigItemByTupleReq_Item{}
	for _, item := range fileItems {
		configItems = append(configItems, &pbcs.ListConfigItemByTupleReq_Item{
			Name: item.Name,
			Path: item.Path,
		})
	}

	// 压缩包里面文件过多会导致sql占位符不够, 需要分批处理
	batchSize := constant.UploadBatchSize
	configItem := map[string]*pbci.ConfigItem{}
	for i := 0; i < len(configItems); i += batchSize {
		end := i + batchSize
		if end > len(configItems) {
			end = len(configItems)
		}
		batch := configItems[i:end]
		tuple, errC := c.cfgClient.ListConfigItemByTuple(kt.RpcCtx(), &pbcs.ListConfigItemByTupleReq{
			BizId:     kt.BizID,
			AppId:     kt.AppID,
			Items:     batch,
			ProjectId: kt.ProjectID,
			EnvId:     kt.EnvID,
		})
		if errC != nil {
			_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "list config item failed, err: %v", errC))))
			return
		}
		for _, item := range tuple.GetDetails() {
			configItem[path.Join(item.GetSpec().GetPath(), item.GetSpec().GetName())] = item
		}
	}

	// 配置项总数 + 引入的套餐配置项数量 - 已存在的数量 + 新增的数量
	result, err := c.cfgClient.GetTemplateAndNonTemplateCICount(kt.RpcCtx(), &pbcs.GetTemplateAndNonTemplateCICountReq{
		BizId: kt.BizID,
		AppId: kt.AppID,
	})
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(
			i18n.T(kt, "get the current number of service config items failed, err: %v", err))))
		return
	}

	addCount := len(fileItems) - len(configItem)
	total := int(result.GetConfigItemCount()+result.GetTemplateConfigItemCount()) + len(configItem) + addCount
	limit := getAppConfigCnt(kt.BizID)
	if total > limit {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt,
			"decompress file failed, exceeding the maximum file limit threshold of %d", limit))))
		return
	}

	folder, err := c.processAndUploadDirectoryFiles(kt, tempDir, len(fileItems))
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(errors.New(i18n.T(kt, "upload file failed, err: %v", err))))
		return
	}

	uploadErrCount := 0
	for _, item := range folder {
		if item.Err != nil {
			uploadErrCount++
		}
	}

	exist := make([]*types.TemplateItem, 0)
	nonExist := make([]*types.TemplateItem, 0)
	for _, item := range folder {
		pathName := path.Join(item.File.Path, item.File.Name)
		config, ok := configItem[pathName]
		newItem := &types.TemplateItem{
			Name:     item.File.Name,
			Path:     item.File.Path,
			FileType: item.File.FileType,
			Sign:     item.File.Sign,
			ByteSize: item.File.ByteSize,
			Md5:      item.File.Md5,
		}
		if !ok {
			newItem.FileMode = string(table.Unix)
			nonExist = append(nonExist, newItem)
		} else {
			newItem.Id = config.GetId()
			newItem.FileMode = config.GetSpec().GetFileMode()
			newItem.Memo = config.GetSpec().GetMemo()
			newItem.Privilege = config.GetSpec().GetPermission().GetPrivilege()
			newItem.User = config.GetSpec().GetPermission().GetUser()
			newItem.UserGroup = config.GetSpec().GetPermission().GetUserGroup()
			exist = append(exist, newItem)
		}
	}

	msg := i18n.T(kt, "upload completed")
	if uploadErrCount > 0 {
		msg = i18n.T(kt, "upload completed, %d failed", uploadErrCount)
	}
	sortByPathName(exist)
	sortByPathName(nonExist)
	_ = render.Render(w, r, rest.OKRender(&types.TemplatesImportResp{
		Exist:    exist,
		NonExist: nonExist,
		Msg:      msg,
	}))
}

// ImportByTransferReq 按中转文件导入的请求
type ImportByTransferReq struct {
	// TransferID 申请上传链接（kind=transfer）时返回的中转文件 ID
	TransferID string `json:"transfer_id"`
	// FileName 原始文件名，不解压时作为导入后的文件名
	FileName string `json:"file_name"`
	// Unzip 是否自动解压，对应旧导入接口的请求头 X-Bscp-Unzip
	Unzip bool `json:"unzip"`
}

// ConfigFileImportByTransfer 按中转文件导入服务配置
// ConfigFileImportByTransfer godoc
//
//	@Summary	按中转文件导入配置项
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id		path		int												true	"业务ID"
//	@Param		project_id	path		int												true	"项目ID"
//	@Param		env_id		path		int												true	"环境ID"
//	@Param		app_id		path		int												true	"服务ID"
//	@Param		data		body		ImportByTransferReq								true	"中转文件信息"
//	@Success	200			{object}	rest.OKResponse{data=types.TemplatesImportResp}	"desc"
//	@Router		/api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/config_item/import_by_transfer [post]
//	@ID			import_config_items_by_transfer
func (c *configImport) ConfigFileImportByTransfer(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	if !c.authorizeConfigImport(w, r, kt) {
		return
	}

	c.importByTransfer(w, r, kt, func(body io.Reader, size int64, req *ImportByTransferReq) {
		c.importConfigItems(w, r, kt, body, size, req.FileName, req.Unzip)
	})
}

// TemplateConfigFileImportByTransfer 按中转文件导入模板
// TemplateConfigFileImportByTransfer godoc
//
//	@Summary	按中转文件导入模板
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id				path		int												true	"业务ID"
//	@Param		project_id			path		int												true	"项目ID"
//	@Param		template_space_id	path		int												true	"模板空间ID"
//	@Param		data				body		ImportByTransferReq								true	"中转文件信息"
//	@Success	200					{object}	rest.OKResponse{data=types.TemplatesImportResp}	"desc"
//	@Router		/api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/import_by_transfer [post]
//	@ID			import_templates_by_transfer
func (c *configImport) TemplateConfigFileImportByTransfer(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	tmplSpaceID, ok := c.authorizeTemplateImport(w, r, kt)
	if !ok {
		return
	}

	c.importByTransfer(w, r, kt, func(body io.Reader, size int64, req *ImportByTransferReq) {
		c.importTemplates(w, r, kt, tmplSpaceID, body, size, req.FileName, req.Unzip)
	})
}

// importByTransfer 读取本业务的中转文件交给导入逻辑，结束后不论成功失败都删除中转文件
func (c *configImport) importByTransfer(w http.ResponseWriter, r *http.Request, kt *kit.Kit,
	doImport func(body io.Reader, size int64, req *ImportByTransferReq)) {
	direct, ok := repository.AsDirectAccessor(c.provider)
	if !ok {
		_ = render.Render(w, r, rest.BadRequest(repository.ErrDirectAccessUnsupported))
		return
	}

	req := new(ImportByTransferReq)
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	if err := tools.ValidateFileName(kt, req.FileName); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	obj, err := repository.TransferObject(kt.BizID, req.TransferID)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	defer func() {
		if delErr := direct.Delete(kt, obj); delErr != nil {
			logs.Errorf("delete transfer file %s failed, err: %v, rid: %s", obj.Path, delErr, kt.Rid)
		}
	}()

	metadata, err := direct.Stat(kt, obj)
	if err != nil {
		if errors.Is(err, errf.ErrFileContentNotFound) {
			_ = render.Render(w, r, rest.BadRequest(errors.New("transfer file not found, please upload again")))
			return
		}
		renderRepoErr(w, r, kt, err)
		return
	}

	body, _, err := direct.Open(kt, obj)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}
	defer body.Close()

	// 除元数据大小外，再按实际读取字节数限制中转文件内容
	totleContentLength, singleContentLength := getUploadConfig(kt.BizID)
	maxSize := singleContentLength
	if req.Unzip {
		maxSize = totleContentLength
	}
	body = http.MaxBytesReader(w, body, maxSize*constant.MB)

	doImport(body, metadata.ByteSize, req)
}

// peekFileHeader 读取前 512 字节用于识别文件类型，返回的 reader 仍包含完整内容
func peekFileHeader(body io.Reader) ([]byte, io.Reader, error) {
	buffer := make([]byte, 512)
	// 网络流单次 Read 可能不足 512 字节，tar 的类型标识在第 257 字节之后
	n, err := io.ReadFull(body, buffer)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, nil, err
	}
	return buffer[:n], io.MultiReader(bytes.NewReader(buffer[:n]), body), nil
}

// limitUploadBody 用 http.MaxBytesReader 限制请求体大小，防止 chunked 传输绕过 Content-Length 校验
func limitUploadBody(w http.ResponseWriter, r *http.Request, bizID uint32, unzip bool) {
	totleContentLength, singleContentLength := getUploadConfig(bizID)
	maxSize := singleContentLength
	if unzip {
		maxSize = totleContentLength
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxSize*constant.MB)
}

// isRequestBodyTooLarge 判断错误是否由 http.MaxBytesReader 触发
func isRequestBodyTooLarge(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}

// uploadTooLargeErr 返回上传大小超限错误
func uploadTooLargeErr(kt *kit.Kit, maxSizeMB int64) error {
	return errors.New(i18n.T(kt, "upload failed, please make sure the file size does not exceed %s",
		tools.BytesToHumanReadable(uint64(maxSizeMB*constant.MB))))
}

// 检测上传文件的大小
func checkUploadSize(kt *kit.Kit, contentLength int64, maxSizeMB int64) error {
	maxSize := maxSizeMB * constant.MB
	if contentLength > maxSize {
		return uploadTooLargeErr(kt, maxSizeMB)
	}
	return nil
}

// getFilePathsAndNames Retrieve all files in the specified directory and
// return the path, name, and directory size of the files
func getFilePathsAndNames(fileDir string) ([]tools.CIUniqueKey, error) {

	rootDir := fileDir
	files := make([]tools.CIUniqueKey, 0)

	err := filepath.WalkDir(fileDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			fileInfo, err := d.Info()
			if err != nil {
				return err
			}
			fileDir, err := handlerFilePath(rootDir, path)
			if err != nil {
				return err
			}
			files = append(files, tools.CIUniqueKey{Path: fileDir, Name: fileInfo.Name()})
		}
		return nil
	})
	return files, err
}

// 处理目录中的文件，包括检测文件类型、计算 SHA-256 哈希值以及上传文件
func (c *configImport) processAndUploadDirectoryFiles(kt *kit.Kit, fileDir string, numFiles int) (
	[]types.UploadTask, error) {

	rootDir := fileDir
	results := make([]types.UploadTask, 0, numFiles)

	// 创建一个并发池
	pool, err := ants.NewPool(constant.MaxConcurrentUpload)
	if err != nil {
		return nil, fmt.Errorf("generates an instance of ants pool fail %v", err)
	}
	defer pool.Release()

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	err = filepath.WalkDir(fileDir, func(path string, file os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !file.IsDir() {
			wg.Add(1)
			upload := func() {
				defer func() {
					wg.Done()
					mu.Unlock()
				}()
				result, err := c.fileScannerHasherUploader(kt, path, rootDir, file)
				mu.Lock()
				results = append(results, types.UploadTask{
					File: result,
					Err:  err,
				})
			}
			// 提交上传任务到并发池中执行
			if submitErr := pool.Submit(upload); submitErr != nil {
				return submitErr
			}
		}
		return nil
	})
	wg.Wait()

	return results, err
}

// 扫描文件夹中的文件、计算 SHA-256 哈希值、检测文件类型并上传文件
func (c *configImport) fileScannerHasherUploader(kt *kit.Kit, path, rootDir string, file fs.DirEntry) (
	types.FileInfo, error) {

	resp := types.FileInfo{}

	fileInfo, err := file.Info()
	if err != nil {
		return resp, err
	}

	fileContent, err := os.Open(path)
	if err != nil {
		return resp, fmt.Errorf("open file fail filepath: %s; err: %s", path, err.Error())
	}
	defer fileContent.Close()

	filePath, err := handlerFilePath(rootDir, path)
	if err != nil {
		return resp, fmt.Errorf("handler file path fail filepath: %s; err: %s", path, err.Error())
	}

	hashString, err := calculateSHA256(fileContent)
	if err != nil {
		return resp, fmt.Errorf("calculate SHA256 fail filename: %s; err: %s", fileInfo.Name(), err.Error())
	}

	// NOCC:ineffassign/assign(设计如此)
	fileType, charest := "", ""
	// Check if the file size is greater than 5MB (5 * 1024 * 1024 bytes)
	if fileInfo.Size() > constant.MaxUploadTextFileSize {
		fileType = string(table.Binary)
	} else {
		// 从池中获取一个缓冲区
		fileBuffer := bufferPool.Get().(*bytes.Buffer)
		defer func() {
			// 清空缓冲区内容 以备复用
			fileBuffer.Reset()
			// 将缓冲区放回池中
			bufferPool.Put(fileBuffer)
		}()
		_, _ = fileContent.Seek(0, 0)
		_, _ = io.Copy(fileBuffer, fileContent)
		fileType = detectFileType(fileBuffer.Bytes())
		// 检测文件编码
		charest = detectFileCharest(fileBuffer.Bytes())
	}
	_, _ = fileContent.Seek(0, 0)

	// if err is ErrFileContentNotFound, the file does not exist. Do not handle it
	existObjectMetadata, err := c.provider.Metadata(kt, hashString)
	if err != nil && !errors.Is(err, errf.ErrFileContentNotFound) {
		return resp, err
	}

	resp.Name = fileInfo.Name()
	resp.FileType = fileType
	resp.Path = filePath
	// it exists in repo/cos without any errors
	if err == nil {
		resp.ByteSize = uint64(existObjectMetadata.ByteSize)
		resp.Sign = existObjectMetadata.Sha256
		return resp, nil
	}

	result, err := c.provider.Upload(kt, hashString, fileContent)
	if err != nil {
		return resp, fmt.Errorf("fiel upload fail filename: %s; err: %s", fileInfo.Name(), err.Error())
	}

	// 验证文件是否上传成功
	repoRes, err := c.provider.Metadata(kt, hashString)
	if err != nil {
		return resp, fmt.Errorf("fiel upload fail filename: %s; err: %s", fileInfo.Name(), err.Error())
	}

	resp.ByteSize = uint64(fileInfo.Size())
	resp.Sign = result.Sha256
	resp.Md5 = repoRes.Md5
	resp.Chartset = charest

	return resp, nil
}

// 使用 filepath.Rel 函数计算给定文件路径 path 相对于根目录 rootDir 的相对路径
func handlerFilePath(rootDir, path string) (string, error) {
	// 计算文件相对于根目录的相对路径
	fileDir, err := filepath.Rel(rootDir, path)
	if err != nil {
		return "", err
	}
	// 获取相对路径的目录部分
	fileDir = filepath.Dir(fileDir)
	// 如果目录部分为"."，将其设置为根目录"/"
	if fileDir == "." {
		fileDir = "/"
	} else {
		// 否则在目录前加上"/"
		fileDir = "/" + fileDir
	}
	return fileDir, nil
}

// 计算文件的SHA-256散列值
func calculateSHA256(reader io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, reader); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// 检测文件类型
func detectFileType(buf []byte) string {
	fileType := string(table.Text)
	// 通过前512字节判断
	filetype := http.DetectContentType(buf)
	if isTextType(filetype) {
		return fileType
	}

	// 通过是否能被utf8编码
	if !utf8.Valid(buf) {
		fileType = string(table.Binary)
	}

	return fileType
}

// 检测文件编码
func detectFileCharest(buf []byte) string {
	// 使用 chardet 检测字符集
	detector := chardet.NewTextDetector()
	results, err := detector.DetectAll(buf)
	if err != nil {
		return "UTF-8"
	}

	// 返回置信度最高的结果
	if len(results) > 0 {
		return results[0].Charset
	}
	return "UTF-8"
}

// 判断内容类型是否为文本类型
func isTextType(contentType string) bool {
	textTypes := []string{
		"text/plain",
		"text/html",
		"text/css",
		"text/javascript",
		"application/json",
		"application/xml",
		"application/xhtml+xml",
	}

	for _, t := range textTypes {
		if contentType == t {
			return true
		}
	}
	return false
}

func newConfigImportService(settings cc.Repository, authorizer auth.Authorizer,
	cfgClient pbcs.ConfigClient, mc *metric) (*configImport, error) {
	provider, err := repository.NewProvider(settings)
	if err != nil {
		return nil, err
	}
	config := &configImport{
		authorizer: authorizer,
		provider:   provider,
		cfgClient:  cfgClient,
		mc:         mc,
	}
	return config, nil
}

// 使用sort包按照路径+名称排序
func sortByPathName(myStructs []*types.TemplateItem) {
	// 使用 sort 包按照路径+名称排序
	sort.Slice(myStructs, func(i, j int) bool {
		// 先按照路径排序
		if myStructs[i].Path != myStructs[j].Path {
			return myStructs[i].Path < myStructs[j].Path
		}
		// 如果路径相同，则按照名称排序
		return myStructs[i].Name < myStructs[j].Name
	})
}

// 检测与非配置文件冲突
func (c *configImport) checkFileConfictsWithNonTemplates(kt *kit.Kit, files []tools.CIUniqueKey) error {
	// 获取服务下的所有非模板配置文件
	items, err := c.cfgClient.ListConfigItems(kt.RpcCtx(), &pbcs.ListConfigItemsReq{
		BizId:     kt.BizID,
		AppId:     kt.AppID,
		All:       true,
		ProjectId: kt.ProjectID,
		EnvId:     kt.EnvID,
	})
	if err != nil {
		return err
	}

	filesToCompare := []tools.CIUniqueKey{}
	for _, v := range items.GetDetails() {
		filesToCompare = append(filesToCompare, tools.CIUniqueKey{
			Name: v.Spec.Name,
			Path: v.Spec.Path,
		})
	}

	return tools.DetectFilePathConflicts(kt, files, filesToCompare)
}

// 检测与模板套餐下的文件冲突
func (c *configImport) checkFileConfictsWithTemplates(kt *kit.Kit, templateSpaceId uint32,
	files []tools.CIUniqueKey) error {
	// 获取该空间下所有文件
	items, err := c.cfgClient.ListTemplates(kt.RpcCtx(), &pbcs.ListTemplatesReq{
		BizId:           kt.BizID,
		TemplateSpaceId: templateSpaceId,
		All:             true,
		ProjectId:       kt.ProjectID,
	})
	if err != nil {
		return errors.New(i18n.T(kt, "list templates failed, err: %v", err))
	}
	filesToCompare := []tools.CIUniqueKey{}
	for _, v := range items.GetDetails() {
		filesToCompare = append(filesToCompare, tools.CIUniqueKey{
			Name: v.Spec.Name,
			Path: v.Spec.Path,
		})
	}

	return tools.DetectFilePathConflicts(kt, files, filesToCompare)
}

// Check if a directory exists and create it if it does not exist
func createTemporaryDirectory(dirPath string) error {
	// Check if the directory exists
	_, err := os.Stat(dirPath)
	if !os.IsNotExist(err) {
		return err
	}
	// If the directory does not exist, create it
	err = os.MkdirAll(dirPath, 0755)
	if err != nil {
		return err
	}
	return nil
}

// Function to calculate the size of a directory
func getDirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// 上传文件夹时暴露 metrics
func (c *configImport) uploadFileMetrics(bizID uint32, resourceID string, directorySize int64) {
	c.mc.currentUploadedFolderSize.WithLabelValues(strconv.FormatUint(uint64(bizID), 10),
		resourceID).Set(float64(directorySize))
}

func getUploadConfig(bizID uint32) (maxUploadContentLength, maxFileSize int64) {
	// 默认值
	resLimit := cc.ApiServer().FeatureFlags.ResourceLimit
	maxUploadContentLength, maxFileSize = int64(resLimit.Default.MaxUploadContentLength),
		int64(resLimit.Default.MaxFileSize)
	if resLimit, ok := cc.ApiServer().FeatureFlags.ResourceLimit.Spec[fmt.Sprintf("%d", bizID)]; ok {
		if resLimit.MaxUploadContentLength > 0 {
			maxUploadContentLength = int64(resLimit.MaxUploadContentLength)
		}
		if resLimit.MaxFileSize > 0 {
			maxFileSize = int64(resLimit.MaxFileSize)
		}
	}

	// NOCC:nakedret/ret(设计如此)
	return
}

func getAppConfigCnt(bizID uint32) int {
	if resLimit, ok := cc.ApiServer().FeatureFlags.ResourceLimit.Spec[fmt.Sprintf("%d", bizID)]; ok {
		if resLimit.AppConfigCnt > 0 {
			return int(resLimit.AppConfigCnt)
		}
	}
	return int(cc.ApiServer().FeatureFlags.ResourceLimit.Default.AppConfigCnt)
}

func (c *configImport) reporMetrics(bizID uint32, folder float64, totalSize int64, start time.Time) {
	bizIDLabel := strconv.FormatUint(uint64(bizID), 10)
	c.mc.uploadDuration.WithLabelValues(bizIDLabel).Observe(time.Since(start).Seconds())
	c.mc.uploadTotalSize.WithLabelValues(bizIDLabel).Add(float64(totalSize))
	c.mc.uploadFileCount.WithLabelValues(bizIDLabel).Add(folder)
}
