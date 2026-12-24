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

package cc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBKNoticeHostAppendsAPIGWWhenMissing(t *testing.T) {
	notice := BKNotice{Host: "https://bkapi.example.com/api/bk-notice/prod"}
	notice.trySetDefault()

	require.Equal(t, "https://bkapi.example.com/api/bk-notice/prod/apigw", notice.Host)
}

func TestBKNoticeHostKeepsExistingAPIGW(t *testing.T) {
	notice := BKNotice{Host: "https://bk-notice.apigw.o.woa.com/prod/apigw"}
	notice.trySetDefault()

	require.Equal(t, "https://bk-notice.apigw.o.woa.com/prod/apigw", notice.Host)
}

func TestBKNoticeHostAppendsAPIGWWhenDomainContainsAPIGW(t *testing.T) {
	notice := BKNotice{Host: "https://bk-notice.apigw.o.woa.com/prod"}
	notice.trySetDefault()

	require.Equal(t, "https://bk-notice.apigw.o.woa.com/prod/apigw", notice.Host)
}

func TestBKNoticeHostTrimsTrailingSlashBeforeAPIGW(t *testing.T) {
	notice := BKNotice{Host: "https://bkapi.example.com/api/bk-notice/prod/"}
	notice.trySetDefault()

	require.Equal(t, "https://bkapi.example.com/api/bk-notice/prod/apigw", notice.Host)
}

func TestBKNoticeHostTrimsTrailingSlashAfterAPIGW(t *testing.T) {
	notice := BKNotice{Host: "https://bkapi.example.com/api/bk-notice/prod/apigw/"}
	notice.trySetDefault()

	require.Equal(t, "https://bkapi.example.com/api/bk-notice/prod/apigw", notice.Host)
}

func TestBKNoticeHostEmptyUnchanged(t *testing.T) {
	notice := BKNotice{}
	notice.trySetDefault()

	require.Empty(t, notice.Host)
}

func TestApiServerSettingTrySetDefaultNormalizesBKNoticeHost(t *testing.T) {
	setting := ApiServerSetting{
		BKNotice: BKNotice{
			Enable: true,
			Host:   "https://bkapi.example.com/api/bk-notice/prod",
		},
	}
	setting.trySetDefault()

	require.Equal(t, "https://bkapi.example.com/api/bk-notice/prod/apigw", setting.BKNotice.Host)
}
