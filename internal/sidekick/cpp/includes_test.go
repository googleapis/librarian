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
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestBuildClientCcIncludes(t *testing.T) {
	got := buildClientCcIncludes(
		true,
		"google/cloud/bigtable/admin/bigtable_table_admin_client.h",
		"google/cloud/bigtable/options.h",
		true,
		"google/cloud/bigtable/admin/bigtable_table_admin_options.h",
	)
	want := []includeEntry{
		{Path: "google/cloud/internal/disable_deprecation_warnings.inc"},
		{Path: "google/cloud/bigtable/admin/bigtable_table_admin_client.h"},
		{Path: "google/cloud/bigtable/options.h"},
		{Path: "memory", IsSystem: true},
		{Path: "google/cloud/bigtable/admin/bigtable_table_admin_options.h"},
		{Path: "thread", IsSystem: true},
		{Path: "utility", IsSystem: true},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestBuildServiceIncludes(t *testing.T) {
	durationMsg := api.NewTestMessage("Duration").WithPackage("google.protobuf")
	labelMap := api.NewMapBuilder().
		WithID(".google.cloud.widget.v1.WidgetRequest.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithType(api.TypezString)).
		Build()
	reqMsg := api.NewTestMessage("WidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithFields(
			api.NewTestField("ttl").WithMessageType(durationMsg),
			api.NewTestField("labels").WithMapType(labelMap),
		)
	respMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
	nativeMethod := api.NewTestMethod("CreateWidget").
		WithInput(reqMsg).
		WithOutput(respMsg).
		WithRawMethodSignatures("ttl,labels")
	locMixin := api.NewTestMethod("GetLocation").
		WithSourceServiceID(".google.cloud.location.Locations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	iamMixin := api.NewTestMethod("GetIamPolicy").
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)

	t.Run("grpc with mixins, WKT signature, map, IAM, streaming, and operation context", func(t *testing.T) {
		c := newTestCodec()
		c.ProductPath = "google/cloud/widget/v1"
		c.AdditionalProtoFiles = []string{"google/cloud/widget/v1/extra.proto"}
		c.Experimental = true
		c.ExperimentalOperationContext = true
		c.DisableOpenTelemetryTracing = true
		c.GenerateRestTransport = true
		c.GenerateRoundRobinDecorator = true
		c.OmitStreamingUpdater = true

		got := buildServiceIncludes(serviceIncludeInput{
			codec:                  c,
			prefix:                 "widget",
			protoFile:              "google/cloud/widget/v1/widget.proto",
			methods:                []*api.Method{nativeMethod},
			mixinMethods:           []*api.Method{locMixin, iamMixin},
			asyncMethods:           []*api.Method{nativeMethod},
			lroIncludeHeader:       "google/longrunning/operations.pb.h",
			hasLocationParam:       true,
			hasLongrunning:         true,
			hasGRPCLongrunning:     true,
			hasPaginated:           true,
			hasRequestID:           true,
			hasAsync:               true,
			hasStreamingRead:       true,
			hasStreamingWrite:      true,
			hasBidirStreaming:      true,
			hasAsyncStreamingRead:  true,
			hasAsyncStreamingWrite: true,
			hasExplicitRouting:     true,
			hasIAM:                 true,
		})

		wantClientHeader := includeSet{
			Local: []string{
				"google/cloud/experimental_tag.h",
				"google/cloud/future.h",
				"google/cloud/internal/make_status.h",
				"google/cloud/no_await_tag.h",
				"google/cloud/options.h",
				"google/cloud/polling_policy.h",
				"google/cloud/status_or.h",
				"google/cloud/version.h",
				"google/cloud/widget/v1/widget_connection.h",
				"google/cloud/iam_updater.h",
				"google/protobuf/duration.pb.h",
				"google/longrunning/operations.grpc.pb.h",
			},
			System: []string{"map", "memory", "string"},
		}
		if diff := cmp.Diff(wantClientHeader, got.ClientHeaderIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		wantStubFactoryCc := includeSet{
			Local: []string{
				"google/cloud/widget/v1/internal/widget_stub_factory.h",
				"google/cloud/common_options.h",
				"google/cloud/grpc_options.h",
				"google/cloud/internal/algorithm.h",
				"google/cloud/internal/opentelemetry.h",
				"google/cloud/log.h",
				"google/cloud/options.h",
				"google/cloud/widget/v1/internal/widget_auth_decorator.h",
				"google/cloud/widget/v1/internal/widget_logging_decorator.h",
				"google/cloud/widget/v1/internal/widget_metadata_decorator.h",
				"google/cloud/widget/v1/internal/widget_stub.h",
				"google/cloud/widget/v1/internal/widget_tracing_stub.h",
				"google/cloud/location/locations.grpc.pb.h",
				"google/cloud/widget/v1/widget.grpc.pb.h",
				"google/iam/v1/iam_policy.grpc.pb.h",
			},
			System: []string{"memory", "utility"},
		}
		if diff := cmp.Diff(wantStubFactoryCc, got.StubFactoryCcIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		wantOptionDefaultsCc := includeSet{
			Local: []string{
				"google/cloud/widget/v1/internal/widget_option_defaults.h",
				"google/cloud/internal/populate_common_options.h",
				"google/cloud/internal/populate_grpc_options.h",
				"google/cloud/widget/v1/widget_connection.h",
				"google/cloud/widget/v1/widget_options.h",
				"absl/strings/str_cat.h",
				"google/cloud/opentelemetry_options.h",
			},
			System: []string{"memory", "utility"},
		}
		if diff := cmp.Diff(wantOptionDefaultsCc, got.OptionDefaultsCcIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		wantTracingStubHeader := includeSet{
			Local: []string{
				"google/cloud/internal/opentelemetry.h",
				"google/cloud/internal/trace_propagator.h",
				"google/cloud/options.h",
				"google/cloud/version.h",
				"google/cloud/widget/v1/internal/widget_stub.h",
			},
			System: []string{"functional", "memory"},
		}
		if diff := cmp.Diff(wantTracingStubHeader, got.TracingStubHeaderIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("rest-only compute HTTP LRO uses custom LRO headers and excludes grpc sources", func(t *testing.T) {
		c := newTestCodec()
		c.ProductPath = "google/cloud/compute/disks/v1"
		c.GenerateGrpcTransport = false
		c.GenerateRestTransport = true

		got := buildServiceIncludes(serviceIncludeInput{
			codec:            c,
			prefix:           "disks",
			protoFile:        "google/cloud/compute/disks/v1/disks.proto",
			lroIncludeHeader: "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
			hasLongrunning:   true,
			hasLocationParam: true,
		})

		wantClientHeader := includeSet{
			Local: []string{
				"google/cloud/compute/disks/v1/disks_rest_connection.h",
				"google/cloud/future.h",
				"google/cloud/no_await_tag.h",
				"google/cloud/options.h",
				"google/cloud/polling_policy.h",
				"google/cloud/status_or.h",
				"google/cloud/version.h",
			},
			System: []string{"memory", "string"},
		}
		if diff := cmp.Diff(wantClientHeader, got.ClientHeaderIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		wantRestConnImplCc := includeSet{
			Local: []string{
				"google/cloud/compute/disks/v1/internal/disks_rest_connection_impl.h",
				"google/cloud/common_options.h",
				"google/cloud/compute/disks/v1/internal/disks_rest_stub_factory.h",
				"google/cloud/credentials.h",
				"google/cloud/internal/async_rest_long_running_operation_custom.h",
				"google/cloud/internal/extract_long_running_result.h",
				"google/cloud/internal/rest_lro_helpers.h",
				"google/cloud/internal/rest_retry_loop.h",
				"google/cloud/rest_options.h",
			},
			System: []string{"memory", "utility"},
		}
		if diff := cmp.Diff(wantRestConnImplCc, got.RestConnectionImplCcIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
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
		if diff := cmp.Diff(wantSources, got.SourcesIncludes); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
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

func TestSortedIncludes(t *testing.T) {
	gotHeader := sortedHeaderIncludes(
		[]string{"b.h", "", "a.h"},
		[]string{"d.h", "c.h"},
	)
	wantHeader := []string{"a.h", "b.h", "c.h", "d.h"}
	if diff := cmp.Diff(wantHeader, gotHeader); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	gotCc := sortedCcIncludes("z.h", []string{"b.h", "", "a.h"})
	wantCc := []string{"z.h", "a.h", "b.h"}
	if diff := cmp.Diff(wantCc, gotCc); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
