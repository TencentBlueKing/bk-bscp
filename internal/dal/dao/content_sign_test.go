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

package dao

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/TencentBlueKing/bk-bscp/internal/dal/gen"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
)

type capturedSignQuery struct {
	sql  string
	vars []any
}

func newSignQueryCapture(t *testing.T) (*gen.Query, *[]capturedSignQuery) {
	t.Helper()

	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "user:pass@tcp(127.0.0.1:1)/bscp?parseTime=true",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	require.NoError(t, err)

	captures := make([]capturedSignQuery, 0, 4)
	err = db.Callback().Query().After("gorm:query").Register("test:sign_query_capture", func(d *gorm.DB) {
		captures = append(captures, capturedSignQuery{
			sql:  d.Statement.SQL.String(),
			vars: append([]any(nil), d.Statement.Vars...),
		})
	})
	require.NoError(t, err)

	return gen.Use(db), &captures
}

func TestContentCheckSignExistsQueryScopedToApp(t *testing.T) {
	q, captures := newSignQueryCapture(t)
	sign := strings.Repeat("a", 64)

	exists, err := (&contentDao{genQ: q}).CheckSignExists(kit.New(), 2, 3, sign)
	require.NoError(t, err)
	require.False(t, exists)

	require.Len(t, *captures, 1)
	got := (*captures)[0]
	require.Contains(t, got.sql, "`contents`")
	require.Contains(t, got.sql, "`biz_id`")
	require.Contains(t, got.sql, "`app_id`")
	require.Contains(t, got.sql, "`signature`")
	require.Equal(t, []any{uint32(2), uint32(3), sign}, got.vars)
}

func TestReleasedSignQueriesMatchRenderedAndOriginSignature(t *testing.T) {
	rendered := strings.Repeat("b", 64)
	origin := strings.Repeat("c", 64)

	for _, tc := range []struct {
		name    string
		dao     func(*gen.Query) signChecker
		table   string
		asserts []string
	}{
		{
			name: "released_config_items",
			dao: func(q *gen.Query) signChecker {
				return &releasedCIDao{genQ: q}
			},
			table: "`released_config_items`",
		},
		{
			name: "released_app_templates",
			dao: func(q *gen.Query) signChecker {
				return &releasedAppTemplateDao{genQ: q}
			},
			table: "`released_app_templates`",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, captures := newSignQueryCapture(t)
			d := tc.dao(q)

			for _, sign := range []string{rendered, origin} {
				exists, err := d.CheckSignExists(kit.New(), 2, 3, sign)
				require.NoError(t, err)
				require.False(t, exists)
			}

			require.Len(t, *captures, 2)
			for i, sign := range []string{rendered, origin} {
				got := (*captures)[i]
				require.Contains(t, got.sql, tc.table)
				require.Contains(t, got.sql, "`biz_id`")
				require.Contains(t, got.sql, "`app_id`")
				require.Contains(t, got.sql, "`signature`")
				require.Contains(t, got.sql, "`origin_signature`")
				require.Contains(t, strings.ToUpper(got.sql), "LIMIT ?")
				require.Equal(t, []any{uint32(2), uint32(3), sign, sign, 1}, got.vars)
			}
		})
	}
}

type signChecker interface {
	CheckSignExists(kit *kit.Kit, bizID, appID uint32, sign string) (bool, error)
}

func TestTemplateRevisionCheckSignExistsQueryScopedToSpace(t *testing.T) {
	q, captures := newSignQueryCapture(t)
	sign := strings.Repeat("d", 64)

	exists, err := (&templateRevisionDao{genQ: q}).CheckSignExists(kit.New(), 2, 7, sign)
	require.NoError(t, err)
	require.False(t, exists)

	require.Len(t, *captures, 1)
	got := (*captures)[0]
	require.Contains(t, got.sql, "`template_revisions`")
	require.Contains(t, got.sql, "`biz_id`")
	require.Contains(t, got.sql, "`template_space_id`")
	require.Contains(t, got.sql, "`signature`")
	require.NotContains(t, got.sql, "`origin_signature`")
	require.Contains(t, strings.ToUpper(got.sql), "LIMIT ?")
	require.Equal(t, []any{uint32(2), uint32(7), sign, 1}, got.vars)
}

func TestReleasedAppTemplateOriginSignQueryScopedToTemplateSpace(t *testing.T) {
	q, captures := newSignQueryCapture(t)
	sign := strings.Repeat("e", 64)

	exists, err := (&releasedAppTemplateDao{genQ: q}).
		CheckOriginSignExistsByTemplateSpace(kit.New(), 2, 7, sign)
	require.NoError(t, err)
	require.False(t, exists)

	require.Len(t, *captures, 1)
	got := (*captures)[0]
	require.Contains(t, got.sql, "`released_app_templates`")
	require.Contains(t, got.sql, "`biz_id`")
	require.Contains(t, got.sql, "`template_space_id`")
	require.Contains(t, got.sql, "`origin_signature`")
	require.NotContains(t, got.sql, "`signature`")
	require.Contains(t, strings.ToUpper(got.sql), "LIMIT ?")
	require.Equal(t, []any{uint32(2), uint32(7), sign, 1}, got.vars)
}

func TestTemplateSpaceCheckBizExistsQueryScopedToBiz(t *testing.T) {
	q, captures := newSignQueryCapture(t)

	exists, err := (&templateSpaceDao{genQ: q}).CheckBizExists(kit.New(), 2, 7)
	require.NoError(t, err)
	require.False(t, exists)

	require.Len(t, *captures, 1)
	got := (*captures)[0]
	require.Contains(t, got.sql, "`template_spaces`")
	require.Contains(t, got.sql, "`biz_id`")
	require.Contains(t, got.sql, "`id`")
	require.Contains(t, strings.ToUpper(got.sql), "LIMIT ?")
	require.Equal(t, []any{uint32(2), uint32(7), 1}, got.vars)
}
