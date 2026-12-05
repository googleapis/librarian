// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cpp

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnalyzeLongrunningMethod(t *testing.T) {
	lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	computeOp := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1").
		WithSourceFile("google/cloud/compute/v1/internal/common_016.proto").WithSourceLine(100)
	respMsg := api.NewTestMessage("Widget").WithPackage("test.v1").
		WithSourceFile("test/v1/widget.proto").WithSourceLine(22)
	metaMsg := api.NewTestMessage("WidgetMetadata").WithPackage("test.v1").
		WithSourceFile("test/v1/widget.proto").WithSourceLine(44)
	svc := api.NewTestService("WidgetService").WithPackage("test.v1")
	model := api.NewTestAPI([]*api.Message{lroOp, computeOp, respMsg, metaMsg}, nil, []*api.Service{svc})

	for _, test := range []struct {
		name               string
		method             *api.Method
		wantMetaAsResponse bool
		want               *longrunningMethodInfo
	}{
		{
			name:   "non-LRO returns nil",
			method: api.NewTestMethod("Get").WithOutput(respMsg).WithService(svc),
			want:   nil,
		},
		{
			name:   "Operation output without operation_info is not gRPC LRO",
			method: api.NewTestMethod("GetOperation").WithOutput(lroOp).WithService(svc),
			want:   nil,
		},
		{
			name: "gRPC LRO with response type",
			method: api.NewTestMethod("CreateWidget").
				WithOutput(lroOp).
				WithService(svc).
				WithOperationInfo(api.NewTestOperationInfo(".test.v1.Widget", ".test.v1.WidgetMetadata")),
			want: &longrunningMethodInfo{
				IsGRPC:                     true,
				OperationCppType:           "google::longrunning::Operation",
				MetadataCppType:            "test::v1::WidgetMetadata",
				ResponseCppType:            "test::v1::Widget",
				DeducedResponseProtoName:   "test.v1.Widget",
				DeducedResponseCppType:     "test::v1::Widget",
				DeducedResponseDoxygenLink: "@googleapis_link{test::v1::Widget,test/v1/widget.proto#L22}",
			},
		},
		{
			name: "gRPC LRO with Empty response uses unqualified metadata type",
			method: api.NewTestMethod("DeleteWidget").
				WithOutput(lroOp).
				WithService(svc).
				WithOperationInfo(api.NewTestOperationInfo("google.protobuf.Empty", "WidgetMetadata")),
			wantMetaAsResponse: true,
			want: &longrunningMethodInfo{
				IsGRPC:                     true,
				MetadataUsedAsResponse:     true,
				OperationCppType:           "google::longrunning::Operation",
				MetadataCppType:            "test::v1::WidgetMetadata",
				ResponseCppType:            "google::protobuf::Empty",
				DeducedResponseProtoName:   "test.v1.WidgetMetadata",
				DeducedResponseCppType:     "test::v1::WidgetMetadata",
				DeducedResponseDoxygenLink: "@googleapis_link{test::v1::WidgetMetadata,test/v1/widget.proto#L44}",
			},
		},
		{
			name: "Compute HTTP LRO",
			method: api.NewTestMethod("InsertDisk").
				WithOutput(computeOp).
				WithService(svc).
				WithOperationService("ZoneOperations"),
			want: &longrunningMethodInfo{
				IsHTTP:                     true,
				OperationCppType:           "google::cloud::cpp::compute::v1::Operation",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				DeducedResponseProtoName:   "google.cloud.cpp.compute.v1.Operation",
				DeducedResponseCppType:     "google::cloud::cpp::compute::v1::Operation",
				DeducedResponseDoxygenLink: "@googleapis_link{google::cloud::cpp::compute::v1::Operation,google/cloud/compute/v1/internal/common_016.proto#L100}",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if diff := cmp.Diff(test.wantMetaAsResponse, isLongrunningMetadataTypeUsedAsResponse(test.method)); diff != "" {
				t.Errorf("isLongrunningMetadataTypeUsedAsResponse mismatch (-want +got):\n%s", diff)
			}
			got := analyzeLongrunningMethod(test.method, model)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeLongrunningService(t *testing.T) {
	lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	computeOp := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1")
	plainMsg := api.NewTestMessage("Plain").WithPackage("test.v1")

	for _, test := range []struct {
		name    string
		methods []*api.Method
		want    *longrunningServiceInfo
	}{
		{
			name:    "no LRO methods",
			methods: []*api.Method{api.NewTestMethod("Get").WithOutput(plainMsg)},
			want:    nil,
		},
		{
			name: "gRPC LRO service",
			methods: []*api.Method{
				api.NewTestMethod("Create").
					WithOutput(lroOp).
					WithOperationInfo(api.NewTestOperationInfo(".test.v1.Plain", ".test.v1.Plain")),
			},
			want: &longrunningServiceInfo{
				IsGRPC:                     true,
				IncludeHeader:              "google/longrunning/operations.pb.h",
				ResponseCppType:            "google::longrunning::Operation",
				GetOperationRequestType:    "google::longrunning::GetOperationRequest",
				CancelOperationRequestType: "google::longrunning::CancelOperationRequest",
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathMultiSegmentRequestField, Value: "name"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathMultiSegmentRequestField, Value: "name"},
				},
				CancelOperationVerb: "cancel",
			},
		},
		{
			name: "Compute GlobalOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOperations"),
			},
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "GlobalOperations",
				IncludeHeader:              "google/cloud/compute/global_operations/v1/global_operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "google::cloud::cpp::compute::global_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "google::cloud::cpp::compute::global_operations::v1::DeleteOperationRequest",
				OperationFieldNames:        []string{"project", "operation"},
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "global"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "global"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
			},
		},
		{
			name: "Compute GlobalOrganizationOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOrganizationOperations"),
			},
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "GlobalOrganizationOperations",
				IncludeHeader:              "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
				OperationFieldNames:        []string{"operation"},
				ClangFormatOffSetFields:    true,
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "locations"},
					{Kind: lroPathLiteral, Value: "global"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "locations"},
					{Kind: lroPathLiteral, Value: "global"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
			},
		},
		{
			name: "Compute RegionOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("RegionOperations"),
			},
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "RegionOperations",
				IncludeHeader:              "google/cloud/compute/region_operations/v1/region_operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "google::cloud::cpp::compute::region_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "google::cloud::cpp::compute::region_operations::v1::DeleteOperationRequest",
				OperationFieldNames:        []string{"project", "region", "operation"},
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "regions"},
					{Kind: lroPathRequestField, Value: "region"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "regions"},
					{Kind: lroPathRequestField, Value: "region"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
			},
		},
		{
			name: "Compute ZoneOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("ZoneOperations"),
			},
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "ZoneOperations",
				IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
				OperationFieldNames:        []string{"project", "zone", "operation"},
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "zones"},
					{Kind: lroPathRequestField, Value: "zone"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathLiteral, Value: "compute"},
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "zones"},
					{Kind: lroPathRequestField, Value: "zone"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := analyzeLongrunningService(test.methods)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyzeLongrunningService_Error(t *testing.T) {
	computeOp := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1")
	methods := []*api.Method{
		api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("CustomOperations"),
	}
	_, err := analyzeLongrunningService(methods)
	if !errors.Is(err, errUnknownOperationService) {
		t.Errorf("got error %v, want %v", err, errUnknownOperationService)
	}
}
