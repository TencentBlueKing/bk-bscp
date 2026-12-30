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

package apigw

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/docs"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
)

func TestSplitSwaggerDocs(t *testing.T) {
	const data = `{
		"swagger":"2.0", "info":{"title":"test","version":"1"}, "basePath":"/api",
		"paths":{
			"/b":{"get":{},"post":{},"parameters":[{"name":"x","in":"query","type":"string"}]},
			"/a":{"get":{"responses":{"200":{"schema":{"$ref":"#/definitions/A"}}}}}
		},
		"definitions":{
			"A":{"allOf":[{"$ref":"#/definitions/B"}]},
			"B":{"properties":{"next":{"$ref":"#/definitions/A"},"id":{"example":9007199254740993}}},
			"Unused":{"type":"string"}
		}
	}`
	batches, err := splitSwaggerDocs([]byte(data), 2)
	require.NoError(t, err)
	require.Len(t, batches, 2)
	require.Equal(t, 1, batches[0].operations)
	require.Contains(t, batches[0].swagger, `"/a"`)
	require.Contains(t, batches[0].swagger, `"example":9007199254740993`)
	require.NotContains(t, batches[0].swagger, "Unused")
	require.Equal(t, 2, batches[1].operations)
	require.JSONEq(t, `{
		"swagger":"2.0", "info":{"title":"test","version":"1"}, "basePath":"/api",
		"paths":{"/b":{"get":{},"post":{},"parameters":[{"name":"x","in":"query","type":"string"}]}},
		"definitions":{}
	}`, batches[1].swagger)

	_, err = splitSwaggerDocs([]byte(`{"paths":{"/a":{"get":{"$ref":"#/definitions/Missing"}}}}`), 50)
	require.ErrorContains(t, err, "Missing")
}

func TestImportEmbeddedSwaggerDocs(t *testing.T) {
	f := &fakeGateway{}
	require.NoError(t, releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegister: true}, false))

	type swagger struct {
		Paths       map[string]map[string]any `json:"paths"`
		Definitions map[string]any            `json:"definitions"`
	}
	data, err := docs.Assets.ReadFile("swagger/bkapigw/swagger.json")
	require.NoError(t, err)
	var original swagger
	require.NoError(t, json.Unmarshal(data, &original))

	refs := regexp.MustCompile(`"#/definitions/([^"]+)"`)
	seen := make(map[string]map[string]any)
	batches := 0
	for _, r := range f.requests {
		if r.path != pathImportDocs {
			continue
		}
		batches++
		var req ImportResourceDocsBySwaggerReq
		require.NoError(t, json.Unmarshal(r.body, &req))
		require.Equal(t, "zh", req.Language)
		var batch swagger
		require.NoError(t, json.Unmarshal([]byte(req.Swagger), &batch))
		count := 0
		for path, item := range batch.Paths {
			require.NotContains(t, seen, path)
			seen[path] = item
			count += len(item)
		}
		require.Positive(t, count)
		require.LessOrEqual(t, count, 50)
		for _, match := range refs.FindAllStringSubmatch(req.Swagger, -1) {
			require.Contains(t, batch.Definitions, match[1])
		}
		for name, def := range batch.Definitions {
			require.Equal(t, original.Definitions[name], def)
		}
	}
	require.Greater(t, batches, 1)
	require.Equal(t, original.Paths, seen)
}

func TestImportSwaggerDocsRecoversFromTimeout(t *testing.T) {
	var calls atomic.Int32
	f := &fakeGateway{importDocs: func(w http.ResponseWriter) {
		if calls.Add(1) == 2 {
			w.WriteHeader(http.StatusGatewayTimeout)
			_, _ = w.Write([]byte("gateway timeout"))
			return
		}
		_, _ = w.Write([]byte(`{"code":0}`))
	}}
	require.NoError(t, releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegister: true}, false))
	require.GreaterOrEqual(t, len(f.requests), 6)
	require.Equal(t, pathImportDocs, f.requests[4].path)
	require.Equal(t, f.requests[4].body, f.requests[5].body)
	require.NotEqual(t, f.requests[3].body, f.requests[4].body)
	require.Equal(t, []string{pathSyncApi, pathSyncStage, pathSyncResources, pathImportDocs, pathLatestVersion,
		pathCreateVersion, pathRelease, pathSyncMcpServers, pathGrantPermissions}, requestPaths(f))
}

func TestImportSwaggerDocsStopsBeforeRelease(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		want     string
		attempts int
	}{
		{"validation", http.StatusOK, `{"code":40002,"message":"invalid swagger"}`, "invalid swagger", 1},
		{"http error", http.StatusBadRequest, `{"error":"invalid input"}`, "400", 1},
		{"backend timeout", http.StatusOK, `{"code":1650401,"message":"timeout"}`, "timeout", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeGateway{importDocs: func(w http.ResponseWriter) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}}
			err := releaseSwaggerWith(t, f, cc.ApiGateway{AutoRegister: true}, true)
			require.ErrorContains(t, err, tc.want)
			require.ErrorContains(t, err, "batch 1/")
			require.Len(t, f.requests, 3+tc.attempts)
			require.Equal(t, []string{pathSyncApi, pathSyncStage, pathSyncResources, pathImportDocs}, requestPaths(f))
		})
	}
}
