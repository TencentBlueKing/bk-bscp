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

// Package archive xxx
package archive

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
)

var (
	// GZIP files start with 1F 8B
	gzipMagic = []byte{0x1F, 0x8B}
	// ZIP files start with 50 4B 03 04 or 50 4B 05 06 or 50 4B 07 08
	zipLocalFileHeaderMagic       = []byte{0x50, 0x4B, 0x03, 0x04} // 主文件头
	zipEndOfCentralDirectoryMagic = []byte{0x50, 0x4B, 0x05, 0x06} // 结束目录记录头
	zipDataDescriptorMagic        = []byte{0x50, 0x4B, 0x07, 0x08} // 数据描述符
	// Check if the buffer contains a valid tar header
	ustarMagic  = []byte("ustar\x00")
	gnuTarMagic = []byte("ustar  \x00")
)

// ArchiveType 文件类型
// nolint:revive
type ArchiveType string

const (
	// GZIP gzip
	GZIP ArchiveType = "GZIP"
	// ZIP zip
	ZIP ArchiveType = "ZIP"
	// TAR tar
	TAR ArchiveType = "TAR"
	// Unknown unknown
	Unknown ArchiveType = "Unknown"
)

// ArchiveErrCode 错误码
// nolint:revive
type ArchiveErrCode int32

const (
	// FileTooLarge 单文件过大
	FileTooLarge ArchiveErrCode = 400413
	// TotalFileTooLarge 累计解压文件过大
	TotalFileTooLarge ArchiveErrCode = 400414
)

const (
	// DefaultMaxEntries 单次解压允许的最大条目数
	DefaultMaxEntries = 10000
	// DefaultMaxCompressionRatio 单次解压允许的最大压缩比（累计解压字节数 / 压缩字节数）
	DefaultMaxCompressionRatio = 100
	// ratioCheckMinSize 累计解压字节数低于该值时不做压缩比校验，避免小文件误报
	ratioCheckMinSize = 1 << 20
)

// unpackLimits 解压过程的资源限制，防止压缩炸弹耗尽磁盘
type unpackLimits struct {
	maxFileSize  int64
	maxTotalSize int64
	maxEntries   int
	maxRatio     int64

	entries   int
	totalSize int64
}

func newUnpackLimits(maxFileSize, maxTotalSize int64) unpackLimits {
	if maxTotalSize <= 0 || maxTotalSize < maxFileSize {
		maxTotalSize = maxFileSize
	}
	return unpackLimits{
		maxFileSize:  maxFileSize,
		maxTotalSize: maxTotalSize,
		maxEntries:   DefaultMaxEntries,
		maxRatio:     DefaultMaxCompressionRatio,
	}
}

// addEntry 记录解压条目并校验条目数上限
func (l *unpackLimits) addEntry(name string) error {
	l.entries++
	if l.entries > l.maxEntries {
		return fmt.Errorf("archive entry count exceeds the maximum limit of %d: %s", l.maxEntries, name)
	}
	return nil
}

// consume 记录实际解压字节数并校验累计解压大小上限
func (l *unpackLimits) consume(n int64, name string) error {
	l.totalSize += n
	if l.totalSize > l.maxTotalSize {
		return errf.New(int32(TotalFileTooLarge), name)
	}
	return nil
}

// checkRatio 校验累计解压字节数与压缩字节数的比例
func (l *unpackLimits) checkRatio(compressedSize int64) error {
	if l.totalSize <= ratioCheckMinSize {
		return nil
	}
	if compressedSize <= 0 || l.totalSize > compressedSize*l.maxRatio {
		return fmt.Errorf("archive compression ratio exceeds the maximum limit of %d", l.maxRatio)
	}
	return nil
}

// checkRatioTotal 根据声明的压缩/解压字节数校验压缩比
func (l *unpackLimits) checkRatioTotal(uncompressed, compressed uint64) error {
	if uncompressed <= uint64(ratioCheckMinSize) {
		return nil
	}
	if compressed == 0 || uncompressed > compressed*uint64(l.maxRatio) {
		return fmt.Errorf("archive compression ratio exceeds the maximum limit of %d", l.maxRatio)
	}
	return nil
}

// limitReader 在读取解压数据时校验累计大小与压缩比
type limitReader struct {
	r          io.Reader
	limits     *unpackLimits
	name       string
	compressed func() int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if n > 0 {
		if cErr := l.limits.consume(int64(n), l.name); cErr != nil {
			if err != nil && err != io.EOF {
				return 0, err
			}
			return 0, cErr
		}
		if l.compressed != nil {
			if rErr := l.limits.checkRatio(l.compressed()); rErr != nil {
				if err != nil && err != io.EOF {
					return 0, err
				}
				return 0, rErr
			}
		}
	}
	return n, err
}

// countingReader 统计从底层读取的压缩字节数
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// Unpack 解压zip、gzip、tar
func Unpack(reader io.Reader, archiveType ArchiveType, dirPath string, limitFileSize, limitTotalSize int64) error {

	switch archiveType {
	case ZIP:
		if err := NewZipArchive(dirPath, limitFileSize, limitTotalSize).UnZipPack(reader); err != nil {
			return err
		}
	case GZIP:
		if err := NewTgzArchive(dirPath, limitFileSize, limitTotalSize).UnTgzPack(reader); err != nil {
			return err
		}
	case TAR:
		if err := NewTgzArchive(dirPath, limitFileSize, limitTotalSize).UnTar(reader); err != nil {
			return err
		}
	default:
		return errors.New("file type detection failed")
	}

	return nil
}

// IdentifyFileType 检测文件类型：zip、zip、tar
func IdentifyFileType(buf []byte) ArchiveType {
	if isGzip(buf) {
		return GZIP
	} else if isZip(buf) {
		return ZIP
	} else if isTar(buf) {
		return TAR
	}
	return Unknown
}

func isGzip(buf []byte) bool {
	return len(buf) >= len(gzipMagic) && bytes.HasPrefix(buf, gzipMagic)
}

func isZip(buf []byte) bool {
	return len(buf) >= len(zipLocalFileHeaderMagic) && (bytes.HasPrefix(buf, zipLocalFileHeaderMagic) ||
		bytes.HasPrefix(buf, zipEndOfCentralDirectoryMagic) ||
		bytes.HasPrefix(buf, zipDataDescriptorMagic))
}

func isTar(buf []byte) bool {
	if len(buf) < 265 {
		return false
	}
	return bytes.Equal(buf[257:263], ustarMagic) || bytes.Equal(buf[257:265], gnuTarMagic)
}

// Sanitizes name to avoid overwriting sensitive system files when unarchiving
func sanitize(name string) string {
	// Gets rid of volume drive label in Windows
	if len(name) > 1 && name[1] == ':' && runtime.GOOS == "windows" {
		name = name[2:]
	}

	name = filepath.Clean(name)
	name = filepath.ToSlash(name)
	for strings.HasPrefix(name, "../") {
		name = name[3:]
	}

	return name
}
