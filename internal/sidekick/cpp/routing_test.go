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
	_, err := parseExplicitRouting(method)
	if !errors.Is(err, errInvalidRoutingTemplate) {
		t.Errorf("got error %v, want %v", err, errInvalidRoutingTemplate)
	}
}

func TestExtractImplicitRouting(t *testing.T) {
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").WithFields(
		api.NewTestField("parent").WithType(api.TypezString),
	)

	for _, test := range []struct {
		name   string
		method *api.Method
		want   []httpFieldSubstitution
	}{
		{
			name: "extracts HTTP field substitutions when no explicit routing",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "post",
					Path: "/v1/{parent=projects/*/locations/*}/widgets",
					Body: "*",
				}),
			want: []httpFieldSubstitution{
				{
					FieldPath:        "parent",
					EncodedFieldPath: "parent",
					Pattern:          "projects/*/locations/*",
					AccessorChain:    []string{"parent"},
				},
			},
		},
		{
			name: "suppressed when explicit routing parameters exist",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithRawHTTP(&api.RawHTTPRule{
					Verb: "post",
					Path: "/v1/{parent=projects/*/locations/*}/widgets",
				}).
				WithRawRoutingParameters(&api.RawRoutingParameter{Field: "parent"}),
			want: nil,
		},
		{
			name: "nil when HTTP path has no substitutions",
			method: api.NewTestMethod("Ping").
				WithInput(reqMsg).
				WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/ping"}),
			want: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := extractImplicitRouting(test.method)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
