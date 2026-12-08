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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestServiceIncludeHelpers(t *testing.T) {
	durationMsg := api.NewTestMessage("Duration").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/duration.proto")
	labelMap := api.NewMapBuilder().
		WithID(".google.cloud.widget.v1.WidgetRequest.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithType(api.TypezString)).
		Build()
	oldField := api.NewTestField("old_field").
		WithType(api.TypezString).
		WithDeprecated(true)
	tokenField := api.NewTestField("page_token").WithType(api.TypezString)
	nextTokenField := api.NewTestField("next_page_token").WithType(api.TypezString)
	itemMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
	itemsField := api.NewTestField("items").
		WithMessageType(itemMsg).
		WithRepeated()
	reqMsg := api.NewTestMessage("WidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithFields(
			api.NewTestField("ttl").WithMessageType(durationMsg),
			api.NewTestField("labels").WithMapType(labelMap),
			oldField,
			tokenField,
			api.NewTestField("page_size").WithType(api.TypezInt32),
		)
	respMsg := api.NewTestMessage("ListWidgetsResponse").
		WithPackage("google.cloud.widget.v1").
		WithFields(itemsField, nextTokenField).
		WithPagination(nextTokenField, itemsField)

	createMethod := api.NewTestMethod("CreateWidget").
		WithInput(reqMsg).
		WithOutput(itemMsg).
		WithRawMethodSignatures("ttl,labels", "old_field").
		WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/widgets"})
	listMethod := api.NewTestMethod("ListWidgets").
		WithInput(reqMsg).
		WithOutput(respMsg).
		WithPagination(tokenField).
		WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/widgets"})
	opType := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	emptyMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf")
	lroMethod := api.NewTestMethod("DeleteWidget").
		WithInput(reqMsg).
		WithOutput(opType).
		WithOperationInfo(api.NewTestOperationInfo(".google.protobuf.Empty", ".google.protobuf.Empty")).
		WithRawHTTP(&api.RawHTTPRule{Verb: "delete", Path: "/v1/{name=widgets/*}"})
	locMixin := api.NewTestMethod("GetLocation").
		WithInput(reqMsg).
		WithOutput(respMsg).
		WithSourceServiceID(".google.cloud.location.Locations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	iamMixin := api.NewTestMethod("GetIamPolicy").
		WithInput(reqMsg).
		WithOutput(respMsg).
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	opsMixin := api.NewTestMethod("GetOperation").
		WithInput(reqMsg).
		WithOutput(opType).
		WithSourceServiceID(".google.longrunning.Operations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)

	t.Run("grpc with mixins, WKT signature, map, pagination, deprecated field, and LRO", func(t *testing.T) {
		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithSourceFile("google/cloud/widget/v1/widget.proto").
			WithMethods(createMethod, listMethod, lroMethod, locMixin, iamMixin, opsMixin)
		model := api.NewTestAPI([]*api.Message{durationMsg, itemMsg, reqMsg, respMsg, opType, emptyMsg}, nil, []*api.Service{svc})
		c := newTestCodec()
		c.ProductPath = "google/cloud/widget/v1"
		c.GenerateRestTransport = true
		if err := c.annotateModel(model); err != nil {
			t.Fatal(err)
		}
		got := svc.Codec().(*serviceAnnotations)

		if diff := cmp.Diff([]string{"google/protobuf/duration.pb.h"}, got.MethodSignatureWKTIncludes()); diff != "" {
			t.Errorf("MethodSignatureWKTIncludes mismatch (-want +got):\n%s", diff)
		}
		if !got.UsesDeprecatedSignatureField() {
			t.Error("UsesDeprecatedSignatureField() = false, want true")
		}
		if !got.HasMessageWithMapField() {
			t.Error("HasMessageWithMapField() = false, want true")
		}
		if !got.HasPaginatedMethod() {
			t.Error("HasPaginatedMethod() = false, want true")
		}
		if got.RestStubLROHeader() != "" {
			t.Errorf("RestStubLROHeader() = %q, want empty when operations mixin is present", got.RestStubLROHeader())
		}
		if got.StubNeedsOperationsGrpcHeader() {
			t.Error("StubNeedsOperationsGrpcHeader() = true, want false when operations mixin is present")
		}
		wantIdempHeaders := []string{
			"google/cloud/location/locations.grpc.pb.h",
			"google/cloud/widget/v1/widget.grpc.pb.h",
			"google/iam/v1/iam_policy.grpc.pb.h",
			"google/longrunning/operations.grpc.pb.h",
		}
		if diff := cmp.Diff(wantIdempHeaders, got.IdempotencyPolicyProtoHeaders()); diff != "" {
			t.Errorf("IdempotencyPolicyProtoHeaders mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("grpc LRO without operations mixin keeps operations header", func(t *testing.T) {
		noMixinLRO := api.NewTestMethod("DeleteWidget").
			WithInput(reqMsg).
			WithOutput(opType).
			WithOperationInfo(api.NewTestOperationInfo(".google.protobuf.Empty", ".google.protobuf.Empty")).
			WithRawHTTP(&api.RawHTTPRule{Verb: "delete", Path: "/v1/{name=widgets/*}"})
		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithSourceFile("google/cloud/widget/v1/widget.proto").
			WithMethods(noMixinLRO)
		model := api.NewTestAPI([]*api.Message{durationMsg, itemMsg, reqMsg, respMsg, opType, emptyMsg}, nil, []*api.Service{svc})
		c := newTestCodec()
		c.ProductPath = "google/cloud/widget/v1"
		if err := c.annotateModel(model); err != nil {
			t.Fatal(err)
		}
		got := svc.Codec().(*serviceAnnotations)

		if want := "google/longrunning/operations.pb.h"; got.RestStubLROHeader() != want {
			t.Errorf("RestStubLROHeader() = %q, want %q", got.RestStubLROHeader(), want)
		}
		if !got.StubNeedsOperationsGrpcHeader() {
			t.Error("StubNeedsOperationsGrpcHeader() = false, want true")
		}
	})

	t.Run("rest-only compute HTTP LRO uses custom LRO headers and excludes grpc sources", func(t *testing.T) {
		zoneOpsMsg := api.NewTestMessage("Operation").
			WithPackage("google.cloud.compute.zone_operations.v1").
			WithSourceFile("google/cloud/compute/zone_operations/v1/zone_operations.proto")
		disksMethod := api.NewTestMethod("Insert").
			WithInput(reqMsg).
			WithOutput(zoneOpsMsg).
			WithOperationService("ZoneOperations").
			WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/compute/v1/projects/{project}/zones/{zone}/disks"})
		svc := api.NewTestService("Disks").
			WithPackage("google.cloud.compute.disks.v1").
			WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
			WithMethods(disksMethod)
		model := api.NewTestAPI([]*api.Message{durationMsg, itemMsg, reqMsg, respMsg, zoneOpsMsg}, nil, []*api.Service{svc})
		c := newTestCodec()
		c.ProductPath = "google/cloud/compute/disks/v1"
		c.GenerateGrpcTransport = false
		c.GenerateRestTransport = true
		c.HTTPOperationServices = map[string]*config.CppHTTPOperationService{
			"ZoneOperations": {
				Service:                    "ZoneOperations",
				IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
				GetOperationRequestType:    "::google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
				CancelOperationRequestType: "::google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
				OperationPathTemplate:      "/compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
			},
		}
		if err := c.annotateModel(model); err != nil {
			t.Fatal(err)
		}
		got := svc.Codec().(*serviceAnnotations)

		wantRestStubLRO := "google/cloud/compute/zone_operations/v1/zone_operations.pb.h"
		if got.RestStubLROHeader() != wantRestStubLRO {
			t.Errorf("RestStubLROHeader() = %q, want %q", got.RestStubLROHeader(), wantRestStubLRO)
		}
		wantSources := []string{
			"google/cloud/compute/disks/v1/disks_client.cc",
			"google/cloud/compute/disks/v1/disks_connection.cc",
			"google/cloud/compute/disks/v1/disks_connection_idempotency_policy.cc",
			"google/cloud/compute/disks/v1/disks_rest_connection.cc",
			"google/cloud/compute/disks/v1/internal/disks_option_defaults.cc",
			"google/cloud/compute/disks/v1/internal/disks_rest_connection_impl.cc",
			"google/cloud/compute/disks/v1/internal/disks_rest_logging_decorator.cc",
			"google/cloud/compute/disks/v1/internal/disks_rest_metadata_decorator.cc",
			"google/cloud/compute/disks/v1/internal/disks_rest_stub.cc",
			"google/cloud/compute/disks/v1/internal/disks_rest_stub_factory.cc",
			"google/cloud/compute/disks/v1/internal/disks_tracing_connection.cc",
		}
		if diff := cmp.Diff(wantSources, got.SourcesIncludes()); diff != "" {
			t.Errorf("SourcesIncludes mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestMixinHeaderPaths(t *testing.T) {
	loc := api.NewTestMethod("GetLocation").
		WithSourceServiceID(".google.cloud.location.Locations").
		WithSourceFile("google/custom/location/locations.proto")
	iam := api.NewTestMethod("GetIamPolicy").WithSourceServiceID(".google.iam.v1.IAMPolicy")
	ops := api.NewTestMethod("GetOperation").WithSourceServiceID(".google.longrunning.Operations")
	unknown := api.NewTestMethod("Other").WithSourceServiceID(".google.other.Unknown")

	got := mixinHeaderPaths([]*api.Method{nil, loc, iam, loc, unknown, ops}, true)
	want := []string{
		"google/custom/location/locations.grpc.pb.h",
		"google/iam/v1/iam_policy.grpc.pb.h",
		"google/longrunning/operations.grpc.pb.h",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
