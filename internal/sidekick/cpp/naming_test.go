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

package cpp

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestCamelCaseToSnakeCase(t *testing.T) {
	for _, test := range []struct {
		name     string
		input    string
		acronyms []string
		want     string
	}{
		{name: "trailing single cap", input: "FooBarB", want: "foo_bar_b"},
		{name: "pascal case", input: "FooBarBaz", want: "foo_bar_baz"},
		{name: "camel case", input: "fooBarBaz", want: "foo_bar_baz"},
		{name: "short trailing word", input: "fooBarAb", want: "foo_bar_ab"},
		{name: "trailing acronym", input: "fooBarBAAAAA", want: "foo_bar_baaaaa"},
		{name: "existing underscore", input: "foo_BarB", want: "foo_bar_b"},
		{name: "version", input: "v1", want: "v1"},
		{name: "empty", input: "", want: ""},
		{name: "space", input: " ", want: " "},
		{name: "single upper", input: "A", want: "a"},
		{name: "two chars", input: "aB", want: "a_b"},
		{name: "digits", input: "Foo123", want: "foo123"},
		{name: "digit before upper", input: "CloudV2Admin", want: "cloud_v2_admin"},
		{name: "bigquery default", input: "BigQueryRead", want: "big_query_read"},
		{name: "bigquery acronym", input: "BigQueryRead", acronyms: []string{"BigQuery"}, want: "bigquery_read"},
		{name: "leading acronym", input: "IAMPolicy", want: "iam_policy"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := camelCaseToSnakeCase(test.input, test.acronyms...)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServiceNameToFilePath(t *testing.T) {
	for _, test := range []struct {
		name     string
		input    string
		acronyms []string
		want     string
	}{
		{
			name:  "trailing Service in last component",
			input: "google.spanner.admin.database.v1.DatabaseAdminService",
			want:  "google/spanner/admin/database/v1/database_admin",
		},
		{
			name:  "no trailing Service in last component",
			input: "google.spanner.admin.database.v1.DatabaseAdmin",
			want:  "google/spanner/admin/database/v1/database_admin",
		},
		{
			name:  "trailing Service in intermediate component preserved",
			input: "google.spanner.admin.databaseService.v1.DatabaseAdminService",
			want:  "google/spanner/admin/database_service/v1/database_admin",
		},
		{
			name:  "preserves literal Service name",
			input: "Service",
			want:  "service",
		},
		{
			name:  "bigquery default",
			input: "BigQueryReadService",
			want:  "big_query_read",
		},
		{
			name:     "bigquery acronym",
			input:    "BigQueryReadService",
			acronyms: []string{"BigQuery"},
			want:     "bigquery_read",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := serviceNameToFilePath(test.input, test.acronyms...)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatHeaderIncludeGuard(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "standard client header",
			input: "google/cloud/secretmanager/v1/secret_manager_client.h",
			want:  "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H",
		},
		{
			name:  "golden internal header",
			input: "generator/integration_tests/golden/v1/internal/golden_kitchen_sink_stub.h",
			want:  "GOOGLE_CLOUD_CPP_GENERATOR_INTEGRATION_TESTS_GOLDEN_V1_INTERNAL_GOLDEN_KITCHEN_SINK_STUB_H",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatHeaderIncludeGuard(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildNamespaces(t *testing.T) {
	for _, test := range []struct {
		name          string
		productPath   string
		namespaceRoot string
		want          cppNamespaces
		wantInternal  string
		wantMocks     string
	}{
		{
			name:        "top-level google/cloud library",
			productPath: "google/cloud/test",
			want: cppNamespaces{
				Public:       "test",
				OptionsGroup: "google-cloud-test-options",
			},
			wantInternal: "test_internal",
			wantMocks:    "test_mocks",
		},
		{
			name:        "trailing slash ignored",
			productPath: "google/cloud/test/",
			want: cppNamespaces{
				Public:       "test",
				OptionsGroup: "google-cloud-test-options",
			},
			wantInternal: "test_internal",
			wantMocks:    "test_mocks",
		},
		{
			name:        "versioned google/cloud library",
			productPath: "google/cloud/test/v1",
			want: cppNamespaces{
				Public:       "test_v1",
				OptionsGroup: "google-cloud-test-options",
			},
			wantInternal: "test_v1_internal",
			wantMocks:    "test_v1_mocks",
		},
		{
			name:        "nested google/cloud library",
			productPath: "google/cloud/test/foo/v1/",
			want: cppNamespaces{
				Public:       "test_foo_v1",
				OptionsGroup: "google-cloud-test-options",
			},
			wantInternal: "test_foo_v1_internal",
			wantMocks:    "test_foo_v1_mocks",
		},
		{
			name:          "custom namespace root top-level",
			productPath:   "blah/golden",
			namespaceRoot: "blah",
			want: cppNamespaces{
				Public:       "golden",
				OptionsGroup: "blah-golden-options",
			},
			wantInternal: "golden_internal",
			wantMocks:    "golden_mocks",
		},
		{
			name:          "custom namespace root versioned",
			productPath:   "generator/integration_tests/golden/v1",
			namespaceRoot: "generator/integration_tests",
			want: cppNamespaces{
				Public:       "golden_v1",
				OptionsGroup: "generator-integration_tests-golden-options",
			},
			wantInternal: "golden_v1_internal",
			wantMocks:    "golden_v1_mocks",
		},
		{
			name:          "custom namespace root with trailing slash",
			productPath:   "custom/tests/demo/v2",
			namespaceRoot: "custom/tests/",
			want: cppNamespaces{
				Public:       "demo_v2",
				OptionsGroup: "custom-tests-demo-options",
			},
			wantInternal: "demo_v2_internal",
			wantMocks:    "demo_v2_mocks",
		},
		{
			name:        "golden path without namespace root uses last segment fallback",
			productPath: "generator/integration_tests/golden/v1",
			want: cppNamespaces{
				Public:       "v1",
				OptionsGroup: "generator-integration_tests-golden-v1-options",
			},
			wantInternal: "v1_internal",
			wantMocks:    "v1_mocks",
		},
		{
			name:          "non-matching namespace root falls back to google/cloud rule",
			productPath:   "google/cloud/test/v1",
			namespaceRoot: "other/root",
			want: cppNamespaces{
				Public:       "test_v1",
				OptionsGroup: "google-cloud-test-options",
			},
			wantInternal: "test_v1_internal",
			wantMocks:    "test_v1_mocks",
		},
		{
			name:        "non-cloud custom path",
			productPath: "foo/bar/service",
			want: cppNamespaces{
				Public:       "service",
				OptionsGroup: "foo-bar-service-options",
			},
			wantInternal: "service_internal",
			wantMocks:    "service_mocks",
		},
		{
			name:        "single-segment custom path avoids leading hyphen in OptionsGroup",
			productPath: "foo",
			want: cppNamespaces{
				Public:       "foo",
				OptionsGroup: "foo-options",
			},
			wantInternal: "foo_internal",
			wantMocks:    "foo_mocks",
		},
		{
			name:        "empty product path",
			productPath: "",
			want:        cppNamespaces{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := buildNamespaces(test.productPath, test.namespaceRoot)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if got.Internal() != test.wantInternal {
				t.Errorf("Internal() = %q, want %q", got.Internal(), test.wantInternal)
			}
			if got.Mocks() != test.wantMocks {
				t.Errorf("Mocks() = %q, want %q", got.Mocks(), test.wantMocks)
			}
		})
	}
}

func TestProtoNameToCppName(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full name without leading dot",
			input: "google.spanner.admin.database.v1.Request",
			want:  "google::spanner::admin::database::v1::Request",
		},
		{
			name:  "api ID with leading dot",
			input: ".google.spanner.admin.database.v1.Request",
			want:  "google::spanner::admin::database::v1::Request",
		},
		{
			name:  "unqualified symbol",
			input: "Operation",
			want:  "Operation",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := protoNameToCppName(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtoFileToHeaderPath(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		grpc  bool
		want  string
	}{
		{
			name:  "pb header",
			input: "google/cloud/secretmanager/v1/service.proto",
			grpc:  false,
			want:  "google/cloud/secretmanager/v1/service.pb.h",
		},
		{
			name:  "grpc pb header",
			input: "google/cloud/secretmanager/v1/service.proto",
			grpc:  true,
			want:  "google/cloud/secretmanager/v1/service.grpc.pb.h",
		},
		{
			name:  "empty path",
			input: "",
			grpc:  true,
			want:  "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := protoFileToHeaderPath(test.input, test.grpc)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCppTypeToString(t *testing.T) {
	msg := api.NewTestMessage("Widget").WithPackage("google.cloud.test.v1")
	enum := api.NewTestEnum("State").WithPackage("google.cloud.test.v1")
	mapType := api.NewMapBuilder().
		WithID(".google.cloud.test.v1.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithType(api.TypezInt64)).
		Build()

	for _, test := range []struct {
		name  string
		field *api.Field
		want  string
	}{
		{name: "nil field", field: nil, want: ""},
		{name: "int32", field: api.NewTestField("f").WithType(api.TypezInt32), want: "std::int32_t"},
		{name: "sfixed32", field: api.NewTestField("f").WithType(api.TypezSfixed32), want: "std::int32_t"},
		{name: "sint32", field: api.NewTestField("f").WithType(api.TypezSint32), want: "std::int32_t"},
		{name: "int64", field: api.NewTestField("f").WithType(api.TypezInt64), want: "std::int64_t"},
		{name: "sfixed64", field: api.NewTestField("f").WithType(api.TypezSfixed64), want: "std::int64_t"},
		{name: "sint64", field: api.NewTestField("f").WithType(api.TypezSint64), want: "std::int64_t"},
		{name: "uint32", field: api.NewTestField("f").WithType(api.TypezUint32), want: "std::uint32_t"},
		{name: "fixed32", field: api.NewTestField("f").WithType(api.TypezFixed32), want: "std::uint32_t"},
		{name: "uint64", field: api.NewTestField("f").WithType(api.TypezUint64), want: "std::uint64_t"},
		{name: "fixed64", field: api.NewTestField("f").WithType(api.TypezFixed64), want: "std::uint64_t"},
		{name: "double", field: api.NewTestField("f").WithType(api.TypezDouble), want: "double"},
		{name: "float", field: api.NewTestField("f").WithType(api.TypezFloat), want: "float"},
		{name: "bool", field: api.NewTestField("f").WithType(api.TypezBool), want: "bool"},
		{name: "string", field: api.NewTestField("f").WithType(api.TypezString), want: "std::string"},
		{name: "bytes", field: api.NewTestField("f").WithType(api.TypezBytes), want: "std::string"},
		{name: "enum via EnumType", field: api.NewTestField("f").WithEnumType(enum), want: "google::cloud::test::v1::State"},
		{name: "enum via TypezID fallback", field: api.NewTestField("f").WithType(api.TypezEnum).WithTypezID(".test.v1.Mode"), want: "test::v1::Mode"},
		{name: "message via MessageType", field: api.NewTestField("f").WithMessageType(msg), want: "google::cloud::test::v1::Widget"},
		{name: "message via TypezID fallback", field: api.NewTestField("f").WithType(api.TypezMessage).WithTypezID(".test.v1.Other"), want: "test::v1::Other"},
		{name: "map via MapType", field: api.NewTestField("f").WithMapType(mapType), want: "google::cloud::test::v1::LabelsEntry"},
		{name: "map via TypezID fallback", field: api.NewTestField("f").WithMap().WithTypezID(".test.v1.TagsEntry"), want: "test::v1::TagsEntry"},
		{name: "undefined type", field: api.NewTestField("f").WithType(api.TypezUndefined), want: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := cppTypeToString(test.field)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCppSignatureParamType(t *testing.T) {
	msg := api.NewTestMessage("Widget").WithPackage("google.cloud.test.v1")
	enum := api.NewTestEnum("State").WithPackage("google.cloud.test.v1")
	mapType := api.NewMapBuilder().
		WithID(".google.cloud.test.v1.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithMessageType(msg)).
		Build()

	for _, test := range []struct {
		name  string
		field *api.Field
		want  string
	}{
		{name: "nil field", field: nil, want: ""},
		{name: "map", field: api.NewTestField("labels").WithMapType(mapType), want: "std::map<std::string, google::cloud::test::v1::Widget> const&"},
		{name: "repeated string", field: api.NewTestField("names").WithType(api.TypezString).WithRepeated(), want: "std::vector<std::string> const&"},
		{name: "repeated message", field: api.NewTestField("items").WithMessageType(msg).WithRepeated(), want: "std::vector<google::cloud::test::v1::Widget> const&"},
		{name: "singular message", field: api.NewTestField("widget").WithMessageType(msg), want: "google::cloud::test::v1::Widget const&"},
		{name: "singular string", field: api.NewTestField("name").WithType(api.TypezString), want: "std::string const&"},
		{name: "singular bytes", field: api.NewTestField("data").WithType(api.TypezBytes), want: "std::string const&"},
		{name: "singular int32 by value", field: api.NewTestField("count").WithType(api.TypezInt32), want: "std::int32_t"},
		{name: "singular bool by value", field: api.NewTestField("force").WithType(api.TypezBool), want: "bool"},
		{name: "singular enum by value", field: api.NewTestField("state").WithEnumType(enum), want: "google::cloud::test::v1::State"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := cppSignatureParamType(test.field)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFieldAccessorName(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "regular name", input: "parent", want: "parent"},
		{name: "c++ keyword namespace", input: "namespace", want: "namespace_"},
		{name: "c++ keyword case", input: "case", want: "case_"},
		{name: "c++ keyword operator", input: "operator", want: "operator_"},
		{name: "c++ keyword template", input: "template", want: "template_"},
		{name: "c++20 keyword requires", input: "requires", want: "requires_"},
		{name: "c++20 keyword concept", input: "concept", want: "concept_"},
		{name: "macro NULL lowered", input: "NULL", want: "null"},
		{name: "uppercase keyword lowered", input: "Switch", want: "switch_"},
		{name: "camelCase field lowered", input: "displayName", want: "displayname"},
		{name: "protobuf nullary collision descriptor", input: "descriptor", want: "descriptor_"},
		{name: "protobuf nullary collision default_instance", input: "default_instance", want: "default_instance_"},
		{name: "protobuf nullary collision unknown_fields", input: "unknown_fields", want: "unknown_fields_"},
		{name: "protobuf nullary collision mutable_unknown_fields", input: "mutable_unknown_fields", want: "mutable_unknown_fields_"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := fieldAccessorName(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIsOmittedRPCAndSignature(t *testing.T) {
	omitted := []string{
		"Pull",
		"GoldenKitchenSink.Omitted2",
		"DeleteAppProfile(std::string const&)",
		"GoldenKitchenSink.Deprecated2(std::string const&, std::int32_t)",
		"EmptySig()",
	}

	for _, test := range []struct {
		name        string
		serviceName string
		methodName  string
		paramTypes  []string
		wantRPC     bool
		wantSig     bool
	}{
		{
			name:        "bare RPC omitted",
			serviceName: "Subscriber",
			methodName:  "Pull",
			paramTypes:  []string{"std::string const&"},
			wantRPC:     true,
			wantSig:     true,
		},
		{
			name:        "service-qualified RPC omitted",
			serviceName: "GoldenKitchenSink",
			methodName:  "Omitted2",
			paramTypes:  nil,
			wantRPC:     true,
			wantSig:     true,
		},
		{
			name:        "service-qualified RPC does not match other service",
			serviceName: "OtherService",
			methodName:  "Omitted2",
			paramTypes:  nil,
			wantRPC:     false,
			wantSig:     false,
		},
		{
			name:        "bare signature omitted without omitting RPC",
			serviceName: "BigtableInstanceAdmin",
			methodName:  "DeleteAppProfile",
			paramTypes:  []string{"std::string const&"},
			wantRPC:     false,
			wantSig:     true,
		},
		{
			name:        "bare signature different overload not omitted",
			serviceName: "BigtableInstanceAdmin",
			methodName:  "DeleteAppProfile",
			paramTypes:  []string{"std::string const&", "bool"},
			wantRPC:     false,
			wantSig:     false,
		},
		{
			name:        "service-qualified signature omitted",
			serviceName: "GoldenKitchenSink",
			methodName:  "Deprecated2",
			paramTypes:  []string{"std::string const&", "std::int32_t"},
			wantRPC:     false,
			wantSig:     true,
		},
		{
			name:        "empty signature omitted",
			serviceName: "AnyService",
			methodName:  "EmptySig",
			paramTypes:  nil,
			wantRPC:     false,
			wantSig:     true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			type omitResult struct {
				RPC bool
				Sig bool
			}
			want := omitResult{RPC: test.wantRPC, Sig: test.wantSig}
			got := omitResult{
				RPC: isOmittedRPC(omitted, test.serviceName, test.methodName),
				Sig: isOmittedMethodSignature(omitted, test.serviceName, test.methodName, test.paramTypes),
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRetryableStatusCodesForService(t *testing.T) {
	for _, test := range []struct {
		name        string
		codes       []string
		serviceName string
		want        []string
	}{
		{
			name:        "empty codes",
			codes:       nil,
			serviceName: "GoldenKitchenSink",
			want:        nil,
		},
		{
			name: "sorts raw entries and filters by service",
			codes: []string{
				"kUnavailable",
				"GoldenKitchenSink.kInternal",
				"OtherService.kAborted",
				"kUnavailable",
				"kDeadlineExceeded",
				"",
			},
			serviceName: "GoldenKitchenSink",
			want:        []string{"kInternal", "kDeadlineExceeded", "kUnavailable"},
		},
		{
			name:        "other service ignores non-matching qualified code",
			codes:       []string{"GoldenKitchenSink.kInternal", "kUnavailable"},
			serviceName: "GoldenThingAdmin",
			want:        []string{"kUnavailable"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := retryableStatusCodesForService(test.codes, test.serviceName)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
