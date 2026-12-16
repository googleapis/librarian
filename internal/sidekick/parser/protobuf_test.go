// Copyright 2024 Google LLC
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
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/tool/protoc"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestProtobuf_Info(t *testing.T) {
	requireProtoc(t)
	sc := sample.ServiceConfig()
	got, err := makeAPIForProtobuf(sc, newTestCodeGeneratorRequest(t, "scalar.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	if got.Name() != "secretmanager" {
		t.Errorf("want = %q; got = %q", "secretmanager", got.Name())
	}
	if got.Title() != sc.Title {
		t.Errorf("want = %q; got = %q", sc.Title, got.Title())
	}
	if diff := cmp.Diff(sc.Documentation.Summary, got.Description()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestProtobuf_PartialInfo(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "secretmanager.googleapis.com",
		Title: "Secret Manager API",
	}

	got, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "scalar.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	want := api.NewTestAPI(nil, nil, nil).
		WithName("secretmanager").
		WithPackageName("test").
		WithTitle("Secret Manager API").
		WithDescription("")
	if diff := cmp.Diff(want, got, apitest.AllowUnexported(), apitest.IgnoreAPIFields("services", "messages", "enums", "serviceByID", "methodByID", "messageByID", "enumByID", "resourceByType", "mapByID"), apitest.IgnoreSourceLocations()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func newTestProtobufFakeMessage(fields ...*api.Field) *api.Message {
	return api.NewTestMessage("Fake").
		WithPackage("test").
		WithID(".test.Fake").
		WithDocumentation("A test message.").
		WithFields(fields...)
}

func TestProtobuf_Scalar(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "scalar.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Fake")
	}
	apitest.CheckMessage(t, message, newTestProtobufFakeMessage(
		api.NewTestField("f_double").
			WithDocumentation("A singular field tag = 1").
			WithType(api.TypezDouble),
		api.NewTestField("f_float").
			WithDocumentation("A singular field tag = 2").
			WithType(api.TypezFloat),
		api.NewTestField("f_int64").
			WithDocumentation("A singular field tag = 3").
			WithType(api.TypezInt64),
		api.NewTestField("f_uint64").
			WithDocumentation("A singular field tag = 4").
			WithType(api.TypezUint64),
		api.NewTestField("f_int32").
			WithDocumentation("A singular field tag = 5").
			WithType(api.TypezInt32),
		api.NewTestField("f_fixed64").
			WithDocumentation("A singular field tag = 6").
			WithType(api.TypezFixed64),
		api.NewTestField("f_fixed32").
			WithDocumentation("A singular field tag = 7").
			WithType(api.TypezFixed32),
		api.NewTestField("f_bool").
			WithDocumentation("A singular field tag = 8").
			WithType(api.TypezBool),
		api.NewTestField("f_string").
			WithDocumentation("A singular field tag = 9").
			WithType(api.TypezString),
		api.NewTestField("f_bytes").
			WithDocumentation("A singular field tag = 12").
			WithType(api.TypezBytes),
		api.NewTestField("f_uint32").
			WithDocumentation("A singular field tag = 13").
			WithType(api.TypezUint32),
		api.NewTestField("f_sfixed32").
			WithDocumentation("A singular field tag = 15").
			WithType(api.TypezSfixed32),
		api.NewTestField("f_sfixed64").
			WithDocumentation("A singular field tag = 16").
			WithType(api.TypezSfixed64),
		api.NewTestField("f_sint32").
			WithDocumentation("A singular field tag = 17").
			WithType(api.TypezSint32),
		api.NewTestField("f_sint64").
			WithDocumentation("A singular field tag = 18").
			WithType(api.TypezSint64),
	))
}

func TestProtobuf_ScalarArray(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "scalar_array.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Fake")
	}
	apitest.CheckMessage(t, message, newTestProtobufFakeMessage(
		api.NewTestField("f_double").
			WithDocumentation("A repeated field tag = 1").
			WithType(api.TypezDouble).
			WithRepeated(),
		api.NewTestField("f_int64").
			WithDocumentation("A repeated field tag = 3").
			WithType(api.TypezInt64).
			WithRepeated(),
		api.NewTestField("f_string").
			WithDocumentation("A repeated field tag = 9").
			WithType(api.TypezString).
			WithRepeated(),
		api.NewTestField("f_bytes").
			WithDocumentation("A repeated field tag = 12").
			WithType(api.TypezBytes).
			WithRepeated(),
	))
}

func TestProtobuf_ScalarOptional(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "scalar_optional.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API", "Fake")
	}
	apitest.CheckMessage(t, message, newTestProtobufFakeMessage(
		api.NewTestField("f_double").
			WithDocumentation("An optional field tag = 1").
			WithType(api.TypezDouble).
			WithOptional(),
		api.NewTestField("f_int64").
			WithDocumentation("An optional field tag = 3").
			WithType(api.TypezInt64).
			WithOptional(),
		api.NewTestField("f_string").
			WithDocumentation("An optional field tag = 9").
			WithType(api.TypezString).
			WithOptional(),
		api.NewTestField("f_bytes").
			WithDocumentation("An optional field tag = 12").
			WithType(api.TypezBytes).
			WithOptional(),
	))
}

func TestProtobuf_Proto2Optional(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "proto2.proto"))
	if err != nil {
		t.Fatal(err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API", ".test.Fake")
	}
	choice := api.NewTestOneOf("choice").
		WithFields(
			api.NewTestField("f_oneof").
				WithDocumentation("A oneof field.").
				WithType(api.TypezString),
		)
	apitest.CheckMessage(t, message, newTestProtobufFakeMessage(
		api.NewTestField("f_int32").
			WithDocumentation("An optional scalar field.").
			WithType(api.TypezInt32).
			WithProto2Optional(),
		api.NewTestField("f_string").
			WithDocumentation("An optional string field.").
			WithType(api.TypezString).
			WithProto2Optional(),
		api.NewTestField("f_enum").
			WithDocumentation("An optional enum field.").
			WithType(api.TypezEnum).
			WithTypezID(".test.Fake.Kind").
			WithProto2Optional(),
		api.NewTestField("f_default").
			WithDocumentation("An optional field with a non-zero default.").
			WithType(api.TypezBool).
			WithProto2Optional(),
		api.NewTestField("f_required").
			WithDocumentation("A required field.").
			WithType(api.TypezString),
		api.NewTestField("f_repeated").
			WithDocumentation("A repeated field.").
			WithType(api.TypezString).
			WithRepeated(),
		api.NewTestField("f_message").
			WithDocumentation("An optional message field.").
			WithType(api.TypezMessage).
			WithTypezID(".test.Fake.Inner").
			WithOptional(),
		api.NewTestField("f_map").
			WithDocumentation("A map field.").
			WithMap().
			WithTypezID(".test.Fake.FMapEntry"),
		api.NewTestField("result").
			WithType(api.TypezGroup).
			WithTypezID(".test.Fake.Result"),
	).WithOneOfs(choice))

	message = test.Message(".test.Fake.Inner")
	if message == nil {
		t.Fatalf("Cannot find message %s in API", ".test.Fake.Inner")
	}
	apitest.CheckMessage(t, message, api.NewTestMessage("Inner").
		WithPackage("test").
		WithID(".test.Fake.Inner").
		WithDocumentation("A nested message.").
		WithFields(
			api.NewTestField("f_inner").
				WithDocumentation("An optional field in a nested message.").
				WithType(api.TypezInt32).
				WithProto2Optional(),
		))

	mapEntry := test.Map(".test.Fake.FMapEntry")
	if mapEntry == nil {
		t.Fatalf("Cannot find map %s in API", ".test.Fake.FMapEntry")
	}
	apitest.CheckMap(t, mapEntry, api.NewTestMapWithFields(
		".test.Fake.FMapEntry",
		api.NewTestField("key").
			WithType(api.TypezString).
			WithJSONName("key"),
		api.NewTestField("value").
			WithType(api.TypezInt32).
			WithJSONName("value"),
	))
}

func TestProtobuf_SkipExternalMessages(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "with_import.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	// Both `ImportedMessage` and `LocalMessage` should be in the index:
	if test.Message(".away.ImportedMessage") == nil {
		t.Fatalf("Cannot find message %s in API State", ".away.ImportedMessage")
	}
	message := test.Message(".test.LocalMessage")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.LocalMessage")
	}
	want := api.NewTestMessage("LocalMessage").
		WithPackage("test").
		WithDocumentation("This is a local message, it should be generated.").
		WithFields(
			api.NewTestField("payload").
				WithDocumentation("This field uses an imported message.").
				WithType(api.TypezMessage).
				WithTypezID(".away.ImportedMessage").
				WithOptional(),
			api.NewTestField("value").
				WithDocumentation("This field uses an imported enum.").
				WithType(api.TypezEnum).
				WithTypezID(".away.ImportedEnum"),
		)
	apitest.CheckMessage(t, message, want)
	// Only `LocalMessage` should be found in the messages list:
	for _, msg := range test.Messages() {
		if msg.ID() == ".test.ImportedMessage" {
			t.Errorf("imported messages should not be in message list %v", msg)
		}
	}
}

func TestProtobuf_SkipExternaEnums(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "with_import.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	// Both `ImportedEnum` and `LocalEnum` should be in the index:
	if test.Enum(".away.ImportedEnum") == nil {
		t.Fatalf("Cannot find enum %s in API State", ".away.ImportedEnum")
	}
	enum := test.Enum(".test.LocalEnum")
	if enum == nil {
		t.Fatalf("Cannot find enum %s in API State", ".test.LocalEnum")
	}
	wantEnum := api.NewTestEnum("LocalEnum").
		WithPackage("test").
		WithDocumentation("This is a local enum, it should be generated.").
		WithValues(
			api.NewTestEnumValue("RED", 0),
			api.NewTestEnumValue("WHITE", 1),
			api.NewTestEnumValue("BLUE", 2),
		)
	for _, v := range wantEnum.Values() {
		v.WithID("")
	}
	apitest.CheckEnum(t, *enum, *wantEnum)
	// Only `LocalMessage` should be found in the messages list:
	for _, msg := range test.Messages() {
		if msg.ID() == ".test.ImportedMessage" {
			t.Errorf("imported messages should not be in message list %v", msg)
		}
	}
}

func TestProtobuf_Comments(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "comments.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Request")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Request")
	}
	wantRequest := api.NewTestMessage("Request").
		WithPackage("test").
		WithDocumentation("A test message.\n\nWith even more of a description.\nMaybe in more than one line.\nAnd some markdown:\n- An item\n  - A nested item\n- Another item").
		WithFields(
			api.NewTestField("parent").
				WithDocumentation("A field.\n\nWith a longer description.").
				WithType(api.TypezString),
		)
	apitest.CheckMessage(t, message, wantRequest)

	message = test.Message(".test.Response.Nested")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Response.nested")
	}
	wantNested := api.NewTestMessage("Nested").
		WithPackage("test").
		WithID(".test.Response.Nested").
		WithDocumentation("A nested message.\n\n- Item 1\n  Item 1 continued").
		WithFields(
			api.NewTestField("path").
				WithDocumentation("Field in a nested message.\n\n* Bullet 1\n  Bullet 1 continued\n* Bullet 2\n  Bullet 2 continued").
				WithType(api.TypezString),
		)
	apitest.CheckMessage(t, message, wantNested)

	e := test.Enum(".test.Response.Status")
	if e == nil {
		t.Fatalf("Cannot find enum %s in API State", ".test.Response.Status")
	}
	wantStatus := api.NewTestEnum("Status").
		WithPackage("test").
		WithID(".test.Response.Status").
		WithDocumentation("Some enum.\n\nLine 1.\nLine 2.").
		WithValues(
			api.NewTestEnumValue("NOT_READY", 0).
				WithDocumentation("The first enum value description.\n\nValue Line 1.\nValue Line 2."),
			api.NewTestEnumValue("READY", 1).
				WithDocumentation("The second enum value description."),
		)
	for _, v := range wantStatus.Values() {
		v.WithID("")
	}
	apitest.CheckEnum(t, *e, *wantStatus)

	service := test.Service(".test.Service")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.Service")
	}
	createMethod := api.NewTestMethod("Create").
		WithID(".test.Service.Create").
		WithDocumentation("Some RPC.\n\nIt does not do much.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("*").
		WithSourceServiceID(".test.Service").
		WithInputTypeID(".test.Request").
		WithOutputTypeID(".test.Response")

	wantService := api.NewTestService("Service").
		WithPackage("test").
		WithDocumentation("A service.\n\nWith a longer service description.").
		WithDefaultHost("test.googleapis.com").
		WithMethods(createMethod)
	apitest.CheckService(t, service, wantService)
}

func TestProtobuf_UniqueEnumValues(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "enum_values.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	withAlias := test.Enum(".test.WithAlias")
	if withAlias == nil {
		t.Fatalf("Cannot find enum %s in API State", ".test.WithAlias")
	}
	fullList := []*api.EnumValue{
		api.NewTestEnumValue("X_UNSPECIFIED", 0).WithID(""),
		api.NewTestEnumValue("LONG_NAME_VALUE", 2).WithID(""),
		api.NewTestEnumValue("V2", 2).WithID(""),
		api.NewTestEnumValue("bad_style", 3).WithID(""),
		api.NewTestEnumValue("FOLLOWS_STYLE", 3).WithID(""),
	}

	uniqueList := []*api.EnumValue{
		api.NewTestEnumValue("X_UNSPECIFIED", 0).WithID(""),
		api.NewTestEnumValue("V2", 2).WithID(""),
		api.NewTestEnumValue("FOLLOWS_STYLE", 3).WithID(""),
	}

	less := func(a, b *api.EnumValue) bool { return a.Name() < b.Name() }
	ignoreParent := cmp.FilterPath(func(p cmp.Path) bool { return p.Last().String() == ".parent" }, cmp.Ignore())
	if diff := cmp.Diff(fullList, withAlias.Values(), apitest.AllowUnexported(), apitest.IgnoreModels(), cmpopts.SortSlices(less), ignoreParent); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(uniqueList, withAlias.UniqueNumberValues(), apitest.AllowUnexported(), apitest.IgnoreModels(), cmpopts.SortSlices(less), ignoreParent); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestProtobuf_OneOfs(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "oneofs.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Request")
	}
	choice := api.NewTestOneOf("choice").
		WithFields(
			api.NewTestField("field_one").
				WithDocumentation("A string choice").
				WithType(api.TypezString),
			api.NewTestField("field_two").
				WithDocumentation("An int choice").
				WithType(api.TypezInt64),
			api.NewTestField("field_five").
				WithDocumentation("A message choice").
				WithType(api.TypezMessage).
				WithTypezID(".test.Inner"),
		)
	wantFake := api.NewTestMessage("Fake").
		WithPackage("test").
		WithDocumentation("A test message.").
		WithOneOfs(choice).
		WithFields(
			api.NewTestField("field_three").
				WithDocumentation("Optional is oneof in proto").
				WithType(api.TypezString).
				WithOptional(),
			api.NewTestField("field_four").
				WithDocumentation("A normal field").
				WithType(api.TypezInt32),
		)
	apitest.CheckMessage(t, message, wantFake)
}

func TestProtobuf_ObjectFields(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "object_fields.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Fake")
	}
	wantObjectMessage := api.NewTestMessage("Fake").
		WithPackage("test").
		WithFields(
			api.NewTestField("singular_object").
				WithType(api.TypezMessage).
				WithTypezID(".test.Other").
				WithOptional(),
			api.NewTestField("repeated_object").
				WithType(api.TypezMessage).
				WithTypezID(".test.Other").
				WithRepeated(),
		)
	apitest.CheckMessage(t, message, wantObjectMessage)
}

func TestProtobuf_WellKnownTypeFields(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "wkt_fields.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Fake")
	}
	want := api.NewTestMessage("Fake").
		WithPackage("test").
		WithFields(
			api.NewTestField("field_mask").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.FieldMask").
				WithOptional(),
			api.NewTestField("timestamp").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.Timestamp").
				WithOptional(),
			api.NewTestField("any").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.Any").
				WithOptional(),
			api.NewTestField("repeated_field_mask").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.FieldMask").
				WithRepeated(),
			api.NewTestField("repeated_timestamp").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.Timestamp").
				WithRepeated(),
			api.NewTestField("repeated_any").
				WithType(api.TypezMessage).
				WithTypezID(".google.protobuf.Any").
				WithRepeated(),
		)
	apitest.CheckMessage(t, message, want)
}

func TestProtobuf_JsonName(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "json_name.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Request")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Request")
	}
	wantRequest := api.NewTestMessage("Request").
		WithPackage("test").
		WithDocumentation("A test message.").
		WithFields(
			api.NewTestField("parent").
				WithType(api.TypezString),
			api.NewTestField("public_key").
				WithJSONName("public_key").
				WithType(api.TypezString),
			api.NewTestField("read_time").
				WithType(api.TypezInt32),
		)
	apitest.CheckMessage(t, message, wantRequest)
}

func TestProtobuf_MapFields(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "map_fields.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	message := test.Message(".test.Fake")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.Fake")
	}
	apitest.CheckMessage(t, message, api.NewTestMessage("Fake").
		WithPackage("test").
		WithFields(
			api.NewTestField("singular_map").
				WithType(api.TypezMap).
				WithTypezID(".test.Fake.SingularMapEntry").
				WithJSONName("singularMap").
				WithMap(),
			api.NewTestField("enum_value").
				WithType(api.TypezMap).
				WithTypezID(".test.Fake.EnumValueEntry").
				WithJSONName("enumValue").
				WithMap(),
		))

	if diff := cmp.Diff([]*api.Message(nil), message.Messages()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	singularMap := test.Map(".test.Fake.SingularMapEntry")
	if singularMap == nil {
		t.Fatalf("Cannot find map %s in API State", ".test.Fake.SingularMapEntry")
	}
	apitest.CheckMap(t, singularMap, api.NewTestMapWithFields(
		".test.Fake.SingularMapEntry",
		api.NewTestField("key").
			WithType(api.TypezString).
			WithJSONName("key"),
		api.NewTestField("value").
			WithType(api.TypezInt32).
			WithJSONName("value"),
	))

	enumValueMap := test.Map(".test.Fake.EnumValueEntry")
	if enumValueMap == nil {
		t.Fatalf("Cannot find map %s in API State", ".test.Fake.EnumValueEntry")
	}
	apitest.CheckMap(t, enumValueMap, api.NewTestMapWithFields(
		".test.Fake.EnumValueEntry",
		api.NewTestField("key").
			WithType(api.TypezString).
			WithJSONName("key"),
		api.NewTestField("value").
			WithType(api.TypezEnum).
			WithTypezID(".test.TestEnum").
			WithJSONName("value"),
	))
}

func TestProtobuf_Service(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "test_service.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	getFoo := api.NewTestMethod("GetFoo").
		WithID(".test.TestService.GetFoo").
		WithDocumentation("Gets a Foo resource.").
		WithVerb("GET").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("name").
					WithLiteral("projects").
					WithMatch().
					WithLiteral("foos").
					WithMatch().
					Build()).
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("").
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.GetFooRequest").
		WithOutputTypeID(".test.Foo").
		WithRawSignatures(api.NewTestMethodSignature("name"))

	createFoo := api.NewTestMethod("CreateFoo").
		WithID(".test.TestService.CreateFoo").
		WithDocumentation("Creates a new Foo resource.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters("foo_id").
		WithBodyFieldPath("foo").
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.CreateFooRequest").
		WithOutputTypeID(".test.Foo").
		WithRawSignatures(api.NewTestMethodSignature("parent", "foo_id", "foo"))

	deleteFoo := api.NewTestMethod("DeleteFoo").
		WithID(".test.TestService.DeleteFoo").
		WithDocumentation("Deletes a Foo resource.").
		WithVerb("DELETE").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("name").
					WithLiteral("projects").
					WithMatch().
					WithLiteral("foos").
					WithMatch().
					Build()).
				Build(),
		).
		WithQueryParameters().
		ReturnEmpty().
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.DeleteFooRequest").
		WithOutputTypeID(".google.protobuf.Empty")

	uploadFoos := api.NewTestMethod("UploadFoos").
		WithID(".test.TestService.UploadFoos").
		WithDocumentation("A client-side streaming RPC.").
		WithClientSideStreaming().
		WithPathInfo(api.NewPathInfoBuilder().Build()).
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.CreateFooRequest").
		WithOutputTypeID(".test.Foo")

	downloadFoos := api.NewTestMethod("DownloadFoos").
		WithID(".test.TestService.DownloadFoos").
		WithDocumentation("A server-side streaming RPC.").
		WithVerb("GET").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("name").
					WithLiteral("projects").
					WithMatch().
					WithLiteral("foos").
					WithMatch().
					Build()).
				WithVerb("Download").
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("").
		WithServerSideStreaming().
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.GetFooRequest").
		WithOutputTypeID(".test.Foo")

	chatLike := api.NewTestMethod("ChatLike").
		WithID(".test.TestService.ChatLike").
		WithDocumentation("A bidi streaming RPC.").
		WithBidiStreaming().
		WithPathInfo(api.NewPathInfoBuilder().Build()).
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.Foo").
		WithOutputTypeID(".test.Foo")

	wantService := api.NewTestService("TestService").
		WithPackage("test").
		WithDocumentation("A service to unit test the protobuf translator.").
		WithDefaultHost("test.googleapis.com").
		WithMethods(getFoo, createFoo, deleteFoo, uploadFoos, downloadFoos, chatLike)
	apitest.CheckService(t, service, wantService)
}

func TestProtobuf_QueryParameters(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "query_parameters.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	createFoo := api.NewTestMethod("CreateFoo").
		WithID(".test.TestService.CreateFoo").
		WithDocumentation("Creates a new `Foo` resource. `Foo`s are containers for `Bar`s.\n\nShows how a `body: \"${field}\"` option works.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters("foo_id").
		WithBodyFieldPath("bar").
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.CreateFooRequest").
		WithOutputTypeID(".test.Foo").
		WithRawSignatures(api.NewTestMethodSignature("parent", "foo_id", "bar"))

	addBar := api.NewTestMethod("AddBar").
		WithID(".test.TestService.AddBar").
		WithDocumentation("Add a Bar resource.\n\nShows how a `body: \"*\"` option works.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					WithLiteral("foos").
					WithMatch().
					Build()).
				WithVerb("addFoo").
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("*").
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test.AddBarRequest").
		WithOutputTypeID(".test.Bar").
		WithRawSignatures(api.NewTestMethodSignature("parent", "payload"))

	wantService := api.NewTestService("TestService").
		WithPackage("test").
		WithDocumentation("A service to unit test the protobuf translator.").
		WithDefaultHost("test.googleapis.com").
		WithMethods(createFoo, addBar)
	apitest.CheckService(t, service, wantService)
}

func TestProtobuf_Enum(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "enum.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	e := test.Enum(".test.Code")
	if e == nil {
		t.Fatalf("Cannot find enum %s in API State", ".test.Code")
	}
	wantEnum := api.NewTestEnum("Code").
		WithPackage("test").
		WithDocumentation("An enum.").
		WithValues(
			api.NewTestEnumValue("OK", 0).
				WithDocumentation("Not an error; returned on success."),
			api.NewTestEnumValue("UNKNOWN", 1).
				WithDocumentation("Unknown error."),
		)
	for _, v := range wantEnum.Values() {
		v.WithID("")
	}
	apitest.CheckEnum(t, *e, *wantEnum)
}

func TestProtobuf_TrimLeadingSpacesInDocumentation(t *testing.T) {
	input := ` In this example, in proto field could take one of the following values:

 * full_name for a violation in the full_name value
 * email_addresses[1].email for a violation in the email field of the
   first email_addresses message
 * email_addresses[3].type[2] for a violation in the second type
   value in the third email_addresses message.)`

	want := `In this example, in proto field could take one of the following values:

* full_name for a violation in the full_name value
* email_addresses[1].email for a violation in the email field of the
  first email_addresses message
* email_addresses[3].type[2] for a violation in the second type
  value in the third email_addresses message.)`

	got := trimLeadingSpacesInDocumentation(input)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func newTestPaginationMethod(name, inputType, pageTokenReq string, queryParams ...string) *api.Method {
	m := api.NewTestMethod(name).
		WithID(".test.TestService." + name).
		WithVerb("GET").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters(queryParams...).
		WithSourceServiceID(".test.TestService").
		WithInputTypeID(".test." + inputType).
		WithOutputTypeID(".test.ListFooResponse").
		WithRawSignatures(api.NewTestMethodSignature("parent"))
	if pageTokenReq != "" {
		m.WithPagination(
			api.NewTestField("page_token").
				WithID(fmt.Sprintf(".test.%s.page_token", pageTokenReq)).
				WithJSONName("pageToken").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorOptional),
		).WithIsList(false)
	}
	return m
}

func TestProtobuf_Pagination(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "pagination.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	api.UpdateMethodPagination(nil, test)
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	missingNextPageToken := newTestPaginationMethod("ListFooMissingNextPageToken", "ListFooRequest", "", "page_size", "page_token").
		WithOutputTypeID(".test.ListFooMissingNextPageTokenResponse")

	missingRepeatedItem := newTestPaginationMethod("ListFooMissingRepeatedItemToken", "ListFooRequest", "", "page_size", "page_token").
		WithOutputTypeID(".test.ListFooMissingRepeatedItemResponse")

	wantService := api.NewTestService("TestService").
		WithPackage("test").
		WithDefaultHost("test.googleapis.com").
		WithMethods(
			newTestPaginationMethod("ListFoo", "ListFooRequest", "ListFooRequest", "page_size", "page_token"),
			newTestPaginationMethod("ListFooWithMaxResultsInt32", "ListFooMaxResultsInt32Request", "ListFooMaxResultsInt32Request", "max_results", "page_token"),
			newTestPaginationMethod("ListFooWithMaxResultsUInt32", "ListFooMaxResultsUInt32Request", "ListFooMaxResultsUInt32Request", "max_results", "page_token"),
			newTestPaginationMethod("ListFooWithMaxResultsUInt32Value", "ListFooMaxResultsUInt32ValueRequest", "ListFooMaxResultsUInt32ValueRequest", "max_results", "page_token"),
			newTestPaginationMethod("ListFooWithMaxResultsInt32Value", "ListFooMaxResultsInt32ValueRequest", "ListFooMaxResultsInt32ValueRequest", "max_results", "page_token"),
			newTestPaginationMethod("ListFooWithMaxResultsIncorrectMessageType", "ListFooMaxResultIncorrectMessageTypeRequest", "", "max_results", "page_token"),
			missingNextPageToken,
			newTestPaginationMethod("ListFooMissingPageSize", "ListFooMissingPageSizeRequest", "", "page_token"),
			newTestPaginationMethod("ListFooMissingPageToken", "ListFooMissingPageTokenRequest", "", "page_size"),
			missingRepeatedItem,
		)
	apitest.CheckService(t, service, wantService)

	resp := test.Message(".test.ListFooResponse")
	if resp == nil {
		t.Errorf("missing message (ListFooResponse) in MessageByID index")
		return
	}
	nextPageToken := api.NewTestField("next_page_token").
		WithType(api.TypezString)
	foos := api.NewTestField("foos").
		WithType(api.TypezMessage).
		WithTypezID(".test.Foo").
		WithRepeated()
	wantResp := api.NewTestMessage("ListFooResponse").
		WithPackage("test").
		WithFields(
			api.NewTestField("total_size").
				WithType(api.TypezInt32),
		).
		WithPagination(nextPageToken, foos)
	apitest.CheckMessage(t, resp, wantResp)
}

func TestProtobuf_OperationInfo(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
			Rules: []*serviceconfig.DocumentationRule{
				{
					Selector:    "google.longrunning.Operations.GetOperation",
					Description: "Custom docs.",
				},
			},
		},
		Apis: []*apipb.Api{
			{
				Name: "google.longrunning.Operations",
			},
			{
				Name: "test.googleapis.com.TestService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.longrunning.Operations.GetOperation",
					Pattern: &httpRuleGet{
						Get: "/v2/{name=operations/*}",
					},
					Body: "*",
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_operation_info.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	service := test.Service(".test.LroService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.LroService")
	}
	createFoo := api.NewTestMethod("CreateFoo").
		WithID(".test.LroService.CreateFoo").
		WithDocumentation("Creates a new Foo resource.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("foo").
		WithOperationInfo(api.NewOperationInfoBuilder().
			WithMetadataTypeID(".google.protobuf.Empty").
			WithResponseTypeID(".test.Foo").
			Build()).
		WithSourceServiceID(".test.LroService").
		WithInputTypeID(".test.CreateFooRequest").
		WithOutputTypeID(".google.longrunning.Operation").
		WithIsLRO(false)

	createFooWithProgress := api.NewTestMethod("CreateFooWithProgress").
		WithID(".test.LroService.CreateFooWithProgress").
		WithDocumentation("Creates a new Foo resource.").
		WithVerb("POST").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					Build()).
				WithLiteral("foos").
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("foo").
		WithOperationInfo(api.NewOperationInfoBuilder().
			WithMetadataTypeID(".test.CreateMetadata").
			WithResponseTypeID(".test.Foo").
			Build()).
		WithSourceServiceID(".test.LroService").
		WithInputTypeID(".test.CreateFooRequest").
		WithOutputTypeID(".google.longrunning.Operation").
		WithIsLRO(false)

	getOperation := api.NewTestMethod("GetOperation").
		WithID(".test.LroService.GetOperation").
		WithDocumentation("Custom docs.").
		WithVerb("GET").
		WithPathTemplate(
			api.NewPathTemplateBuilder().
				WithLiteral("v2").
				WithVariable(api.NewPathVariableBuilder("name").
					WithLiteral("operations").
					WithMatch().
					Build()).
				Build(),
		).
		WithQueryParameters().
		WithBodyFieldPath("*").
		WithSourceServiceID(".google.longrunning.Operations").
		WithInputTypeID(".google.longrunning.GetOperationRequest").
		WithOutputTypeID(".google.longrunning.Operation").
		WithRawSignatures(api.NewTestMethodSignature("name"))

	wantService := api.NewTestService("LroService").
		WithPackage("test").
		WithDocumentation("A service to unit test the protobuf translator.").
		WithDefaultHost("test.googleapis.com").
		WithMethods(createFoo, createFooWithProgress, getOperation)
	apitest.CheckService(t, service, wantService)
}

func TestProtobuf_AutoPopulated(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
		},
		Apis: []*apipb.Api{
			{
				Name: "test.TestService",
			},
		},
		Publishing: &annotations.Publishing{
			MethodSettings: []*annotations.MethodSettings{
				{
					Selector: "test.TestService.CreateFoo",
					AutoPopulatedFields: []string{
						"request_id",
						"request_id_optional",
						"request_id_with_field_behavior",
						// Intentionally add some fields that are not
						// auto-populated to test the other conditions.
						"not_request_id_bad_type",
						"not_request_id_required",
						"not_request_id_required_with_other_field_behavior",
						"not_request_id_missing_field_info",
						"not_request_id_missing_field_info_format",
						"not_request_id_bad_field_info_format",
					},
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "auto_populated.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	test, err = api.NewAPIBuilderFrom(test).
		WithAutoPopulatedFields(autoPopulatedFields(serviceConfig)).
		Build()
	if err != nil {
		t.Fatalf("Build() failed: %v", err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.longrunning.Operations" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}
	message := test.Message(".test.CreateFooRequest")
	if message == nil {
		t.Fatalf("Cannot find message %s in API State", ".test.CreateFooRequest")
	}
	requestID := api.NewTestField("request_id").
		WithDocumentation("This is an auto-populated field. The remaining fields almost meet the\n" +
			"requirements to be auto-populated, but fail for the reasons implied by\n" +
			"their name.").
		WithType(api.TypezString).
		WithAutoPopulated()
	requestIDOptional := api.NewTestField("request_id_optional").
		WithType(api.TypezString).
		WithOptional().
		WithAutoPopulated()
	requestIDWithFieldBehavior := api.NewTestField("request_id_with_field_behavior").
		WithType(api.TypezString).
		WithAutoPopulated().
		WithBehavior(api.FieldBehaviorOptional, api.FieldBehaviorInputOnly)

	wantMessage := api.NewTestMessage("CreateFooRequest").
		WithPackage("test").
		WithDocumentation("A request to create a `Foo` resource.").
		WithFields(
			api.NewTestField("parent").
				WithDocumentation("Required. The resource name of the project.").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorRequired).
				WithResourceReference("cloudresourcemanager.googleapis.com/Project"),
			api.NewTestField("foo_id").
				WithDocumentation("Required. This must be unique within the project.").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorRequired),
			api.NewTestField("foo").
				WithDocumentation("Required. A [Foo][test.Foo] with initial field values.").
				WithType(api.TypezMessage).
				WithTypezID(".test.Foo").
				WithMessageType(test.Message(".test.Foo")).
				WithOptional().
				WithBehavior(api.FieldBehaviorRequired),
			requestID,
			requestIDOptional,
			requestIDWithFieldBehavior,
			api.NewTestField("not_request_id_bad_type").
				WithType(api.TypezBytes),
			api.NewTestField("not_request_id_required").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorRequired),
			api.NewTestField("not_request_id_required_with_other_field_behavior").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorInputOnly, api.FieldBehaviorRequired),
			api.NewTestField("not_request_id_missing_field_info").
				WithType(api.TypezString),
			api.NewTestField("not_request_id_missing_field_info_format").
				WithType(api.TypezString),
			api.NewTestField("not_request_id_bad_field_info_format").
				WithType(api.TypezString),
			api.NewTestField("not_request_id_missing_service_config").
				WithType(api.TypezString).
				WithAutoPopulated(),
		)
	apitest.CheckMessage(t, message, wantMessage)

	method := test.Method(".test.TestService.CreateFoo")
	if method == nil {
		t.Fatalf("Cannot find method %s in API State", ".test.TestService.CreateFoo")
	}
	want := []*api.Field{requestID, requestIDOptional, requestIDWithFieldBehavior}
	if diff := cmp.Diff(want, method.AutoPopulated(), apitest.AllowUnexported(), apitest.IgnoreModels(), apitest.IgnoreFieldNames("parent")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestProtobuf_Deprecated(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "deprecated.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	s := test.Service(".test.ServiceA")
	if s == nil {
		t.Fatalf("Cannot find %s in API State", ".test.ServiceA")
	}
	apitest.CheckService(t, s, api.NewTestService("ServiceA").
		WithPackage("test").
		WithDeprecated(true),
	)

	s = test.Service(".test.ServiceB")
	if s == nil {
		t.Fatalf("Cannot find %s in API State", ".test.ServiceB")
	}
	rpcA := api.NewTestMethod("RpcA").
		WithID(".test.ServiceB.RpcA").
		WithDeprecated(true).
		WithPathInfo(api.NewPathInfoBuilder().Build()).
		WithInputTypeID(".test.Request").
		WithOutputTypeID(".test.Response").
		WithSourceServiceID(".test.ServiceB")

	wantServiceB := api.NewTestService("ServiceB").
		WithPackage("test").
		WithMethods(rpcA)
	apitest.CheckService(t, s, wantServiceB)

	m := test.Message(".test.Request")
	if m == nil {
		t.Fatalf("Cannot find %s in API State", ".test.Request")
	}
	wantRequest := api.NewTestMessage("Request").
		WithPackage("test").
		WithFields(
			api.NewTestField("name").
				WithType(api.TypezString),
			api.NewTestField("other").
				WithType(api.TypezString).
				WithDeprecated(true),
		)
	apitest.CheckMessage(t, m, wantRequest)

	m = test.Message(".test.Response")
	if m == nil {
		t.Fatalf("Cannot find %s in API State", ".test.Response")
	}
	apitest.CheckMessage(t, m, api.NewTestMessage("Response").
		WithPackage("test").
		WithDeprecated(true),
	)

	e := test.Enum(".test.EnumA")
	if e == nil {
		t.Fatalf("Cannot find %s in API State", ".test.EnumA")
	}
	wantEnumA := api.NewTestEnum("EnumA").
		WithPackage("test").
		WithDeprecated(true).
		WithValues(
			api.NewTestEnumValue("ENUM_A_UNSPECIFIED", 0),
		)
	for _, v := range wantEnumA.Values() {
		v.WithID("")
	}
	apitest.CheckEnum(t, *e, *wantEnumA)

	e = test.Enum(".test.EnumB")
	if e == nil {
		t.Fatalf("Cannot find %s in API State", ".test.EnumB")
	}
	wantEnumB := api.NewTestEnum("EnumB").
		WithPackage("test").
		WithValues(
			api.NewTestEnumValue("ENUM_B_UNSPECIFIED", 0),
			api.NewTestEnumValue("RED", 1).WithDeprecated(true),
			api.NewTestEnumValue("GREEN", 2),
			api.NewTestEnumValue("BLUE", 3),
		)
	for _, v := range wantEnumB.Values() {
		v.WithID("")
	}
	apitest.CheckEnum(t, *e, *wantEnumB)
}

func TestProtobuf_ResourceAnnotations(t *testing.T) {
	requireProtoc(t)
	test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "resource_annotations.proto"))
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}

	t.Run("API.ResourceDefinitions", func(t *testing.T) {
		// We expect 2 ResourceDefinitions: Shelf (file-level) and Book (message-level).
		if len(test.ResourceDefinitions()) != 2 {
			t.Fatalf("Expected 2 ResourceDefinitions, got %d", len(test.ResourceDefinitions()))
		}

		// Verify Shelf
		shelfResourceDef := api.NewTestResource("library.googleapis.com/Shelf").
			WithPatterns(
				api.ResourcePattern{
					*api.NewPathSegmentBuilder().WithLiteral("publishers").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("publisher").WithMatch().Build()).Build(),
					*api.NewPathSegmentBuilder().WithLiteral("shelves").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("shelf").WithMatch().Build()).Build(),
				},
			)
		// Find Shelf in the slice
		var foundShelf *api.Resource
		for _, r := range test.ResourceDefinitions() {
			if r.Type() == "library.googleapis.com/Shelf" {
				foundShelf = r
				break
			}
		}
		if foundShelf == nil {
			t.Fatalf("Expected ResourceDefinition for 'library.googleapis.com/Shelf' not found")
		}
		ignoreResourceFields := func(fields ...string) cmp.Option {
			return cmp.FilterPath(func(p cmp.Path) bool {
				return slices.Contains(fields, p.Last().String())
			}, cmp.Ignore())
		}
		if diff := cmp.Diff(shelfResourceDef, foundShelf, apitest.AllowUnexported(), ignoreResourceFields(".self", ".codec", ".plural", ".singular")); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		// Verify Book
		bookResourceDef := api.NewTestResource("library.googleapis.com/Book").
			WithPatterns(
				api.ResourcePattern{
					*api.NewPathSegmentBuilder().WithLiteral("publishers").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("publisher").WithMatch().Build()).Build(),
					*api.NewPathSegmentBuilder().WithLiteral("shelves").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("shelf").WithMatch().Build()).Build(),
					*api.NewPathSegmentBuilder().WithLiteral("books").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("book").WithMatch().Build()).Build(),
				},
			).
			WithPlural("books").
			WithSingular("book")
		// Find Book in the slice
		var foundBook *api.Resource
		for _, r := range test.ResourceDefinitions() {
			if r.Type() == "library.googleapis.com/Book" {
				foundBook = r
				break
			}
		}
		if foundBook == nil {
			t.Fatalf("Expected ResourceDefinition for 'library.googleapis.com/Book' not found")
		}
		// Note: Book resource has 'Self' populated because it's a message resource.
		// Ignoring Self/Codec for comparison.
		if diff := cmp.Diff(bookResourceDef, foundBook, apitest.AllowUnexported(), ignoreResourceFields(".self", ".codec")); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("API.State.ResourceByType", func(t *testing.T) {
		if test.Resource("library.googleapis.com/Shelf") != nil {
			t.Errorf("Resource 'library.googleapis.com/Shelf' should not be in ResourceByType map")
		}

		bookResource := test.Resource("library.googleapis.com/Book")
		if bookResource == nil {
			t.Fatalf("Expected resource 'library.googleapis.com/Book' not found in ResourceByType map")
		}
		if bookResource.Type() != "library.googleapis.com/Book" {
			t.Errorf("bookResource.Type() = %q; want %q", bookResource.Type(), "library.googleapis.com/Book")
		}
		if bookResource.Self().Name() != "Book" {
			t.Errorf("bookResource.Self().Name() = %q; want %q", bookResource.Self().Name(), "Book")
		}
	})

	t.Run("Message.Resource", func(t *testing.T) {
		bookMessage := test.Message(".test.Book")
		if bookMessage == nil {
			t.Fatalf("Cannot find message %s in API State", ".test.Book")
		}

		// Check Resource separately to handle 'Self' cycle and ignore Codec
		wantBookResource := api.NewTestResource("library.googleapis.com/Book").
			WithPatterns(
				api.ResourcePattern{
					*api.NewPathSegmentBuilder().WithLiteral("publishers").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("publisher").WithMatch().Build()).Build(),
					*api.NewPathSegmentBuilder().WithLiteral("shelves").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("shelf").WithMatch().Build()).Build(),
					*api.NewPathSegmentBuilder().WithLiteral("books").Build(),
					*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("book").WithMatch().Build()).Build(),
				},
			).
			WithPlural("books").
			WithSingular("book")

		ignoreSelfCodec := cmp.FilterPath(func(p cmp.Path) bool {
			s := p.Last().String()
			return s == ".self" || s == ".codec"
		}, cmp.Ignore())
		if diff := cmp.Diff(wantBookResource, bookMessage.Resource(), apitest.AllowUnexported(), ignoreSelfCodec); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		wantBook := api.NewTestMessage("Book").
			WithPackage("test").
			WithFields(
				api.NewTestField("name").
					WithType(api.TypezString),
			)
		apitest.CheckMessage(t, bookMessage, wantBook)
	})

	t.Run("CreateBookRequest", func(t *testing.T) {
		createBookRequest := test.Message(".test.CreateBookRequest")
		if createBookRequest == nil {
			t.Fatalf("Cannot find message %s in API State", ".test.CreateBookRequest")
		}

		wantCreate := api.NewTestMessage("CreateBookRequest").
			WithPackage("test").
			WithFields(
				api.NewTestField("parent").
					WithType(api.TypezString).
					WithResourceReference("library.googleapis.com/Shelf"),
				api.NewTestField("book_id").
					WithType(api.TypezString),
				api.NewTestField("book").
					WithType(api.TypezMessage).
					WithTypezID(".test.Book").
					WithOptional(),
			)
		apitest.CheckMessage(t, createBookRequest, wantCreate)
	})

	t.Run("ListBooksRequest", func(t *testing.T) {
		listBooksRequest := test.Message(".test.ListBooksRequest")
		if listBooksRequest == nil {
			t.Fatalf("Cannot find message %s in API State", ".test.ListBooksRequest")
		}

		wantList := api.NewTestMessage("ListBooksRequest").
			WithPackage("test").
			WithFields(
				api.NewTestField("parent").
					WithType(api.TypezString).
					WithChildTypeReference("library.googleapis.com/Book"),
				api.NewTestField("page_size").
					WithType(api.TypezInt32),
				api.NewTestField("page_token").
					WithType(api.TypezString),
			)
		apitest.CheckMessage(t, listBooksRequest, wantList)
	})

	t.Run("NoResourceMessage", func(t *testing.T) {
		msg := test.Message(".test.NoResourceMessage")
		if msg == nil {
			t.Fatalf("Cannot find message %s in API State", ".test.NoResourceMessage")
		}
		if msg.Resource() != nil {
			t.Errorf("Expected NoResourceMessage to have nil Resource, got %v", msg.Resource())
		}
	})

	t.Run("NoReferenceMessage", func(t *testing.T) {
		msg := test.Message(".test.NoReferenceMessage")

		if msg == nil {
			t.Fatalf("Cannot find message %s in API State", ".test.NoReferenceMessage")
		}

		field := msg.Fields()[0] // simple_field
		if field.IsResourceReference() {
			t.Errorf("Expected simple_field not to be ResourceReference, got %v", field.ResourceReference())
		}
	})
}

func TestProtobuf_ResourceCoverage(t *testing.T) {
	requireProtoc(t)

	t.Run("Deduplication", func(t *testing.T) {
		test, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "resource_coverage.proto"))
		if err != nil {
			t.Fatalf("Failed to make API for Protobuf %v", err)
		}

		// Verify only 1 resource exists and it is the message-level one ("book_message").
		// This confirms that message-level resources overwrite file-level resources with the same type.
		if len(test.ResourceDefinitions()) != 1 {
			t.Fatalf("Expected 1 ResourceDefinition, got %d", len(test.ResourceDefinitions()))
		}
		got := test.ResourceDefinitions()[0]
		if got.Singular() != "book_message" {
			t.Errorf("Expected singular 'book_message', got %q", got.Singular())
		}
		// Verify Self is set (only message resources have Self populated by processResourceAnnotation)
		if got.Self() == nil {
			t.Errorf("Expected Resource.Self() to be populated for message-level resource")
		}
	})

	t.Run("InvalidPattern", func(t *testing.T) {
		_, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "resource_invalid.proto"))
		if err == nil {
			t.Errorf("Expected error for invalid resource pattern, got nil")
		}
	})
}

func TestProtobuf_ParseBadFiles(t *testing.T) {
	requireProtoc(t)
	for _, cfg := range []*ModelConfig{
		{SpecificationSource: "-invalid-file-name-", ServiceConfig: secretManagerYamlFullPath},
		{SpecificationSource: protobufFile, ServiceConfig: "-invalid-file-name-"},
		{SpecificationSource: secretManagerYamlFullPath, ServiceConfig: secretManagerYamlFullPath},
		{DescriptorFiles: "dummy.desc", DescriptorFilesToGenerate: ""},
	} {
		if got, err := ParseProtobuf(cfg); err == nil {
			t.Fatalf("expected error with missing source file, got=%v", got)
		}
	}
}

func newTestCodeGeneratorRequest(t *testing.T, filename ...string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	src := &sources.SourceConfig{
		Sources: &sources.Sources{
			Googleapis:  "../../testdata/googleapis",
			ProtobufSrc: "testdata",
		},
		ActiveRoots: []string{"googleapis", "protobuf-src"},
		IncludeList: append([]string{}, filename...),
	}
	request, err := codeGeneratorRequestFromSource("testdata", src, nil)
	if err != nil {
		t.Fatalf("Failed to make API for Protobuf %v", err)
	}
	return request
}

func TestParseResourcePatterns(t *testing.T) {
	t.Run("valid patterns", func(t *testing.T) {
		patterns := []string{
			"publishers/{publisher}/shelves/{shelf}",
			"projects/{project}",
		}
		want := []api.ResourcePattern{
			{
				*api.NewPathSegmentBuilder().WithLiteral("publishers").Build(),
				*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("publisher").WithMatch().Build()).Build(),
				*api.NewPathSegmentBuilder().WithLiteral("shelves").Build(),
				*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("shelf").WithMatch().Build()).Build(),
			},
			{
				*api.NewPathSegmentBuilder().WithLiteral("projects").Build(),
				*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder("project").WithMatch().Build()).Build(),
			},
		}
		got, err := parseResourcePatterns(patterns)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, got, apitest.AllowUnexported()); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("invalid pattern", func(t *testing.T) {
		patterns := []string{"projects/{project=*}/**"}
		_, err := parseResourcePatterns(patterns)
		if err == nil {
			t.Fatal("parseResourcePatterns() expected an error, but got nil")
		}
		want := `failed to parse resource pattern "projects/{project=*}/**"`
		if !strings.Contains(err.Error(), want) {
			t.Errorf("parseResourcePatterns() returned error %q, want %q", err.Error(), want)
		}
	})
}

func TestParseProtobuf_Descriptors(t *testing.T) {
	requireProtoc(t)
	descFile := newTestDescriptorFile(t, "scalar.proto")
	defer os.Remove(descFile)

	cfg := &ModelConfig{
		DescriptorFiles:           descFile,
		DescriptorFilesToGenerate: "scalar.proto",
		ServiceConfig:             secretManagerYamlFullPath,
	}
	got, err := ParseProtobuf(cfg)
	if err != nil {
		t.Fatalf("ParseProtobuf failed: %v", err)
	}
	if got == nil {
		t.Fatalf("ParseProtobuf returned nil model")
	}
}

func TestParseProtobuf_ProtocConfig(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationSource: "testdata",
		ServiceConfig:       secretManagerYamlFullPath,
		Protoc:              &config.Protoc{Version: "0.0.0-nonexistent"},
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis:  "../../testdata/googleapis",
				ProtobufSrc: "testdata",
			},
			ActiveRoots: []string{"googleapis", "protobuf-src"},
			IncludeList: []string{"scalar.proto"},
		},
	}
	if _, err := ParseProtobuf(cfg); err == nil {
		t.Fatal("ParseProtobuf with nonexistent protoc binary expected error, got nil")
	}
}

func newTestDescriptorFile(t *testing.T, filename string) string {
	t.Helper()

	tmpDir := t.TempDir()
	descFile := filepath.Join(tmpDir, "test.desc")

	cmd := exec.CommandContext(t.Context(), "protoc", "-o", descFile, "--include_imports",
		"-I", "testdata",
		"-I", "../../testdata/googleapis",
		filepath.Join("testdata", filename))

	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to generate .desc file: %v", err)
	}

	return descFile
}

func requireProtoc(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err != nil {
		t.Skip("skipping test because protoc is not installed")
	}
}

func TestParseProtobufDescriptors(t *testing.T) {
	requireProtoc(t)
	files, protoPaths := writeDescriptorFixture(t)
	// Include an empty proto path entry to verify it is ignored cleanly.
	got, err := ParseProtobufDescriptors(files, append(protoPaths, ""), nil)
	if err != nil {
		t.Fatalf("ParseProtobufDescriptors() failed: %v", err)
	}
	verifyDescriptorFixture(t, got)
}

func TestParseProtobufDescriptors_ProtocConfig(t *testing.T) {
	pc := &config.Protoc{Version: "33.2"}
	binPath, err := protoc.BinaryPath(pc.Version)
	if err != nil {
		t.Fatalf("protoc.BinaryPath(%q) failed: %v", pc.Version, err)
	}
	if _, err := os.Stat(binPath); err != nil {
		t.Skipf("skipping test because cached protoc %s is not installed: %v", pc.Version, err)
	}
	files, protoPaths := writeDescriptorFixture(t)
	got, err := ParseProtobufDescriptors(files, protoPaths, pc)
	if err != nil {
		t.Fatalf("ParseProtobufDescriptors() with explicit config failed: %v", err)
	}
	verifyDescriptorFixture(t, got)
}

func TestParseProtobufDescriptors_Error(t *testing.T) {
	t.Run("empty files", func(t *testing.T) {
		if _, err := ParseProtobufDescriptors(nil, nil, nil); err == nil {
			t.Fatal("ParseProtobufDescriptors(nil, nil, nil) expected error, got nil")
		}
	})

	t.Run("nonexistent protoc version", func(t *testing.T) {
		files, protoPaths := writeDescriptorFixture(t)
		pc := &config.Protoc{Version: "0.0.0-nonexistent"}
		if _, err := ParseProtobufDescriptors(files, protoPaths, pc); err == nil {
			t.Fatal("ParseProtobufDescriptors() with nonexistent protoc expected error, got nil")
		}
	})

	t.Run("missing proto file", func(t *testing.T) {
		pc := availableTestProtocConfig(t)
		tmpDir := t.TempDir()
		missing := filepath.Join(tmpDir, "does_not_exist.proto")
		if _, err := ParseProtobufDescriptors([]string{missing}, []string{tmpDir}, pc); err == nil {
			t.Fatal("ParseProtobufDescriptors() with missing file expected error, got nil")
		}
	})

	t.Run("corrupted proto syntax", func(t *testing.T) {
		pc := availableTestProtocConfig(t)
		tmpDir := t.TempDir()
		broken := filepath.Join(tmpDir, "broken.proto")
		if err := os.WriteFile(broken, []byte("syntax = \"proto3\";\nmessage Broken { invalid syntax\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := ParseProtobufDescriptors([]string{broken}, []string{tmpDir}, pc); err == nil {
			t.Fatal("ParseProtobufDescriptors() with corrupted proto expected error, got nil")
		}
	})
}

func availableTestProtocConfig(t *testing.T) *config.Protoc {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err == nil {
		return nil
	}
	pc := &config.Protoc{Version: "33.2"}
	if binPath, err := protoc.BinaryPath(pc.Version); err == nil {
		if _, err := os.Stat(binPath); err == nil {
			return pc
		}
	}
	t.Skip("skipping test because protoc is not installed")
	return nil
}

func writeDescriptorFixture(t *testing.T) (files, protoPaths []string) {
	t.Helper()
	rootA := t.TempDir()
	rootB := t.TempDir()

	depPath := filepath.Join(rootB, "dep", "common.proto")
	if err := os.MkdirAll(filepath.Dir(depPath), 0o755); err != nil {
		t.Fatal(err)
	}
	depProto := `syntax = "proto3";

package test.dep;

message Shared {
  optional string id = 1;
}
`
	if err := os.WriteFile(depPath, []byte(depProto), 0o644); err != nil {
		t.Fatal(err)
	}

	svcPath := filepath.Join(rootA, "sample", "service.proto")
	if err := os.MkdirAll(filepath.Dir(svcPath), 0o755); err != nil {
		t.Fatal(err)
	}
	svcProto := `syntax = "proto3";

package test.sample;

import "dep/common.proto";
import "google/protobuf/any.proto";

message Outer {
  reserved 2, 4, 10 to 12;

  message Inner {
    reserved 3;
    optional int32 code = 1;
    string tag = 2;
  }

  optional string name = 1;
  test.dep.Shared shared = 3;
  google.protobuf.Any payload = 5;
  map<string, string> labels = 6;
  optional Inner inner = 7;
}
`
	if err := os.WriteFile(svcPath, []byte(svcProto), 0o644); err != nil {
		t.Fatal(err)
	}
	return []string{svcPath}, []string{rootA, rootB}
}

func verifyDescriptorFixture(t *testing.T, fds *descriptorpb.FileDescriptorSet) {
	t.Helper()
	filesByName := make(map[string]*descriptorpb.FileDescriptorProto, len(fds.GetFile()))
	for _, f := range fds.GetFile() {
		filesByName[f.GetName()] = f
	}
	for _, wantFile := range []string{"sample/service.proto", "dep/common.proto", "google/protobuf/any.proto"} {
		if filesByName[wantFile] == nil {
			t.Fatalf("missing expected file descriptor %q in set", wantFile)
		}
	}

	svcFile := filesByName["sample/service.proto"]
	if got, want := svcFile.GetPackage(), "test.sample"; got != want {
		t.Fatalf("package = %q, want %q", got, want)
	}
	if len(svcFile.GetMessageType()) != 1 {
		t.Fatalf("len(MessageType) = %d, want 1", len(svcFile.GetMessageType()))
	}

	outer := svcFile.GetMessageType()[0]
	if outer.GetName() != "Outer" {
		t.Fatalf("message name = %q, want %q", outer.GetName(), "Outer")
	}

	type reservedSpan struct {
		start int32
		end   int32
	}
	var gotReserved []reservedSpan
	for _, r := range outer.GetReservedRange() {
		gotReserved = append(gotReserved, reservedSpan{start: r.GetStart(), end: r.GetEnd()})
	}
	wantReserved := []reservedSpan{
		{start: 2, end: 3},
		{start: 4, end: 5},
		{start: 10, end: 13},
	}
	if diff := cmp.Diff(wantReserved, gotReserved, cmp.AllowUnexported(reservedSpan{})); diff != "" {
		t.Errorf("Outer reserved ranges mismatch (-want +got):\n%s", diff)
	}

	outerFields := make(map[string]*descriptorpb.FieldDescriptorProto, len(outer.GetField()))
	for _, f := range outer.GetField() {
		outerFields[f.GetName()] = f
	}
	if f := outerFields["name"]; f == nil || f.GetNumber() != 1 || !f.GetProto3Optional() {
		t.Errorf("unexpected Outer.name field descriptor: %v", f)
	}
	if f := outerFields["shared"]; f == nil || f.GetNumber() != 3 || f.GetTypeName() != ".test.dep.Shared" {
		t.Errorf("unexpected Outer.shared field descriptor: %v", f)
	}
	if f := outerFields["payload"]; f == nil || f.GetNumber() != 5 || f.GetTypeName() != ".google.protobuf.Any" {
		t.Errorf("unexpected Outer.payload field descriptor: %v", f)
	}
	if f := outerFields["labels"]; f == nil || f.GetNumber() != 6 || f.GetLabel() != descriptorpb.FieldDescriptorProto_LABEL_REPEATED || f.GetTypeName() != ".test.sample.Outer.LabelsEntry" {
		t.Errorf("unexpected Outer.labels field descriptor: %v", f)
	}
	if f := outerFields["inner"]; f == nil || f.GetNumber() != 7 || !f.GetProto3Optional() || f.GetTypeName() != ".test.sample.Outer.Inner" {
		t.Errorf("unexpected Outer.inner field descriptor: %v", f)
	}

	nested := make(map[string]*descriptorpb.DescriptorProto, len(outer.GetNestedType()))
	for _, nm := range outer.GetNestedType() {
		nested[nm.GetName()] = nm
	}
	inner := nested["Inner"]
	if inner == nil {
		t.Fatal("missing nested message Outer.Inner")
	}
	var gotInnerReserved []reservedSpan
	for _, r := range inner.GetReservedRange() {
		gotInnerReserved = append(gotInnerReserved, reservedSpan{start: r.GetStart(), end: r.GetEnd()})
	}
	if diff := cmp.Diff([]reservedSpan{{start: 3, end: 4}}, gotInnerReserved, cmp.AllowUnexported(reservedSpan{})); diff != "" {
		t.Errorf("Outer.Inner reserved ranges mismatch (-want +got):\n%s", diff)
	}
	innerFields := make(map[string]*descriptorpb.FieldDescriptorProto, len(inner.GetField()))
	for _, f := range inner.GetField() {
		innerFields[f.GetName()] = f
	}
	if f := innerFields["code"]; f == nil || f.GetNumber() != 1 || !f.GetProto3Optional() {
		t.Errorf("unexpected Outer.Inner.code field descriptor: %v", f)
	}
	if f := innerFields["tag"]; f == nil || f.GetNumber() != 2 || f.GetProto3Optional() {
		t.Errorf("unexpected Outer.Inner.tag field descriptor: %v", f)
	}

	labelsEntry := nested["LabelsEntry"]
	if labelsEntry == nil || !labelsEntry.GetOptions().GetMapEntry() {
		t.Errorf("expected synthetic map entry Outer.LabelsEntry with map_entry=true, got %v", labelsEntry)
	}
}
