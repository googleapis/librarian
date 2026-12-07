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

package proto

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateField_TypesAndOptions(t *testing.T) {
	refMsg := api.NewTestMessage("Disk")
	statusEnum := api.NewTestEnum("status").WithValues(
		api.NewTestEnumValue("DEFAULT", 0),
		api.NewTestEnumValue("READY", 1).WithDocumentation("Disk is ready."),
	)
	strMap := api.NewTestMap("$map<string, string>", api.TypezString, api.TypezString)
	enumMap := api.NewTestMapWithFields(
		"$map<string, enum>",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithEnumType(statusEnum),
	)
	msgMap := api.NewTestMapWithFields(
		"$map<string, .test.Disk>",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithMessageType(refMsg),
	)

	model := api.NewTestAPI([]*api.Message{refMsg}, []*api.Enum{statusEnum}, nil).
		WithMaps(strMap, enumMap, msgMap)
	c := newCodec(&Config{})

	for _, test := range []struct {
		name            string
		field           *api.Field
		enclosingPkg    string
		hasValueSibling bool
		opReqField      string
		want            *FieldAnnotation
	}{
		{
			name:         "optional bool",
			field:        api.NewTestField("autoDelete").WithType(api.TypezBool).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional: true,
				Type:       "bool",
				Name:       "auto_delete",
				Number:     1,
				JSONName:   "autoDelete",
			},
		},
		{
			name:         "int64 and uint64 and bytes map to string",
			field:        api.NewTestField("sizeGb").WithType(api.TypezInt64).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional: true,
				Type:       "string",
				Name:       "size_gb",
				Number:     1,
				JSONName:   "sizeGb",
			},
		},
		{
			name:         "timestamp WKT maps to string",
			field:        api.NewTestField("creationTimestamp").WithType(api.TypezMessage).WithTypezID(api.WktTimestampID).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional: true,
				Type:       "string",
				Name:       "creation_timestamp",
				Number:     1,
				JSONName:   "creationTimestamp",
			},
		},
		{
			name:         "repeated google.protobuf.Any",
			field:        api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(api.WktAnyID).WithRepeated(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsRepeated: true,
				Type:       "google.protobuf.Any",
				Name:       "details",
				Number:     1,
				JSONName:   "details",
			},
		},
		{
			name:         "top-level ref in common package uses unqualified name",
			field:        api.NewTestField("disk").WithMessageType(refMsg).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional: true,
				Type:       "Disk",
				Name:       "disk",
				Number:     1,
				JSONName:   "disk",
			},
		},
		{
			name:         "top-level ref in resource package uses qualified common package name",
			field:        api.NewTestField("disk").WithMessageType(refMsg).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.disks.v1",
			want: &FieldAnnotation{
				IsOptional: true,
				Type:       "google.cloud.cpp.compute.v1.Disk",
				Name:       "disk",
				Number:     1,
				JSONName:   "disk",
			},
		},
		{
			name:         "required parameter with operation_request_field",
			field:        api.NewTestField("project").WithType(api.TypezString).WithDocumentation("Project ID."),
			enclosingPkg: "google.cloud.cpp.compute.disks.v1",
			opReqField:   "project",
			want: &FieldAnnotation{
				DocLines:              []string{"Project ID."},
				Type:                  "string",
				Name:                  "project",
				Number:                1,
				Required:              true,
				OperationRequestField: "project",
				JSONName:              "project",
			},
		},
		{
			name:         "singular enum emits description plus enum values",
			field:        api.NewTestField("status").WithEnumType(statusEnum).WithOptional().WithDocumentation("Current status."),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				DocLines: []string{
					"Current status.",
					"DEFAULT:",
					"READY: Disk is ready.",
				},
				IsOptional: true,
				Type:       "string",
				Name:       "status",
				Number:     1,
				JSONName:   "status",
			},
		},
		{
			name:         "repeated enum omits enum value comments",
			field:        api.NewTestField("statuses").WithEnumType(statusEnum).WithRepeated().WithDocumentation("Available statuses."),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				DocLines:   []string{"Available statuses."},
				IsRepeated: true,
				Type:       "string",
				Name:       "statuses",
				Number:     1,
				JSONName:   "statuses",
			},
		},
		{
			name:         "map of enum omits enum value comments and emits map<string, string>",
			field:        api.NewTestField("domainStatus").WithMapType(enumMap).WithDocumentation("Domain status map."),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				DocLines:     []string{"Domain status map."},
				IsMap:        true,
				MapValueType: "string",
				Name:         "domain_status",
				Number:       1,
				JSONName:     "domainStatus",
			},
		},
		{
			name:         "map of message in common package",
			field:        api.NewTestField("disksByZone").WithMapType(msgMap),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsMap:        true,
				MapValueType: "Disk",
				Name:         "disks_by_zone",
				Number:       1,
				JSONName:     "disksByZone",
			},
		},
		{
			name:         "debug_redact on key token in string field",
			field:        api.NewTestField("accessKeyId").WithType(api.TypezString).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional:  true,
				Type:        "string",
				Name:        "access_key_id",
				Number:      1,
				DebugRedact: true,
				JSONName:    "accessKeyId",
			},
		},
		{
			name:         "debug_redact on repeated string field",
			field:        api.NewTestField("signedUrlKeyNames").WithType(api.TypezString).WithRepeated(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsRepeated:  true,
				Type:        "string",
				Name:        "signed_url_key_names",
				Number:      1,
				DebugRedact: true,
				JSONName:    "signedUrlKeyNames",
			},
		},
		{
			name:            "debug_redact exempted for key when value sibling exists",
			field:           api.NewTestField("key").WithType(api.TypezString).WithOptional(),
			enclosingPkg:    "google.cloud.cpp.compute.v1",
			hasValueSibling: true,
			want: &FieldAnnotation{
				IsOptional:  true,
				Type:        "string",
				Name:        "key",
				Number:      1,
				DebugRedact: false,
				JSONName:    "key",
			},
		},
		{
			name:            "debug_redact applies to key when no value sibling exists",
			field:           api.NewTestField("key").WithType(api.TypezString).WithOptional(),
			enclosingPkg:    "google.cloud.cpp.compute.v1",
			hasValueSibling: false,
			want: &FieldAnnotation{
				IsOptional:  true,
				Type:        "string",
				Name:        "key",
				Number:      1,
				DebugRedact: true,
				JSONName:    "key",
			},
		},
		{
			name:         "debug_redact not applied to map or non-token substring",
			field:        api.NewTestField("keyMap").WithMapType(strMap),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsMap:        true,
				MapValueType: "string",
				Name:         "key_map",
				Number:       1,
				DebugRedact:  false,
				JSONName:     "keyMap",
			},
		},
		{
			name:         "debug_redact not applied to non-string scalar",
			field:        api.NewTestField("keyCount").WithType(api.TypezInt32).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional:  true,
				Type:        "int32",
				Name:        "key_count",
				Number:      1,
				DebugRedact: false,
				JSONName:    "keyCount",
			},
		},
		{
			name:         "debug_redact not applied to substring like monkey",
			field:        api.NewTestField("monkeyName").WithType(api.TypezString).WithOptional(),
			enclosingPkg: "google.cloud.cpp.compute.v1",
			want: &FieldAnnotation{
				IsOptional:  true,
				Type:        "string",
				Name:        "monkey_name",
				Number:      1,
				DebugRedact: false,
				JSONName:    "monkeyName",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Holder", nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := c.annotateField(model, test.field, fieldContext{
				enclosingPkg:          test.enclosingPkg,
				commonPkg:             "google.cloud.cpp.compute.v1",
				qualifiedEnclosing:    "google.cloud.cpp.compute.v1.Holder",
				nestingDepth:          0,
				hasValueSibling:       test.hasValueSibling,
				operationRequestField: test.opReqField,
				numbering:             mn,
			})
			if err != nil {
				t.Fatalf("annotateField() error: %v", err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("annotateField() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateRequestBodyField(t *testing.T) {
	c := newCodec(&Config{})
	bodyField := api.NewTestField("body").WithMessageType(api.NewTestMessage("Address")).WithOptional()
	mn, err := newMessageNumbering("google.cloud.cpp.compute.addresses.v1.InsertAddressRequest", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.annotateRequestBodyField(bodyField, "Address", "address_resource", "google.cloud.cpp.compute.v1", mn)
	if err != nil {
		t.Fatalf("annotateRequestBodyField() error: %v", err)
	}
	want := &FieldAnnotation{
		DocLines:   []string{"The Address for this request."},
		IsOptional: true,
		Type:       "google.cloud.cpp.compute.v1.Address",
		Name:       "address_resource",
		Number:     1,
		JSONName:   "__json_request_body",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("annotateRequestBodyField() mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateField_Error(t *testing.T) {
	c := newCodec(&Config{})
	model := api.NewTestAPI(nil, nil, nil)
	for _, test := range []struct {
		name  string
		field *api.Field
	}{
		{
			name:  "unresolved message type",
			field: api.NewTestField("missing").WithType(api.TypezMessage).WithTypezID(".missing.Type").WithOptional(),
		},
		{
			name:  "missing map definition",
			field: api.NewTestField("badMap").WithMap(),
		},
		{
			name:  "unsupported scalar type",
			field: api.NewTestField("weird").WithType(api.TypezGroup).WithOptional(),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			mn, err := newMessageNumbering("test.Msg", nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.annotateField(model, test.field, fieldContext{
				enclosingPkg:       "test",
				commonPkg:          "test",
				qualifiedEnclosing: "test.Msg",
				numbering:          mn,
			})
			if err == nil {
				t.Error("annotateField() expected error, got nil")
			}
		})
	}
}
