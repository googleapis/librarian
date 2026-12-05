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
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestProtobuf_ImportedSourceCodeInfoAndLocations(t *testing.T) {
	requireProtoc(t)

	got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "with_import.proto"))
	if err != nil {
		t.Fatal(err)
	}

	if diff := cmp.Diff([]string{"with_import.proto"}, got.ServiceProtoFiles()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"imported.proto"}, got.FileDependencies("with_import.proto")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// Imported message and its fields must preserve SourceFile, SourceLine, and
	// untrimmed RawDocumentation while leaving trimmed Documentation empty.
	importedMsg := got.Message(".away.ImportedMessage")
	if importedMsg == nil {
		t.Fatal("missing .away.ImportedMessage")
	}
	if diff := cmp.Diff("imported.proto", importedMsg.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(19, importedMsg.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" This is an imported message, it should not be generated.\n", importedMsg.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("", importedMsg.Documentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	parentField := importedMsg.Fields()[0]
	if diff := cmp.Diff("imported.proto", parentField.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(21, parentField.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" A field to make the message non-empty.\n", parentField.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("", parentField.Documentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	for _, test := range []struct {
		name     string
		symbol   string
		wantFile string
		wantLine int
	}{
		{
			name:     "local message without dot",
			symbol:   "test.LocalMessage",
			wantFile: "with_import.proto",
			wantLine: 21,
		},
		{
			name:     "local field with dot",
			symbol:   ".test.LocalMessage.payload",
			wantFile: "with_import.proto",
			wantLine: 23,
		},
		{
			name:     "imported message",
			symbol:   "away.ImportedMessage",
			wantFile: "imported.proto",
			wantLine: 19,
		},
		{
			name:     "imported field",
			symbol:   "away.ImportedMessage.parent",
			wantFile: "imported.proto",
			wantLine: 21,
		},
		{
			name:     "imported enum",
			symbol:   "away.ImportedEnum",
			wantFile: "imported.proto",
			wantLine: 25,
		},
		{
			name:     "imported enum value canonical protobuf full name",
			symbol:   "away.ONE",
			wantFile: "imported.proto",
			wantLine: 26,
		},
		{
			name:     "imported enum value enum-qualified name",
			symbol:   "away.ImportedEnum.ONE",
			wantFile: "imported.proto",
			wantLine: 26,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotFile, gotLine, ok := got.SourceLocation(test.symbol)
			if !ok {
				t.Fatalf("SourceLocation(%q) not found", test.symbol)
			}
			if diff := cmp.Diff(test.wantFile, gotFile); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantLine, gotLine); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtobuf_CommentsRawAndNestedLocations(t *testing.T) {
	requireProtoc(t)

	got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "comments.proto"))
	if err != nil {
		t.Fatal(err)
	}

	svc := got.Service(".test.Service")
	if svc == nil {
		t.Fatal("missing .test.Service")
	}
	if diff := cmp.Diff("comments.proto", svc.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(75, svc.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" A service.\n\n With a longer service description.\n", svc.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"https://www.googleapis.com/auth/cloud-platform"}, svc.OAuthScopes()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	m := got.Method(".test.Service.Create")
	if m == nil {
		t.Fatal("missing .test.Service.Create")
	}
	if diff := cmp.Diff("comments.proto", m.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(83, m.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" Some RPC.\n\n It does not do much.\n", m.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	wantHTTP := &api.RawHTTPRule{
		Verb: "POST",
		Path: "/v1/{parent=projects/*}/foos",
		Body: "*",
	}
	if diff := cmp.Diff(wantHTTP, m.RawHTTP()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	statusEnum := got.Enum(".test.Response.Status")
	if statusEnum == nil {
		t.Fatal("missing .test.Response.Status")
	}
	if diff := cmp.Diff("comments.proto", statusEnum.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(47, statusEnum.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" Some enum.\n\n Line 1.\n Line 2.\n", statusEnum.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if len(statusEnum.Values()) < 2 {
		t.Fatalf("len(statusEnum.Values()) = %d, want >= 2", len(statusEnum.Values()))
	}
	notReady := statusEnum.Values()[0]
	if diff := cmp.Diff("comments.proto", notReady.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(52, notReady.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" The first enum value description.\n\n Value Line 1.\n Value Line 2.\n", notReady.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// Verify nested enum values and methods are in SourceLocation.
	for _, test := range []struct {
		symbol   string
		wantLine int
	}{
		{"test.Response.Nested", 61},
		{"test.Response.Nested.path", 68},
		{"test.Response.Status", 47},
		{"test.Response.NOT_READY", 52},
		{"test.Response.Status.NOT_READY", 52},
		{"test.Service", 75},
		{"test.Service.Create", 83},
	} {
		t.Run(test.symbol, func(t *testing.T) {
			file, line, ok := got.SourceLocation(test.symbol)
			if !ok {
				t.Fatalf("SourceLocation(%q) not found", test.symbol)
			}
			if diff := cmp.Diff("comments.proto", file); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantLine, line); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtobuf_RawMethodSignatures(t *testing.T) {
	requireProtoc(t)

	got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "method_signatures.proto"))
	if err != nil {
		t.Fatal(err)
	}

	method := got.Method(".test.Service.CreateFoo")
	if method == nil {
		t.Fatal("missing .test.Service.CreateFoo")
	}

	wantRaw := []string{
		"parent,foo_id,flags",
		"foo_id,parent",
		"parent, flags",
		"",
		"root.display_name",
	}
	if diff := cmp.Diff(wantRaw, method.RawMethodSignatures()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	// Existing parsed Signatures() must stay unchanged (3 entries).
	if diff := cmp.Diff(3, len(method.Signatures())); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestProtobuf_RawRoutingParameters(t *testing.T) {
	requireProtoc(t)

	got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "routing_info.proto"))
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name     string
		methodID string
		want     []*api.RawRoutingParameter
	}{
		{
			name:     "empty path_template preserved",
			methodID: ".test.TestService.Example1",
			want: []*api.RawRoutingParameter{
				{Field: "app_profile_id", PathTemplate: ""},
			},
		},
		{
			name:     "multiple parameters preserve exact proto order",
			methodID: ".test.TestService.Example9",
			want: []*api.RawRoutingParameter{
				{Field: "table_name", PathTemplate: "projects/*/{table_location=instances/*}/tables/*"},
				{Field: "table_name", PathTemplate: "{table_location=regions/*/zones/*}/tables/*"},
				{Field: "table_name", PathTemplate: "{routing_id=projects/*}/**"},
				{Field: "app_profile_id", PathTemplate: "{routing_id=**}"},
				{Field: "app_profile_id", PathTemplate: "profiles/{routing_id=*}"},
			},
		},
		{
			name:     "explicit empty routing annotation returns empty non-nil slice",
			methodID: ".test.TestService.ExplicitEmptyRouting",
			want:     []*api.RawRoutingParameter{},
		},
		{
			name:     "no routing annotation returns nil",
			methodID: ".test.TestService.ImplicitHttpOnly",
			want:     nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			method := got.Method(test.methodID)
			if method == nil {
				t.Fatalf("missing method %s", test.methodID)
			}
			if diff := cmp.Diff(test.want, method.RawRoutingParameters()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtobuf_FieldPresenceNumberAndUUID4(t *testing.T) {
	requireProtoc(t)

	t.Run("proto2 presence and numbers", func(t *testing.T) {
		got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "proto2.proto"))
		if err != nil {
			t.Fatal(err)
		}
		msg := got.Message(".test.Fake")
		if msg == nil {
			t.Fatal("missing .test.Fake")
		}
		gotPresence := map[string]bool{}
		gotNumbers := map[string]int32{}
		for _, f := range msg.Fields() {
			gotPresence[f.Name()] = f.HasPresence()
			gotNumbers[f.Name()] = f.Number()
		}
		wantPresence := map[string]bool{
			"f_int32":    true,
			"f_string":   true,
			"f_enum":     true,
			"f_default":  true,
			"f_required": true,
			"f_repeated": false,
			"f_message":  true,
			"f_map":      false,
			"f_oneof":    true,
			"result":     true,
		}
		if diff := cmp.Diff(wantPresence, gotPresence); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff(int32(1), gotNumbers["f_int32"]); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff(int32(6), gotNumbers["f_repeated"]); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("proto3 presence oneof and message fields", func(t *testing.T) {
		got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "oneofs.proto"))
		if err != nil {
			t.Fatal(err)
		}
		msg := got.Message(".test.Fake")
		if msg == nil {
			t.Fatal("missing .test.Fake")
		}
		gotPresence := map[string]bool{}
		for _, f := range msg.Fields() {
			gotPresence[f.Name()] = f.HasPresence()
		}
		wantPresence := map[string]bool{
			"field_one":   true,  // oneof string
			"field_two":   true,  // oneof int64
			"field_three": true,  // proto3 optional string
			"field_four":  false, // plain proto3 int32
			"field_five":  true,  // oneof message
		}
		if diff := cmp.Diff(wantPresence, gotPresence); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if len(msg.OneOfs()) != 1 {
			t.Fatalf("len(msg.OneOfs()) = %d, want 1", len(msg.OneOfs()))
		}
		choice := msg.OneOfs()[0]
		if diff := cmp.Diff("oneofs.proto", choice.SourceFile()); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff(25, choice.SourceLine()); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("proto3 message and repeated and map presence", func(t *testing.T) {
		gotObj, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "object_fields.proto"))
		if err != nil {
			t.Fatal(err)
		}
		gotPresence := map[string]bool{}
		for _, f := range gotObj.Message(".test.Fake").Fields() {
			gotPresence[f.Name()] = f.HasPresence()
		}
		if diff := cmp.Diff(map[string]bool{"singular_object": true, "repeated_object": false}, gotPresence); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		gotMap, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "map_fields.proto"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range gotMap.Message(".test.Fake").Fields() {
			if f.HasPresence() {
				t.Errorf("map field %q HasPresence() = true, want false", f.Name())
			}
		}
	})

	t.Run("format UUID4 and configured auto_populated_fields", func(t *testing.T) {
		wantConfigured := []string{
			"request_id",
			"request_id_optional",
			"not_request_id_required",
		}
		sc := &serviceconfig.Service{
			Name:  "test.googleapis.com",
			Title: "Test API",
			Publishing: &annotations.Publishing{
				MethodSettings: []*annotations.MethodSettings{
					{
						Selector:            "test.TestService.CreateFoo",
						AutoPopulatedFields: wantConfigured,
					},
				},
			},
		}
		got, err := makeAPIForProtobuf(sc, newTestCodeGeneratorRequest(t, "auto_populated.proto"))
		if err != nil {
			t.Fatal(err)
		}

		method := got.Method(".test.TestService.CreateFoo")
		if method == nil {
			t.Fatal("missing .test.TestService.CreateFoo")
		}
		if diff := cmp.Diff(wantConfigured, method.ConfiguredAutoPopulatedFieldNames()); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		fields := map[string]*api.Field{}
		for _, f := range got.Message(".test.CreateFooRequest").Fields() {
			fields[f.Name()] = f
		}
		for _, test := range []struct {
			name        string
			wantUUID4   bool
			wantPresent bool
		}{
			{"request_id", true, false},
			{"request_id_optional", true, true},
			{"not_request_id_bad_type", true, false},
			{"not_request_id_required", true, false},
			{"not_request_id_missing_field_info", false, false},
			{"not_request_id_bad_field_info_format", false, false},
		} {
			t.Run(test.name, func(t *testing.T) {
				f := fields[test.name]
				if f == nil {
					t.Fatalf("missing field %q", test.name)
				}
				if f.FormatUUID4() != test.wantUUID4 {
					t.Errorf("field %q FormatUUID4() = %v, want %v", test.name, f.FormatUUID4(), test.wantUUID4)
				}
				if f.HasPresence() != test.wantPresent {
					t.Errorf("field %q HasPresence() = %v, want %v", test.name, f.HasPresence(), test.wantPresent)
				}
			})
		}
	})
}

func TestProtobuf_OperationServiceIdempotencyAndRawHTTP(t *testing.T) {
	// Construct a synthetic CodeGeneratorRequest so this test runs even on a
	// fresh clone without protoc installed.
	methodOpts := &descriptorpb.MethodOptions{
		IdempotencyLevel: descriptorpb.MethodOptions_IDEMPOTENT.Enum(),
	}
	proto.SetExtension(methodOpts, eOperationService, "ZoneOperations")
	proto.SetExtension(methodOpts, eHttp, &httpRule{
		Pattern: &httpRulePost{
			Post: "/compute/v1/projects/{project}/zones/{zone}/instances",
		},
		Body:         "*",
		ResponseBody: "operation",
		AdditionalBindings: []*httpRule{
			{
				Pattern: &annotations.HttpRule_Custom{
					Custom: &annotations.CustomHttpPattern{
						Kind: "CUSTOM",
						Path: "/v1/custom",
					},
				},
			},
		},
	})
	svcOpts := &descriptorpb.ServiceOptions{}
	proto.SetExtension(svcOpts, eDefaultHost, "compute.googleapis.com")
	proto.SetExtension(svcOpts, eOauthScopes, "https://www.googleapis.com/auth/compute, https://www.googleapis.com/auth/cloud-platform")
	proto.SetExtension(svcOpts, eApiVersion, "v1_20260101")

	fileDesc := &descriptorpb.FileDescriptorProto{
		Name:       new("compute/v1/instances.proto"),
		Package:    new("google.cloud.compute.v1"),
		Syntax:     new("proto3"),
		Dependency: []string{"google/api/http.proto"},
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: new("InsertInstanceRequest"),
				Field: []*descriptorpb.FieldDescriptorProto{
					{
						Name:     new("project"),
						Number:   new(int32(1)),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
						JsonName: new("project"),
					},
					{
						Name:     new("zone"),
						Number:   new(int32(2)),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
						JsonName: new("zone"),
					},
					{
						Name:     new("http_body"),
						Number:   new(int32(3)),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(),
						TypeName: new(".google.api.HttpBody"),
						JsonName: new("httpBody"),
					},
				},
			},
			{
				Name: new("Operation"),
				OneofDecl: []*descriptorpb.OneofDescriptorProto{
					{Name: new("outcome")},
				},
				Field: []*descriptorpb.FieldDescriptorProto{
					{
						Name:       new("detail"),
						Number:     new(int32(1)),
						Label:      descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:       descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
						JsonName:   new("detail"),
						OneofIndex: new(int32(0)),
					},
				},
			},
		},
		Extension: []*descriptorpb.FieldDescriptorProto{
			{
				Name:   new("custom_ext"),
				Number: new(int32(50000)),
				Label:  descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Type:   descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
			},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name:    new("Instances"),
				Options: svcOpts,
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       new("Insert"),
						InputType:  new(".google.cloud.compute.v1.InsertInstanceRequest"),
						OutputType: new(".google.cloud.compute.v1.Operation"),
						Options:    methodOpts,
					},
				},
			},
		},
		SourceCodeInfo: &descriptorpb.SourceCodeInfo{
			Location: []*descriptorpb.SourceCodeInfo_Location{
				{
					Path:            []int32{fileDescriptorService, 0},
					Span:            []int32{40, 0, 60, 1},
					LeadingComments: new(" Service comment.\n"),
				},
				{
					Path:            []int32{fileDescriptorService, 0, serviceDescriptorProtoMethod, 0},
					Span:            []int32{45, 2, 55, 3},
					LeadingComments: new(" Insert comment.\n"),
				},
				{
					Path:            []int32{fileDescriptorMessageType, 1, messageDescriptorOneOf, 0},
					Span:            []int32{25, 2, 28, 3},
					LeadingComments: new(" Outcome oneof comment.\n"),
				},
				{
					Path: []int32{fileDescriptorExtension, 0},
					Span: []int32{70, 0, 72, 1},
				},
			},
		},
	}
	httpBodyFile := &descriptorpb.FileDescriptorProto{
		Name:    new("google/api/httpbody.proto"),
		Package: new("google.api"),
		Syntax:  new("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: new("HttpBody")},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"compute/v1/instances.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{fileDesc},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{httpBodyFile, fileDesc},
	}
	got, err := makeAPIForProtobuf(nil, req)
	if err != nil {
		t.Fatal(err)
	}

	svc := got.Service(".google.cloud.compute.v1.Instances")
	if svc == nil {
		t.Fatal("missing Instances service")
	}
	wantScopes := []string{
		"https://www.googleapis.com/auth/compute",
		"https://www.googleapis.com/auth/cloud-platform",
	}
	if diff := cmp.Diff(wantScopes, svc.OAuthScopes()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(41, svc.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("v1_20260101", svc.APIVersion()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	m := got.Method(".google.cloud.compute.v1.Instances.Insert")
	if m == nil {
		t.Fatal("missing Insert method")
	}
	if diff := cmp.Diff("ZoneOperations", m.OperationService()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(int32(descriptorpb.MethodOptions_IDEMPOTENT), m.IdempotencyLevel()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(46, m.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" Insert comment.\n", m.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	// PathInfo rewrites body "*" to "http_body", while RawHTTP MUST preserve "*".
	if diff := cmp.Diff("http_body", m.PathInfo().BodyFieldPath()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	wantRawHTTP := &api.RawHTTPRule{
		Verb:         "POST",
		Path:         "/compute/v1/projects/{project}/zones/{zone}/instances",
		Body:         "*",
		ResponseBody: "operation",
		AdditionalBindings: []*api.RawHTTPRule{
			{
				Verb: "CUSTOM",
				Path: "/v1/custom",
			},
		},
	}
	if diff := cmp.Diff(wantRawHTTP, m.RawHTTP()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if file, line, ok := got.SourceLocation("google.cloud.compute.v1.custom_ext"); !ok || file != "compute/v1/instances.proto" || line != 71 {
		t.Errorf("SourceLocation(custom_ext) = (%q, %d, %v), want (%q, 71, true)", file, line, ok, "compute/v1/instances.proto")
	}

	opMsg := got.Message(".google.cloud.compute.v1.Operation")
	if opMsg == nil || len(opMsg.OneOfs()) != 1 {
		t.Fatalf("missing Operation.outcome oneof")
	}
	outcome := opMsg.OneOfs()[0]
	if diff := cmp.Diff("compute/v1/instances.proto", outcome.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(26, outcome.SourceLine()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(" Outcome oneof comment.\n", outcome.RawDocumentation()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
