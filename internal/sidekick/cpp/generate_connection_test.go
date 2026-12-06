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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestGenerate_ConnectionsAndMocks(t *testing.T) {
	outDir := t.TempDir()
	svcCfg := &config.CppService{
		ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
		ProductPath:          "google/cloud/widget/v1",
		CopyrightYear:        "2026",
		RetryableStatusCodes: []string{"kUnavailable", "kDeadlineExceeded"},
		GenAsyncRPCs:         []string{"CreateWidget", "DeleteWidget", "WatchWidgets", "UploadWidgets"},
		BespokeMethods: []*config.CppBespokeMethod{
			{
				Name:       "WaitForReady",
				ReturnType: "future<StatusOr<google::cloud::widget::v1::Widget>>",
				Parameters: "(google::cloud::widget::v1::CreateWidgetRequest const& request, Options opts = {})",
			},
			{
				Name:       "Ping",
				ReturnType: "StatusOr<google::protobuf::Empty>",
				Parameters: "(google::protobuf::Empty const& request, Options opts = {})",
			},
		},
	}
	if err := Generate(t.Context(), buildConnectionTestModel(), outDir, nil, svcCfg); err != nil {
		t.Fatal(err)
	}

	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	for _, test := range []struct {
		name       string
		file       string
		wants      []string
		forbiddens []string
	}{
		{
			name: "connection.h includes retry policies, methods, LRO overloads, async, bespoke, and factory",
			file: "widget_connection.h",
			wants: []string{
				`#include "google/cloud/no_await_tag.h"`,
				`#include "google/cloud/polling_policy.h"`,
				`#include "google/cloud/stream_range.h"`,
				`#include "google/cloud/internal/async_read_write_stream_impl.h"`,
				`#include "google/longrunning/operations.grpc.pb.h"`,
				` * - [` + "`kDeadlineExceeded`" + `](@ref google::cloud::StatusCode)`,
				` * - [` + "`kUnavailable`" + `](@ref google::cloud::StatusCode)`,
				"virtual StatusOr<google::cloud::widget::v1::Widget>\n  CreateWidget(google::cloud::widget::v1::CreateWidgetRequest const& request);",
				"virtual Status\n  DeleteWidget(google::cloud::widget::v1::DeleteWidgetRequest const& request);",
				"virtual StreamRange<google::cloud::widget::v1::Widget>\n  ListWidgets(google::cloud::widget::v1::ListWidgetsRequest request);",
				"LongRunningCreate(NoAwaitTag, google::cloud::widget::v1::CreateWidgetRequest const& request);",
				"LongRunningCreate( google::longrunning::Operation const& operation);",
				"virtual future<StatusOr<google::cloud::widget::v1::WidgetMetadata>>\n  LongRunningDelete(",
				"virtual StreamRange<google::cloud::widget::v1::StreamResponse>\n  WatchWidgets(google::cloud::widget::v1::StreamRequest const& request);",
				"AsyncSyncWidgets();",
				"virtual future<StatusOr<google::cloud::widget::v1::Widget>>\n  AsyncCreateWidget(",
				"virtual future<Status>\n  AsyncDeleteWidget(",
				"virtual future<StatusOr<google::cloud::widget::v1::Widget>> WaitForReady(google::cloud::widget::v1::CreateWidgetRequest const& request);",
				"virtual StatusOr<google::protobuf::Empty> Ping(google::protobuf::Empty const& request);",
				"std::shared_ptr<WidgetServiceConnection> MakeWidgetServiceConnection(\n    Options options = {});",
			},
			forbiddens: []string{
				"UploadWidgets",
				"AsyncWatchWidgets",
				"AsyncUploadWidgets",
				"#include <string>",
			},
		},
		{
			name: "connection.cc emits unimplemented defaults, bespoke returns, and factory wiring",
			file: "widget_connection.cc",
			wants: []string{
				`#include "google/cloud/internal/make_stream_range.h"`,
				`#include "google/cloud/internal/pagination_range.h"`,
				"MakeUnimplementedPaginationRange<\n      StreamRange<google::cloud::widget::v1::Widget>>();",
				"google::cloud::internal::MakeStreamRange<\n      google::cloud::widget::v1::StreamResponse>(",
				"AsyncStreamingReadWriteRpcError<\n          google::cloud::widget::v1::StreamRequest,\n          google::cloud::widget::v1::StreamResponse>>(",
				"future<StatusOr<google::cloud::widget::v1::Widget>> WidgetServiceConnection::WaitForReady(google::cloud::widget::v1::CreateWidgetRequest const&) {\n  return google::cloud::make_ready_future<StatusOr<google::cloud::widget::v1::Widget>>(",
				"StatusOr<google::protobuf::Empty> WidgetServiceConnection::Ping(google::protobuf::Empty const&) {\n  return StatusOr<google::protobuf::Empty>(",
				"MakeWidgetServiceTracingConnection(",
			},
			forbiddens: []string{
				"UploadWidgets",
			},
		},
		{
			name: "connection_impl.h declares streaming updater, invocation_id_generator, and bespoke overrides",
			file: "internal/widget_connection_impl.h",
			wants: []string{
				`#include "google/cloud/async_streaming_read_write_rpc.h"`,
				`#include "google/cloud/internal/invocation_id_generator.h"`,
				`#include "google/longrunning/operations.grpc.pb.h"`,
				"void WidgetServiceWatchWidgetsStreamingUpdater(\n    google::cloud::widget::v1::StreamResponse const& response,\n    google::cloud::widget::v1::StreamRequest& request);",
				"future<StatusOr<google::cloud::widget::v1::Widget>> WaitForReady(google::cloud::widget::v1::CreateWidgetRequest const& request) override;",
				"std::shared_ptr<google::cloud::internal::InvocationIdGenerator>\n      invocation_id_generator_ =",
			},
			forbiddens: []string{
				"UploadWidgets",
			},
		},
		{
			name: "connection_impl.cc emits request_id population, LRO extractors, pagination, and streaming updater",
			file: "internal/widget_connection_impl.cc",
			wants: []string{
				"GOOGLE_CLOUD_CPP_INLINE_NAMESPACE_BEGIN\nnamespace {",
				"polling_policy(Options const& options)",
				"} // namespace",
				"void WidgetServiceWatchWidgetsStreamingUpdater(\n    google::cloud::widget::v1::StreamResponse const&,\n    google::cloud::widget::v1::StreamRequest&) {}",
				"if (request_copy.request_id().empty()) {\n    request_copy.set_request_id(invocation_id_generator_->MakeInvocationId());\n  }",
				"&google::cloud::internal::ExtractLongRunningResultResponse<google::cloud::widget::v1::Widget>,",
				"&google::cloud::internal::ExtractLongRunningResultMetadata<google::cloud::widget::v1::WidgetMetadata>,",
				"operation.metadata().Is<typename google::cloud::widget::v1::WidgetMetadata>()",
				"MakeResumableStreamingReadRpc<google::cloud::widget::v1::StreamResponse, google::cloud::widget::v1::StreamRequest>(",
				"WidgetServiceConnectionImpl::AsyncSyncWidgets()",
				"google::cloud::internal::MakePaginationRange<StreamRange<google::cloud::widget::v1::Widget>>(",
				"google::cloud::internal::AsyncRetryLoop(",
			},
			forbiddens: []string{
				"UploadWidgets",
			},
		},
		{
			name: "tracing_connection.h and .cc trace methods without trailing blank line after StreamingRead",
			file: "internal/widget_tracing_connection.cc",
			wants: []string{
				`#include "google/cloud/internal/traced_stream_range.h"`,
				`internal::MakeSpan("widget_v1::WidgetServiceConnection::CreateWidget")`,
				"internal::MakeTracedStreamRange<google::cloud::widget::v1::StreamResponse>(\n        std::move(span), std::move(sr));\n}\nstd::unique_ptr<::google::cloud::AsyncStreamingReadWriteRpc<",
				"child_->LongRunningCreate(\n      NoAwaitTag{}, request));",
				"MakeWidgetServiceTracingConnection(",
			},
			forbiddens: []string{
				"UploadWidgets",
				"WaitForReady",
			},
		},
		{
			name: "mock_connection.h wraps paginated/bidir return types and emits LRO disambiguation comments",
			file: "mocks/mock_widget_connection.h",
			wants: []string{
				"MOCK_METHOD((StreamRange<google::cloud::widget::v1::Widget>),\n  ListWidgets,",
				"MOCK_METHOD(StreamRange<google::cloud::widget::v1::StreamResponse>,\n  WatchWidgets,",
				"MOCK_METHOD((std::unique_ptr<\n      ::google::cloud::AsyncStreamingReadWriteRpc<\n          google::cloud::widget::v1::StreamRequest, google::cloud::widget::v1::StreamResponse>>),\n      AsyncSyncWidgets, (), (override));",
				"/// EXPECT_CALL(*mock, LongRunningCreate(Matcher<google::cloud::widget::v1::CreateWidgetRequest const&>(_)))",
				"/// EXPECT_CALL(*mock, LongRunningCreate(_, _))",
				"/// EXPECT_CALL(*mock, LongRunningCreate(Matcher<google::longrunning::Operation const&>(_)))",
				"MOCK_METHOD(future<Status>,\n  AsyncDeleteWidget,",
			},
			forbiddens: []string{
				"UploadWidgets",
				"WaitForReady",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := read(test.file)
			for _, want := range test.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s missing expected substring:\n%s\n\ngot:\n%s", test.file, want, got)
				}
			}
			for _, bad := range test.forbiddens {
				if strings.Contains(got, bad) {
					t.Errorf("%s unexpectedly contained %q", test.file, bad)
				}
			}
		})
	}
}

func TestGenerate_ConnectionConfigVariants(t *testing.T) {
	grpcFalse := false
	for _, test := range []struct {
		name       string
		cfg        *config.CppService
		file       string
		wants      []string
		forbiddens []string
	}{
		{
			name: "LOCATION_DEPENDENT_COMPAT with Experimental adds ExperimentalTag and compat overload",
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/widget/v1/widget.proto",
				ProductPath:           "google/cloud/widget/v1",
				CopyrightYear:         "2026",
				EndpointLocationStyle: "LOCATION_DEPENDENT_COMPAT",
				Experimental:          true,
				RetryableStatusCodes:  []string{"kUnavailable"},
			},
			file: "widget_connection.h",
			wants: []string{
				`#include "google/cloud/experimental_tag.h"`,
				`#include <string>`,
				"@param location Sets the prefix for the default `EndpointOption` value.",
				"MakeWidgetServiceConnection(\n    ExperimentalTag, std::string const& location, Options options = {});",
				"@deprecated Please use the `location` overload instead.",
				"MakeWidgetServiceConnection(\n    ExperimentalTag, Options options = {});",
			},
		},
		{
			name: "LOCATION_OPTIONALLY_DEPENDENT adds global overload doc and delegates to location overload",
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/widget/v1/widget.proto",
				ProductPath:           "google/cloud/widget/v1",
				CopyrightYear:         "2026",
				EndpointLocationStyle: "LOCATION_OPTIONALLY_DEPENDENT",
				RetryableStatusCodes:  []string{"kUnavailable"},
			},
			file: "widget_connection.cc",
			wants: []string{
				"MakeWidgetServiceConnection(\n    std::string const& location, Options options)",
				"WidgetServiceDefaultOptions(\n      location, std::move(options));",
				"return MakeWidgetServiceConnection(std::string{}, std::move(options));",
			},
		},
		{
			name: "REST-only service omits Make*Connection and gRPC includes in connection.h",
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/widget/v1/widget.proto",
				ProductPath:           "google/cloud/widget/v1",
				CopyrightYear:         "2026",
				EndpointLocationStyle: "LOCATION_OPTIONALLY_DEPENDENT",
				GenerateGrpcTransport: &grpcFalse,
				GenerateRestTransport: true,
				RetryableStatusCodes:  []string{"kUnavailable"},
			},
			file: "widget_connection.h",
			wants: []string{
				"class WidgetServiceConnection {",
			},
			forbiddens: []string{
				"#include <string>",
				"std::shared_ptr<WidgetServiceConnection> MakeWidgetServiceConnection(",
			},
		},
		{
			name: "OmitStreamingUpdater omits streaming updater and bidir definition in connection_impl.cc",
			cfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/widget/v1/widget.proto",
				ProductPath:          "google/cloud/widget/v1",
				CopyrightYear:        "2026",
				OmitStreamingUpdater: true,
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			file: "internal/widget_connection_impl.cc",
			wants: []string{
				"WidgetServiceWatchWidgetsStreamingUpdater, request);",
			},
			forbiddens: []string{
				"void WidgetServiceWatchWidgetsStreamingUpdater(",
				"WidgetServiceConnectionImpl::AsyncSyncWidgets()",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			if err := Generate(t.Context(), buildConnectionTestModel(), outDir, nil, test.cfg); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(test.file)))
			if err != nil {
				t.Fatal(err)
			}
			got := string(b)
			for _, want := range test.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s missing expected substring:\n%s\n\ngot:\n%s", test.file, want, got)
				}
			}
			for _, bad := range test.forbiddens {
				if strings.Contains(got, bad) {
					t.Errorf("%s unexpectedly contained %q", test.file, bad)
				}
			}
		})
	}
}

func TestBuildBespokeMethods(t *testing.T) {
	got := buildBespokeMethods("FooConnection", []*config.CppBespokeMethod{
		nil,
		{
			Name:       "Wait",
			ReturnType: "future<StatusOr<Bar>>",
			Parameters: "(BarRequest const& request, Options opts = {})",
		},
		{
			Name:       "Check",
			ReturnType: "StatusOr<Bar>",
			Parameters: "(BarRequest const& request, Options opts = {})",
			Comment:    "Checks bar status.\n",
		},
	})
	want := []bespokeMethodAnnotation{
		{
			ConnectionClassName: "FooConnection",
			Name:                "Wait",
			ReturnType:          "future<StatusOr<Bar>>",
			HeaderParams:        "(BarRequest const& request)",
			CcParams:            "(BarRequest const&)",
			ClientHeaderParams:  "(BarRequest const& request, Options opts = {})",
			ClientCcParams:      "(BarRequest const& request, Options opts)",
			ReturnIsFuture:      true,
		},
		{
			ConnectionClassName: "FooConnection",
			Name:                "Check",
			ReturnType:          "StatusOr<Bar>",
			HeaderParams:        "(BarRequest const& request)",
			CcParams:            "(BarRequest const&)",
			ClientHeaderParams:  "(BarRequest const& request, Options opts = {})",
			ClientCcParams:      "(BarRequest const& request, Options opts)",
			CommentLines:        []string{"Checks bar status."},
			HasComment:          true,
			ReturnIsFuture:      false,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func buildConnectionTestModel() *api.API {
	emptyMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf")
	lroOpMsg := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	widgetMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
	metaMsg := api.NewTestMessage("WidgetMetadata").WithPackage("google.cloud.widget.v1")

	createReq := api.NewTestMessage("CreateWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithFields(
			api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
		)
	deleteReq := api.NewTestMessage("DeleteWidgetRequest").WithPackage("google.cloud.widget.v1")
	listReq := api.NewTestMessage("ListWidgetsRequest").
		WithPackage("google.cloud.widget.v1").
		WithFields(
			api.NewTestField("page_size").WithType(api.TypezInt32),
			api.NewTestField("page_token").WithType(api.TypezString),
		)
	listResp := api.NewTestMessage("ListWidgetsResponse").
		WithPackage("google.cloud.widget.v1").
		WithFields(
			api.NewTestField("widgets").WithMessageType(widgetMsg).WithRepeated(),
			api.NewTestField("next_page_token").WithType(api.TypezString),
		)
	streamReq := api.NewTestMessage("StreamRequest").WithPackage("google.cloud.widget.v1")
	streamResp := api.NewTestMessage("StreamResponse").WithPackage("google.cloud.widget.v1")

	createMethod := api.NewTestMethod("CreateWidget").
		WithInput(createReq).
		WithOutput(widgetMsg).
		WithConfiguredAutoPopulatedFieldNames("request_id")
	deleteMethod := api.NewTestMethod("DeleteWidget").
		WithInput(deleteReq).
		WithOutput(emptyMsg)
	listMethod := api.NewTestMethod("ListWidgets").
		WithInput(listReq).
		WithOutput(listResp)
	lroCreate := api.NewTestMethod("LongRunningCreate").
		WithInput(createReq).
		WithOutput(lroOpMsg).
		WithOperationInfo(api.NewTestOperationInfo(
			".google.cloud.widget.v1.Widget",
			".google.cloud.widget.v1.WidgetMetadata",
		)).
		WithConfiguredAutoPopulatedFieldNames("request_id")
	lroMeta := api.NewTestMethod("LongRunningDelete").
		WithInput(deleteReq).
		WithOutput(lroOpMsg).
		WithOperationInfo(api.NewTestOperationInfo(
			".google.protobuf.Empty",
			".google.cloud.widget.v1.WidgetMetadata",
		))
	streamRead := api.NewTestMethod("WatchWidgets").
		WithInput(streamReq).
		WithOutput(streamResp).
		WithServerSideStreaming()
	streamWrite := api.NewTestMethod("UploadWidgets").
		WithInput(streamReq).
		WithOutput(streamResp).
		WithClientSideStreaming()
	bidiStream := api.NewTestMethod("SyncWidgets").
		WithInput(streamReq).
		WithOutput(streamResp).
		WithBidiStreaming()

	svc := api.NewTestService("WidgetService").
		WithPackage("google.cloud.widget.v1").
		WithDefaultHost("widget.googleapis.com").
		WithMethods(createMethod, deleteMethod, listMethod, lroCreate, lroMeta, streamRead, streamWrite, bidiStream)
	return api.NewTestAPI(
		[]*api.Message{emptyMsg, lroOpMsg, widgetMsg, metaMsg, createReq, deleteReq, listReq, listResp, streamReq, streamResp},
		nil,
		[]*api.Service{svc},
	)
}
