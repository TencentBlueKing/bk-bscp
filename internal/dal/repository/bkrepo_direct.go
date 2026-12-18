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

package repository

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/pkg/errors"

	"github.com/TencentBlueKing/bk-bscp/internal/thirdparty/repo"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

const (
	tempURLTypeUpload   = "UPLOAD"
	tempURLTypeDownload = "DOWNLOAD"
)

// ensureObjectRepo 确保对象所在的仓库存在
func (c *bkrepoClient) ensureObjectRepo(kt *kit.Kit, obj DirectObject) error {
	if obj.Repo == TransferRepoName {
		return c.ensureRepoByName(kt, obj.Repo, "bscp transfer repository")
	}
	return c.ensureRepo(kt)
}

func (c *bkrepoClient) objectURL(kt *kit.Kit, obj DirectObject) (string, error) {
	if obj.Repo == "" || obj.Path == "" {
		return "", errors.New("object repo and path are required")
	}
	project, err := c.buildProject(kt)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/generic/%s/%s%s", c.host, project, obj.Repo, obj.Path), nil
}

func (c *bkrepoClient) newObjectRequest(kt *kit.Kit, method string, obj DirectObject, body io.Reader) (
	*http.Request, error) {
	rawURL, err := c.objectURL(kt, obj)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(kt.Ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set(constant.RidKey, kt.Rid)
	if cc.G().FeatureFlags.EnableMultiTenantMode {
		req.Header.Set(constant.BkTenantID, kt.TenantID)
	}
	return req, nil
}

func (c *bkrepoClient) tempURL(kt *kit.Kit, obj DirectObject, urlType string, expire time.Duration) (string, error) {
	project, err := c.buildProject(kt)
	if err != nil {
		return "", err
	}
	url, err := c.cli.GenerateTempDownloadURL(kit.WithKit(kt.Ctx, kt), &repo.GenerateTempDownloadURLReq{
		ProjectID:     project,
		RepoName:      obj.Repo,
		FullPathSet:   []string{obj.Path},
		ExpireSeconds: uint32(expire.Seconds()),
		Permits:       1,
		Type:          urlType,
	})
	if err != nil {
		return "", errors.Wrapf(err, "generate temp %s url failed", urlType)
	}
	return url, nil
}

// TempUploadURL bkrepo 临时上传链接
func (c *bkrepoClient) TempUploadURL(kt *kit.Kit, obj DirectObject, expire time.Duration) (string, error) {
	if err := c.ensureObjectRepo(kt, obj); err != nil {
		return "", errors.Wrap(err, "ensure repo failed")
	}
	return c.tempURL(kt, obj, tempURLTypeUpload, expire)
}

// TempDownloadURL bkrepo 临时下载链接
func (c *bkrepoClient) TempDownloadURL(kt *kit.Kit, obj DirectObject, expire time.Duration) (string, error) {
	return c.tempURL(kt, obj, tempURLTypeDownload, expire)
}

// Stat bkrepo 对象元数据，不校验 sha256
func (c *bkrepoClient) Stat(kt *kit.Kit, obj DirectObject) (*ObjectMetadata, error) {
	req, err := c.newObjectRequest(kt, http.MethodHead, obj, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errf.ErrFileContentNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("stat status %d != 200", resp.StatusCode)
	}

	return &ObjectMetadata{
		ByteSize: resp.ContentLength,
		Sha256:   resp.Header.Get("X-Checksum-Sha256"),
		Md5:      resp.Header.Get("X-Checksum-Md5"),
	}, nil
}

// Open 读取 bkrepo 对象内容
func (c *bkrepoClient) Open(kt *kit.Kit, obj DirectObject) (io.ReadCloser, int64, error) {
	req, err := c.newObjectRequest(kt, http.MethodGet, obj, nil)
	if err != nil {
		return nil, 0, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, 0, errf.ErrFileContentNotFound
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, 0, errors.Errorf("open status %d != 200", resp.StatusCode)
	}

	return resp.Body, resp.ContentLength, nil
}

// Put 写入 bkrepo 新对象，不覆盖已存在的对象
func (c *bkrepoClient) Put(kt *kit.Kit, obj DirectObject, body io.Reader, size int64) (*ObjectMetadata, error) {
	if err := c.ensureObjectRepo(kt, obj); err != nil {
		return nil, errors.Wrap(err, "ensure repo failed")
	}

	req, err := c.newObjectRequest(kt, http.MethodPut, obj, body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("put status %d != 200", resp.StatusCode)
	}

	uploadResp := new(repo.UploadResp)
	if err := json.NewDecoder(resp.Body).Decode(uploadResp); err != nil {
		return nil, errors.Wrap(err, "put response")
	}
	if uploadResp.Code != 0 {
		return nil, errors.Errorf("put code %d != 0", uploadResp.Code)
	}

	metadata := &ObjectMetadata{ByteSize: size}
	if uploadResp.Data != nil {
		metadata.Sha256 = uploadResp.Data.Sha256
	}
	return metadata, nil
}

// Delete 删除 bkrepo 对象或目录
func (c *bkrepoClient) Delete(kt *kit.Kit, obj DirectObject) error {
	req, err := c.newObjectRequest(kt, http.MethodDelete, obj, nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}

	deleteResp := new(repo.BkRepoBaseResp)
	if err := json.NewDecoder(resp.Body).Decode(deleteResp); err != nil {
		if resp.StatusCode == http.StatusOK {
			return nil
		}
		return errors.Wrapf(err, "delete status %d", resp.StatusCode)
	}
	if deleteResp.Code == repo.ErrCodeNodeNotExist {
		return nil
	}
	if resp.StatusCode != http.StatusOK || deleteResp.Code != 0 {
		return errors.Errorf("delete status %d, code %d, message: %s", resp.StatusCode, deleteResp.Code,
			deleteResp.Message)
	}
	return nil
}
