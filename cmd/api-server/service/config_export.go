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
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"golang.org/x/sync/errgroup"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/iam/auth"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbtr "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/template-revision"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

const (
	// exportTemporaryDirectory 导出压缩包的本地临时目录，与导入目录分开，避免计入导入目录大小指标
	exportTemporaryDirectory = "export/files"
	// exportURLExpire 导出压缩包下载链接的有效期
	exportURLExpire = 5 * time.Minute
)

func newConfigExportService(settings cc.Repository, authorizer auth.Authorizer,
	cfgClient pbcs.ConfigClient) (*configExport, error) {
	provider, err := repository.NewProvider(settings)
	if err != nil {
		return nil, err
	}
	config := &configExport{
		authorizer: authorizer,
		provider:   provider,
		cfgClient:  cfgClient,
	}
	return config, nil
}

type configExport struct {
	authorizer auth.Authorizer
	provider   repository.Provider
	cfgClient  pbcs.ConfigClient
}

type download struct {
	commitSpec     *table.CommitSpec
	configItemSpec *table.ConfigItemSpec
}

// ExportURLResponse 导出链接接口的响应
type ExportURLResponse struct {
	// DownloadURL 压缩包的临时下载链接，只能用 1 次
	DownloadURL string `json:"download_url"`
	// FileName 压缩包文件名
	FileName string `json:"file_name"`
	// ExpireSeconds 链接有效期
	ExpireSeconds int `json:"expire_seconds"`
}

// ConfigFileExport 配置文件导出压缩包
func (c *configExport) ConfigFileExport(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	fileName, downloads, errResp := c.collectConfigItems(kt, r)
	if errResp != nil {
		_ = render.Render(w, r, errResp)
		return
	}

	w.Header().Set("Content-Disposition", contentDisposition(fileName))
	w.Header().Set("Content-Type", "application/zip")
	w.WriteHeader(http.StatusOK)

	if err := c.writeConfigItemsZip(kt, downloads, w); err != nil {
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("failed to download files: %v", err)))
	}
}

// ConfigFileExportURL 导出服务配置压缩包到中转仓库，返回临时下载链接
// ConfigFileExportURL godoc
//
//	@Summary	获取配置项压缩包下载链接
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id		path		int										true	"业务ID"
//	@Param		project_id	path		int										true	"项目ID"
//	@Param		env_id		path		int										true	"环境ID"
//	@Param		app_id		path		int										true	"服务ID"
//	@Param		release_id	path		int										true	"版本ID，0 表示未命名版本"
//	@Success	200			{object}	rest.OKResponse{data=ExportURLResponse}	"desc"
//	@Router		/api/v1/config/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/config_item/export_url [get]
//	@ID			get_config_items_export_url
func (c *configExport) ConfigFileExportURL(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	direct, ok := repository.AsDirectAccessor(c.provider)
	if !ok {
		_ = render.Render(w, r, rest.BadRequest(repository.ErrDirectAccessUnsupported))
		return
	}

	fileName, downloads, errResp := c.collectConfigItems(kt, r)
	if errResp != nil {
		_ = render.Render(w, r, errResp)
		return
	}

	c.renderExportURL(w, r, kt, direct, fileName, func(out io.Writer) error {
		return c.writeConfigItemsZip(kt, downloads, out)
	})
}

// collectConfigItems 鉴权并收集要导出的服务配置，返回压缩包文件名
func (c *configExport) collectConfigItems(kt *kit.Kit, r *http.Request) (string, []*download, render.Renderer) {
	appIdStr := chi.URLParam(r, "app_id")
	appId, _ := strconv.Atoi(appIdStr)
	if appId == 0 {
		return "", nil, rest.BadRequest(errors.New("validation parameter fail"))
	}
	kt.AppID = uint32(appId)

	res := meta.AppAuthResources(kt.BizID, kt.ProjectID, kt.EnvID, kt.AppID, meta.View)
	if err := c.authorizer.Authorize(kt, res...); err != nil {
		return "", nil, rest.GRPCErr(err)
	}

	releaseIDStr := chi.URLParam(r, "release_id")
	releaseID, _ := strconv.Atoi(releaseIDStr)

	// 验证非模板配置和模板配置是否存在冲突
	ci, err := c.cfgClient.ListConfigItems(kt.RpcCtx(), &pbcs.ListConfigItemsReq{
		BizId:     kt.BizID,
		AppId:     kt.AppID,
		All:       true,
		ProjectId: kt.ProjectID,
		EnvId:     kt.EnvID,
	})
	if err != nil {
		return "", nil, rest.BadRequest(err)
	}
	if ci.ConflictNumber > 0 {
		return "", nil, rest.BadRequest(errors.New("create release failed there is a file conflict"))
	}

	// 获取服务信息
	app, err := c.cfgClient.GetApp(kt.RpcCtx(), &pbcs.GetAppReq{
		BizId:     kt.BizID,
		AppId:     kt.AppID,
		ProjectId: kt.ProjectID,
		EnvId:     kt.EnvID,
	})
	if err != nil {
		return "", nil, rest.BadRequest(err)
	}

	var downloads []*download
	var fileName string
	if releaseID > 0 {
		// 获取发布信息
		release, errR := c.cfgClient.GetRelease(kt.RpcCtx(), &pbcs.GetReleaseReq{
			BizId:     kt.BizID,
			AppId:     kt.AppID,
			ReleaseId: uint32(releaseID),
			ProjectId: kt.ProjectID,
			EnvId:     kt.EnvID,
		})
		if errR != nil {
			return "", nil, rest.BadRequest(errR)
		}
		fileName = fmt.Sprintf("%s_%s.zip", app.GetSpec().Name, release.Spec.Name)
		downloads, err = c.getPublishedConfigItems(kt, uint32(releaseID))
		if err != nil {
			return "", nil, rest.BadRequest(err)
		}
	} else {
		fileName = fmt.Sprintf("%s.zip", app.GetSpec().Name)
		downloads, err = c.getUnPublishedConfigItems(kt)
		if err != nil {
			return "", nil, rest.BadRequest(err)
		}
	}

	if len(downloads) == 0 {
		return "", nil, rest.BadRequest(errors.New("There are no files to download"))
	}
	return fileName, downloads, nil
}

// writeConfigItemsZip 把服务配置打包成 zip 写入 out
func (c *configExport) writeConfigItemsZip(kt *kit.Kit, downloads []*download, out io.Writer) error {
	// 创建 zip writer，将文件内容写入到 zip 文件中
	zipWriter := zip.NewWriter(out)
	for _, file := range downloads {
		if err := c.downloadFileToZip(kt, file, zipWriter); err != nil {
			return err
		}
	}
	return zipWriter.Close()
}

// renderExportURL 压缩包先写到本地临时文件，上传到中转仓库后返回临时下载链接
func (c *configExport) renderExportURL(w http.ResponseWriter, r *http.Request, kt *kit.Kit,
	direct repository.DirectAccessor, fileName string, writeZip func(out io.Writer) error) {
	start := time.Now()

	dirPath := filepath.Join(os.TempDir(), exportTemporaryDirectory)
	if err := createTemporaryDirectory(dirPath); err != nil {
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("create directory failed, err: %v", err)))
		return
	}
	tmpFile, err := os.CreateTemp(dirPath, "export-*.zip")
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("create temporary file failed, err: %v", err)))
		return
	}
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpFile.Name())
	}()

	if err = writeZip(tmpFile); err != nil {
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("failed to download files: %v", err)))
		return
	}
	size, err := tmpFile.Seek(0, io.SeekCurrent)
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	if _, err = tmpFile.Seek(0, io.SeekStart); err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}

	obj, _, err := repository.NewTransferObject(kt.BizID, time.Now())
	if err != nil {
		_ = render.Render(w, r, rest.BadRequest(err))
		return
	}
	if _, err = direct.Put(kt, obj, tmpFile, size); err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}
	downloadURL, err := direct.TempDownloadURL(kt, obj, exportURLExpire)
	if err != nil {
		renderRepoErr(w, r, kt, err)
		return
	}

	logs.Infof("export %s to transfer %s, size: %d, cost: %s, rid: %s", fileName, obj.Path, size,
		time.Since(start), kt.Rid)
	_ = render.Render(w, r, rest.OKRender(&ExportURLResponse{
		DownloadURL:   downloadURL,
		FileName:      fileName,
		ExpireSeconds: int(exportURLExpire.Seconds()),
	}))
}

// 下载文件且压缩成zip
func (c *configExport) downloadFileToZip(kt *kit.Kit, file *download, zipWriter *zip.Writer) error {
	entryName, err := safeZipEntryName(file.configItemSpec.Path, file.configItemSpec.Name)
	if err != nil {
		return err
	}

	body, contentLength, err := c.provider.Download(kt, file.commitSpec.Content.Signature)
	if err != nil {
		return err
	}

	defer body.Close()

	writer, err := zipWriter.Create(entryName)
	if err != nil {
		return fmt.Errorf("Error creating ZIP file entry:%s", err.Error())
	}

	n, err := io.Copy(writer, body)
	if err != nil {
		return err
	}

	if n != contentLength {
		return errors.New("download failed file missing")
	}
	return nil
}

// safeZipEntryName normalizes an entry under the ZIP root and rejects traversal.
// Configuration paths conventionally start with '/', which is stripped as part
// of placing the file below the archive root.
func safeZipEntryName(parts ...string) (string, error) {
	raw := strings.Join(parts, "/")
	raw = strings.ReplaceAll(raw, "\\", "/")
	clean := path.Clean(strings.TrimLeft(raw, "/"))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("unsafe ZIP entry path %q", raw)
	}
	return clean, nil
}

// contentDisposition returns an RFC 6266 disposition with an ASCII fallback
// and an RFC 5987 UTF-8 filename. CR/LF are removed before encoding.
func contentDisposition(fileName string) string {
	fileName = strings.NewReplacer("\r", "", "\n", "").Replace(fileName)
	fallback := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, fileName)
	if fallback == "" {
		fallback = "download.zip"
	}
	return `attachment; filename="` + fallback + `"; filename*=UTF-8''` + url.PathEscape(fileName)
}

// 获取已发布的配置项
func (c *configExport) getPublishedConfigItems(kt *kit.Kit, releaseID uint32) ([]*download, error) {
	downloads := []*download{}
	// 获取非配置模板
	rci, err := c.cfgClient.ListReleasedConfigItems(kt.RpcCtx(), &pbcs.ListReleasedConfigItemsReq{
		BizId:     kt.BizID,
		AppId:     kt.AppID,
		ReleaseId: releaseID,
		All:       true,
	})
	if err != nil {
		return downloads, err
	}

	// 获取已发布的模板套餐
	rtci, err := c.cfgClient.ListReleasedAppBoundTmplRevisions(kt.RpcCtx(), &pbcs.ListReleasedAppBoundTmplRevisionsReq{
		BizId:     kt.BizID,
		AppId:     kt.AppID,
		ReleaseId: releaseID,
	})
	if err != nil {
		return downloads, err
	}
	for _, file := range rci.Details {
		downloads = append(downloads, &download{
			commitSpec: &table.CommitSpec{
				ContentID: file.CommitSpec.GetContentId(),
				Content: &table.ContentSpec{
					Signature: file.CommitSpec.Content.Signature,
					ByteSize:  file.CommitSpec.Content.ByteSize,
				},
			},
			configItemSpec: &table.ConfigItemSpec{
				Name: file.GetSpec().Name,
				Path: file.GetSpec().Path,
			},
		})
	}
	for _, v := range rtci.Details {
		for _, file := range v.TemplateRevisions {
			downloads = append(downloads, &download{
				commitSpec: &table.CommitSpec{
					Content: &table.ContentSpec{
						Signature: file.Signature,
						ByteSize:  file.ByteSize,
					},
				},
				configItemSpec: &table.ConfigItemSpec{
					Name: file.Name,
					Path: file.Path,
				},
			})
		}
	}

	return downloads, nil
}

// 获取未发布的配置项
func (c *configExport) getUnPublishedConfigItems(kt *kit.Kit) ([]*download, error) {
	downloads := []*download{}
	ci, err := c.cfgClient.ListConfigItems(kt.RpcCtx(), &pbcs.ListConfigItemsReq{
		BizId:      kt.BizID,
		AppId:      kt.AppID,
		All:        true,
		WithStatus: true,
		Status:     []string{constant.FileStateAdd, constant.FileStateRevise, constant.FileStateUnchange},
		Start:      0,
	})
	if err != nil {
		return downloads, err
	}
	for _, file := range ci.GetDetails() {
		downloads = append(downloads, &download{
			commitSpec: &table.CommitSpec{
				ContentID: file.CommitSpec.GetContentId(),
				Content: &table.ContentSpec{
					Signature: file.CommitSpec.Content.Signature,
					ByteSize:  file.CommitSpec.Content.ByteSize,
				},
			},
			configItemSpec: &table.ConfigItemSpec{
				Name: file.GetSpec().Name,
				Path: file.GetSpec().Path,
			},
		})
	}

	// 获取未发布的模板套餐
	tci, err := c.cfgClient.ListAppBoundTmplRevisions(kt.RpcCtx(), &pbcs.ListAppBoundTmplRevisionsReq{
		BizId:      kt.BizID,
		AppId:      kt.AppID,
		WithStatus: true,
		Status:     []string{constant.FileStateAdd, constant.FileStateRevise, constant.FileStateUnchange},
	})
	if err != nil {
		return downloads, err
	}
	for _, v := range tci.Details {
		for _, file := range v.TemplateRevisions {
			downloads = append(downloads, &download{
				commitSpec: &table.CommitSpec{
					Content: &table.ContentSpec{
						Signature: file.Signature,
						ByteSize:  file.ByteSize,
					},
				},
				configItemSpec: &table.ConfigItemSpec{
					Name: file.Name,
					Path: file.Path,
				},
			})
		}
	}

	return downloads, nil
}

// TemplateExport 模板导出
func (c *configExport) TemplateExport(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	fileName, resp, errResp := c.collectTemplates(kt, r)
	if errResp != nil {
		_ = render.Render(w, r, errResp)
		return
	}

	w.Header().Set("Content-Disposition", contentDisposition(fileName))
	w.Header().Set("Content-Type", "application/zip")
	w.WriteHeader(http.StatusOK)

	if err := c.writeTemplatesZip(kt, resp, w); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = render.Render(w, r, rest.BadRequest(fmt.Errorf("failed to download files: %v", err)))
		return
	}
}

// TemplateExportURL 导出模板压缩包到中转仓库，返回临时下载链接
// TemplateExportURL godoc
//
//	@Summary	获取模板压缩包下载链接
//	@Tags		文件相关
//	@Accept		json
//	@Produce	json
//	@Param		biz_id				path		int										true	"业务ID"
//	@Param		project_id			path		int										true	"项目ID"
//	@Param		template_space_id	path		int										true	"模板空间ID"
//	@Param		template_id			path		int										true	"模板ID，0 表示导出整个模板空间"
//	@Success	200					{object}	rest.OKResponse{data=ExportURLResponse}	"desc"
//	@Router		/api/v1/config/biz/{biz_id}/projects/{project_id}/template_spaces/{template_space_id}/templates/{template_id}/export_url [get]
//	@ID			get_template_export_url
func (c *configExport) TemplateExportURL(w http.ResponseWriter, r *http.Request) {
	kt := kit.MustGetKit(r.Context())
	direct, ok := repository.AsDirectAccessor(c.provider)
	if !ok {
		_ = render.Render(w, r, rest.BadRequest(repository.ErrDirectAccessUnsupported))
		return
	}

	fileName, resp, errResp := c.collectTemplates(kt, r)
	if errResp != nil {
		_ = render.Render(w, r, errResp)
		return
	}

	c.renderExportURL(w, r, kt, direct, fileName, func(out io.Writer) error {
		return c.writeTemplatesZip(kt, resp, out)
	})
}

// collectTemplates 查询要导出的模板，返回压缩包文件名
func (c *configExport) collectTemplates(kt *kit.Kit, r *http.Request) (
	string, *pbcs.GetLatestTemplateVersionsInSpaceResp, render.Renderer) {
	templateSpaceId := chi.URLParam(r, "template_space_id")
	tsId, _ := strconv.Atoi(templateSpaceId)
	if tsId == 0 {
		return "", nil, rest.BadRequest(errors.New("validation parameter fail"))
	}
	templateId := chi.URLParam(r, "template_id")
	tId, _ := strconv.Atoi(templateId)

	resp, err := c.cfgClient.GetLatestTemplateVersionsInSpace(kt.RpcCtx(), &pbcs.GetLatestTemplateVersionsInSpaceReq{
		BizId:           kt.BizID,
		TemplateSpaceId: uint32(tsId),
		TemplateId:      uint32(tId),
		ProjectId:       kt.ResolvedProjectID(0),
	})
	if err != nil {
		return "", nil, rest.BadRequest(err)
	}

	fileName := fmt.Sprintf("%s.zip", resp.GetTemplateSpace().GetName())

	if len(resp.GetTemplateSet()) == 0 {
		return "", nil, rest.BadRequest(errors.New("There are no files to download"))
	}
	return fileName, resp, nil
}

// writeTemplatesZip 把模板打包成 zip 写入 out
func (c *configExport) writeTemplatesZip(kt *kit.Kit, resp *pbcs.GetLatestTemplateVersionsInSpaceResp,
	out io.Writer) error {
	var wg sync.WaitGroup
	// 限制最大并发数
	sem := make(chan struct{}, 10)
	ch := make(chan FileData, 10)
	for _, file := range resp.GetTemplateSet() {
		for _, v := range file.TemplateRevision {
			wg.Add(1)
			go c.fetchFile(kt, &wg, file.Name, v, ch, sem)
		}
	}

	// 关闭 channel
	go func() {
		wg.Wait()
		close(ch)
	}()

	// 创建 zip writer，将文件内容写入到 zip 文件中
	zipWriter := zip.NewWriter(out)

	eg, _ := errgroup.WithContext(kt.RpcCtx())
	eg.Go(func() error {
		for file := range ch {
			if file.Err != nil {
				return file.Err
			}
			if file.ContentLength == 0 {
				file.Content.Close()
				continue
			}
			zipEntryPath, err := safeZipEntryName(file.FolderName, file.Revision.Path, file.Revision.Name)
			if err != nil {
				file.Content.Close()
				return err
			}

			writer, err := zipWriter.Create(zipEntryPath)
			if err != nil {
				file.Content.Close()
				return fmt.Errorf("failed to create compressed file: %v", err)
			}
			n, err := io.Copy(writer, file.Content)
			if err != nil {
				file.Content.Close()
				return fmt.Errorf("failed to write file content: %v", err)
			}
			if n != file.ContentLength {
				file.Content.Close()
				return errors.New("incomplete file content")
			}
			file.Content.Close()
		}

		return nil
	})

	if err := eg.Wait(); err != nil {
		return err
	}
	return zipWriter.Close()
}

// FileData 结构体用于存储下载的文件数据
type FileData struct {
	FolderName    string
	Revision      *pbtr.TemplateRevisionSpec
	Content       io.ReadCloser
	ContentLength int64
	Err           error
}

func (c *configExport) fetchFile(kt *kit.Kit, wg *sync.WaitGroup, folderName string, file *pbtr.TemplateRevisionSpec,
	ch chan<- FileData, sem chan struct{}) {
	defer wg.Done()

	// 限制并发
	sem <- struct{}{}
	defer func() { <-sem }()

	body, contentLength, err := c.provider.Download(kt, file.GetContentSpec().Signature)
	if err != nil {
		ch <- FileData{
			FolderName: folderName,
			Revision:   file,
			Err:        err,
		}
		return
	}

	ch <- FileData{
		FolderName:    folderName,
		Revision:      file,
		Content:       body,
		ContentLength: contentLength,
		Err:           err,
	}
}
