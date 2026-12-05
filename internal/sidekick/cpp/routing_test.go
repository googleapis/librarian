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
	"errors"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestParseExplicitRouting(t *testing.T) {
	innerMsg := api.NewTestMessage("Inner").WithPackage("test.v1").WithFields(
		api.NewTestField("namespace").WithType(api.TypezString),
	)
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").WithFields(
		api.NewTestField("foo").WithType(api.TypezString),
		api.NewTestField("bar").WithType(api.TypezString),
		api.NewTestField("table_name").WithType(api.TypezString),
		api.NewTestField("app_profile_id").WithType(api.TypezString),
		api.NewTestField("authorized_view_name").WithType(api.TypezString),
		api.NewTestField("materialized_view_name").WithType(api.TypezString),
		api.NewTestField("name").WithType(api.TypezString),
		api.NewTestField("nested").WithMessageType(innerMsg),
	)

	for _, test := range []struct {
		name   string
		method *api.Method
		want   []routingGroup
	}{
		{
			name:   "nil method",
			method: nil,
			want:   nil,
		},
		{
			name:   "no routing parameters",
			method: api.NewTestMethod("Method0").WithInput(reqMsg),
			want:   nil,
		},
		{
			name: "regex wildcard and colon conversions preserve proto key order",
			method: api.NewTestMethod("Method0").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{
					Field:        "foo",
					PathTemplate: "projects/*/{routing_key=instances/*}/**",
				},
				&api.RawRoutingParameter{
					Field:        "foo",
					PathTemplate: "projects/*:{handles_colon=instances/*}:**",
				},
			),
			want: []routingGroup{
				{
					Key: "routing_key",
					Variants: []routingVariant{
						{AccessorChain: []string{"foo"}, Pattern: "projects/[^/]+/(instances/[^/]+)/.*"},
					},
				},
				{
					Key: "handles_colon",
					Variants: []routingVariant{
						{AccessorChain: []string{"foo"}, Pattern: "projects/[^:]+:(instances/[^:]+):.*"},
					},
				},
			},
		},
		{
			name: "empty path template uses field name as key and matches all",
			method: api.NewTestMethod("Method0").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{Field: "nested.namespace"},
			),
			want: []routingGroup{
				{
					Key: "nested.namespace",
					Variants: []routingVariant{
						{AccessorChain: []string{"nested", "namespace_"}, Pattern: "(.*)"},
					},
				},
			},
		},
		{
			name: "reverse order per key turns last-wins into first-wins",
			method: api.NewTestMethod("Method0").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{Field: "foo", PathTemplate: "{routing_key=foo-path-1}"},
				&api.RawRoutingParameter{Field: "bar", PathTemplate: "{routing_key=bar-path-2}"},
				&api.RawRoutingParameter{Field: "foo", PathTemplate: "{routing_key=foo-path-3}"},
			),
			want: []routingGroup{
				{
					Key: "routing_key",
					Variants: []routingVariant{
						{AccessorChain: []string{"foo"}, Pattern: "(foo-path-3)"},
						{AccessorChain: []string{"bar"}, Pattern: "(bar-path-2)"},
						{AccessorChain: []string{"foo"}, Pattern: "(foo-path-1)"},
					},
				},
			},
		},
		{
			name: "interleaved duplicate key matches libstdc++ reverse insertion order",
			method: api.NewTestMethod("MutateRow").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{Field: "table_name", PathTemplate: "{table_name=projects/*/instances/*/tables/*}"},
				&api.RawRoutingParameter{Field: "app_profile_id"},
				&api.RawRoutingParameter{Field: "authorized_view_name", PathTemplate: "{table_name=projects/*/instances/*/tables/*}/**"},
			),
			want: []routingGroup{
				{
					Key: "app_profile_id",
					Variants: []routingVariant{
						{AccessorChain: []string{"app_profile_id"}, Pattern: "(.*)"},
					},
				},
				{
					Key: "table_name",
					Variants: []routingVariant{
						{AccessorChain: []string{"authorized_view_name"}, Pattern: "(projects/[^/]+/instances/[^/]+/tables/[^/]+)/.*"},
						{AccessorChain: []string{"table_name"}, Pattern: "(projects/[^/]+/instances/[^/]+/tables/[^/]+)"},
					},
				},
			},
		},
		{
			name: "three-key bucket collision matches libstdc++ chained bucket order",
			method: api.NewTestMethod("ReadRows").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{Field: "table_name", PathTemplate: "{table_name=projects/*/instances/*/tables/*}"},
				&api.RawRoutingParameter{Field: "app_profile_id"},
				&api.RawRoutingParameter{Field: "authorized_view_name", PathTemplate: "{table_name=projects/*/instances/*/tables/*}/**"},
				&api.RawRoutingParameter{Field: "materialized_view_name", PathTemplate: "{name=projects/*/instances/*}/**"},
			),
			want: []routingGroup{
				{
					Key: "table_name",
					Variants: []routingVariant{
						{AccessorChain: []string{"authorized_view_name"}, Pattern: "(projects/[^/]+/instances/[^/]+/tables/[^/]+)/.*"},
						{AccessorChain: []string{"table_name"}, Pattern: "(projects/[^/]+/instances/[^/]+/tables/[^/]+)"},
					},
				},
				{
					Key: "app_profile_id",
					Variants: []routingVariant{
						{AccessorChain: []string{"app_profile_id"}, Pattern: "(.*)"},
					},
				},
				{
					Key: "name",
					Variants: []routingVariant{
						{AccessorChain: []string{"materialized_view_name"}, Pattern: "(projects/[^/]+/instances/[^/]+)/.*"},
					},
				},
			},
		},
		{
			name: "two-key bucket collision preserves libstdc++ bucket head insertion",
			method: api.NewTestMethod("PingAndWarm").WithInput(reqMsg).WithRawRoutingParameters(
				&api.RawRoutingParameter{Field: "name", PathTemplate: "{name=projects/*/instances/*}"},
				&api.RawRoutingParameter{Field: "app_profile_id"},
			),
			want: []routingGroup{
				{
					Key: "name",
					Variants: []routingVariant{
						{AccessorChain: []string{"name"}, Pattern: "(projects/[^/]+/instances/[^/]+)"},
					},
				},
				{
					Key: "app_profile_id",
					Variants: []routingVariant{
						{AccessorChain: []string{"app_profile_id"}, Pattern: "(.*)"},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseExplicitRouting(test.method)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseExplicitRouting_Error(t *testing.T) {
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").WithFields(
		api.NewTestField("foo").WithType(api.TypezString),
	)
	method := api.NewTestMethod("Method0").WithInput(reqMsg).WithRawRoutingParameters(
		&api.RawRoutingParameter{Field: "foo", PathTemplate: "projects/*/no-braces"},
	)
	_, gotErr := parseExplicitRouting(method)
	if !errors.Is(gotErr, errInvalidRoutingTemplate) {
		t.Errorf("parseExplicitRouting() error = %v, wantErr %v", gotErr, errInvalidRoutingTemplate)
	}
}

func TestResolveImplicitRouting(t *testing.T) {
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").WithFields(
		api.NewTestField("parent").WithType(api.TypezString),
		api.NewTestField("name").WithType(api.TypezString),
		api.NewTestField("case").WithType(api.TypezString),
	)
	svc := api.NewTestService("WidgetService").WithPackage("test.v1")

	type implicitResult struct {
		Params []httpFieldSubstitution
		Has    bool
	}

	for _, test := range []struct {
		name   string
		method *api.Method
		want   implicitResult
	}{
		{
			name:   "nil method",
			method: nil,
			want:   implicitResult{},
		},
		{
			name: "extracts HTTP field substitutions when no explicit routing",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithSourceServiceID(".test.v1.WidgetService").
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "post",
					Path: "/v1/{parent=projects/*/locations/*}/widgets",
					Body: "*",
				}),
			want: implicitResult{
				Params: []httpFieldSubstitution{
					{
						FieldPath:        "parent",
						EncodedFieldPath: "parent",
						Pattern:          "projects/*/locations/*",
						AccessorChain:    []string{"parent"},
					},
				},
				Has: true,
			},
		},
		{
			name: "falls back to ProtoRawHTTP when RawHTTP is nil",
			method: api.NewTestMethod("GetCase").
				WithInput(reqMsg).
				WithSourceServiceID(".test.v1.WidgetService").
				WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{case=*}"}),
			want: implicitResult{
				Params: []httpFieldSubstitution{
					{
						FieldPath:        "case",
						EncodedFieldPath: "case",
						Pattern:          "*",
						AccessorChain:    []string{"case_"},
					},
				},
				Has: true,
			},
		},
		{
			name: "suppressed when explicit routing parameters exist",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithSourceServiceID(".test.v1.WidgetService").
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "post",
					Path: "/v1/{parent=projects/*/locations/*}/widgets",
				}).
				WithRawRoutingParameters(&api.RawRoutingParameter{Field: "parent"}),
			want: implicitResult{},
		},
		{
			name: "nil when HTTP path has no substitutions",
			method: api.NewTestMethod("Ping").
				WithInput(reqMsg).
				WithSourceServiceID(".test.v1.WidgetService").
				WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/ping"}),
			want: implicitResult{},
		},
		{
			name: "mixin without proto google.api.http sets Has false despite YAML override",
			method: api.NewTestMethod("WaitOperation").
				WithInput(reqMsg).
				WithSourceServiceID(".google.longrunning.Operations").
				WithMixinFromHTTPRules(true).
				WithMixinInServiceConfigAPIs(true).
				WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{name=projects/*/operations/*}:wait", Body: "*"}).
				WithProtoRawHTTP(nil),
			want: implicitResult{
				Params: []httpFieldSubstitution{
					{
						FieldPath:        "name",
						EncodedFieldPath: "name",
						Pattern:          "projects/*/operations/*",
						AccessorChain:    []string{"name"},
					},
				},
				Has: false,
			},
		},
		{
			name: "mixin with proto field substitution sets Has true despite parameterless YAML override",
			method: api.NewTestMethod("ListOperations").
				WithInput(reqMsg).
				WithSourceServiceID(".google.longrunning.Operations").
				WithMixinFromHTTPRules(true).
				WithMixinInServiceConfigAPIs(true).
				WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/operations"}).
				WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=operations}"}),
			want: implicitResult{
				Params: nil,
				Has:    true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			effectiveRule := effectiveHTTPRule(test.method)
			var inputType *api.Message
			if test.method != nil {
				inputType = test.method.InputType()
			}
			effectiveInfo, err := parseHTTPExtension(effectiveRule, inputType)
			if err != nil {
				t.Fatal(err)
			}
			gotParams, gotHas, err := resolveImplicitRouting(svc, test.method, effectiveRule, effectiveInfo)
			if err != nil {
				t.Fatal(err)
			}
			got := implicitResult{Params: gotParams, Has: gotHas}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLibstdcxxUnorderedKeyOrderRehash(t *testing.T) {
	// Insert 15 keys in reverse order (k14..k0), forcing a 13 -> 29 bucket rehash
	// matching GCC libstdc++ std::unordered_map<std::string, T>.
	insertOrder := make([]string, 0, 15)
	for i := 14; i >= 0; i-- {
		insertOrder = append(insertOrder, fmt.Sprintf("k%d", i))
	}
	got := libstdcxxUnorderedKeyOrder(insertOrder)
	want := []string{
		"k10", "k0", "k13", "k14", "k12", "k2", "k11", "k9",
		"k5", "k8", "k1", "k6", "k4", "k7", "k3",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
