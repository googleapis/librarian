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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateService_Files(t *testing.T) {
	outDir := t.TempDir()

	// We need explicit Package and ID fields because we generate both messages
	// and services.
	iam := api.NewTestService("IAM").WithPackage("test")
	secretManager := api.NewTestService("SecretManagerService").WithPackage("test")
	clash0 := api.NewTestMessage("InstanceSettings").WithPackage("test")
	clash1 := api.NewTestService("instanceSettings").WithPackage("test")

	model := api.NewTestAPI([]*api.Message{clash0}, nil, []*api.Service{iam, secretManager, clash1})

	library := &config.Library{Swift: swiftConfig(t, nil)}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	expectedDir := filepath.Join(outDir, "Sources", "Test")
	wantFiles := []string{
		"IAM.swift",
		"Clients.swift",
		"SecretManagerService.swift",
		"SecretManagerService+Stub.swift",
		"SecretManagerService+Transport.swift",
		"SecretManagerService+Logging.swift",
		"SecretManagerService+Retry.swift",
		"InstanceSettings.swift",
		"instanceSettings+000.swift",
		"instanceSettings+Stub.swift",
		"instanceSettings+Transport.swift",
		"instanceSettings+Logging.swift",
		"instanceSettings+Retry.swift",
	}
	for _, expected := range wantFiles {
		filename := filepath.Join(expectedDir, expected)
		if _, err := os.Stat(filename); err != nil {
			t.Error(err)
		}
	}
}

func TestGenerateServiceSwift_SnippetReference(t *testing.T) {
	outDir := t.TempDir()

	// "Protocol" is a reserved word that gets mangled to "Protocol_"
	service := api.NewTestService("Protocol").WithPackage("google.cloud.test.v1")

	model := api.NewTestAPI(nil, nil, []*api.Service{service})

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	// The file name uses the unmangled name
	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "Protocol.swift")

	gotBlock := testhelper.ExtractBlock(t, contentStr, "public protocol ", "{")
	wantBlock := `public protocol ProtocolProtocol: Sendable {`
	if diff := cmp.Diff(wantBlock, gotBlock); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateService_Delegation(t *testing.T) {
	outDir := t.TempDir()

	request := api.NewTestMessage("Request").WithPackage("test")
	response := api.NewTestMessage("Response").WithPackage("test")
	iam := api.NewTestService("IAM").
		WithPackage("test").
		WithMethods(
			api.NewTestMethod("CreateRole").
				WithInput(request).
				WithOutput(response).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").Build()),
		)

	model := api.NewTestAPI([]*api.Message{request, response}, nil, []*api.Service{iam}).
		WithPackageName("google.cloud.test.v1")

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

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "IAM.swift")

	testhelper.CheckContains(t, "IAM.swift", contentStr,
		"let inner: any Clients.IAMStub",
		"var inner: any Clients.IAMStub = try Clients.IAMTransport(options)",
		"try await self.inner.createRole(request: request, options: options)",
	)

	transportContent := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "IAM+Transport.swift")
	wantNewRequest := "var req = try await self.inner.newRequest(percentEncodedPath: path, query: query, options: options)"
	testhelper.CheckContains(t, "IAM+Transport.swift", transportContent, wantNewRequest)
}

func TestGenerateService_SnippetFiles(t *testing.T) {
	outDir := t.TempDir()

	packageName := "google.cloud.test.v1"
	dummyMessage := api.NewTestMessage("DummyMessage").WithPackage(packageName)
	iam := api.NewTestService("IAM").WithPackage(packageName).WithMethods(
		api.NewTestMethod("CreateRole").
			WithInput(dummyMessage).
			WithVerb("POST").
			WithPathTemplate(api.NewPathTemplateBuilder().Build()),
	)
	secretManager := api.NewTestService("SecretManagerService").WithPackage(packageName).WithMethods(
		api.NewTestMethod("GetSecret").
			WithInput(dummyMessage).
			WithVerb("GET").
			WithPathTemplate(api.NewPathTemplateBuilder().Build()),
	)

	model := api.NewTestAPI([]*api.Message{dummyMessage}, nil, []*api.Service{iam, secretManager})

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	expectedDir := filepath.Join(outDir, "Snippets")
	expectedFiles := []string{
		"IAMQuickstart.swift",
		"SecretManagerServiceQuickstart.swift",
		"IAM_CreateRole.swift",
		"SecretManagerService_GetSecret.swift",
	}
	for _, expected := range expectedFiles {
		filename := filepath.Join(expectedDir, expected)
		if _, err := os.Stat(filename); err != nil {
			t.Error(err)
		}
	}
}

func TestGenerateService_WithImports(t *testing.T) {
	outDir := t.TempDir()

	externalMessage := api.NewTestMessage("ExternalMessage").
		WithPackage("google.cloud.external.v1")

	inputMessage := api.NewTestMessage("LocalMessage").
		WithPackage("google.cloud.test.v1").
		WithFields(
			api.NewTestField("ext_field").WithMessageType(externalMessage),
		)

	iam := api.NewTestService("IAM").
		WithPackage("google.cloud.test.v1").
		WithMethods(
			api.NewTestMethod("TestMethod").
				WithInput(inputMessage).
				WithOutput(externalMessage).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().Build()),
		)

	model := api.NewTestAPI([]*api.Message{inputMessage}, nil, []*api.Service{iam}).
		WithRegisteredMessages(externalMessage)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:               "GoogleGax",
			RequiredByServices: true,
		},
		{
			Name:               "GoogleAuth",
			RequiredByServices: true,
		},
		{
			ApiPackage: "google.cloud.external.v1",
			Name:       "GoogleCloudExternalV1",
		},
	})

	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "IAM.swift")

	expectedImports := `@_spi(GoogleCloudInternal) public import GoogleCloudExternalV1
@_spi(GoogleCloudInternal) public import GoogleGax`

	testhelper.CheckContains(t, "IAM.swift", contentStr, expectedImports)
}

func TestGenerateService_PathParameters(t *testing.T) {
	for _, test := range []struct {
		name      string
		path      *api.PathTemplate
		wantBlock string
	}{
		{
			name: "Nested",
			path: api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariableNamed("secret", "name").
				Build(),
			wantBlock: `let (path, query, configure) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void) in
        if let candidate = try { () throws -> (Swift.String, [URLQueryItem])? in
          guard
            let pathVariable0 = try GoogleGax._RoutingMatcher.pathValue(
              request.secret.map({ $0.name }),
              matching: [.singleWildcard],
              fieldName: "secret.name")
          else {
            return nil
          }
          let path = "/v1/\(pathVariable0)"
          let query = [
            URLQueryItem(name: "$alt", value: "json;enum-encoding=int"),
          ]
          return (path, query)
        }() {
          return (candidate.0, candidate.1, { $0.setMethod(.POST) })
        }
        var paths: [GoogleGax.PathMismatch] = []
        do {
          var builder = GoogleGax._PathMismatchBuilder()
          builder.maybeAdd(
            request.secret.map({ $0.name }),
            matching: [.singleWildcard],
            fieldName: "secret.name",
            expecting: "*"
          )
          paths.append(builder.build())
        }
        throw GoogleGax.RequestError.binding(GoogleGax.BindingError(paths: paths))
      }()`,
		},
		{
			name: "Plain",
			path: api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariableNamed("name").
				Build(),
			wantBlock: `let (path, query, configure) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void) in
        if let candidate = try { () throws -> (Swift.String, [URLQueryItem])? in
          guard
            let pathVariable0 = try GoogleGax._RoutingMatcher.pathValue(
              request.name as Swift.String?,
              matching: [.singleWildcard],
              fieldName: "name")
          else {
            return nil
          }
          let path = "/v1/\(pathVariable0)"
          let query = [
            URLQueryItem(name: "$alt", value: "json;enum-encoding=int"),
          ]
          return (path, query)
        }() {
          return (candidate.0, candidate.1, { $0.setMethod(.POST) })
        }
        var paths: [GoogleGax.PathMismatch] = []
        do {
          var builder = GoogleGax._PathMismatchBuilder()
          builder.maybeAdd(
            request.name as Swift.String?,
            matching: [.singleWildcard],
            fieldName: "name",
            expecting: "*"
          )
          paths.append(builder.build())
        }
        throw GoogleGax.RequestError.binding(GoogleGax.BindingError(paths: paths))
      }()`,
		},
		{
			name: "Multiple strings",
			path: api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithLiteral("projects").
				WithVariableNamed("project").
				WithLiteral("locations").
				WithVariableNamed("location").
				Build(),
			wantBlock: `let (path, query, configure) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void) in
        if let candidate = try { () throws -> (Swift.String, [URLQueryItem])? in
          guard
            let pathVariable0 = try GoogleGax._RoutingMatcher.pathValue(
              request.project as Swift.String?,
              matching: [.singleWildcard],
              fieldName: "project")
          else {
            return nil
          }
          guard
            let pathVariable1 = try GoogleGax._RoutingMatcher.pathValue(
              request.location,
              matching: [.singleWildcard],
              fieldName: "location")
          else {
            return nil
          }
          let path = "/v1/projects/\(pathVariable0)/locations/\(pathVariable1)"
          let query = [
            URLQueryItem(name: "$alt", value: "json;enum-encoding=int"),
          ]
          return (path, query)
        }() {
          return (candidate.0, candidate.1, { $0.setMethod(.POST) })
        }
        var paths: [GoogleGax.PathMismatch] = []
        do {
          var builder = GoogleGax._PathMismatchBuilder()
          builder.maybeAdd(
            request.project as Swift.String?,
            matching: [.singleWildcard],
            fieldName: "project",
            expecting: "*"
          )
          builder.maybeAdd(
            request.location,
            matching: [.singleWildcard],
            fieldName: "location",
            expecting: "*"
          )
          paths.append(builder.build())
        }
        throw GoogleGax.RequestError.binding(GoogleGax.BindingError(paths: paths))
      }()`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()

			secretMessage := api.NewTestMessage("Secret").
				WithPackage("google.cloud.secretmanager.v1").
				WithFields(
					api.NewTestField("name").WithType(api.TypezString),
				)

			requestMessage := api.NewTestMessage("CreateSecretRequest").
				WithPackage("google.cloud.secretmanager.v1").
				WithFields(
					api.NewTestField("name").WithType(api.TypezString),
					api.NewTestField("secret").
						WithMessageType(secretMessage).
						WithOptional(),
					api.NewTestField("project").WithType(api.TypezString),
					api.NewTestField("location").
						WithType(api.TypezString).
						WithOptional(),
				)

			iam := api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithMethods(
					api.NewTestMethod("CreateSecret").
						WithInput(requestMessage).
						WithVerb("POST").
						WithPathTemplate(test.path),
				)

			model := api.NewTestAPI([]*api.Message{requestMessage, secretMessage}, nil, []*api.Service{iam})

			library := &config.Library{
				Swift: swiftConfig(t, nil),
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}

			contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "SecretManagerService+Transport.swift")

			gotBlock := testhelper.ExtractBlock(t, contentStr, "let (path, query, configure) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void) in", "\n      }()")
			if diff := cmp.Diff(test.wantBlock, gotBlock); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerateService_Pagination(t *testing.T) {
	for _, test := range []struct {
		name              string
		optional          bool
		wantNextPageToken string
	}{
		{
			name:     "Required",
			optional: false,
			wantNextPageToken: `  public func _nextPageToken() -> Swift.String {
    return self.nextPageToken
  }`,
		},
		{
			name:     "Optional",
			optional: true,
			wantNextPageToken: `  public func _nextPageToken() -> Swift.String {
    return self.nextPageToken ?? ""
  }`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()

			secretType := api.NewTestMessage("Secret").
				WithPackage("google.cloud.secretmanager.v1")

			pageSizeField := api.NewTestField("page_size").WithType(api.TypezInt32)
			pageTokenField := api.NewTestField("page_token").WithType(api.TypezString)
			inputType := api.NewTestMessage("ListSecretsRequest").
				WithPackage("google.cloud.secretmanager.v1").
				WithFields(pageSizeField, pageTokenField)

			itemField := api.NewTestField("secrets").
				WithMessageType(secretType).
				WithRepeated()
			nextPageTokenField := api.NewTestField("next_page_token").
				WithType(api.TypezString)
			if test.optional {
				nextPageTokenField.WithOptional()
			}
			outputType := api.NewTestMessage("ListSecretsResponse").
				WithPackage("google.cloud.secretmanager.v1").
				WithFields(itemField, nextPageTokenField).
				WithPagination(nextPageTokenField, itemField)

			listSecrets := api.NewTestMethod("ListSecrets").
				WithDocumentation("Lists secrets.").
				WithInput(inputType).
				WithOutput(outputType).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("secrets").Build()).
				WithPagination(pageTokenField)

			iam := api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithMethods(listSecrets)

			model := api.NewTestAPI([]*api.Message{inputType, outputType, secretType}, nil, []*api.Service{iam})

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
				Swift: swiftCfg,
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}

			verifyGeneratedService(t, outDir)
			verifyGeneratedRequest(t, outDir)
			verifyGeneratedResponse(t, outDir, test.wantNextPageToken)
			verifyGeneratedMessage(t, outDir)
		})
	}
}

func verifyGeneratedService(t *testing.T, outDir string) {
	t.Helper()
	// Verify generated Service source code
	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "SecretManagerService.swift")

	gotMethodOverload := testhelper.ExtractBlock(t, contentStr, `  public func listSecretsByItems(
    request: ListSecretsRequest, options: `, "\n  }")
	wantMethodOverload := `  public func listSecretsByItems(
    request: ListSecretsRequest, options: GoogleGax.RequestOptions
) -> some AsyncSequence<Secret, any Swift.Error> & Sendable
 {
    let listRpc = { @Sendable (token: Swift.String) async throws -> GoogleCloudSecretmanagerV1.ListSecretsResponse in
      var request = request
      request.pageToken = token
      return try await self.listSecrets(request: request, options: options)
    }
    return GoogleGax.PaginatedResponseSequence(listRpc: listRpc, initialPageToken: request.pageToken)
  }`
	if diff := cmp.Diff(wantMethodOverload, gotMethodOverload); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func verifyGeneratedRequest(t *testing.T, outDir string) {
	t.Helper()
	// Verify generated Request and Response Messages source code
	msgContentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "ListSecretsRequest.swift")

	gotRequestMessage := testhelper.ExtractBlock(t, msgContentStr, "public struct ListSecretsRequest: ", "{")
	testhelper.CheckContains(t, "ListSecretsRequest declaration", gotRequestMessage,
		"Codable", "Equatable", "GoogleWKT._AnyPackable", "Sendable")
}

func verifyGeneratedResponse(t *testing.T, outDir string, wantNextPageToken string) {
	t.Helper()
	respContentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "ListSecretsResponse.swift")

	gotResponseMessage := testhelper.ExtractBlock(t, respContentStr, "public struct ListSecretsResponse: ", "{")
	testhelper.CheckContains(t, "ListSecretsResponse declaration", gotResponseMessage,
		"Codable", "Equatable", "GoogleWKT._AnyPackable", "Sendable")

	gotExtension := testhelper.ExtractBlock(t, respContentStr, "@_spi(GoogleCloudInternal)\nextension ListSecretsResponse: GoogleGax._PaginatedResponse {", "\n}")
	wantGetItems := `  public func _getPaginatedItems() -> [Secret] {
    return self.secrets
  }`
	testhelper.CheckContains(t, "ListSecretsResponse extension", gotExtension, wantGetItems, wantNextPageToken)
	testhelper.CheckContains(t, "ListSecretsResponse.swift", respContentStr, "import GoogleGax")
}

func verifyGeneratedMessage(t *testing.T, outDir string) {
	t.Helper()
	secretContentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "Secret.swift")
	testhelper.CheckNotContains(t, "Secret.swift", secretContentStr, "import GoogleGax")
}

func TestGenerateService_LRO(t *testing.T) {
	outDir := t.TempDir()

	operationType := api.NewTestMessage("Operation").
		WithPackage("google.longrunning")

	workflowType := api.NewTestMessage("Workflow").
		WithPackage("google.cloud.workflows.v1")

	metadataType := api.NewTestMessage("OperationMetadata").
		WithPackage("google.cloud.workflows.v1")

	inputType := api.NewTestMessage("CreateWorkflowRequest").
		WithPackage("google.cloud.workflows.v1")

	getOperationInputType := api.NewTestMessage("GetOperationRequest").
		WithPackage("google.longrunning")

	createWorkflow := api.NewTestMethod("CreateWorkflow").
		WithDocumentation("Creates a workflow.").
		WithInput(inputType).
		WithOutput(operationType).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("workflows").Build()).
		WithOperationInfo(api.NewTestOperationInfo(workflowType.ID(), metadataType.ID()))

	getOperation := api.NewTestMethod("GetOperation").
		WithInput(getOperationInputType).
		WithOutput(operationType).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("operations").Build())

	workflows := api.NewTestService("WorkflowsService").
		WithPackage("google.cloud.workflows.v1").
		WithMethods(createWorkflow, getOperation)

	model := api.NewTestAPI([]*api.Message{inputType, workflowType, metadataType}, nil, []*api.Service{workflows}).
		WithRegisteredMessages(operationType, getOperationInputType)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:               "GoogleGax",
			RequiredByServices: true,
		},
		{
			Name:               "GoogleAuth",
			RequiredByServices: true,
		},
		{
			ApiPackage: "google.longrunning",
			Name:       "GoogleCloudLongrunningV1",
		},
		{
			ApiPackage: "google.rpc",
			Name:       "GoogleRpc",
		},
	})

	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	content := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudWorkflowsV1", "WorkflowsService.swift")

	testhelper.CheckContains(t, "WorkflowsService.swift", content,
		"public import GoogleCloudLongrunningV1",
		"let pollingErrorPolicy: any GoogleGax.PollingErrorPolicy",
		"let pollingBackoffPolicy: any GoogleGax.PollingBackoffPolicy",
		"public func createWorkflowPollingUntilDone(request: CreateWorkflowRequest) async throws -> Workflow",
		"let extractStatus = { @Sendable (op: GoogleCloudLongrunningV1.Operation) throws -> GoogleGax._PollableOperationImpl<Workflow>.State in",
		"let poll = { @Sendable () async throws -> GoogleGax._PollableOperationImpl<Workflow>.State in",
		"self.getOperation(request: .init().with { $0.name = rawOp.name }, options: options)",
		"return try await poller.wait()",
	)
	testhelper.CheckNotContains(t, "WorkflowsService.swift", content, "GoogleRpc")

	transportContent := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudWorkflowsV1", "WorkflowsService+Transport.swift")
	testhelper.CheckContains(t, "WorkflowsService+Transport.swift", transportContent, "import GoogleRpc")

	got := testhelper.ExtractBlock(t, content, "GoogleGax._PollableOperationImpl(", "\n    )")
	want := `GoogleGax._PollableOperationImpl(
      initialState: initialState,
      polling: options.pollingErrorPolicy ?? self.pollingErrorPolicy,
      backoff: options.pollingBackoffPolicy ?? self.pollingBackoffPolicy,
      poll: poll,
    )`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateService_LRO_Empty(t *testing.T) {
	outDir := t.TempDir()

	operationType := api.NewTestMessage("Operation").
		WithPackage("google.longrunning")

	metadataType := api.NewTestMessage("OperationMetadata").
		WithPackage("google.cloud.workflows.v1")

	inputType := api.NewTestMessage("DeleteWorkflowRequest").
		WithPackage("google.cloud.workflows.v1")

	getOperationInputType := api.NewTestMessage("GetOperationRequest").
		WithPackage("google.longrunning")

	deleteWorkflow := api.NewTestMethod("DeleteWorkflow").
		WithDocumentation("Deletes a workflow.").
		WithInput(inputType).
		WithOutput(operationType).
		WithVerb("DELETE").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("workflows").Build()).
		WithOperationInfo(api.NewTestOperationInfo(".google.protobuf.Empty", metadataType.ID()))

	getOperation := api.NewTestMethod("GetOperation").
		WithInput(getOperationInputType).
		WithOutput(operationType).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("operations").Build())

	workflows := api.NewTestService("WorkflowsService").
		WithPackage("google.cloud.workflows.v1").
		WithMethods(deleteWorkflow, getOperation)

	model := api.NewTestAPI([]*api.Message{inputType, metadataType}, nil, []*api.Service{workflows}).
		WithRegisteredMessages(operationType, getOperationInputType)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			Name:               "GoogleGax",
			RequiredByServices: true,
		},
		{
			Name:               "GoogleAuth",
			RequiredByServices: true,
		},
		{
			ApiPackage: "google.longrunning",
			Name:       "GoogleCloudLongrunningV1",
		},
		{
			ApiPackage: "google.rpc",
			Name:       "GoogleRpc",
		},
	})

	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudWorkflowsV1", "WorkflowsService.swift")

	testhelper.CheckContains(t, "WorkflowsService.swift", contentStr,
		"public func deleteWorkflowPollingUntilDone(request: DeleteWorkflowRequest) async throws",
		"GoogleGax._PollableOperationImpl<Swift.Void>",
		"try await poller.wait()",
	)
}

func TestGenerateService_DiscoveryLRO(t *testing.T) {
	outDir := t.TempDir()

	operationType := api.NewTestMessage("Operation").
		WithPackage("google.cloud.compute.v1")

	inputType := api.NewTestMessage("InsertInstanceRequest").
		WithPackage("google.cloud.compute.v1")

	insertInstance := api.NewTestMethod("InsertInstance").
		WithDocumentation("Inserts an instance.").
		WithInput(inputType).
		WithOutput(operationType).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("instances").Build()).
		WithDiscoveryLro(api.NewTestDiscoveryLro("zone"))

	service := api.NewTestService("Instances").
		WithPackage("google.cloud.compute.v1").
		WithMethods(insertInstance)

	model := api.NewTestAPI([]*api.Message{inputType, operationType}, nil, []*api.Service{service}).
		WithPackageName("google.cloud.compute.v1")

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

	content := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudComputeV1", "Instances.swift")

	protocolBlock := testhelper.ExtractBlock(t, content, "public protocol InstancesProtocol: Sendable {", "}")
	testhelper.CheckContains(t, "Instances.swift protocol definition", protocolBlock, "func insertInstancePollingUntilDone(")
}

func TestGenerateDiscoveryService_Files(t *testing.T) {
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

	// Verify files
	expectedDir := filepath.Join(outDir, "Sources", "GoogleCloudComputeV1")

	for _, test := range []struct {
		filename    string
		serviceName string
		structName  string
	}{
		{
			filename:    "AcceleratorTypes+Requests.swift",
			serviceName: "AcceleratorTypes",
			structName:  "ListRequest",
		},
		{
			filename:    "Addresses+Requests.swift",
			serviceName: "Addresses",
			structName:  "DeleteRequest",
		},
		{
			filename:    "instances+Requests.swift",
			serviceName: "Instances",
			structName:  "GetRequest",
		},
	} {
		t.Run(test.serviceName, func(t *testing.T) {
			content := testhelper.ReadFile(t, expectedDir, test.filename)

			// Verify it contains an extension to the right ${ServiceName}Client type,
			// and the request struct definition appears in that file.
			testhelper.CheckContains(t, test.filename, content,
				fmt.Sprintf("extension %sClient {", test.serviceName),
				fmt.Sprintf("public struct %s: ", test.structName),
			)
		})
	}
}

func TestGenerateService_WildcardBodyOmitsPathFields(t *testing.T) {
	outDir := t.TempDir()

	secretMessage := api.NewTestMessage("Secret").
		WithPackage("google.cloud.secretmanager.v1").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)
	requestMessage := api.NewTestMessage("SecretRequest").
		WithPackage("google.cloud.secretmanager.v1").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("alternative_parent").WithType(api.TypezString),
			api.NewTestField("secret").
				WithMessageType(secretMessage).
				WithOptional(),
		)

	createSecret := api.NewTestMethod("CreateSecret").
		WithInput(requestMessage).
		WithBodyFieldPath("*").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("parent").Build())

	updateSecret := api.NewTestMethod("UpdateSecret").
		WithInput(requestMessage).
		WithBodyFieldPath("*").
		WithVerb("PATCH").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("secret", "name").Build())

	addSecretVersion := api.NewTestMethod("AddSecretVersion").
		WithInput(requestMessage).
		WithBodyFieldPath("*").
		WithBindings(
			api.NewPathBindingBuilder().WithVerb("POST").WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("parent").Build()).Build(),
			api.NewPathBindingBuilder().WithVerb("POST").WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("alternative_parent").Build()).Build(),
		)

	patchSecret := api.NewTestMethod("PatchSecret").
		WithInput(requestMessage).
		WithBodyFieldPath("secret").
		WithVerb("PATCH").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("parent").Build())

	service := api.NewTestService("SecretManagerService").
		WithPackage("google.cloud.secretmanager.v1").
		WithMethods(createSecret, updateSecret, addSecretVersion, patchSecret)

	model := api.NewTestAPI([]*api.Message{requestMessage, secretMessage}, nil, []*api.Service{service})

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	content := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudSecretmanagerV1", "SecretManagerService+Transport.swift")

	// The fields bound by the path template are not part of the request body.
	testhelper.CheckContains(t, "SecretManagerService+Transport.swift", content,
		`let (path, query, configure, omitted) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void, [Swift.String]) in`,
		`return (candidate.0, candidate.1, { $0.setMethod(.POST) }, ["parent"])`,
		`return (candidate.0, candidate.1, { $0.setMethod(.PATCH) }, ["secret.name"])`,
		`return (candidate.0, candidate.1, { $0.setMethod(.POST) }, ["alternativeParent"])`,
		`try req.setBody(json: request, omitting: omitted)`,
	)

	// Methods with a named body field keep the previous shape: the body is a separate field, it
	// cannot contain the path parameters.
	testhelper.CheckContains(t, "SecretManagerService+Transport.swift", content,
		`let (path, query, configure) = try { () throws -> (Swift.String, [URLQueryItem], (inout GoogleGax._HTTPClientRequest) -> Void) in`,
		`return (candidate.0, candidate.1, { $0.setMethod(.PATCH) })`,
		`try req.setBody(json: body)`,
	)

	testhelper.CheckNotContains(t, "SecretManagerService+Transport.swift", content, "try req.setBody(json: request)\n")
}

func TestGenerateServiceSwift_UnavailableStub(t *testing.T) {
	outDir := t.TempDir()
	service := api.NewTestService("Compute").WithPackage("google.cloud.compute.v1")
	model := api.NewTestAPI(nil, nil, []*api.Service{service})

	cfg := swiftConfig(t, nil)
	cfg.PerServiceTraits = true
	library := &config.Library{
		Swift: cfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudComputeV1", "Compute.swift")

	wantStub := `#else
@_spi(GoogleCloudInternal) public import GoogleGax

@available(*, unavailable, message: "Enable the 'Compute' trait in Package.swift to use this client.")
public final class ComputeClient: Sendable {
  @available(*, unavailable, message: "Enable the 'Compute' trait in Package.swift to use this client.")
  public init(_ options: GoogleGax.ClientOptions = .init()) throws {}
}
#endif`

	testhelper.CheckContains(t, "Compute.swift", contentStr, wantStub)
}

func TestGenerateServiceSwift_SkipStreamingMethods(t *testing.T) {
	outDir := t.TempDir()

	req := api.NewTestMessage("PredictRequest").WithPackage("google.cloud.prediction.v1")
	resp := api.NewTestMessage("PredictResponse").WithPackage("google.cloud.prediction.v1")

	unary := api.NewTestMethod("Predict").
		WithInput(req).
		WithOutput(resp).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("predict").Build())

	streaming := api.NewTestMethod("StreamPredict").
		WithInput(req).
		WithOutput(resp).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("streamPredict").Build()).
		WithServerSideStreaming()

	service := api.NewTestService("PredictionService").
		WithPackage("google.cloud.prediction.v1").
		WithMethods(unary, streaming)

	model := api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{service})

	library := &config.Library{Swift: swiftConfig(t, nil)}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudPredictionV1", "PredictionService.swift")
	testhelper.CheckContains(t, "PredictionService.swift", contentStr, "func predict(")
	testhelper.CheckNotContains(t, "PredictionService.swift", contentStr, "streamPredict")

	transportStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudPredictionV1", "PredictionService+Transport.swift")
	testhelper.CheckNotContains(t, "PredictionService+Transport.swift", transportStr, "streamPredict")

	// Verify snippets
	snippetsDir := filepath.Join(outDir, "Snippets")
	if _, err := os.Stat(filepath.Join(snippetsDir, "PredictionService_Predict.swift")); err != nil {
		t.Errorf("expected unary snippet to exist: %v", err)
	}
	testhelper.CheckFileNotExist(t, snippetsDir, "PredictionService_StreamPredict.swift")
}

func TestGenerateService_AutoPopulated(t *testing.T) {
	outDir := t.TempDir()

	reqIDField := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
	inputType := api.NewTestMessage("CreateResourceRequest").
		WithPackage("test").
		WithFields(reqIDField)

	optReqIDField := api.NewTestField("request_id").WithType(api.TypezString).WithOptional().WithAutoPopulated()
	optInputType := api.NewTestMessage("CreateResourceOptionalRequest").
		WithPackage("test").
		WithFields(optReqIDField)

	plainInputType := api.NewTestMessage("DeleteResourceRequest").
		WithPackage("test")

	responseType := api.NewTestMessage("CreateResourceResponse").
		WithPackage("test")

	createResource := api.NewTestMethod("CreateResource").
		WithInput(inputType).
		WithOutput(responseType).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().Build()).
		WithAutoPopulated(reqIDField)

	createResourceOptional := api.NewTestMethod("CreateResourceOptional").
		WithInput(optInputType).
		WithOutput(responseType).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().Build()).
		WithAutoPopulated(optReqIDField)

	deleteResource := api.NewTestMethod("DeleteResource").
		WithInput(plainInputType).
		WithOutput(responseType).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().Build())

	service := api.NewTestService("TestService").
		WithPackage("test").
		WithMethods(createResource, createResourceOptional, deleteResource)

	model := api.NewTestAPI([]*api.Message{inputType, optInputType, plainInputType, responseType}, nil, []*api.Service{service}).
		WithPackageName("test")

	library := &config.Library{Swift: swiftConfig(t, []config.SwiftDependency{
		{Name: "GoogleGax", RequiredByServices: true},
	})}

	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "Test", "TestService.swift")

	wantNonOptional := `  public func createResource(
    request: CreateResourceRequest, options: GoogleGax.RequestOptions
) async throws -> Test.CreateResourceResponse
 {
    var request = request
    if request.requestId.isEmpty {
      request.requestId = UUID().uuidString
    }
    return try await self.inner.createResource(request: request, options: options)
  }`
	wantOptional := `  public func createResourceOptional(
    request: CreateResourceOptionalRequest, options: GoogleGax.RequestOptions
) async throws -> Test.CreateResourceResponse
 {
    var request = request
    if request.requestId?.isEmpty ?? true {
      request.requestId = UUID().uuidString
    }
    return try await self.inner.createResourceOptional(request: request, options: options)
  }`
	wantPlain := `  public func deleteResource(
    request: DeleteResourceRequest, options: GoogleGax.RequestOptions
) async throws -> Test.CreateResourceResponse
 {
    try await self.inner.deleteResource(request: request, options: options)
  }`
	testhelper.CheckContains(t, "TestService.swift", contentStr, wantNonOptional, wantOptional, wantPlain)

	retryStr := testhelper.ReadFile(t, outDir, "Sources", "Test", "TestService+Retry.swift")
	testhelper.CheckContains(t, "TestService+Retry.swift", retryStr, "idempotent: true", "idempotent: false")
}

func TestGenerateService_HTTPBody(t *testing.T) {
	outDir := t.TempDir()
	httpBodyMsg := api.NewTestMessage("HttpBody").
		WithPackage("google.api").
		WithFields(
			api.NewTestField("content_type").WithType(api.TypezString),
			api.NewTestField("data").WithType(api.TypezBytes),
		)
	rawPredictReq := api.NewTestMessage("RawPredictRequest").
		WithPackage("google.cloud.aiplatform.v1").
		WithFields(
			api.NewTestField("endpoint").WithType(api.TypezString),
			api.NewTestField("http_body").WithMessageType(httpBodyMsg).WithOptional(),
		)
	emptyResp := api.NewTestMessage("Empty").
		WithPackage("google.protobuf")

	rawPredict := api.NewTestMethod("RawPredict").
		WithInput(rawPredictReq).
		WithOutput(httpBodyMsg).
		WithBodyFieldPath("http_body").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("endpoint").Build())
	directBody := api.NewTestMethod("UploadRaw").
		WithInput(httpBodyMsg).
		WithOutput(emptyResp).
		WithBodyFieldPath("*").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("upload").Build())
	service := api.NewTestService("PredictionService").
		WithPackage("google.cloud.aiplatform.v1").
		WithMethods(rawPredict, directBody)

	model := api.NewTestAPI([]*api.Message{rawPredictReq}, nil, []*api.Service{service}).
		WithRegisteredMessages(httpBodyMsg, emptyResp)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			ApiPackage: "google.api",
			Name:       "GoogleApi",
		},
	})
	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudAiplatformV1", "PredictionService+Transport.swift")
	testhelper.CheckContains(t, "PredictionService+Transport.swift", contentStr,
		`if let body = request.httpBody {
        req.setBody(data: body.data, ofContentType: body.contentType)
      }
      let raw = try await req.rpcRaw(timeout: options.attemptTimeout).get()
      return GoogleApi.HttpBody().with {
        $0.data = raw.data
        $0.contentType = raw.contentType
      }`,
		`req.setBody(data: request.data, ofContentType: request.contentType)`,
	)
	testhelper.CheckNotContains(t, "PredictionService+Transport.swift", contentStr, "req.setBody(json:")
}
