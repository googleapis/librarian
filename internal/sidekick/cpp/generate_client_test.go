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

func TestGenerate_ClientSamplesAndSources(t *testing.T) {
	outDir := t.TempDir()
	svcCfg := &config.CppService{
		ServiceProtoPath:            "google/cloud/widget/v1/widget.proto",
		ProductPath:                 "google/cloud/widget/v1",
		CopyrightYear:               "2022",
		OmittedRPCs:                 []string{"CreateWidget(std::string const&)"},
		GenAsyncRPCs:                []string{"CreateWidget", "DeleteWidget", "WatchWidgets"},
		RetryableStatusCodes:        []string{"kUnavailable"},
		GenerateRestTransport:       true,
		GenerateRoundRobinDecorator: true,
		OmitStreamingUpdater:        true,
		MergeOptionsFn:              "custom_internal::MergeOptions",
		MergeOptionsHeader:          "google/cloud/widget/options.h",
		BespokeMethods: []*config.CppBespokeMethod{
			{
				Name:       "WaitForReady",
				ReturnType: "StatusOr<google::protobuf::Empty>",
				Parameters: "(google::protobuf::Empty const& request, Options opts = {})",
				Comment:    "Waits until ready.\n\n@param request The request.\n",
			},
		},
	}
	if err := Generate(t.Context(), buildClientTestModel(), outDir, nil, svcCfg); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name       string
		file       string
		wants      []string
		forbiddens []string
	}{
		{
			name: "client header emits includes, class refs, signatures, IAM updater, LRO, streaming, async, bespoke",
			file: "widget_client.h",
			wants: []string{
				`#include "google/cloud/widget/v1/widget_connection.h"`,
				`#include "google/cloud/iam_updater.h"`,
				`#include "google/cloud/internal/make_status.h"`,
				`#include "google/protobuf/duration.pb.h"`,
				`#include "google/longrunning/operations.grpc.pb.h"`,
				`#include <map>`,
				`/// [google.cloud.widget.v1.Widget]: @googleapis_reference_link{google/cloud/widget/v1/widget.proto#L10}`,
				`CreateWidget(std::string const& parent, google::cloud::widget::v1::Widget const& widget, std::vector<std::string> const& tags, std::map<std::string, std::string> const& labels, google::protobuf::Duration const& ttl, bool force, Options opts = {});`,
				`CreateWidget(std::string const& parent, std::string const& old_flag, Options opts = {});`,
				`GOOGLE_CLOUD_CPP_DEPRECATED("This RPC is deprecated.")`,
				`DeleteWidget(Options opts = {});`,
				`LongRunningCreate(NoAwaitTag, std::string const& parent, google::cloud::widget::v1::Widget const& widget, Options opts = {});`,
				`LongRunningCreate(google::longrunning::Operation const& operation, Options opts = {});`,
				`/// [Long Running Operation]: https://google.aip.dev/151`,
				`StreamRange<std::string>`,
				`SetIamPolicy(std::string const& resource, IamUpdater const& updater, Options opts = {});`,
				`AsyncSyncWidgets(Options opts = {});`,
				`AsyncCreateWidget(std::string const& parent, std::string const& old_flag, Options opts = {});`,
				`AsyncDeleteWidget(Options opts = {});`,
				`/// Waits until ready.`,
				`StatusOr<google::protobuf::Empty> WaitForReady(google::protobuf::Empty const& request, Options opts = {});`,
			},
			forbiddens: []string{
				`CreateWidget(std::string const& parent, Options opts = {});`,
				`CreateWidget(std::string const& old_flag, std::string const& parent, Options opts = {});`,
				`AsyncWatchWidgets(`,
			},
		},
		{
			name: "client cc emits deprecation disable, custom MergeOptions, setters, IAM concurrency loop, bespoke",
			file: "widget_client.cc",
			wants: []string{
				`#include "google/cloud/internal/disable_deprecation_warnings.inc"`,
				`#include "google/cloud/widget/v1/widget_client.h"`,
				`#include "google/cloud/widget/options.h"`,
				`#include "google/cloud/widget/v1/widget_options.h"`,
				`#include <thread>`,
				`custom_internal::MergeOptions(std::move(opts),`,
				`request.set_parent(parent);`,
				`*request.mutable_widget() = widget;`,
				`*request.mutable_tags() = {tags.begin(), tags.end()};`,
				`*request.mutable_labels() = {labels.begin(), labels.end()};`,
				`*request.mutable_ttl() = ttl;`,
				`request.set_force(force);`,
				`internal::CheckExpectedOptions<WidgetServiceBackoffPolicyOption>(opts, __func__);`,
				`std::this_thread::sleep_for(backoff_policy->OnCompletion());`,
				`WidgetServiceClient::DeleteWidget(Options opts)`,
				`WidgetServiceClient::LongRunningCreate(NoAwaitTag, google::cloud::widget::v1::CreateWidgetRequest const& request, Options opts)`,
				`WidgetServiceClient::LongRunningCreate(google::longrunning::Operation const& operation, Options opts)`,
				`WidgetServiceClient::ListWidgets(google::cloud::widget::v1::ListWidgetsRequest request, Options opts)`,
				`return connection_->ListWidgets(std::move(request));`,
				`WidgetServiceClient::AsyncDeleteWidget(Options opts)`,
				`StatusOr<google::protobuf::Empty> WidgetServiceClient::WaitForReady(google::protobuf::Empty const& request, Options opts)`,
			},
		},
		{
			name: "client samples includes polling policy when LROs exist",
			file: "samples/widget_client_samples.cc",
			wants: []string{
				`#include "google/cloud/polling_policy.h"`,
				`// main-dox-marker: widget_v1::WidgetServiceClient`,
				`// lro-marker: true`,
				`void SetPollingPolicy(`,
				`{"set-polling-policy", SetPollingPolicy},`,
			},
		},
		{
			name: "sources cc includes streaming, round-robin, grpc, and rest files clamped to 2024",
			file: "internal/widget_sources.cc",
			wants: []string{
				`// Copyright 2024 Google LLC`,
				`#include "google/cloud/widget/v1/internal/widget_round_robin_decorator.cc"`,
				`#include "google/cloud/widget/v1/internal/widget_streaming.cc"`,
				`#include "google/cloud/widget/v1/widget_rest_connection.cc"`,
				`#include "google/cloud/widget/v1/internal/widget_rest_stub.cc"`,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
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

func TestGenerate_ClientAndSamplesVariants(t *testing.T) {
	for _, test := range []struct {
		name       string
		deprecated bool
		httpLRO    bool
		cfg        *config.CppService
		file       string
		wants      []string
		forbiddens []string
	}{
		{
			name:       "deprecated service and experimental REST-only location-dependent client and samples",
			deprecated: true,
			httpLRO:    true,
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2025",
				GenerateGrpcTransport: new(false),
				GenerateRestTransport: true,
				Experimental:          true,
				ProtoFileSource:       "discovery_document",
				EndpointLocationStyle: endpointLocationDependent,
				RetryableStatusCodes:  []string{"kUnavailable"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{
						Service:                    "ZoneOperations",
						IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
						DocumentationURL:           "http://cloud/compute/docs/api/how-tos/api-requests-responses#handling_api_responses",
					},
				},
			},
			file: "disks_client.h",
			wants: []string{
				`#include "google/cloud/compute/disks/v1/disks_rest_connection.h"`,
				`#include "google/cloud/experimental_tag.h"`,
				`GOOGLE_CLOUD_CPP_DEPRECATED(`,
				`"Disks has been deprecated and will be turned down in the future."`,
				`explicit DisksClient(ExperimentalTag, std::shared_ptr<DisksConnection> connection, Options opts = {});`,
				`/// [Long Running Operation]: http://cloud/compute/docs/api/how-tos/api-requests-responses#handling_api_responses`,
				`@cloud_cpp_reference_link{google/cloud/compute/disks/v1/disks.proto#L12}`,
			},
			forbiddens: []string{
				`google/longrunning/operations.grpc.pb.h`,
			},
		},
		{
			name:    "experimental REST-only location-dependent samples",
			httpLRO: true,
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2025",
				GenerateGrpcTransport: new(false),
				GenerateRestTransport: true,
				Experimental:          true,
				EndpointLocationStyle: endpointLocationDependent,
				RetryableStatusCodes:  []string{"kUnavailable"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{
						Service:                    "ZoneOperations",
						IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
						GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
						CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
						OperationPathTemplate:      "/compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
						DocumentationURL:           "http://cloud/compute/docs/api/how-tos/api-requests-responses#handling_api_responses",
					},
				},
			},
			file: "samples/disks_client_samples.cc",
			wants: []string{
				`#include "google/cloud/experimental_tag.h"`,
				`MakeDisksConnectionRest(ExperimentalTag{},"unused", options)`,
				`MakeDisksConnectionRest(ExperimentalTag{}, "location-unused-in-this-example", options)`,
				`MakeDisksConnectionRest(ExperimentalTag{},"us-west1" /* regional service region */, options)`,
				`ExperimentalTag{}, connection`,
				`auto ud_client = google::cloud::compute_disks_v1::DisksClient(ExperimentalTag{},`,
			},
		},
		{
			name: "location-optionally-dependent gRPC samples",
			cfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2025",
				EndpointLocationStyle: endpointLocationOptionallyDependent,
				RetryableStatusCodes:  []string{"kUnavailable"},
			},
			file: "samples/disks_client_samples.cc",
			wants: []string{
				`// when creating the DisksConnection.`,
				`// For example, to connect to "europe-central2-compute.googleapis.com":`,
				`MakeDisksConnection("europe-central2")`,
			},
			forbiddens: []string{
				`lro-marker`,
				`SetPollingPolicy`,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			reqMsg := api.NewTestMessage("InsertDiskRequest").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithSourceFile("google/cloud/compute/disks/v1/disks.proto").
				WithSourceLine(12)
			opMsg := api.NewTestMessage("Operation").
				WithPackage("google.cloud.cpp.compute.v1").
				WithSourceFile("google/cloud/compute/v1/operation.proto").
				WithSourceLine(20)
			method := api.NewTestMethod("InsertDisk").
				WithInput(reqMsg).
				WithOutput(opMsg).
				WithRawDocumentation(" Inserts a disk.\n")
			if test.httpLRO {
				method.WithOperationService("ZoneOperations")
			}
			svc := api.NewTestService("Disks").
				WithPackage("google.cloud.cpp.compute.disks.v1").
				WithDefaultHost("compute.googleapis.com").
				WithDeprecated(test.deprecated).
				WithRawDocumentation(" Service for disks.\n").
				WithMethods(method)
			model := api.NewTestAPI([]*api.Message{reqMsg, opMsg}, nil, []*api.Service{svc})
			model.WithSourceLocation("google.cloud.cpp.compute.disks.v1.InsertDiskRequest", "google/cloud/compute/disks/v1/disks.proto", 12)
			model.WithSourceLocation("google.cloud.cpp.compute.v1.Operation", "google/cloud/compute/v1/operation.proto", 20)

			outDir := t.TempDir()
			if err := Generate(t.Context(), model, outDir, nil, test.cfg); err != nil {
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

func buildClientTestModel() *api.API {
	emptyMsg := api.NewTestMessage("Empty").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/empty.proto").
		WithSourceLine(51)
	durationMsg := api.NewTestMessage("Duration").
		WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/duration.proto").
		WithSourceLine(99)
	lroOpMsg := api.NewTestMessage("Operation").
		WithPackage("google.longrunning").
		WithSourceFile("google/longrunning/operations.proto").
		WithSourceLine(121)
	policyMsg := api.NewTestMessage("Policy").
		WithPackage("google.iam.v1").
		WithSourceFile("google/iam/v1/policy.proto").
		WithSourceLine(102)
	getIamReq := api.NewTestMessage("GetIamPolicyRequest").
		WithPackage("google.iam.v1").
		WithSourceFile("google/iam/v1/iam_policy.proto").
		WithSourceLine(123).
		WithFields(
			api.NewTestField("resource").
				WithType(api.TypezString).
				WithRawDocumentation(" Required. The resource name.\n"),
		)
	setIamReq := api.NewTestMessage("SetIamPolicyRequest").
		WithPackage("google.iam.v1").
		WithSourceFile("google/iam/v1/iam_policy.proto").
		WithSourceLine(100).
		WithFields(
			api.NewTestField("resource").
				WithType(api.TypezString).
				WithRawDocumentation(" Required. The resource name.\n"),
			api.NewTestField("policy").
				WithMessageType(policyMsg).
				WithRawDocumentation(" Required. The policy.\n"),
		)

	labelMap := api.NewMapBuilder().
		WithID(".google.cloud.widget.v1.CreateWidgetRequest.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithType(api.TypezString)).
		Build()

	widgetMsg := api.NewTestMessage("Widget").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(10)
	metaMsg := api.NewTestMessage("WidgetMetadata").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(20)

	createReq := api.NewTestMessage("CreateWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(30).
		WithFields(
			api.NewTestField("parent").
				WithType(api.TypezString).
				WithRawDocumentation(" Required. The parent.\n"),
			api.NewTestField("widget").
				WithMessageType(widgetMsg).
				WithRawDocumentation(" Required. The widget.\n"),
			api.NewTestField("tags").
				WithType(api.TypezString).
				WithRepeated().
				WithRawDocumentation(" Optional tags.\n"),
			api.NewTestField("labels").
				WithMapType(labelMap).
				WithRawDocumentation(" Optional labels.\n"),
			api.NewTestField("ttl").
				WithMessageType(durationMsg).
				WithRawDocumentation(" Optional TTL.\n"),
			api.NewTestField("force").
				WithType(api.TypezBool).
				WithRawDocumentation(" Force creation.\n"),
			api.NewTestField("old_flag").
				WithType(api.TypezString).
				WithDeprecated(true).
				WithRawDocumentation(" Deprecated flag.\n"),
		)
	deleteReq := api.NewTestMessage("DeleteWidgetRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(60).
		WithFields(
			api.NewTestField("name").
				WithType(api.TypezString).
				WithRawDocumentation(" Required. Name.\n"),
		)
	listReq := api.NewTestMessage("ListWidgetsRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(70).
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString).WithRawDocumentation(" Parent.\n"),
			api.NewTestField("page_size").WithType(api.TypezInt32),
			api.NewTestField("page_token").WithType(api.TypezString),
		)
	listResp := api.NewTestMessage("ListWidgetsResponse").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(80).
		WithFields(
			api.NewTestField("widgets").WithMessageType(widgetMsg).WithRepeated().WithNumber(1),
			api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
		)
	listNamesResp := api.NewTestMessage("ListNamesResponse").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(90).
		WithFields(
			api.NewTestField("names").WithType(api.TypezString).WithRepeated().WithNumber(1),
			api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
		)
	streamReq := api.NewTestMessage("StreamRequest").
		WithPackage("google.cloud.widget.v1").
		WithSourceFile("google/cloud/widget/v1/widget.proto").
		WithSourceLine(100).
		WithFields(
			api.NewTestField("stream").WithType(api.TypezString).WithRawDocumentation(" Stream name.\n"),
		)

	createMethod := api.NewTestMethod("CreateWidget").
		WithInput(createReq).
		WithOutput(widgetMsg).
		WithRawDocumentation(" Creates a [Widget][google.cloud.widget.v1.Widget].\n").
		WithRawMethodSignatures(
			"parent,widget,tags,labels,ttl,force",
			"parent,old_flag",
			"old_flag,parent", // conflicts with "parent,old_flag" (same types: string, string)
			"parent",          // omitted via OmittedRPCs signature
			"missing_field",   // ignored safely
		)
	deleteMethod := api.NewTestMethod("DeleteWidget").
		WithInput(deleteReq).
		WithOutput(emptyMsg).
		WithDeprecated(true).
		WithRawDocumentation(" Deletes a widget.\n").
		WithRawMethodSignatures("", "name")
	lroMethod := api.NewTestMethod("LongRunningCreate").
		WithInput(createReq).
		WithOutput(lroOpMsg).
		WithOperationInfo(api.NewTestOperationInfo(
			".google.cloud.widget.v1.Widget",
			".google.cloud.widget.v1.WidgetMetadata",
		)).
		WithRawDocumentation(" Starts long-running widget creation.\n").
		WithRawMethodSignatures("parent,widget")
	listMethod := api.NewTestMethod("ListWidgets").
		WithInput(listReq).
		WithOutput(listResp).
		WithRawDocumentation(" Lists widgets.\n").
		WithRawMethodSignatures("parent")
	listNamesMethod := api.NewTestMethod("ListNames").
		WithInput(listReq).
		WithOutput(listNamesResp).
		WithRawDocumentation(" Lists widget names.\n").
		WithRawMethodSignatures("parent")
	streamRead := api.NewTestMethod("WatchWidgets").
		WithInput(streamReq).
		WithOutput(widgetMsg).
		WithServerSideStreaming().
		WithRawDocumentation(" Streams widgets.\n").
		WithRawMethodSignatures("stream")
	bidiStream := api.NewTestMethod("SyncWidgets").
		WithInput(streamReq).
		WithOutput(widgetMsg).
		WithBidiStreaming().
		WithRawDocumentation(" Synchronizes widgets.\n")
	getIam := api.NewTestMethod("GetIamPolicy").
		WithInput(getIamReq).
		WithOutput(policyMsg).
		WithRawDocumentation(" Gets IAM policy.\n").
		WithRawMethodSignatures("resource")
	setIam := api.NewTestMethod("SetIamPolicy").
		WithInput(setIamReq).
		WithOutput(policyMsg).
		WithRawDocumentation(" Sets IAM policy.\n").
		WithRawMethodSignatures("resource,policy")

	svc := api.NewTestService("WidgetService").
		WithPackage("google.cloud.widget.v1").
		WithDefaultHost("widget.googleapis.com").
		WithRawDocumentation(" Manages [Widget][google.cloud.widget.v1.Widget] resources.\n").
		WithMethods(createMethod, deleteMethod, lroMethod, listMethod, listNamesMethod, streamRead, bidiStream, getIam, setIam)

	model := api.NewTestAPI(
		[]*api.Message{emptyMsg, durationMsg, lroOpMsg, policyMsg, getIamReq, setIamReq, widgetMsg, metaMsg, createReq, deleteReq, listReq, listResp, listNamesResp, streamReq},
		nil,
		[]*api.Service{svc},
	)
	model.WithSourceLocation("google.cloud.widget.v1.Widget", "google/cloud/widget/v1/widget.proto", 10)
	model.WithSourceLocation("google.cloud.widget.v1.WidgetMetadata", "google/cloud/widget/v1/widget.proto", 20)
	model.WithSourceLocation("google.cloud.widget.v1.CreateWidgetRequest", "google/cloud/widget/v1/widget.proto", 30)
	model.WithSourceLocation("google.cloud.widget.v1.DeleteWidgetRequest", "google/cloud/widget/v1/widget.proto", 60)
	model.WithSourceLocation("google.cloud.widget.v1.ListWidgetsRequest", "google/cloud/widget/v1/widget.proto", 70)
	model.WithSourceLocation("google.cloud.widget.v1.StreamRequest", "google/cloud/widget/v1/widget.proto", 100)
	model.WithSourceLocation("google.iam.v1.Policy", "google/iam/v1/policy.proto", 102)
	model.WithSourceLocation("google.iam.v1.GetIamPolicyRequest", "google/iam/v1/iam_policy.proto", 123)
	model.WithSourceLocation("google.iam.v1.SetIamPolicyRequest", "google/iam/v1/iam_policy.proto", 100)
	return model
}
