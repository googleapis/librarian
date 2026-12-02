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

package rust

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateProstHybrid(t *testing.T) {
	testhelper.RequireCommand(t, "protoc")
	testhelper.RequireCommand(t, "cargo")
	msg := api.NewTestMessage("Request").
		WithPackage("google.cloud.test.v1").
		WithFields(api.NewTestField("name").WithType(api.TypezString))
	variant := api.NewRoutingInfoVariantBuilder().WithFieldPath("name").Build()
	variant.SetAnnotations("initial-rv-codec")
	method := api.NewTestMethod("Get").
		WithInput(msg).
		WithOutput(msg).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").Build()).
		WithRouting(api.NewTestRoutingInfo("name", variant))
	method.PathInfo().SetAnnotations("initial-pi-codec")
	method.PathInfo().Bindings()[0].SetAnnotations("initial-codec")
	svc := api.NewTestService("Service").WithPackage("google.cloud.test.v1").WithMethods(method)
	model := api.NewTestAPI([]*api.Message{msg}, []*api.Enum{}, []*api.Service{svc})
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name             string
		rootTypeIDs      []string
		templateOverride string
		wantProstDir     bool
	}{
		{
			name:         "empty rootTypeIDs does not create prost dir",
			rootTypeIDs:  nil,
			wantProstDir: false,
		},
		{
			name:             "template override tonic does not create prost dir",
			rootTypeIDs:      []string{msg.ID()},
			templateOverride: "tonic",
			wantProstDir:     false,
		},
		{
			name:         "valid rootTypeIDs creates prost dir",
			rootTypeIDs:  []string{msg.ID()},
			wantProstDir: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			absSpecSource, err := filepath.Abs("../../testdata/googleapis/google/type")
			if err != nil {
				t.Fatal(err)
			}
			t.Chdir(outDir)
			const cargoLock = `version = 4

[[package]]
name = "prost-build"
version = "0.14.4"
source = "registry+https://github.com/rust-lang/crates.io-index"

[[package]]
name = "tonic-prost-build"
version = "0.14.8"
source = "registry+https://github.com/rust-lang/crates.io-index"
`
			if err := os.WriteFile(filepath.Join(outDir, "Cargo.lock"), []byte(cargoLock), 0o644); err != nil {
				t.Fatal(err)
			}
			lib := &config.Library{
				Name: "test-package",
				Rust: &config.RustCrate{
					TemplateOverride: test.templateOverride,
				},
			}
			srcs := &sources.Sources{
				Googleapis: filepath.Dir(filepath.Dir(absSpecSource)),
			}
			modelConfig := &parser.ModelConfig{
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: absSpecSource,
				Source:              sources.NewSourceConfig(srcs, []string{"googleapis"}),
				Codec: map[string]string{
					"package-name-override": "google-cloud-test",
					"package:g3-wkt":        "package=google-cloud-wkt,source=google.protobuf",
				},
			}
			err = generateProstHybrid(t.Context(), model, test.rootTypeIDs, lib, outDir, modelConfig)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			prostDir := filepath.Join(outDir, "src", "prost")
			_, err = os.Stat(prostDir)
			exists := err == nil
			if exists != test.wantProstDir {
				t.Errorf("prostDir exists = %v, want %v", exists, test.wantProstDir)
			}

			convertFile := filepath.Join(outDir, "src", "convert.rs")
			_, err = os.Stat(convertFile)
			exists = err == nil
			if exists != test.wantProstDir {
				t.Errorf("convert file exists = %v, want %v", exists, test.wantProstDir)
			}
		})
	}
}

func TestFilterModelToTypes(t *testing.T) {
	streamingMsg := api.NewTestMessage("StreamMsg").WithPackage("google.test.v1")
	unusedMsg := api.NewTestMessage("UnusedMsg").WithPackage("google.test.v1")

	model := api.NewTestAPI([]*api.Message{streamingMsg, unusedMsg}, []*api.Enum{}, []*api.Service{})

	filtered, unused, _, err := filterModelToTypes(model, []string{streamingMsg.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered.Messages()) != 1 || filtered.Messages()[0].ID() != streamingMsg.ID() {
		t.Errorf("got messages %v, want [%s]", filtered.Messages(), streamingMsg.ID())
	}
	if len(unused) != 1 || unused[0] != unusedMsg.ID() {
		t.Errorf("got unused %v, want [%s]", unused, unusedMsg.ID())
	}

	if got := filtered.Message(unusedMsg.ID()); got != unusedMsg {
		t.Errorf("filtered.Message(%q) = %v, want %v", unusedMsg.ID(), got, unusedMsg)
	}
}

func TestFilterModelToTypesUnusedFieldLookup(t *testing.T) {
	streamMsg := api.NewTestMessage("StreamMsg").WithPackage("google.test.v1")
	childData := api.NewTestMessage("ChildData").WithPackage("google.test.v1")
	unaryReq := api.NewTestMessage("UnaryReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("info").WithMessageType(childData),
	)

	model := api.NewTestAPI([]*api.Message{streamMsg, unaryReq, childData}, []*api.Enum{}, []*api.Service{})

	filtered, _, _, err := filterModelToTypes(model, []string{streamMsg.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered.Messages()) != 1 || filtered.Messages()[0].ID() != streamMsg.ID() {
		t.Errorf("got messages %v, want [%s]", filtered.Messages(), streamMsg.ID())
	}
	if got := filtered.Message(childData.ID()); got != childData {
		t.Errorf("filtered.Message(%q) = %v, want %v", childData.ID(), got, childData)
	}
	if got := filtered.Message(unaryReq.ID()); got != unaryReq {
		t.Errorf("filtered.Message(%q) = %v, want %v", unaryReq.ID(), got, unaryReq)
	}
}

func TestFilterModelToTypesExternalTypes(t *testing.T) {
	externalMsg := api.NewTestMessage("LatLng").WithPackage("google.type")
	externalEnum := api.NewTestEnum("DayOfWeek").WithPackage("google.type")
	streamMsg := api.NewTestMessage("StreamMsg").WithPackage("google.test.v1").WithFields(
		api.NewTestField("location").WithMessageType(externalMsg),
		api.NewTestField("day").WithEnumType(externalEnum),
	)

	// TODO(https://github.com/googleapis/librarian/issues/7980): build the model without post-build mutations.
	model := api.NewAPIBuilderFrom(api.NewTestAPI([]*api.Message{streamMsg}, []*api.Enum{}, []*api.Service{})).
		AddMessage(externalMsg).
		AddEnum(externalEnum).
		BuildWithoutValidations()
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	filtered, _, _, err := filterModelToTypes(model, []string{streamMsg.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered.Messages()) != 1 || filtered.Messages()[0].ID() != streamMsg.ID() {
		t.Errorf("got package messages %v, want [%s]", filtered.Messages(), streamMsg.ID())
	}
	if len(filtered.ExternalMessages()) != 1 || filtered.ExternalMessages()[0].ID() != externalMsg.ID() {
		t.Errorf("got ExternalMessages %v, want [%s]", filtered.ExternalMessages(), externalMsg.ID())
	}
	if len(filtered.ExternalEnums()) != 1 || filtered.ExternalEnums()[0].ID() != externalEnum.ID() {
		t.Errorf("got ExternalEnums %v, want [%s]", filtered.ExternalEnums(), externalEnum.ID())
	}
}

func TestFilterModelToTypesAnyError(t *testing.T) {
	anyMsg := api.NewTestMessage("AnyReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
	)

	anyModel := api.NewTestAPI([]*api.Message{anyMsg}, []*api.Enum{}, []*api.Service{})

	_, _, _, err := filterModelToTypes(anyModel, []string{anyMsg.ID()}, nil)
	if err == nil {
		t.Fatal("expected error for google.protobuf.Any, got nil")
	}
	wantErr := "cannot generate prost conversion: type google.protobuf.Any is unsupported:\n" +
		"  - .google.test.v1.AnyReq.details\n\n" +
		"To resolve this, allow dropping Any fields in prost conversion by adding them to allow_grpc_any_fields in librarian.yaml:\n" +
		"    rust:\n" +
		"      allow_grpc_any_fields:\n" +
		"        - .google.test.v1.AnyReq.details"
	if diff := cmp.Diff(wantErr, err.Error()); diff != "" {
		t.Errorf("error message mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterModelToStreamingMultipleAnyError(t *testing.T) {
	// Verify multiple unsupported Any fields are batched into a single sorted error
	anyMsg := api.NewTestMessage("AnyReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("metadata").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
	)
	chatAnyMethod := api.NewTestMethod("ChatAny").WithInput(anyMsg).WithOutput(anyMsg).WithBidiStreaming()
	anyService := api.NewTestService("AnyService").WithPackage("google.test.v1").WithMethods(chatAnyMethod)

	anyModel := api.NewTestAPI([]*api.Message{anyMsg}, []*api.Enum{}, []*api.Service{anyService})

	_, _, _, err := filterModelToTypes(anyModel, []string{anyMsg.ID()}, nil)
	if err == nil {
		t.Fatal("expected error for google.protobuf.Any, got nil")
	}

	wantErr := "cannot generate prost conversion: type google.protobuf.Any is unsupported:\n" +
		"  - .google.test.v1.AnyReq.details\n" +
		"  - .google.test.v1.AnyReq.metadata\n\n" +
		"To resolve this, allow dropping Any fields in prost conversion by adding them to allow_grpc_any_fields in librarian.yaml:\n" +
		"    rust:\n" +
		"      allow_grpc_any_fields:\n" +
		"        - .google.test.v1.AnyReq.details\n" +
		"        - .google.test.v1.AnyReq.metadata"

	if diff := cmp.Diff(wantErr, err.Error()); diff != "" {
		t.Errorf("error message mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterModelToStreamingPartialAllowedAny(t *testing.T) {
	// Verify allowing one Any field still reports the remaining unallowed Any fields
	anyMsg := api.NewTestMessage("AnyReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
		api.NewTestField("metadata").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
	)
	chatAnyMethod := api.NewTestMethod("ChatAny").WithInput(anyMsg).WithOutput(anyMsg).WithBidiStreaming()
	anyService := api.NewTestService("AnyService").WithPackage("google.test.v1").WithMethods(chatAnyMethod)

	anyModel := api.NewTestAPI([]*api.Message{anyMsg}, []*api.Enum{}, []*api.Service{anyService})

	_, _, _, err := filterModelToTypes(anyModel, []string{anyMsg.ID()}, []string{".google.test.v1.AnyReq.details"})
	if err == nil {
		t.Fatal("expected error for remaining google.protobuf.Any field, got nil")
	}

	wantErr := "cannot generate prost conversion: type google.protobuf.Any is unsupported:\n" +
		"  - .google.test.v1.AnyReq.metadata\n\n" +
		"To resolve this, allow dropping Any fields in prost conversion by adding them to allow_grpc_any_fields in librarian.yaml:\n" +
		"    rust:\n" +
		"      allow_grpc_any_fields:\n" +
		"        - .google.test.v1.AnyReq.metadata"

	if diff := cmp.Diff(wantErr, err.Error()); diff != "" {
		t.Errorf("error message mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterModelToStreamingNestedAndOneofAnyError(t *testing.T) {
	// Verify Any fields in nested messages and oneofs are all discovered and reported
	childMsg := api.NewTestMessage("ChildReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("extra").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
	)
	oneofField := api.NewTestField("payload").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any")
	oneof := api.NewTestOneOf("data").WithFields(oneofField)
	parentMsg := api.NewTestMessage("ParentReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("child").WithMessageType(childMsg),
	).WithOneOfs(oneof)

	chatMethod := api.NewTestMethod("Chat").WithInput(parentMsg).WithOutput(parentMsg).WithBidiStreaming()
	service := api.NewTestService("Service").WithPackage("google.test.v1").WithMethods(chatMethod)

	model := api.NewTestAPI([]*api.Message{parentMsg, childMsg}, []*api.Enum{}, []*api.Service{service})

	_, _, _, err := filterModelToTypes(model, []string{parentMsg.ID()}, nil)
	if err == nil {
		t.Fatal("expected error for google.protobuf.Any, got nil")
	}

	wantErr := "cannot generate prost conversion: type google.protobuf.Any is unsupported:\n" +
		"  - .google.test.v1.ParentReq.child.extra\n" +
		"  - .google.test.v1.ParentReq.payload\n\n" +
		"To resolve this, allow dropping Any fields in prost conversion by adding them to allow_grpc_any_fields in librarian.yaml:\n" +
		"    rust:\n" +
		"      allow_grpc_any_fields:\n" +
		"        - .google.test.v1.ParentReq.child.extra\n" +
		"        - .google.test.v1.ParentReq.payload"

	if diff := cmp.Diff(wantErr, err.Error()); diff != "" {
		t.Errorf("error message mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterModelToTypesAllowedAny(t *testing.T) {
	anyMsg := api.NewTestMessage("AnyReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any"),
		api.NewTestField("name").WithType(api.TypezString),
	)

	anyModel := api.NewTestAPI([]*api.Message{anyMsg}, []*api.Enum{}, []*api.Service{})

	filtered, _, _, err := filterModelToTypes(anyModel, []string{anyMsg.ID()}, []string{".google.test.v1.AnyReq.details"})
	if err != nil {
		t.Fatalf("expected success with allowGrpcAnyFields, got error: %v", err)
	}

	msg := filtered.Message(anyMsg.ID())
	if msg == nil {
		t.Fatalf("expected message %s in filtered model", anyMsg.ID())
	}
	if !msg.HasSkippedProtoConversionFields() {
		t.Errorf("expected msg.HasSkippedProtoConversionFields() to be true")
	}
	fields := msg.Fields()
	if len(fields) != 2 {
		t.Errorf("expected msg.Fields() to retain all 2 fields, got: %v", fields)
	}
	detailsField := slices.IndexFunc(fields, func(f *api.Field) bool { return f.Name() == "details" })
	if detailsField == -1 || !fields[detailsField].SkipProtoConversion() {
		t.Errorf("expected 'details' field to have SkipProtoConversion == true")
	}
	nameField := slices.IndexFunc(fields, func(f *api.Field) bool { return f.Name() == "name" })
	if nameField == -1 || fields[nameField].SkipProtoConversion() {
		t.Errorf("expected 'name' field to have SkipProtoConversion == false")
	}
}

func TestFilterModelToTypesGoogleRpcStatus(t *testing.T) {
	statusMsg := api.NewTestMessage("Status").WithPackage("google.rpc").WithFields(
		api.NewTestField("code").WithType(api.TypezInt32),
		api.NewTestField("message").WithType(api.TypezString),
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(".google.protobuf.Any").WithRepeated(),
	)

	reqMsg := api.NewTestMessage("StreamReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("status").WithMessageType(statusMsg),
	)

	// TODO(https://github.com/googleapis/librarian/issues/7980): build the model without post-build mutations.
	statusModel := api.NewAPIBuilderFrom(api.NewTestAPI([]*api.Message{reqMsg}, []*api.Enum{}, []*api.Service{})).
		AddMessage(statusMsg).
		BuildWithoutValidations()

	filtered, unused, hasStatus, err := filterModelToTypes(statusModel, []string{reqMsg.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error for google.rpc.Status: %v", err)
	}

	if len(filtered.Messages()) != 1 {
		t.Errorf("got %d messages, want 1 (StreamReq only, google.rpc.Status handled via Codec)", len(filtered.Messages()))
	}

	if !hasStatus {
		t.Errorf("expected hasStatus boolean from filterModelToTypes to be true, got false")
	}

	for _, u := range unused {
		if u == statusMsg.ID() {
			t.Errorf("google.rpc.Status should not be in unused list, got: %v", unused)
		}
	}
}

func TestFilterModelToTypesNestedTypeParentPreservation(t *testing.T) {
	child := api.NewTestMessage("Child")
	parent := api.NewTestMessage("Parent").WithPackage("google.test.v1").WithMessages(child)
	sibling := api.NewTestMessage("Sibling").WithPackage("google.test.v1")

	parent.WithFields(
		api.NewTestField("sibling_ref").WithMessageType(sibling),
	)

	streamReq := api.NewTestMessage("StreamReq").WithPackage("google.test.v1").WithFields(
		api.NewTestField("child_ref").WithMessageType(child),
	)

	model := api.NewTestAPI([]*api.Message{parent, sibling, streamReq}, []*api.Enum{}, []*api.Service{})

	_, unusedTypes, _, err := filterModelToTypes(model, []string{streamReq.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, unused := range unusedTypes {
		if unused == parent.ID() {
			t.Errorf("parent message %q should not be in unusedTypes", parent.ID())
		}
		if unused == child.ID() {
			t.Errorf("child message %q should not be in unusedTypes", child.ID())
		}
		if unused == sibling.ID() {
			t.Errorf("sibling field message %q of parent should not be in unusedTypes", sibling.ID())
		}
	}
}

func TestFilterModelToTypesMultipleRoots(t *testing.T) {
	for _, test := range []struct {
		name         string
		rootTypeIDs  []string
		wantMessages []string
		wantUnused   []string
	}{
		{
			name:         "single root only includes reachable types",
			rootTypeIDs:  []string{".google.test.v1.MsgA"},
			wantMessages: []string{".google.test.v1.MsgA"},
			wantUnused:   []string{".google.test.v1.MsgB", ".google.test.v1.MsgC"},
		},
		{
			name:         "multiple roots include all reachable types",
			rootTypeIDs:  []string{".google.test.v1.MsgA", ".google.test.v1.MsgB"},
			wantMessages: []string{".google.test.v1.MsgA", ".google.test.v1.MsgB"},
			wantUnused:   []string{".google.test.v1.MsgC"},
		},
		{
			name:         "all roots includes all messages",
			rootTypeIDs:  []string{".google.test.v1.MsgA", ".google.test.v1.MsgB", ".google.test.v1.MsgC"},
			wantMessages: []string{".google.test.v1.MsgA", ".google.test.v1.MsgB", ".google.test.v1.MsgC"},
			wantUnused:   nil,
		},
		{
			name:         "empty roots includes no messages",
			rootTypeIDs:  nil,
			wantMessages: nil,
			wantUnused:   []string{".google.test.v1.MsgA", ".google.test.v1.MsgB", ".google.test.v1.MsgC"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msgA := api.NewTestMessage("MsgA").WithPackage("google.test.v1")
			msgB := api.NewTestMessage("MsgB").WithPackage("google.test.v1")
			msgC := api.NewTestMessage("MsgC").WithPackage("google.test.v1")

			model := api.NewTestAPI([]*api.Message{msgA, msgB, msgC}, []*api.Enum{}, []*api.Service{})

			filtered, unused, _, err := filterModelToTypes(model, test.rootTypeIDs, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var gotMessages []string
			for _, m := range filtered.Messages() {
				gotMessages = append(gotMessages, m.ID())
			}
			less := func(a, b string) bool { return a < b }
			if diff := cmp.Diff(test.wantMessages, gotMessages, cmpopts.SortSlices(less), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("mismatch in filtered messages (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantUnused, unused, cmpopts.SortSlices(less), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("mismatch in unused messages (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFilterModelToTypesCyclicRecursion(t *testing.T) {
	// A message with a field referring back to itself or its parent should not infinite loop
	parent := api.NewTestMessage("Node").WithPackage("google.test.v1")
	parent.WithFields(
		api.NewTestField("child").WithMessageType(parent),
	)
	model := api.NewTestAPI([]*api.Message{parent}, []*api.Enum{}, []*api.Service{})

	filtered, _, _, err := filterModelToTypes(model, []string{parent.ID()}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered.Messages()) != 1 {
		t.Errorf("expected 1 parsed message, got %d", len(filtered.Messages()))
	}
}
