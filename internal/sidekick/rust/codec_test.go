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

package rust

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	libconfig "github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

func createRustCodec() *codec {
	wkt := &packagez{
		name:        "wkt",
		packageName: "types",
	}

	return &codec{
		modulePath:    "crate::model",
		extraPackages: []*packagez{wkt},
		packageMapping: map[string]*packagez{
			"google.protobuf": wkt,
		},
	}
}

func TestParseOptions(t *testing.T) {
	for i, test := range []struct {
		Format  string
		Options map[string]string
		Update  func(*codec)
	}{
		{
			Format:  libconfig.SpecProtobuf,
			Options: map[string]string{},
			Update: func(c *codec) {
				c.systemParameters = []systemParameter{
					{Name: "$alt", Value: "json;enum-encoding=int"},
				}
			},
		},
		{
			Format:  libconfig.SpecOpenAPI,
			Options: map[string]string{},
			Update: func(c *codec) {
				c.systemParameters = []systemParameter{
					{Name: "$alt", Value: "json"},
				}
			},
		},
		{
			Format:  libconfig.SpecDiscovery,
			Options: map[string]string{},
			Update: func(c *codec) {
				c.systemParameters = []systemParameter{
					{Name: "$alt", Value: "json"},
				}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"package-name-override": "override",
			},
			Update: func(c *codec) {
				c.packageNameOverride = "override"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"name-overrides": "a=b,c=d",
			},
			Update: func(c *codec) {
				c.nameOverrides = map[string]string{
					"a": "b",
					"c": "d",
				}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"module-path": "crate::generated::storage",
			},
			Update: func(c *codec) {
				c.modulePath = "crate::generated::storage"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"copyright-year": "2035",
			},
			Update: func(c *codec) {
				c.generationYear = "2035"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"not-for-publication": "true",
			},
			Update: func(c *codec) {
				c.doNotPublish = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"version": "1.2.3",
			},
			Update: func(c *codec) {
				c.version = "1.2.3"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"release-level": "stable",
			},
			Update: func(c *codec) {
				c.releaseLevel = "stable"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"package:bytes":    "force-used=true,package=bytes",
				"package:location": "package=google-cloud-location,source=google.cloud.location",
			},
			Update: func(c *codec) {
				c.extraPackages = []*packagez{
					{
						name:        "bytes",
						used:        true,
						packageName: "bytes",
					},
					{
						name:        "location",
						packageName: "google-cloud-location",
					},
				}
				c.packageMapping["google.cloud.location"] = c.extraPackages[1]
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"disabled-rustdoc-warnings": "",
			},
			Update: func(c *codec) {
				c.disabledRustdocWarnings = []string{}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"disabled-rustdoc-warnings": "a,b,c",
			},
			Update: func(c *codec) {
				c.disabledRustdocWarnings = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"disabled-clippy-warnings": "",
			},
			Update: func(c *codec) {
				c.disabledClippyWarnings = []string{}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"disabled-clippy-warnings": "a,b,c",
			},
			Update: func(c *codec) {
				c.disabledClippyWarnings = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"template-override": "templates/http-client",
			},
			Update: func(c *codec) {
				c.templateOverride = "templates/http-client"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"include-grpc-only-methods": "true",
			},
			Update: func(c *codec) {
				c.includeGrpcOnlyMethods = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"include-streaming-methods": "true",
			},
			Update: func(c *codec) {
				c.includeStreamingMethods = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"per-service-features": "true",
			},
			Update: func(c *codec) {
				c.perServiceFeatures = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"default-features": "a,b,c",
			},
			Update: func(c *codec) {
				c.defaultFeatures = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"default-features": "",
			},
			Update: func(c *codec) {
				c.defaultFeatures = []string{}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"has-veneer": "true",
			},
			Update: func(c *codec) {
				c.hasVeneer = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"extra-modules": "a,b,c",
			},
			Update: func(c *codec) {
				c.extraModules = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"internal-modules": "a,b,c",
			},
			Update: func(c *codec) {
				c.internalModules = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"internal-types": "a,b,c",
			},
			Update: func(c *codec) {
				c.internalTypes = []string{"a", "b", "c"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"routing-required": "true",
			},
			Update: func(c *codec) {
				c.routingRequired = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"generate-setter-samples": "true",
			},
			Update: func(c *codec) {
				c.generateSetterSamples = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"generate-rpc-samples": "true",
			},
			Update: func(c *codec) {
				c.generateRpcSamples = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"handwritten-surface": "true",
			},
			Update: func(c *codec) {
				c.handwrittenSurface = []string{"true"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"handwritten-surface": ".test.v1.ServiceA,.test.v1.ServiceB",
			},
			Update: func(c *codec) {
				c.handwrittenSurface = []string{".test.v1.ServiceA", ".test.v1.ServiceB"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"internal-builders": "true",
			},
			Update: func(c *codec) {
				c.internalBuilders = true
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"extensible-builders": ".test.v1.ServiceA.Method1,.test.v1.ServiceB.Method2",
			},
			Update: func(c *codec) {
				c.extensibleBuilders = []string{".test.v1.ServiceA.Method1", ".test.v1.ServiceB.Method2"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"redacted-debug-fields": ".test.v1.Message.key_bytes,.test.v1.Message.secret",
			},
			Update: func(c *codec) {
				c.redactedDebugFields = []string{".test.v1.Message.key_bytes", ".test.v1.Message.secret"}
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"tracing-target": "google_cloud_storage::tracing",
			},
			Update: func(c *codec) {
				c.tracingTarget = "google_cloud_storage::tracing"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"quickstart-service-override": "OverriddenService",
			},
			Update: func(c *codec) {
				c.quickstartServiceOverride = "OverriddenService"
			},
		},
		{
			Format: libconfig.SpecProtobuf,
			Options: map[string]string{
				"grpc-client": "custom::GrpcClient",
			},
			Update: func(c *codec) {
				c.grpcClient = "custom::GrpcClient"
			},
		},
	} {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			want, err := newCodec(test.Format, map[string]string{})
			if err != nil {
				t.Error(err)
				return
			}
			test.Update(want)
			got, err := newCodec(test.Format, test.Options)
			if err != nil {
				t.Error(err)
				return
			}
			if diff := cmp.Diff(want, got, cmp.AllowUnexported(codec{}, packagez{}), cmpopts.IgnoreFields(codec{}, "extraPackages")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			lessPackagez := func(a, b *packagez) bool { return a.name < b.name }
			if diff := cmp.Diff(want.extraPackages, got.extraPackages, cmp.AllowUnexported(packagez{}), cmpopts.SortSlices(lessPackagez)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseOptionsErrors(t *testing.T) {
	for i, test := range []struct {
		Options map[string]string
	}{
		{Options: map[string]string{"name-overrides": "a=b,c"}},
		{Options: map[string]string{"not-for-publication": ""}},
		{Options: map[string]string{"package:": ""}},
		{Options: map[string]string{"include-grpc-only-methods": ""}},
		{Options: map[string]string{"include-streaming-methods": ""}},
		{Options: map[string]string{"per-service-features": ""}},
		{Options: map[string]string{"routing-required": ""}},
		{Options: map[string]string{"generate-setter-samples": ""}},
		{Options: map[string]string{"generate-rpc-samples": ""}},
		{Options: map[string]string{"has-veneer": ""}},
		{Options: map[string]string{"internal-builders": ""}},
		{Options: map[string]string{"redacted-debug-fields": "missing_leading_dot"}},
		{Options: map[string]string{"redacted-debug-fields": ".only_one_segment"}},
		{Options: map[string]string{"redacted-debug-fields": ".foo."}},
		{Options: map[string]string{"redacted-debug-fields": "..foo"}},
		{Options: map[string]string{"redacted-debug-fields": ".foo..bar"}},
		{Options: map[string]string{"redacted-debug-fields": ".a.b.Msg.ok,.bad."}},
		{Options: map[string]string{"tracing-target": ""}},
		{Options: map[string]string{"tracing-target": `bad"quote`}},
		{Options: map[string]string{"tracing-target": `bad\slash`}},
		{Options: map[string]string{"tracing-target": "123invalid"}},
		{Options: map[string]string{"tracing-target": "trailing::"}},
		{Options: map[string]string{"--invalid--": ""}},
	} {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			if got, err := newCodec("disco", test.Options); err == nil {
				t.Errorf("expected an error parsing the options, got=%v, options=%v", got, test.Options)
			}
		})
	}
}

func TestParsePackageOptionError(t *testing.T) {
	for _, test := range []struct {
		Definition string
	}{
		{Definition: "package="},
		{Definition: "ignore=,package=a"},
		{Definition: "force-used=,package=a"},
		{Definition: "--invalid--=a,package=b"},
	} {
		t.Run(test.Definition, func(t *testing.T) {
			if got, err := parsePackageOption("package:test", test.Definition); err == nil {
				t.Errorf("expected an error parsing the options, got=%v, options=%v", got, test.Definition)
			}
		})
	}
	if got, err := parsePackageOption("package:", "unused"); err == nil {
		t.Errorf("expected an error parsing the options, got=%v", got)
	}
}

func TestPackageName(t *testing.T) {
	serviceAPI := api.NewTestAPI(nil, nil, nil).
		WithPackageName("google.cloud.service.v3").
		WithName("test-only-name")
	rustPackageNameImpl(t, "test-only-overridden", map[string]string{
		"package-name-override": "test-only-overridden",
	}, serviceAPI)
	rustPackageNameImpl(t, "google-cloud-service-v3", nil, serviceAPI)
	typeAPI := api.NewTestAPI(nil, nil, nil).
		WithPackageName("").
		WithName("type")
	rustPackageNameImpl(t, "google-cloud-type", nil, typeAPI)
}

func rustPackageNameImpl(t *testing.T, want string, opts map[string]string, api *api.API) {
	t.Helper()
	c, err := newCodec(libconfig.SpecProtobuf, opts)
	if err != nil {
		t.Fatal(err)
	}
	got := PackageName(api, c.packageNameOverride)
	if want != got {
		t.Errorf("mismatch in package name, want=%s, got=%s", want, got)
	}
}

func TestServiceName(t *testing.T) {
	c, err := newCodec(libconfig.SpecProtobuf, map[string]string{
		"name-overrides": ".google.testing.BadName=GoodName,.google.testing.Old=New",
	})
	if err != nil {
		t.Fatal(err)
	}
	testServiceNameImpl(t, c, "BadName", "GoodName")
	testServiceNameImpl(t, c, "Old", "New")
	testServiceNameImpl(t, c, "Unchanged", "Unchanged")

	c2, err := newCodec(libconfig.SpecProtobuf, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	testServiceNameImpl(t, c2, "Unchanged", "Unchanged")
}

func testServiceNameImpl(t *testing.T, c *codec, serviceName string, want string) {
	t.Helper()
	s := api.NewTestService(serviceName).WithPackage("google.testing")
	got := c.ServiceName(s)
	if want != got {
		t.Errorf("mismatch in service name, want=%s, got=%s", want, got)
	}
}

func TestOneOfEnumName(t *testing.T) {
	c, err := newCodec(libconfig.SpecProtobuf, map[string]string{
		"name-overrides": ".google.testing.Message.conflict=ConflictOneOf",
	})
	if err != nil {
		t.Fatal(err)
	}
	testOneOfEnumNameImpl(t, c, "conflict", "ConflictOneOf")
	testOneOfEnumNameImpl(t, c, "basic_case", "BasicCase")

	c2, err := newCodec(libconfig.SpecProtobuf, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	testOneOfEnumNameImpl(t, c2, "conflict", "Conflict")
	testOneOfEnumNameImpl(t, c2, "basic_case", "BasicCase")
}

func testOneOfEnumNameImpl(t *testing.T, c *codec, name string, want string) {
	t.Helper()
	oneof := api.NewTestOneOf(name)
	api.NewTestMessage("Message").WithPackage("google.testing").WithOneOfs(oneof)
	got := c.OneOfEnumName(oneof)
	if want != got {
		t.Errorf("mismatch in service name, want=%s, got=%s", want, got)
	}
}

func TestFieldName(t *testing.T) {
	c, err := newCodec(libconfig.SpecProtobuf, map[string]string{
		"name-overrides": ".google.testing.Message.bad_name=good_name,.google.testing.Message.old=new",
	})
	if err != nil {
		t.Fatal(err)
	}
	testFieldNameImpl(t, c, "bad_name", "good_name")
	testFieldNameImpl(t, c, "old", "new")
	testFieldNameImpl(t, c, "regular_name", "regular_name")

	c2, err := newCodec(libconfig.SpecProtobuf, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	testFieldNameImpl(t, c2, "regular_name", "regular_name")
}

func testFieldNameImpl(t *testing.T, c *codec, fieldName string, want string) {
	t.Helper()
	field := api.NewTestField(fieldName)
	api.NewTestMessage("Message").WithPackage("google.testing").WithFields(field)
	got := c.FieldName(field)
	if want != got {
		t.Errorf("mismatch in field name, want=%s, got=%s", want, got)
	}
}

func TestWellKnownTypesExist(t *testing.T) {
	model := api.NewTestAPI(nil, nil, nil)
	for _, name := range []string{"Any", "Duration", "Empty", "FieldMask", "Timestamp"} {
		if model.Message(fmt.Sprintf(".google.protobuf.%s", name)) == nil {
			t.Errorf("cannot find well-known message %s in API", name)
		}
	}
}

func TestWellKnownTypesAsMethod(t *testing.T) {
	model := api.NewTestAPI(nil, nil, nil)
	c := createRustCodec()

	want := "wkt::Empty"
	got, err := c.methodInOutTypeName(".google.protobuf.Empty", model, model.PackageName)
	if err != nil {
		t.Fatal(err)
	}
	if want != got {
		t.Errorf("mismatched well-known type name as method argument or response, want=%s, got=%s", want, got)
	}
}

func TestGeneratedFiles(t *testing.T) {
	c := codec{
		templateOverride: "templates/mod",
	}
	files := c.generatedFiles(false)
	if len(files) == 0 {
		t.Errorf("expected a non-empty list of template files from generatedFiles(false)")
	}
	// No crate for module-only files
	unexpectedGeneratedFile(t, "Cargo.toml", files)

	files = c.generatedFiles(true)
	if len(files) == 0 {
		t.Errorf("expected a non-empty list of template files from generatedFiles(true)")
	}
	// No crate for module-only files
	unexpectedGeneratedFile(t, "Cargo.toml", files)

	c.templateOverride = ""
	files = c.generatedFiles(false)
	if len(files) == 0 {
		t.Errorf("expected a non-empty list of template files from generatedFiles(false)")
	}
	// Must have crate crate for module-only files
	expectGeneratedFile(t, "Cargo.toml", files)
	// Should not have a client if there are no services.
	unexpectedGeneratedFile(t, "client.rs", files)

	files = c.generatedFiles(true)
	if len(files) == 0 {
		t.Errorf("expected a non-empty list of template files from generatedFiles(true)")
	}
	// Must have crate crate for module-only files
	expectGeneratedFile(t, "Cargo.toml", files)
	expectGeneratedFile(t, "client.rs", files)
}

func expectGeneratedFile(t *testing.T, name string, files []language.GeneratedFile) {
	t.Helper()
	for _, g := range files {
		if strings.HasSuffix(g.OutputPath, name) {
			return
		}
	}
	t.Errorf("could not find %s in %v", name, files)
}

func unexpectedGeneratedFile(t *testing.T, name string, files []language.GeneratedFile) {
	t.Helper()
	for _, g := range files {
		if strings.HasSuffix(g.OutputPath, name) {
			t.Errorf("unexpectedly found %s in %v", name, files)
		}
	}
}

func TestMethodInOut(t *testing.T) {
	message := api.NewTestMessage("Target").
		WithPackage("").
		WithMessages(api.NewTestMessage("Nested"))
	model := api.NewTestAPI([]*api.Message{message}, nil, nil)
	c := createRustCodec()

	want := "crate::model::Target"
	got, err := c.methodInOutTypeName("..Target", model, model.PackageName)
	if err != nil {
		t.Fatal(err)
	}
	if want != got {
		t.Errorf("mismatched well-known type name as method argument or response, want=%s, got=%s", want, got)
	}

	want = "crate::model::target::Nested"
	got, err = c.methodInOutTypeName("..Target.Nested", model, model.PackageName)
	if err != nil {
		t.Fatal(err)
	}
	if want != got {
		t.Errorf("mismatched well-known type name as method argument or response, want=%s, got=%s", want, got)
	}
}

func rustFieldTypesCases() *api.API {
	target := api.NewTestMessage("Target").WithPackage("")
	mapType := api.NewTestMap("$MapMessage", api.TypezInt32, api.TypezInt32)

	message := api.NewTestMessage("Message").WithPackage("")
	timestamp := api.NewTestMessage("Timestamp").WithPackage("google.protobuf")

	message.WithFields(
		api.NewTestField("f_int32").WithType(api.TypezInt32),
		api.NewTestField("f_int32_optional").WithType(api.TypezInt32).WithOptional(),
		api.NewTestField("f_int32_repeated").WithType(api.TypezInt32).WithRepeated(),
		api.NewTestField("f_string").WithType(api.TypezString),
		api.NewTestField("f_string_optional").WithType(api.TypezString).WithOptional(),
		api.NewTestField("f_string_repeated").WithType(api.TypezString).WithRepeated(),
		api.NewTestField("f_msg").WithMessageType(target).WithOptional(),
		api.NewTestField("f_msg_repeated").WithMessageType(target).WithRepeated(),
		api.NewTestField("f_msg_recursive").
			WithMessageType(message).
			WithOptional().
			WithRecursive(),
		api.NewTestField("f_msg_recursive_repeated").
			WithMessageType(message).
			WithRepeated().
			WithRecursive(),
		api.NewTestField("f_timestamp").WithMessageType(timestamp).WithOptional(),
		api.NewTestField("f_timestamp_repeated").WithMessageType(timestamp).WithRepeated(),
		api.NewTestField("f_map").WithMapType(mapType),
	)
	return api.NewTestAPI([]*api.Message{target, message}, nil, nil).WithMaps(mapType)
}

func TestFieldType(t *testing.T) {
	model := rustFieldTypesCases()
	message := model.Message("..Message")
	if message == nil {
		t.Fatalf("cannot find message `..Message`")
	}
	expectedTypes := map[string]string{
		"f_int32":                  "i32",
		"f_int32_optional":         "std::option::Option<i32>",
		"f_int32_repeated":         "std::vec::Vec<i32>",
		"f_string":                 "std::string::String",
		"f_string_optional":        "std::option::Option<std::string::String>",
		"f_string_repeated":        "std::vec::Vec<std::string::String>",
		"f_msg":                    "std::option::Option<crate::model::Target>",
		"f_msg_repeated":           "std::vec::Vec<crate::model::Target>",
		"f_msg_recursive":          "std::option::Option<std::boxed::Box<crate::model::Message>>",
		"f_msg_recursive_repeated": "std::vec::Vec<crate::model::Message>",
		"f_timestamp":              "std::option::Option<wkt::Timestamp>",
		"f_timestamp_repeated":     "std::vec::Vec<wkt::Timestamp>",
		"f_map":                    "std::collections::HashMap<i32,i32>",
	}
	expectedPrimitiveTypes := map[string]string{
		"f_int32":                  "i32",
		"f_int32_optional":         "i32",
		"f_int32_repeated":         "i32",
		"f_string":                 "std::string::String",
		"f_string_optional":        "std::string::String",
		"f_string_repeated":        "std::string::String",
		"f_msg":                    "crate::model::Target",
		"f_msg_repeated":           "crate::model::Target",
		"f_msg_recursive":          "crate::model::Message",
		"f_msg_recursive_repeated": "crate::model::Message",
		"f_timestamp":              "wkt::Timestamp",
		"f_timestamp_repeated":     "wkt::Timestamp",
		"f_map":                    "std::collections::HashMap<i32,i32>",
	}
	c := createRustCodec()
	for _, field := range message.Fields() {
		want, ok := expectedTypes[field.Name()]
		if !ok {
			t.Fatalf("missing expected value for %s", field.Name())
		}
		got, err := c.fieldType(field, model, false, model.PackageName)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("mismatched field type for %s, got=%s, want=%s", field.Name(), got, want)
		}

		want, ok = expectedPrimitiveTypes[field.Name()]
		if !ok {
			t.Fatalf("missing expected value for %s", field.Name())
		}
		got, err = c.fieldType(field, model, true, model.PackageName)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("mismatched field type for %s, got=%s, want=%s", field.Name(), got, want)
		}
	}
}

func TestOneOfFieldType(t *testing.T) {
	model := rustFieldTypesCases()
	message := model.Message("..Message")
	if message == nil {
		t.Fatalf("cannot find message `..Message`")
	}

	expectedTypes := map[string]string{
		"f_int32":                  "i32",
		"f_int32_optional":         "std::option::Option<i32>",
		"f_int32_repeated":         "std::vec::Vec<i32>",
		"f_string":                 "std::string::String",
		"f_string_optional":        "std::option::Option<std::string::String>",
		"f_string_repeated":        "std::vec::Vec<std::string::String>",
		"f_msg":                    "std::boxed::Box<crate::model::Target>",
		"f_msg_repeated":           "std::vec::Vec<crate::model::Target>",
		"f_msg_recursive":          "std::boxed::Box<crate::model::Message>",
		"f_msg_recursive_repeated": "std::vec::Vec<crate::model::Message>",
		"f_timestamp":              "std::boxed::Box<wkt::Timestamp>",
		"f_timestamp_repeated":     "std::vec::Vec<wkt::Timestamp>",
		"f_map":                    "std::collections::HashMap<i32,i32>",
	}
	c := createRustCodec()
	for _, field := range message.Fields() {
		want, ok := expectedTypes[field.Name()]
		if !ok {
			t.Fatalf("missing expected value for %s", field.Name())
		}
		got, err := c.oneOfFieldType(field, model, model.PackageName)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("mismatched field type for %s, got=%s, want=%s", field.Name(), got, want)
		}
	}
}

// Verify rustBaseFieldType works for map types with different value fields.
func TestFieldMapTypeValues(t *testing.T) {
	anyMsg := api.NewTestMessage("Any").WithPackage("google.protobuf")
	otherMessage := api.NewTestMessage("OtherMessage")
	targetMessage := api.NewTestMessage("Message")

	for _, test := range []struct {
		want  string
		value *api.Field
	}{
		{
			"std::collections::HashMap<i32,std::string::String>",
			api.NewTestField("value").WithType(api.TypezString),
		},
		{
			"std::collections::HashMap<i32,i64>",
			api.NewTestField("value").WithType(api.TypezInt64),
		},
		{
			"std::collections::HashMap<i32,wkt::Any>",
			api.NewTestField("value").WithMessageType(anyMsg),
		},
		{
			"std::collections::HashMap<i32,crate::model::OtherMessage>",
			api.NewTestField("value").WithMessageType(otherMessage),
		},
		{
			"std::collections::HashMap<i32,crate::model::Message>",
			api.NewTestField("value").WithMessageType(targetMessage),
		},
	} {
		t.Run(test.want, func(t *testing.T) {
			mapThing := api.NewTestMapWithFields(
				"$MapThing",
				api.NewTestField("key").WithType(api.TypezInt32),
				test.value,
			)

			field := api.NewTestField("indexed").WithMapType(mapThing)
			message := api.NewTestMessage("Message").WithFields(field)
			model := api.NewTestAPI([]*api.Message{message, otherMessage}, nil, nil).WithMaps(mapThing)
			api.LabelRecursiveFields(model)
			c := createRustCodec()
			got, err := c.fieldType(field, model, false, model.PackageName)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("mismatched field type for %s, got=%s, want=%s", field.Name(), got, test.want)
			}
		})
	}
}

// Verify rustBaseFieldType works for map types with different key fields.
func TestFieldMapTypeKey(t *testing.T) {
	enum := api.NewTestEnum("EnumType")
	for _, test := range []struct {
		want string
		key  *api.Field
	}{
		{
			"std::collections::HashMap<i32,i64>",
			api.NewTestField("key").WithType(api.TypezInt32),
		},
		{
			"std::collections::HashMap<std::string::String,i64>",
			api.NewTestField("key").WithType(api.TypezString),
		},
		{
			"std::collections::HashMap<crate::model::EnumType,i64>",
			api.NewTestField("key").WithEnumType(enum),
		},
	} {
		mapThing := api.NewTestMapWithFields(
			"$MapThing",
			test.key,
			api.NewTestField("value").WithType(api.TypezInt64),
		)

		field := api.NewTestField("indexed").WithMapType(mapThing)
		message := api.NewTestMessage("Message").WithFields(field)

		model := api.NewTestAPI([]*api.Message{message}, []*api.Enum{enum}, nil).WithMaps(mapThing)
		api.LabelRecursiveFields(model)
		c := createRustCodec()
		got, err := c.fieldType(field, model, false, model.PackageName)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("mismatched field type for %s, got=%s, want=%s", field.Name(), got, test.want)
		}
	}
}

func TestAsQueryParameter(t *testing.T) {
	c := createRustCodec()
	options := api.NewTestMessage("Options").WithPackage("")
	fieldMask := api.NewTestMessage("FieldMask").WithPackage("google.protobuf")

	renamedField := api.NewTestField("renamed_field").WithType(api.TypezString)
	options.WithFields(renamedField)
	c.nameOverrides = map[string]string{
		renamedField.ID(): "custom_field",
	}

	optionsField := api.NewTestField("options_field").
		WithMessageType(options).
		WithOptional()
	requiredField := api.NewTestField("required_field").WithType(api.TypezString)
	optionalField := api.NewTestField("optional_field").WithType(api.TypezString).WithOptional()
	repeatedField := api.NewTestField("repeated_field").WithType(api.TypezString).WithRepeated()

	requiredEnumField := api.NewTestField("required_enum_field").WithType(api.TypezEnum)
	optionalEnumField := api.NewTestField("optional_enum_field").WithType(api.TypezEnum).WithOptional()
	repeatedEnumField := api.NewTestField("repeated_enum_field").WithType(api.TypezEnum).WithRepeated()

	requiredFieldMaskField := api.NewTestField("required_field_mask").
		WithMessageType(fieldMask)
	optionalFieldMaskField := api.NewTestField("optional_field_mask").
		WithMessageType(fieldMask).
		WithOptional()

	for _, test := range []struct {
		field *api.Field
		want  string
	}{
		{optionsField, `let builder = req.options_field.as_ref().map(|p| serde_json::to_value(p).map_err(Error::ser) ).transpose()?.into_iter().fold(builder, |builder, v| { use gaxi::query_parameter::QueryParameter; v.add(builder, "optionsField") });`},
		{requiredField, `let builder = builder.query(&[("requiredField", &req.required_field)]);`},
		{optionalField, `let builder = req.optional_field.iter().fold(builder, |builder, p| builder.query(&[("optionalField", p)]));`},
		{repeatedField, `let builder = req.repeated_field.iter().fold(builder, |builder, p| builder.query(&[("repeatedField", p)]));`},
		{requiredEnumField, `let builder = builder.query(&[("requiredEnumField", &req.required_enum_field)]);`},
		{optionalEnumField, `let builder = req.optional_enum_field.iter().fold(builder, |builder, p| builder.query(&[("optionalEnumField", p)]));`},
		{repeatedEnumField, `let builder = req.repeated_enum_field.iter().fold(builder, |builder, p| builder.query(&[("repeatedEnumField", p)]));`},
		{requiredFieldMaskField, `let builder = { use gaxi::query_parameter::QueryParameter; serde_json::to_value(&req.required_field_mask).map_err(Error::ser)?.add(builder, "requiredFieldMask") };`},
		{optionalFieldMaskField, `let builder = req.optional_field_mask.as_ref().map(|p| serde_json::to_value(p).map_err(Error::ser) ).transpose()?.into_iter().fold(builder, |builder, v| { use gaxi::query_parameter::QueryParameter; v.add(builder, "optionalFieldMask") });`},
		{renamedField, `let builder = builder.query(&[("renamedField", &req.custom_field)]);`},
	} {
		got := c.addQueryParameter(test.field)
		if test.want != got {
			t.Errorf("mismatched as query parameter for %s\nwant=%s\n got=%s", test.field.Name(), test.want, got)
		}
	}
}

func TestOneOfAsQueryParameter(t *testing.T) {
	c := createRustCodec()
	options := api.NewTestMessage("Options").WithPackage("")
	fieldMask := api.NewTestMessage("FieldMask").WithPackage("google.protobuf")

	optionsField := api.NewTestField("options_field").
		WithMessageType(options)
	typeField := api.NewTestField("type").WithType(api.TypezInt32)
	singularField := api.NewTestField("singular_field").WithType(api.TypezString)
	repeatedField := api.NewTestField("repeated_field").WithType(api.TypezString).WithRepeated()

	singularEnumField := api.NewTestField("singular_enum_field").WithType(api.TypezEnum)
	repeatedEnumField := api.NewTestField("repeated_enum_field").WithType(api.TypezEnum).WithRepeated()

	singularFieldMaskField := api.NewTestField("singular_field_mask").
		WithMessageType(fieldMask)
	renamedOneOfField := api.NewTestField("renamed_oneof").WithType(api.TypezString)

	oneof := api.NewTestOneOf("one_of").WithFields(
		typeField,
		optionsField,
		singularField, repeatedField,
		singularEnumField, repeatedEnumField,
		singularFieldMaskField,
		renamedOneOfField,
	)
	request := api.NewTestMessage("Request").
		WithPackage("").
		WithOneOfs(oneof)
	c.nameOverrides = map[string]string{
		renamedOneOfField.ID(): "custom_oneof",
	}

	model := api.NewTestAPI(
		[]*api.Message{options, request},
		nil,
		nil)
	api.CrossReference(model)

	for _, test := range []struct {
		field *api.Field
		want  string
	}{
		{optionsField, `let builder = req.options_field().map(|p| serde_json::to_value(p).map_err(Error::ser) ).transpose()?.into_iter().fold(builder, |builder, p| { use gaxi::query_parameter::QueryParameter; p.add(builder, "optionsField") });`},
		{typeField, `let builder = req.r#type().iter().fold(builder, |builder, p| builder.query(&[("type", p)]));`},
		{singularField, `let builder = req.singular_field().iter().fold(builder, |builder, p| builder.query(&[("singularField", p)]));`},
		{repeatedField, `let builder = req.repeated_field().iter().fold(builder, |builder, p| builder.query(&[("repeatedField", p)]));`},
		{singularEnumField, `let builder = req.singular_enum_field().iter().fold(builder, |builder, p| builder.query(&[("singularEnumField", p)]));`},
		{repeatedEnumField, `let builder = req.repeated_enum_field().iter().fold(builder, |builder, p| builder.query(&[("repeatedEnumField", p)]));`},
		{singularFieldMaskField, `let builder = req.singular_field_mask().map(|p| serde_json::to_value(p).map_err(Error::ser) ).transpose()?.into_iter().fold(builder, |builder, p| { use gaxi::query_parameter::QueryParameter; p.add(builder, "singularFieldMask") });`},
		{renamedOneOfField, `let builder = req.custom_oneof().iter().fold(builder, |builder, p| builder.query(&[("renamedOneof", p)]));`},
	} {
		got := c.addQueryParameter(test.field)
		if test.want != got {
			t.Errorf("mismatched as query parameter for %s\nwant=%s\n got=%s", test.field.Name(), test.want, got)
		}
	}
}

func TestPackageNameToRootModule(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
	}{
		{"lro", "lro"},
		{"google-cloud-lro", "google_cloud_lro"},
		{"google-cloud-secretmanager-v1", "google_cloud_secretmanager_v1"},
	} {
		t.Run(test.input, func(t *testing.T) {
			got := packageNameToRootModule(test.input)
			if got != test.want {
				t.Errorf("packageNameToRootModule() = %q, want = %q", test.input, test.want)
			}
		})
	}
}

type rustCaseConvertTest struct {
	Input    string
	Expected string
}

func TestToSnake(t *testing.T) {
	var snakeConvertTests = []rustCaseConvertTest{
		{"FooBar", "foo_bar"},
		{"foo_bar", "foo_bar"},
		{"data_crc32c", "data_crc32c"},
		{"True", "r#true"},
		{"Static", "r#static"},
		{"Trait", "r#trait"},
		{"Self", "self_"},
		{"self", "self_"},
		{"crate", "crate_"},
		{"super", "super_"},
		{"yield", "r#yield"},
	}
	for _, test := range snakeConvertTests {
		if output := toSnake(test.Input); output != test.Expected {
			t.Errorf("Output %q not equal to expected %q, input=%s", output, test.Expected, test.Input)
		}
	}
}

func TestToScreamingSnake(t *testing.T) {
	var snakeConvertTests = []rustCaseConvertTest{
		{"FooBar", "FOO_BAR"},
		{"FOO_BAR", "FOO_BAR"},
		{"week5", "WEEK_5"},
		{"TYPE_INT64", "TYPE_INT64"},
	}
	for _, test := range snakeConvertTests {
		if output := toScreamingSnake(test.Input); output != test.Expected {
			t.Errorf("Output %q not equal to expected %q, input=%s", output, test.Expected, test.Input)
		}
	}
}

func TestToPascal(t *testing.T) {
	var pascalConvertTests = []rustCaseConvertTest{
		{"foo_bar", "FooBar"},
		{"FooBar", "FooBar"},
		{"True", "True"},
		{"Self", "Self_"},
		{"self", "Self_"},
		{"crate", "Crate"},
		{"super", "Super"},
		{"yield", "Yield"},
		{"IAMPolicy", "IAMPolicy"},
		{"IAMPolicyRequest", "IAMPolicyRequest"},
		{"IAM", "Iam"},
	}
	for _, test := range pascalConvertTests {
		if output := toPascal(test.Input); output != test.Expected {
			t.Errorf("Output %q not equal to expected %q", output, test.Expected)
		}
	}
}

func TestToProstPascal(t *testing.T) {
	var tests = []rustCaseConvertTest{
		{"", ""},
		{"foo_bar", "FooBar"},
		{"FooBar", "FooBar"},
		{"True", "True"},
		{"Self", "Self_"},
		{"self", "Self_"},
		{"crate", "Crate"},
		{"super", "Super"},
		{"yield", "Yield"},
		{"IAMPolicy", "IamPolicy"},
		{"IAMPolicyRequest", "IamPolicyRequest"},
		{"IAM", "Iam"},
		{"VertexAISearch", "VertexAiSearch"},
		{"IPVersion", "IpVersion"},
		{"DNSConfig", "DnsConfig"},
		{"CVSSv3", "CvsSv3"},
		{"V2Beta1", "V2Beta1"},
		{"HTTP2Frame", "Http2Frame"},
		{"OAuth2Config", "OAuth2Config"},
		{"XMLHttpRequest", "XmlHttpRequest"},
		{"FIELD_NAME11", "FieldName11"},
		{"99BOTTLES", "_99bottles"},
	}
	for _, test := range tests {
		if output := toProstPascal(test.Input); output != test.Expected {
			t.Errorf("toProstPascal(%q) = %q, want %q", test.Input, output, test.Expected)
		}
	}
}

func TestToProstSnake(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
	}{
		{"", ""},
		{"FooBar", "foo_bar"},
		{"FooBarBAZ", "foo_bar_baz"},
		{"XMLHttpRequest", "xml_http_request"},
		{"While", "r#while"},
		{"Mod", "r#mod"},
		{"Gen", "r#gen"},
		{"Self", "self_"},
		{"self", "self_"},
		{"crate", "crate_"},
		{"super", "super_"},
		{"CVSSv3", "cvs_sv3"},
		{"V2Beta1", "v2_beta1"},
		{"HTTP2Frame", "http2_frame"},
		{"OAuth2Config", "o_auth2_config"},
		{"VertexAISearch", "vertex_ai_search"},
		{"FIELD_NAME11", "field_name11"},
		{"FieldTagE11", "field_tag_e11"},
		{"99BOTTLES", "_99bottles"},
		{"abc123def456", "abc123def456"},
		{"abc123DEF456", "abc123_def456"},
		{"abc123Def456", "abc123_def456"},
		{"abc123DEf456", "abc123_d_ef456"},
		{"ABC123def456", "abc123def456"},
		{"ABC123DEF456", "abc123def456"},
		{"ABC123Def456", "abc123_def456"},
		{"ABC123DEf456", "abc123d_ef456"},
		{"ABC123dEEf456FOO", "abc123d_e_ef456_foo"},
	} {
		t.Run(test.input, func(t *testing.T) {
			if got := toProstSnake(test.input); got != test.want {
				t.Errorf("toProstSnake(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestProstMessageModulePath(t *testing.T) {
	cvss := api.NewTestMessage("CVSSv3")
	vulnDetails := api.NewTestMessage("VulnerabilityDetails").WithMessages(cvss)
	vulnReport := api.NewTestMessage("VulnerabilityReport").WithMessages(vulnDetails)
	selfMsg := api.NewTestMessage("Self")
	modMsg := api.NewTestMessage("Mod").WithMessages(selfMsg)
	_ = api.NewTestAPI([]*api.Message{vulnReport, modMsg}, nil, nil)

	for _, test := range []struct {
		name string
		msg  *api.Message
		want string
	}{
		{"nil", nil, ""},
		{"top_level", vulnReport, "vulnerability_report"},
		{"nested", vulnDetails, "vulnerability_report::vulnerability_details"},
		{"nested_acronyms_and_digits", cvss, "vulnerability_report::vulnerability_details::cvs_sv3"},
		{"keywords", selfMsg, "r#mod::self_"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := prostMessageModulePath(test.msg); got != test.want {
				t.Errorf("prostMessageModulePath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFormatDocComments(t *testing.T) {
	input := `Some comments describing the thing.

The next line has some extra trailing whitespace:` + "   " + `

We want to respect whitespace at the beginning, because it important in Markdown:

- A thing
  - A nested thing
- The next thing

Now for some fun with block quotes

` + "```" + `
Maybe they wanted to show some JSON:
{
  "foo": "bar"
}
` + "```"

	want := []string{
		"/// Some comments describing the thing.",
		"///",
		"/// The next line has some extra trailing whitespace:",
		"///",
		"/// We want to respect whitespace at the beginning, because it important in Markdown:",
		"///",
		"/// - A thing",
		"///   - A nested thing",
		"/// - The next thing",
		"///",
		"/// Now for some fun with block quotes",
		"///",
		"/// ```norust",
		"/// Maybe they wanted to show some JSON:",
		"/// {",
		`///   "foo": "bar"`,
		"/// }",
		"/// ```",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := &codec{}
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsBullets(t *testing.T) {
	input := `In this example, in proto field could take one of the following values:

* full_name for a violation in the full_name value
* email_addresses[1].email for a violation in the email field of the
  first email_addresses message
* email_addresses[3].type[2] for a violation in the second type
  value in the third email_addresses message.)`
	want := []string{
		"/// In this example, in proto field could take one of the following values:",
		"///",
		"/// * full_name for a violation in the full_name value",
		"/// * email_addresses[1].email for a violation in the email field of the",
		"///   first email_addresses message",
		"/// * email_addresses[3].type[2] for a violation in the second type",
		"///   value in the third email_addresses message.)",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := createRustCodec()
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsNumbers(t *testing.T) {
	input := `Numbered lists are different:

1.   A simple list item
2.   A number list item
     continued in the next line
3.   A second list item

     with a second paragraph
4.   A third list item

     also with a second paragraph

	 * And some nested list items
	 * and some more
	   even split ones
	 * and more
5.   A fourth list item
    with some bad indentation
`
	want := []string{
		"/// Numbered lists are different:",
		"///",
		"/// 1. A simple list item",
		"///",
		"/// 1. A number list item",
		"///    continued in the next line",
		"///",
		"/// 1. A second list item",
		"///",
		"///    with a second paragraph",
		"///",
		"/// 1. A third list item",
		"///",
		"///    also with a second paragraph",
		"///",
		"///    * And some nested list items",
		"///    * and some more",
		"///      even split ones",
		"///    * and more",
		"/// 1. A fourth list item",
		"///    with some bad indentation",
		"///",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := createRustCodec()
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsImplicitBlockQuote(t *testing.T) {
	input := `
Blockquotes come in many forms. They can start with a leading '> ', as in:

> Block quote style 1
> Continues 1 - style 1
> Continues 2 - style 1
> Continues 3 - style 1

They can start with 3 spaces and then '> ', as in:

   > Block quote style 2
   > Continues 1 - style 2
   > Continues 2 - style 2
   > Continues 3 - style 2

Or they can start with just 4 spaces:

    Block quote style 3
    Continues 1 - style 3
    Continues 2 - style 3
    Continues 3 - style 3

Note that four spaces and a leading '> ' makes the '> ' prefix part of the
block:

    > Block quote with arrow.
    > Continues 1 - with arrow
    > Continues 2 - with arrow
    Continues 3 - with arrow

`

	want := []string{
		"/// Blockquotes come in many forms. They can start with a leading '> ', as in:",
		"///",
		"/// Block quote style 1",
		"/// Continues 1 - style 1",
		"/// Continues 2 - style 1",
		"/// Continues 3 - style 1",
		"///",
		"/// They can start with 3 spaces and then '> ', as in:",
		"///",
		"/// Block quote style 2",
		"/// Continues 1 - style 2",
		"/// Continues 2 - style 2",
		"/// Continues 3 - style 2",
		"///",
		"/// Or they can start with just 4 spaces:",
		"///",
		"/// ```norust",
		"/// Block quote style 3",
		"/// Continues 1 - style 3",
		"/// Continues 2 - style 3",
		"/// Continues 3 - style 3",
		"/// ```",
		"///",
		"/// Note that four spaces and a leading '> ' makes the '> ' prefix part of the",
		"/// block:",
		"///",
		"/// ```norust",
		"/// > Block quote with arrow.",
		"/// > Continues 1 - with arrow",
		"/// > Continues 2 - with arrow",
		"/// Continues 3 - with arrow",
		"/// ```",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := &codec{}
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsImplicitBlockQuoteClosing(t *testing.T) {
	input := `Blockquotes can appear at the end of the comment:

    they should have a closing element.`

	want := []string{
		"/// Blockquotes can appear at the end of the comment:",
		"///",
		"/// ```norust",
		"/// they should have a closing element.",
		"/// ```",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := &codec{}
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsLinkDefinitions(t *testing.T) {
	input := `Link definitions should be added when collapsed links are used.
For example, [google][].
Second [example][].
[Third] example.
[google]: https://www.google.com
[example]: https://www.example.com
[Third]: https://www.third.com`

	want := []string{
		"/// Link definitions should be added when collapsed links are used.",
		"/// For example, [google][].",
		"/// Second [example][].",
		"/// [Third] example.",
		"/// [google]: https://www.google.com",
		"/// [example]: https://www.example.com",
		"/// [Third]: https://www.third.com",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := &codec{}
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsCrossLinks(t *testing.T) {
	input := `
[Any][google.protobuf.Any]
[Message][test.v1.SomeMessage]
[Enum][test.v1.SomeMessage.SomeEnum]
[Message][test.v1.SomeMessage] repeated
[Service][test.v1.SomeService] [field][test.v1.SomeMessage.field]
[oneof group][test.v1.SomeMessage.result]
[oneof field][test.v1.SomeMessage.error]
[unmangled field][test.v1.SomeMessage.type] - normally r#type, but not in links
[SomeMessage.error][test.v1.SomeMessage.error]
[ExternalMessage][google.iam.v1.SetIamPolicyRequest]
[ExternalService][google.iam.v1.IAMPolicy]
[ENUM_VALUE][test.v1.SomeMessage.SomeEnum.ENUM_VALUE]
[SomeService.CreateFoo][test.v1.SomeService.CreateFoo]
[SomeService.CreateBar][test.v1.SomeService.CreateBar]
[a method][test.v1.YELL.CreateThing]
[the service name][test.v1.YELL]
[renamed service][test.v1.RenamedService]
[method of renamed service][test.v1.RenamedService.CreateFoo]
[renamed field][test.v1.SomeMessage.renamed]
`
	want := []string{
		"/// [Any][google.protobuf.Any]",
		"/// [Message][test.v1.SomeMessage]",
		"/// [Enum][test.v1.SomeMessage.SomeEnum]",
		"/// [Message][test.v1.SomeMessage] repeated",
		"/// [Service][test.v1.SomeService] [field][test.v1.SomeMessage.field]", // multiple links on one line
		"/// [oneof group][test.v1.SomeMessage.result]",
		"/// [oneof field][test.v1.SomeMessage.error]",
		"/// [unmangled field][test.v1.SomeMessage.type] - normally r#type, but not in links",
		"/// [SomeMessage.error][test.v1.SomeMessage.error]",
		"/// [ExternalMessage][google.iam.v1.SetIamPolicyRequest]",
		"/// [ExternalService][google.iam.v1.IAMPolicy]",
		"/// [ENUM_VALUE][test.v1.SomeMessage.SomeEnum.ENUM_VALUE]",
		"/// [SomeService.CreateFoo][test.v1.SomeService.CreateFoo]",
		"/// [SomeService.CreateBar][test.v1.SomeService.CreateBar]",
		"/// [a method][test.v1.YELL.CreateThing]",
		"/// [the service name][test.v1.YELL]",
		"/// [renamed service][test.v1.RenamedService]",
		"/// [method of renamed service][test.v1.RenamedService.CreateFoo]",
		"/// [renamed field][test.v1.SomeMessage.renamed]",
		"///",
		"/// [google.iam.v1.IAMPolicy]: iam_v1::client::IAMPolicy",
		"/// [google.iam.v1.SetIamPolicyRequest]: iam_v1::model::SetIamPolicyRequest",
		"/// [google.protobuf.Any]: wkt::Any",
		"/// [test.v1.RenamedService]: crate::client::NewName",
		"/// [test.v1.RenamedService.CreateFoo]: crate::client::NewName::create_foo",
		"/// [test.v1.SomeMessage]: crate::model::SomeMessage",
		"/// [test.v1.SomeMessage.SomeEnum]: crate::model::some_message::SomeEnum",
		"/// [test.v1.SomeMessage.SomeEnum.ENUM_VALUE]: crate::model::some_message::SomeEnum::EnumValue",
		"/// [test.v1.SomeMessage.error]: crate::model::SomeMessage::result",
		"/// [test.v1.SomeMessage.field]: crate::model::SomeMessage::field",
		"/// [test.v1.SomeMessage.renamed]: crate::model::SomeMessage::custom_renamed",
		"/// [test.v1.SomeMessage.result]: crate::model::SomeMessage::result",
		"/// [test.v1.SomeMessage.type]: crate::model::SomeMessage::type",
		"/// [test.v1.SomeService]: crate::client::SomeService",
		// Skipped because the method is skipped
		// "/// [test.v1.SomeService.CreateBar]: crate::client::SomeService::create_bar",
		"/// [test.v1.SomeService.CreateFoo]: crate::client::SomeService::create_foo",
		// Services named with all uppercase have a different mapping.
		"/// [test.v1.YELL]: crate::client::Yell",
		"/// [test.v1.YELL.CreateThing]: crate::client::Yell::create_thing",
	}

	wkt := &packagez{
		name:        "wkt",
		packageName: "google-cloud-wkt",
	}
	iam := &packagez{
		name:        "iam_v1",
		packageName: "gcp-sdk-iam-v1",
	}
	c := &codec{
		modulePath: "crate::model",
		packageMapping: map[string]*packagez{
			"google.protobuf": wkt,
			"google.iam.v1":   iam,
		},
		nameOverrides: map[string]string{
			".test.v1.RenamedService":      "NewName",
			".test.v1.SomeMessage.renamed": "custom_renamed",
		},
	}

	// To test the mappings we need a fairly complex model.API instance. Create it
	// in a separate function to make this more readable.
	model := makeApiForRustFormatDocCommentsCrossLinks()

	got, err := c.formatDocComments(input, "test-only-ID", model, []string{"test.v1"})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsRelativeCrossLinks(t *testing.T) {
	input := `
[relative link to service][SomeService]
[relative link to method][SomeService.CreateFoo]
[relative link to message][SomeMessage]
[relative link to message field][SomeMessage.field]
[relative link to message oneof group][SomeMessage.result]
[relative link to message oneof field][SomeMessage.error]
[relative link to unmangled field][SomeMessage.type]
[relative link to enum][SomeMessage.SomeEnum]
[relative link to enum value][SomeMessage.SomeEnum.ENUM_VALUE]
`
	want := []string{
		"/// [relative link to service][SomeService]",
		"/// [relative link to method][SomeService.CreateFoo]",
		"/// [relative link to message][SomeMessage]",
		"/// [relative link to message field][SomeMessage.field]",
		"/// [relative link to message oneof group][SomeMessage.result]",
		"/// [relative link to message oneof field][SomeMessage.error]",
		"/// [relative link to unmangled field][SomeMessage.type]",
		"/// [relative link to enum][SomeMessage.SomeEnum]",
		"/// [relative link to enum value][SomeMessage.SomeEnum.ENUM_VALUE]",
		"///",
		"/// [SomeMessage]: crate::model::SomeMessage",
		"/// [SomeMessage.SomeEnum]: crate::model::some_message::SomeEnum",
		"/// [SomeMessage.SomeEnum.ENUM_VALUE]: crate::model::some_message::SomeEnum::EnumValue",
		"/// [SomeMessage.error]: crate::model::SomeMessage::result",
		"/// [SomeMessage.field]: crate::model::SomeMessage::field",
		"/// [SomeMessage.result]: crate::model::SomeMessage::result",
		"/// [SomeMessage.type]: crate::model::SomeMessage::type",
		"/// [SomeService]: crate::client::SomeService",
		"/// [SomeService.CreateFoo]: crate::client::SomeService::create_foo",
	}
	wkt := &packagez{
		name:        "wkt",
		packageName: "google-cloud-wkt",
	}
	iam := &packagez{
		name:        "iam_v1",
		packageName: "gcp-sdk-iam-v1",
	}
	c := &codec{
		modulePath: "crate::model",
		packageMapping: map[string]*packagez{
			"google.protobuf": wkt,
			"google.iam.v1":   iam,
		},
	}

	// To test the mappings we need a fairly complex model.API instance. Create it
	// in a separate function to make this more readable.
	model := makeApiForRustFormatDocCommentsCrossLinks()

	got, err := c.formatDocComments(input, "test-only-ID", model, []string{"test.v1"})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsSkippedMethodsAndServices(t *testing.T) {
	input := `
[CreateFoo][test.v1.SomeService.CreateFoo]
[SkippedMethod][test.v1.SomeService.SkippedMethod]
[SkippedService][test.v1.SkippedService]
[SkippedServiceMethod][test.v1.SkippedService.SomeMethod]
`
	want := []string{
		"/// [CreateFoo][test.v1.SomeService.CreateFoo]",
		"/// [SkippedMethod][test.v1.SomeService.SkippedMethod]",
		"/// [SkippedService][test.v1.SkippedService]",
		"/// [SkippedServiceMethod][test.v1.SkippedService.SomeMethod]",
		"///",
		"/// [test.v1.SomeService.CreateFoo]: crate::client::SomeService::create_foo",
	}

	createFoo := api.NewTestMethod("CreateFoo").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("foo").
			Build())
	someService := api.NewTestService("SomeService").
		WithPackage("test.v1").
		WithMethods(createFoo)
	skippedMethod := api.NewTestMethod("SkippedMethod").
		WithID(fmt.Sprintf("%s.SkippedMethod", someService.ID())).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("skipped").
			Build()).
		WithService(someService)

	skippedServiceMethod := api.NewTestMethod("SomeMethod").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("bar").
			Build())
	skippedService := api.NewTestService("SkippedService").
		WithPackage("test.v1").
		WithMethods(skippedServiceMethod)

	// Model has someService in model.Services, but skippedService is omitted from model.Services
	model := api.NewTestAPI(nil, nil, []*api.Service{someService})
	model.AddMethod(skippedMethod)
	model.AddMethod(skippedServiceMethod)
	model.AddService(skippedService)

	c := &codec{
		modulePath: "crate::model",
	}

	got, err := c.formatDocComments(input, "test-only-ID", model, []string{"test.v1"})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsSetextHeadings(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "simple",
			input: `blah

-
  a fragmented list item
   -
     another fragmented list item`,
			want: `/// blah
///
/// - a fragmented list item
///   - another fragmented list item`,
		},
		{

			name:  "repro-4019",
			input: "Represents a collection of network endpoints.\n\nA network endpoint group (NEG) defines how a set of endpoints should be\nreached, whether they are reachable, and where they are located.\nFor more information about using NEGs for different use cases, seeNetwork endpoint groups overview.\n\nNote: Use the following APIs to manage network endpoint groups:\n   \n   - \n   To manage NEGs with zonal scope (such as zonal NEGs, hybrid connectivity\n   NEGs): zonal\n   API\n   - \n   To manage NEGs with regional scope (such as regional internet NEGs,\n   serverless NEGs, Private Service Connect NEGs): regional\n   API\n   - \n   To manage NEGs with global scope (such as global internet NEGs):global\n   API",
			want: `/// Represents a collection of network endpoints.
///
/// A network endpoint group (NEG) defines how a set of endpoints should be
/// reached, whether they are reachable, and where they are located.
/// For more information about using NEGs for different use cases, seeNetwork endpoint groups overview.
///
/// Note: Use the following APIs to manage network endpoint groups:
///
/// - To manage NEGs with zonal scope (such as zonal NEGs, hybrid connectivity
///   NEGs): zonal
///   API
/// - To manage NEGs with regional scope (such as regional internet NEGs,
///   serverless NEGs, Private Service Connect NEGs): regional
///   API
/// - To manage NEGs with global scope (such as global internet NEGs):global
///   API`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := api.NewTestAPI(
				[]*api.Message{}, []*api.Enum{},
				[]*api.Service{})
			err := api.CrossReference(model)
			if err != nil {
				t.Fatal(err)
			}
			codec := newTestCodec(t, libconfig.SpecProtobuf, "", map[string]string{})

			comments, err := codec.formatDocComments(test.input, "test-only-ID", model, []string{})
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(comments, "\n")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatDocCommentsImpliedCrossLinks(t *testing.T) {
	input := `
implied service reference [SomeService][]
implied method reference [SomeService.CreateFoo][]
implied message reference [SomeMessage][]
implied message field reference [SomeMessage.field][]
implied message oneof group reference [SomeMessage.result][]
implied message oneof field reference [SomeMessage.error][]
implied message unmangled field reference [SomeMessage.type][]
implied enum reference [SomeMessage.SomeEnum][]
implied enum value reference [SomeMessage.SomeEnum.ENUM_VALUE][]
`
	want := []string{
		"/// implied service reference [SomeService][]",
		"/// implied method reference [SomeService.CreateFoo][]",
		"/// implied message reference [SomeMessage][]",
		"/// implied message field reference [SomeMessage.field][]",
		"/// implied message oneof group reference [SomeMessage.result][]",
		"/// implied message oneof field reference [SomeMessage.error][]",
		"/// implied message unmangled field reference [SomeMessage.type][]",
		"/// implied enum reference [SomeMessage.SomeEnum][]",
		"/// implied enum value reference [SomeMessage.SomeEnum.ENUM_VALUE][]",
		"///",
		"/// [SomeMessage]: crate::model::SomeMessage",
		"/// [SomeMessage.SomeEnum]: crate::model::some_message::SomeEnum",
		"/// [SomeMessage.SomeEnum.ENUM_VALUE]: crate::model::some_message::SomeEnum::EnumValue",
		"/// [SomeMessage.error]: crate::model::SomeMessage::result",
		"/// [SomeMessage.field]: crate::model::SomeMessage::field",
		"/// [SomeMessage.result]: crate::model::SomeMessage::result",
		"/// [SomeMessage.type]: crate::model::SomeMessage::type",
		"/// [SomeService]: crate::client::SomeService",
		"/// [SomeService.CreateFoo]: crate::client::SomeService::create_foo",
	}
	wkt := &packagez{
		name:        "wkt",
		packageName: "google-cloud-wkt",
	}
	iam := &packagez{
		name:        "iam_v1",
		packageName: "gcp-sdk-iam-v1",
	}
	c := &codec{
		modulePath: "crate::model",
		packageMapping: map[string]*packagez{
			"google.protobuf": wkt,
			"google.iam.v1":   iam,
		},
	}

	// To test the mappings we need a fairly complex model.API instance. Create it
	// in a separate function to make this more readable.
	model := makeApiForRustFormatDocCommentsCrossLinks()

	got, err := c.formatDocComments(input, "test-only-ID", model, []string{"test.v1.Message", "test.v1"})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatDocCommentsHTMLTags(t *testing.T) {
	input := `Placeholders placed between angled brackets should be escaped.
	For example, example:<ip address> and another example:<second
	placeholder>.
	Third example: projects/<project>/secrets/<secret>
	Urls remain unchanged <https://www.example.com>
	Hyperlinks <a href=https://www.hyperlink.com>hyperlinked content</a>` + `
	HTML tags within code spans remain unchanged secret ` + "`" + `secrets/<secret>` + "`" + `
	Multiline hyperlinks should not be escaped <a
	href=https://en.wikipedia.org/wiki/Shebang_(Unix) class="external">shebang lines</a>.
	Multiline placeholders should be escaped <a
	placeholder>`

	want := []string{
		"/// Placeholders placed between angled brackets should be escaped.",
		"/// For example, example:\\<ip address\\> and another example:\\<second",
		"/// placeholder\\>.",
		"/// Third example: projects/\\<project\\>/secrets/\\<secret\\>",
		"/// Urls remain unchanged <https://www.example.com>",
		"/// Hyperlinks <a href=https://www.hyperlink.com>hyperlinked content</a>",
		"/// HTML tags within code spans remain unchanged secret `secrets/<secret>`",
		"/// Multiline hyperlinks should not be escaped <a",
		"/// href=https://en.wikipedia.org/wiki/Shebang_(Unix) class=\"external\">shebang lines</a>.",
		"/// Multiline placeholders should be escaped \\<a",
		"/// placeholder\\>",
	}

	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	c := &codec{}
	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func makeApiForRustFormatDocCommentsCrossLinks() *api.API {
	someEnum := api.NewTestEnum("SomeEnum").
		WithValues(api.NewTestEnumValue("ENUM_VALUE", 0))

	response := api.NewTestField("response").WithType(api.TypezString)
	errorz := api.NewTestField("error").WithType(api.TypezString)
	typez := api.NewTestField("type").WithType(api.TypezString)
	renamed := api.NewTestField("renamed").WithType(api.TypezString)

	resultOneOf := api.NewTestOneOf("result").WithFields(response, errorz)

	someMessage := api.NewTestMessage("SomeMessage").
		WithPackage("test.v1").
		WithEnums(someEnum).
		WithFields(
			api.NewTestField("unused").WithType(api.TypezString),
			api.NewTestField("field").WithType(api.TypezString),
			typez,
			renamed,
		).
		WithOneOfs(resultOneOf)

	createFoo := api.NewTestMethod("CreateFoo").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("foo").
			Build())
	createBar := api.NewTestMethod("CreateBar").WithPathInfo(nil)
	someService := api.NewTestService("SomeService").
		WithPackage("test.v1").
		WithMethods(createFoo, createBar)

	renamedCreateFoo := api.NewTestMethod("CreateFoo").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("foo").
			Build())
	renamedService := api.NewTestService("RenamedService").
		WithPackage("test.v1").
		WithMethods(renamedCreateFoo)

	yellCreateThing := api.NewTestMethod("CreateThing").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithLiteral("thing").
			Build())
	yellyService := api.NewTestService("YELL").
		WithPackage("test.v1").
		WithMethods(yellCreateThing)

	a := api.NewTestAPI(
		[]*api.Message{someMessage},
		nil,
		[]*api.Service{someService, renamedService, yellyService})
	a.AddMessage(api.NewTestMessage("SetIamPolicyRequest").WithPackage("google.iam.v1"))
	a.AddService(api.NewTestService("IAMPolicy").WithPackage("google.iam.v1"))
	return a
}

func TestFormatDocCommentsUrls(t *testing.T) {
	input := `
blah blah https://cloud.google.com foo bar
[link](https://example1.com)
<https://example2.com>
<https://example3.com>.
https://example4.com.
https://example5.com https://cloud.google.com something else.
[link definition]: https://example6.com/
not a definition: https://example7.com/
Quoted URL: "https://example8.com"
Trailing Slash https://example9.com/
http://www.unicode.org/cldr/charts/30/supplemental/territory_information.html
http://www.unicode.org/reports/tr35/#Unicode_locale_identifier.
https://cloud.google.com/apis/design/design_patterns#integer_types
https://cloud.google.com/apis/design/design_patterns#integer_types.
Hyperlink: <a href="https://hyperlink.com">Content</a>
URL at end of line: https://example10.com
Truncated link: [text](https://example11.com`
	want := []string{
		"/// blah blah <https://cloud.google.com> foo bar",
		"/// [link](https://example1.com)",
		"/// <https://example2.com>",
		"/// <https://example3.com>.",
		"/// <https://example4.com>.",
		"/// <https://example5.com> <https://cloud.google.com> something else.",
		"/// [link definition]: https://example6.com/",
		"/// not a definition: <https://example7.com/>",
		"/// Quoted URL: `https://example8.com`",
		"/// Trailing Slash <https://example9.com/>",
		"/// <http://www.unicode.org/cldr/charts/30/supplemental/territory_information.html>",
		"/// <http://www.unicode.org/reports/tr35/#Unicode_locale_identifier>.",
		"/// <https://cloud.google.com/apis/design/design_patterns#integer_types>",
		"/// <https://cloud.google.com/apis/design/design_patterns#integer_types>.",
		"/// Hyperlink: <a href=\"https://hyperlink.com\">Content</a>",
		"/// URL at end of line: <https://example10.com>",
		"/// Truncated link: [text](https://example11.com",
	}

	wkt := &packagez{
		name:        "wkt",
		packageName: "google-cloud-wkt",
	}
	iam := &packagez{
		name:        "iam_v1",
		packageName: "gcp-sdk-iam-v1",
	}
	c := &codec{
		modulePath: "model",
		packageMapping: map[string]*packagez{
			"google.protobuf": wkt,
			"google.iam.v1":   iam,
		},
	}

	// To test the mappings we need a fairly complex model.API instance. Create it
	// in a separate function to make this more readable.
	model := makeApiForRustFormatDocCommentsCrossLinks()

	got, err := c.formatDocComments(input, "test-only-ID", model, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestRustPackageName(t *testing.T) {
	wkt := &packagez{
		name:        "wkt",
		packageName: "google-cloud-wkt",
	}
	iam := &packagez{
		name:        "iam_v1",
		packageName: "google-cloud-iam-v1",
	}
	longRunning := &packagez{
		name:        "google-cloud-longrunning",
		packageName: "google-cloud-longrunning",
	}
	c := &codec{
		modulePath: "crate::model",
		packageMapping: map[string]*packagez{
			"google.protobuf":          wkt,
			"google.cloud.iam.v1":      iam,
			"google.cloud.longrunning": longRunning,
		},
	}

	for _, test := range []struct {
		input string
		want  string
	}{
		{"google.protobuf", "wkt"},
		{"google.cloud.iam.v1", "iam_v1::model"},
		{"google.cloud.longrunning", "google_cloud_longrunning::model"},
		{"google.test.v7", "crate::model"},
	} {
		t.Run(test.input, func(t *testing.T) {
			// Use "google.test.v7" as an external package.
			got, err := c.modelModule(test.input, "google.test.v7")
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("modelModule() = %q, want =%q", got, test.want)
			}
		})
	}
}

func TestMessageNames(t *testing.T) {
	r := sample.Replication()
	a := sample.Automatic()
	model := api.NewTestAPI([]*api.Message{r, a}, nil, nil)

	c := createRustCodec()
	for _, test := range []struct {
		m    *api.Message
		want string
	}{
		{
			m:    r,
			want: "crate::model::Replication",
		},
		{
			m:    a,
			want: "crate::model::replication::Automatic",
		},
	} {
		t.Run(test.want, func(t *testing.T) {
			got, err := c.fullyQualifiedMessageName(test.m, model.PackageName)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("mismatched message name, got=%q, want=%q", got, test.want)
			}
		})
	}
}

func TestEnumNames(t *testing.T) {
	automatic := api.NewTestMessage("Automatic")
	parent := api.NewTestMessage("SecretVersion").
		WithFields(
			api.NewTestField("automatic").
				WithMessageType(automatic).
				WithOptional(),
		)
	nested := api.NewTestEnum("State").WithParent(parent)
	nonNested := api.NewTestEnum("Code")

	model := api.NewTestAPI([]*api.Message{parent}, []*api.Enum{nested, nonNested}, nil)
	c := createRustCodec()
	for _, test := range []struct {
		enum                 *api.Enum
		wantEnum, wantFQEnum string
	}{
		{nested, "State", "crate::model::secret_version::State"},
		{nonNested, "Code", "crate::model::Code"},
	} {
		if got := enumName(test.enum); got != test.wantEnum {
			t.Errorf("enumName(%q) = %q; want = %s", test.enum.Name(), got, test.wantEnum)
		}
		got, err := c.fullyQualifiedEnumName(test.enum, model.PackageName)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.wantFQEnum {
			t.Errorf("fullyQualifiedEnumName(%q) = %q; want = %s", test.enum.Name(), got, test.wantFQEnum)
		}
	}
}

func TestEnumValueVariantName(t *testing.T) {
	testEnum := api.NewTestEnum("EnumName").
		WithValues(
			api.NewTestEnumValue("ENUM_NAME_UNSPECIFIED", 0),
			api.NewTestEnumValue("ENUM_NAME_1", 2),
			api.NewTestEnumValue("ENUM_NAME_A", 3),
			api.NewTestEnumValue("ENUM_NAME_PARTIAL", 4),
			api.NewTestEnumValue("ENUM_NAME_GREEN", 5),
		)

	networkingEnum := api.NewTestEnum("InstancePrivateIpv6GoogleAccess").
		WithValues(
			api.NewTestEnumValue("INSTANCE_PRIVATE_IPV6_GOOGLE_ACCESS_UNSPECIFIED", 0),
			api.NewTestEnumValue("INHERIT_FROM_SUBNETWORK", 1),
		)

	validationEnum := api.NewTestEnum("Utf8Validation").
		WithValues(
			api.NewTestEnumValue("UTF8_VALIDATION_UNKNOWN", 0),
			api.NewTestEnumValue("VERIFY", 1),
		)

	var got []string
	for _, value := range testEnum.Values() {
		got = append(got, enumValueVariantName(value))
	}
	want := []string{"Unspecified", "EnumName1", "A", "Partial", "Green"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = []string{}
	for _, value := range networkingEnum.Values() {
		got = append(got, enumValueVariantName(value))
	}
	want = []string{"Unspecified", "InheritFromSubnetwork"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	got = []string{}
	for _, value := range validationEnum.Values() {
		got = append(got, enumValueVariantName(value))
	}
	want = []string{"Unknown", "Verify"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestPathFmt(t *testing.T) {
	for _, test := range []struct {
		want     string
		template *api.PathTemplate
	}{
		{
			"/v1/fixed",
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithLiteral("fixed").
				Build(),
		},
		{
			"/v1/{}",
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariableNamed("parent").
				Build(),
		},
		{
			"/v1/{}",
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariable(api.NewPathVariableBuilder("parent").
					WithLiteral("projects").
					WithMatch().
					WithLiteral("locations").
					WithMatch().
					Build()).
				Build(),
		},
		{
			"/v1/{}:action",
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithVariableNamed("parent").
				WithVerb("action").
				Build(),
		},
		{
			"/v1/projects/{}/locations/{}/secrets/{}:action",
			api.NewPathTemplateBuilder().
				WithLiteral("v1").
				WithLiteral("projects").
				WithVariableNamed("project").
				WithLiteral("locations").
				WithVariableNamed("location").
				WithLiteral("secrets").
				WithVariableNamed("secret").
				WithVerb("action").
				Build(),
		},
	} {
		got := httpPathFmt(test.template)
		if test.want != got {
			t.Errorf("mismatched path fmt for %v\nwant=%s\n got=%s", test.template, test.want, got)
		}
	}

}

func TestBodyAccessor(t *testing.T) {
	for _, test := range []struct {
		bodyFieldPath string
		want          string
	}{
		{"*", "Some(req)"},
		{"field", "req.field"},
		{"", "None::<gaxi::http::NoBody>"},
	} {
		method := api.NewTestMethod("DoFoo").WithBodyFieldPath(test.bodyFieldPath)
		got := bodyAccessor(method)
		if test.want != got {
			t.Errorf("incorrect body, for BodyFieldPath=%s\nwant=%s\n got=%s", test.bodyFieldPath, test.want, got)
		}
	}
}

func TestParseOptionsGenerateSetterSamples(t *testing.T) {
	options := map[string]string{
		"generate-setter-samples": "true",
	}
	got, err := newCodec("", options)
	if err != nil {
		t.Fatal(err)
	}
	if !got.generateSetterSamples {
		t.Errorf("generateSetterSamples should be true")
	}
}

func TestParseOptionsGenerateRpcSamples(t *testing.T) {
	options := map[string]string{
		"generate-rpc-samples": "true",
	}
	got, err := newCodec("", options)
	if err != nil {
		t.Fatal(err)
	}
	if !got.generateRpcSamples {
		t.Errorf("generateRpcSamples should be true")
	}
}

func TestGenerateMethod_Streaming(t *testing.T) {
	for _, test := range []struct {
		name                    string
		includeGrpcOnlyMethods  bool
		includeStreamingMethods bool
		method                  *api.Method
		want                    bool
	}{
		{
			name:   "skips client-side streaming by default",
			method: api.NewTestMethod("ClientStreaming").WithClientSideStreaming(),
			want:   false,
		},
		{
			name:                    "includes client-side streaming when includeStreamingMethods is enabled",
			includeStreamingMethods: true,
			method:                  api.NewTestMethod("ClientStreaming").WithClientSideStreaming(),
			want:                    true,
		},
		{
			name:                   "includes client-side streaming when includeGrpcOnlyMethods is enabled",
			includeGrpcOnlyMethods: true,
			method:                 api.NewTestMethod("ClientStreaming").WithClientSideStreaming(),
			want:                   true,
		},
		{
			name:   "includes server-side streaming by default",
			method: api.NewTestMethod("ServerStreaming").WithServerSideStreaming(),
			want:   true,
		},
		{
			name:   "includes bidirectional streaming by default",
			method: api.NewTestMethod("BidiStreaming").WithBidiStreaming(),
			want:   true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := &codec{
				includeGrpcOnlyMethods:  test.includeGrpcOnlyMethods,
				includeStreamingMethods: test.includeStreamingMethods,
			}
			if got := c.generateMethod(test.method); got != test.want {
				t.Errorf("generateMethod() = %v, want %v", got, test.want)
			}
		})
	}
}
