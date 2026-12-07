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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/testhelper"
)

func swiftConfig(t *testing.T, extraDependencies []config.SwiftDependency) *config.SwiftPackage {
	t.Helper()
	deps := []config.SwiftDependency{
		{Name: "GoogleWKT", ApiPackage: wellKnownProtobufPackage},
	}
	deps = append(deps, extraDependencies...)
	return &config.SwiftPackage{
		Dependencies: deps,
	}
}

func TestGenerateMessage_Files(t *testing.T) {
	outDir := t.TempDir()

	secret := api.NewTestMessage("Secret").WithPackage("google.cloud.test.v1")
	volume := api.NewTestMessage("Volume").WithPackage("google.cloud.test.v1")
	clash0 := api.NewTestMessage("HttpHealthCheck").WithPackage("google.cloud.test.v1")
	clash1 := api.NewTestMessage("HTTPHealthCheck").WithPackage("google.cloud.test.v1")
	clash2 := api.NewTestMessage("httpHealthCheck").WithPackage("google.cloud.test.v1")

	model := api.NewTestAPI([]*api.Message{secret, volume, clash0, clash1, clash2}, nil, nil)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	expectedDir := filepath.Join(outDir, "Sources", "GoogleCloudTestV1")
	want := []string{
		"Secret.swift",
		"Volume.swift",
		"HttpHealthCheck.swift",
		"HTTPHealthCheck+000.swift",
		"httpHealthCheck+001.swift",
	}
	for _, expected := range want {
		filename := filepath.Join(expectedDir, expected)
		if _, err := os.Stat(filename); err != nil {
			t.Error(err)
		}
	}
}

func TestGenerateMessage_WithNestedMessages(t *testing.T) {
	outDir := t.TempDir()

	nested1 := api.NewTestMessage("Nested1")
	nested2 := api.NewTestMessage("Nested2")
	withNested := api.NewTestMessage("WithNested").
		WithPackage("google.cloud.test.v1").
		WithMessages(nested1, nested2)

	model := api.NewTestAPI([]*api.Message{withNested}, nil, nil)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	for _, unexpected := range []string{"Nested1.swift", "Nested2.swift"} {
		testhelper.CheckFileNotExist(t, outDir, "Sources", "GoogleCloudTestV1", unexpected)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "WithNested.swift")

	decl1 := testhelper.ExtractBlock(t, contentStr, "public struct Nested1", "{")
	testhelper.CheckContains(t, "Nested1 declaration", decl1,
		"Codable", "Equatable", "GoogleWKT._AnyPackable", "Sendable")

	decl2 := testhelper.ExtractBlock(t, contentStr, "public struct Nested2", "{")
	testhelper.CheckContains(t, "Nested2 declaration", decl2,
		"Codable", "Equatable", "GoogleWKT._AnyPackable", "Sendable")
}

func TestGenerateMessage_WithNestedEnum(t *testing.T) {
	outDir := t.TempDir()

	nestedEnum := api.NewTestEnum("NestedEnum").
		WithValues(api.NewTestEnumValue("NESTED_ENUM_UNSPECIFIED", 0))

	withNested := api.NewTestMessage("WithNestedEnum").
		WithPackage("google.cloud.test.v1").
		WithEnums(nestedEnum)

	model := api.NewTestAPI([]*api.Message{withNested}, nil, nil)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	testhelper.CheckFileNotExist(t, outDir, "Sources", "GoogleCloudTestV1", "NestedEnum.swift")

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "WithNestedEnum.swift")

	gotBlock := testhelper.ExtractBlock(t, contentStr, "public enum NestedEnum", ", Sendable {")
	wantBlock := "public enum NestedEnum: Codable, Equatable, Hashable, Sendable {"
	if diff := cmp.Diff(wantBlock, gotBlock); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateMessage_WithExternalImports(t *testing.T) {
	outDir := t.TempDir()

	externalMessage := api.NewTestMessage("ExternalMessage").
		WithPackage("google.cloud.external.v1")

	message := api.NewTestMessage("LocalMessage").
		WithPackage("google.cloud.test.v1").
		WithFields(
			api.NewTestField("ext_field").WithMessageType(externalMessage),
		)

	model := api.NewTestAPI([]*api.Message{message}, nil, nil).
		WithRegisteredMessages(externalMessage)

	swiftCfg := swiftConfig(t, []config.SwiftDependency{
		{
			ApiPackage: "google.cloud.external.v1",
			Name:       "GoogleCloudExternalV1",
		},
		{
			ApiPackage: "google.cloud.unused.v1",
			Name:       "GoogleCloudUnusedV1",
		},
	})

	library := &config.Library{
		Swift: swiftCfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "LocalMessage.swift")

	testhelper.CheckContains(t, "LocalMessage.swift", contentStr, "public import GoogleCloudExternalV1")
	testhelper.CheckNotContains(t, "LocalMessage.swift", contentStr, "import GoogleCloudUnusedV1")
}

func TestGenerateMessage_WithRecursiveTypes(t *testing.T) {
	outDir := t.TempDir()

	nodeA := api.NewTestMessage("NodeA").WithPackage("google.cloud.test.v1")
	nodeB := api.NewTestMessage("NodeB").WithPackage("google.cloud.test.v1")

	fieldA := api.NewTestField("node_b").
		WithMessageType(nodeB).
		WithOptional()
	nodeA.WithFields(fieldA)

	fieldB := api.NewTestField("node_a").
		WithMessageType(nodeA).
		WithOptional()
	nodeB.WithFields(fieldB)

	model := api.NewTestAPI([]*api.Message{nodeA, nodeB}, nil, nil)

	// Run LabelRecursiveFields to mark recursive fields
	api.LabelRecursiveFields(model)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStrA := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "NodeA.swift")

	// Verify struct property uses WKTRecursive and default initializer.
	testhelper.CheckContains(t, "NodeA.swift", contentStrA,
		"public var nodeB: GoogleWKT.WKTRecursive<NodeB>?",
		"public init() {}",
	)
}

func TestGenerateMessage_SelfRecursive(t *testing.T) {
	outDir := t.TempDir()

	node := api.NewTestMessage("Node").WithPackage("google.cloud.test.v1")

	field := api.NewTestField("child").
		WithMessageType(node).
		WithOptional()
	node.WithFields(field)

	model := api.NewTestAPI([]*api.Message{node}, nil, nil)

	// Run LabelRecursiveFields to mark recursive fields
	api.LabelRecursiveFields(model)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "Node.swift")

	// Verify struct property uses WKTRecursive and default initializer.
	testhelper.CheckContains(t, "Node.swift", contentStr,
		"public var child: GoogleWKT.WKTRecursive<Node>?",
		"public init() {}",
	)
}

func TestGenerateMessage_RecursiveChain(t *testing.T) {
	outDir := t.TempDir()

	nodeA := api.NewTestMessage("NodeA").WithPackage("google.cloud.test.v1")
	nodeB := api.NewTestMessage("NodeB").WithPackage("google.cloud.test.v1")
	nodeC := api.NewTestMessage("NodeC").WithPackage("google.cloud.test.v1")

	fieldA := api.NewTestField("node_b").
		WithMessageType(nodeB).
		WithOptional()
	nodeA.WithFields(fieldA)

	fieldB := api.NewTestField("node_c").
		WithMessageType(nodeC).
		WithOptional()
	nodeB.WithFields(fieldB)

	fieldC := api.NewTestField("node_a").
		WithMessageType(nodeA).
		WithOptional()
	nodeC.WithFields(fieldC)

	model := api.NewTestAPI([]*api.Message{nodeA, nodeB, nodeC}, nil, nil)

	// Run LabelRecursiveFields to mark recursive fields
	api.LabelRecursiveFields(model)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	// Verify NodeA contains wrapped NodeB
	contentStrA := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "NodeA.swift")
	testhelper.CheckContains(t, "NodeA.swift", contentStrA,
		"public var nodeB: GoogleWKT.WKTRecursive<NodeB>?",
		"public init() {}",
	)

	// Verify NodeB contains wrapped NodeC
	contentStrB := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "NodeB.swift")
	testhelper.CheckContains(t, "NodeB.swift", contentStrB,
		"public var nodeC: GoogleWKT.WKTRecursive<NodeC>?",
		"public init() {}",
	)

	// Verify NodeC contains wrapped NodeA
	contentStrC := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "NodeC.swift")
	testhelper.CheckContains(t, "NodeC.swift", contentStrC,
		"public var nodeA: GoogleWKT.WKTRecursive<NodeA>? = nil",
		"public init() {}",
	)
}

func TestGenerateMessage_DocComments(t *testing.T) {
	outDir := t.TempDir()

	nested := api.NewTestMessage("NestedMessage").
		WithDocumentation("Documentation for NestedMessage.")

	msg := api.NewTestMessage("TestMessage").
		WithPackage("google.cloud.test.v1").
		WithDocumentation("Documentation for TestMessage.").
		WithMessages(nested)

	model := api.NewTestAPI([]*api.Message{msg}, nil, nil)

	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "TestMessage.swift")

	// Verify top-level message documentation
	want := "/// Documentation for TestMessage.\npublic struct TestMessage"
	got := testhelper.ExtractBlock(t, contentStr, "/// Documentation for TestMessage.", "public struct TestMessage")
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// Verify nested message documentation
	want = "  /// Documentation for NestedMessage.\n  public struct NestedMessage"
	got = testhelper.ExtractBlock(t, contentStr, "  /// Documentation for NestedMessage.", "public struct NestedMessage")
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateMessage_FoundationImport(t *testing.T) {
	for _, test := range []struct {
		name         string
		buildMessage func() *api.Message
		wantImport   string
		unwantImport string
	}{
		{
			name: "without bytes field omits Foundation import",
			buildMessage: func() *api.Message {
				return api.NewTestMessage("StringMessage").
					WithPackage("google.cloud.test.v1").
					WithFields(api.NewTestField("name").WithType(api.TypezString))
			},
			unwantImport: "Foundation",
		},
		{
			name: "with bytes field uses public import Foundation",
			buildMessage: func() *api.Message {
				return api.NewTestMessage("DataMessage").
					WithPackage("google.cloud.test.v1").
					WithFields(api.NewTestField("payload").WithType(api.TypezBytes))
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "with nested bytes message uses public import Foundation on parent",
			buildMessage: func() *api.Message {
				return api.NewTestMessage("ParentMessage").
					WithPackage("google.cloud.test.v1").
					WithMessages(
						api.NewTestMessage("NestedData").
							WithPackage("google.cloud.test.v1").
							WithFields(api.NewTestField("payload").WithType(api.TypezBytes)),
					)
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "placeholder without bytes omits Foundation import",
			buildMessage: func() *api.Message {
				return api.NewTestMessage("PlainPlaceholder").
					WithPackage("google.cloud.test.v1").
					WithServicePlaceholder().
					WithMessages(
						api.NewTestMessage("NestedRequest").
							WithPackage("google.cloud.test.v1").
							WithFields(api.NewTestField("name").WithType(api.TypezString)),
					)
			},
			unwantImport: "Foundation",
		},
		{
			name: "placeholder with nested bytes uses public import Foundation",
			buildMessage: func() *api.Message {
				return api.NewTestMessage("DataPlaceholder").
					WithPackage("google.cloud.test.v1").
					WithServicePlaceholder().
					WithMessages(
						api.NewTestMessage("UploadRequest").
							WithPackage("google.cloud.test.v1").
							WithFields(api.NewTestField("payload").WithType(api.TypezBytes)),
					)
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			message := test.buildMessage()
			model := api.NewTestAPI([]*api.Message{message}, nil, nil).
				WithPackageName("google.cloud.test.v1")
			library := &config.Library{
				Swift: swiftConfig(t, nil),
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}

			basename := message.Name() + ".swift"
			if message.ServicePlaceholder() {
				basename = message.Name() + "+Requests.swift"
			}
			contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", basename)

			if test.wantImport != "" {
				testhelper.CheckContains(t, basename, contentStr, test.wantImport)
			}
			if test.unwantImport != "" {
				testhelper.CheckNotContains(t, basename, contentStr, test.unwantImport)
			}
		})
	}
}

func TestGenerateMessage_WKT(t *testing.T) {
	outDir := t.TempDir()

	kindEnum := api.NewTestEnum("Kind").
		WithPackage(wellKnownProtobufPackage).
		WithValues(api.NewTestEnumValue("TYPE_UNKNOWN", 0))
	fieldMsg := api.NewTestMessage("Field").
		WithPackage(wellKnownProtobufPackage).
		WithEnums(kindEnum)
	typeMsg := api.NewTestMessage("Type").
		WithPackage(wellKnownProtobufPackage).
		WithFields(api.NewTestField("fields").WithMessageType(fieldMsg).WithRepeated())
	syntaxEnum := api.NewTestEnum("Syntax").
		WithPackage(wellKnownProtobufPackage).
		WithValues(api.NewTestEnumValue("SYNTAX_PROTO2", 0))

	model := api.NewTestAPI([]*api.Message{fieldMsg, typeMsg}, []*api.Enum{syntaxEnum}, nil).
		WithPackageName(wellKnownProtobufPackage)
	library := &config.Library{
		Swift: &config.SwiftPackage{
			LibraryNameOverride: wellKnownSwiftPackage,
		},
	}
	module := &config.SwiftModule{
		ModuleType: "default",
	}
	if err := Generate(t.Context(), model, outDir, library, module); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		filename string
		wantDecl string
	}{
		{filename: "WKTType.swift", wantDecl: "public struct WKTType:"},
		{filename: "WKTType.swift", wantDecl: "public var fields: [WKTField] = []"},
		{filename: "WKTField.swift", wantDecl: "public struct WKTField:"},
		{filename: "WKTField.swift", wantDecl: "public enum Kind:"},
		{filename: "WKTSyntax.swift", wantDecl: "public enum WKTSyntax:"},
	} {
		content := testhelper.ReadFile(t, outDir, test.filename)
		testhelper.CheckContains(t, test.filename, content, test.wantDecl)
		testhelper.CheckNotContains(t, test.filename, content,
			"Foundation",
			"// limitations under the License.\n\n\n",
		)
	}
}

func TestGenerateMessage_AnyPackableDocComments(t *testing.T) {
	outDir := t.TempDir()

	msg := api.NewTestMessage("FooMessage").WithPackage("google.cloud.test.v1")
	model := api.NewTestAPI([]*api.Message{msg}, nil, nil)
	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	contentStr := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudTestV1", "FooMessage.swift")

	wantAnyBlock := `  /// The type URL for ` + "`FooMessage`: `\"type.googleapis.com/google.cloud.test.v1.FooMessage\"`." + `
  public static var _anyTypeUrl: Swift.String {
    return "type.googleapis.com/google.cloud.test.v1.FooMessage"
  }

  /// Initialize an instance of ` + "`FooMessage` by unpacking from a `GoogleWKT.WKTAny`." + `
  ///
  /// - Parameter any: The ` + "`GoogleWKT.WKTAny` instance to unpack." + `
  /// - Throws: An error if the type URL in ` + "`any` does not match `\"type.googleapis.com/google.cloud.test.v1.FooMessage\"`," + `
  ///   or if deserialization fails.
  public init(fromAny any: GoogleWKT.WKTAny) throws {
    self = try GoogleWKT._anyDeserialize(Self.self, from: any)
  }

  /// Packs this ` + "`FooMessage` into a `GoogleWKT.WKTStruct` representation." + `
  ///
  /// - Throws: An error if serialization fails.
  public func _pack() throws -> GoogleWKT.WKTStruct {
    return try GoogleWKT._anySerialize(message: self)
  }`

	got := testhelper.ExtractBlock(t, contentStr, "  /// The type URL for `FooMessage`", "GoogleWKT._anySerialize(message: self)\n  }")
	if diff := cmp.Diff(wantAnyBlock, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
