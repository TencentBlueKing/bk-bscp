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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-bscp/pkg/dal/table"
)

func TestRetryTaskActionMatched(t *testing.T) {
	cases := map[string]struct {
		declared string
		actual   table.TaskAction
		want     bool
	}{
		"配置下发声明与记录一致":    {declared: "config_publish", actual: table.TaskActionConfigPublish, want: true},
		"配置生成声明与记录一致":    {declared: "config_generate", actual: table.TaskActionConfigGenerate, want: true},
		"进程操作声明覆盖启动动作":   {declared: "process_operations", actual: table.TaskActionStart, want: true},
		"进程操作声明覆盖删除动作":   {declared: "process_operations", actual: table.TaskActionDelete, want: true},
		"配置下发声明与生成记录不一致": {declared: "config_publish", actual: table.TaskActionConfigGenerate, want: false},
		"进程声明与配置下发记录不一致": {declared: "process_operations", actual: table.TaskActionConfigPublish, want: false},
		"配置检查": {declared: "config_check", actual: table.TaskActionConfigCheck, want: true},
		"配置检查不能声明为进程操作": {declared: "process_operations", actual: table.TaskActionConfigCheck, want: false},
		"未知声明动作":        {declared: "unknown", actual: table.TaskActionStart, want: false},
		"空声明动作":         {declared: "", actual: table.TaskActionStart, want: false},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, c.want, retryTaskActionMatched(c.declared, c.actual))
		})
	}
}
