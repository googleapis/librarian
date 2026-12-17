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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateConversions_MissingModulePath(t *testing.T) {
	outDir := t.TempDir()
	model := api.NewTestAPI(nil, nil, nil).WithPackageName("google.cloud.test.v1")

	err := GenerateConversions(t.Context(), model, outDir, &config.Library{}, nil)
	if err == nil {
		t.Fatal("GenerateConversions expected error due to missing module-path, got nil")
	}

	wantError := "module-path must be configured for generating conversions"
	if err.Error() != wantError {
		t.Errorf("GenerateConversions returned error %q, want %q", err.Error(), wantError)
	}
}

func TestGenerateConversions_Message(t *testing.T) {
	outDir := t.TempDir()

	field1 := api.NewTestField("name").WithType(api.TypezString)
	field2 := api.NewTestField("metageneration").WithType(api.TypezInt64)
	field3 := api.NewTestField("self").WithType(api.TypezString).WithOptional()
	folder := api.NewTestMessage("Folder").
		WithPackage("google.storage.control.v2").
		WithFields(field1, field2, field3)

	model := api.NewTestAPI([]*api.Message{folder}, nil, nil)

	library := &config.Library{}
	module := &config.SwiftModule{
		ModulePath: "StorageControlProtos",
	}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "Folder+Convert.swift")

	testhelper.CheckNotContains(t, "Folder+Convert.swift", gotContent, "GoogleGax", "GoogleWKTConvert")
	testhelper.CheckContains(t, "Folder+Convert.swift", gotContent,
		"internal import StorageControlProtos",
		"internal import SwiftProtobuf",
	)

	// Check conversion logic
	got := testhelper.ExtractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    self.name = proto.name
    self.metageneration = proto.metageneration
    self.self_ = proto.hasSelf_p ? proto.self_p : nil
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    proto.name = self.name
    proto.metageneration = self.metageneration
    if let self_ = self.self_ { proto.self_p = self_ }
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateConversions_RecursiveMessage(t *testing.T) {
	outDir := t.TempDir()

	node := api.NewTestMessage("Node").WithPackage("test")

	field1 := api.NewTestField("child_node").
		WithMessageType(node).
		WithDocumentation("Non-optional recursive child.").
		WithRecursive()

	field2 := api.NewTestField("next_node").
		WithMessageType(node).
		WithOptional().
		WithDocumentation("Optional recursive child.").
		WithRecursive()

	node.WithFields(field1, field2)

	model := api.NewTestAPI([]*api.Message{node}, nil, nil)

	library := &config.Library{}
	module := &config.SwiftModule{
		ModulePath: "TestProtos",
	}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "Node+Convert.swift")

	got := testhelper.ExtractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    self.childNode = proto.hasChildNode ? GoogleWKT.WKTRecursive(value: try .init(proto: proto.childNode)) : nil
    self.nextNode = proto.hasNextNode ? GoogleWKT.WKTRecursive(value: try .init(proto: proto.nextNode)) : nil
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    if let childNode = self.childNode { proto.childNode = try childNode.value.toProto() }
    if let nextNode = self.nextNode { proto.nextNode = try nextNode.value.toProto() }
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateConversions_NoConvertedFields(t *testing.T) {
	outDir := t.TempDir()

	msg := api.NewTestMessage("EmptyMessage").WithPackage("test")
	model := api.NewTestAPI([]*api.Message{msg}, nil, nil)

	library := &config.Library{
		Name: "GoogleCloudStorage",
	}
	module := &config.SwiftModule{
		ModulePath: "StorageControlProtos",
	}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "EmptyMessage+Convert.swift")

	got := testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateConversions_RepeatedFields(t *testing.T) {
	outDir := t.TempDir()

	enumVal := api.NewTestEnumValue("UNSPECIFIED", 0)
	enum := api.NewTestEnum("Category").
		WithPackage("test").
		WithValues(enumVal)

	item := api.NewTestMessage("Item")

	field1 := api.NewTestField("names").
		WithType(api.TypezString).
		WithRepeated()
	field2 := api.NewTestField("items").
		WithMessageType(item).
		WithRepeated()
	field3 := api.NewTestField("categories").
		WithEnumType(enum).
		WithRepeated()

	container := api.NewTestMessage("Container").
		WithFields(field1, field2, field3)

	model := api.NewTestAPI([]*api.Message{item, container}, []*api.Enum{enum}, nil)

	library := &config.Library{}
	module := &config.SwiftModule{
		ModulePath: "TestProtos",
	}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "Container+Convert.swift")

	got := testhelper.ExtractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    self.names = proto.names
    self.items = try proto.items.map { try .init(proto: $0) }
    self.categories = proto.categories.map { .init(proto: $0) }
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    proto.names = self.names
    proto.items = try self.items.map { try $0.toProto() }
    proto.categories = try self.categories.map { try $0.toProto() }
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateConversions_OneOf(t *testing.T) {
	outDir := t.TempDir()

	inner := api.NewTestMessage("Inner").WithPackage("test")

	field1 := api.NewTestField("string_field").
		WithType(api.TypezString)
	field2 := api.NewTestField("message_field").
		WithMessageType(inner)

	oneof := api.NewTestOneOf("choice").
		WithFields(field1, field2)

	outer := api.NewTestMessage("Outer").
		WithOneOfs(oneof)

	model := api.NewTestAPI([]*api.Message{inner, outer}, nil, nil)

	library := &config.Library{}
	module := &config.SwiftModule{
		ModulePath: "TestProtos",
	}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "Outer+Convert.swift")

	got := testhelper.ExtractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    if let oneof = proto.choice {
      switch oneof {
      case .stringField(let value):
        self.choice = .stringField(value)
      case .messageField(let value):
        self.choice = .messageField(try .init(proto: value))
      }
    }
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    if let oneof = self.choice {
      switch oneof {
      case .stringField(let value):
        proto.choice = .stringField(value)
      case .messageField(let value):
        proto.choice = .messageField(try value.toProto())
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

func TestGenerateConversions_MapFields(t *testing.T) {
	outDir := t.TempDir()

	stringMapEntry := api.NewTestMap("LabelsEntry", api.TypezString, api.TypezString)

	objectMessage := api.NewTestMessage("RapidCachePolicy")

	objectMapEntry := api.NewTestMapWithFields(
		"PoliciesEntry",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithMessageType(objectMessage),
	)

	enumVal := api.NewTestEnumValue("UNSPECIFIED", 0)
	enumType := api.NewTestEnum("FindingCategory").
		WithPackage("test").
		WithValues(enumVal)

	enumMapEntry := api.NewTestMapWithFields(
		"CategoriesEntry",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithEnumType(enumType),
	)

	fieldPrimitive := api.NewTestField("labels").
		WithMapType(stringMapEntry)

	fieldObject := api.NewTestField("policies").
		WithMapType(objectMapEntry)

	fieldEnum := api.NewTestField("categories").
		WithMapType(enumMapEntry)

	msg := api.NewTestMessage("ObjectIndex").
		WithFields(fieldPrimitive, fieldObject, fieldEnum)

	model := api.NewTestAPI([]*api.Message{msg, objectMessage}, []*api.Enum{enumType}, nil).
		WithMaps(stringMapEntry, objectMapEntry, enumMapEntry)

	library := &config.Library{Name: "GoogleCloudStorage"}
	module := &config.SwiftModule{ModulePath: "StorageControlProtos"}

	if err := GenerateConversions(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	gotContent := testhelper.ReadFile(t, outDir, "ObjectIndex+Convert.swift")

	got := testhelper.ExtractBlock(t, gotContent, "  internal init(proto: ProtoType) throws {", "\n  }")
	wantInit := `  internal init(proto: ProtoType) throws {
    self.init()
    self.labels = proto.labels
    self.policies = try proto.policies.mapValues { try .init(proto: $0) }
    self.categories = proto.categories.mapValues { .init(proto: $0) }
    self._unknownFields.proto = proto.unknownFields.data
  }`
	if diff := cmp.Diff(wantInit, got); diff != "" {
		t.Errorf("init(proto:) mismatch (-want +got):\n%s", diff)
	}

	got = testhelper.ExtractBlock(t, gotContent, "  internal func toProto() throws -> ProtoType {", "\n  }")
	wantToProto := `  internal func toProto() throws -> ProtoType {
    var proto = ProtoType()
    proto.labels = self.labels
    proto.policies = try self.policies.mapValues { try $0.toProto() }
    proto.categories = try self.categories.mapValues { try $0.toProto() }
    if !self._unknownFields.proto.isEmpty {
      try proto.merge(serializedBytes: self._unknownFields.proto)
    }
    return proto
  }`
	if diff := cmp.Diff(wantToProto, got); diff != "" {
		t.Errorf("toProto() mismatch (-want +got):\n%s", diff)
	}
}

// TestGenerateConversions_Diagnose covers the conversion members, which name
// every field and every enum value.
func TestGenerateConversions_Diagnose(t *testing.T) {
	for _, test := range []struct {
		name       string
		deprecated bool
	}{
		{name: "deprecated", deprecated: true},
		{name: "not-deprecated", deprecated: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()

			status := api.NewTestEnum("Status").
				WithPackage("test").
				WithValues(
					api.NewTestEnumValue("STATUS_UNSPECIFIED", 0),
					api.NewTestEnumValue("STATUS_OK", 1).WithDeprecated(test.deprecated),
				)
			folder := api.NewTestMessage("Folder").
				WithPackage("test").
				WithFields(api.NewTestField("name").
					WithType(api.TypezString).
					WithDeprecated(test.deprecated))

			model := api.NewTestAPI([]*api.Message{folder}, []*api.Enum{status}, nil).
				WithPackageName("test")
			module := &config.SwiftModule{ModulePath: "TestProtos"}
			if err := GenerateConversions(t.Context(), model, outDir, &config.Library{}, module); err != nil {
				t.Fatal(err)
			}

			message := testhelper.ReadFile(t, outDir, "Folder+Convert.swift")
			testhelper.CheckNotContains(t, "Folder+Convert.swift", message, "Foundation")
			checkDiagnose(t, message, "  ", "internal init(proto: ProtoType) throws {", test.deprecated)
			checkDiagnose(t, message, "  ", "internal func toProto() throws -> ProtoType {", test.deprecated)

			// `toProto()` only pattern matches, which does not warn.
			statusContent := testhelper.ReadFile(t, outDir, "Status+Convert.swift")
			testhelper.CheckNotContains(t, "Status+Convert.swift", statusContent, "Foundation", "SwiftProtobuf")
			checkDiagnose(t, statusContent, "  ",
				"internal init(proto: TestProtos.Test_Status) {", test.deprecated)
			testhelper.CheckContains(t, "Status+Convert.swift", statusContent,
				"@_spi(GoogleCloudInternal) import GoogleGax",
				"internal import TestProtos",
			)
		})
	}
}

func TestGenerateConversions_Imports(t *testing.T) {
	library := &config.Library{
		CopyrightYear: "2026",
		Swift:         swiftConfig(t, nil),
	}
	module := &config.SwiftModule{
		ModulePath: "StorageControlProtos",
	}

	for _, test := range []struct {
		name       string
		buildModel func() *api.API
		perService bool
		fileName   string
		want       []string
		unwanted   []string
	}{
		{
			name: "plain message omits GoogleGax and GoogleWKTConvert",
			buildModel: func() *api.API {
				folder := api.NewTestMessage("Folder").
					WithPackage("google.storage.control.v2").
					WithFields(api.NewTestField("name").WithType(api.TypezString))
				return api.NewTestAPI([]*api.Message{folder}, nil, nil).
					WithPackageName("google.storage.control.v2")
			},
			fileName: "Folder+Convert.swift",
			want: []string{
				"// limitations under the License.\n\ninternal import StorageControlProtos\n",
				"internal import SwiftProtobuf",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
			},
			unwanted: []string{
				"GoogleGax",
				"GoogleWKTConvert",
			},
		},
		{
			name: "message with WKT field omits GoogleGax and emits GoogleWKTConvert",
			buildModel: func() *api.API {
				folder := api.NewTestMessage("Folder").
					WithPackage("google.storage.control.v2").
					WithFields(
						api.NewTestField("create_time").
							WithType(api.TypezMessage).
							WithTypezID(api.WktTimestampID).
							WithOptional(),
					)
				return api.NewTestAPI([]*api.Message{folder}, nil, nil).
					WithPackageName("google.storage.control.v2")
			},
			fileName: "Folder+Convert.swift",
			want: []string{
				"internal import StorageControlProtos",
				"internal import SwiftProtobuf",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
			unwanted: []string{
				"GoogleGax",
			},
		},
		{
			name: "message with nested enum emits GoogleGax and omits GoogleWKTConvert",
			buildModel: func() *api.API {
				mode := api.NewTestEnum("Mode").
					WithPackage("google.storage.control.v2").
					WithValues(api.NewTestEnumValue("MODE_UNSPECIFIED", 0))
				configMsg := api.NewTestMessage("Config").
					WithPackage("google.storage.control.v2").
					WithEnums(mode)
				return api.NewTestAPI([]*api.Message{configMsg}, nil, nil).
					WithPackageName("google.storage.control.v2")
			},
			fileName: "Config+Convert.swift",
			want: []string{
				"@_spi(GoogleCloudInternal) import GoogleGax",
				"internal import StorageControlProtos",
				"internal import SwiftProtobuf",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
			},
			unwanted: []string{
				"GoogleWKTConvert",
			},
		},
		{
			name: "message with deeply nested enum and nested WKT emits both",
			buildModel: func() *api.API {
				resourceType := api.NewTestEnum("ResourceType").
					WithPackage("google.storage.control.v2").
					WithValues(api.NewTestEnumValue("RESOURCE_TYPE_UNSPECIFIED", 0))
				details := api.NewTestMessage("Details").
					WithPackage("google.storage.control.v2").
					WithEnums(resourceType).
					WithFields(
						api.NewTestField("update_time").
							WithType(api.TypezMessage).
							WithTypezID(api.WktTimestampID).
							WithOptional(),
					)
				summary := api.NewTestMessage("Summary").
					WithPackage("google.storage.control.v2").
					WithMessages(details)
				return api.NewTestAPI([]*api.Message{summary}, nil, nil).
					WithPackageName("google.storage.control.v2")
			},
			fileName: "Summary+Convert.swift",
			want: []string{
				"@_spi(GoogleCloudInternal) import GoogleGax",
				"internal import StorageControlProtos",
				"internal import SwiftProtobuf",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "gated message without nested enum places #if cleanly before import",
			buildModel: func() *api.API {
				req := api.NewTestMessage("GetFolderRequest").
					WithPackage("google.storage.control.v2").
					WithFields(api.NewTestField("name").WithType(api.TypezString))
				resp := api.NewTestMessage("Folder").
					WithPackage("google.storage.control.v2")
				method := api.NewTestMethod("GetFolder").
					WithInput(req).
					WithOutput(resp).
					WithPathInfo(nil)
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(method)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2")
			},
			perService: true,
			fileName:   "GetFolderRequest+Convert.swift",
			want: []string{
				"// limitations under the License.\n\n#if StorageControl\ninternal import StorageControlProtos\n",
				"internal import SwiftProtobuf",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"#endif",
			},
			unwanted: []string{
				"GoogleGax",
				"GoogleWKTConvert",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			lib := *library
			swiftPkg := *library.Swift
			swiftPkg.PerServiceTraits = test.perService
			lib.Swift = &swiftPkg
			if err := GenerateConversions(t.Context(), model, outDir, &lib, module); err != nil {
				t.Fatal(err)
			}
			got := testhelper.ReadFile(t, outDir, test.fileName)
			testhelper.CheckContains(t, test.fileName, got, test.want...)
			testhelper.CheckNotContains(t, test.fileName, got, test.unwanted...)
		})
	}
}
