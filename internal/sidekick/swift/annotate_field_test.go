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
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
)

func TestAnnotateField(t *testing.T) {
	for _, test := range []struct {
		name     string
		optional bool
		repeated bool
		want     *fieldAnnotations
	}{
		{
			name:     "regular",
			optional: false,
			repeated: false,
			want: &fieldAnnotations{
				FieldType:            "Swift.String",
				BaseFieldType:        "Swift.String",
				ProtoFieldName:       "secretPayload",
				ProtoFieldNamePascal: "SecretPayload",
				PrimitiveFieldType:   "Swift.String",
			},
		},
		{
			name:     "optional",
			optional: true,
			repeated: false,
			want: &fieldAnnotations{
				FieldType:            "Swift.String?",
				BaseFieldType:        "Swift.String",
				Decoding:             DecodingOptional,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "secretPayload",
				ProtoFieldNamePascal: "SecretPayload",
				PrimitiveFieldType:   "Swift.String",
			},
		},
		{
			name:     "repeated",
			optional: false,
			repeated: true,
			want: &fieldAnnotations{
				FieldType:            "[Swift.String]",
				BaseFieldType:        "Swift.String",
				ProtoFieldName:       "secretPayload",
				ProtoFieldNamePascal: "SecretPayload",
				PrimitiveFieldType:   "Swift.String",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			field := api.NewTestField("secret_payload").
				WithType(api.TypezString).
				WithDocumentation("The secret version payload.")
			if test.optional {
				field.WithOptional()
			}
			if test.repeated {
				field.WithRepeated()
			}
			msg := api.NewTestMessage("Secret").
				WithID(".test.SecretVersion").
				WithFields(field)
			model := api.NewTestAPI([]*api.Message{msg}, nil, nil)
			codec := newTestCodec(t, model, nil)
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(test.want, field.Codec(), cmpopts.IgnoreFields(fieldAnnotations{}, "Name", "DocLines", "Model")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_Discovery(t *testing.T) {
	mapType := api.NewTestMap("map<string, bytes>", api.TypezString, api.TypezBytes).
		WithID("$map<string, bytes>")

	for _, test := range []struct {
		name  string
		input *api.Field
		want  *fieldAnnotations
	}{
		{
			name:  "regular",
			input: api.NewTestField("name").WithType(api.TypezBytes),
			want: &fieldAnnotations{
				FieldType:            "Foundation.Data",
				BaseFieldType:        "Foundation.Data",
				UrlSafeValue:         true,
				ProtoFieldName:       "name",
				ProtoFieldNamePascal: "Name",
				PrimitiveFieldType:   "Foundation.Data",
			},
		},
		{
			name:  "regular string",
			input: api.NewTestField("name").WithType(api.TypezString),
			want: &fieldAnnotations{
				FieldType:            "Swift.String",
				BaseFieldType:        "Swift.String",
				ProtoFieldName:       "name",
				ProtoFieldNamePascal: "Name",
				PrimitiveFieldType:   "Swift.String",
			},
		},
		{
			name:  "optional",
			input: api.NewTestField("name").WithType(api.TypezBytes).WithOptional(),
			want: &fieldAnnotations{
				FieldType:            "Foundation.Data?",
				BaseFieldType:        "Foundation.Data",
				UrlSafeValue:         true,
				Decoding:             DecodingOptional,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "name",
				ProtoFieldNamePascal: "Name",
				PrimitiveFieldType:   "Foundation.Data",
			},
		},
		{
			name:  "repeated",
			input: api.NewTestField("name").WithType(api.TypezBytes).WithRepeated(),
			want: &fieldAnnotations{
				FieldType:            "[Foundation.Data]",
				BaseFieldType:        "Foundation.Data",
				UrlSafeValue:         true,
				ProtoFieldName:       "name",
				ProtoFieldNamePascal: "Name",
				PrimitiveFieldType:   "Foundation.Data",
			},
		},
		{
			name:  "map",
			input: api.NewTestField("name").WithMapType(mapType),
			want: &fieldAnnotations{
				FieldType:            "[Swift.String: Foundation.Data]",
				BaseFieldType:        "[Swift.String: Foundation.Data]",
				KeyType:              "Swift.String",
				ValueType:            "Foundation.Data",
				UrlSafeValue:         true,
				ProtoFieldName:       "name",
				ProtoFieldNamePascal: "Name",
				ValueField:           mapType.Value(),
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msg := api.NewTestMessage("Message").WithFields(test.input)
			model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithMaps(mapType)
			codec := newTestCodec(t, model, nil)
			codec.UrlSafeForBytes = true
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(test.want, test.input.Codec(), apitest.AllowUnexported(), apitest.IgnoreFieldNames("parent", "codec"), cmpopts.IgnoreFields(fieldAnnotations{}, "Name", "DocLines", "Model")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_TypeNames(t *testing.T) {
	for _, test := range []struct {
		name     string
		typez    api.Typez
		wantType string
	}{
		{"string", api.TypezString, "Swift.String"},
		{"int32", api.TypezInt32, "Swift.Int32"},
		{"bytes", api.TypezBytes, "Foundation.Data"},
	} {
		t.Run(test.name, func(t *testing.T) {
			field := api.NewTestField("test_field").
				WithType(test.typez).
				WithDocumentation("Test documentation.")
			msg := api.NewTestMessage("TestMessage").
				WithFields(field)
			model := api.NewTestAPI([]*api.Message{msg}, nil, nil)
			codec := newTestCodec(t, model, nil)
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}
			want := &fieldAnnotations{
				Name:                 "testField",
				FieldType:            test.wantType,
				BaseFieldType:        test.wantType,
				DocLines:             []string{"Test documentation."},
				Model:                model.Codec().(*modelAnnotations),
				ProtoFieldName:       "testField",
				ProtoFieldNamePascal: "TestField",
				PrimitiveFieldType:   test.wantType,
			}
			if diff := cmp.Diff(want, field.Codec()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_PackageName(t *testing.T) {
	referencedMsg := api.NewTestMessage("SomeMessage").
		WithPackage("google.cloud.external.v1")
	field := api.NewTestField("external_message").
		WithMessageType(referencedMsg).
		WithDocumentation("The external message.")
	msg := api.NewTestMessage("Secret").
		WithID(".test.SecretVersion").
		WithFields(field)
	model := api.NewTestAPI([]*api.Message{msg, referencedMsg}, nil, nil).
		WithPackageName("test")
	codec := newTestCodec(t, model, nil)
	codec.withExtraDependencies(t, []config.SwiftDependency{
		{
			ApiPackage: "google.cloud.external.v1",
			Name:       "GoogleCloudExternalV1",
		},
	})
	if err := codec.annotateModel(); err != nil {
		t.Fatal(err)
	}
	got := field.Codec().(*fieldAnnotations)
	want := &fieldAnnotations{
		Name:                 "externalMessage",
		FieldType:            "GoogleCloudExternalV1.SomeMessage",
		BaseFieldType:        "GoogleCloudExternalV1.SomeMessage",
		PackageName:          "google.cloud.external.v1",
		DocLines:             []string{"The external message."},
		Model:                model.Codec().(*modelAnnotations),
		ProtoFieldName:       "externalMessage",
		ProtoFieldNamePascal: "ExternalMessage",
		PrimitiveFieldType:   "GoogleCloudExternalV1.SomeMessage",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateField_Recursive(t *testing.T) {
	for _, test := range []struct {
		name          string
		optional      bool
		repeated      bool
		isOneOf       bool
		oneofProperty string
		want          *fieldAnnotations
	}{
		{
			name:     "singular optional recursive",
			optional: true,
			repeated: false,
			isOneOf:  false,
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTRecursive<Node>?",
				BaseFieldType:        "GoogleWKT.WKTRecursive<Node>",
				Recursive:            true,
				Decoding:             DecodingOptional,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "childNode",
				ProtoFieldNamePascal: "ChildNode",
				PrimitiveFieldType:   "Node",
			},
		},
		{
			name:     "singular non-optional recursive",
			optional: false,
			repeated: false,
			isOneOf:  false,
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTRecursive<Node>?",
				BaseFieldType:        "GoogleWKT.WKTRecursive<Node>",
				Recursive:            true,
				Decoding:             DecodingOptional,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "childNode",
				ProtoFieldNamePascal: "ChildNode",
				PrimitiveFieldType:   "Node",
			},
		},
		{
			name:     "repeated recursive",
			optional: false,
			repeated: true,
			isOneOf:  false,
			want: &fieldAnnotations{
				FieldType:            "[Node]",
				BaseFieldType:        "Node",
				Recursive:            false,
				ProtoFieldName:       "childNode",
				ProtoFieldNamePascal: "ChildNode",
				PrimitiveFieldType:   "Node",
			},
		},
		{
			name:          "oneof recursive",
			optional:      false,
			repeated:      false,
			isOneOf:       true,
			oneofProperty: "alternatives",
			want: &fieldAnnotations{
				FieldType:            "Node",
				BaseFieldType:        "Node",
				Recursive:            false,
				OneOfChecker:         "alternativesCheckAndSet",
				ProtoFieldName:       "childNode",
				ProtoFieldNamePascal: "ChildNode",
				PrimitiveFieldType:   "Node",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msg := api.NewTestMessage("Node")
			field := api.NewTestField("child_node").
				WithMessageType(msg).
				WithDocumentation("Recursive link.").
				WithRecursive()
			if test.optional {
				field.WithOptional()
			}
			if test.repeated {
				field.WithRepeated()
			}

			if test.isOneOf {
				oneof := api.NewTestOneOf(test.oneofProperty).WithFields(field)
				msg.WithOneOfs(oneof)
			} else {
				msg.WithFields(field)
			}

			model := api.NewTestAPI([]*api.Message{msg}, nil, nil)
			codec := newTestCodec(t, model, nil)
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(test.want, field.Codec(), cmpopts.IgnoreFields(fieldAnnotations{}, "Name", "DocLines", "PackageName", "Model")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_ExplicitNull(t *testing.T) {
	for _, test := range []struct {
		name      string
		makeField func() (*api.Field, *api.Map)
		isOneOf   bool
		want      *fieldAnnotations
	}{
		{
			name: "singular Value",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("value_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktValueID), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTValue",
				BaseFieldType:        "GoogleWKT.WKTValue",
				Decoding:             DecodingExplicitNull,
				ProtoFieldName:       "valueField",
				ProtoFieldNamePascal: "ValueField",
				PrimitiveFieldType:   "GoogleWKT.WKTValue",
			},
		},
		{
			name: "optional Value",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("value_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktValueID).
					WithOptional(), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTValue?",
				BaseFieldType:        "GoogleWKT.WKTValue",
				Decoding:             DecodingExplicitNull,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "valueField",
				ProtoFieldNamePascal: "ValueField",
				PrimitiveFieldType:   "GoogleWKT.WKTValue",
			},
		},
		{
			name: "oneof Value",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("value_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktValueID), nil
			},
			isOneOf: true,
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTValue",
				BaseFieldType:        "GoogleWKT.WKTValue",
				OneOfChecker:         "choiceCheckAndSet",
				Decoding:             DecodingExplicitNull,
				ProtoFieldName:       "valueField",
				ProtoFieldNamePascal: "ValueField",
				PrimitiveFieldType:   "GoogleWKT.WKTValue",
			},
		},
		{
			name: "repeated Value",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("value_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktValueID).
					WithRepeated(), nil
			},
			want: &fieldAnnotations{
				FieldType:            "[GoogleWKT.WKTValue]",
				BaseFieldType:        "GoogleWKT.WKTValue",
				Decoding:             DecodingSimple,
				ProtoFieldName:       "valueField",
				ProtoFieldNamePascal: "ValueField",
				PrimitiveFieldType:   "GoogleWKT.WKTValue",
			},
		},
		{
			name: "map Value",
			makeField: func() (*api.Field, *api.Map) {
				mapType := api.NewTestMapWithFields(
					"$map<string, .google.protobuf.Value>",
					api.NewTestField("key").WithType(api.TypezString),
					api.NewTestField("value").WithType(api.TypezMessage).WithTypezID(api.WktValueID),
				)
				return api.NewTestField("value_field").WithMapType(mapType), mapType
			},
			want: &fieldAnnotations{
				FieldType:            "[Swift.String: GoogleWKT.WKTValue]",
				BaseFieldType:        "[Swift.String: GoogleWKT.WKTValue]",
				KeyType:              "Swift.String",
				ValueType:            "GoogleWKT.WKTValue",
				Decoding:             DecodingSimple,
				ProtoFieldName:       "valueField",
				ProtoFieldNamePascal: "ValueField",
			},
		},
		{
			name: "singular NullValue",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("null_field").
					WithType(api.TypezEnum).
					WithTypezID(api.WktNullValueID), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTNullValue",
				BaseFieldType:        "GoogleWKT.WKTNullValue",
				Decoding:             DecodingExplicitNull,
				Encoding:             EncodingSingularEnum,
				ProtoFieldName:       "nullField",
				ProtoFieldNamePascal: "NullField",
				PrimitiveFieldType:   "GoogleWKT.WKTNullValue",
			},
		},
		{
			name: "optional NullValue",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("null_field").
					WithType(api.TypezEnum).
					WithTypezID(api.WktNullValueID).
					WithOptional(), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTNullValue?",
				BaseFieldType:        "GoogleWKT.WKTNullValue",
				Decoding:             DecodingExplicitNull,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "nullField",
				ProtoFieldNamePascal: "NullField",
				PrimitiveFieldType:   "GoogleWKT.WKTNullValue",
			},
		},
		{
			name: "oneof NullValue",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("null_field").
					WithType(api.TypezEnum).
					WithTypezID(api.WktNullValueID), nil
			},
			isOneOf: true,
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTNullValue",
				BaseFieldType:        "GoogleWKT.WKTNullValue",
				OneOfChecker:         "choiceCheckAndSet",
				Decoding:             DecodingExplicitNull,
				ProtoFieldName:       "nullField",
				ProtoFieldNamePascal: "NullField",
				PrimitiveFieldType:   "GoogleWKT.WKTNullValue",
			},
		},
		{
			name: "repeated NullValue",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("null_field").
					WithType(api.TypezEnum).
					WithTypezID(api.WktNullValueID).
					WithRepeated(), nil
			},
			want: &fieldAnnotations{
				FieldType:            "[GoogleWKT.WKTNullValue]",
				BaseFieldType:        "GoogleWKT.WKTNullValue",
				Decoding:             DecodingSimple,
				ProtoFieldName:       "nullField",
				ProtoFieldNamePascal: "NullField",
				PrimitiveFieldType:   "GoogleWKT.WKTNullValue",
			},
		},
		{
			name: "map NullValue",
			makeField: func() (*api.Field, *api.Map) {
				mapType := api.NewTestMapWithFields(
					"$map<string, .google.protobuf.NullValue>",
					api.NewTestField("key").WithType(api.TypezString),
					api.NewTestField("value").WithType(api.TypezEnum).WithTypezID(api.WktNullValueID),
				)
				return api.NewTestField("null_field").WithMapType(mapType), mapType
			},
			want: &fieldAnnotations{
				FieldType:            "[Swift.String: GoogleWKT.WKTNullValue]",
				BaseFieldType:        "[Swift.String: GoogleWKT.WKTNullValue]",
				KeyType:              "Swift.String",
				ValueType:            "GoogleWKT.WKTNullValue",
				Decoding:             DecodingSimple,
				ProtoFieldName:       "nullField",
				ProtoFieldNamePascal: "NullField",
			},
		},
		{
			name: "optional Struct control",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("struct_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktStructID).
					WithOptional(), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTStruct?",
				BaseFieldType:        "GoogleWKT.WKTStruct",
				Decoding:             DecodingOptional,
				Encoding:             EncodingOptional,
				ProtoFieldName:       "structField",
				ProtoFieldNamePascal: "StructField",
				PrimitiveFieldType:   "GoogleWKT.WKTStruct",
			},
		},
		{
			name: "singular ListValue control",
			makeField: func() (*api.Field, *api.Map) {
				return api.NewTestField("list_field").
					WithType(api.TypezMessage).
					WithTypezID(api.WktListValueID), nil
			},
			want: &fieldAnnotations{
				FieldType:            "GoogleWKT.WKTListValue",
				BaseFieldType:        "GoogleWKT.WKTListValue",
				Decoding:             DecodingSimple,
				ProtoFieldName:       "listField",
				ProtoFieldNamePascal: "ListField",
				PrimitiveFieldType:   "GoogleWKT.WKTListValue",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			field, mapType := test.makeField()
			msg := api.NewTestMessage("Message")
			if test.isOneOf {
				oneof := api.NewTestOneOf("choice").WithFields(field)
				msg.WithOneOfs(oneof)
			} else {
				msg.WithFields(field)
			}
			model := api.NewTestAPI([]*api.Message{msg}, nil, nil)
			if mapType != nil {
				model.WithMaps(mapType)
			}
			codec := newTestCodec(t, model, nil)
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(test.want, field.Codec(), cmpopts.IgnoreFields(fieldAnnotations{}, "Name", "DocLines", "PackageName", "Model", "ValueField")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_Encoding(t *testing.T) {
	for _, test := range []struct {
		name      string
		makeField func(statusEnum *api.Enum, intMap *api.Map) *api.Field
		isOneOf   bool
		want      EncodingStyle
	}{
		{
			name: "singular scalar",
			makeField: func(_ *api.Enum, _ *api.Map) *api.Field {
				return api.NewTestField("name").WithType(api.TypezString)
			},
			want: EncodingSimple,
		},
		{
			name: "singular enum",
			makeField: func(statusEnum *api.Enum, _ *api.Map) *api.Field {
				return api.NewTestField("status").WithEnumType(statusEnum)
			},
			want: EncodingSingularEnum,
		},
		{
			name: "optional enum",
			makeField: func(statusEnum *api.Enum, _ *api.Map) *api.Field {
				return api.NewTestField("status").WithEnumType(statusEnum).WithOptional()
			},
			want: EncodingOptional,
		},
		{
			name: "repeated enum",
			makeField: func(statusEnum *api.Enum, _ *api.Map) *api.Field {
				return api.NewTestField("status").WithEnumType(statusEnum).WithRepeated()
			},
			want: EncodingSimple,
		},
		{
			name: "oneof enum",
			makeField: func(statusEnum *api.Enum, _ *api.Map) *api.Field {
				return api.NewTestField("status").WithEnumType(statusEnum)
			},
			isOneOf: true,
			want:    EncodingSimple,
		},
		{
			name: "custom key map",
			makeField: func(_ *api.Enum, intMap *api.Map) *api.Field {
				return api.NewTestField("labels").WithMapType(intMap)
			},
			want: EncodingMapCustomKey,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			statusEnum := api.NewTestEnum("Status").WithValues(
				api.NewTestEnumValue("STATUS_UNSPECIFIED", 0),
				api.NewTestEnumValue("STATUS_ACTIVE", 1),
			)
			intMap := api.NewTestMap("map<int32, string>", api.TypezInt32, api.TypezString).
				WithID("$map<int32, string>")
			field := test.makeField(statusEnum, intMap)
			msg := api.NewTestMessage("Message")
			if test.isOneOf {
				msg.WithOneOfs(api.NewTestOneOf("choice").WithFields(field))
			} else {
				msg.WithFields(field)
			}
			model := api.NewTestAPI([]*api.Message{msg}, []*api.Enum{statusEnum}, nil).
				WithMaps(intMap)
			codec := newTestCodec(t, model, nil)
			if err := codec.annotateModel(); err != nil {
				t.Fatal(err)
			}

			got := field.Codec().(*fieldAnnotations).Encoding
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateField_SharedMapEntry(t *testing.T) {
	sharedMap := api.NewTestMapWithFields(
		"$map<string, string>",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithType(api.TypezString),
	)
	labels := api.NewTestField("labels").WithMapType(sharedMap)
	annotations := api.NewTestField("annotations").WithMapType(sharedMap)
	msg := api.NewTestMessage("Message").WithFields(labels, annotations)
	model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithMaps(sharedMap)
	codec := newTestCodec(t, model, nil)
	if err := codec.annotateModel(); err != nil {
		t.Fatal(err)
	}
	if sharedMap.Key().Codec() == nil || sharedMap.Value().Codec() == nil {
		t.Errorf("expected shared map key and value fields to be annotated")
	}
}
