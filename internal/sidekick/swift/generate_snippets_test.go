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

func TestGenerateSnippets(t *testing.T) {
	for _, test := range []struct {
		name     string
		repeated bool
		file     string
		want     string
	}{
		{
			name:     "quickstart singular",
			repeated: false,
			file:     "TestServiceQuickstart.swift",
			want: `func sample(name: String, ) async throws {
  let client = try Test.TestServiceClient()
  let response = try await client.getThing(
    request: GetThingRequest()
  .with {
    $0.name = "\(name)"
  }
)
  print("Success: \(response)")
}`,
		},
		{
			name:     "quickstart repeated",
			repeated: true,
			file:     "TestServiceQuickstart.swift",
			want: `func sample(name: String, ) async throws {
  let client = try Test.TestServiceClient()
  let response = try await client.getThing(
    request: GetThingRequest()
  .with {
    $0.name = ["\(name)"]
  }
)
  print("Success: \(response)")
}`,
		},
		{
			name:     "method snippet singular",
			repeated: false,
			file:     "TestService_GetThing.swift",
			want: `func sample(client: TestServiceClient, name: String) async throws {
  let response = try await client.getThing(
    request: GetThingRequest()
  .with {
    $0.name = "\(name)"
  }
)
  print("Success: \(response)")
}`,
		},
		{
			name:     "method snippet repeated",
			repeated: true,
			file:     "TestService_GetThing.swift",
			want: `func sample(client: TestServiceClient, name: String) async throws {
  let response = try await client.getThing(
    request: GetThingRequest()
  .with {
    $0.name = ["\(name)"]
  }
)
  print("Success: \(response)")
}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			thingResource := api.NewTestResource("test.googleapis.com/Thing").
				WithSingular("thing").
				WithPlural("things")
			thing := api.NewTestMessage("Thing").WithResource(thingResource).WithFields(
				api.NewTestField("name").WithType(api.TypezString).WithResourceReference(
					thingResource.Type(),
				),
				api.NewTestField("cool_attribute").WithType(api.TypezBytes),
			)
			name := api.NewTestField("name").
				WithType(api.TypezString).
				WithResourceReference(thingResource.Type())
			if test.repeated {
				name = name.WithRepeated()
			}
			getThingRequest := api.NewTestMessage("GetThingRequest").
				WithFields(name)
			getThing := api.NewTestMethod("GetThing").
				WithInput(getThingRequest).
				WithOutput(thing).
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("one").Build())
			testService := api.NewTestService("TestService").WithMethods(getThing)
			model := api.NewTestAPI([]*api.Message{thing, getThingRequest}, nil, []*api.Service{testService}).
				WithPackageName("test").
				WithRegisteredResources(thingResource)
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			library := &config.Library{
				Swift: swiftConfig(t, nil),
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}
			contents := testhelper.ReadFile(t, outDir, "Snippets", test.file)
			testhelper.CheckContains(t, test.file, contents, "// snippet.show\nimport Test\n\nfunc sample(")
			testhelper.CheckNotContains(t, test.file, contents, "Foundation")
			got := testhelper.ExtractBlock(t, contents, "func sample(", "\n}")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestGenerateSnippets_Diagnose covers the generated snippets.
//
// A snippet is a standalone executable, so nothing in it is ever marked
// deprecated. Unlike the public client, it needs the attribute even when the
// method or the service it exercises is deprecated.
func TestGenerateSnippets_Diagnose(t *testing.T) {
	for _, test := range []struct {
		name              string
		serviceDeprecated bool
		methodDeprecated  bool
		fieldDeprecated   bool
		wantSample        bool
		wantRunner        bool
	}{
		{
			name:              "deprecated-service",
			serviceDeprecated: true,
			wantSample:        true,
			wantRunner:        true,
		},
		{
			name:             "deprecated-method",
			methodDeprecated: true,
			wantSample:       true,
		},
		{
			name:            "deprecated-request-field",
			fieldDeprecated: true,
			wantSample:      true,
		},
		{
			name: "not-deprecated",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			thingResource := api.NewTestResource("test.googleapis.com/Thing").
				WithSingular("thing").
				WithPlural("things")
			thing := api.NewTestMessage("Thing").WithResource(thingResource).WithFields(
				api.NewTestField("name").WithType(api.TypezString).WithResourceReference(
					thingResource.Type(),
				),
			)
			getThingRequest := api.NewTestMessage("GetThingRequest").WithFields(
				api.NewTestField("name").
					WithType(api.TypezString).
					WithResourceReference(thingResource.Type()).
					WithDeprecated(test.fieldDeprecated),
			)
			getThing := api.NewTestMethod("GetThing").
				WithInput(getThingRequest).
				WithOutput(thing).
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("one").Build()).
				WithDeprecated(test.methodDeprecated)
			testService := api.NewTestService("TestService").
				WithDeprecated(test.serviceDeprecated).
				WithMethods(getThing)
			model := api.NewTestAPI([]*api.Message{thing, getThingRequest}, nil, []*api.Service{testService}).
				WithPackageName("test").
				WithRegisteredResources(thingResource)
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			library := &config.Library{
				Swift: swiftConfig(t, nil),
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}

			// The method snippet names the client type, the method and the
			// request fields; the runner's `main()` only names the client type.
			methodSnippet := testhelper.ReadFile(t, outDir, "Snippets", "TestService_GetThing.swift")
			checkDiagnose(t, methodSnippet, "", "func sample(", test.wantSample)
			checkDiagnose(t, methodSnippet, "    ", "static func main()", test.wantRunner)

			// The client snippet inlines the quickstart method's body, so it
			// names everything the method snippet does.
			checkDiagnose(t, testhelper.ReadFile(t, outDir, "Snippets", "TestServiceQuickstart.swift"), "", "func sample(", test.wantSample)
		})
	}
}

func TestGenerateSnippets_UpdateMask(t *testing.T) {
	outDir := t.TempDir()
	thingResource := api.NewTestResource("test.googleapis.com/Thing").
		WithSingular("thing").
		WithPlural("things")
	thing := api.NewTestMessage("Thing").WithResource(thingResource).WithFields(
		api.NewTestField("name").WithType(api.TypezString).WithResourceReference(
			thingResource.Type(),
		),
	)
	updateMask := api.NewTestField("update_mask").WithType(api.TypezMessage).WithTypezID(api.WktFieldMaskID)
	updateThingRequest := api.NewTestMessage("UpdateThingRequest").WithFields(
		api.NewTestField("name").WithType(api.TypezString).WithResourceReference(thingResource.Type()),
		updateMask,
	)
	updateThing := api.NewTestMethod("UpdateThing").
		WithInput(updateThingRequest).
		WithOutput(thing).
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build())
	testService := api.NewTestService("TestService").WithMethods(updateThing)
	model := api.NewTestAPI([]*api.Message{thing, updateThingRequest}, nil, []*api.Service{testService}).
		WithPackageName("test").
		WithRegisteredResources(thingResource)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	updateThing.WithSampleInfo(api.NewSampleInfoBuilder().
		WithUpdateMaskField(updateMask).
		Build())
	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	contents := testhelper.ReadFile(t, outDir, "Snippets", "TestService_UpdateThing.swift")
	testhelper.CheckContains(t, "TestService_UpdateThing.swift", contents,
		"import GoogleWKT",
		`$0.updateMask = GoogleWKT.WKTFieldMask(paths: ["field.path1", "field.path2"])`,
	)
}

func TestGenerateSnippets_List(t *testing.T) {
	outDir := t.TempDir()
	thing := api.NewTestMessage("Thing").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	pageToken := api.NewTestField("page_token").WithType(api.TypezString)
	listThingsRequest := api.NewTestMessage("ListThingsRequest").WithFields(
		api.NewTestField("parent").WithType(api.TypezString),
		pageToken,
	)
	thingsField := api.NewTestField("things").WithMessageType(thing).WithRepeated()
	nextPageTokenField := api.NewTestField("next_page_token").WithType(api.TypezString)
	listThingsResponse := api.NewTestMessage("ListThingsResponse").
		WithFields(thingsField, nextPageTokenField).
		WithPagination(nextPageTokenField, thingsField)
	listThings := api.NewTestMethod("ListThings").
		WithInput(listThingsRequest).
		WithOutput(listThingsResponse).
		WithPagination(pageToken).
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build())
	testService := api.NewTestService("TestService").WithMethods(listThings)
	model := api.NewTestAPI([]*api.Message{thing, listThingsRequest, listThingsResponse}, nil, []*api.Service{testService}).
		WithPackageName("test")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	library := &config.Library{
		Swift: swiftConfig(t, []config.SwiftDependency{
			{
				Name:               "GoogleGax",
				RequiredByServices: true,
			},
		}),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	contents := testhelper.ReadFile(t, outDir, "Snippets", "TestService_ListThings.swift")
	got := testhelper.ExtractBlock(t, contents, "func sample(", "\n}")
	want := `func sample(client: TestServiceClient) async throws {
  let items = client.listThingsByItems(
    request: ListThingsRequest()
  /* set fields using .with { $0... } */
)
  for try await item in items {
    print("  \(item)")
  }
}`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateSnippets_LRO(t *testing.T) {
	outDir := t.TempDir()
	operationType := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	metadataType := api.NewTestMessage("OperationMetadata").WithPackage("test")
	thing := api.NewTestMessage("Thing").WithPackage("test").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	createThingRequest := api.NewTestMessage("CreateThingRequest").WithPackage("test").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	createThing := api.NewTestMethod("CreateThing").
		WithInput(createThingRequest).
		WithOutput(operationType).
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build()).
		WithOperationInfo(api.NewTestOperationInfo(thing.ID(), metadataType.ID()))
	testService := api.NewTestService("TestService").WithPackage("test").WithMethods(createThing)
	model := api.NewTestAPI([]*api.Message{thing, metadataType, createThingRequest, operationType}, nil, []*api.Service{testService}).
		WithPackageName("test")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	library := &config.Library{
		Swift: swiftConfig(t, []config.SwiftDependency{
			{Name: "GoogleGax", RequiredByServices: true},
			{ApiPackage: "google.longrunning", Name: "GoogleCloudLongrunningV1"},
		}),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	contents := testhelper.ReadFile(t, outDir, "Snippets", "TestService_CreateThing.swift")
	got := testhelper.ExtractBlock(t, contents, "func sample(", "\n}")
	want := `func sample(client: TestServiceClient) async throws {
  let response = try await client.createThingPollingUntilDone(
    request: CreateThingRequest()
  /* set fields using .with { $0... } */
)
  print("Success: \(response)")
}`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateSnippets_LRO_Empty(t *testing.T) {
	outDir := t.TempDir()
	operationType := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	metadataType := api.NewTestMessage("OperationMetadata").WithPackage("test")
	deleteThingRequest := api.NewTestMessage("DeleteThingRequest").WithPackage("test").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	deleteThing := api.NewTestMethod("DeleteThing").
		WithInput(deleteThingRequest).
		WithOutput(operationType).
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build()).
		WithOperationInfo(api.NewTestOperationInfo(".google.protobuf.Empty", metadataType.ID()))
	testService := api.NewTestService("TestService").WithPackage("test").WithMethods(deleteThing)
	model := api.NewTestAPI([]*api.Message{metadataType, deleteThingRequest, operationType}, nil, []*api.Service{testService}).
		WithPackageName("test")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	library := &config.Library{
		Swift: swiftConfig(t, []config.SwiftDependency{
			{Name: "GoogleGax", RequiredByServices: true},
			{ApiPackage: "google.longrunning", Name: "GoogleCloudLongrunningV1"},
		}),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	contents := testhelper.ReadFile(t, outDir, "Snippets", "TestService_DeleteThing.swift")
	got := testhelper.ExtractBlock(t, contents, "func sample(", "\n}")
	want := `func sample(client: TestServiceClient) async throws {
  try await client.deleteThingPollingUntilDone(
    request: DeleteThingRequest()
  /* set fields using .with { $0... } */
)
  print("Success")
}`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateSnippets_PerServiceTraits_NoFoundation(t *testing.T) {
	outDir := t.TempDir()
	pkg := "google.cloud.test.v1"
	thing := api.NewTestMessage("Thing").WithPackage(pkg).WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	getThingRequest := api.NewTestMessage("GetThingRequest").WithPackage(pkg).WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	getThing := api.NewTestMethod("GetThing").
		WithInput(getThingRequest).
		WithOutput(thing).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build())
	testService := api.NewTestService("TestService").WithPackage(pkg).WithMethods(getThing)
	model := api.NewTestAPI([]*api.Message{thing, getThingRequest}, nil, []*api.Service{testService}).
		WithPackageName(pkg)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	cfg := swiftConfig(t, nil)
	cfg.PerServiceTraits = true
	library := &config.Library{
		Name:  "google-cloud-test-v1",
		Swift: cfg,
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{"TestServiceQuickstart.swift", "TestService_GetThing.swift"} {
		t.Run(file, func(t *testing.T) {
			contents := testhelper.ReadFile(t, outDir, "Snippets", file)
			testhelper.CheckContains(t, file, contents, "#if TestService\n// snippet.show\nimport GoogleCloudTestV1\n\n")
			testhelper.CheckNotContains(t, file, contents, "Foundation")
		})
	}
}
