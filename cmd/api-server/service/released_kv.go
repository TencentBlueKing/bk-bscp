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
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/xuri/excelize/v2"
	"gopkg.in/yaml.v3"

	"github.com/TencentBlueKing/bk-bscp/internal/criteria/constant"
	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
	"github.com/TencentBlueKing/bk-bscp/pkg/i18n"
	"github.com/TencentBlueKing/bk-bscp/pkg/iam/meta"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
	pbkv "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/kv"
	pbrkv "github.com/TencentBlueKing/bk-bscp/pkg/protocol/core/released-kv"
	"github.com/TencentBlueKing/bk-bscp/pkg/rest"
)

// Exporter The Exporter interface defines methods for exporting files.
type Exporter interface {
	Export() ([]byte, error)
}

// YAMLExporter implements the Exporter interface for exporting YAML files.
type YAMLExporter struct {
	OutData map[string]interface{}
}

// JSONExporter implements the Exporter interface for exporting JSON files.
type JSONExporter struct {
	OutData map[string]interface{}
}

// XLSXExporter implements the Exporter interface for exporting XLSX files.
type XLSXExporter struct {
	OutData []RkvOutData
}

// XMLExporter implements the Exporter interface for exporting XML files.
type XMLExporter struct {
	OutData []RkvOutData
}

// Export method implements the Exporter interface, exporting data as a byte slice in YAML format.
func (ye *YAMLExporter) Export() ([]byte, error) {
	buffer := &bytes.Buffer{}
	encoder := yaml.NewEncoder(buffer)
	// 设置缩进
	encoder.SetIndent(2)
	defer func() {
		_ = encoder.Close()
	}()
	err := encoder.Encode(ye.OutData)
	return buffer.Bytes(), err
}

// Export method implements the Exporter interface, exporting data as a byte slice in JSON format.
func (je *JSONExporter) Export() ([]byte, error) {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(je.OutData)
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// Export method implements the Exporter interface, exporting data as a byte slice in XLSX format.
func (xe *XLSXExporter) Export() ([]byte, error) {
	f := excelize.NewFile()
	_ = f.SetCellValue("Sheet1", "A1", "key")
	_ = f.SetCellValue("Sheet1", "B1", "kv_type")
	_ = f.SetCellValue("Sheet1", "C1", "value")

	for i, data := range xe.OutData {
		row := i + 2
		_ = f.SetCellValue("Sheet1", fmt.Sprintf("A%d", row), data.Key)
		_ = f.SetCellValue("Sheet1", fmt.Sprintf("B%d", row), data.KvType)
		_ = f.SetCellValue("Sheet1", fmt.Sprintf("C%d", row), data.Value)
	}

	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// Export method implements the Exporter interface, exporting data as a byte slice in XML format.
func (xe *XMLExporter) Export() ([]byte, error) {
	return xml.Marshal(xe.OutData)
}

// Export is a method of kvService that handles the export functionality.
// Export godoc
//
//	@Summary	导出服务的 kv（release_id 为 0 时导出未命名版本）
//	@Tags		kv相关
//	@Produce	json
//	@Param		biz_id		path		int		true	"业务ID"
//	@Param		project_id	path		int		true	"项目ID"
//	@Param		env_id		path		int		true	"环境ID"
//	@Param		app_id		path		int		true	"服务ID"
//	@Param		release_id	path		int		true	"版本ID，0 表示未命名版本"
//	@Param		format		query		string	true	"导出格式：json、yaml、xlsx、xml"
//	@Success	200			{string}	string	"导出的文件内容"
//	@Router		/api/v1/biz/{biz_id}/projects/{project_id}/envs/{env_id}/apps/{app_id}/releases/{release_id}/kvs/export [get]
//	@ID			export_kvs
func (m *kvService) Export(w http.ResponseWriter, r *http.Request) {

	kt := kit.MustGetKit(r.Context())

	appIdStr := chi.URLParam(r, "app_id")
	appId, _ := strconv.Atoi(appIdStr)
	if appId == 0 {
		_ = render.Render(w, r, rest.BadRequest(errors.New("validation parameter fail")))
		return
	}

	res := meta.AppAuthResources(kt.BizID, kt.ProjectID, kt.EnvID, uint32(appId), meta.View)
	if err := m.authorizer.Authorize(kt, res...); err != nil {
		_ = render.Render(w, r, rest.GRPCErr(err))
		return
	}

	format := r.URL.Query().Get("format")
	releaseIDStr := chi.URLParam(r, "release_id")
	releaseID, _ := strconv.Atoi(releaseIDStr)

	var outData map[string]interface{}
	// 如果releaseID等于0 获取未命名版本
	if releaseID == 0 {
		req := &pbcs.ListKvsReq{
			BizId:      kt.BizID,
			AppId:      uint32(appId),
			All:        true,
			WithStatus: true,
			Status: []string{constant.FileStateAdd, constant.FileStateRevise,
				constant.FileStateUnchange},
			ProjectId: kt.ProjectID,
			EnvId:     kt.EnvID,
		}
		kvs, err := m.cfgClient.ListKvs(kt.RpcCtx(), req)
		if err != nil {
			_ = render.Render(w, r, rest.BadRequest(err))
			return
		}
		outData = kvsToOutData(kt, kvs.Details)
	} else {
		req := &pbcs.ListReleasedKvsReq{
			BizId:     kt.BizID,
			AppId:     uint32(appId),
			ReleaseId: uint32(releaseID),
			All:       true,
			ProjectId: kt.ProjectID,
			EnvId:     kt.EnvID,
		}
		rkvs, err := m.cfgClient.ListReleasedKvs(kt.RpcCtx(), req)
		if err != nil {
			_ = render.Render(w, r, rest.BadRequest(err))
			return
		}
		outData = rkvsToOutData(kt, rkvs.Details)
	}

	var exporter Exporter

	switch format {
	case constant.YamlFormat:
		exporter = &YAMLExporter{OutData: outData}
		w.Header().Set("Content-Disposition", "attachment; filename=output.yaml")
		w.Header().Set("Content-Type", "application/x-yaml")
	case constant.JsonFormat:
		exporter = &JSONExporter{OutData: outData}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=output.json")
	default:
		_ = render.Render(w, r, rest.BadRequest(errors.New("invalid format")))
		return
	}
	content, err := exporter.Export()
	if err != nil {
		logs.Errorf("export kv fail, err: %v", err)
		_ = render.Render(w, r, rest.BadRequest(err))
	}
	_, err = w.Write(content)
	if err != nil {
		logs.Errorf("Error writing response:%s", err)
		_ = render.Render(w, r, rest.BadRequest(err))
	}

}

// RkvOutData struct defines the format of exported data
type RkvOutData struct {
	Key    string `json:"key" yaml:"key" xml:"key"`
	KvType string `json:"kv_type" yaml:"kv_type" xml:"kv_type"`
	Value  string `json:"value" yaml:"value" xml:"value"`
	Memo   string `json:"memo" yaml:"memo" xml:"memo"`
}

func rkvsToOutData(kt *kit.Kit, details []*pbrkv.ReleasedKv) map[string]interface{} {
	d := map[string]interface{}{}
	for _, rkv := range details {
		var value interface{}
		value = rkv.Spec.Value
		if rkv.Spec.KvType == string(table.KvNumber) {
			i, _ := strconv.Atoi(rkv.Spec.Value)
			value = i
		}
		if rkv.Spec.SecretHidden {
			value = i18n.T(kt, "sensitive information cannot be exported")
		}
		d[rkv.Spec.Key] = map[string]interface{}{
			"kv_type": rkv.Spec.KvType,
			"value":   value,
			"memo":    rkv.Spec.Memo,
		}

		if rkv.Spec.KvType == string(table.KvSecret) {
			existingData := d[rkv.Spec.Key].(map[string]interface{})
			existingData["secret_type"] = rkv.Spec.SecretType
			existingData["secret_hidden"] = rkv.Spec.SecretHidden
			d[rkv.Spec.Key] = existingData
		}
	}

	return d
}

func kvsToOutData(kt *kit.Kit, details []*pbkv.Kv) map[string]interface{} {
	d := map[string]interface{}{}
	for _, rkv := range details {
		var value interface{}
		value = rkv.Spec.Value
		if rkv.Spec.KvType == string(table.KvNumber) {
			i, _ := strconv.Atoi(rkv.Spec.Value)
			value = i
		}
		if rkv.Spec.SecretHidden {
			value = i18n.T(kt, "sensitive information cannot be exported")
		}
		d[rkv.Spec.Key] = map[string]interface{}{
			"kv_type": rkv.Spec.KvType,
			"value":   value,
			"memo":    rkv.Spec.Memo,
		}

		if rkv.Spec.KvType == string(table.KvSecret) {
			existingData := d[rkv.Spec.Key].(map[string]interface{})
			existingData["secret_type"] = rkv.Spec.SecretType
			existingData["secret_hidden"] = rkv.Spec.SecretHidden
			d[rkv.Spec.Key] = existingData
		}

	}

	return d
}
