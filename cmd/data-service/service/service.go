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

// Package service NOTES
package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/TencentBlueKing/bk-bscp/internal/components/bkcmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/components/gse"
	"github.com/TencentBlueKing/bk-bscp/internal/components/itsm"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/vault"
	processorcmdb "github.com/TencentBlueKing/bk-bscp/internal/processor/cmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/serviced"
	"github.com/TencentBlueKing/bk-bscp/internal/task"
	"github.com/TencentBlueKing/bk-bscp/internal/thirdparty/esb/client"
	"github.com/TencentBlueKing/bk-bscp/internal/tmplprocess"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/errf"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/cache-service"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
)

// Service do all the data service's work
type Service struct {
	dao     dao.Set
	cs      pbcs.CacheClient
	vault   vault.Set
	gateway *gateway
	// esb esb api client.
	esb                 client.Client
	repo                repository.Provider
	tmplProc            tmplprocess.TmplProcessor
	itsm                itsm.Service
	cmdb                bkcmdb.Service
	cmdbRenderCache     processorcmdb.RenderCache
	taskManager         *task.TaskManager
	gseSvc              *gse.Service
	configKVCache       *ConfigKVCache
	configKVCacheCancel context.CancelFunc
	// pcvBizReader 读取 pcv_biz。生产环境留空，走 dao；测试注入它以覆盖本进程缓存。
	pcvBizReader dao.Config
	// processConfigOn 部署级开关。生产环境留空，读 featureFlags.processConfigView.enabled。
	processConfigOn *bool
}

// NewService create a service instance.
func NewService(sd serviced.Service, ssd serviced.ServiceDiscover, daoSet dao.Set, vaultSet vault.Set, esb client.Client,
	repo repository.Provider, cmdb bkcmdb.Service, taskManager *task.TaskManager, gseSvc *gse.Service,
	cmdbRenderCache processorcmdb.RenderCache) (*Service, error) {
	state, ok := sd.(serviced.State)
	if !ok {
		return nil, errors.New("discover convert state failed")
	}
	gateway, err := newGateway(state, daoSet)
	if err != nil {
		return nil, fmt.Errorf("new gateway failed, err: %v", err)
	}

	opts := make([]grpc.DialOption, 0)

	// add dial load balancer.
	opts = append(opts, ssd.LBRoundRobin())

	tls := cc.DataService().Network.TLS

	if !tls.Enable() {
		// dial without ssl
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else {
		// dial with ssl.
		// nolint
		tlsC, err := tools.ClientTLSConfVerify(tls.InsecureSkipVerify, tls.CAFile, tls.CertFile, tls.KeyFile,
			tls.Password)
		if err != nil {
			return nil, fmt.Errorf("init client set tls config failed, err: %v", err)
		}

		cred := credentials.NewTLS(tlsC)
		opts = append(opts, grpc.WithTransportCredentials(cred))
	}

	csConn, err := grpc.Dial(serviced.GrpcServiceDiscoveryName(cc.CacheServiceName), opts...)
	if err != nil {
		logs.Errorf("dial cache service failed, err: %v", err)
		return nil, errf.New(errf.Unknown, fmt.Sprintf("dial cache service failed, err: %v", err))
	}

	svc := &Service{
		dao:             daoSet,
		vault:           vaultSet,
		gateway:         gateway,
		esb:             esb,
		repo:            repo,
		tmplProc:        tmplprocess.NewTmplProcessor(),
		cs:              pbcs.NewCacheClient(csConn),
		itsm:            itsm.NewITSMService(),
		cmdb:            cmdb,
		cmdbRenderCache: cmdbRenderCache,
		taskManager:     taskManager,
		gseSvc:          gseSvc,
	}

	svc.InitConfigKVCache()

	return svc, nil
}

// Handler return service's handler.
func (s *Service) Handler() (http.Handler, error) {
	if s.gateway == nil {
		return nil, errors.New("gateway is nil")
	}

	return s.gateway.handler(), nil
}

// Ping data service.
func (s *Service) Ping(ctx context.Context, msg *pbds.PingMsg) (*pbds.PingMsg, error) {
	return &pbds.PingMsg{Data: "pong"}, nil
}
