// Licensed to the LF AI & Data foundation under one
// or more contributor license agreements. See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership. The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License. You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package milvuspb_test

import (
	"testing"

	"github.com/milvus-io/milvus-proto/go-api/v3/commonpb"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestQueryContextContract(t *testing.T) {
	svc := milvuspb.File_milvus_proto.Services().ByName("MilvusService")
	m := svc.Methods().ByName("QueryContext")
	req := &milvuspb.QueryContextRequest{}
	d := req.ProtoReflect().Descriptor()
	if m == nil || m.Input() != d || m.Output() != (&milvuspb.QueryContextResults{}).ProtoReflect().Descriptor() || m.IsStreamingClient() || m.IsStreamingServer() {
		t.Fatal("invalid QueryContext RPC")
	}
	priv, ok := proto.GetExtension(d.Options(), commonpb.E_PrivilegeExtObj).(*commonpb.PrivilegeExt)
	if !ok || priv.GetObjectType() != commonpb.ObjectType_Collection || priv.GetObjectPrivilege() != commonpb.ObjectPrivilege_PrivilegeQuery {
		t.Fatalf("unexpected privilege: %v", priv)
	}
	name := d.Fields().ByNumber(protoreflect.FieldNumber(priv.GetObjectNameIndex()))
	if name == nil || name.Name() != "collection_name" {
		t.Fatal("query privilege must target collection_name")
	}
	// Strong is zero. Presence must survive a round trip to distinguish omission.
	for _, explicit := range []bool{false, true} {
		req.Reset()
		if explicit {
			req.ConsistencyLevel = commonpb.ConsistencyLevel_Strong.Enum()
		}
		b, err := proto.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		var got milvuspb.QueryContextRequest
		if err := proto.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		if (got.ConsistencyLevel != nil) != explicit || !proto.Equal(req, &got) {
			t.Fatalf("consistency presence lost: explicit=%t", explicit)
		}
	}
}
