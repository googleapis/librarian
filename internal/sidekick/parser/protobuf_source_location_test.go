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

package parser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sources"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/pluginpb"
)

func parseTestProtoFile(t *testing.T, protoFile string) *api.API {
	t.Helper()
	requireProtoc(t)
	cfg := &ModelConfig{
		SpecificationSource: "testdata",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis:  "../../testdata/googleapis",
				ProtobufSrc: "testdata",
			},
			ActiveRoots: []string{"googleapis", "protobuf-src"},
			IncludeList: []string{protoFile},
		},
	}
	model, err := ParseProtobuf(cfg)
	if err != nil {
		t.Fatalf("ParseProtobuf(%q) unexpected error: %v", protoFile, err)
	}
	return model
}

func assertSourceLocation(t *testing.T, got api.SourceLocation, wantFile string, wantLine int, label string) {
	t.Helper()
	want := api.SourceLocation{File: wantFile, Line: wantLine}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s SourceLocation mismatch (-want +got):\n%s", label, diff)
	}
}

func TestProtobuf_SourceLocations_CommentsAndService(t *testing.T) {
	model := parseTestProtoFile(t, "comments.proto")

	svc := model.Service(".test.Service")
	if svc == nil {
		t.Fatal("missing .test.Service")
	}
	assertSourceLocation(t, svc.SourceLocation(), "comments.proto", 75, "Service")

	method := model.Method(".test.Service.Create")
	if method == nil {
		t.Fatal("missing .test.Service.Create")
	}
	assertSourceLocation(t, method.SourceLocation(), "comments.proto", 83, "Service.Create")

	req := model.Message(".test.Request")
	if req == nil {
		t.Fatal("missing .test.Request")
	}
	assertSourceLocation(t, req.SourceLocation(), "comments.proto", 31, "Request")
	assertSourceLocation(t, req.Fields()[0].SourceLocation(), "comments.proto", 35, "Request.parent")

	nested := model.Message(".test.Response.Nested")
	if nested == nil {
		t.Fatal("missing .test.Response.Nested")
	}
	assertSourceLocation(t, nested.SourceLocation(), "comments.proto", 61, "Response.Nested")
	assertSourceLocation(t, nested.Fields()[0].SourceLocation(), "comments.proto", 68, "Response.Nested.path")

	status := model.Enum(".test.Response.Status")
	if status == nil {
		t.Fatal("missing .test.Response.Status")
	}
	assertSourceLocation(t, status.SourceLocation(), "comments.proto", 47, "Response.Status")
	// EnumValue.ID() is empty from the protobuf parser and resolves via parent enum.
	assertSourceLocation(t, status.Values()[0].SourceLocation(), "comments.proto", 52, "Response.Status.NOT_READY")
	assertSourceLocation(t, status.Values()[1].SourceLocation(), "comments.proto", 54, "Response.Status.READY")

	assertSourceLocation(t, model.SourceLocation(".test.Service"), "comments.proto", 75, "API.SourceLocation(.test.Service)")
	assertSourceLocation(t, model.SourceLocation("test.Service"), "comments.proto", 75, "API.SourceLocation(test.Service)")
	assertSourceLocation(t, model.SourceLocation(".test.Response.NOT_READY"), "comments.proto", 52, "API.SourceLocation(canonical EnumValue)")
	assertSourceLocation(t, model.SourceLocation(".test.Response.Status.NOT_READY"), "comments.proto", 52, "API.SourceLocation(enum-qualified EnumValue)")
}

func TestProtobuf_SourceLocations_ImportsKeepDocumentationScoped(t *testing.T) {
	model := parseTestProtoFile(t, "with_import.proto")

	localMsg := model.Message(".test.LocalMessage")
	if localMsg == nil {
		t.Fatal("missing .test.LocalMessage")
	}
	assertSourceLocation(t, localMsg.SourceLocation(), "with_import.proto", 21, "LocalMessage")
	if localMsg.Documentation() == "" {
		t.Error("expected LocalMessage.Documentation() to be populated")
	}

	importedMsg := model.Message(".away.ImportedMessage")
	if importedMsg == nil {
		t.Fatal("missing .away.ImportedMessage")
	}
	assertSourceLocation(t, importedMsg.SourceLocation(), "imported.proto", 19, "ImportedMessage")
	if importedMsg.Documentation() != "" {
		t.Errorf("ImportedMessage.Documentation() = %q, want empty string", importedMsg.Documentation())
	}
	assertSourceLocation(t, importedMsg.Fields()[0].SourceLocation(), "imported.proto", 21, "ImportedMessage.parent")

	importedEnum := model.Enum(".away.ImportedEnum")
	if importedEnum == nil {
		t.Fatal("missing .away.ImportedEnum")
	}
	assertSourceLocation(t, importedEnum.SourceLocation(), "imported.proto", 25, "ImportedEnum")
	if importedEnum.Documentation() != "" {
		t.Errorf("ImportedEnum.Documentation() = %q, want empty string", importedEnum.Documentation())
	}
	assertSourceLocation(t, importedEnum.Values()[0].SourceLocation(), "imported.proto", 26, "ImportedEnum.ONE")

	assertSourceLocation(t, model.SourceLocation("test.LocalEnum.BLUE"), "with_import.proto", 32, "API.SourceLocation(BLUE)")
	assertSourceLocation(t, model.SourceLocation(".away.ONE"), "imported.proto", 26, "API.SourceLocation(.away.ONE)")
}

func TestProtobuf_SourceLocations_OneOfsAndMaps(t *testing.T) {
	oneofModel := parseTestProtoFile(t, "oneofs.proto")
	fake := oneofModel.Message(".test.Fake")
	if fake == nil {
		t.Fatal("missing .test.Fake")
	}
	if len(fake.OneOfs()) != 1 {
		t.Fatalf("len(Fake.OneOfs()) = %d, want 1", len(fake.OneOfs()))
	}
	choice := fake.OneOfs()[0]
	assertSourceLocation(t, choice.SourceLocation(), "oneofs.proto", 25, "OneOf choice")
	assertSourceLocation(t, oneofModel.SourceLocation(".test.Fake.field_one"), "oneofs.proto", 27, "OneOf field_one")

	mapModel := parseTestProtoFile(t, "map_fields.proto")
	mapFake := mapModel.Message(".test.Fake")
	if mapFake == nil {
		t.Fatal("missing .test.Fake in map_fields.proto")
	}
	assertSourceLocation(t, mapFake.Fields()[0].SourceLocation(), "map_fields.proto", 24, "singular_map")
	singularMap := mapModel.Map(".test.Fake.SingularMapEntry")
	if singularMap == nil {
		t.Fatal("missing .test.Fake.SingularMapEntry")
	}
	// protoc synthesizes map entry messages without SourceCodeInfo line spans.
	assertSourceLocation(t, singularMap.Key().SourceLocation(), "map_fields.proto", 0, "synthetic map key")
	assertSourceLocation(t, singularMap.Value().SourceLocation(), "map_fields.proto", 0, "synthetic map value")
}

func TestProtobuf_SourceLocations_ExtensionsEmptyPkgAndDuplicates(t *testing.T) {
	file := &descriptorpb.FileDescriptorProto{
		Name:   new("root.proto"),
		Syntax: new("proto3"),
		Extension: []*descriptorpb.FieldDescriptorProto{
			{Name: new("top_ext")},
		},
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: new("Container"),
				Extension: []*descriptorpb.FieldDescriptorProto{
					{Name: new("nested_ext")},
				},
				NestedType: []*descriptorpb.DescriptorProto{
					{Name: new("Inner")},
				},
			},
		},
		SourceCodeInfo: &descriptorpb.SourceCodeInfo{
			Location: []*descriptorpb.SourceCodeInfo_Location{
				// Duplicate path entries: first non-zero line must win.
				{Path: []int32{fileDescriptorMessageType, 0}, Span: []int32{9, 0, 15, 1}},
				{Path: []int32{fileDescriptorMessageType, 0}, Span: []int32{99, 0, 99, 1}},
				{Path: []int32{fileDescriptorExtension, 0}, Span: []int32{4, 0, 4, 20}},
				{Path: []int32{fileDescriptorMessageType, 0, messageDescriptorExtension, 0}, Span: []int32{11, 2, 11, 20}},
				{Path: []int32{fileDescriptorMessageType, 0, messageDescriptorNestedType, 0}, Span: []int32{12, 2, 12, 18}},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"root.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{file},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{file},
	}

	model, err := makeAPIForProtobuf(nil, req)
	if err != nil {
		t.Fatalf("makeAPIForProtobuf() unexpected error: %v", err)
	}
	built, err := api.NewAPIBuilderFrom(model).Build()
	if err != nil {
		t.Fatalf("Build() unexpected error: %v", err)
	}

	assertSourceLocation(t, built.SourceLocation("Container"), "root.proto", 10, "Container by name")
	assertSourceLocation(t, built.SourceLocation("..Container"), "root.proto", 10, "Container by .. ID")
	assertSourceLocation(t, built.SourceLocation("top_ext"), "root.proto", 5, "top_ext")
	assertSourceLocation(t, built.SourceLocation("Container.nested_ext"), "root.proto", 12, "nested_ext")
	assertSourceLocation(t, built.SourceLocation("Container.Inner"), "root.proto", 13, "Inner")

	if len(built.Messages()) != 1 {
		t.Fatalf("len(built.Messages()) = %d, want 1", len(built.Messages()))
	}
	assertSourceLocation(t, built.Messages()[0].SourceLocation(), "root.proto", 10, "Container.SourceLocation()")
}

func TestProtobuf_SourceLocations_MixinDeduplication(t *testing.T) {
	locationsFile := &descriptorpb.FileDescriptorProto{
		Name:    new("google/cloud/location/locations.proto"),
		Package: new("google.cloud.location"),
		Syntax:  new("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: new("GetLocationRequest"),
				Field: []*descriptorpb.FieldDescriptorProto{
					{
						Name:     new("name"),
						Number:   new(int32(1)),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
						JsonName: new("name"),
					},
				},
			},
			{Name: new("Location")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name: new("Locations"),
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       new("GetLocation"),
						InputType:  new(".google.cloud.location.GetLocationRequest"),
						OutputType: new(".google.cloud.location.Location"),
					},
				},
			},
		},
		SourceCodeInfo: &descriptorpb.SourceCodeInfo{
			Location: []*descriptorpb.SourceCodeInfo_Location{
				{Path: []int32{fileDescriptorService, 0}, Span: []int32{40, 0, 50, 1}},
				{Path: []int32{fileDescriptorService, 0, serviceDescriptorProtoMethod, 0}, Span: []int32{45, 2, 48, 3}},
			},
		},
	}
	mainFile := &descriptorpb.FileDescriptorProto{
		Name:    new("test.proto"),
		Package: new("test"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("TestService")},
		},
		SourceCodeInfo: &descriptorpb.SourceCodeInfo{
			Location: []*descriptorpb.SourceCodeInfo_Location{
				{Path: []int32{fileDescriptorService, 0}, Span: []int32{19, 0, 21, 1}},
			},
		},
	}

	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Apis: []*apipb.Api{
			{Name: "google.cloud.location.Locations"},
			{Name: "test.TestService"},
		},
		Http: &annotations.Http{
			Rules: []*annotations.HttpRule{
				{
					Selector: "google.cloud.location.Locations.GetLocation",
					Pattern: &annotations.HttpRule_Get{
						Get: "/v1/{name=projects/*/locations/*}",
					},
				},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"test.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{mainFile},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{mainFile, locationsFile},
	}

	model, err := makeAPIForProtobuf(serviceConfig, req)
	if err != nil {
		t.Fatalf("makeAPIForProtobuf() unexpected error: %v", err)
	}
	built, err := api.NewAPIBuilderFrom(model).Build()
	if err != nil {
		t.Fatalf("Build() unexpected error: %v", err)
	}

	method := built.Method(".test.TestService.GetLocation")
	if method == nil {
		t.Fatal("missing mixin method .test.TestService.GetLocation")
	}
	assertSourceLocation(t, method.SourceLocation(), "google/cloud/location/locations.proto", 46, "mixin GetLocation.SourceLocation()")
	assertSourceLocation(t, built.SourceLocation(".google.cloud.location.Locations"), "google/cloud/location/locations.proto", 41, "Locations")
	assertSourceLocation(t, built.SourceLocation(".google.cloud.location.Locations.GetLocation"), "google/cloud/location/locations.proto", 46, "Locations.GetLocation")
}
