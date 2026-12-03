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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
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
	protocolPath := filepath.Join(outDir, "Control", "StorageControlProtocol.swift")
	protocolContent, err := os.ReadFile(protocolPath)
	if err != nil {
		t.Fatalf("StorageControlProtocol.swift not generated: %v", err)
	}
	protocolStr := string(protocolContent)

	if !strings.Contains(protocolStr, "// Copyright 2026 Google LLC") {
		t.Errorf("StorageControlProtocol.swift missing Copyright header:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "public protocol StorageControlProtocol: Sendable {") {
		t.Errorf("StorageControlProtocol.swift missing StorageControlProtocol declaration:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "func createBucket(") ||
		!strings.Contains(protocolStr, "func listBuckets(") ||
		!strings.Contains(protocolStr, "func createFolder(") ||
		!strings.Contains(protocolStr, "func getIamPolicy(") {
		t.Errorf("StorageControlProtocol.swift missing unified methods:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "request: ListBucketsRequest, options: GoogleGax.RequestOptions") ||
		!strings.Contains(protocolStr, "some AsyncSequence<Bucket, any Swift.Error> & Sendable") ||
		!strings.Contains(protocolStr, "return GoogleGax.PaginatedResponseSequence(listRpc: listRpc, initialPageToken: request.pageToken)") {
		t.Errorf("StorageControlProtocol.swift missing paginated helper method:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "public import GoogleIAMV1") {
		t.Errorf("StorageControlProtocol.swift missing public import GoogleIAMV1:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "public import GoogleGax") {
		t.Errorf("StorageControlProtocol.swift missing public import GoogleGax:\n%s", protocolStr)
	}
	if strings.Contains(protocolStr, "import GoogleAuth") {
		t.Errorf("StorageControlProtocol.swift unexpectedly contains import GoogleAuth:\n%s", protocolStr)
	}
	if strings.Contains(protocolStr, "Foundation") {
		t.Errorf("StorageControlProtocol.swift unexpectedly contains Foundation:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "func createBucket(request: CreateBucketRequest) async throws") {
		t.Errorf("StorageControlProtocol.swift missing convenience overload without options:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "func listBucketsByItems(\n  request: ListBucketsRequest\n)") ||
		!strings.Contains(protocolStr, "self.listBucketsByItems(request: request, options: .init())") {
		t.Errorf("StorageControlProtocol.swift missing paginated convenience overload without options:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "func renameFolderPollingUntilDone(request: RenameFolderRequest) async throws -> Folder") {
		t.Errorf("StorageControlProtocol.swift missing LRO method requirement:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "renameFolderPollingUntilDone(") ||
		!strings.Contains(protocolStr, "request: RenameFolderRequest, options: GoogleGax.RequestOptions") ||
		!strings.Contains(protocolStr, ") async throws -> Folder") {
		t.Errorf("StorageControlProtocol.swift missing LRO method with options requirement:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "extension StorageControlProtocol {") {
		t.Errorf("StorageControlProtocol.swift missing StorageControlProtocol extension:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "try await self.createBucket(request: request, options: .init())") {
		t.Errorf("StorageControlProtocol.swift missing default implementation forwarding to options:\n%s", protocolStr)
	}
	if !strings.Contains(protocolStr, "return try await self.renameFolderPollingUntilDone(request: request, options: .init())") {
		t.Errorf("StorageControlProtocol.swift missing LRO default implementation forwarding to options:\n%s", protocolStr)
	}

	// 2. Verify StorageControlClient.swift in Control/
	clientPath := filepath.Join(outDir, "Control", "StorageControlClient.swift")
	clientContent, err := os.ReadFile(clientPath)
	if err != nil {
		t.Fatalf("StorageControlClient.swift not generated: %v", err)
	}
	clientStr := string(clientContent)

	if !strings.Contains(clientStr, "// Copyright 2026 Google LLC") {
		t.Errorf("StorageControlClient.swift missing Copyright header:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "public final class StorageControlClient: StorageControlProtocol, Sendable {") {
		t.Errorf("StorageControlClient.swift missing class declaration:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "@_spi(GoogleCloudInternal) public import GoogleGax") {
		t.Errorf("StorageControlClient.swift missing @_spi(GoogleCloudInternal) public import GoogleGax:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "@_spi(GoogleCloudInternal) public import GoogleIAMV1") {
		t.Errorf("StorageControlClient.swift missing @_spi(GoogleCloudInternal) public import GoogleIAMV1:\n%s", clientStr)
	}
	if strings.Contains(clientStr, "import GoogleAuth") {
		t.Errorf("StorageControlClient.swift unexpectedly contains import GoogleAuth:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "// limitations under the License.\n\nimport Foundation\n@_spi(GoogleCloudInternal) public import GoogleGax") {
		t.Errorf("StorageControlClient.swift missing import Foundation with leading blank line for auto-populated fields:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "private let storage: any Clients.StorageStub") ||
		!strings.Contains(clientStr, "private let control: any Clients.StorageControlStub") {
		t.Errorf("StorageControlClient.swift missing private stub fields:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "let pollingErrorPolicy: any GoogleGax.PollingErrorPolicy") ||
		!strings.Contains(clientStr, "let pollingBackoffPolicy: any GoogleGax.PollingBackoffPolicy") {
		t.Errorf("StorageControlClient.swift missing polling policy fields:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "let sharedGrpcClient = try GoogleGaxGRPC._GRPCClient(") ||
		!strings.Contains(clientStr, `withDefaultEndpoint: "https://storage.googleapis.com"`) ||
		!strings.Contains(clientStr, `clientHeader: Clients.clientHeader`) {
		t.Errorf("StorageControlClient.swift missing shared _GRPCClient initialization:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "options.retryPolicy = StorageBaseRetryPolicy.defaultPolicy") {
		t.Errorf("StorageControlClient.swift missing StorageBaseRetryPolicy default initialization:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "self.pollingErrorPolicy = options.pollingErrorPolicy") ||
		!strings.Contains(clientStr, "self.pollingBackoffPolicy = options.pollingBackoffPolicy") {
		t.Errorf("StorageControlClient.swift missing polling policy initialization:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "var storageStub: any Clients.StorageStub = Clients.StorageTransport(sharedGrpcClient)") ||
		!strings.Contains(clientStr, "var controlStub: any Clients.StorageControlStub = Clients.StorageControlTransport(sharedGrpcClient)") {
		t.Errorf("StorageControlClient.swift missing transport initialization with shared gRPC client:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "storageStub = Clients.StorageRetry(storageStub, options: options)") ||
		!strings.Contains(clientStr, "controlStub = Clients.StorageControlRetry(controlStub, options: options)") {
		t.Errorf("StorageControlClient.swift missing retry decorators:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "try await self.storage.createBucket(request: request, options: options)") ||
		!strings.Contains(clientStr, "try await self.control.getIamPolicy(request: request, options: options)") {
		t.Errorf("StorageControlClient.swift missing method delegation:\n%s", clientStr)
	}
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
	if !strings.Contains(clientStr, wantCreateFolder) {
		t.Errorf("StorageControlClient.swift missing auto-populated createFolder:\nwant:\n%s\n\ngot:\n%s", wantCreateFolder, clientStr)
	}
	if !strings.Contains(clientStr, "public func renameFolderPollingUntilDone(") ||
		!strings.Contains(clientStr, "request: RenameFolderRequest, options: GoogleGax.RequestOptions") {
		t.Errorf("StorageControlClient.swift missing LRO helper method:\n%s", clientStr)
	}
	if !strings.Contains(clientStr, "let rawOp = try await self.renameFolder(request: request, options: options)") ||
		!strings.Contains(clientStr, "let op = try await self.getOperation(request: .init().with { $0.name = rawOp.name }, options: options)") ||
		!strings.Contains(clientStr, "return try await poller.wait()") {
		t.Errorf("StorageControlClient.swift missing LRO helper implementation:\n%s", clientStr)
	}

	// 3. Verify Storage+Stub.swift, Storage+Transport.swift, and Storage+Retry.swift generated in Storage/
	storageStubPath := filepath.Join(outDir, "Storage", "Storage+Stub.swift")
	storageStubContent, err := os.ReadFile(storageStubPath)
	if err != nil {
		t.Fatalf("Storage+Stub.swift not generated: %v", err)
	}
	storageStubStr := string(storageStubContent)
	if !strings.Contains(storageStubStr, "protocol StorageStub") {
		t.Errorf("Storage+Stub.swift missing StorageStub:\n%s", storageStubStr)
	}

	storageTransportPath := filepath.Join(outDir, "Storage", "Storage+Transport.swift")
	storageTransportContent, err := os.ReadFile(storageTransportPath)
	if err != nil {
		t.Fatalf("Storage+Transport.swift not generated: %v", err)
	}
	storageTransportStr := string(storageTransportContent)
	if !strings.Contains(storageTransportStr, "class StorageTransport: StorageStub") ||
		!strings.Contains(storageTransportStr, `path: "/google.storage.v2.Storage/CreateBucket"`) {
		t.Errorf("Storage+Transport.swift missing gRPC transport details:\n%s", storageTransportStr)
	}
	if strings.Contains(storageTransportStr, "import GoogleAuth") {
		t.Errorf("Storage+Transport.swift unexpectedly contains import GoogleAuth:\n%s", storageTransportStr)
	}

	// 4. Verify StorageControl+Stub.swift, StorageControl+Transport.swift, and StorageControl+Retry.swift generated in Control/
	controlStubPath := filepath.Join(outDir, "Control", "StorageControl+Stub.swift")
	controlStubContent, err := os.ReadFile(controlStubPath)
	if err != nil {
		t.Fatalf("StorageControl+Stub.swift not generated: %v", err)
	}
	controlStubStr := string(controlStubContent)
	if !strings.Contains(controlStubStr, "protocol StorageControlStub") {
		t.Errorf("StorageControl+Stub.swift missing StorageControlStub:\n%s", controlStubStr)
	}

	controlTransportPath := filepath.Join(outDir, "Control", "StorageControl+Transport.swift")
	controlTransportContent, err := os.ReadFile(controlTransportPath)
	if err != nil {
		t.Fatalf("StorageControl+Transport.swift not generated: %v", err)
	}
	controlTransportStr := string(controlTransportContent)
	if strings.Contains(controlTransportStr, "import GoogleAuth") {
		t.Errorf("StorageControl+Transport.swift unexpectedly contains import GoogleAuth:\n%s", controlTransportStr)
	}

	// 5. Verify Storage+Retry.swift contains idempotency hook call
	storageRetryPath := filepath.Join(outDir, "Storage", "Storage+Retry.swift")
	storageRetryContent, err := os.ReadFile(storageRetryPath)
	if err != nil {
		t.Fatalf("Storage+Retry.swift not generated: %v", err)
	}
	storageRetryStr := string(storageRetryContent)
	wantHook := "let options = request.resolveIdempotency(options: options)"
	if !strings.Contains(storageRetryStr, wantHook) {
		t.Errorf("Storage+Retry.swift missing idempotency hook call %q:\n%s", wantHook, storageRetryStr)
	}

	// 6. Verify StorageControl+Retry.swift does NOT contain idempotency hook call
	controlRetryPath := filepath.Join(outDir, "Control", "StorageControl+Retry.swift")
	controlRetryContent, err := os.ReadFile(controlRetryPath)
	if err != nil {
		t.Fatalf("StorageControl+Retry.swift not generated: %v", err)
	}
	controlRetryStr := string(controlRetryContent)
	if strings.Contains(controlRetryStr, wantHook) {
		t.Errorf("StorageControl+Retry.swift unexpectedly contains idempotency hook call %q:\n%s", wantHook, controlRetryStr)
	}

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
		for _, want := range file.want {
			if !strings.Contains(file.content, want) {
				t.Errorf("%s missing %q:\n%s", file.name, want, file.content)
			}
		}
		for _, unwanted := range file.unwanted {
			if strings.Contains(file.content, unwanted) {
				t.Errorf("%s unexpectedly contains %q:\n%s", file.name, unwanted, file.content)
			}
		}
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

	clientContent, err := os.ReadFile(filepath.Join(outDir, "Control", "StorageControlClient.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(clientContent), "Foundation") {
		t.Errorf("StorageControlClient.swift unexpectedly contains Foundation:\n%s", string(clientContent))
	}
	if !strings.Contains(string(clientContent), "// limitations under the License.\n\n@_spi(GoogleCloudInternal) public import GoogleGax") {
		t.Errorf("StorageControlClient.swift missing blank line before imports:\n%s", string(clientContent))
	}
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
