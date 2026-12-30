/*
 * Tencent is pleased to support the open source community by making Blueking Container Service available.
 * Copyright (C) 2026 THL A29 Limited, a Tencent company. All rights reserved.
 * Licensed under the MIT License (the "License"); you may not use this file except
 * in compliance with the License. You may obtain a copy of the License at
 * http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software distributed under
 * the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions and
 * limitations under the License.
 */

package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
)

func randomBytes(t *testing.T, n int) []byte {
	t.Helper()
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("generate random bytes failed: %v", err)
	}
	return buf
}

func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry failed: %v", err)
		}
		if _, err = w.Write(content); err != nil {
			t.Fatalf("write zip entry failed: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip failed: %v", err)
	}
	return buf.Bytes()
}

// buildDeflatedEmptyDirZip 构造仅含一个 Deflate 压缩空目录条目的 zip，
// 其压缩大小为 2 字节（空 Deflate 流），解压大小为 0。
func buildDeflatedEmptyDirZip(t *testing.T) []byte {
	t.Helper()
	name := []byte("dir/")
	data := []byte{0x03, 0x00}
	var buf bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&buf, binary.LittleEndian, v); err != nil {
			t.Fatalf("write zip fixture failed: %v", err)
		}
	}
	// 本地文件头
	write(uint32(0x04034b50))
	write(uint16(20)) // version needed
	write(uint16(0))  // flags
	write(uint16(zip.Deflate))
	write(uint16(0)) // mod time
	write(uint16(0)) // mod date
	write(uint32(0)) // crc32
	write(uint32(len(data)))
	write(uint32(0))
	write(uint16(len(name)))
	write(uint16(0))
	buf.Write(name)
	buf.Write(data)

	cdOffset := uint32(buf.Len())
	// 中央目录头
	write(uint32(0x02014b50))
	write(uint16(20)) // version made by
	write(uint16(20)) // version needed
	write(uint16(0))  // flags
	write(uint16(zip.Deflate))
	write(uint16(0))
	write(uint16(0))
	write(uint32(0)) // crc32
	write(uint32(len(data)))
	write(uint32(0))
	write(uint16(len(name)))
	write(uint16(0)) // extra len
	write(uint16(0)) // comment len
	write(uint16(0)) // disk number
	write(uint16(0)) // internal attrs
	write(uint32(0)) // external attrs
	write(uint32(0)) // local header offset
	buf.Write(name)
	cdSize := uint32(buf.Len()) - cdOffset

	// 结束记录
	write(uint32(0x06054b50))
	write(uint16(0))
	write(uint16(0))
	write(uint16(1))
	write(uint16(1))
	write(cdSize)
	write(cdOffset)
	write(uint16(0))
	return buf.Bytes()
}

func buildTgz(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	for name, content := range files {
		hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header failed: %v", err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("write tar content failed: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar failed: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip failed: %v", err)
	}
	return buf.Bytes()
}

func assertArchiveErr(t *testing.T, err error, code ArchiveErrCode) {
	t.Helper()
	if err == nil {
		t.Fatal("expected archive error, got nil")
	}
	var errF *errf.ErrorF
	if !errors.As(err, &errF) || errF.Code != int32(code) {
		t.Fatalf("expected archive error code %d, got: %v", code, err)
	}
}

func assertFileTooLarge(t *testing.T, err error) {
	t.Helper()
	assertArchiveErr(t, err, FileTooLarge)
}

func assertTotalTooLarge(t *testing.T, err error) {
	t.Helper()
	assertArchiveErr(t, err, TotalFileTooLarge)
}

func TestIdentifyFileTypeShortInput(t *testing.T) {
	for _, buf := range [][]byte{nil, {}, make([]byte, 100), make([]byte, 264)} {
		if got := IdentifyFileType(buf); got != Unknown {
			t.Fatalf("expected unknown for %d bytes input, got %s", len(buf), got)
		}
	}

	tarHeader := make([]byte, 512)
	copy(tarHeader[257:], ustarMagic)
	if got := IdentifyFileType(tarHeader); got != TAR {
		t.Fatalf("expected TAR, got %s", got)
	}
}

func TestUnpackZipLimits(t *testing.T) {
	bigFile := map[string][]byte{"a.txt": randomBytes(t, 1024*1024)}

	t.Run("total size limit", func(t *testing.T) {
		zipData := buildZip(t, map[string][]byte{
			"a.txt": randomBytes(t, 1024*1024),
			"b.txt": randomBytes(t, 1024*1024),
			"c.txt": randomBytes(t, 1024*1024),
		})
		err := Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 2*1024*1024, 2*1024*1024)
		assertTotalTooLarge(t, err)
	})

	t.Run("single file limit", func(t *testing.T) {
		zipData := buildZip(t, bigFile)
		err := Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 512*1024, 2*1024*1024)
		assertFileTooLarge(t, err)
	})

	t.Run("compression ratio limit", func(t *testing.T) {
		zipData := buildZip(t, map[string][]byte{"zero.txt": bytes.Repeat([]byte("a"), 2*1024*1024)})
		err := Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 3*1024*1024, 3*1024*1024)
		if err == nil || !strings.Contains(err.Error(), "compression ratio") {
			t.Fatalf("expected compression ratio error, got: %v", err)
		}
	})

	t.Run("entry count limit", func(t *testing.T) {
		zipData := buildZip(t, map[string][]byte{"a.txt": []byte("a"), "b.txt": []byte("b")})
		z := NewZipArchive(t.TempDir(), 1024, 1024)
		z.limits.maxEntries = 1
		err := z.UnZipPack(bytes.NewReader(zipData))
		if err == nil || !strings.Contains(err.Error(), "entry count") {
			t.Fatalf("expected entry count error, got: %v", err)
		}
	})

	t.Run("directory entry with data rejected", func(t *testing.T) {
		// zip.Writer 不允许直接写入目录条目内容，这里先生成普通条目再把名称改成 "dir/"
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("dirx")
		if err != nil {
			t.Fatalf("create zip entry failed: %v", err)
		}
		if _, err = w.Write(bytes.Repeat([]byte("A"), 1024)); err != nil {
			t.Fatalf("write zip entry failed: %v", err)
		}
		if err = zw.Close(); err != nil {
			t.Fatalf("close zip failed: %v", err)
		}
		zipData := bytes.ReplaceAll(buf.Bytes(), []byte("dirx"), []byte("dir/"))
		unpackErr := Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 1024*1024, 1024*1024)
		if unpackErr == nil || !strings.Contains(unpackErr.Error(), "directory entry contains data") {
			t.Fatalf("expected directory entry data error, got: %v", unpackErr)
		}
	})

	t.Run("empty directory entry allowed", func(t *testing.T) {
		zipData := buildZip(t, map[string][]byte{"dir/": {}, "dir/a.txt": []byte("a")})
		if err := Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 1024, 1024); err != nil {
			t.Fatalf("expected unpack success, got: %v", err)
		}
	})

	t.Run("deflated empty directory entry allowed", func(t *testing.T) {
		// 部分压缩工具会用 Deflate 写入空目录，压缩大小为 2 字节，解压后为空
		zipData := buildDeflatedEmptyDirZip(t)
		zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
		if err != nil {
			t.Fatalf("open zip failed: %v", err)
		}
		if len(zr.File) != 1 || !zr.File[0].FileInfo().IsDir() ||
			zr.File[0].CompressedSize64 != 2 || zr.File[0].UncompressedSize64 != 0 {
			t.Fatalf("unexpected zip fixture: %+v", zr.File)
		}
		if err = Unpack(bytes.NewReader(zipData), ZIP, t.TempDir(), 1024, 1024); err != nil {
			t.Fatalf("expected unpack success, got: %v", err)
		}
	})
}

func TestUnpackTgzLimits(t *testing.T) {
	t.Run("total size limit", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{
			"a.txt": randomBytes(t, 1024*1024),
			"b.txt": randomBytes(t, 1024*1024),
		})
		err := Unpack(bytes.NewReader(tgzData), GZIP, t.TempDir(), 1536*1024, 1536*1024)
		assertTotalTooLarge(t, err)
	})

	t.Run("tar structure overhead not counted as content", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{
			"a.txt": {}, "b.txt": {}, "c.txt": {}, "d.txt": {}, "e.txt": {}, "f.txt": {},
		})
		// 实际内容为 0 字节，tar 头部与结束块开销不应计入累计解压大小
		if err := Unpack(bytes.NewReader(tgzData), GZIP, t.TempDir(), 2048, 2048); err != nil {
			t.Fatalf("expected unpack success, got: %v", err)
		}

		// 6 个 100 字节文件共 600 字节，tar 结构开销使其远超 2048 字节
		tgzData = buildTgz(t, map[string][]byte{
			"a.txt": randomBytes(t, 100),
			"b.txt": randomBytes(t, 100),
			"c.txt": randomBytes(t, 100),
			"d.txt": randomBytes(t, 100),
			"e.txt": randomBytes(t, 100),
			"f.txt": randomBytes(t, 100),
		})
		if err := Unpack(bytes.NewReader(tgzData), GZIP, t.TempDir(), 2048, 2048); err != nil {
			t.Fatalf("expected unpack success when content size is within limit, got: %v", err)
		}
	})

	t.Run("directory entries not counted as content", func(t *testing.T) {
		var tarBuf bytes.Buffer
		tw := tar.NewWriter(&tarBuf)
		if err := tw.WriteHeader(&tar.Header{
			Name: "dir/", Typeflag: tar.TypeDir, Mode: 0o755,
		}); err != nil {
			t.Fatalf("write tar dir header failed: %v", err)
		}
		if err := tw.WriteHeader(&tar.Header{
			Name: "dir/a.txt", Typeflag: tar.TypeReg, Mode: 0o644, Size: 1,
		}); err != nil {
			t.Fatalf("write tar file header failed: %v", err)
		}
		if _, err := tw.Write([]byte("a")); err != nil {
			t.Fatalf("write tar file content failed: %v", err)
		}
		if err := tw.Close(); err != nil {
			t.Fatalf("close tar failed: %v", err)
		}
		if err := Unpack(bytes.NewReader(tarBuf.Bytes()), TAR, t.TempDir(), 1024, 1024); err != nil {
			t.Fatalf("expected unpack success, got: %v", err)
		}
	})

	t.Run("single file limit", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{"a.txt": randomBytes(t, 1024*1024)})
		err := Unpack(bytes.NewReader(tgzData), GZIP, t.TempDir(), 512*1024, 2*1024*1024)
		assertFileTooLarge(t, err)
	})

	t.Run("compression ratio limit", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{"zero.txt": bytes.Repeat([]byte("a"), 2*1024*1024)})
		err := Unpack(bytes.NewReader(tgzData), GZIP, t.TempDir(), 3*1024*1024, 3*1024*1024)
		if err == nil || !strings.Contains(err.Error(), "compression ratio") {
			t.Fatalf("expected compression ratio error, got: %v", err)
		}
	})

	t.Run("entry count limit", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{"a.txt": []byte("a"), "b.txt": []byte("b")})
		ta := NewTgzArchive(t.TempDir(), 1024, 4096)
		ta.limits.maxEntries = 1
		err := ta.UnTgzPack(bytes.NewReader(tgzData))
		if err == nil || !strings.Contains(err.Error(), "entry count") {
			t.Fatalf("expected entry count error, got: %v", err)
		}
	})
}

func TestUnpackBodyLimitPropagation(t *testing.T) {
	t.Run("zip", func(t *testing.T) {
		zipData := buildZip(t, map[string][]byte{"a.txt": randomBytes(t, 4096)})
		limited := http.MaxBytesReader(httptest.NewRecorder(),
			io.NopCloser(bytes.NewReader(zipData)), 512)
		err := Unpack(limited, ZIP, t.TempDir(), 1024*1024, 1024*1024)
		var maxBytesErr *http.MaxBytesError
		if !errors.As(err, &maxBytesErr) {
			t.Fatalf("expected MaxBytesError, got: %v", err)
		}
	})

	t.Run("gzip", func(t *testing.T) {
		tgzData := buildTgz(t, map[string][]byte{"a.txt": randomBytes(t, 4096)})
		limited := http.MaxBytesReader(httptest.NewRecorder(),
			io.NopCloser(bytes.NewReader(tgzData)), 512)
		err := Unpack(limited, GZIP, t.TempDir(), 1024*1024, 1024*1024)
		var maxBytesErr *http.MaxBytesError
		if !errors.As(err, &maxBytesErr) {
			t.Fatalf("expected MaxBytesError, got: %v", err)
		}
	})
}
