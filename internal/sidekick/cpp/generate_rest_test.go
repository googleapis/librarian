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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestGenerateRestTransport_StandardService(t *testing.T) {
	model := buildRestTestModel()
	outDir := t.TempDir()
	grpcEnabled := true
	svcCfg := &config.CppService{
		ServiceProtoPath:              "google/cloud/widget/v1/widget.proto",
		ProductPath:                   "google/cloud/widget/v1",
		CopyrightYear:                 "2024",
		GenerateGrpcTransport:         &grpcEnabled,
		GenerateRestTransport:         true,
		PreserveProtoFieldNamesInJSON: true,
		GenAsyncRPCs:                  []string{"GetWidget", "ResetWidget"},
		RetryableStatusCodes:          []string{"kUnavailable"},
	}

	if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
		t.Fatal(err)
	}

	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(outDir, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	// Verify rest_connection.{h,cc}
	restConnH := read("widget_rest_connection.h")
	for _, want := range []string{
		"#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_WIDGET_V1_WIDGET_REST_CONNECTION_H",
		"MakeWidgetServiceConnectionRest(\n    Options options = {});",
	} {
		if !strings.Contains(restConnH, want) {
			t.Errorf("widget_rest_connection.h missing %q", want)
		}
	}
	restConnCc := read("widget_rest_connection.cc")
	for _, want := range []string{
		"options = widget_v1_internal::WidgetServiceDefaultOptions(\n      std::move(options));",
		"widget_v1_internal::CreateDefaultWidgetServiceRestStub(\n      options);",
		"widget_v1_internal::WidgetServiceRestConnectionImpl>(",
	} {
		if !strings.Contains(restConnCc, want) {
			t.Errorf("widget_rest_connection.cc missing %q", want)
		}
	}

	// Verify rest_connection_impl.{h,cc}
	restConnImplH := read("internal/widget_rest_connection_impl.h")
	for _, want := range []string{
		"class WidgetServiceRestConnectionImpl\n    : public widget_v1::WidgetServiceConnection {",
		"StatusOr<google::cloud::widget::v1::Widget>",
		"GetWidget(google::cloud::widget::v1::GetWidgetRequest const& request) override;",
		"future<StatusOr<google::cloud::widget::v1::Widget>>",
		"AsyncGetWidget(google::cloud::widget::v1::GetWidgetRequest const& request) override;",
		"future<Status>",
		"AsyncResetWidget(google::cloud::widget::v1::ResetWidgetRequest const& request) override;",
		"CreateWidget(NoAwaitTag,",
		"CreateWidget(\n      google::longrunning::Operation const& operation) override;",
		"StreamRange<google::cloud::widget::v1::Widget>",
		"ListWidgets(google::cloud::widget::v1::ListWidgetsRequest request) override;",
	} {
		if !strings.Contains(restConnImplH, want) {
			t.Errorf("widget_rest_connection_impl.h missing %q", want)
		}
	}
	if strings.Contains(restConnImplH, "StreamWidgets") {
		t.Error("widget_rest_connection_impl.h unexpectedly contains streaming method StreamWidgets")
	}

	restConnImplCc := read("internal/widget_rest_connection_impl.cc")
	for _, want := range []string{
		`#include "google/cloud/internal/async_rest_long_running_operation.h"`,
		`#include "google/cloud/internal/async_rest_retry_loop.h"`,
		`#include "google/cloud/internal/rest_retry_loop.h"`,
		"rest_internal::AsyncRestLongRunningOperation<google::cloud::widget::v1::Widget>(",
		"ExtractLongRunningResultResponse<google::cloud::widget::v1::Widget>",
		"ExtractLongRunningResultMetadata<google::cloud::widget::v1::WidgetMetadata>",
		"rest_internal::AsyncRestAwaitLongRunningOperation<google::cloud::widget::v1::Widget>(",
		"rest_internal::AsyncRestRetryLoop(",
		"google::cloud::internal::MakePaginationRange<StreamRange<google::cloud::widget::v1::Widget>>(",
	} {
		if !strings.Contains(restConnImplCc, want) {
			t.Errorf("widget_rest_connection_impl.cc missing %q", want)
		}
	}

	// Verify rest_logging_decorator.{h,cc}
	restLogH := read("internal/widget_rest_logging_decorator.h")
	if !strings.Contains(restLogH, "future<StatusOr<google::longrunning::Operation>> AsyncCreateWidget(") {
		t.Error("widget_rest_logging_decorator.h missing AsyncCreateWidget")
	}
	if !strings.Contains(restLogH, "future<StatusOr<google::longrunning::Operation>> AsyncGetOperation(") {
		t.Error("widget_rest_logging_decorator.h missing AsyncGetOperation")
	}
	restLogCc := read("internal/widget_rest_logging_decorator.cc")
	if !strings.Contains(restLogCc, `LogWrapper(`) || !strings.Contains(restLogCc, `AsyncCancelOperation(`) {
		t.Error("widget_rest_logging_decorator.cc missing LogWrapper or AsyncCancelOperation")
	}

	// Verify rest_metadata_decorator.{h,cc}
	restMetaH := read("internal/widget_rest_metadata_decorator.h")
	if !strings.Contains(restMetaH, "google::cloud::future<StatusOr<google::cloud::widget::v1::Widget>> AsyncGetWidget(") {
		t.Error("widget_rest_metadata_decorator.h missing fully-qualified google::cloud::future")
	}
	restMetaCc := read("internal/widget_rest_metadata_decorator.cc")
	for _, want := range []string{
		`#include "google/cloud/internal/routing_matcher.h"`,
		`rest_context.AddHeader("x-goog-api-version", "v1_20250101");`,
		`google::cloud::internal::RoutingMatcher<google::cloud::widget::v1::GetWidgetRequest>{`,
		`SetMetadata(rest_context, options, params);`,
	} {
		if !strings.Contains(restMetaCc, want) {
			t.Errorf("widget_rest_metadata_decorator.cc missing %q", want)
		}
	}

	// Verify rest_stub_factory.{h,cc}
	restFactoryCc := read("internal/widget_rest_stub_factory.cc")
	for _, want := range []string{
		"internal::PopulateRestOptions(options)",
		"std::make_shared<DefaultWidgetServiceRestStub>(std::move(opts))",
		"std::make_shared<WidgetServiceRestMetadata>(std::move(stub))",
		"std::make_shared<WidgetServiceRestLogging>(",
	} {
		if !strings.Contains(restFactoryCc, want) {
			t.Errorf("widget_rest_stub_factory.cc missing %q", want)
		}
	}

	// Verify rest_stub.{h,cc}
	restStubCc := read("internal/widget_rest_stub.cc")
	for _, want := range []string{
		`options.get<EndpointOption>(), options)`,
		`options.get<rest_internal::LongrunningEndpointOption>(), options)`,
		`rest_internal::Get<google::cloud::widget::v1::Widget>(`,
		`rest_internal::Post<google::longrunning::Operation>(`,
		`rest_internal::Patch<google::cloud::widget::v1::Widget>(`,
		`rest_internal::Delete<google::longrunning::Operation>(`,
		`rest_internal::PathPiece::Verb("reset")`,
		`rest_internal::PathPiece::Verb("cancel")`,
		`rest_internal::DetermineApiVersion("v1", options)`,
		`rest_internal::DetermineApiVersion("v1", *options)`,
		`request.widget(),`,
		`true,`, // PreserveProtoFieldNamesJSON
		`query_params.push_back({"include_deleted", (request.include_deleted() ? "1" : "0")});`,
		`query_params.push_back({"max_items", std::to_string(request.max_items())});`,
		`query_params.push_back({"opt_bool", (request.has_opt_bool() ? (request.opt_bool().value() ? "1" : "0") : "")});`,
		`query_params.push_back({"opt_count", (request.has_opt_count() ? std::to_string(request.opt_count().value()) : "")});`,
		`query_params.push_back({"opt_label", (request.has_opt_label() ? request.opt_label().value() : "")});`,
		`rest_internal::TrimEmptyQueryParameters(std::move(query_params))`,
	} {
		if !strings.Contains(restStubCc, want) {
			t.Errorf("widget_rest_stub.cc missing %q", want)
		}
	}
	// ListOperationsRequest.return_partial_success must be excluded from REST query parameters.
	if strings.Contains(restStubCc, "return_partial_success") {
		t.Error("widget_rest_stub.cc unexpectedly emitted return_partial_success query parameter")
	}

	// Verify sources.cc includes all 6 REST .cc files and all gRPC .cc files.
	sourcesCc := read("internal/widget_sources.cc")
	for _, want := range []string{
		`#include "google/cloud/widget/v1/internal/widget_rest_connection_impl.cc"`,
		`#include "google/cloud/widget/v1/internal/widget_rest_logging_decorator.cc"`,
		`#include "google/cloud/widget/v1/internal/widget_rest_metadata_decorator.cc"`,
		`#include "google/cloud/widget/v1/internal/widget_rest_stub.cc"`,
		`#include "google/cloud/widget/v1/internal/widget_rest_stub_factory.cc"`,
		`#include "google/cloud/widget/v1/widget_rest_connection.cc"`,
		`#include "google/cloud/widget/v1/internal/widget_connection_impl.cc"`,
	} {
		if !strings.Contains(sourcesCc, want) {
			t.Errorf("widget_sources.cc missing %q", want)
		}
	}
}

func TestGenerateRestTransport_ComputeHTTPLROAndMapPagination(t *testing.T) {
	for _, test := range []struct {
		name               string
		opService          string
		wantOpHeader       string
		wantGetReqType     string
		wantDeleteReqType  string
		wantClangFormatOff bool
		wantPathPieces     []string
		wantInfoSetters    []string
	}{
		{
			name:              "ZoneOperations",
			opService:         "ZoneOperations",
			wantOpHeader:      "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
			wantGetReqType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
			wantDeleteReqType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
			wantPathPieces:    []string{`"compute"`, `"projects"`, `request.project()`, `"zones"`, `request.zone()`, `"operations"`, `request.operation()`},
			wantInfoSetters:   []string{"r.set_project(info.project);", "r.set_zone(info.zone);", "r.set_operation(info.operation);"},
		},
		{
			name:              "RegionOperations",
			opService:         "RegionOperations",
			wantOpHeader:      "google/cloud/compute/region_operations/v1/region_operations.pb.h",
			wantGetReqType:    "google::cloud::cpp::compute::region_operations::v1::GetOperationRequest",
			wantDeleteReqType: "google::cloud::cpp::compute::region_operations::v1::DeleteOperationRequest",
			wantPathPieces:    []string{`"compute"`, `"projects"`, `request.project()`, `"regions"`, `request.region()`, `"operations"`, `request.operation()`},
			wantInfoSetters:   []string{"r.set_project(info.project);", "r.set_region(info.region);", "r.set_operation(info.operation);"},
		},
		{
			name:              "GlobalOperations",
			opService:         "GlobalOperations",
			wantOpHeader:      "google/cloud/compute/global_operations/v1/global_operations.pb.h",
			wantGetReqType:    "google::cloud::cpp::compute::global_operations::v1::GetOperationRequest",
			wantDeleteReqType: "google::cloud::cpp::compute::global_operations::v1::DeleteOperationRequest",
			wantPathPieces:    []string{`"compute"`, `"projects"`, `request.project()`, `"global"`, `"operations"`, `request.operation()`},
			wantInfoSetters:   []string{"r.set_project(info.project);", "r.set_operation(info.operation);"},
		},
		{
			name:               "GlobalOrganizationOperations",
			opService:          "GlobalOrganizationOperations",
			wantOpHeader:       "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
			wantGetReqType:     "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
			wantDeleteReqType:  "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
			wantClangFormatOff: true,
			wantPathPieces:     []string{`"compute"`, `"locations"`, `"global"`, `"operations"`, `request.operation()`},
			wantInfoSetters:    []string{"r.set_operation(info.operation);"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			opMsg := api.NewTestMessage("Operation").
				WithPackage("google.cloud.cpp.compute.v1").
				WithSourceFile("google/cloud/compute/v1/internal/common.proto")
			diskMsg := api.NewTestMessage("Disk").
				WithPackage("google.cloud.cpp.compute.v1").
				WithSourceFile("google/cloud/compute/v1/internal/common.proto")
			scopedListMsg := api.NewTestMessage("DisksScopedList").
				WithPackage("google.cloud.cpp.compute.v1").
				WithSourceFile("google/cloud/compute/v1/internal/common.proto")
			itemsMap := api.NewMapBuilder().
				WithID(".google.cloud.cpp.compute.v1.DiskAggregatedList.ItemsEntry").
				WithKey(api.NewTestField("key").WithType(api.TypezString)).
				WithValue(api.NewTestField("value").WithMessageType(scopedListMsg)).
				Build()

			insertReq := api.NewTestMessage("InsertDiskRequest").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
				WithFields(
					api.NewTestField("project").WithType(api.TypezString),
					api.NewTestField("zone").WithType(api.TypezString),
					api.NewTestField("disk_resource").
						WithMessageType(diskMsg).
						WithJSONName("__json_request_body"),
				)
			aggReq := api.NewTestMessage("AggregatedListDisksRequest").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
				WithFields(
					api.NewTestField("project").WithType(api.TypezString),
					api.NewTestField("max_results").WithType(api.TypezUint32),
					api.NewTestField("page_token").WithType(api.TypezString),
				)
			aggResp := api.NewTestMessage("DiskAggregatedList").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
				WithFields(
					api.NewTestField("items").WithMapType(itemsMap).WithNumber(1),
					api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
				)

			insertMethod := api.NewTestMethod("InsertDisk").
				WithInput(insertReq).
				WithOutput(opMsg).
				WithOperationService(test.opService).
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "post",
					Path: "/compute/v1/projects/{project}/zones/{zone}/disks",
					Body: "disk_resource",
				})
			aggMethod := api.NewTestMethod("AggregatedListDisks").
				WithInput(aggReq).
				WithOutput(aggResp).
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "get",
					Path: "/compute/v1/projects/{project}/aggregated/disks",
				})

			svc := api.NewTestService("Disks").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
				WithDefaultHost("compute.googleapis.com").
				WithMethods(insertMethod, aggMethod)

			model := api.NewTestAPI(
				[]*api.Message{opMsg, diskMsg, scopedListMsg, insertReq, aggReq, aggResp},
				nil,
				[]*api.Service{svc},
			)
			outDir := t.TempDir()
			grpcDisabled := false
			svcCfg := &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2023",
				GenerateGrpcTransport: &grpcDisabled,
				GenerateRestTransport: true,
				RetryableStatusCodes:  []string{"kUnavailable"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{
						Service:                    "GlobalOperations",
						IncludeHeader:              "google/cloud/compute/global_operations/v1/global_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::global_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::global_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/projects/{project}/global/operations/{operation}",
					},
					{
						Service:                    "GlobalOrganizationOperations",
						IncludeHeader:              "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/locations/global/operations/{operation}",
					},
					{
						Service:                    "RegionOperations",
						IncludeHeader:              "google/cloud/compute/region_operations/v1/region_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::region_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::region_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/projects/{project}/regions/{region}/operations/{operation}",
					},
					{
						Service:                    "ZoneOperations",
						IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
					},
				},
			}

			if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
				t.Fatal(err)
			}

			connImplCcBytes, err := os.ReadFile(filepath.Join(outDir, "internal/disks_rest_connection_impl.cc"))
			if err != nil {
				t.Fatal(err)
			}
			connImplCc := string(connImplCcBytes)
			for _, want := range append([]string{
				`#include "google/cloud/internal/async_rest_long_running_operation_custom.h"`,
				`#include "google/cloud/internal/rest_lro_helpers.h"`,
				test.wantGetReqType,
				test.wantDeleteReqType,
				`return op.status() == "DONE";`,
				`google::cloud::rest_internal::ParseComputeOperationInfo(operation.self_link());`,
				`std::vector<std::pair<std::string, google::cloud::cpp::compute::v1::DisksScopedList>> result(r.items().size());`,
			}, test.wantInfoSetters...) {
				if !strings.Contains(connImplCc, want) {
					t.Errorf("disks_rest_connection_impl.cc missing %q", want)
				}
			}
			for _, guard := range []string{"// clang-format off", "// clang-format on"} {
				if got := strings.Contains(connImplCc, guard); got != test.wantClangFormatOff {
					t.Errorf("strings.Contains(disks_rest_connection_impl.cc, %q) = %v, want %v", guard, got, test.wantClangFormatOff)
				}
			}

			stubHBytes, err := os.ReadFile(filepath.Join(outDir, "internal/disks_rest_stub.h"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(stubHBytes), test.wantOpHeader) {
				t.Errorf("disks_rest_stub.h missing %q", test.wantOpHeader)
			}

			stubCcBytes, err := os.ReadFile(filepath.Join(outDir, "internal/disks_rest_stub.cc"))
			if err != nil {
				t.Fatal(err)
			}
			stubCc := string(stubCcBytes)
			if !strings.Contains(stubCc, "request.disk_resource(),") {
				t.Error("disks_rest_stub.cc missing __json_request_body field request.disk_resource()")
			}
			for _, piece := range test.wantPathPieces {
				if !strings.Contains(stubCc, piece) {
					t.Errorf("disks_rest_stub.cc missing LRO path piece %q", piece)
				}
			}

			factoryCcBytes, err := os.ReadFile(filepath.Join(outDir, "internal/disks_rest_stub_factory.cc"))
			if err != nil {
				t.Fatal(err)
			}
			factoryCc := string(factoryCcBytes)
			if strings.Contains(factoryCc, "LongrunningEndpointOption") {
				t.Error("Compute HTTP LRO rest_stub_factory.cc should use EndpointOption, not LongrunningEndpointOption")
			}

			sourcesCcBytes, err := os.ReadFile(filepath.Join(outDir, "internal/disks_sources.cc"))
			if err != nil {
				t.Fatal(err)
			}
			sourcesCc := string(sourcesCcBytes)
			if strings.Contains(sourcesCc, "disks_stub.cc") {
				t.Error("REST-only disks_sources.cc should not include gRPC disks_stub.cc")
			}
			if !strings.Contains(sourcesCc, "disks_rest_stub.cc") {
				t.Error("REST-only disks_sources.cc missing disks_rest_stub.cc")
			}
		})
	}
}

func TestGenerateRestTransport_EndpointLocationStyles(t *testing.T) {
	for _, test := range []struct {
		name           string
		style          string
		experimental   bool
		wantHeaderSubs []string
		wantCcSubs     []string
	}{
		{
			name:  "LOCATION_INDEPENDENT",
			style: "LOCATION_INDEPENDENT",
			wantHeaderSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    Options options = {});",
			},
			wantCcSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    Options options) {",
				"WidgetServiceDefaultOptions(\n      std::move(options));",
			},
		},
		{
			name:  "LOCATION_DEPENDENT",
			style: "LOCATION_DEPENDENT",
			wantHeaderSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    std::string const& location, Options options = {});",
			},
			wantCcSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    std::string const& location, Options options) {",
				"WidgetServiceDefaultOptions(\n      location, std::move(options));",
			},
		},
		{
			name:  "LOCATION_DEPENDENT_COMPAT",
			style: "LOCATION_DEPENDENT_COMPAT",
			wantHeaderSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    std::string const& location, Options options = {});",
				"MakeWidgetServiceConnectionRest(\n    Options options = {});",
			},
			wantCcSubs: []string{
				"WidgetServiceDefaultOptions(\n      location, std::move(options));",
				"return MakeWidgetServiceConnectionRest(std::string{}, std::move(options));",
			},
		},
		{
			name:         "LOCATION_OPTIONALLY_DEPENDENT experimental",
			style:        "LOCATION_OPTIONALLY_DEPENDENT",
			experimental: true,
			wantHeaderSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    ExperimentalTag, std::string const& location, Options options = {});",
				"MakeWidgetServiceConnectionRest(\n    ExperimentalTag, Options options = {});",
			},
			wantCcSubs: []string{
				"MakeWidgetServiceConnectionRest(\n    ExperimentalTag, std::string const& location, Options options) {",
				"MakeWidgetServiceConnectionRest(\n    ExperimentalTag, Options options) {",
				"return MakeWidgetServiceConnectionRest(ExperimentalTag{}, std::string{}, std::move(options));",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := buildRestTestModel()
			outDir := t.TempDir()
			grpcDisabled := false
			svcCfg := &config.CppService{
				ServiceProtoPath:      "google/cloud/widget/v1/widget.proto",
				ProductPath:           "google/cloud/widget/v1",
				CopyrightYear:         "2024",
				GenerateGrpcTransport: &grpcDisabled,
				GenerateRestTransport: true,
				EndpointLocationStyle: test.style,
				Experimental:          test.experimental,
				RetryableStatusCodes:  []string{"kUnavailable"},
			}
			if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
				t.Fatal(err)
			}
			hdrBytes, err := os.ReadFile(filepath.Join(outDir, "widget_rest_connection.h"))
			if err != nil {
				t.Fatal(err)
			}
			hdr := string(hdrBytes)
			for _, want := range test.wantHeaderSubs {
				if !strings.Contains(hdr, want) {
					t.Errorf("widget_rest_connection.h missing %q", want)
				}
			}
			ccBytes, err := os.ReadFile(filepath.Join(outDir, "widget_rest_connection.cc"))
			if err != nil {
				t.Fatal(err)
			}
			cc := string(ccBytes)
			for _, want := range test.wantCcSubs {
				if !strings.Contains(cc, want) {
					t.Errorf("widget_rest_connection.cc missing %q", want)
				}
			}
		})
	}
}

func buildRestTestModel() *api.API {
	emptyMsg := api.NewTestMessage("Empty").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/empty.proto")
	boolValMsg := api.NewTestMessage("BoolValue").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/wrappers.proto").
		WithFields(api.NewTestField("value").WithType(api.TypezBool))
	int32ValMsg := api.NewTestMessage("Int32Value").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/wrappers.proto").
		WithFields(api.NewTestField("value").WithType(api.TypezInt32))
	stringValMsg := api.NewTestMessage("StringValue").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/wrappers.proto").
		WithFields(api.NewTestField("value").WithType(api.TypezString))
	lroOpMsg := api.NewTestMessage("Operation").
		WithPackage("google.longrunning").
		WithSourceFile("google/longrunning/operations.proto")
	listOpsReq := api.NewTestMessage("ListOperationsRequest").
		WithPackage("google.longrunning").
		WithSourceFile("google/longrunning/operations.proto").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
			api.NewTestField("filter").WithType(api.TypezString),
			api.NewTestField("page_size").WithType(api.TypezInt32),
			api.NewTestField("page_token").WithType(api.TypezString),
			api.NewTestField("return_partial_success").WithType(api.TypezBool),
		)
	listOpsResp := api.NewTestMessage("ListOperationsResponse").
		WithPackage("google.longrunning").
		WithSourceFile("google/longrunning/operations.proto").
		WithFields(
			api.NewTestField("operations").WithMessageType(lroOpMsg).WithRepeated().WithNumber(1),
			api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
		)

	widgetMsg := api.NewTestMessage("Widget").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(api.NewTestField("name").WithType(api.TypezString))
	metaMsg := api.NewTestMessage("WidgetMetadata").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto")

	getReq := api.NewTestMessage("GetWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
			api.NewTestField("filter").WithType(api.TypezString),
			api.NewTestField("include_deleted").WithType(api.TypezBool),
			api.NewTestField("max_items").WithType(api.TypezInt32),
			api.NewTestField("opt_bool").WithMessageType(boolValMsg),
			api.NewTestField("opt_count").WithMessageType(int32ValMsg),
			api.NewTestField("opt_label").WithMessageType(stringValMsg),
		)
	createReq := api.NewTestMessage("CreateWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("widget_id").WithType(api.TypezString),
			api.NewTestField("widget").WithMessageType(widgetMsg),
		)
	updateReq := api.NewTestMessage("UpdateWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("widget").WithMessageType(widgetMsg),
		)
	resetReq := api.NewTestMessage("ResetWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)
	deleteReq := api.NewTestMessage("DeleteWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)
	listReq := api.NewTestMessage("ListWidgetsRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("page_size").WithType(api.TypezInt32),
			api.NewTestField("page_token").WithType(api.TypezString),
		)
	listResp := api.NewTestMessage("ListWidgetsResponse").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithFields(
			api.NewTestField("widgets").WithMessageType(widgetMsg).WithRepeated().WithNumber(1),
			api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
		)

	getMethod := api.NewTestMethod("GetWidget").
		WithInput(getReq).
		WithOutput(widgetMsg).
		WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/widgets/*}"}).
		WithRawRoutingParameters(
			&api.RawRoutingParameter{Field: "name", PathTemplate: "{project=projects/*}/widgets/*"},
			&api.RawRoutingParameter{Field: "filter"},
		)
	createMethod := api.NewTestMethod("CreateWidget").
		WithInput(createReq).
		WithOutput(lroOpMsg).
		WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{parent=projects/*}/widgets", Body: "widget"}).
		WithOperationInfo(api.NewTestOperationInfo(
			".google.cloud.widget.v1.Widget",
			".google.cloud.widget.v1.WidgetMetadata",
		))
	updateMethod := api.NewTestMethod("UpdateWidget").
		WithInput(updateReq).
		WithOutput(widgetMsg).
		WithRawHTTP(&api.RawHTTPRule{Verb: "patch", Path: "/v1/{widget.name=projects/*/widgets/*}", Body: "widget"})
	resetMethod := api.NewTestMethod("ResetWidget").
		WithInput(resetReq).
		WithOutput(emptyMsg).
		WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{name=projects/*/widgets/*}:reset", Body: "*"})
	deleteMethod := api.NewTestMethod("DeleteWidget").
		WithInput(deleteReq).
		WithOutput(lroOpMsg).
		WithRawHTTP(&api.RawHTTPRule{Verb: "delete", Path: "/v1/{name=projects/*/widgets/*}"}).
		WithOperationInfo(api.NewTestOperationInfo(
			".google.protobuf.Empty",
			".google.cloud.widget.v1.WidgetMetadata",
		))
	listMethod := api.NewTestMethod("ListWidgets").
		WithInput(listReq).
		WithOutput(listResp).
		WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{parent=projects/*}/widgets"})
	streamMethod := api.NewTestMethod("StreamWidgets").
		WithInput(getReq).
		WithOutput(widgetMsg).
		WithServerSideStreaming().
		WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/widgets/*}:stream"})
	listOpsMethod := api.NewTestMethod("ListOperations").
		WithID(".google.longrunning.Operations.ListOperations").
		WithInput(listOpsReq).
		WithOutput(listOpsResp).
		WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*}/operations"})

	svc := api.NewTestService("WidgetService").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithDefaultHost("widget.googleapis.com").
		WithAPIVersion("v1_20250101").
		WithMethods(
			getMethod,
			createMethod,
			updateMethod,
			resetMethod,
			deleteMethod,
			listMethod,
			streamMethod,
			listOpsMethod,
		)

	return api.NewTestAPI(
		[]*api.Message{
			emptyMsg, boolValMsg, int32ValMsg, stringValMsg,
			lroOpMsg, listOpsReq, listOpsResp,
			widgetMsg, metaMsg, getReq, createReq, updateReq, resetReq, deleteReq, listReq, listResp,
		},
		nil,
		[]*api.Service{svc},
	)
}
