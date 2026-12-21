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
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/TencentBlueKing/bk-bscp/internal/thirdparty/repo"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

const (
	// TransferRepoName 中转文件仓库，存放浏览器直传的导入压缩包和服务端生成的导出压缩包
	TransferRepoName = "bscp-transfer"
	// transferDateLayout 中转文件按日期分目录，清理任务按目录整体删除
	transferDateLayout = "20060102"
)

// transferIDPattern transfer_id 格式为 {yyyymmdd}-{uuid}，日期用于定位上传当天的目录
var transferIDPattern = regexp.MustCompile(
	`^(\d{8})-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)

// ErrDirectAccessUnsupported 当前存储不支持浏览器直连
var ErrDirectAccessUnsupported = errors.New("current storage does not support direct access")

// DirectObject 可直连的存储对象
type DirectObject struct {
	// Repo 仓库名
	Repo string
	// Path 仓库内的完整路径，以 / 开头
	Path string
}

// DirectAccessor 浏览器直连存储所需的能力，目前只有 bkrepo 支持
type DirectAccessor interface {
	// TempUploadURL 签发只能用 1 次的临时上传链接，已存在的对象不会被覆盖
	TempUploadURL(kt *kit.Kit, obj DirectObject, expire time.Duration) (string, error)
	// TempDownloadURL 签发只能用 1 次的临时下载链接
	TempDownloadURL(kt *kit.Kit, obj DirectObject, expire time.Duration) (string, error)
	// Stat 读取对象的实际大小和 sha256，对象不存在时返回 errf.ErrFileContentNotFound
	Stat(kt *kit.Kit, obj DirectObject) (*ObjectMetadata, error)
	// Open 读取对象内容
	Open(kt *kit.Kit, obj DirectObject) (io.ReadCloser, int64, error)
	// Put 写入新对象
	Put(kt *kit.Kit, obj DirectObject, body io.Reader, size int64) (*ObjectMetadata, error)
	// Delete 删除对象或目录，不存在时不报错
	Delete(kt *kit.Kit, obj DirectObject) error
}

// AsDirectAccessor 返回 provider 的直连能力，主备模式下取决于主存储
func AsDirectAccessor(p any) (DirectAccessor, bool) {
	switch v := p.(type) {
	case *repoProvider:
		return AsDirectAccessor(v.BaseProvider)
	case *haClient:
		if _, ok := AsDirectAccessor(v.master); !ok {
			return nil, false
		}
		return v, true
	case DirectAccessor:
		return v, true
	}
	return nil, false
}

// ContentObject 配置内容对象，与现有上传接口的路径一致
func ContentObject(bizID uint32, sign string) (DirectObject, error) {
	if len(sign) != 64 {
		return DirectObject{}, errors.New("file sha256 is not standard format")
	}
	repoName, err := repo.GenRepoName(bizID)
	if err != nil {
		return DirectObject{}, err
	}
	fullPath, err := repo.GenNodeFullPath(sign)
	if err != nil {
		return DirectObject{}, err
	}
	return DirectObject{Repo: repoName, Path: fullPath}, nil
}

// NewTransferObject 生成新的中转文件对象，返回对象和 transfer_id
func NewTransferObject(bizID uint32, now time.Time) (DirectObject, string, error) {
	transferID := fmt.Sprintf("%s-%s", now.Format(transferDateLayout), uuid.NewString())
	obj, err := TransferObject(bizID, transferID)
	return obj, transferID, err
}

// TransferObject 按 transfer_id 定位中转文件，路径中的业务 ID 由调用方传入，不能跨业务访问
func TransferObject(bizID uint32, transferID string) (DirectObject, error) {
	if bizID == 0 {
		return DirectObject{}, errors.New("biz_id should > 0")
	}
	match := transferIDPattern.FindStringSubmatch(transferID)
	if match == nil {
		return DirectObject{}, fmt.Errorf("invalid transfer_id: %s", transferID)
	}
	if _, err := time.Parse(transferDateLayout, match[1]); err != nil {
		return DirectObject{}, fmt.Errorf("invalid transfer_id: %s", transferID)
	}
	return DirectObject{Repo: TransferRepoName, Path: fmt.Sprintf("/%s/%d/%s", match[1], bizID, match[2])}, nil
}

// TransferDateDir 中转仓库中某一天的目录
func TransferDateDir(date time.Time) DirectObject {
	return DirectObject{Repo: TransferRepoName, Path: "/" + date.Format(transferDateLayout)}
}
