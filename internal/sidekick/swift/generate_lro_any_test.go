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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

// lroAnyTestModel builds a model shaped like the storage control API: a service
// with one long-running operation, plus the `Operation` message that carries
// the result.
func lroAnyTestModel(t *testing.T) *api.API {
	t.Helper()
	anyMessage := api.NewTestMessage("Any").WithPackage("google.protobuf")
	emptyMessage := api.NewTestMessage("Empty").WithPackage("google.protobuf")
	metadata := api.NewTestMessage("RenameFolderMetadata").
		WithPackage("google.storage.control.v2")
	folder := api.NewTestMessage("Folder").
		WithPackage("google.storage.control.v2")

	metadataField := api.NewTestField("metadata").
		WithMessageType(anyMessage).
		WithOptional()
	responseField := api.NewTestField("response").
		WithMessageType(anyMessage)
	resultGroup := api.NewTestOneOf("result").WithFields(responseField)
	operation := api.NewTestMessage("Operation").
		WithPackage("google.longrunning").
		WithFields(metadataField).
		WithOneOfs(resultGroup)

	method := api.NewTestMethod("RenameFolder").
		WithInput(folder).
		WithOutput(operation).
		WithPathInfo(nil).
		WithOperationInfo(api.NewTestOperationInfo(folder.ID(), metadata.ID()))
	// A long-running operation can also resolve to a well-known type.
	deleteMethod := api.NewTestMethod("DeleteFolderRecursive").
		WithInput(folder).
		WithOutput(operation).
		WithPathInfo(nil).
		WithOperationInfo(api.NewTestOperationInfo(emptyMessage.ID(), metadata.ID()))
	service := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(method, deleteMethod)

	model := api.NewTestAPI(
		[]*api.Message{operation, metadata, folder, anyMessage, emptyMessage},
		nil,
		[]*api.Service{service}).
		WithPackageName("google.storage.control.v2")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	return model
}

// lroAnyTestLibrary mirrors the dependency configuration storage uses.
func lroAnyTestLibrary(t *testing.T, lroAnyConverter string) *config.Library {
	t.Helper()
	swiftPkg := swiftConfig(t, []config.SwiftDependency{
		{Name: "GoogleGax", RequiredByServices: true},
		{Name: "GoogleAuth", RequiredByServices: true},
		{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
		{Name: "GoogleWKT", ApiPackage: "google.protobuf"},
		{Name: "GoogleRpc", ApiPackage: "google.rpc"},
	})
	swiftPkg.PackageNameOverride = "GoogleCloudStorage"
	swiftPkg.LibraryNameOverride = "GoogleCloudStorage"
	swiftPkg.LROAnyConverter = lroAnyConverter
	return &config.Library{
		Name:          "google-cloud-storage",
		CopyrightYear: "2026",
		Swift:         swiftPkg,
	}
}

// The `Any` fields of `Operation` route through the configured converter, so
// conversion never depends on SwiftProtobuf's global type registry.
func TestGenerateConversions_LROAnyConverter(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(filepath.Join(outDir, "Operation+Convert.swift"))
	if err != nil {
		t.Fatal(err)
	}
	gotContent := string(b)
	for _, want := range []string{
		"@_spi(GoogleCloudInternal) import GoogleLongRunning",
		"@_spi(GoogleCloudInternal) import GoogleWKT",
		"internal import StorageControlProtos",
		"internal import SwiftProtobuf",
	} {
		if !strings.Contains(gotContent, want) {
			t.Errorf("Operation+Convert.swift missing %q:\n%s", want, gotContent)
		}
	}
	for _, unwanted := range []string{
		"GoogleGax",
		"GoogleWKTConvert",
	} {
		if strings.Contains(gotContent, unwanted) {
			t.Errorf("Operation+Convert.swift unexpectedly contains %q:\n%s", unwanted, gotContent)
		}
	}

	got := extractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    self.metadata = proto.hasMetadata ? try StorageControlLROAnyConverter.fromProto(proto.metadata) : nil
    if let oneof = proto.result {
      switch oneof {
      case .response(let value):
        self.result = .response(try StorageControlLROAnyConverter.fromProto(value))
      }
    }
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = extractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    if let metadata = self.metadata { proto.metadata = try StorageControlLROAnyConverter.toProto(metadata) }
    if let oneof = self.result {
      switch oneof {
      case .response(let value):
        proto.result = .response(try StorageControlLROAnyConverter.toProto(value))
      }
    }
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

// Without the setting, `Any` fields keep the generic conversion. This is the
// behavior for every library that does not convert long-running operations.
func TestGenerateConversions_LROAnyConverterUnset(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "")

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(filepath.Join(outDir, "Operation+Convert.swift"))
	if err != nil {
		t.Fatal(err)
	}
	gotContent := string(b)

	if !strings.Contains(gotContent, "@_spi(GoogleCloudInternal) import GoogleWKTConvert") {
		t.Errorf("expected Operation+Convert.swift to import GoogleWKTConvert, got:\n%s", gotContent)
	}
	if strings.Contains(gotContent, "GoogleGax") {
		t.Errorf("Operation+Convert.swift unexpectedly contains GoogleGax:\n%s", gotContent)
	}
	if strings.Contains(gotContent, "LROAnyConverter") {
		t.Errorf("expected no converter call in generated file, got:\n%s", gotContent)
	}
	if !strings.Contains(gotContent, "try .init(proto: proto.metadata)") {
		t.Errorf("expected generic conversion for metadata, got:\n%s", gotContent)
	}
}

// lroAnyTwoServiceTestModel adds a second service with long-running
// operations, one of which carries a payload type the first service also
// carries.
func lroAnyTwoServiceTestModel(t *testing.T) *api.API {
	t.Helper()
	model := lroAnyTestModel(t)

	managedFolder := api.NewTestMessage("ManagedFolder").
		WithPackage("google.storage.control.v2")
	folder := model.Message(".google.storage.control.v2.Folder")
	operation := model.Message(".google.longrunning.Operation")
	method := api.NewTestMethod("RenameManagedFolder").
		WithInput(folder).
		WithOutput(operation).
		WithPathInfo(nil).
		// The same metadata type as the other service, so the union has
		// something to deduplicate.
		WithOperationInfo(api.NewTestOperationInfo(managedFolder.ID(), ".google.storage.control.v2.RenameFolderMetadata"))
	service := api.NewTestService("StorageLayout").
		WithPackage("google.storage.control.v2").
		WithMethods(method)

	base := lroAnyTestModel(t)
	model = api.NewTestAPI(
		append(base.Messages(), managedFolder),
		base.Enums(),
		append(base.Services(), service),
	).WithPackageName(base.PackageName())
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	return model
}

// The converter covers the metadata and response types the services declare,
// sorted by type URL, and nothing else. The model is a module, which is the
// case that matters: modules stop generating early, after the stubs.
func TestGenerateLROAnyConverter(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(filepath.Join(outDir, "StorageControlLROAnyConverter.swift"))
	if err != nil {
		t.Fatal(err)
	}
	gotContent := string(b)
	if !strings.Contains(gotContent, "@_spi(GoogleCloudInternal) import GoogleGax") {
		t.Errorf("expected generated LRO converter to import GoogleGax with @_spi(GoogleCloudInternal), got:\n%s", gotContent)
	}
	if !strings.Contains(gotContent, "@_spi(GoogleCloudInternal) import GoogleWKTConvert") {
		t.Errorf("expected generated LRO converter to import GoogleWKTConvert with @_spi(GoogleCloudInternal), got:\n%s", gotContent)
	}
	if strings.Contains(gotContent, "Foundation") {
		t.Errorf("StorageControlLROAnyConverter.swift unexpectedly contains Foundation:\n%s", gotContent)
	}

	got := extractBlock(t, gotContent, "  internal static func fromProto(", "\n  }")
	wantFromProto := `  internal static func fromProto(
    _ proto: SwiftProtobuf.Google_Protobuf_Any
  ) throws -> GoogleWKT.WKTAny {
    switch proto.typeURL {
    case "type.googleapis.com/google.protobuf.Empty":
      return try .init(
        fromMessage: GoogleWKT.WKTEmpty(
          proto: SwiftProtobuf.Google_Protobuf_Empty(serializedBytes: proto.value)))
    case "type.googleapis.com/google.storage.control.v2.Folder":
      return try .init(
        fromMessage: Folder(
          proto: StorageControlProtos.Google_Storage_Control_V2_Folder(serializedBytes: proto.value)))
    case "type.googleapis.com/google.storage.control.v2.RenameFolderMetadata":
      return try .init(
        fromMessage: RenameFolderMetadata(
          proto: StorageControlProtos.Google_Storage_Control_V2_RenameFolderMetadata(serializedBytes: proto.value)))
    default:
      do {
        return try .init(proto: proto)
      } catch {
        throw ProtobufConversionError.unknownTypeUrl(typeUrl: proto.typeURL)
      }
    }
  }`
	if diff := cmp.Diff(wantFromProto, got); diff != "" {
		t.Errorf("fromProto mismatch (-want +got):\n%s", diff)
	}

	got = extractBlock(t, gotContent, "  internal static func toProto(", "\n  }")
	wantToProto := `  internal static func toProto(
    _ any: GoogleWKT.WKTAny
  ) throws -> SwiftProtobuf.Google_Protobuf_Any {
    switch any.typeURL {
    case "type.googleapis.com/google.protobuf.Empty":
      return try .init(message: GoogleWKT.WKTEmpty(fromAny: any).toProto())
    case "type.googleapis.com/google.storage.control.v2.Folder":
      return try .init(message: Folder(fromAny: any).toProto())
    case "type.googleapis.com/google.storage.control.v2.RenameFolderMetadata":
      return try .init(message: RenameFolderMetadata(fromAny: any).toProto())
    default:
      do {
        return try any.toProto()
      } catch {
        throw ProtobufConversionError.unknownTypeUrl(typeUrl: any.typeURL)
      }
    }
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto mismatch (-want +got):\n%s", diff)
	}
}

// A package gets one converter, covering the payload types of all its
// services. The `Operation` fields name a single converter, so a payload type
// that only the second service declares has to resolve through the same table.
func TestGenerateLROAnyConverter_UnionsServices(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTwoServiceTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	var converters []string
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "LROAnyConverter") {
			converters = append(converters, entry.Name())
		}
	}
	if diff := cmp.Diff([]string{"StorageControlLROAnyConverter.swift"}, converters); diff != "" {
		t.Errorf("converter files mismatch (-want +got):\n%s", diff)
	}

	b, err := os.ReadFile(filepath.Join(outDir, "StorageControlLROAnyConverter.swift"))
	if err != nil {
		t.Fatal(err)
	}
	gotContent := string(b)

	for _, want := range []string{
		`case "type.googleapis.com/google.protobuf.Empty":`,
		`case "type.googleapis.com/google.storage.control.v2.Folder":`,
		`case "type.googleapis.com/google.storage.control.v2.ManagedFolder":`,
		`case "type.googleapis.com/google.storage.control.v2.RenameFolderMetadata":`,
	} {
		if !strings.Contains(gotContent, want) {
			t.Errorf("expected generated converter to contain %q, got:\n%s", want, gotContent)
		}
	}

	// Both services declare this metadata type. Each conversion direction
	// names it once, and a repeated `case` would be unreachable code.
	metadata := `case "type.googleapis.com/google.storage.control.v2.RenameFolderMetadata":`
	if got, want := strings.Count(gotContent, metadata), 2; got != want {
		t.Errorf("got %d occurrences of the shared metadata type, want %d:\n%s", got, want, gotContent)
	}
}

// A library that does not convert long-running operations gets no converter,
// even though its services declare the payload types one would cover.
func TestGenerateLROAnyConverter_Unset(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "")

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(outDir, "StorageControlLROAnyConverter.swift")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected no converter file at %s", path)
	}
}

// Services without long-running operations get no converter, so the generated
// package does not carry an unused type.
func TestGenerateLROAnyConverter_NoLROs(t *testing.T) {
	outDir := t.TempDir()
	folder := api.NewTestMessage("Folder").
		WithPackage("google.storage.control.v2")
	method := api.NewTestMethod("GetFolder").
		WithInput(folder).
		WithOutput(folder).
		WithPathInfo(nil)
	service := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(method)
	model := api.NewTestAPI([]*api.Message{folder}, nil, []*api.Service{service}).
		WithPackageName("google.storage.control.v2")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")
	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(outDir, "StorageControlLROAnyConverter.swift")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected no converter file at %s", path)
	}
}

// The converter decodes the Protobuf stubs directly, which only the gRPC
// transport generates.
func TestGenerateLROAnyConverter_NotGrpc(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "http-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(outDir, "StorageControlLROAnyConverter.swift")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected no converter file at %s", path)
	}
}

// One converter cannot be gated on the trait of any one service, so the two
// settings are rejected together rather than generating code that is gated
// wrongly.
func TestGenerateLROAnyConverter_PerServiceTraits(t *testing.T) {
	outDir := t.TempDir()
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")
	library.Swift.PerServiceTraits = true

	err := Generate(t.Context(), model, outDir, library, module)
	if err == nil {
		t.Fatal("expected an error when lro_any_converter is combined with per_service_traits")
	}
	if !strings.Contains(err.Error(), "per_service_traits") {
		t.Errorf("expected the error to name the conflicting setting, got: %v", err)
	}
}
