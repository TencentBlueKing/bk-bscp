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

package bknotice

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPIURLUsesCanonicalAPIGWPath(t *testing.T) {
	require.Equal(t,
		"https://bkapi.example.com/api/bk-notice/prod/apigw/v1/register/",
		apiURL("https://bkapi.example.com/api/bk-notice/prod", "/v1/register/"),
	)
	require.Equal(t,
		"https://bk-notice.apigw.o.woa.com/prod/apigw/v1/announcement/get_current_announcements/",
		apiURL("https://bk-notice.apigw.o.woa.com/prod", "/v1/announcement/get_current_announcements/"),
	)
}

func TestAPIURLTrimsHostTrailingSlash(t *testing.T) {
	require.Equal(t,
		"https://bkapi.example.com/api/bk-notice/prod/apigw/v1/register/",
		apiURL("https://bkapi.example.com/api/bk-notice/prod/", "/v1/register/"),
	)
}
