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
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"

	pushmanager "github.com/TencentBlueKing/bk-bscp/internal/components/push_manager"
	pbcs "github.com/TencentBlueKing/bk-bscp/pkg/protocol/config-server"
)

type fakeProcessConfigAPI struct {
	enabled   bool
	getErr    error
	appendErr error
	syncErr   error
	appended  []string
	synced    []uint32
}

func (f *fakeProcessConfigAPI) GetProcessConfigView(context.Context, *pbcs.GetProcessConfigViewReq, ...grpc.CallOption) (*pbcs.GetProcessConfigViewResp, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return &pbcs.GetProcessConfigViewResp{Enabled: f.enabled}, nil
}

func (f *fakeProcessConfigAPI) ManageConfigKV(_ context.Context, req *pbcs.ManageConfigKVReq, _ ...grpc.CallOption) (*pbcs.ManageConfigKVResp, error) {
	if f.appendErr != nil {
		return nil, f.appendErr
	}
	for _, kv := range req.Kvs {
		f.appended = append(f.appended, kv.Key+"="+kv.Value)
	}
	if req.Action != "append" {
		return nil, errors.New("unexpected action " + req.Action)
	}
	return &pbcs.ManageConfigKVResp{}, nil
}

func (f *fakeProcessConfigAPI) SyncCmdbGseStatus(_ context.Context, req *pbcs.SyncCmdbGseStatusReq, _ ...grpc.CallOption) (
	*pbcs.SyncCmdbGseStatusResp, error) {
	f.synced = append(f.synced, req.BizId)
	if f.syncErr != nil {
		return nil, f.syncErr
	}
	return &pbcs.SyncCmdbGseStatusResp{TaskId: "task-1"}, nil
}

type fakePush struct {
	calls int
	last  *pushmanager.CreatePushEventRequest
	err   error
}

func (f *fakePush) CreatePushEvent(_ context.Context, req *pushmanager.CreatePushEventRequest) (*pushmanager.CreatePushEventResponse, error) {
	f.calls++
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &pushmanager.CreatePushEventResponse{BaseResponse: pushmanager.BaseResponse{Code: 0}}, nil
}

func TestEnableProcessConfigViewAlreadyEnabled(t *testing.T) {
	api := &fakeProcessConfigAPI{enabled: true}
	push := &fakePush{}
	err := enableProcessConfigView(context.Background(), api, push, processConfigEnableInput{
		BizID:     7,
		BizName:   "demo",
		Operator:  "alice",
		Receivers: "admin",
		Domain:    "bscp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(api.appended) != 0 {
		t.Fatalf("append called: %v", api.appended)
	}
	if push.calls != 0 {
		t.Fatalf("notify calls = %d, want 0", push.calls)
	}
	if len(api.synced) != 0 {
		t.Fatalf("sync called: %v", api.synced)
	}
}

func TestEnableProcessConfigViewAppendsAndNotifies(t *testing.T) {
	api := &fakeProcessConfigAPI{}
	push := &fakePush{}
	err := enableProcessConfigView(context.Background(), api, push, processConfigEnableInput{
		BizID:     7,
		BizName:   "支付",
		Operator:  "alice",
		Receivers: "admin, ops",
		Domain:    "bscp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(api.appended) != 1 || api.appended[0] != "pcv_biz=7" {
		t.Fatalf("appended = %v", api.appended)
	}
	if len(api.synced) != 1 || api.synced[0] != 7 {
		t.Fatalf("synced = %v", api.synced)
	}
	if push.calls != 1 {
		t.Fatalf("notify calls = %d, want 1", push.calls)
	}
	fields := push.last.Event.EventDetail.Fields
	if fields.Types != string(pushmanager.PushTypeRTX) {
		t.Fatalf("types = %s", fields.Types)
	}
	if fields.RTXReceivers != "admin,ops" {
		t.Fatalf("receivers = %s", fields.RTXReceivers)
	}
	if fields.RTXTitle == "" || fields.RTXContent == "" {
		t.Fatalf("empty notice: %#v", fields)
	}
}

func TestEnableProcessConfigViewNotifyFailureStillSucceeds(t *testing.T) {
	api := &fakeProcessConfigAPI{}
	push := &fakePush{err: errors.New("rtx down")}
	err := enableProcessConfigView(context.Background(), api, push, processConfigEnableInput{
		BizID:     7,
		Operator:  "alice",
		Receivers: "admin",
		Domain:    "bscp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(api.appended) != 1 {
		t.Fatal("whitelist write should still happen")
	}
}

func TestEnableProcessConfigViewSkipsNotifyWithoutReceivers(t *testing.T) {
	api := &fakeProcessConfigAPI{}
	push := &fakePush{}
	err := enableProcessConfigView(context.Background(), api, push, processConfigEnableInput{
		BizID:    7,
		Operator: "alice",
		Domain:   "bscp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if push.calls != 0 {
		t.Fatalf("notify calls = %d, want 0", push.calls)
	}
	if len(api.appended) != 1 {
		t.Fatal("whitelist should still be written")
	}
	if len(api.synced) != 1 || api.synced[0] != 7 {
		t.Fatalf("synced = %v", api.synced)
	}
}

func TestEnableProcessConfigViewSyncFailureStillSucceeds(t *testing.T) {
	api := &fakeProcessConfigAPI{syncErr: errors.New("sync down")}
	err := enableProcessConfigView(context.Background(), api, &fakePush{}, processConfigEnableInput{
		BizID:    7,
		Operator: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(api.appended) != 1 {
		t.Fatal("whitelist write should still happen")
	}
	if len(api.synced) != 1 {
		t.Fatal("sync should be attempted")
	}
}
