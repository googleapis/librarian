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
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerate_Gating(t *testing.T) {
	for _, test := range []struct {
		name      string
		svcCfg    *config.CppService
		services  []*api.Service
		wantFiles []string
	}{
		{
			name: "all 43 files enabled",
			svcCfg: &config.CppService{
				ServiceProtoPath:            "google/cloud/secretmanager/v1/service.proto",
				ProductPath:                 "google/cloud/secretmanager/v1",
				CopyrightYear:               "2021",
				GenerateRestTransport:       true,
				GenerateRoundRobinDecorator: true,
				RetryableStatusCodes:        []string{"kUnavailable"},
			},
			services: []*api.Service{
				api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1"),
			},
			wantFiles: []string{
				"internal/secret_manager_auth_decorator.cc",
				"internal/secret_manager_auth_decorator.h",
				"internal/secret_manager_connection_impl.cc",
				"internal/secret_manager_connection_impl.h",
				"internal/secret_manager_logging_decorator.cc",
				"internal/secret_manager_logging_decorator.h",
				"internal/secret_manager_metadata_decorator.cc",
				"internal/secret_manager_metadata_decorator.h",
				"internal/secret_manager_option_defaults.cc",
				"internal/secret_manager_option_defaults.h",
				"internal/secret_manager_rest_connection_impl.cc",
				"internal/secret_manager_rest_connection_impl.h",
				"internal/secret_manager_rest_logging_decorator.cc",
				"internal/secret_manager_rest_logging_decorator.h",
				"internal/secret_manager_rest_metadata_decorator.cc",
				"internal/secret_manager_rest_metadata_decorator.h",
				"internal/secret_manager_rest_stub.cc",
				"internal/secret_manager_rest_stub.h",
				"internal/secret_manager_rest_stub_factory.cc",
				"internal/secret_manager_rest_stub_factory.h",
				"internal/secret_manager_retry_traits.h",
				"internal/secret_manager_round_robin_decorator.cc",
				"internal/secret_manager_round_robin_decorator.h",
				"internal/secret_manager_sources.cc",
				"internal/secret_manager_stub.cc",
				"internal/secret_manager_stub.h",
				"internal/secret_manager_stub_factory.cc",
				"internal/secret_manager_stub_factory.h",
				"internal/secret_manager_tracing_connection.cc",
				"internal/secret_manager_tracing_connection.h",
				"internal/secret_manager_tracing_stub.cc",
				"internal/secret_manager_tracing_stub.h",
				"mocks/mock_secret_manager_connection.h",
				"samples/secret_manager_client_samples.cc",
				"secret_manager_client.cc",
				"secret_manager_client.h",
				"secret_manager_connection.cc",
				"secret_manager_connection.h",
				"secret_manager_connection_idempotency_policy.cc",
				"secret_manager_connection_idempotency_policy.h",
				"secret_manager_options.h",
				"secret_manager_rest_connection.cc",
				"secret_manager_rest_connection.h",
			},
		},
		{
			name: "rest only without retry traits",
			svcCfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2023",
				GenerateGrpcTransport: new(false),
				GenerateRestTransport: true,
			},
			services: []*api.Service{
				api.NewTestService("Disks").WithPackage("google.cloud.cpp.compute.disks.v1"),
			},
			wantFiles: []string{
				"disks_client.cc",
				"disks_client.h",
				"disks_connection.cc",
				"disks_connection.h",
				"disks_connection_idempotency_policy.cc",
				"disks_connection_idempotency_policy.h",
				"disks_options.h",
				"disks_rest_connection.cc",
				"disks_rest_connection.h",
				"internal/disks_option_defaults.cc",
				"internal/disks_option_defaults.h",
				"internal/disks_rest_connection_impl.cc",
				"internal/disks_rest_connection_impl.h",
				"internal/disks_rest_logging_decorator.cc",
				"internal/disks_rest_logging_decorator.h",
				"internal/disks_rest_metadata_decorator.cc",
				"internal/disks_rest_metadata_decorator.h",
				"internal/disks_rest_stub.cc",
				"internal/disks_rest_stub.h",
				"internal/disks_rest_stub_factory.cc",
				"internal/disks_rest_stub_factory.h",
				"internal/disks_sources.cc",
				"internal/disks_tracing_connection.cc",
				"internal/disks_tracing_connection.h",
				"mocks/mock_disks_connection.h",
				"samples/disks_client_samples.cc",
			},
		},
		{
			name: "omit client connection and stub factory",
			svcCfg: &config.CppService{
				ServiceProtoPath: "google/storage/v2/storage.proto",
				ProductPath:      "google/cloud/storage",
				CopyrightYear:    "2022",
				OmitClient:       true,
				OmitConnection:   true,
				OmitStubFactory:  true,
			},
			services: []*api.Service{
				api.NewTestService("Storage").WithPackage("google.storage.v2"),
			},
			wantFiles: []string{
				"internal/storage_auth_decorator.cc",
				"internal/storage_auth_decorator.h",
				"internal/storage_logging_decorator.cc",
				"internal/storage_logging_decorator.h",
				"internal/storage_metadata_decorator.cc",
				"internal/storage_metadata_decorator.h",
				"internal/storage_stub.cc",
				"internal/storage_stub.h",
				"internal/storage_tracing_stub.cc",
				"internal/storage_tracing_stub.h",
			},
		},
		{
			name: "omitted service produces no files",
			svcCfg: &config.CppService{
				ServiceProtoPath: "google/cloud/test/v1/test.proto",
				ProductPath:      "google/cloud/test/v1",
				CopyrightYear:    "2026",
				OmittedServices:  []string{"SkippedService"},
			},
			services: []*api.Service{
				api.NewTestService("SkippedService").WithPackage("google.cloud.test.v1"),
			},
			wantFiles: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model := api.NewTestAPI(nil, nil, test.services)
			if err := Generate(t.Context(), model, outDir, nil, test.svcCfg); err != nil {
				t.Fatal(err)
			}
			gotFiles := collectFiles(t, outDir)
			if diff := cmp.Diff(test.wantFiles, gotFiles); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerate_Content(t *testing.T) {
	outDir := t.TempDir()
	svc := api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1")
	model := api.NewTestAPI(nil, nil, []*api.Service{svc})
	svcCfg := &config.CppService{
		ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
		ProductPath:      "google/cloud/secretmanager/v1",
		CopyrightYear:    "2021",
	}
	if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
		t.Fatal(err)
	}

	wantLicense2021 := expectedLicenseHeader("2021", "google/cloud/secretmanager/v1/service.proto")
	wantLicense2024 := expectedLicenseHeader("2024", "google/cloud/secretmanager/v1/service.proto")

	for _, test := range []struct {
		name    string
		relPath string
		want    string
	}{
		{
			name:    "header file has license banner and header guards",
			relPath: "secret_manager_client.h",
			want: wantLicense2021 + "\n" +
				"#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n" +
				"#define GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n\n" +
				"#include \"google/cloud/future.h\"\n" +
				"#include \"google/cloud/options.h\"\n" +
				"#include \"google/cloud/polling_policy.h\"\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_connection.h\"\n" +
				"#include \"google/cloud/status_or.h\"\n" +
				"#include \"google/cloud/version.h\"\n" +
				"#include <memory>\n" +
				"#include <string>\n\n" +
				"namespace google {\n" +
				"namespace cloud {\n" +
				"namespace secretmanager_v1 {\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_BEGIN\n\n" +
				"///\n" +
				"/// SecretManagerServiceClient\n" +
				"///\n" +
				"/// @par Equality\n" +
				"///\n" +
				"/// Instances of this class created via copy-construction or copy-assignment\n" +
				"/// always compare equal. Instances created with equal\n" +
				"/// `std::shared_ptr<*Connection>` objects compare equal. Objects that compare\n" +
				"/// equal share the same underlying resources.\n" +
				"///\n" +
				"/// @par Performance\n" +
				"///\n" +
				"/// Creating a new instance of this class is a relatively expensive operation,\n" +
				"/// new objects establish new connections to the service. In contrast,\n" +
				"/// copy-construction, move-construction, and the corresponding assignment\n" +
				"/// operations are relatively efficient as the copies share all underlying\n" +
				"/// resources.\n" +
				"///\n" +
				"/// @par Thread Safety\n" +
				"///\n" +
				"/// Concurrent access to different instances of this class, even if they compare\n" +
				"/// equal, is guaranteed to work. Two or more threads operating on the same\n" +
				"/// instance of this class is not guaranteed to work. Since copy-construction\n" +
				"/// and move-construction is a relatively efficient operation, consider using\n" +
				"/// such a copy when using this class from multiple threads.\n" +
				"///\n" +
				"class SecretManagerServiceClient {\n" +
				" public:\n" +
				"  explicit SecretManagerServiceClient(std::shared_ptr<SecretManagerServiceConnection> connection, Options opts = {});\n" +
				"  ~SecretManagerServiceClient();\n\n" +
				"  ///@{\n" +
				"  /// @name Copy and move support\n" +
				"  SecretManagerServiceClient(SecretManagerServiceClient const&) = default;\n" +
				"  SecretManagerServiceClient& operator=(SecretManagerServiceClient const&) = default;\n" +
				"  SecretManagerServiceClient(SecretManagerServiceClient&&) = default;\n" +
				"  SecretManagerServiceClient& operator=(SecretManagerServiceClient&&) = default;\n" +
				"  ///@}\n\n" +
				"  ///@{\n" +
				"  /// @name Equality\n" +
				"  friend bool operator==(SecretManagerServiceClient const& a, SecretManagerServiceClient const& b) {\n" +
				"    return a.connection_ == b.connection_;\n" +
				"  }\n" +
				"  friend bool operator!=(SecretManagerServiceClient const& a, SecretManagerServiceClient const& b) {\n" +
				"    return !(a == b);\n" +
				"  }\n" +
				"  ///@}\n\n" +
				" private:\n" +
				"  std::shared_ptr<SecretManagerServiceConnection> connection_;\n" +
				"  Options options_;\n" +
				"};\n\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_END\n" +
				"}  // namespace secretmanager_v1\n" +
				"}  // namespace cloud\n" +
				"}  // namespace google\n\n" +
				"#endif  // GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n",
		},
		{
			name:    "source file has license and banner",
			relPath: "secret_manager_client.cc",
			want: wantLicense2021 + "\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_client.h\"\n" +
				"#include <memory>\n" +
				"#include <utility>\n\n" +
				"namespace google {\n" +
				"namespace cloud {\n" +
				"namespace secretmanager_v1 {\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_BEGIN\n\n" +
				"SecretManagerServiceClient::SecretManagerServiceClient(\n" +
				"    std::shared_ptr<SecretManagerServiceConnection> connection, Options opts)\n" +
				"    : connection_(std::move(connection)),\n" +
				"      options_(internal::MergeOptions(std::move(opts),\n" +
				"      connection_->options())) {}\n" +
				"SecretManagerServiceClient::~SecretManagerServiceClient() = default;\n\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_END\n" +
				"}  // namespace secretmanager_v1\n" +
				"}  // namespace cloud\n" +
				"}  // namespace google\n",
		},
		{
			name:    "sources file clamps copyright year to 2024",
			relPath: "internal/secret_manager_sources.cc",
			want: wantLicense2024 + "\n" +
				"// NOLINTBEGIN(bugprone-suspicious-include)\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_auth_decorator.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_connection_impl.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_logging_decorator.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_metadata_decorator.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_option_defaults.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_stub.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_stub_factory.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_tracing_connection.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/internal/secret_manager_tracing_stub.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_client.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_connection.cc\"\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_connection_idempotency_policy.cc\"\n" +
				"// NOLINTEND(bugprone-suspicious-include)\n",
		},
		{
			name:    "mock header guard includes mocks directory",
			relPath: "mocks/mock_secret_manager_connection.h",
			want: wantLicense2021 + "\n" +
				"#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n" +
				"#define GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n\n" +
				"#include \"google/cloud/secretmanager/v1/secret_manager_connection.h\"\n" +
				"#include <gmock/gmock.h>\n\n" +
				"namespace google {\n" +
				"namespace cloud {\n" +
				"namespace secretmanager_v1_mocks {\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_BEGIN\n\n" +
				"/**\n" +
				" * A class to mock `SecretManagerServiceConnection`.\n" +
				" *\n" +
				" * Application developers may want to test their code with simulated responses,\n" +
				" * including errors, from an object of type `SecretManagerServiceClient`. To do so,\n" +
				" * construct an object of type `SecretManagerServiceClient` with an instance of this\n" +
				" * class. Then use the Google Test framework functions to program the behavior\n" +
				" * of this mock.\n" +
				" *\n" +
				" * @see [This example][bq-mock] for how to test your application with GoogleTest.\n" +
				" * While the example showcases types from the BigQuery library, the underlying\n" +
				" * principles apply for any pair of `*Client` and `*Connection`.\n" +
				" *\n" +
				" * [bq-mock]: @cloud_cpp_docs_link{bigquery,bigquery-read-mock}\n" +
				" */\n" +
				"class MockSecretManagerServiceConnection : public secretmanager_v1::SecretManagerServiceConnection {\n" +
				" public:\n" +
				"  MOCK_METHOD(Options, options, (), (override));\n" +
				"};\n\n" +
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_END\n" +
				"}  // namespace secretmanager_v1_mocks\n" +
				"}  // namespace cloud\n" +
				"}  // namespace google\n\n" +
				"#endif  // GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotBytes, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(test.relPath)))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(gotBytes)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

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
				ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
				ProductPath:      "google/cloud/widget/v1",
				CopyrightYear:    "2026",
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
				ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
				ProductPath:      "google/cloud/widget/v1",
				CopyrightYear:    "2026",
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
				ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
				ProductPath:      "google/cloud/widget/v1",
				CopyrightYear:    "2026",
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

func TestGenerate_NamespaceRootAndEdgeCases(t *testing.T) {
	t.Run("custom namespace_root sets C++ namespaces", func(t *testing.T) {
		outDir := t.TempDir()
		svc := api.NewTestService("DemoService").WithPackage("custom.tests.demo.v1")
		model := api.NewTestAPI(nil, nil, []*api.Service{svc})
		libCfg := &config.CppLibrary{NamespaceRoot: "custom/tests"}
		svcCfg := &config.CppService{
			ServiceProtoPath: "custom/tests/demo/v1/demo.proto",
			ProductPath:      "custom/tests/demo/v1",
			CopyrightYear:    "2026",
		}
		if err := Generate(t.Context(), model, outDir, libCfg, svcCfg); err != nil {
			t.Fatal(err)
		}
		gotBytes, err := os.ReadFile(filepath.Join(outDir, "demo_client.h"))
		if err != nil {
			t.Fatal(err)
		}
		got := string(gotBytes)
		if !strings.Contains(got, "namespace demo_v1 {") {
			t.Errorf("demo_client.h missing expected namespace demo_v1:\n%s", got)
		}
	})

	t.Run("omitted service, omitted RPC, and inactive mixin do not fail or leak includes", func(t *testing.T) {
		outDir := t.TempDir()
		reqMsg := api.NewTestMessage("WidgetRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("name").WithType(api.TypezString),
				api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
				api.NewTestField("old_field").WithType(api.TypezString).WithDeprecated(true),
			)
		respMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
		opMsg := api.NewTestMessage("Operation").WithPackage("google.cloud.widget.v1")

		omittedSvc := api.NewTestService("OmittedService").
			WithPackage("google.cloud.widget.v1").
			WithMethods(
				api.NewTestMethod("UnsupportedRPC").
					WithInput(reqMsg).
					WithOutput(opMsg).
					WithOperationService("UnsupportedOpSvc").
					WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/omitted"}),
			)
		activeSvc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithMethods(
				api.NewTestMethod("GetWidget").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=widgets/*}"}),
				api.NewTestMethod("OmittedRPC").
					WithInput(reqMsg).
					WithOutput(opMsg).
					WithOperationService("UnsupportedOpSvc").
					WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/bad"}).
					WithRawMethodSignatures("old_field").
					WithConfiguredAutoPopulatedFieldNames("request_id"),
				api.NewTestMethod("CancelOperation").
					WithInput(reqMsg).
					WithOutput(opMsg).
					WithSourceServiceID(".google.longrunning.Operations").
					WithMixinFromHTTPRules(true).
					WithMixinInServiceConfigAPIs(false).
					WithOperationService("UnsupportedOpSvc").
					WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/inactive"}).
					WithRawMethodSignatures("old_field").
					WithConfiguredAutoPopulatedFieldNames("request_id"),
			)

		model := api.NewTestAPI([]*api.Message{reqMsg, respMsg, opMsg}, nil, []*api.Service{omittedSvc, activeSvc})
		svcCfg := &config.CppService{
			ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
			ProductPath:      "google/cloud/widget/v1",
			CopyrightYear:    "2026",
			OmittedServices:  []string{"OmittedService"},
			OmittedRPCs:      []string{"OmittedRPC"},
		}
		if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
			t.Fatal(err)
		}
		clientCc, err := os.ReadFile(filepath.Join(outDir, "widget_client.cc"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(clientCc), "disable_deprecation_warnings.inc") {
			t.Errorf("widget_client.cc unexpectedly includes disable_deprecation_warnings.inc:\n%s", clientCc)
		}
		connImplH, err := os.ReadFile(filepath.Join(outDir, "internal/widget_connection_impl.h"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(connImplH), "invocation_id_generator.h") {
			t.Errorf("widget_connection_impl.h unexpectedly includes invocation_id_generator.h:\n%s", connImplH)
		}
	})

	t.Run("ProtoRawHTTP fallback emits implicit routing params when RawHTTP is nil", func(t *testing.T) {
		outDir := t.TempDir()
		reqMsg := api.NewTestMessage("GetCaseRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(api.NewTestField("case").WithType(api.TypezString))
		respMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithMethods(
				api.NewTestMethod("GetCase").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{case=*}"}),
			)
		model := api.NewTestAPI([]*api.Message{reqMsg, respMsg}, nil, []*api.Service{svc})
		svcCfg := &config.CppService{
			ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
			ProductPath:      "google/cloud/widget/v1",
			CopyrightYear:    "2026",
		}
		if err := Generate(t.Context(), model, outDir, nil, svcCfg); err != nil {
			t.Fatal(err)
		}
		metaCc, err := os.ReadFile(filepath.Join(outDir, "internal/widget_metadata_decorator.cc"))
		if err != nil {
			t.Fatal(err)
		}
		got := string(metaCc)
		want := `absl::StrCat("case=", internal::UrlEncode(request.case_()))`
		if !strings.Contains(got, want) {
			t.Errorf("widget_metadata_decorator.cc missing %q:\n%s", want, got)
		}
		if strings.Contains(got, "absl::StrCat()") {
			t.Errorf("widget_metadata_decorator.cc unexpectedly emitted empty absl::StrCat():\n%s", got)
		}
	})
}

func TestGenerate_SymlinkContainment_Error(t *testing.T) {
	newModel := func() *api.API {
		return api.NewTestAPI(nil, nil, []*api.Service{
			api.NewTestService("Echo").WithPackage("google.cloud.echo.v1"),
		})
	}
	svcCfg := &config.CppService{
		ServiceProtoPath: "google/cloud/echo/v1/echo.proto",
		ProductPath:      "google/cloud/echo/v1",
		CopyrightYear:    "2026",
	}

	t.Run("symlinked intermediate subdirectory rejected before writing", func(t *testing.T) {
		outside := t.TempDir()
		outDir := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(outDir, "internal")); err != nil {
			t.Fatal(err)
		}
		gotErr := Generate(t.Context(), newModel(), outDir, nil, svcCfg)
		if !errors.Is(gotErr, ErrOutputPathEscape) {
			t.Fatalf("Generate() error = %v, wantErr %v", gotErr, ErrOutputPathEscape)
		}
		if gotOutside := collectFiles(t, outside); len(gotOutside) != 0 {
			t.Errorf("outside dir unexpectedly modified: %v", gotOutside)
		}
		entries, err := os.ReadDir(outDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "internal" {
			t.Errorf("outDir unexpectedly modified before symlink check: %v", entries)
		}
	})

	t.Run("symlinked output file rejected without overwriting target", func(t *testing.T) {
		outside := t.TempDir()
		victim := filepath.Join(outside, "victim.h")
		const sentinel = "DO_NOT_OVERWRITE"
		if err := os.WriteFile(victim, []byte(sentinel), 0o600); err != nil {
			t.Fatal(err)
		}
		outDir := t.TempDir()
		if err := os.Symlink(victim, filepath.Join(outDir, "echo_client.h")); err != nil {
			t.Fatal(err)
		}
		gotErr := Generate(t.Context(), newModel(), outDir, nil, svcCfg)
		if !errors.Is(gotErr, ErrOutputPathEscape) {
			t.Fatalf("Generate() error = %v, wantErr %v", gotErr, ErrOutputPathEscape)
		}
		gotBytes, err := os.ReadFile(victim)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(sentinel, string(gotBytes)); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("dangling symlink output file rejected without creating target", func(t *testing.T) {
		outside := t.TempDir()
		victim := filepath.Join(outside, "new_victim.h")
		outDir := t.TempDir()
		if err := os.Symlink(victim, filepath.Join(outDir, "echo_client.h")); err != nil {
			t.Fatal(err)
		}
		gotErr := Generate(t.Context(), newModel(), outDir, nil, svcCfg)
		if !errors.Is(gotErr, ErrOutputPathEscape) {
			t.Fatalf("Generate() error = %v, wantErr %v", gotErr, ErrOutputPathEscape)
		}
		if _, err := os.Lstat(victim); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("dangling symlink target unexpectedly created: err = %v", err)
		}
	})

	t.Run("symlinked output root rejected", func(t *testing.T) {
		outside := t.TempDir()
		parent := t.TempDir()
		linkOut := filepath.Join(parent, "link_out")
		if err := os.Symlink(outside, linkOut); err != nil {
			t.Fatal(err)
		}
		gotErr := Generate(t.Context(), newModel(), linkOut, nil, svcCfg)
		if !errors.Is(gotErr, ErrOutputPathEscape) {
			t.Fatalf("Generate() error = %v, wantErr %v", gotErr, ErrOutputPathEscape)
		}
		if gotOutside := collectFiles(t, outside); len(gotOutside) != 0 {
			t.Errorf("outside dir unexpectedly modified: %v", gotOutside)
		}
	})
}

func TestGenerate_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		model   *api.API
		outdir  string
		svcCfg  *config.CppService
		wantErr error
	}{
		{
			name:    "nil model",
			model:   nil,
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{ProductPath: "google/cloud/test/v1"},
			wantErr: ErrMissingModel,
		},
		{
			name:    "nil service config",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  nil,
			wantErr: ErrMissingServiceConfig,
		},
		{
			name:    "missing product path",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{},
			wantErr: ErrMissingProductPath,
		},
		{
			name:    "escaping product path",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{ProductPath: "../escape"},
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "mapped service name escaping outdir",
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("Evil").WithPackage("google.cloud.test.v1"),
			}),
			outdir: t.TempDir(),
			svcCfg: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Evil": "../../outside"},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "mapped service name with nested traversal",
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("Evil").WithPackage("google.cloud.test.v1"),
			}),
			outdir: t.TempDir(),
			svcCfg: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Evil": "foo/../../evil"},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "empty outdir",
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("WidgetService").WithPackage("google.cloud.test.v1"),
			}),
			outdir:  "",
			svcCfg:  &config.CppService{ProductPath: "google/cloud/test/v1"},
			wantErr: ErrOutputPathEscape,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := Generate(t.Context(), test.model, test.outdir, nil, test.svcCfg)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Generate() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestValidateOutputPath_Error(t *testing.T) {
	outDir := t.TempDir()
	for _, test := range []struct {
		name    string
		outdir  string
		relPath string
		wantErr error
	}{
		{
			name:    "empty relPath",
			outdir:  outDir,
			relPath: "",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "absolute relPath",
			outdir:  outDir,
			relPath: "/etc/passwd",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "parent traversal",
			outdir:  outDir,
			relPath: "../escape.h",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "nested parent traversal",
			outdir:  outDir,
			relPath: "internal/../../escape.h",
			wantErr: ErrOutputPathEscape,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := validateOutputPath(test.outdir, test.relPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validateOutputPath(%q, %q) error = %v, wantErr %v", test.outdir, test.relPath, gotErr, test.wantErr)
			}
		})
	}
}

func collectFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

func expectedLicenseHeader(year, protoFile string) string {
	var b strings.Builder
	b.WriteString("// Copyright " + year + " Google LLC\n")
	for _, line := range license.HeaderBulk() {
		if strings.HasPrefix(line, "     https://") {
			b.WriteString("// " + line + "\n")
			continue
		}
		b.WriteString("//" + line + "\n")
	}
	b.WriteString("\n")
	b.WriteString("// Generated by the Codegen C++ plugin.\n")
	b.WriteString("// If you make any local changes, they will be lost.\n")
	b.WriteString("// source: " + protoFile + "\n")
	return b.String()
}
