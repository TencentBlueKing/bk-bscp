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

// Package app NOTES
package app

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Tencent/bk-bcs/bcs-common/common/tcp/listener"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"github.com/openbao/openbao/api/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/TencentBlueKing/bk-bscp/cmd/data-service/options"
	"github.com/TencentBlueKing/bk-bscp/cmd/data-service/service"
	"github.com/TencentBlueKing/bk-bscp/cmd/data-service/service/crontab"
	"github.com/TencentBlueKing/bk-bscp/internal/components/bkcmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/components/gse"
	pushmanager "github.com/TencentBlueKing/bk-bscp/internal/components/push_manager"
	componentratelimit "github.com/TencentBlueKing/bk-bscp/internal/components/ratelimit"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/bedis"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/dao"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/repository"
	"github.com/TencentBlueKing/bk-bscp/internal/dal/vault"
	processorcmdb "github.com/TencentBlueKing/bk-bscp/internal/processor/cmdb"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/brpc"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/ctl"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/lock"
	"github.com/TencentBlueKing/bk-bscp/internal/runtime/shutdown"
	"github.com/TencentBlueKing/bk-bscp/internal/serviced"
	"github.com/TencentBlueKing/bk-bscp/internal/space"
	"github.com/TencentBlueKing/bk-bscp/internal/task"
	"github.com/TencentBlueKing/bk-bscp/internal/task/register"
	"github.com/TencentBlueKing/bk-bscp/internal/thirdparty/esb/client"
	"github.com/TencentBlueKing/bk-bscp/pkg/cc"
	"github.com/TencentBlueKing/bk-bscp/pkg/criteria/uuid"
	"github.com/TencentBlueKing/bk-bscp/pkg/kit"
	"github.com/TencentBlueKing/bk-bscp/pkg/logs"
	"github.com/TencentBlueKing/bk-bscp/pkg/metrics"
	pbds "github.com/TencentBlueKing/bk-bscp/pkg/protocol/data-service"
	"github.com/TencentBlueKing/bk-bscp/pkg/tools"
)

// RunServer run the data service
func RunServer(sysOpt *cc.SysOption) {
	opts := options.InitOptions(sysOpt)
	if err := Run(opts); err != nil {
		fmt.Fprintf(os.Stderr, "start data service failed, err: %v", err)
		logs.CloseLogs()
		os.Exit(1)
	}
}

// Run start the data service
func Run(opt *options.Option) error {
	ds := new(dataService)
	if err := ds.prepare(opt); err != nil {
		return err
	}

	if err := ds.listenAndServe(); err != nil {
		return err
	}

	if err := ds.gwListenAndServe(); err != nil {
		return err
	}

	if err := ds.register(); err != nil {
		return err
	}

	// 触发定时任务
	go ds.startCronTasks()

	shutdown.RegisterFirstShutdown(ds.finalizer)
	shutdown.WaitShutdown(20)
	return nil
}

type dataService struct {
	serve           *grpc.Server
	gwServe         *http.Server
	service         *service.Service
	sd              serviced.Service
	daoSet          dao.Set
	vault           vault.Set
	esb             client.Client
	spaceMgr        *space.Manager
	repo            repository.Provider
	ssd             serviced.ServiceDiscover
	taskManager     *task.TaskManager
	cmdb            bkcmdb.Service
	cmdbRenderCache processorcmdb.RenderCache
	gseSvc          *gse.Service
	// cmdbSyncLock 同一 (tenant, biz) 全量进程同步的分布式锁（跨实例互斥，持锁期间续期）
	cmdbSyncLock *lock.TokenLock
}

// prepare do prepare jobs before run data service.
// nolint: funlen
func (ds *dataService) prepare(opt *options.Option) error {
	// load settings from config file.
	if err := cc.LoadSettings(opt.Sys); err != nil {
		return fmt.Errorf("load settings from config files failed, err: %v", err)
	}

	logs.InitLogger(cc.DataService().Log.Logs())

	logs.Infof("load settings from config file success.")

	// init metrics
	metrics.InitMetrics(net.JoinHostPort(cc.DataService().Network.BindIP,
		strconv.Itoa(int(cc.DataService().Network.RpcPort))))

	if err := componentratelimit.Setup(cc.DataServiceName); err != nil {
		return fmt.Errorf("setup component rate limit failed, err: %v", err)
	}

	etcdOpt, err := cc.DataService().Service.Etcd.ToConfig()
	if err != nil {
		return fmt.Errorf("get etcd config failed, err: %v", err)
	}

	// register data service.
	svcOpt := serviced.ServiceOption{
		Name: cc.DataServiceName,
		IP:   cc.DataService().Network.BindIP,
		Port: cc.DataService().Network.RpcPort,
		Uid:  uuid.UUID(),
	}
	sd, err := serviced.NewService(etcdOpt, svcOpt)
	if err != nil {
		return fmt.Errorf("new service faield, err: %v", err)
	}

	ds.sd = sd

	ssd, err := serviced.NewServiceD(etcdOpt, svcOpt)
	if err != nil {
		return fmt.Errorf("new service faield, err: %v", err)
	}

	ds.ssd = ssd

	// init bscp control tool
	if err = ctl.LoadCtl(ctl.WithBasics(sd)...); err != nil {
		return fmt.Errorf("load control tool failed, err: %v", err)
	}

	// initial DAO set
	set, err := dao.NewDaoSet(cc.DataService().Sharding, cc.DataService().Credential, cc.DataService().Gorm)
	if err != nil {
		return fmt.Errorf("initial dao set failed, err: %v", err)
	}

	ds.daoSet = set

	// 同步客户端在线状态
	state := crontab.NewSyncClientOnlineState(ds.daoSet, ds.sd)
	state.Run()

	// initialize vault
	if ds.vault, err = initVault(); err != nil {
		return err
	}

	// initialize esb client
	esbCfg := cc.DataService().Esb
	cmdbCfg := cc.G().CMDB

	esbCli, err := client.NewClient(&esbCfg, metrics.Register())
	if err != nil {
		return fmt.Errorf("new esb client failed, err: %v", err)
	}
	ds.esb = esbCli

	cmdbCli, err := bkcmdb.New(&cmdbCfg, esbCli)
	if err != nil {
		return fmt.Errorf("new cmdb client failed, err: %v", err)
	}

	ds.cmdb = cmdbCli

	// initialize space manager
	spaceMgr, err := space.NewSpaceMgr(context.Background(), cmdbCli)
	if err != nil {
		return fmt.Errorf("init space manager failed, err: %v", err)
	}
	ds.spaceMgr = spaceMgr

	// initialize repo provider
	repo, err := repository.NewProvider(cc.DataService().Repo)
	if err != nil {
		return fmt.Errorf("new repo provider failed, err: %v", err)
	}
	ds.repo = repo

	// sync files from master to slave repo
	if cc.DataService().Repo.EnableHA {
		repoSyncer := service.NewRepoSyncer(ds.daoSet, ds.repo, ds.spaceMgr, ds.sd)
		repoSyncer.Run()
	}

	// 初始化并启动任务管理器
	err = ds.initTaskManager()
	if err != nil {
		return fmt.Errorf("init task failed, err: %v", err)
	}

	return nil
}

func (ds *dataService) initTaskManager() error {
	// 注册并启动任务（register要在NewTaskMgr之前）
	gseService := gse.NewService(cc.G().BaseConf.AppCode, cc.G().BaseConf.AppSecret, cc.G().GSE.Host)
	ds.gseSvc = gseService

	pm, err := pushmanager.New(cc.G().PushProvider)
	if err != nil {
		return err
	}

	bds, err := bedis.NewRedisCache(cc.DataService().Repo.RedisCluster)
	if err != nil {
		return fmt.Errorf("new redis cluster failed, err: %v", err)
	}
	renderCacheOptions, err := newCMDBRenderCacheOptions(cc.DataService().CMDB.RenderCache)
	if err != nil {
		return err
	}
	ds.cmdbRenderCache = processorcmdb.NewRedisCMDBRenderCache(bds, renderCacheOptions)
	redLock := lock.NewRedisLock(bds, 60)
	// cmdb 全量进程同步的事务链路较长（全量拉取 + 全量 diff + 批量写），单次耗时随业务规模增长且无法预估：
	// 使用带持有者 token 的锁，持锁期间按 TTL 的一半续期，超大业务不会被其他实例按「过期」抢锁；
	// 释放只删除自己写入的锁，进程异常退出时残留锁在 600s 后自然过期
	ds.cmdbSyncLock = lock.NewTokenLock(bds, 600)
	register.RegisterExecutor(gseService, ds.cmdb, ds.daoSet, ds.repo, redLock, ds.cmdbSyncLock, pm,
		ds.cmdbRenderCache)

	taskManager, err := task.NewTaskMgr(
		context.Background(),
		cc.DataService().Service.Etcd,
		cc.DataService().Sharding.AdminDatabase,
	)
	if err != nil {
		return fmt.Errorf("new task manager failed, err: %v", err)
	}
	ds.taskManager = taskManager

	go func() {
		err := ds.taskManager.Run()
		if err != nil {
			ds.taskManager.Stop()
			logs.Errorf("task manager run failed, err: %v", err)
		}
	}()
	return nil
}

func newCMDBRenderCacheOptions(cfg cc.CMDBRenderCacheConfig) (processorcmdb.RenderCacheOptions, error) {
	topoXMLTTL, err := cfg.TopoXMLTTLDuration()
	if err != nil {
		return processorcmdb.RenderCacheOptions{}, err
	}
	bizGlobalVariablesTTL, err := cfg.BizGlobalVariablesTTLDuration()
	if err != nil {
		return processorcmdb.RenderCacheOptions{}, err
	}
	buildLockTTL, err := cfg.BuildLockTTLDuration()
	if err != nil {
		return processorcmdb.RenderCacheOptions{}, err
	}
	buildWaitTTL, err := cfg.BuildWaitTTLDuration()
	if err != nil {
		return processorcmdb.RenderCacheOptions{}, err
	}
	buildTimeout, err := cfg.BuildTimeoutDuration()
	if err != nil {
		return processorcmdb.RenderCacheOptions{}, err
	}
	return processorcmdb.RenderCacheOptions{
		TopoXMLTTL:            topoXMLTTL,
		BizGlobalVariablesTTL: bizGlobalVariablesTTL,
		BuildWaitTTL:          buildWaitTTL,
		BuildLockTTL:          buildLockTTL,
		BuildTimeout:          buildTimeout,
	}, nil
}

func initVault() (vault.Set, error) {
	vaultSet, err := vault.NewSet(cc.DataService().Vault)
	if err != nil {
		return nil, fmt.Errorf("initial vault set failed, err: %v", err)
	}
	// 挂载目录
	exists, err := vaultSet.IsMountPathExists(vault.MountPath)
	if err != nil {
		return nil, fmt.Errorf("error checking mount path: %v", err)
	}
	if !exists {
		mountConfig := &api.MountInput{
			Type: "kv-v2",
		}
		if err = vaultSet.CreateMountPath(vault.MountPath, mountConfig); err != nil {
			return nil, fmt.Errorf("initial vault mount path failed, err: %v", err)
		}
	}
	return vaultSet, nil
}

// listenAndServe listen the grpc serve and set up the shutdown gracefully job.
// nolint: funlen
func (ds *dataService) listenAndServe() error {
	// generate standard grpc server grpcMetrics.
	grpcMetrics := grpc_prometheus.NewServerMetrics()
	grpcMetrics.EnableHandlingTimeHistogram(metrics.GrpcBuckets)

	recoveryOpt := grpc_recovery.WithRecoveryHandlerContext(brpc.RecoveryHandlerFuncContext)

	opts := []grpc.ServerOption{grpc.MaxRecvMsgSize(math.MaxInt32),
		grpc.ChainUnaryInterceptor(
			brpc.LogUnaryServerInterceptor(),
			brpc.TenantUnaryServerInterceptor(),
			grpcMetrics.UnaryServerInterceptor(),
			grpc_recovery.UnaryServerInterceptor(recoveryOpt),
		),
		grpc.ChainStreamInterceptor(
			grpcMetrics.StreamServerInterceptor(),
			brpc.TenantStreamServerInterceptor(),
			grpc_recovery.StreamServerInterceptor(recoveryOpt),
		),
	}

	network := cc.DataService().Network
	if network.TLS.Enable() {
		tls := network.TLS
		tlsC, err := tools.ClientTLSConfVerify(tls.InsecureSkipVerify, tls.CAFile, tls.CertFile, tls.KeyFile,
			tls.Password)
		if err != nil {
			return fmt.Errorf("init grpc tls config failed, err: %v", err)
		}

		cred := credentials.NewTLS(tlsC)
		opts = append(opts, grpc.Creds(cred))
	}

	serve := grpc.NewServer(opts...)
	svc, err := service.NewService(
		ds.sd, ds.ssd, ds.daoSet, ds.vault, ds.esb, ds.repo, ds.cmdb, ds.taskManager, ds.gseSvc, ds.cmdbRenderCache,
	)
	if err != nil {
		return err
	}

	pbds.RegisterDataServer(serve, svc)

	// initialize and register standard grpc server grpcMetrics.
	grpcMetrics.InitializeMetrics(serve)
	if err = metrics.Register().Register(grpcMetrics); err != nil {
		return fmt.Errorf("register metrics failed, err: %v", err)
	}

	ds.service = svc
	ds.serve = serve
	go func() {
		notifier := shutdown.AddNotifier()
		<-notifier.Signal
		logs.Infof("start shutdown grpc server gracefully...")

		ds.serve.GracefulStop()
		ds.taskManager.Stop()
		if ds.service != nil {
			ds.service.StopConfigKVCache()
		}

		notifier.Done()

		logs.Infof("shutdown grpc server success...")

	}()

	addr := tools.GetListenAddr(network.BindIP, int(network.RpcPort))
	addrs := tools.GetListenAddrs(network.BindIPs, int(network.RpcPort))
	dualStackListener := listener.NewDualStackListener()
	if err := dualStackListener.AddListenerWithAddr(addr); err != nil {
		return err
	}
	logs.Infof("grpc server listen address: %s", addr)

	for _, a := range addrs {
		if a == addr {
			continue
		}
		if err := dualStackListener.AddListenerWithAddr(a); err != nil {
			return err
		}
		logs.Infof("grpc server listen address: %s", a)
	}

	go func() {
		if err := serve.Serve(dualStackListener); err != nil {
			logs.Errorf("serve grpc server failed, err: %v", err)
			shutdown.SignalShutdownGracefully()
		}
	}()

	logs.Infof("listen grpc server at %s now.", addr)
	return nil
}

func (ds *dataService) finalizer() {
	if err := ds.sd.Deregister(); err != nil {
		logs.Errorf("process service shutdown, but deregister failed, err: %v", err)
		return
	}

	logs.Infof("shutting down service, deregister service success.")
}

// gwListenAndServe listen the http serve and set up the shutdown gracefully job.
func (ds *dataService) gwListenAndServe() error {
	network := cc.DataService().Network
	addr := tools.GetListenAddr(network.BindIP, int(network.HttpPort))
	dualStackListener := listener.NewDualStackListener()
	if e := dualStackListener.AddListenerWithAddr(addr); e != nil {
		return e
	}
	logs.Infof("http server listen address: %s", addr)

	for _, ip := range network.BindIPs {
		if ip == network.BindIP {
			continue
		}
		ipAddr := tools.GetListenAddr(ip, int(network.HttpPort))
		if e := dualStackListener.AddListenerWithAddr(ipAddr); e != nil {
			return e
		}
		logs.Infof("http server listen address: %s", ipAddr)
	}

	handler, err := ds.service.Handler()
	if err != nil {
		return err
	}

	ds.gwServe = &http.Server{Handler: handler}

	go func() {
		notifier := shutdown.AddNotifier()
		<-notifier.Signal
		logs.Infof("start shutdown data service http server gracefully...")

		_ = ds.gwServe.Close()
		notifier.Done()

		logs.Infof("shutdown data service http server success...")
	}()

	if network.TLS.Enable() {
		tls := network.TLS
		tlsC, err := tools.ClientTLSConfVerify(tls.InsecureSkipVerify, tls.CAFile, tls.CertFile, tls.KeyFile,
			tls.Password)
		if err != nil {
			return fmt.Errorf("init tls config failed, err: %v", err)
		}

		ds.gwServe.TLSConfig = tlsC

		go func() {
			if err := ds.gwServe.ServeTLS(dualStackListener, "", ""); err != nil {
				logs.Errorf("gateway https server listen and serve failed, err: %v", err)
				shutdown.SignalShutdownGracefully()
			}
		}()
	} else {
		go func() {
			if err := ds.gwServe.Serve(dualStackListener); err != nil {
				logs.Errorf("gateway http server listen and serve failed, err: %v", err)
				shutdown.SignalShutdownGracefully()
			}
		}()
	}

	logs.Infof("listen gateway server at %s now.", addr)

	return nil
}

// register the grpc serve.
func (ds *dataService) register() error {
	if err := ds.sd.Register(); err != nil {
		return fmt.Errorf("register service failed, err: %v", err)
	}

	logs.Infof("register data service to etcd success.")
	return nil
}

// startCronTasks starts all cron tasks for data service
// nolint:funlen
func (ds *dataService) startCronTasks() {
	// 同步itsm 单据状态：避免单据没回被正确回调感知
	status := crontab.NewSyncTicketStatus(ds.daoSet, ds.sd, ds.service)
	status.Run()

	// 在启动全量同步之前，先获取事件cursor，避免丢失全量同步期间发生的事件
	timeAgo := time.Now().Add(-10 * time.Second).Unix()
	ds.initBizHostCursors(timeAgo)

	crontabConfig := cc.DataService().Crontab
	logs.Infof("crontabConfig: %+v", crontabConfig)
	// 启动同步业务主机关系任务
	if crontabConfig.SyncBizHost.Enabled {
		syncInterval, err := time.ParseDuration(crontabConfig.SyncBizHost.Interval)
		if err != nil {
			logs.Errorf("parse syncBizHost interval failed, using default: %v", err)
			syncInterval = 7 * 24 * time.Hour // 7 days
		}

		bizHost := crontab.NewSyncBizHost(
			ds.daoSet, ds.sd, ds.cmdb, crontabConfig.SyncBizHost.QpsLimit, syncInterval)

		// 启动定时同步任务
		bizHost.Run()
		// 立即执行一次全量同步，需要等数据完全同步再启动定时任务，避免事件丢失
		if ds.sd.IsMaster() {
			logs.Infof("current service instance is master, start sync biz host")
			bizHost.SyncBizHost(kit.New())
		}
	}

	// 启动监听业务主机关系任务
	if crontabConfig.WatchBizHostRelation.Enabled {
		watchBizHostInterval, err := time.ParseDuration(crontabConfig.WatchBizHostRelation.Interval)
		if err != nil {
			logs.Errorf("parse watchBizHostRelation interval failed, using default: %v", err)
			watchBizHostInterval = 10 * time.Second // 10 seconds
		}

		watchBizHostRelation := crontab.NewWatchBizHostRelation(
			ds.daoSet, ds.sd, ds.cmdb, crontabConfig.WatchBizHostRelation.QpsLimit,
			watchBizHostInterval)
		watchBizHostRelation.Run()
	}

	// 启动监听主机更新任务
	if crontabConfig.WatchHostUpdates.Enabled {
		watchHostInterval, err := time.ParseDuration(crontabConfig.WatchHostUpdates.Interval)
		if err != nil {
			logs.Errorf("parse watchHostUpdates interval failed, using default: %v", err)
			watchHostInterval = 5 * time.Second // 5 seconds
		}

		watchHostUpdates := crontab.NewWatchHostUpdates(ds.daoSet, ds.sd, ds.cmdb, watchHostInterval)
		watchHostUpdates.Run()
	}

	// 启动清理业务主机关系任务
	if crontabConfig.CleanupBizHost.Enabled {
		cleanupInterval, err := time.ParseDuration(crontabConfig.CleanupBizHost.Interval)
		if err != nil {
			logs.Errorf("parse cleanupBizHost interval failed, using default: %v", err)
			cleanupInterval = 1 * time.Hour // 1 hour
		}

		cleanupBizHost := crontab.NewCleanupBizHost(ds.daoSet, ds.sd, ds.cmdb,
			crontabConfig.CleanupBizHost.QpsLimit, cleanupInterval)
		cleanupBizHost.Run()
	}

	// 定时同步cmdb数据
	if crontabConfig.SyncCmdbGse.Enabled {
		interval, err := time.ParseDuration(crontabConfig.SyncCmdbGse.Interval)
		if err != nil {
			logs.Errorf("parse syncCmdbGse interval failed, using default: %v", err)
		}

		syncCmdb := crontab.NewSyncCMDB(ds.daoSet, ds.sd, ds.service, crontabConfig.SyncCmdbGse.QpsLimit,
			interval, crontabConfig.SyncCmdbGse.BizBatchSize)
		syncCmdb.Run()
	}

	// 监听cmdb资源变化
	if crontabConfig.WatchCmdbResource.Enabled {
		watchCmdb := crontab.NewCmdbResourceWatcher(ds.daoSet, ds.sd, ds.cmdb, ds.gseSvc, ds.service, ds.taskManager,
			ds.cmdbSyncLock, crontabConfig.WatchCmdbResource)
		watchCmdb.Run()
	}

	// 初始化ITSM模板[只有v4版本才需要]
	if cc.DataService().ITSM.EnableV4 {
		registerItsmV4Templates := crontab.RegisterItsmV4Templates(ds.daoSet, ds.sd)
		registerItsmV4Templates.Run()
	}

	// 清理过期的导入导出中转文件，只有支持直连的存储才会产生中转文件
	if direct, ok := repository.AsDirectAccessor(ds.repo); ok {
		crontab.NewCleanupTransfer(ds.daoSet, ds.sd, direct).Run()
	}

}

// initBizHostCursors 初始化业务主机相关的游标
func (ds *dataService) initBizHostCursors(timeAgo int64) {
	kt := kit.New()

	// 多租户模式：从 app 表获取租户列表并逐个初始化
	if cc.DataService().FeatureFlags.EnableMultiTenantMode {
		apps, err := ds.daoSet.App().GetDistinctTenantIDs(kt)
		if err != nil {
			logs.Errorf("get distinct tenant IDs failed, err: %v", err)
			return
		}

		if len(apps) == 0 {
			logs.Warnf("no tenants found in app table for init biz host cursors")
			return
		}

		for _, app := range apps {
			if app.Spec.TenantID == "" {
				continue
			}
			tenantID := app.Spec.TenantID
			if err := crontab.InitHostDetailCursor(tenantID, ds.daoSet, ds.cmdb, timeAgo); err != nil {
				logs.Errorf("init host detail cursor failed for tenant %s, err: %v", tenantID, err)
			}
			if err := crontab.InitBizHostCursor(tenantID, ds.daoSet, ds.cmdb, timeAgo); err != nil {
				logs.Errorf("init biz host cursor failed for tenant %s, err: %v", tenantID, err)
			}
		}
		return
	}

	// 单租户模式
	if err := crontab.InitHostDetailCursor("", ds.daoSet, ds.cmdb, timeAgo); err != nil {
		logs.Errorf("init host detail cursor failed, err: %v", err)
	}
	if err := crontab.InitBizHostCursor("", ds.daoSet, ds.cmdb, timeAgo); err != nil {
		logs.Errorf("init biz host cursor failed, err: %v", err)
	}
}
