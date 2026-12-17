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
)

func TestAnnotateMessage_ConvertImportsWKT(t *testing.T) {
	defaultLibrary := func(lroAnyConverter string) *config.Library {
		return &config.Library{
			Swift: &config.SwiftPackage{
				Dependencies: []config.SwiftDependency{
					{Name: wellKnownSwiftPackage, ApiPackage: wellKnownProtobufPackage},
					{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
				},
				LROAnyConverter: lroAnyConverter,
			},
		}
	}

	for _, test := range []struct {
		name        string
		buildModel  func() (*api.API, *api.Message)
		library     *config.Library
		wantImports []string
	}{
		{
			name: "plain message omits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				enum := api.NewTestEnum("Mode").
					WithPackage("test").
					WithValues(api.NewTestEnumValue("MODE_UNSPECIFIED", 0))
				child := api.NewTestMessage("Child").WithPackage("test")
				msg := api.NewTestMessage("Plain").
					WithPackage("test").
					WithFields(
						api.NewTestField("name").WithType(api.TypezString),
						api.NewTestField("child").WithMessageType(child),
						api.NewTestField("mode").WithEnumType(enum),
					)
				model := api.NewTestAPI([]*api.Message{msg, child}, []*api.Enum{enum}, nil).
					WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
			},
		},
		{
			name: "singular optional WKT emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				msg := api.NewTestMessage("WithTimestamp").
					WithPackage("test").
					WithFields(
						api.NewTestField("create_time").
							WithType(api.TypezMessage).
							WithTypezID(api.WktTimestampID).
							WithOptional(),
					)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "WKT with custom SPI keeps custom SPI on GoogleWKT",
			buildModel: func() (*api.API, *api.Message) {
				msg := api.NewTestMessage("CustomSpiWKT").
					WithPackage("test").
					WithFields(
						api.NewTestField("create_time").
							WithType(api.TypezMessage).
							WithTypezID(api.WktTimestampID).
							WithOptional(),
					)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: &config.Library{
				Swift: &config.SwiftPackage{
					Dependencies: []config.SwiftDependency{
						{Name: wellKnownSwiftPackage, ApiPackage: wellKnownProtobufPackage, SpiAttribute: "CustomSPI"},
					},
				},
			},
			wantImports: []string{
				"@_spi(CustomSPI) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "singular non-optional WKT emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				msg := api.NewTestMessage("WithRequiredDuration").
					WithPackage("test").
					WithFields(
						api.NewTestField("ttl").
							WithType(api.TypezMessage).
							WithTypezID(api.WktDurationID),
					)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "repeated WKT emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				msg := api.NewTestMessage("Status").
					WithPackage("test").
					WithFields(
						api.NewTestField("details").
							WithType(api.TypezMessage).
							WithTypezID(api.WktAnyID).
							WithRepeated(),
					)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "map WKT value emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				mapType := api.NewTestMapWithFields(
					"$map<string, .google.protobuf.Duration>",
					api.NewTestField("key").WithType(api.TypezString),
					api.NewTestField("value").WithType(api.TypezMessage).WithTypezID(api.WktDurationID),
				)
				msg := api.NewTestMessage("WithMapWKT").
					WithPackage("test").
					WithFields(api.NewTestField("timeouts").WithMapType(mapType))
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).
					WithPackageName("test").
					WithMaps(mapType)
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "oneof WKT emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				oneof := api.NewTestOneOf("expiration").WithFields(
					api.NewTestField("expire_time").
						WithType(api.TypezMessage).
						WithTypezID(api.WktTimestampID),
				)
				msg := api.NewTestMessage("WithOneOfWKT").
					WithPackage("test").
					WithOneOfs(oneof)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "WKT enum NullValue emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				msg := api.NewTestMessage("WithNullValue").
					WithPackage("test").
					WithFields(
						api.NewTestField("null_value").
							WithType(api.TypezEnum).
							WithTypezID(api.WktNullValueID),
					)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).WithPackageName("test")
				return model, msg
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "nested message WKT emits GoogleWKTConvert on outer",
			buildModel: func() (*api.API, *api.Message) {
				inner := api.NewTestMessage("Inner").
					WithPackage("test").
					WithFields(
						api.NewTestField("update_time").
							WithType(api.TypezMessage).
							WithTypezID(api.WktTimestampID).
							WithOptional(),
					)
				outer := api.NewTestMessage("Outer").
					WithPackage("test").
					WithMessages(inner)
				model := api.NewTestAPI([]*api.Message{outer}, nil, nil).WithPackageName("test")
				return model, outer
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "Operation with LROAnyConverter omits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				metadata := api.NewTestField("metadata").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID).
					WithOptional()
				response := api.NewTestField("response").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID)
				result := api.NewTestOneOf("result").WithFields(response)
				operation := api.NewTestMessage("Operation").
					WithPackage("google.longrunning").
					WithFields(metadata).
					WithOneOfs(result)
				model := api.NewTestAPI([]*api.Message{operation}, nil, nil).WithPackageName("test")
				return model, operation
			},
			library: defaultLibrary("TestLROAnyConverter"),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleLongRunning",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
			},
		},
		{
			name: "Operation without LROAnyConverter emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				metadata := api.NewTestField("metadata").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID).
					WithOptional()
				response := api.NewTestField("response").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID)
				result := api.NewTestOneOf("result").WithFields(response)
				operation := api.NewTestMessage("Operation").
					WithPackage("google.longrunning").
					WithFields(metadata).
					WithOneOfs(result)
				model := api.NewTestAPI([]*api.Message{operation}, nil, nil).WithPackageName("test")
				return model, operation
			},
			library: defaultLibrary(""),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleLongRunning",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
		{
			name: "Operation with LROAnyConverter and Timestamp emits GoogleWKTConvert",
			buildModel: func() (*api.API, *api.Message) {
				metadata := api.NewTestField("metadata").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID).
					WithOptional()
				response := api.NewTestField("response").
					WithType(api.TypezMessage).
					WithTypezID(api.WktAnyID)
				result := api.NewTestOneOf("result").WithFields(response)
				expireTime := api.NewTestField("expire_time").
					WithType(api.TypezMessage).
					WithTypezID(api.WktTimestampID).
					WithOptional()
				operation := api.NewTestMessage("Operation").
					WithPackage("google.longrunning").
					WithFields(metadata, expireTime).
					WithOneOfs(result)
				model := api.NewTestAPI([]*api.Message{operation}, nil, nil).WithPackageName("test")
				return model, operation
			},
			library: defaultLibrary("TestLROAnyConverter"),
			wantImports: []string{
				"@_spi(GoogleCloudInternal) import GoogleLongRunning",
				"@_spi(GoogleCloudInternal) import GoogleWKT",
				"@_spi(GoogleCloudInternal) import GoogleWKTConvert",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, message := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			c := newTestCodec(t, model, test.library)
			if err := c.annotateModel(); err != nil {
				t.Fatal(err)
			}
			got := message.Codec().(*messageAnnotations).ConvertImports()
			if diff := cmp.Diff(test.wantImports, got); diff != "" {
				t.Errorf("ConvertImports() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateMessage_HasNestedEnums(t *testing.T) {
	for _, test := range []struct {
		name       string
		buildModel func() (*api.API, *api.Message)
		want       bool
	}{
		{
			name: "plain message with top-level enum field",
			buildModel: func() (*api.API, *api.Message) {
				topEnum := api.NewTestEnum("TopEnum").
					WithPackage("test").
					WithValues(api.NewTestEnumValue("TOP_ENUM_UNSPECIFIED", 0))
				msg := api.NewTestMessage("Plain").
					WithPackage("test").
					WithFields(api.NewTestField("kind").WithEnumType(topEnum))
				model := api.NewTestAPI([]*api.Message{msg}, []*api.Enum{topEnum}, nil).
					WithPackageName("test")
				return model, msg
			},
			want: false,
		},
		{
			name: "direct nested enum",
			buildModel: func() (*api.API, *api.Message) {
				nestedEnum := api.NewTestEnum("Mode").
					WithPackage("test").
					WithValues(api.NewTestEnumValue("MODE_UNSPECIFIED", 0))
				msg := api.NewTestMessage("Outer").
					WithPackage("test").
					WithEnums(nestedEnum)
				model := api.NewTestAPI([]*api.Message{msg}, nil, nil).
					WithPackageName("test")
				return model, msg
			},
			want: true,
		},
		{
			name: "deeply nested enum",
			buildModel: func() (*api.API, *api.Message) {
				deepEnum := api.NewTestEnum("ResourceType").
					WithPackage("test").
					WithValues(api.NewTestEnumValue("RESOURCE_TYPE_UNSPECIFIED", 0))
				inner := api.NewTestMessage("Inner").
					WithPackage("test").
					WithEnums(deepEnum)
				outer := api.NewTestMessage("Outer").
					WithPackage("test").
					WithMessages(inner)
				model := api.NewTestAPI([]*api.Message{outer}, nil, nil).
					WithPackageName("test")
				return model, outer
			},
			want: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, message := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			c := newTestCodec(t, model, nil)
			if err := c.annotateModel(); err != nil {
				t.Fatal(err)
			}
			got := message.Codec().(*messageAnnotations).HasNestedEnums
			if got != test.want {
				t.Errorf("HasNestedEnums = %v, want %v", got, test.want)
			}
		})
	}
}
