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
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestCamelCaseToSnakeCase(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "single word", input: "subnetworks", want: "subnetworks"},
		{name: "camelCase", input: "firewallPolicies", want: "firewall_policies"},
		{name: "PascalCase", input: "AddressList", want: "address_list"},
		{name: "acronym prefix", input: "HTTPMethod", want: "http_method"},
		{name: "acronym with digit", input: "AWSV4Signature", want: "awsv4_signature"},
		{name: "version with digit", input: "v1Beta1", want: "v1_beta1"},
		{name: "bigquery exception", input: "BigQueryTable", want: "bigquery_table"},
		{name: "bigquery lowercase", input: "bigQueryDataset", want: "bigquery_dataset"},
		{name: "existing underscore", input: "foo_Bar", want: "foo_bar"},
		{name: "trailing acronym", input: "useHTTPS", want: "use_https"},
		{name: "ipv6 address", input: "ipv6Address", want: "ipv6_address"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := camelCaseToSnakeCase(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("camelCaseToSnakeCase(%q) mismatch (-want +got):\n%s", test.input, diff)
			}
		})
	}
}

func TestCapitalizeFirstLetter(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "lowercase", input: "addresses", want: "Addresses"},
		{name: "already uppercase", input: "Addresses", want: "Addresses"},
		{name: "camelCase", input: "firewallPolicies", want: "FirewallPolicies"},
		{name: "digit prefix", input: "1foo", want: "1foo"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := capitalizeFirstLetter(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("capitalizeFirstLetter(%q) mismatch (-want +got):\n%s", test.input, diff)
			}
		})
	}
}

func TestFormatHeaderIncludeGuard(t *testing.T) {
	got := formatHeaderIncludeGuard("google/cloud/compute/addresses/v1/addresses_proto_export.h")
	want := "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_COMPUTE_ADDRESSES_V1_ADDRESSES_PROTO_EXPORT_H"
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("formatHeaderIncludeGuard mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatURLPath(t *testing.T) {
	for _, test := range []struct {
		name string
		tmpl *api.PathTemplate
		want string
	}{
		{
			name: "standard path with variables",
			tmpl: api.NewPathTemplateBuilder().
				WithLiteral("compute").
				WithLiteral("v1").
				WithLiteral("projects").
				WithVariableNamed("project").
				WithLiteral("regions").
				WithVariableNamed("region").
				WithLiteral("addresses").
				WithVariableNamed("addressName").
				Build(),
			want: "/compute/v1/projects/{project}/regions/{region}/addresses/{address_name}",
		},
		{
			name: "allow reserved multi-segment variable",
			tmpl: api.NewPathTemplateBuilder().
				WithLiteral("compute").
				WithLiteral("v1").
				WithLiteral("projects").
				WithVariableNamed("project").
				WithVariable(api.NewPathVariableBuilder("parentName").WithAllowReserved().WithMatchRecursive().Build()).
				WithLiteral("reservationSlots").
				Build(),
			want: "/compute/v1/projects/{project}/{parent_name=**}/reservationSlots",
		},
		{
			name: "custom verb suffix",
			tmpl: api.NewPathTemplateBuilder().
				WithLiteral("compute").
				WithLiteral("v1").
				WithVariableNamed("resource").
				WithVerb("setLabels").
				Build(),
			want: "/compute/v1/{resource}:setLabels",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := formatURLPath(test.tmpl)
			if err != nil {
				t.Fatalf("formatURLPath() error: %v", err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("formatURLPath() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatURLPath_Error(t *testing.T) {
	for _, test := range []struct {
		name string
		tmpl *api.PathTemplate
	}{
		{name: "nil template", tmpl: nil},
		{name: "empty segments", tmpl: api.NewPathTemplateBuilder().Build()},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := formatURLPath(test.tmpl); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestRewriteRelativeLinks(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "relative path with fragment",
			input: "See [known issue](/compute/docs/known-issues#foo_bar) and [other](/cdn/docs/cache).",
			want:  "See [known issue](https://cloud.google.com/compute/docs/known-issues#foo_bar) and [other](https://cloud.google.com/cdn/docs/cache).",
		},
		{
			name:  "absolute link unchanged",
			input: "See [docs](https://cloud.google.com/compute/docs).",
			want:  "See [docs](https://cloud.google.com/compute/docs).",
		},
		{
			name:  "dollar sign preserved without doubling",
			input: "For example $-1.75 is represented as `units`=-1 and `nanos`=-750,000,000.",
			want:  "For example $-1.75 is represented as `units`=-1 and `nanos`=-750,000,000.",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatDocDescription(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("formatDocDescription() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatCommentBlock(t *testing.T) {
	for _, test := range []struct {
		name        string
		comment     string
		indentLevel int
		want        []string
	}{
		{
			name:        "empty",
			comment:     "",
			indentLevel: 0,
			want:        nil,
		},
		{
			name:        "wraps long relative link rewritten at indent 0",
			comment:     formatDocDescription("* [Global](/compute/docs/reference/rest/v1/globalOperations)"),
			indentLevel: 0,
			want: []string{
				"*",
				"[Global](https://cloud.google.com/compute/docs/reference/rest/v1/globalOperations)",
			},
		},
		{
			name:        "preserves empty paragraphs and trims trailing spaces",
			comment:     "First line.\n   \n   - Indented item \n\nLast line.\n",
			indentLevel: 1,
			want: []string{
				"First line.",
				"",
				"   - Indented item",
				"",
				"Last line.",
			},
		},
		{
			name:        "wraps exactly at 80 column width for indent level 1",
			comment:     strings.Repeat("a", 75) + " next",
			indentLevel: 1,
			want: []string{
				strings.Repeat("a", 75),
				"next",
			},
		},
		{
			name:        "single unbreakable token longer than width stays intact",
			comment:     strings.Repeat("x", 90) + " tail",
			indentLevel: 1,
			want: []string{
				strings.Repeat("x", 90),
				"tail",
			},
		},
		{
			name:        "wraps at narrower width for nested indent level 2",
			comment:     "CLEANUP_FAILED: Warning about failed cleanup of transient changes made by a failed",
			indentLevel: 2,
			want: []string{
				"CLEANUP_FAILED: Warning about failed cleanup of transient changes made by",
				"a failed",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatCommentBlock(test.comment, test.indentLevel)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("formatCommentBlock() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatCommentKeyValueList(t *testing.T) {
	entries := []keyValue{
		{Key: "DEFAULT", Value: ""},
		{Key: "WITH_UTILIZATION", Value: "Utilization data is included in the response."},
	}
	got := formatCommentKeyValueList(entries, 1)
	want := []string{
		"DEFAULT:",
		"WITH_UTILIZATION: Utilization data is included in the response.",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("formatCommentKeyValueList() mismatch (-want +got):\n%s", diff)
	}
}

func TestProtoBoilerPlate(t *testing.T) {
	got := protoBoilerPlate()
	wantURL := "      https://www.apache.org/licenses/LICENSE-2.0"
	if !slices.Contains(got, wantURL) {
		t.Errorf("protoBoilerPlate() missing 6-space indented Apache URL %q; got %q", wantURL, got)
	}
}

func TestPathsAndPackages(t *testing.T) {
	if diff := cmp.Diff("google.cloud.cpp.compute.v1", commonPackageName("compute", "v1")); diff != "" {
		t.Errorf("commonPackageName mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("google.cloud.cpp.compute.firewall_policies.v1", resourcePackageName("compute", "firewallPolicies", "v1")); diff != "" {
		t.Errorf("resourcePackageName mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("google/cloud/compute/firewall_policies/v1/firewall_policies.proto", serviceProtoRelPath("compute", "firewallPolicies", "v1")); diff != "" {
		t.Errorf("serviceProtoRelPath mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("google/cloud/compute/v1/internal/common_007.proto", commonProtoRelPath("compute", "v1", 7)); diff != "" {
		t.Errorf("commonProtoRelPath mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("google/cloud/compute/firewall_policies/v1/firewall_policies_proto_export.h", exportHeaderRelPath("compute", "firewallPolicies", "v1")); diff != "" {
		t.Errorf("exportHeaderRelPath mismatch (-want +got):\n%s", diff)
	}
}
