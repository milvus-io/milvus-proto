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

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/milvus-io/milvus-proto/go-api/v3/commonpb"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
)

func TestMaterializedViewPrivileges(t *testing.T) {
	for _, tc := range []struct {
		request   proto.Message
		privilege commonpb.ObjectPrivilege
	}{
		{&milvuspb.CreateMaterializedViewRequest{}, commonpb.ObjectPrivilege_PrivilegeCreateMaterializedView},
		{&milvuspb.DropMaterializedViewRequest{}, commonpb.ObjectPrivilege_PrivilegeDropMaterializedView},
	} {
		opts := tc.request.ProtoReflect().Descriptor().Options().(*descriptorpb.MessageOptions)
		ext := proto.GetExtension(opts, commonpb.E_PrivilegeExtObj).(*commonpb.PrivilegeExt)
		if ext.GetObjectType() != commonpb.ObjectType_Global || ext.GetObjectNameIndex() != -1 || ext.GetObjectPrivilege() != tc.privilege {
			t.Fatalf("unexpected privilege for %T: %v", tc.request, ext)
		}
	}
}

func TestDescribeCollectionType(t *testing.T) {
	resp := &milvuspb.DescribeCollectionResponse{}
	field := resp.ProtoReflect().Descriptor().Fields().ByNumber(23)
	if field == nil || field.Name() != "collection_type" || field.Kind() != protoreflect.EnumKind {
		t.Fatalf("unexpected field 23: %v", field)
	}
	if resp.GetCollectionType() != milvuspb.CollectionType_Normal || milvuspb.CollectionType_MaterializedView != 1 {
		t.Fatal("unexpected collection type values")
	}
}
