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

func TestGenerate_OptionsAndPolicies(t *testing.T) {
	newFixture := func(includeLRO bool) *api.API {
		itemMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
		listReq := api.NewTestMessage("ListWidgetsRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("page_size").WithType(api.TypezInt32),
				api.NewTestField("page_token").WithType(api.TypezString),
				api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
			)
		listResp := api.NewTestMessage("ListWidgetsResponse").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("widgets").WithMessageType(itemMsg).WithRepeated().WithNumber(1),
				api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
			)
		createReq := api.NewTestMessage("CreateWidgetRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
			)
		opMsg := api.NewTestMessage("Operation").WithPackage("google.longrunning")
		setIamReq := api.NewTestMessage("SetIamPolicyRequest").WithPackage("google.iam.v1")
		policyMsg := api.NewTestMessage("Policy").WithPackage("google.iam.v1")
		streamReq := api.NewTestMessage("WatchWidgetsRequest").WithPackage("google.cloud.widget.v1")

		listMethod := api.NewTestMethod("ListWidgets").
			WithInput(listReq).
			WithOutput(listResp).
			WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{parent=projects/*}/widgets"}).
			WithConfiguredAutoPopulatedFieldNames("request_id")
		setIamMethod := api.NewTestMethod("SetIamPolicy").
			WithInput(setIamReq).
			WithOutput(policyMsg)
		streamMethod := api.NewTestMethod("WatchWidgets").
			WithInput(streamReq).
			WithOutput(itemMsg).
			WithServerSideStreaming()

		methods := []*api.Method{listMethod, setIamMethod, streamMethod}
		if includeLRO {
			createMethod := api.NewTestMethod("CreateWidget").
				WithInput(createReq).
				WithOutput(opMsg).
				WithOperationInfo(api.NewOperationInfoBuilder().
					WithResponseTypeID(".google.cloud.widget.v1.Widget").
					WithMetadataTypeID(".google.cloud.widget.v1.Widget").
					Build()).
				WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{parent=projects/*}/widgets"}).
				WithConfiguredAutoPopulatedFieldNames("request_id")
			methods = append(methods, createMethod)
		}
		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithDefaultHost("widget.googleapis.com").
			WithMethods(methods...)
		return api.NewTestAPI(
			[]*api.Message{itemMsg, listReq, listResp, createReq, opMsg, setIamReq, policyMsg, streamReq},
			nil,
			[]*api.Service{svc},
		)
	}

	for _, test := range []struct {
		name           string
		svcCfg         *config.CppService
		includeLRO     bool
		relPath        string
		wantSubstrings []string
	}{
		{
			name: "options header includes polling policy when service has LRO",
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
				ProductPath:          "google/cloud/widget/v1",
				CopyrightYear:        "2026",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			includeLRO: true,
			relPath:    "widget_options.h",
			wantSubstrings: []string{
				"struct WidgetServicePollingPolicyOption {",
				"WidgetServicePollingPolicyOption,",
				"@ingroup google-cloud-widget-options",
			},
		},
		{
			name: "options header omits polling policy without LRO",
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
				ProductPath:          "google/cloud/widget/v1",
				CopyrightYear:        "2026",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			includeLRO: false,
			relPath:    "widget_options.h",
			wantSubstrings: []string{
				"using WidgetServicePolicyOptionList =",
				"OptionList<WidgetServiceRetryPolicyOption,",
			},
		},
		{
			name: "option defaults location dependent and disable tracing",
			svcCfg: &config.CppService{
				ServiceProtoPath:            "google/cloud/widget/v1/widget.proto",
				ProductPath:                 "google/cloud/widget/v1",
				CopyrightYear:               "2026",
				EndpointLocationStyle:       endpointLocationDependent,
				DisableOpenTelemetryTracing: true,
				RetryableStatusCodes:        []string{"kUnavailable"},
			},
			includeLRO: true,
			relPath:    "internal/widget_option_defaults.cc",
			wantSubstrings: []string{
				`#include "absl/strings/str_cat.h"`,
				`#include "google/cloud/opentelemetry_options.h"`,
				`Options WidgetServiceDefaultOptions(std::string const& location, Options options)`,
				`absl::StrCat(location, "-", "widget.googleapis.com")`,
				`options.set<OpenTelemetryTracingOption>(false);`,
			},
		},
		{
			name: "option defaults location dependent compat",
			svcCfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/widget/v1/widget.proto",
				ProductPath:           "google/cloud/widget/v1",
				CopyrightYear:         "2026",
				EndpointLocationStyle: endpointLocationDependentCompat,
				RetryableStatusCodes:  []string{"kUnavailable"},
			},
			includeLRO: false,
			relPath:    "internal/widget_option_defaults.cc",
			wantSubstrings: []string{
				`absl::StrCat(location, location.empty() ? "" : "-", "widget.googleapis.com")`,
			},
		},
		{
			name: "retry traits combines service-qualified and bare codes",
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
				ProductPath:          "google/cloud/widget/v1",
				CopyrightYear:        "2026",
				RetryableStatusCodes: []string{"kUnavailable", "WidgetService.kInternal", "Other.kAborted"},
			},
			includeLRO: false,
			relPath:    "internal/widget_retry_traits.h",
			wantSubstrings: []string{
				"return status.code() != StatusCode::kOk && status.code() != StatusCode::kInternal && status.code() != StatusCode::kUnavailable;",
			},
		},
		{
			name: "idempotency policy handles SetIamPolicy, request_id, paginated, and skips streaming",
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
				ProductPath:          "google/cloud/widget/v1",
				CopyrightYear:        "2026",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			includeLRO: true,
			relPath:    "widget_connection_idempotency_policy.cc",
			wantSubstrings: []string{
				"Idempotency WidgetServiceConnectionIdempotencyPolicy::ListWidgets(google::cloud::widget::v1::ListWidgetsRequest request) { // NOLINT",
				"if (!request.request_id().empty()) return Idempotency::kIdempotent;",
				"Idempotency WidgetServiceConnectionIdempotencyPolicy::CreateWidget(google::cloud::widget::v1::CreateWidgetRequest const& request) {",
				"return request.policy().etag().empty() ? Idempotency::kNonIdempotent",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model := newFixture(test.includeLRO)
			if err := Generate(t.Context(), model, outDir, nil, test.svcCfg); err != nil {
				t.Fatal(err)
			}
			gotBytes, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(test.relPath)))
			if err != nil {
				t.Fatal(err)
			}
			got := string(gotBytes)
			for _, sub := range test.wantSubstrings {
				if !strings.Contains(got, sub) {
					t.Errorf("file %q missing expected substring %q:\n%s", test.relPath, sub, got)
				}
			}
			if strings.Contains(got, "WatchWidgets") {
				t.Errorf("file %q unexpectedly contains streaming method WatchWidgets", test.relPath)
			}
		})
	}
}

func TestGenerate_GrpcStubs(t *testing.T) {
	newStubFixture := func() *api.API {
		reqMsg := api.NewTestMessage("WidgetRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("name").WithType(api.TypezString),
				api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
			)
		respMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
		emptyMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf")
		opMsg := api.NewTestMessage("Operation").WithPackage("google.longrunning")
		locReq := api.NewTestMessage("GetLocationRequest").WithPackage("google.cloud.location")
		locResp := api.NewTestMessage("Location").WithPackage("google.cloud.location")
		listOpsReq := api.NewTestMessage("ListOperationsRequest").WithPackage("google.longrunning").
			WithFields(api.NewTestField("name").WithType(api.TypezString))
		listOpsResp := api.NewTestMessage("ListOperationsResponse").WithPackage("google.longrunning")
		waitOpReq := api.NewTestMessage("WaitOperationRequest").WithPackage("google.longrunning").
			WithFields(api.NewTestField("name").WithType(api.TypezString))

		unaryMethod := api.NewTestMethod("GetWidget").
			WithInput(reqMsg).
			WithOutput(respMsg).
			WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/widgets/*}"}).
			WithConfiguredAutoPopulatedFieldNames("request_id")
		emptyMethod := api.NewTestMethod("DeleteWidget").
			WithInput(reqMsg).
			WithOutput(emptyMsg).
			WithRawRoutingParameters(&api.RawRoutingParameter{Field: "name", PathTemplate: "{widget=projects/*/widgets/*}"})
		lroMethod := api.NewTestMethod("CreateWidget").
			WithInput(reqMsg).
			WithOutput(opMsg).
			WithOperationInfo(api.NewOperationInfoBuilder().
				WithResponseTypeID(".google.cloud.widget.v1.Widget").
				WithMetadataTypeID(".google.cloud.widget.v1.Widget").
				Build())
		readStream := api.NewTestMethod("ReadWidgets").
			WithInput(reqMsg).
			WithOutput(respMsg).
			WithServerSideStreaming()
		writeStream := api.NewTestMethod("WriteWidgets").
			WithInput(reqMsg).
			WithOutput(respMsg).
			WithClientSideStreaming()
		bidiStream := api.NewTestMethod("ChatWidgets").
			WithInput(reqMsg).
			WithOutput(respMsg).
			WithBidiStreaming()
		locMixin := api.NewTestMethod("GetLocation").
			WithInput(locReq).
			WithOutput(locResp).
			WithSourceServiceID(".google.cloud.location.Locations").
			WithMixinFromHTTPRules(true).
			WithMixinInServiceConfigAPIs(true).
			WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/locations/*}"}).
			WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/locations/*}"})
		listOpsMixin := api.NewTestMethod("ListOperations").
			WithInput(listOpsReq).
			WithOutput(listOpsResp).
			WithSourceServiceID(".google.longrunning.Operations").
			WithMixinFromHTTPRules(true).
			WithMixinInServiceConfigAPIs(true).
			WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/operations"}).
			WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=operations}"})
		waitOpMixin := api.NewTestMethod("WaitOperation").
			WithInput(waitOpReq).
			WithOutput(opMsg).
			WithSourceServiceID(".google.longrunning.Operations").
			WithMixinFromHTTPRules(true).
			WithMixinInServiceConfigAPIs(true).
			WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{name=projects/*/operations/*}:wait", Body: "*"}).
			WithProtoRawHTTP(nil)
		undeclaredOpMixin := api.NewTestMethod("CancelOperation").
			WithInput(waitOpReq).
			WithOutput(emptyMsg).
			WithSourceServiceID(".google.longrunning.Operations").
			WithMixinFromHTTPRules(true).
			WithMixinInServiceConfigAPIs(false).
			WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{name=projects/*/operations/*}:cancel"})

		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithAPIVersion("v1_20260101").
			WithMethods(unaryMethod, emptyMethod, lroMethod, readStream, writeStream, bidiStream, locMixin, listOpsMixin, waitOpMixin, undeclaredOpMixin)
		return api.NewTestAPI(
			[]*api.Message{reqMsg, respMsg, emptyMsg, opMsg, locReq, locResp, listOpsReq, listOpsResp, waitOpReq},
			nil,
			[]*api.Service{svc},
		)
	}

	outDir := t.TempDir()
	svcCfg := &config.CppService{
		ServiceProtoPath:             "google/cloud/widget/v1/widget.proto",
		ProductPath:                  "google/cloud/widget/v1",
		CopyrightYear:                "2026",
		GenAsyncRPCs:                 []string{"GetWidget", "DeleteWidget", "ReadWidgets", "WriteWidgets"},
		GenerateRoundRobinDecorator:  true,
		ExperimentalOperationContext: true,
		RetryableStatusCodes:         []string{"kUnavailable"},
	}
	if err := Generate(t.Context(), newStubFixture(), outDir, nil, svcCfg); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		relPath        string
		wantSubstrings []string
		wantAbsent     []string
	}{
		{
			relPath: "internal/widget_stub.h",
			wantSubstrings: []string{
				`#include "google/cloud/widget/v1/internal/operation_context.h"`,
				`std::unique_ptr<google::cloud::location::Locations::StubInterface> locations_stub_`,
				`std::unique_ptr<google::longrunning::Operations::StubInterface> operations_stub_`,
				`widget_v1_internal::OperationContext& operation_context`,
			},
		},
		{
			relPath: "internal/widget_stub.cc",
			wantSubstrings: []string{
				`locations_stub_->GetLocation(&context, request, &response)`,
				`operations_stub_->AsyncGetOperation(context, request, cq)`,
				`MakeStreamingReadWriteRpc<`,
				`MakeStreamingReadRpc<`,
				`MakeStreamingWriteRpc<`,
			},
		},
		{
			relPath: "internal/widget_stub_factory.cc",
			wantSubstrings: []string{
				`auto service_locations_stub = google::cloud::location::Locations::NewStub(channel);`,
				`google::longrunning::Operations::NewStub(channel));`,
				`MakeWidgetServiceTracingStub(std::move(stub))`,
			},
		},
		{
			relPath: "internal/widget_auth_decorator.cc",
			wantSubstrings: []string{
				`AsyncStreamingReadWriteRpcAuth<`,
				`AsyncStreamingReadRpcAuth<`,
				`AsyncStreamingWriteRpcAuth<`,
				`auth_->AsyncConfigureContext(std::move(context))`,
			},
		},
		{
			relPath: "internal/widget_logging_decorator.cc",
			wantSubstrings: []string{
				`stream_logging_(components.find("rpc-streams") != components.end())`,
				`AsyncStreamingReadWriteRpcLogging<`,
				`StreamingReadRpcLogging<`,
				`StreamingWriteRpcLogging<`,
			},
		},
		{
			relPath: "internal/widget_metadata_decorator.cc",
			wantSubstrings: []string{
				`context.AddMetadata("x-goog-api-version", "v1_20260101");`,
				`widget_matcher->AppendParam(request, params);`,
				`absl::StrCat("name=", internal::UrlEncode(request.name()))`,
				`WidgetServiceMetadata::ListOperations(`,
				`SetMetadata(context, options, absl::StrCat());`,
				`WidgetServiceMetadata::WaitOperation(`,
				`SetMetadata(context, options);`,
			},
			wantAbsent: []string{
				`WidgetServiceMetadata::CancelOperation(`,
			},
		},
		{
			relPath: "internal/widget_tracing_stub.cc",
			wantSubstrings: []string{
				`span->SetAttribute("gl-cpp.request_id", request.request_id());`,
				`op_ctx_fn_(*span, operation_context);`,
				`op_ctx_fn_(*span, *operation_context);`,
				`internal::MakeSpanGrpc("google.longrunning.Operations", "GetOperation")`,
			},
		},
		{
			relPath: "internal/widget_round_robin_decorator.cc",
			wantSubstrings: []string{
				`return Child()->GetWidget(context, options, request, operation_context);`,
				`return Child()->AsyncGetOperation(`,
				`if (++current_ == children_.size()) current_ = 0;`,
			},
		},
	} {
		t.Run(test.relPath, func(t *testing.T) {
			gotBytes, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(test.relPath)))
			if err != nil {
				t.Fatal(err)
			}
			got := string(gotBytes)
			for _, sub := range test.wantSubstrings {
				if !strings.Contains(got, sub) {
					t.Errorf("file %q missing expected substring %q:\n%s", test.relPath, sub, got)
				}
			}
			for _, sub := range test.wantAbsent {
				if strings.Contains(got, sub) {
					t.Errorf("file %q unexpectedly contains substring %q:\n%s", test.relPath, sub, got)
				}
			}
		})
	}
}
