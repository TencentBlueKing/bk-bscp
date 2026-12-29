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

package grpcgw

import (
	"net/textproto"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/protobuf/encoding/protojson"
)

// IncomingHeaderMatcher 丢弃客户端传入的 Grpc-Metadata-* 头。
// 内部身份由登录后的 kitMetadataHandler 写入，不接受调用方通过该前缀注入。
func IncomingHeaderMatcher(key string) (string, bool) {
	canonical := textproto.CanonicalMIMEHeaderKey(key)
	if strings.HasPrefix(canonical, runtime.MetadataHeaderPrefix) {
		return "", false
	}
	return runtime.DefaultHeaderMatcher(key)
}

var (
	// MetadataOpt 自定义鉴权头部
	MetadataOpt = runtime.WithMetadata(kitMetadataHandler)

	// IncomingHeaderMatcherOpt 禁止把客户端 Grpc-Metadata-* 转成内部 metadata
	IncomingHeaderMatcherOpt = runtime.WithIncomingHeaderMatcher(IncomingHeaderMatcher)

	// BKJSONMarshalerOpt 自定义返回结构
	BKJSONMarshalerOpt = runtime.WithMarshalerOption(runtime.MIMEWildcard, &bkJSONResponse{
		JSONPb: runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{
				EmitUnpopulated: true,
				UseProtoNames:   true,
			},
			UnmarshalOptions: protojson.UnmarshalOptions{
				DiscardUnknown: true,
			},
		},
	})

	// BSCPResponseOpt  BSCP 规范返回, 可动态处理 webannotation
	BSCPResponseOpt = runtime.WithForwardResponseOption(bscpResponse)

	// JsonMarshalerOpt 序列化
	JsonMarshalerOpt = runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{
			EmitUnpopulated: true,
			UseProtoNames:   true,
		},
		UnmarshalOptions: protojson.UnmarshalOptions{
			DiscardUnknown: true,
		},
	})

	// BKErrorHandlerOpt 蓝鲸规范的错误返回
	BKErrorHandlerOpt = runtime.WithErrorHandler(bkErrorHandler)
)
