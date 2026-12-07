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

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateStorage_MultiModel(t *testing.T) {
	outDir := t.TempDir()

	// Storage v2 Messages & Service (Data/Metadata subset)
	bucket := api.NewTestMessage("Bucket").WithPackage("google.storage.v2")
	createBucketRequest := api.NewTestMessage("CreateBucketRequest").
		WithPackage("google.storage.v2").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("bucket_id").WithType(api.TypezString),
		)
	listBucketsRequest := api.NewTestMessage("ListBucketsRequest").
		WithPackage("google.storage.v2").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("page_size").WithType(api.TypezInt32),
			api.NewTestField("page_token").WithType(api.TypezString),
		)

	listBucketsResponse := api.NewTestMessage("ListBucketsResponse").
		WithPackage("google.storage.v2").
		WithFields(
			api.NewTestField("buckets").
				WithMessageType(bucket).
				WithRepeated(),
			api.NewTestField("next_page_token").WithType(api.TypezString),
		)

	storageService := api.NewTestService("Storage").
		WithPackage("google.storage.v2").
		WithMethods(
			api.NewTestMethod("CreateBucket").
				WithInput(createBucketRequest).
				WithOutput(bucket).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithVariableNamed("parent").WithLiteral("buckets").Build()),
			api.NewTestMethod("ListBuckets").
				WithInput(listBucketsRequest).
				WithOutput(listBucketsResponse).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithVariableNamed("parent").WithLiteral("buckets").Build()),
		).
		WithDefaultHost("storage.googleapis.com")

	storageModel := api.NewTestAPI([]*api.Message{bucket, createBucketRequest, listBucketsRequest, listBucketsResponse}, nil, []*api.Service{storageService})
	if err := api.CrossReference(storageModel); err != nil {
		t.Fatal(err)
	}
	api.UpdateMethodPagination(nil, storageModel)

	// StorageControl Messages & Service
	folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
	createFolderRequest := api.NewTestMessage("CreateFolderRequest").
		WithPackage("google.storage.control.v2").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("folder_id").WithType(api.TypezString),
			api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated(),
		)
	policy := api.NewTestMessage("Policy").WithPackage("google.iam.v1")
	getIamPolicyRequest := api.NewTestMessage("GetIamPolicyRequest").
		WithPackage("google.iam.v1").
		WithFields(
			api.NewTestField("resource").WithType(api.TypezString),
		)
	renameFolderRequest := api.NewTestMessage("RenameFolderRequest").
		WithPackage("google.storage.control.v2").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)
	renameFolderMetadata := api.NewTestMessage("RenameFolderMetadata").
		WithPackage("google.storage.control.v2")
	operation := api.NewTestMessage("Operation").
		WithPackage("google.longrunning")
	getOperationRequest := api.NewTestMessage("GetOperationRequest").
		WithPackage("google.longrunning").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString),
		)

	controlService := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(
			api.NewTestMethod("CreateFolder").
				WithInput(createFolderRequest).
				WithOutput(folder).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithVariableNamed("parent").WithLiteral("folders").Build()).
				WithAutoPopulated(createFolderRequest.Fields()[2]),
			api.NewTestMethod("GetIamPolicy").
				WithInput(getIamPolicyRequest).
				WithOutput(policy).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithVariableNamed("resource").WithLiteral(":getIamPolicy").Build()),
			api.NewTestMethod("RenameFolder").
				WithInput(renameFolderRequest).
				WithOutput(operation).
				WithVerb("POST").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithVariableNamed("name").WithLiteral(":rename").Build()).
				WithOperationInfo(api.NewTestOperationInfo(folder.ID(), renameFolderMetadata.ID())),
			api.NewTestMethod("GetOperation").
				WithInput(getOperationRequest).
				WithOutput(operation).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("operations").Build()),
		).
		WithDefaultHost("storage.googleapis.com")

	controlModel := api.NewTestAPI([]*api.Message{folder, createFolderRequest, renameFolderRequest, renameFolderMetadata}, nil, []*api.Service{controlService}).
		WithRegisteredMessages(policy, getIamPolicyRequest, operation, getOperationRequest)
	if err := api.CrossReference(controlModel); err != nil {
		t.Fatal(err)
	}

	// Module definitions
	storageModule := &config.SwiftModule{
		Output:          filepath.Join(outDir, "Storage"),
		ModuleType:      "grpc-client",
		ModulePath:      "StorageProtos",
		IdempotencyHook: "resolveIdempotency",
	}
	controlModule := &config.SwiftModule{
		Output:     filepath.Join(outDir, "Control"),
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}

	swiftPkg := swiftConfig(t, []config.SwiftDependency{
		{Name: "GoogleGax", RequiredByServices: true},
		{Name: "GoogleAuth", RequiredByServices: true},
		{Name: "GoogleIAMV1", ApiPackage: "google.iam.v1"},
		{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
	})
	swiftPkg.PackageNameOverride = "GoogleCloudStorage"
	swiftPkg.LibraryNameOverride = "GoogleCloudStorage"
	library := &config.Library{
		Name:          "google-cloud-storage",
		CopyrightYear: "2026",
		Swift:         swiftPkg,
	}

	if err := Generate(t.Context(), storageModel.Filter(nil), storageModule.Output, library, storageModule); err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), controlModel.Filter(nil), controlModule.Output, library, controlModule); err != nil {
		t.Fatal(err)
	}
	if err := GenerateStorage(t.Context(), filepath.Join(outDir, "Control"), storageModel, storageModule, controlModel, controlModule, library); err != nil {
		t.Fatal(err)
	}

	// 1. Verify StorageControlProtocol.swift in Control/
	protocolStr := testhelper.ReadFile(t, outDir, "Control", "StorageControlProtocol.swift")

	testhelper.CheckContains(t, "StorageControlProtocol.swift", protocolStr,
		"// Copyright 2026 Google LLC",
		"public protocol StorageControlProtocol: Sendable {",
		"func createBucket(",
		"func listBuckets(",
		"func createFolder(",
		"func getIamPolicy(",
		"request: ListBucketsRequest, options: GoogleGax.RequestOptions",
		"some AsyncSequence<Bucket, any Swift.Error> & Sendable",
		"return GoogleGax.PaginatedResponseSequence(listRpc: listRpc, initialPageToken: request.pageToken)",
		"public import GoogleIAMV1",
		"public import GoogleGax",
		"func createBucket(request: CreateBucketRequest) async throws",
		"func listBucketsByItems(\n  request: ListBucketsRequest\n)",
		"self.listBucketsByItems(request: request, options: .init())",
		"func renameFolderPollingUntilDone(request: RenameFolderRequest) async throws -> Folder",
		"renameFolderPollingUntilDone(",
		"request: RenameFolderRequest, options: GoogleGax.RequestOptions",
		") async throws -> Folder",
		"extension StorageControlProtocol {",
		"try await self.createBucket(request: request, options: .init())",
		"return try await self.renameFolderPollingUntilDone(request: request, options: .init())",
	)
	testhelper.CheckNotContains(t, "StorageControlProtocol.swift", protocolStr, "import GoogleAuth", "Foundation")

	// 2. Verify StorageControlClient.swift in Control/
	clientStr := testhelper.ReadFile(t, outDir, "Control", "StorageControlClient.swift")

	wantCreateFolder := `  public func createFolder(
    request: CreateFolderRequest, options: GoogleGax.RequestOptions
) async throws -> Folder
 {
    var request = request
    if request.requestId.isEmpty {
      request.requestId = UUID().uuidString
    }
    return try await self.control.createFolder(request: request, options: options)
  }`
	testhelper.CheckContains(t, "StorageControlClient.swift", clientStr,
		"// Copyright 2026 Google LLC",
		"public final class StorageControlClient: StorageControlProtocol, Sendable {",
		"@_spi(GoogleCloudInternal) public import GoogleGax",
		"@_spi(GoogleCloudInternal) public import GoogleIAMV1",
		"// limitations under the License.\n\nimport Foundation\n@_spi(GoogleCloudInternal) public import GoogleGax",
		"private let storage: any Clients.StorageStub",
		"private let control: any Clients.StorageControlStub",
		"let pollingErrorPolicy: any GoogleGax.PollingErrorPolicy",
		"let pollingBackoffPolicy: any GoogleGax.PollingBackoffPolicy",
		"let sharedGrpcClient = try GoogleGaxGRPC._GRPCClient(",
		`withDefaultEndpoint: "https://storage.googleapis.com"`,
		`clientHeader: Clients.clientHeader`,
		"options.retryPolicy = StorageBaseRetryPolicy.defaultPolicy",
		"self.pollingErrorPolicy = options.pollingErrorPolicy",
		"self.pollingBackoffPolicy = options.pollingBackoffPolicy",
		"var storageStub: any Clients.StorageStub = Clients.StorageTransport(sharedGrpcClient)",
		"var controlStub: any Clients.StorageControlStub = Clients.StorageControlTransport(sharedGrpcClient)",
		"storageStub = Clients.StorageRetry(storageStub, options: options)",
		"controlStub = Clients.StorageControlRetry(controlStub, options: options)",
		"try await self.storage.createBucket(request: request, options: options)",
		"try await self.control.getIamPolicy(request: request, options: options)",
		wantCreateFolder,
		"public func renameFolderPollingUntilDone(",
		"request: RenameFolderRequest, options: GoogleGax.RequestOptions",
		"let rawOp = try await self.renameFolder(request: request, options: options)",
		"let op = try await self.getOperation(request: .init().with { $0.name = rawOp.name }, options: options)",
		"return try await poller.wait()",
	)
	testhelper.CheckNotContains(t, "StorageControlClient.swift", clientStr, "import GoogleAuth")

	// 3. Verify Storage+Stub.swift, Storage+Transport.swift, and Storage+Retry.swift generated in Storage/
	storageStubStr := testhelper.ReadFile(t, outDir, "Storage", "Storage+Stub.swift")
	testhelper.CheckContains(t, "Storage+Stub.swift", storageStubStr, "protocol StorageStub")

	storageTransportStr := testhelper.ReadFile(t, outDir, "Storage", "Storage+Transport.swift")
	testhelper.CheckContains(t, "Storage+Transport.swift", storageTransportStr,
		"class StorageTransport: StorageStub",
		`path: "/google.storage.v2.Storage/CreateBucket"`,
	)
	testhelper.CheckNotContains(t, "Storage+Transport.swift", storageTransportStr, "import GoogleAuth")

	// 4. Verify StorageControl+Stub.swift, StorageControl+Transport.swift, and StorageControl+Retry.swift generated in Control/
	controlStubStr := testhelper.ReadFile(t, outDir, "Control", "StorageControl+Stub.swift")
	testhelper.CheckContains(t, "StorageControl+Stub.swift", controlStubStr, "protocol StorageControlStub")

	controlTransportStr := testhelper.ReadFile(t, outDir, "Control", "StorageControl+Transport.swift")
	testhelper.CheckNotContains(t, "StorageControl+Transport.swift", controlTransportStr, "import GoogleAuth")

	// 5. Verify Storage+Retry.swift contains idempotency hook call
	storageRetryStr := testhelper.ReadFile(t, outDir, "Storage", "Storage+Retry.swift")
	wantHook := "let options = request.resolveIdempotency(options: options)"
	testhelper.CheckContains(t, "Storage+Retry.swift", storageRetryStr, wantHook)

	// 6. Verify StorageControl+Retry.swift does NOT contain idempotency hook call
	controlRetryStr := testhelper.ReadFile(t, outDir, "Control", "StorageControl+Retry.swift")
	testhelper.CheckNotContains(t, "StorageControl+Retry.swift", controlRetryStr, wantHook)

	for _, file := range []struct {
		name     string
		content  string
		want     []string
		unwanted []string
	}{
		{
			name:     "Storage+Stub.swift",
			content:  storageStubStr,
			unwanted: []string{"GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf", "GoogleRpc"},
		},
		{
			name:     "Storage+Transport.swift",
			content:  storageTransportStr,
			unwanted: []string{"GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf", "GoogleRpc"},
		},
		{
			name:     "Storage+Retry.swift",
			content:  storageRetryStr,
			unwanted: []string{"GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf", "GoogleRpc"},
		},
		{
			name:     "StorageControl+Stub.swift",
			content:  controlStubStr,
			want:     []string{"import GoogleIAMV1", "import GoogleLongRunning"},
			unwanted: []string{"GoogleRpc", "GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf"},
		},
		{
			name:     "StorageControl+Transport.swift",
			content:  controlTransportStr,
			want:     []string{"import GoogleIAMV1", "import GoogleLongRunning"},
			unwanted: []string{"GoogleRpc", "GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf"},
		},
		{
			name:     "StorageControl+Retry.swift",
			content:  controlRetryStr,
			want:     []string{"import GoogleIAMV1", "import GoogleLongRunning"},
			unwanted: []string{"GoogleRpc", "GoogleWKT", "GoogleWKTConvert", "SwiftProtobuf"},
		},
	} {
		testhelper.CheckContains(t, file.name, file.content, file.want...)
		testhelper.CheckNotContains(t, file.name, file.content, file.unwanted...)
	}
}

func TestGenerateStorage_FoundationImportWithoutAutoPopulatedFields(t *testing.T) {
	outDir := t.TempDir()

	bucket := api.NewTestMessage("Bucket").WithPackage("google.storage.v2")
	getBucketRequest := api.NewTestMessage("GetBucketRequest").WithPackage("google.storage.v2")
	storageService := api.NewTestService("Storage").
		WithPackage("google.storage.v2").
		WithMethods(
			api.NewTestMethod("GetBucket").
				WithInput(getBucketRequest).
				WithOutput(bucket).
				WithPathInfo(nil),
		)
	storageModel := api.NewTestAPI([]*api.Message{bucket, getBucketRequest}, nil, []*api.Service{storageService}).
		WithPackageName("google.storage.v2")
	if err := api.CrossReference(storageModel); err != nil {
		t.Fatal(err)
	}

	folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
	getFolderRequest := api.NewTestMessage("GetFolderRequest").WithPackage("google.storage.control.v2")
	controlService := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(
			api.NewTestMethod("GetFolder").
				WithInput(getFolderRequest).
				WithOutput(folder).
				WithPathInfo(nil),
		)
	controlModel := api.NewTestAPI([]*api.Message{folder, getFolderRequest}, nil, []*api.Service{controlService}).
		WithPackageName("google.storage.control.v2")
	if err := api.CrossReference(controlModel); err != nil {
		t.Fatal(err)
	}

	storageModule := &config.SwiftModule{
		Output:     filepath.Join(outDir, "Storage"),
		ModuleType: "grpc-client",
		ModulePath: "StorageProtos",
	}
	controlModule := &config.SwiftModule{
		Output:     filepath.Join(outDir, "Control"),
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	swiftPkg := swiftConfig(t, []config.SwiftDependency{
		{Name: "GoogleGax", RequiredByServices: true},
	})
	swiftPkg.PackageNameOverride = "GoogleCloudStorage"
	swiftPkg.LibraryNameOverride = "GoogleCloudStorage"
	library := &config.Library{
		Name:          "google-cloud-storage",
		CopyrightYear: "2026",
		Swift:         swiftPkg,
	}

	if err := GenerateStorage(t.Context(), filepath.Join(outDir, "Control"), storageModel, storageModule, controlModel, controlModule, library); err != nil {
		t.Fatal(err)
	}

	clientContent := testhelper.ReadFile(t, outDir, "Control", "StorageControlClient.swift")
	testhelper.CheckNotContains(t, "StorageControlClient.swift", clientContent, "Foundation")
	testhelper.CheckContains(t, "StorageControlClient.swift", clientContent,
		"// limitations under the License.\n\n@_spi(GoogleCloudInternal) public import GoogleGax",
	)
}

func TestStorageAnnotations_HasAutoPopulatedFields(t *testing.T) {
	annotateStorageModel := func(t *testing.T, svcName, pkg string, hasAuto, streaming bool) *api.API {
		t.Helper()
		requestID := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
		req := api.NewTestMessage("Request").WithPackage(pkg).WithFields(requestID)
		resp := api.NewTestMessage("Response").WithPackage(pkg)
		method := api.NewTestMethod("Mutate").
			WithInput(req).
			WithOutput(resp).
			WithVerb("POST").
			WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v2").WithLiteral("mutate").Build())
		if hasAuto {
			method = method.WithAutoPopulated(requestID)
		}
		if streaming {
			method = method.WithServerSideStreaming()
		}
		svc := api.NewTestService(svcName).WithPackage(pkg).WithMethods(method)
		model := api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).WithPackageName(pkg)
		if err := api.CrossReference(model); err != nil {
			t.Fatal(err)
		}
		c := newTestCodec(t, model, nil)
		if err := c.annotateModel(); err != nil {
			t.Fatal(err)
		}
		return model
	}

	for _, test := range []struct {
		name  string
		build func(t *testing.T) *storageAnnotations
		want  bool
	}{
		{
			name:  "nil models",
			build: func(*testing.T) *storageAnnotations { return &storageAnnotations{} },
			want:  false,
		},
		{
			name: "storage only auto-populated with nil control",
			build: func(t *testing.T) *storageAnnotations {
				return &storageAnnotations{
					Storage: annotateStorageModel(t, "Storage", "google.storage.v2", true, false),
				}
			},
			want: true,
		},
		{
			name: "control only auto-populated with nil storage",
			build: func(t *testing.T) *storageAnnotations {
				return &storageAnnotations{
					Control: annotateStorageModel(t, "StorageControl", "google.storage.control.v2", true, false),
				}
			},
			want: true,
		},
		{
			name: "neither service has auto-populated fields",
			build: func(t *testing.T) *storageAnnotations {
				return &storageAnnotations{
					Storage: annotateStorageModel(t, "Storage", "google.storage.v2", false, false),
					Control: annotateStorageModel(t, "StorageControl", "google.storage.control.v2", false, false),
				}
			},
			want: false,
		},
		{
			name: "skipped streaming method with auto-populated field",
			build: func(t *testing.T) *storageAnnotations {
				return &storageAnnotations{
					Storage: annotateStorageModel(t, "Storage", "google.storage.v2", true, true),
					Control: annotateStorageModel(t, "StorageControl", "google.storage.control.v2", false, false),
				}
			},
			want: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ann := test.build(t)
			if got := ann.HasAutoPopulatedFields(); got != test.want {
				t.Errorf("HasAutoPopulatedFields() = %v, want %v", got, test.want)
			}
		})
	}
}
