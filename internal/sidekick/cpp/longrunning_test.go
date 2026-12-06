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
	"github.com/googleapis/librarian/internal/config"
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
		want               *longrunningMethodInfo
		wantDeducedCppType string
		wantIsHTTP         bool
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
				IsGRPC:                   true,
				OperationCppType:         "google::longrunning::Operation",
				MetadataCppType:          "test::v1::WidgetMetadata",
				ResponseCppType:          "test::v1::Widget",
				DeducedResponseProtoName: "test.v1.Widget",
			},
			wantDeducedCppType: "test::v1::Widget",
		},
		{
			name: "gRPC LRO with Empty response uses unqualified metadata type",
			method: api.NewTestMethod("DeleteWidget").
				WithOutput(lroOp).
				WithService(svc).
				WithOperationInfo(api.NewTestOperationInfo("google.protobuf.Empty", "WidgetMetadata")),
			want: &longrunningMethodInfo{
				IsGRPC:                   true,
				MetadataUsedAsResponse:   true,
				OperationCppType:         "google::longrunning::Operation",
				MetadataCppType:          "test::v1::WidgetMetadata",
				ResponseCppType:          "google::protobuf::Empty",
				DeducedResponseProtoName: "test.v1.WidgetMetadata",
			},
			wantDeducedCppType: "test::v1::WidgetMetadata",
		},
		{
			name: "Compute HTTP LRO",
			method: api.NewTestMethod("InsertDisk").
				WithOutput(computeOp).
				WithService(svc).
				WithOperationService("ZoneOperations"),
			want: &longrunningMethodInfo{
				OperationCppType:         "google::cloud::cpp::compute::v1::Operation",
				ResponseCppType:          "google::cloud::cpp::compute::v1::Operation",
				DeducedResponseProtoName: "google.cloud.cpp.compute.v1.Operation",
			},
			wantDeducedCppType: "google::cloud::cpp::compute::v1::Operation",
			wantIsHTTP:         true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := analyzeLongrunningMethod(test.method, model)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if got.DeducedResponseCppType() != test.wantDeducedCppType {
				t.Errorf("DeducedResponseCppType() = %q, want %q", got.DeducedResponseCppType(), test.wantDeducedCppType)
			}
			if got.IsHTTP() != test.wantIsHTTP {
				t.Errorf("IsHTTP() = %v, want %v", got.IsHTTP(), test.wantIsHTTP)
			}
		})
	}
}

func TestAnalyzeLongrunningService(t *testing.T) {
	lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	computeOp := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1")
	plainMsg := api.NewTestMessage("Plain").WithPackage("test.v1")

	computeHTTPDocURL := "http://cloud/compute/docs/api/how-tos/api-requests-responses#handling_api_responses"
	computeHTTPOpServices := map[string]*config.CppHTTPOperationService{
		"GlobalOperations": {
			Service:                    "GlobalOperations",
			IncludeHeader:              "google/cloud/compute/global_operations/v1/global_operations.pb.h",
			GetOperationRequestType:    "google::cloud::cpp::compute::global_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::global_operations::v1::DeleteOperationRequest",
			OperationPathTemplate:      "/compute/v1/projects/{project}/global/operations/{operation}",
			DocumentationURL:           computeHTTPDocURL,
		},
		"GlobalOrganizationOperations": {
			Service:                    "GlobalOrganizationOperations",
			IncludeHeader:              "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
			GetOperationRequestType:    "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
			OperationPathTemplate:      "/compute/v1/locations/global/operations/{operation}",
			DocumentationURL:           computeHTTPDocURL,
		},
		"RegionOperations": {
			Service:                    "RegionOperations",
			IncludeHeader:              "google/cloud/compute/region_operations/v1/region_operations.pb.h",
			GetOperationRequestType:    "google::cloud::cpp::compute::region_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::region_operations::v1::DeleteOperationRequest",
			OperationPathTemplate:      "/compute/v1/projects/{project}/regions/{region}/operations/{operation}",
			DocumentationURL:           computeHTTPDocURL,
		},
		"ZoneOperations": {
			Service:                    "ZoneOperations",
			IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
			GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
			OperationPathTemplate:      "/compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
			DocumentationURL:           computeHTTPDocURL,
		},
	}

	modelGetReq := api.NewTestMessage("GetOperationRequest").WithPackage("test.v1")
	modelCancelReq := api.NewTestMessage("CancelOperationRequest").WithPackage("test.v1")
	customOpsSvc := api.NewTestService("CustomOperations").
		WithPackage("test.v1").
		WithSourceFile("test/v1/operations.proto").
		WithMethods(
			api.NewTestMethod("GetOperation").
				WithInput(modelGetReq).
				WithOutput(computeOp).
				WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/projects/{project}/operations/{operation}"}),
			api.NewTestMethod("CancelOperation").
				WithInput(modelCancelReq).
				WithOutput(plainMsg).
				WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/projects/{project}/operations/{operation}:cancel"}),
		)
	opModel := api.NewTestAPI([]*api.Message{computeOp, plainMsg, modelGetReq, modelCancelReq}, nil, []*api.Service{customOpsSvc})

	for _, test := range []struct {
		name           string
		methods        []*api.Method
		model          *api.API
		httpOpServices map[string]*config.CppHTTPOperationService
		want           *longrunningServiceInfo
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
				DocumentationURL:    defaultLRODocumentationURL,
			},
		},
		{
			name: "gRPC LRO service uses Operations mixin HTTP rules and version fallback",
			methods: []*api.Method{
				api.NewTestMethod("Create").
					WithOutput(lroOp).
					WithOperationInfo(api.NewTestOperationInfo(".test.v1.Plain", ".test.v1.Plain")).
					WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1beta1/projects/{project}/widgets"}),
				api.NewTestMethod("GetOperation").
					WithSourceServiceID(".google.longrunning.Operations").
					WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v2/{name=projects/*/operations/*}"}),
			},
			want: &longrunningServiceInfo{
				IsGRPC:                     true,
				IncludeHeader:              "google/longrunning/operations.pb.h",
				ResponseCppType:            "google::longrunning::Operation",
				GetOperationRequestType:    "google::longrunning::GetOperationRequest",
				CancelOperationRequestType: "google::longrunning::CancelOperationRequest",
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v2"},
					{Kind: lroPathMultiSegmentRequestField, Value: "name"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v1beta1"},
					{Kind: lroPathMultiSegmentRequestField, Value: "name"},
				},
				CancelOperationVerb: "cancel",
				DocumentationURL:    defaultLRODocumentationURL,
			},
		},
		{
			name: "Compute GlobalOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOperations"),
			},
			httpOpServices: computeHTTPOpServices,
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
				DocumentationURL: computeHTTPDocURL,
			},
		},
		{
			name: "Compute GlobalOrganizationOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOrganizationOperations"),
			},
			httpOpServices: computeHTTPOpServices,
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "GlobalOrganizationOperations",
				IncludeHeader:              "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
				OperationFieldNames:        []string{"operation"},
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
				DocumentationURL: computeHTTPDocURL,
			},
		},
		{
			name: "Compute RegionOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("RegionOperations"),
			},
			httpOpServices: computeHTTPOpServices,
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
				DocumentationURL: computeHTTPDocURL,
			},
		},
		{
			name: "Compute ZoneOperations",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("ZoneOperations"),
			},
			httpOpServices: computeHTTPOpServices,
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
				DocumentationURL: computeHTTPDocURL,
			},
		},
		{
			name: "model-derived HTTP LRO without explicit config",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("test.v1.CustomOperations"),
			},
			model: opModel,
			want: &longrunningServiceInfo{
				IsHTTP:                     true,
				OperationService:           "test.v1.CustomOperations",
				IncludeHeader:              "test/v1/operations.pb.h",
				ResponseCppType:            "google::cloud::cpp::compute::v1::Operation",
				GetOperationRequestType:    "test::v1::GetOperationRequest",
				CancelOperationRequestType: "test::v1::CancelOperationRequest",
				OperationFieldNames:        []string{"project", "operation"},
				GetOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationPathPieces: []longrunningPathPiece{
					{Kind: lroPathAPIVersion, Value: "v1"},
					{Kind: lroPathLiteral, Value: "projects"},
					{Kind: lroPathRequestField, Value: "project"},
					{Kind: lroPathLiteral, Value: "operations"},
					{Kind: lroPathRequestField, Value: "operation"},
				},
				CancelOperationVerb: "cancel",
				DocumentationURL:    defaultLRODocumentationURL,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := analyzeLongrunningService(test.methods, test.model, test.httpOpServices)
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
	lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	computeOp := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1")
	plainMsg := api.NewTestMessage("Plain").WithPackage("test.v1")

	for _, test := range []struct {
		name    string
		methods []*api.Method
		wantErr error
	}{
		{
			name: "unknown operation service",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("CustomOperations"),
			},
			wantErr: errUnknownOperationService,
		},
		{
			name: "mixes gRPC and HTTP LROs",
			methods: []*api.Method{
				api.NewTestMethod("Create").
					WithOutput(lroOp).
					WithOperationInfo(api.NewTestOperationInfo(".test.v1.Plain", ".test.v1.Plain")),
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOperations"),
			},
			wantErr: errMixedLongrunningTypes,
		},
		{
			name: "mixes HTTP then gRPC LROs",
			methods: []*api.Method{
				api.NewTestMethod("Insert").WithOutput(computeOp).WithOperationService("GlobalOperations"),
				api.NewTestMethod("Create").
					WithOutput(lroOp).
					WithOperationInfo(api.NewTestOperationInfo(".test.v1.Plain", ".test.v1.Plain")),
			},
			wantErr: errMixedLongrunningTypes,
		},
		{
			name: "mixes two HTTP operation services",
			methods: []*api.Method{
				api.NewTestMethod("InsertGlobal").WithOutput(computeOp).WithOperationService("GlobalOperations"),
				api.NewTestMethod("InsertZone").WithOutput(computeOp).WithOperationService("ZoneOperations"),
			},
			wantErr: errMixedLongrunningTypes,
		},
	} {
		_ = plainMsg
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := analyzeLongrunningService(test.methods, nil, nil)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("analyzeLongrunningService() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}
