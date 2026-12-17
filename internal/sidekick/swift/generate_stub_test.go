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

package swift

import (
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateStub_Structure(t *testing.T) {
	outDir := t.TempDir()

	request := api.NewTestMessage("Request").WithPackage("test")
	response := api.NewTestMessage("Response").WithPackage("test")
	service := api.NewTestService("Protocol").
		WithPackage("google.cloud.test.v1").
		WithMethods(
			api.NewTestMethod("GetThing").
				WithInput(request).
				WithOutput(response).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().Build()),
		)

	model := api.NewTestAPI(nil, nil, []*api.Service{service}).
		WithRegisteredMessages(request, response)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:       "SomeTestPackage",
			ApiPackage: "test",
		},
	})
	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	stubContentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "Protocol+Stub.swift")

	got := testhelper.ExtractBlock(t, stubContentStr, `  protocol ProtocolStub: Sendable {`, "\n"+`  }`)
	want := `  protocol ProtocolStub: Sendable {
    func getThing(
    request: SomeTestPackage.Request, options: GoogleGax.RequestOptions
) async throws -> SomeTestPackage.Response

  }`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	transportContentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "Protocol+Transport.swift")

	got = testhelper.ExtractBlock(t, transportContentStr, `  final class ProtocolTransport: `, `HTTPClient`)
	want = `  final class ProtocolTransport: ProtocolStub {
    let inner: GoogleGax._HTTPClient`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, transportContentStr, `return try await req.rpc(`, ".get()\n    }")
	want = `return try await req.rpc(
        SomeTestPackage.Response.self, timeout: options.attemptTimeout
      ).get()
    }`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, transportContentStr, `URLQueryItem(name: "$alt",`, ")")
	want = `URLQueryItem(name: "$alt", value: "json;enum-encoding=int")`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateStub_QueryParameters(t *testing.T) {
	outDir := t.TempDir()

	oneof := api.NewTestOneOf("expiration").
		WithFields(
			api.NewTestField("ttl_days").WithType(api.TypezString),
		)

	request := api.NewTestMessage("Request").
		WithPackage("test").
		WithOneOfs(oneof).
		WithFields(
			api.NewTestField("project").WithType(api.TypezString),
			api.NewTestField("enable").WithType(api.TypezBool),
		)
	response := api.NewTestMessage("Response").WithPackage("test")

	getThing := api.NewTestMethod("GetThing").
		WithInput(request).
		WithOutput(response).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("projects").WithVariableNamed("project").Build()).
		WithQueryParameters("ttl_days", "enable")

	service := api.NewTestService("Service").
		WithPackage("test").
		WithMethods(getThing)

	model := api.NewTestAPI([]*api.Message{request, response}, nil, []*api.Service{service})

	swiftCfg := swiftConfig(t, []config.SwiftDependency{})
	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "Test", "Service+Transport.swift")

	got := testhelper.ExtractBlock(t, contentStr, `contentsOf: try encoder.encode(request.enable`, `)`)
	want := `contentsOf: try encoder.encode(request.enable, prefix: "enable")`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, contentStr, `request.expiration.flatMap {`, `prefix: "ttlDays")`)
	want = `request.expiration.flatMap { (oneof) -> Swift.String? in
                if case let .ttlDays(v) = oneof { v } else { nil }
              }, prefix: "ttlDays")`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, contentStr, `var query = [`, `query.append(`)
	want = `var query = [
            URLQueryItem(name: "$alt", value: "json;enum-encoding=int"),
          ]
          let encoder = GoogleGax._QueryParameterEncoder()
          query.append(`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateStub_Discovery(t *testing.T) {
	testdataDir, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: config.SpecDiscovery,
		ServiceConfig:       filepath.Join(testdataDir, "googleapis/google/cloud/compute/v1/small-compute_v1.yaml"),
		SpecificationSource: filepath.Join(testdataDir, "discovery/small-compute.v1.json"),
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:               "GoogleGax",
			RequiredByServices: true,
		},
		{
			Name:               "GoogleAuth",
			RequiredByServices: true,
		},
	})
	library := &config.Library{
		SpecificationFormat: config.SpecDiscovery,
		Swift:               swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	content := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudComputeV1", "Addresses+Transport.swift")
	got := testhelper.ExtractBlock(t, content, `URLQueryItem(name: "$alt",`, ")")
	want := `URLQueryItem(name: "$alt", value: "json")`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateStub_Grpc(t *testing.T) {
	outDir := t.TempDir()

	folder := api.NewTestMessage("Folder").
		WithPackage("google.storage.control.v2")
	createFolderRequest := api.NewTestMessage("CreateFolderRequest").
		WithPackage("google.storage.control.v2").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("folder").
				WithMessageType(folder).
				WithOptional(),
		)
	deleteFolderRequest := api.NewTestMessage("DeleteFolderRequest").
		WithPackage("google.storage.control.v2").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)
	empty := api.NewTestMessage("Empty").
		WithPackage("google.protobuf")
	operation := api.NewTestMessage("Operation").
		WithPackage("google.longrunning")
	getOperationRequest := api.NewTestMessage("GetOperationRequest").
		WithPackage("google.longrunning").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)

	deleteFolder := api.NewTestMethod("DeleteFolder").
		WithInput(deleteFolderRequest).
		WithOutput(empty).
		WithPathInfo(nil).
		ReturnEmpty().
		WithRouting(api.NewTestRoutingInfo("bucket", api.NewTestRoutingInfoVariant("name")))

	sourceGetOperation := api.NewTestMethod("GetOperation").
		WithInput(getOperationRequest).
		WithOutput(operation).
		WithPathInfo(nil)
	operationsService := api.NewTestService("Operations").
		WithPackage("google.longrunning").
		WithMethods(sourceGetOperation)

	getOperation := api.NewTestMethod("GetOperation").
		WithSourceMethod(sourceGetOperation).
		WithID(".google.longrunning.Operations.GetOperation")

	service := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithDefaultHost("storage.googleapis.com").
		WithMethods(
			api.NewTestMethod("CreateFolder").
				WithInput(createFolderRequest).
				WithOutput(folder).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithLiteral("projects").WithVariableNamed("parent").WithLiteral("folders").Build()),
			deleteFolder,
			getOperation,
		)

	model := api.NewTestAPI([]*api.Message{folder, createFolderRequest, deleteFolderRequest}, nil, []*api.Service{service}).
		WithRegisteredServices(operationsService).
		WithRegisteredMessages(empty, operation, getOperationRequest)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	module := &config.SwiftModule{
		Output:     outDir,
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	swiftPkg := swiftConfig(t, []config.SwiftDependency{
		{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
		{Name: "GoogleAuth", RequiredByServices: true},
	})
	swiftPkg.PackageNameOverride = "GoogleCloudStorage"
	swiftPkg.LibraryNameOverride = "GoogleCloudStorage"
	library := &config.Library{
		Name:  "google-cloud-storage",
		Swift: swiftPkg,
	}

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	stubStr := testhelper.ReadFile(t, outDir, "StorageControl+Stub.swift")
	testhelper.CheckContains(t, "StorageControl+Stub.swift", stubStr,
		"protocol StorageControlStub: Sendable {",
		"func createFolder(",
		"func deleteFolder(",
		"func getOperation(",
		"\nimport GoogleLongRunning\n",
	)
	testhelper.CheckNotContains(t, "StorageControl+Stub.swift", stubStr, "GoogleWKT", "GoogleRpc")

	transportStr := testhelper.ReadFile(t, outDir, "StorageControl+Transport.swift")

	testhelper.CheckContains(t, "StorageControl+Transport.swift", transportStr,
		"@_spi(GoogleCloudInternal) import GoogleGax",
		"\nimport GoogleLongRunning\n",
		"internal import StorageControlProtos",
		"internal import SwiftProtobuf",
		"final class StorageControlTransport: StorageControlStub {",
		"let inner: GoogleGaxGRPC._GRPCClient",
		`self.inner = try GoogleGaxGRPC._GRPCClient(`,
		`withDefaultEndpoint: "https://storage.googleapis.com"`,
		`clientHeader: Clients.clientHeader`,
		"let protoRequest = try request.toProto()",
		"GoogleGaxGRPC._RoutingMatcher.value(",
		`path: "/google.storage.control.v2.StorageControl/CreateFolder"`,
		"return try Folder(proto: protoResponse)",
		"let _: SwiftProtobuf.Google_Protobuf_Empty = try await self.inner.execute(",
		`path: "/google.storage.control.v2.StorageControl/DeleteFolder"`,
		`path: "/google.longrunning.Operations/GetOperation"`,
		`("parent",`,
		`("bucket",`,
	)
	testhelper.CheckNotContains(t, "StorageControl+Transport.swift", transportStr,
		"import GoogleAuth",
		"GoogleWKTConvert",
		"GoogleWKT",
	)
}

func TestGenerateStub_MultipleBindings(t *testing.T) {
	outDir := t.TempDir()

	request := api.NewTestMessage("Request").
		WithPackage("test").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
			api.NewTestField("parent").WithType(api.TypezString),
		)
	response := api.NewTestMessage("Response").
		WithPackage("test")

	getResource := api.NewTestMethod("GetResource").
		WithInput(request).
		WithOutput(response).
		WithBindings(
			api.NewPathBindingBuilder().
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("v1").
					WithVariableNamed("name").
					Build()).
				Build(),
			api.NewPathBindingBuilder().
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("v1").
					WithVariableNamed("parent").
					WithLiteral("resources").
					Build()).
				Build(),
		)

	service := api.NewTestService("Service").
		WithPackage("google.cloud.test.v1").
		WithMethods(getResource)

	model := api.NewTestAPI(nil, nil, []*api.Service{service}).
		WithRegisteredMessages(request, response)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:       "SomeTestPackage",
			ApiPackage: "test",
		},
	})
	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	transportStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "Service+Transport.swift")

	testhelper.CheckContains(t, "Service+Transport.swift", transportStr,
		"GoogleGax._RoutingMatcher.pathValue(",
		"GoogleGax._PathMismatchBuilder()",
		"builder.maybeAdd(",
		"throw GoogleGax.RequestError.binding(GoogleGax.BindingError(paths: paths))",
		"$0.setMethod(.GET)",
		"$0.setMethod(.POST)",
		"configure(&req)",
	)
}

func TestGenerateStub_GRPCClient_AdditionalBindingsRouting(t *testing.T) {
	outDir := t.TempDir()

	request := api.NewTestMessage("BillingRequest").
		WithPackage("google.cloud.billing.v1").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("destination_parent").WithType(api.TypezString),
		)
	response := api.NewTestMessage("BillingResponse").
		WithPackage("google.cloud.billing.v1")

	listAccounts := api.NewTestMethod("ListBillingAccounts").
		WithInput(request).
		WithOutput(response).
		WithBindings(
			newTestPathBinding("GET", api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("billingAccounts").Build()),
			newTestPathBinding("GET", api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("parent").WithLiteral("billingAccounts").Build()),
		)

	moveAccount := api.NewTestMethod("MoveBillingAccount").
		WithInput(request).
		WithOutput(response).
		WithBindings(
			newTestPathBinding("POST", api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("name").WithVerb("move").Build()),
			newTestPathBinding("GET", api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("destination_parent").WithVariableNamed("name").WithVerb("move").Build()),
		)

	explicitEmpty := api.NewTestMethod("ExplicitEmpty").
		WithInput(request).
		WithOutput(response).
		WithBindings(
			newTestPathBinding("GET", api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("billingAccounts").Build()),
			newTestPathBinding("GET", api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("parent").WithLiteral("billingAccounts").Build()),
		).
		WithRouting()

	service := api.NewTestService("CloudBilling").
		WithPackage("google.cloud.billing.v1").
		WithDefaultHost("cloudbilling.googleapis.com").
		WithMethods(listAccounts, moveAccount, explicitEmpty)

	model := api.NewTestAPI([]*api.Message{request, response}, nil, []*api.Service{service}).
		WithPackageName("google.cloud.billing.v1")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	module := &config.SwiftModule{
		Output:     outDir,
		ModuleType: "grpc-client",
		ModulePath: "CloudBillingProtos",
	}
	swiftPkg := swiftConfig(t, nil)
	swiftPkg.PackageNameOverride = "GoogleCloudBillingV1"
	swiftPkg.LibraryNameOverride = "GoogleCloudBillingV1"
	library := &config.Library{
		Name:  "google-cloud-billing-v1",
		Swift: swiftPkg,
	}

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	transportStr := testhelper.ReadFile(t, outDir, "CloudBilling+Transport.swift")

	for _, test := range []struct {
		method string
		want   string
	}{
		{
			method: "listBillingAccounts",
			want: `    public func listBillingAccounts(
    request: BillingRequest, options: GoogleGax.RequestOptions
) async throws -> BillingResponse
 {
      let routingParams = GoogleGaxGRPC._RoutingMatcher.format([
        ("parent",
          GoogleGaxGRPC._RoutingMatcher.value(
            request.parent,
            prefix: [],
            matching: [.multiWildcard, ],
            suffix: []
          )
        ),
      ])

      let protoRequest = try request.toProto()
      let protoResponse: CloudBillingProtos.Google_Cloud_Billing_V1_BillingResponse = try await self.inner.execute(
        path: "/google.cloud.billing.v1.CloudBilling/ListBillingAccounts",
        request: protoRequest,
        options: options,
        routingParams: routingParams
      )
      return try BillingResponse(proto: protoResponse)
    }`,
		},
		{
			method: "moveBillingAccount",
			want: `    public func moveBillingAccount(
    request: BillingRequest, options: GoogleGax.RequestOptions
) async throws -> BillingResponse
 {
      let routingParams = GoogleGaxGRPC._RoutingMatcher.format([
        ("name",
          GoogleGaxGRPC._RoutingMatcher.value(
            request.name,
            prefix: [],
            matching: [.multiWildcard, ],
            suffix: []
          )
        ),
        ("destination_parent",
          GoogleGaxGRPC._RoutingMatcher.value(
            request.destinationParent,
            prefix: [],
            matching: [.multiWildcard, ],
            suffix: []
          )
        ),
      ])

      let protoRequest = try request.toProto()
      let protoResponse: CloudBillingProtos.Google_Cloud_Billing_V1_BillingResponse = try await self.inner.execute(
        path: "/google.cloud.billing.v1.CloudBilling/MoveBillingAccount",
        request: protoRequest,
        options: options,
        routingParams: routingParams
      )
      return try BillingResponse(proto: protoResponse)
    }`,
		},
		{
			method: "explicitEmpty",
			want: `    public func explicitEmpty(
    request: BillingRequest, options: GoogleGax.RequestOptions
) async throws -> BillingResponse
 {

      let protoRequest = try request.toProto()
      let protoResponse: CloudBillingProtos.Google_Cloud_Billing_V1_BillingResponse = try await self.inner.execute(
        path: "/google.cloud.billing.v1.CloudBilling/ExplicitEmpty",
        request: protoRequest,
        options: options
      )
      return try BillingResponse(proto: protoResponse)
    }`,
		},
	} {
		t.Run(test.method, func(t *testing.T) {
			got := testhelper.ExtractBlock(t, transportStr, "    public func "+test.method+"(", "\n    }")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
	testhelper.CheckNotContains(t, "CloudBilling+Transport.swift", transportStr,
		"Foundation", "GoogleWKTConvert", "SwiftProtobuf", "GoogleWKT")
	testhelper.CheckContains(t, "CloudBilling+Transport.swift", transportStr,
		"internal import CloudBillingProtos\n\nextension Clients {")
}

func TestGenerateStub_TightenedImports(t *testing.T) {
	t.Run("stub retry and logging use StubImports on HTTP service", func(t *testing.T) {
		outDir := t.TempDir()
		extIn := api.NewTestMessage("ExtReq").WithPackage("example.extin")
		sigExt := api.NewTestMessage("SigExt").WithPackage("example.sig")
		sigField := api.NewTestField("sig").WithMessageType(sigExt)
		empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
		lroResp := api.NewTestMessage("LroResp").WithPackage("google.cloud.test.v1")
		lroMeta := api.NewTestMessage("LroMeta").WithPackage("google.cloud.test.v1")
		lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")

		deleteMethod := api.NewTestMethod("Delete").
			WithInput(extIn).
			WithOutput(empty).
			ReturnEmpty().
			WithVerb("DELETE").
			WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("items").Build())
		startMethod := api.NewTestMethod("Start").
			WithInput(api.NewTestMessage("StartReq").WithPackage("google.cloud.test.v1").WithFields(sigField)).
			WithOutput(lroOp).
			WithVerb("POST").
			WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("start").Build()).
			WithOperationInfo(api.NewTestOperationInfo(lroResp.ID(), lroMeta.ID())).
			WithSignatures(api.NewTestMethodSignature().WithFields(sigField))

		svc := api.NewTestService("TestService").
			WithPackage("google.cloud.test.v1").
			WithMethods(deleteMethod, startMethod)
		model := api.NewTestAPI([]*api.Message{startMethod.InputType(), lroResp, lroMeta}, nil, []*api.Service{svc}).
			WithPackageName("google.cloud.test.v1").
			WithRegisteredMessages(extIn, sigExt, empty, lroOp)
		if err := api.CrossReference(model); err != nil {
			t.Fatal(err)
		}

		library := &config.Library{
			Swift: swiftConfig(t, []config.SwiftDependency{
				{Name: "GoogleExtIn", ApiPackage: "example.extin"},
				{Name: "GoogleSig", ApiPackage: "example.sig"},
				{Name: "GoogleGax", RequiredByServices: true},
				{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
				{Name: "GoogleRpc", ApiPackage: "google.rpc"},
			}),
		}
		if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
			t.Fatal(err)
		}

		for _, file := range []string{"TestService+Stub.swift", "TestService+Retry.swift", "TestService+Logging.swift"} {
			got := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", file)
			testhelper.CheckContains(t, file, got, "\nimport GoogleExtIn\n", "\nimport GoogleLongRunning\n")
			testhelper.CheckNotContains(t, file, got, "GoogleRpc", "GoogleWKT", "GoogleSig")
		}
	})

	for _, test := range []struct {
		name             string
		perServiceTraits bool
		extraDeps        []config.SwiftDependency
		buildModel       func() *api.API
		wantLines        []string
		unwant           []string
	}{
		{
			name: "grpc plain omits GoogleWKTConvert and SwiftProtobuf",
			buildModel: func() *api.API {
				req := api.NewTestMessage("Req").WithPackage("test")
				resp := api.NewTestMessage("Resp").WithPackage("test")
				m := api.NewTestMethod("Get").WithInput(req).WithOutput(resp).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).WithPackageName("test")
			},
			wantLines: []string{"internal import TestProtos"},
			unwant:    []string{"GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf"},
		},
		{
			name: "grpc empty return imports SwiftProtobuf without GoogleWKTConvert",
			buildModel: func() *api.API {
				req := api.NewTestMessage("Req").WithPackage("test")
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Delete").WithInput(req).WithOutput(empty).ReturnEmpty().WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(empty)
			},
			wantLines: []string{"internal import SwiftProtobuf"},
			unwant:    []string{"GoogleWKT", "GoogleWKTConvert"},
		},
		{
			name: "grpc wkt input imports GoogleWKT and GoogleWKTConvert without SwiftProtobuf",
			buildModel: func() *api.API {
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				resp := api.NewTestMessage("Resp").WithPackage("test")
				m := api.NewTestMethod("Send").WithInput(wktIn).WithOutput(resp).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{resp}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn)
			},
			wantLines: []string{"import GoogleWKT", "@_spi(GoogleCloudInternal) import GoogleWKTConvert"},
			unwant:    []string{"SwiftProtobuf"},
		},
		{
			name: "grpc non-empty wkt output imports GoogleWKT and GoogleWKTConvert without SwiftProtobuf",
			buildModel: func() *api.API {
				req := api.NewTestMessage("Req").WithPackage("test")
				wktOut := api.NewTestMessage("Duration").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Fetch").WithInput(req).WithOutput(wktOut).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktOut)
			},
			wantLines: []string{"import GoogleWKT", "@_spi(GoogleCloudInternal) import GoogleWKTConvert"},
			unwant:    []string{"SwiftProtobuf"},
		},
		{
			name: "grpc wkt input with empty return imports GoogleWKT GoogleWKTConvert and SwiftProtobuf",
			buildModel: func() *api.API {
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Clear").WithInput(wktIn).WithOutput(empty).ReturnEmpty().WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI(nil, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn, empty)
			},
			wantLines: []string{"import GoogleWKT", "@_spi(GoogleCloudInternal) import GoogleWKTConvert", "internal import SwiftProtobuf"},
		},
		{
			name:             "grpc per-service gated transport omits unused WKT imports",
			perServiceTraits: true,
			buildModel: func() *api.API {
				req := api.NewTestMessage("Req").WithPackage("test")
				resp := api.NewTestMessage("Resp").WithPackage("test")
				m := api.NewTestMethod("Get").WithInput(req).WithOutput(resp).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).WithPackageName("test")
			},
			wantLines: []string{"#if Svc\n@_spi(GoogleCloudInternal) import GoogleGax", "internal import TestProtos", "#endif"},
			unwant:    []string{"GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf"},
		},
		{
			name:             "grpc per-service gated transport places needed imports inside #if block",
			perServiceTraits: true,
			extraDeps: []config.SwiftDependency{
				{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
			},
			buildModel: func() *api.API {
				req := api.NewTestMessage("Req").WithPackage("test")
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				clearMethod := api.NewTestMethod("Clear").WithInput(wktIn).WithOutput(empty).ReturnEmpty().WithPathInfo(nil)
				startMethod := api.NewTestMethod("Start").WithInput(req).WithOutput(op).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(clearMethod, startMethod)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn, empty, op)
			},
			wantLines: []string{
				"#if Svc\n@_spi(GoogleCloudInternal) import GoogleGax\n@_spi(GoogleCloudInternal) import GoogleGaxGRPC\nimport GoogleLongRunning\nimport GoogleWKT\ninternal import TestProtos\n@_spi(GoogleCloudInternal) import GoogleWKTConvert\ninternal import SwiftProtobuf",
				"#endif",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			cfg := swiftConfig(t, test.extraDeps)
			cfg.PerServiceTraits = test.perServiceTraits
			library := &config.Library{Swift: cfg}
			module := &config.SwiftModule{
				Output:     outDir,
				ModuleType: "grpc-client",
				ModulePath: "TestProtos",
			}
			if err := Generate(t.Context(), model, outDir, library, module); err != nil {
				t.Fatal(err)
			}

			got := testhelper.ReadFile(t, outDir, "Svc+Transport.swift")
			testhelper.CheckContains(t, "Svc+Transport.swift", got, test.wantLines...)
			testhelper.CheckNotContains(t, "Svc+Transport.swift", got, test.unwant...)
		})
	}
}
