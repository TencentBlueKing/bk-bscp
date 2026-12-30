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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"slices"
	"strings"
	"time"
)

const (
	swaggerDocBatchSize = 50
	// 蓝鲸网关 REQUEST_BACKEND_TIMEOUT，部分部署通过业务码返回上游超时。
	gatewayBackendTimeout = 1650401
)

var errTemporaryDocImport = errors.New("temporary gateway failure")

type swaggerDocBatch struct {
	swagger    string
	operations int
}

// 网关逐个生成 Markdown。仅将文档请求分批，所有批次成功后再创建和发布资源版本。
func importSwaggerDocs(gw ApiGw, name, language string, data []byte) error {
	batches, err := splitSwaggerDocs(data, swaggerDocBatchSize)
	if err != nil {
		return err
	}
	for i, batch := range batches {
		req := &ImportResourceDocsBySwaggerReq{Language: language, Swagger: batch.swagger}
		start := time.Now()
		fmt.Printf("import swagger docs, batch %d/%d, operations=%d, bytes=%d\n",
			i+1, len(batches), batch.operations, len(batch.swagger))
		if err := importDocBatch(gw, name, req); err != nil {
			return fmt.Errorf("batch %d/%d failed after %s: %w", i+1, len(batches), time.Since(start), err)
		}
		fmt.Printf("imported swagger docs, batch %d/%d, elapsed=%s\n", i+1, len(batches), time.Since(start))
	}
	return nil
}

func importDocBatch(gw ApiGw, name string, req *ImportResourceDocsBySwaggerReq) error {
	const maxAttempts = 3
	for attempt := 1; ; attempt++ {
		resp, err := gw.ImportResourceDocsBySwagger(name, req)
		if err == nil {
			switch resp.Code {
			case 0:
				return nil
			case gatewayBackendTimeout:
				err = fmt.Errorf("%w: %d %s", errTemporaryDocImport, resp.Code, resp.Message)
			default:
				return fmt.Errorf("gateway code %d: %s", resp.Code, resp.Message)
			}
		}
		var netErr net.Error
		retryable := errors.Is(err, errTemporaryDocImport) || (errors.As(err, &netErr) && netErr.Timeout())
		if !retryable || attempt == maxAttempts {
			return err
		}
		fmt.Printf("retry swagger doc batch after attempt %d/%d: %v\n", attempt, maxAttempts, err)
		time.Sleep(time.Duration(attempt) * time.Second)
	}
}

// splitSwaggerDocs 按路径稳定分组，同一路径的请求方法和公共参数一起导入。
func splitSwaggerDocs(data []byte, limit int) ([]swaggerDocBatch, error) {
	var doc map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode swagger: %w", err)
	}
	paths, _ := doc["paths"].(map[string]any)
	if len(paths) == 0 {
		return nil, errors.New("swagger has no paths")
	}
	definitions, _ := doc["definitions"].(map[string]any)
	delete(doc, "definitions")
	var batches []swaggerDocBatch
	keys := slices.Sorted(maps.Keys(paths))
	for len(keys) > 0 {
		part := make(map[string]any)
		count := 0
		for len(keys) > 0 {
			path := keys[0]
			item, _ := paths[path].(map[string]any)
			n := operationCount(item)
			if n == 0 || n > limit {
				return nil, fmt.Errorf("invalid operation count %d for path %s (limit %d)", n, path, limit)
			}
			if count+n > limit {
				break
			}
			part[path] = item
			count += n
			keys = keys[1:]
		}

		batch := maps.Clone(doc)
		batch["paths"] = part
		used := make(map[string]any)
		if err := collectDefinitions(batch, definitions, used); err != nil {
			return nil, err
		}
		batch["definitions"] = used
		payload, err := json.Marshal(batch)
		if err != nil {
			return nil, err
		}
		batches = append(batches, swaggerDocBatch{swagger: string(payload), operations: count})
	}
	return batches, nil
}

// Swagger 2.0 路径下的 parameters 和扩展字段不计入操作数。
func operationCount(item map[string]any) int {
	count := 0
	for method := range item {
		switch method {
		case "get", "put", "post", "delete", "options", "head", "patch":
			count++
		}
	}
	return count
}

// collectDefinitions 只携带当前批次依赖的模型，先记录再递归以处理循环引用。
func collectDefinitions(value any, definitions, used map[string]any) error {
	switch v := value.(type) {
	case map[string]any:
		ref, _ := v["$ref"].(string)
		if name, ok := strings.CutPrefix(ref, "#/definitions/"); ok {
			if _, seen := used[name]; !seen {
				def, found := definitions[name]
				if !found {
					return fmt.Errorf("missing swagger definition %q", name)
				}
				used[name] = def
				if err := collectDefinitions(def, definitions, used); err != nil {
					return err
				}
			}
		}
		for _, child := range v {
			if err := collectDefinitions(child, definitions, used); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range v {
			if err := collectDefinitions(child, definitions, used); err != nil {
				return err
			}
		}
	}
	return nil
}
