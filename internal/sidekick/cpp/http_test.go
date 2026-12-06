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

func TestParsePathTemplate(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  *parsedPathTemplate
	}{
		{
			name:  "single explicit variable",
			input: "/v1/{name=projects/*/instances/*/backups/*}",
			want: &parsedPathTemplate{
				Segments: []pathSegment{
					{Kind: pathSegmentLiteral, Literal: "v1"},
					{
						Kind:      pathSegmentVariable,
						FieldPath: "name",
						Segments: []pathSegment{
							{Kind: pathSegmentLiteral, Literal: "projects"},
							{Kind: pathSegmentMatch},
							{Kind: pathSegmentLiteral, Literal: "instances"},
							{Kind: pathSegmentMatch},
							{Kind: pathSegmentLiteral, Literal: "backups"},
							{Kind: pathSegmentMatch},
						},
					},
				},
			},
		},
		{
			name:  "nested field path with recursive match and trailing variable",
			input: "/v1/{instance.name=projects/*/databases/*/**}/{collection_id}",
			want: &parsedPathTemplate{
				Segments: []pathSegment{
					{Kind: pathSegmentLiteral, Literal: "v1"},
					{
						Kind:      pathSegmentVariable,
						FieldPath: "instance.name",
						Segments: []pathSegment{
							{Kind: pathSegmentLiteral, Literal: "projects"},
							{Kind: pathSegmentMatch},
							{Kind: pathSegmentLiteral, Literal: "databases"},
							{Kind: pathSegmentMatch},
							{Kind: pathSegmentMatchRecursive},
						},
					},
					{
						Kind:      pathSegmentVariable,
						FieldPath: "collection_id",
					},
				},
			},
		},
		{
			name:  "matchers outside variable",
			input: "/v1/a/*/b/**",
			want: &parsedPathTemplate{
				Segments: []pathSegment{
					{Kind: pathSegmentLiteral, Literal: "v1"},
					{Kind: pathSegmentLiteral, Literal: "a"},
					{Kind: pathSegmentMatch},
					{Kind: pathSegmentLiteral, Literal: "b"},
					{Kind: pathSegmentMatchRecursive},
				},
			},
		},
		{
			name:  "custom verb",
			input: "/v1/{project}:put",
			want: &parsedPathTemplate{
				Segments: []pathSegment{
					{Kind: pathSegmentLiteral, Literal: "v1"},
					{Kind: pathSegmentVariable, FieldPath: "project"},
				},
				Verb: "put",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parsePathTemplate(test.input)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParsePathTemplate_Error(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
	}{
		{name: "missing leading slash", input: "v1/projects/{project}"},
		{name: "root slash only", input: "/"},
		{name: "verb without segment", input: "/:put"},
		{name: "invalid char in verb", input: "/v1:bad|verb"},
		{name: "trailing space after verb", input: "/v1:put "},
		{name: "empty segment", input: "/v1//"},
		{name: "invalid literal char", input: "/v1/|**"},
		{name: "invalid char in variable", input: "/v1/a/{p|}"},
		{name: "missing plain segments", input: "/v1/a/{p="},
		{name: "empty plain segments", input: "/v1/a/{p=}"},
		{name: "empty field path", input: "/v1/a/{=abc}"},
		{name: "invalid char after recursive match", input: "/v1/a/{p=**|}"},
		{name: "unclosed variable", input: "/v1/a/{p"},
		{name: "trailing space after variable", input: "/v1/a/{p} "},
		{name: "nested brace inside variable", input: "/v1/a/{p=b/{c}}"},
		{name: "dangling opening brace", input: "/v1/a/{"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := parsePathTemplate(test.input)
			if !errors.Is(gotErr, errInvalidPathTemplate) {
				t.Errorf("parsePathTemplate(%q) error = %v, wantErr %v", test.input, gotErr, errInvalidPathTemplate)
			}
		})
	}
}

func TestURLEncode(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "unreserved characters", input: "abcXYZ019-._~", want: "abcXYZ019-._~"},
		{name: "space and slash and colon", input: "a b/c:d", want: "a%20b%2Fc%3Ad"},
		{name: "nested field path keeps dot", input: "instance.name", want: "instance.name"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := urlEncode(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseHTTPExtension(t *testing.T) {
	nsMsg := api.NewTestMessage("Namespace").WithPackage("test.v1").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
	)
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").WithFields(
		api.NewTestField("namespace").WithMessageType(nsMsg),
		api.NewTestField("zone").WithType(api.TypezString),
		api.NewTestField("path").WithType(api.TypezString),
	)

	for _, test := range []struct {
		name string
		rule *api.RawHTTPRule
		want *httpExtensionInfo
	}{
		{
			name: "nil rule",
			rule: nil,
			want: nil,
		},
		{
			name: "multi-segment nested keyword variable with custom verb",
			rule: &api.RawHTTPRule{
				Verb: "post",
				Path: "/v1/{namespace.name=projects/*/namespaces/*}/zones/{zone}:reset",
				Body: "*",
			},
			want: &httpExtensionInfo{
				Verb:    "Post",
				URLPath: "/v1/{namespace.name=projects/*/namespaces/*}/zones/{zone}:reset",
				Body:    "*",
				FieldSubstitutions: []httpFieldSubstitution{
					{
						FieldPath:        "namespace.name",
						EncodedFieldPath: "namespace.name",
						Pattern:          "projects/*/namespaces/*",
						AccessorChain:    []string{"namespace_", "name"},
					},
					{
						FieldPath:        "zone",
						EncodedFieldPath: "zone",
						Pattern:          "zone",
						AccessorChain:    []string{"zone"},
					},
				},
				RestPathPieces: []restPathPiece{
					{Kind: restPathAPIVersion, Literal: "v1"},
					{
						Kind:          restPathMultiSegmentVar,
						FieldPath:     "namespace.name",
						AccessorChain: []string{"namespace_", "name"},
					},
					{Kind: restPathLiteral, Literal: "zones"},
					{
						Kind:          restPathSingleSegmentVar,
						FieldPath:     "zone",
						AccessorChain: []string{"zone"},
					},
				},
				RestPathVerb: "reset",
			},
		},
		{
			name: "recursive single-segment wildcard counts as multi-segment",
			rule: &api.RawHTTPRule{
				Verb: "get",
				Path: "/compute/v1/{path=**}",
			},
			want: &httpExtensionInfo{
				Verb:    "Get",
				URLPath: "/compute/v1/{path=**}",
				FieldSubstitutions: []httpFieldSubstitution{
					{
						FieldPath:        "path",
						EncodedFieldPath: "path",
						Pattern:          "**",
						AccessorChain:    []string{"path"},
					},
				},
				RestPathPieces: []restPathPiece{
					{Kind: restPathLiteral, Literal: "compute"},
					{Kind: restPathAPIVersion, Literal: "v1"},
					{
						Kind:          restPathMultiSegmentVar,
						FieldPath:     "path",
						AccessorChain: []string{"path"},
					},
				},
			},
		},
		{
			name: "top-level wildcards and pre-GA api version in rest path pieces",
			rule: &api.RawHTTPRule{
				Verb: "delete",
				Path: "/v2beta1/items/*/sub/**",
			},
			want: &httpExtensionInfo{
				Verb:    "Delete",
				URLPath: "/v2beta1/items/*/sub/**",
				RestPathPieces: []restPathPiece{
					{Kind: restPathAPIVersion, Literal: "v2beta1"},
					{Kind: restPathLiteral, Literal: "items"},
					{Kind: restPathLiteral, Literal: "sub"},
				},
			},
		},
		{
			name: "put and patch verbs",
			rule: &api.RawHTTPRule{
				Verb: "patch",
				Path: "/items/{zone}",
			},
			want: &httpExtensionInfo{
				Verb:    "Patch",
				URLPath: "/items/{zone}",
				FieldSubstitutions: []httpFieldSubstitution{
					{
						FieldPath:        "zone",
						EncodedFieldPath: "zone",
						Pattern:          "zone",
						AccessorChain:    []string{"zone"},
					},
				},
				RestPathPieces: []restPathPiece{
					{Kind: restPathLiteral, Literal: "items"},
					{
						Kind:          restPathSingleSegmentVar,
						FieldPath:     "zone",
						AccessorChain: []string{"zone"},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseHTTPExtension(test.rule, reqMsg)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseHTTPExtension_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		rule    *api.RawHTTPRule
		wantErr error
	}{
		{
			name:    "unsupported HTTP verb",
			rule:    &api.RawHTTPRule{Verb: "custom", Path: "/v1/items"},
			wantErr: errUnsupportedHTTPVerb,
		},
		{
			name:    "invalid path template",
			rule:    &api.RawHTTPRule{Verb: "put", Path: "no-leading-slash"},
			wantErr: errInvalidPathTemplate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := parseHTTPExtension(test.rule, nil)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("parseHTTPExtension() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestDetermineQueryParameters(t *testing.T) {
	boolVal := api.NewTestMessage("BoolValue").WithPackage("google.protobuf")
	int32Val := api.NewTestMessage("Int32Value").WithPackage("google.protobuf")
	stringVal := api.NewTestMessage("StringValue").WithPackage("google.protobuf")
	bytesVal := api.NewTestMessage("BytesValue").WithPackage("google.protobuf")
	otherMsg := api.NewTestMessage("Body").WithPackage("test.v1")
	enumType := api.NewTestEnum("View").WithPackage("test.v1")
	mapType := api.NewMapBuilder().
		WithID(".test.v1.LabelsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithType(api.TypezString)).
		Build()

	reqMsg := api.NewTestMessage("GetRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("filter").WithType(api.TypezString),
		api.NewTestField("force").WithType(api.TypezBool),
		api.NewTestField("max_results").WithType(api.TypezUint32),
		api.NewTestField("view").WithEnumType(enumType),
		api.NewTestField("wrapped_bool").WithMessageType(boolVal),
		api.NewTestField("wrapped_int").WithMessageType(int32Val),
		api.NewTestField("wrapped_str").WithMessageType(stringVal),
		api.NewTestField("wrapped_bytes").WithMessageType(bytesVal),
		api.NewTestField("body_msg").WithMessageType(otherMsg),
		api.NewTestField("tags").WithType(api.TypezString).WithRepeated(),
		api.NewTestField("labels").WithMapType(mapType),
		api.NewTestField("old_field").WithType(api.TypezString).WithDeprecated(true),
		api.NewTestField("switch").WithType(api.TypezString),
	)
	listOpsReq := api.NewTestMessage("ListOperationsRequest").WithPackage("google.longrunning").WithFields(
		api.NewTestField("name").WithType(api.TypezString),
		api.NewTestField("filter").WithType(api.TypezString),
		api.NewTestField("return_partial_success").WithType(api.TypezBool),
	)
	// Ensure Parent pointers are set as NewTestAPI/WithFields does.
	for _, f := range listOpsReq.Fields() {
		f.WithParent(listOpsReq)
	}

	getInfo, err := parseHTTPExtension(&api.RawHTTPRule{Verb: "get", Path: "/v1/projects/{project}/items"}, reqMsg)
	if err != nil {
		t.Fatal(err)
	}
	starBodyInfo, err := parseHTTPExtension(&api.RawHTTPRule{Verb: "post", Path: "/v1/projects/{project}/items", Body: "*"}, reqMsg)
	if err != nil {
		t.Fatal(err)
	}
	listOpsInfo, err := parseHTTPExtension(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*}/operations"}, listOpsReq)
	if err != nil {
		t.Fatal(err)
	}
	keywordPathMsg := api.NewTestMessage("KeywordRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("namespace").WithType(api.TypezString),
		api.NewTestField("filter").WithType(api.TypezString),
	)
	keywordPathInfo, err := parseHTTPExtension(&api.RawHTTPRule{Verb: "get", Path: "/v1beta1/{namespace}/items"}, keywordPathMsg)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name   string
		method *api.Method
		info   *httpExtensionInfo
		want   []queryParameter
	}{
		{
			name:   "body star emits no query parameters",
			method: api.NewTestMethod("Create").WithInput(reqMsg),
			info:   starBodyInfo,
			want:   nil,
		},
		{
			name:   "collects scalar, enum, and supported wrapper fields using raw field names",
			method: api.NewTestMethod("Get").WithInput(reqMsg),
			info:   getInfo,
			want: []queryParameter{
				{Name: "filter", AccessorName: "filter", Kind: queryParamString},
				{Name: "force", AccessorName: "force", Kind: queryParamBool},
				{Name: "max_results", AccessorName: "max_results", Kind: queryParamNumeric},
				{Name: "view", AccessorName: "view", Kind: queryParamNumeric},
				{Name: "wrapped_bool", AccessorName: "wrapped_bool", Kind: queryParamBool, CheckPresence: true, IsWrapper: true},
				{Name: "wrapped_int", AccessorName: "wrapped_int", Kind: queryParamNumeric, CheckPresence: true, IsWrapper: true},
				{Name: "wrapped_str", AccessorName: "wrapped_str", Kind: queryParamString, CheckPresence: true, IsWrapper: true},
				{Name: "switch", AccessorName: "switch_", Kind: queryParamString},
			},
		},
		{
			name:   "skips return_partial_success on ListOperationsRequest",
			method: api.NewTestMethod("ListOperations").WithInput(listOpsReq),
			info:   listOpsInfo,
			want: []queryParameter{
				{Name: "filter", AccessorName: "filter", Kind: queryParamString},
			},
		},
		{
			name:   "excludes C++ keyword path variable from query parameters",
			method: api.NewTestMethod("ListItems").WithInput(keywordPathMsg),
			info:   keywordPathInfo,
			want: []queryParameter{
				{Name: "filter", AccessorName: "filter", Kind: queryParamString},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := determineQueryParameters(test.method, test.info)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDetermineRequestResource(t *testing.T) {
	bodyMsg := api.NewTestMessage("Disk").WithPackage("test.v1")
	namedReq := api.NewTestMessage("InsertDiskRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("namespace").WithMessageType(bodyMsg),
	)
	jsonBodyReq := api.NewTestMessage("UpdateRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("namespace").WithMessageType(bodyMsg).WithJSONName("__json_request_body"),
	)

	for _, test := range []struct {
		name    string
		request *api.Message
		body    string
		want    string
	}{
		{name: "nil request", request: nil, body: "disk", want: ""},
		{name: "body star uses whole request", request: namedReq, body: "*", want: ""},
		{name: "named body field escaped", request: namedReq, body: "namespace", want: "namespace_"},
		{name: "fallback to __json_request_body", request: jsonBodyReq, body: "", want: "namespace_"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := determineRequestResource(test.request, test.body)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDefaultIdempotencyAndStreamingPredicates(t *testing.T) {
	iamGetReq := api.NewTestMessage("GetIamPolicyRequest").WithPackage("google.iam.v1")
	iamPolicy := api.NewTestMessage("Policy").WithPackage("google.iam.v1")
	iamTestReq := api.NewTestMessage("TestIamPermissionsRequest").WithPackage("google.iam.v1")
	iamTestResp := api.NewTestMessage("TestIamPermissionsResponse").WithPackage("google.iam.v1")
	emptyMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf")
	plainMsg := api.NewTestMessage("Plain").WithPackage("test.v1")

	for _, test := range []struct {
		name            string
		method          *api.Method
		wantIdempotency string
		wantStreamRead  bool
		wantStreamWrite bool
		wantBidir       bool
		wantEmpty       bool
	}{
		{
			name: "GetIamPolicy is idempotent even with POST",
			method: api.NewTestMethod("GetIamPolicy").
				WithInput(iamGetReq).WithOutput(iamPolicy).
				WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{resource}:getIamPolicy"}),
			wantIdempotency: "kIdempotent",
		},
		{
			name: "TestIamPermissions is idempotent",
			method: api.NewTestMethod("TestIamPermissions").
				WithInput(iamTestReq).WithOutput(iamTestResp).
				WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{resource}:testIamPermissions"}),
			wantIdempotency: "kIdempotent",
		},
		{
			name: "HTTP GET is idempotent",
			method: api.NewTestMethod("GetItem").
				WithInput(plainMsg).WithOutput(plainMsg).
				WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/items/{id}"}),
			wantIdempotency: "kIdempotent",
		},
		{
			name: "HTTP PUT is idempotent",
			method: api.NewTestMethod("ReplaceItem").
				WithInput(plainMsg).WithOutput(plainMsg).
				WithRawHTTP(&api.RawHTTPRule{Verb: "put", Path: "/v1/items/{id}"}),
			wantIdempotency: "kIdempotent",
		},
		{
			name: "HTTP DELETE returning Empty is non-idempotent",
			method: api.NewTestMethod("DeleteItem").
				WithInput(plainMsg).WithOutput(emptyMsg).
				WithRawHTTP(&api.RawHTTPRule{Verb: "delete", Path: "/v1/items/{id}"}),
			wantIdempotency: "kNonIdempotent",
			wantEmpty:       true,
		},
		{
			name: "server streaming read",
			method: api.NewTestMethod("ReadRows").
				WithInput(plainMsg).WithOutput(plainMsg).
				WithServerSideStreaming(),
			wantIdempotency: "kNonIdempotent",
			wantStreamRead:  true,
		},
		{
			name: "client streaming write",
			method: api.NewTestMethod("WriteRows").
				WithInput(plainMsg).WithOutput(plainMsg).
				WithClientSideStreaming(),
			wantIdempotency: "kNonIdempotent",
			wantStreamWrite: true,
		},
		{
			name: "bidirectional streaming",
			method: api.NewTestMethod("Chat").
				WithInput(plainMsg).WithOutput(plainMsg).
				WithBidiStreaming(),
			wantIdempotency: "kNonIdempotent",
			wantBidir:       true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			type methodPredicates struct {
				Idempotency string
				StreamRead  bool
				StreamWrite bool
				Bidir       bool
				Empty       bool
			}
			want := methodPredicates{
				Idempotency: test.wantIdempotency,
				StreamRead:  test.wantStreamRead,
				StreamWrite: test.wantStreamWrite,
				Bidir:       test.wantBidir,
				Empty:       test.wantEmpty,
			}
			got := methodPredicates{
				Idempotency: defaultIdempotency(test.method),
				StreamRead:  isStreamingRead(test.method),
				StreamWrite: isStreamingWrite(test.method),
				Bidir:       isBidirStreaming(test.method),
				Empty:       isResponseTypeEmpty(test.method),
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
