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
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateMethod(t *testing.T) {
	for _, test := range []struct {
		name      string
		build     func() ([]*api.Message, *api.Method)
		overrides map[string]string
		want      *methodAnnotations
	}{
		{
			name: "GET method with request_id and implicit routing",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("GetSecretRequest").
					WithPackage("google.cloud.secretmanager.v1").
					WithFields(
						api.NewTestField("request_id").
							WithType(api.TypezString).
							WithFormatUUID4(true),
					)
				respMsg := api.NewTestMessage("Secret").
					WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("GetSecret").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/secrets/*}"}).
					WithConfiguredAutoPopulatedFieldNames("request_id")
				return []*api.Message{reqMsg, respMsg}, m
			},
			want: &methodAnnotations{
				Name:                  "GetSecret",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::cloud::secretmanager::v1::GetSecretRequest",
				ResponseCppType:       "google::cloud::secretmanager::v1::Secret",
				RequestProtoFullName:  "google.cloud.secretmanager.v1.GetSecretRequest",
				ResponseProtoFullName: "google.cloud.secretmanager.v1.Secret",
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kIdempotent",
				RequestIDFieldName:    "request_id",
				HasRequestID:          true,
				ImplicitRouting: []implicitRoutingParam{
					{IsFirst: true, EncodedFieldPath: "name", AccessorChain: []string{"name"}},
				},
				HasImplicitRouting: true,
				IsRestMethod:       true,
				IsRestAsyncMethod:  true,
				RestHTTPVerb:       "Get",
				RestPathPieces: []restPathPieceAnnotation{
					{IsFirst: true, IsAPIVersion: true, Literal: "v1"},
					{IsMultiSegment: true, AccessorChain: []string{"name"}},
				},
				RestQueryParams: []restQueryParamAnnotation{
					{Name: "request_id", AccessorName: "request_id", IsString: true},
				},
				HasRestQueryParams: true,
			},
		},
		{
			name: "idempotency override beats default",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("CreateSecretRequest").
					WithPackage("google.cloud.secretmanager.v1")
				respMsg := api.NewTestMessage("Secret").
					WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("CreateSecret").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{parent=projects/*}/secrets"})
				return []*api.Message{reqMsg, respMsg}, m
			},
			overrides: map[string]string{"SecretManagerService.CreateSecret": "kIdempotent"},
			want: &methodAnnotations{
				Name:                  "CreateSecret",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::cloud::secretmanager::v1::CreateSecretRequest",
				ResponseCppType:       "google::cloud::secretmanager::v1::Secret",
				RequestProtoFullName:  "google.cloud.secretmanager.v1.CreateSecretRequest",
				ResponseProtoFullName: "google.cloud.secretmanager.v1.Secret",
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kIdempotent",
				ImplicitRouting: []implicitRoutingParam{
					{IsFirst: true, EncodedFieldPath: "parent", AccessorChain: []string{"parent"}},
				},
				HasImplicitRouting: true,
				IsRestMethod:       true,
				IsRestAsyncMethod:  true,
				RestHTTPVerb:       "Post",
				RestPathPieces: []restPathPieceAnnotation{
					{IsFirst: true, IsAPIVersion: true, Literal: "v1"},
					{IsMultiSegment: true, AccessorChain: []string{"parent"}},
					{IsLiteral: true, Literal: "secrets"},
				},
			},
		},
		{
			name: "SetIamPolicy sets IsSetIamPolicy flag",
			build: func() ([]*api.Message, *api.Method) {
				setIamReq := api.NewTestMessage("SetIamPolicyRequest").WithPackage("google.iam.v1")
				policyMsg := api.NewTestMessage("Policy").WithPackage("google.iam.v1")
				m := api.NewTestMethod("SetIamPolicy").
					WithInput(setIamReq).
					WithOutput(policyMsg)
				return []*api.Message{setIamReq, policyMsg}, m
			},
			want: &methodAnnotations{
				Name:                  "SetIamPolicy",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::iam::v1::SetIamPolicyRequest",
				ResponseCppType:       "google::iam::v1::Policy",
				RequestProtoFullName:  "google.iam.v1.SetIamPolicyRequest",
				ResponseProtoFullName: "google.iam.v1.Policy",
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kNonIdempotent",
				IsSetIamPolicy:        true,
			},
		},
		{
			name: "explicit routing annotations build match-all and regex groups",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("RouteRequest").
					WithPackage("google.cloud.secretmanager.v1").
					WithFields(
						api.NewTestField("table").WithType(api.TypezString),
						api.NewTestField("profile").WithType(api.TypezString),
					)
				respMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf")
				m := api.NewTestMethod("Route").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawRoutingParameters(
						&api.RawRoutingParameter{Field: "table", PathTemplate: "{loc=projects/*}/tables/*"},
						&api.RawRoutingParameter{Field: "profile"},
					)
				return []*api.Message{reqMsg, respMsg}, m
			},
			want: &methodAnnotations{
				Name:                  "Route",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::cloud::secretmanager::v1::RouteRequest",
				ResponseCppType:       "google::protobuf::Empty",
				RequestProtoFullName:  "google.cloud.secretmanager.v1.RouteRequest",
				ResponseProtoFullName: "google.protobuf.Empty",
				IsResponseEmpty:       true,
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kNonIdempotent",
				ExplicitRouting: []routingGroupAnnotation{
					{
						Key:            "loc",
						VarName:        "loc",
						EncodedKey:     "loc",
						RequestCppType: "google::cloud::secretmanager::v1::RouteRequest",
						AllMatchAll:    false,
						Variants: []routingVariantAnnotation{
							{
								Key:            "loc",
								RequestCppType: "google::cloud::secretmanager::v1::RouteRequest",
								AccessorChain:  []string{"table"},
								Pattern:        "(projects/[^/]+)/tables/[^/]+",
								IsFirst:        true,
							},
						},
					},
					{
						Key:            "profile",
						VarName:        "profile",
						EncodedKey:     "profile",
						RequestCppType: "google::cloud::secretmanager::v1::RouteRequest",
						AllMatchAll:    true,
						Variants: []routingVariantAnnotation{
							{
								Key:            "profile",
								RequestCppType: "google::cloud::secretmanager::v1::RouteRequest",
								AccessorChain:  []string{"profile"},
								Pattern:        "(.*)",
								IsFirst:        true,
								IsMatchAll:     true,
							},
						},
					},
				},
				HasExplicitRouting:   true,
				ExplicitRoutingCount: 2,
			},
		},
		{
			name: "ProtoRawHTTP fallback when RawHTTP is nil",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("GetCaseRequest").
					WithPackage("google.cloud.secretmanager.v1").
					WithFields(
						api.NewTestField("case").WithType(api.TypezString),
					)
				respMsg := api.NewTestMessage("Secret").
					WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("GetCase").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithProtoRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{case=*}"})
				return []*api.Message{reqMsg, respMsg}, m
			},
			want: &methodAnnotations{
				Name:                  "GetCase",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::cloud::secretmanager::v1::GetCaseRequest",
				ResponseCppType:       "google::cloud::secretmanager::v1::Secret",
				RequestProtoFullName:  "google.cloud.secretmanager.v1.GetCaseRequest",
				ResponseProtoFullName: "google.cloud.secretmanager.v1.Secret",
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kIdempotent",
				ImplicitRouting: []implicitRoutingParam{
					{IsFirst: true, EncodedFieldPath: "case", AccessorChain: []string{"case_"}},
				},
				HasImplicitRouting: true,
				IsRestMethod:       true,
				IsRestAsyncMethod:  true,
				RestHTTPVerb:       "Get",
				RestPathPieces: []restPathPieceAnnotation{
					{IsFirst: true, IsAPIVersion: true, Literal: "v1"},
					{AccessorChain: []string{"case_"}},
				},
			},
		},
		{
			name: "sanitizes and deduplicates explicit routing matcher identifiers",
			build: func() ([]*api.Message, *api.Method) {
				nested := api.NewTestMessage("Nested").WithPackage("google.cloud.secretmanager.v1").WithFields(
					api.NewTestField("namespace").WithType(api.TypezString),
				)
				reqMsg := api.NewTestMessage("SanitizedRouteRequest").
					WithPackage("google.cloud.secretmanager.v1").
					WithFields(
						api.NewTestField("nested").WithMessageType(nested),
						api.NewTestField("extra").WithType(api.TypezString),
					)
				respMsg := api.NewTestMessage("Secret").WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("Route").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawRoutingParameters(
						&api.RawRoutingParameter{Field: "nested.namespace", PathTemplate: "{x.y=projects/*}"},
						&api.RawRoutingParameter{Field: "extra", PathTemplate: "{x-y=locations/*}"},
					)
				return []*api.Message{nested, reqMsg, respMsg}, m
			},
			want: &methodAnnotations{
				Name:                  "Route",
				GrpcStubMember:        "grpc_stub_",
				RequestCppType:        "google::cloud::secretmanager::v1::SanitizedRouteRequest",
				ResponseCppType:       "google::cloud::secretmanager::v1::Secret",
				RequestProtoFullName:  "google.cloud.secretmanager.v1.SanitizedRouteRequest",
				ResponseProtoFullName: "google.cloud.secretmanager.v1.Secret",
				IsNonStreaming:        true,
				IsPlainUnary:          true,
				IsAsyncImplMethod:     true,
				Idempotency:           "kNonIdempotent",
				ExplicitRouting: []routingGroupAnnotation{
					{
						Key:            "x.y",
						VarName:        "x_y",
						EncodedKey:     "x.y",
						RequestCppType: "google::cloud::secretmanager::v1::SanitizedRouteRequest",
						Variants: []routingVariantAnnotation{
							{
								Key:            "x.y",
								RequestCppType: "google::cloud::secretmanager::v1::SanitizedRouteRequest",
								AccessorChain:  []string{"nested", "namespace_"},
								Pattern:        "(projects/[^/]+)",
								IsFirst:        true,
							},
						},
					},
					{
						Key:            "x-y",
						VarName:        "x_y_2",
						EncodedKey:     "x-y",
						RequestCppType: "google::cloud::secretmanager::v1::SanitizedRouteRequest",
						Variants: []routingVariantAnnotation{
							{
								Key:            "x-y",
								RequestCppType: "google::cloud::secretmanager::v1::SanitizedRouteRequest",
								AccessorChain:  []string{"extra"},
								Pattern:        "(locations/[^/]+)",
								IsFirst:        true,
							},
						},
					},
				},
				HasExplicitRouting:   true,
				ExplicitRoutingCount: 2,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msgs, method := test.build()
			svc := api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithMethods(method)
			model := api.NewTestAPI(msgs, nil, []*api.Service{svc})
			c := newTestCodec()
			c.IdempotencyOverrides = test.overrides
			if err := c.annotateModel(model); err != nil {
				t.Fatal(err)
			}
			got, ok := method.Codec().(*methodAnnotations)
			if !ok {
				t.Fatalf("expected *methodAnnotations, got %T", method.Codec())
			}
			if diff := cmp.Diff(test.want, got, cmpopts.IgnoreFields(methodAnnotations{}, "Service")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateMethod_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		build   func() ([]*api.Message, *api.Method)
		wantErr error
	}{
		{
			name: "invalid pagination field order",
			build: func() ([]*api.Message, *api.Method) {
				fooMsg := api.NewTestMessage("Foo").WithPackage("test.v1")
				barMsg := api.NewTestMessage("Bar").WithPackage("test.v1")
				req := api.NewTestMessage("ListReq").WithPackage("test.v1").WithFields(
					api.NewTestField("page_size").WithType(api.TypezInt32),
					api.NewTestField("page_token").WithType(api.TypezString),
				)
				resp := api.NewTestMessage("ListResp").WithPackage("test.v1").WithFields(
					api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
					api.NewTestField("foos").WithMessageType(fooMsg).WithRepeated().WithNumber(3),
					api.NewTestField("bars").WithMessageType(barMsg).WithRepeated().WithNumber(2),
				)
				m := api.NewTestMethod("ListBad").WithInput(req).WithOutput(resp)
				return []*api.Message{fooMsg, barMsg, req, resp}, m
			},
			wantErr: errInvalidPaginationOrder,
		},
		{
			name: "invalid explicit routing path template",
			build: func() ([]*api.Message, *api.Method) {
				req := api.NewTestMessage("Req").WithPackage("test.v1").WithFields(
					api.NewTestField("name").WithType(api.TypezString),
				)
				resp := api.NewTestMessage("Resp").WithPackage("test.v1")
				m := api.NewTestMethod("BadRoute").
					WithInput(req).
					WithOutput(resp).
					WithRawRoutingParameters(&api.RawRoutingParameter{Field: "name", PathTemplate: "missing-braces"})
				return []*api.Message{req, resp}, m
			},
			wantErr: errInvalidRoutingTemplate,
		},
		{
			name: "unsupported HTTP verb",
			build: func() ([]*api.Message, *api.Method) {
				req := api.NewTestMessage("Req").WithPackage("test.v1")
				resp := api.NewTestMessage("Resp").WithPackage("test.v1")
				m := api.NewTestMethod("CustomVerb").
					WithInput(req).
					WithOutput(resp).
					WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/items"})
				return []*api.Message{req, resp}, m
			},
			wantErr: errUnsupportedHTTPVerb,
		},
		{
			name: "invalid HTTP path template",
			build: func() ([]*api.Message, *api.Method) {
				req := api.NewTestMessage("Req").WithPackage("test.v1")
				resp := api.NewTestMessage("Resp").WithPackage("test.v1")
				m := api.NewTestMethod("BadPath").
					WithInput(req).
					WithOutput(resp).
					WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "no-leading-slash"})
				return []*api.Message{req, resp}, m
			},
			wantErr: errInvalidPathTemplate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msgs, method := test.build()
			svc := api.NewTestService("TestService").
				WithPackage("test.v1").
				WithMethods(method)
			model := api.NewTestAPI(msgs, nil, []*api.Service{svc})
			c := newTestCodec()
			gotErr := c.annotateModel(model)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("annotateModel() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestBuildMethodSignatures(t *testing.T) {
	widgetMsg := api.NewTestMessage("Widget").WithPackage("test.v1")
	reqMsg := api.NewTestMessage("CreateWidgetRequest").
		WithPackage("test.v1").
		WithFields(
			api.NewTestField("parent").WithType(api.TypezString),
			api.NewTestField("namespace").WithType(api.TypezString),
			api.NewTestField("widget").WithMessageType(widgetMsg),
			api.NewTestField("old_field").WithType(api.TypezString).WithDeprecated(true),
		)

	for _, test := range []struct {
		name           string
		rawSigs        []string
		omittedRPCs    []string
		wantParams     [][]methodSignatureParam
		wantDeprecated bool
	}{
		{
			name: "empty signature, deduplication, missing field, keyword escaping, and omission",
			rawSigs: []string{
				"",
				"",
				"parent,namespace",
				"namespace,parent", // duplicate C++ parameter types (std::string const&, std::string const&)
				"parent",           // omitted via OmittedRPCs
				"nonexistent",      // ignored
				"parent,widget",
			},
			omittedRPCs: []string{"CreateWidget(std::string const&)"},
			wantParams: [][]methodSignatureParam{
				nil,
				{
					{Name: "parent", CppType: "std::string", IsByConstRef: true},
					{Name: "namespace_", CppType: "std::string", IsByConstRef: true},
				},
				{
					{Name: "parent", CppType: "std::string", IsByConstRef: true},
					{Name: "widget", CppType: "test::v1::Widget", IsMessage: true, IsByConstRef: true},
				},
			},
			wantDeprecated: false,
		},
		{
			name:           "deprecated field in non-omitted signature sets usesDeprecated",
			rawSigs:        []string{"parent,old_field"},
			wantParams:     [][]methodSignatureParam{{{Name: "parent", CppType: "std::string", IsByConstRef: true}, {Name: "old_field", CppType: "std::string", IsByConstRef: true}}},
			wantDeprecated: true,
		},
		{
			name:           "deprecated field only in omitted signature does not set usesDeprecated",
			rawSigs:        []string{"old_field"},
			omittedRPCs:    []string{"CreateWidget(std::string const&)"},
			wantParams:     nil,
			wantDeprecated: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			method := api.NewTestMethod("CreateWidget").
				WithInput(reqMsg).
				WithOutput(widgetMsg).
				WithRawMethodSignatures(test.rawSigs...)
			svc := api.NewTestService("WidgetService").
				WithPackage("test.v1").
				WithMethods(method)
			model := api.NewTestAPI([]*api.Message{widgetMsg, reqMsg}, nil, []*api.Service{svc})
			c := newTestCodec()
			c.OmittedRPCs = test.omittedRPCs
			mAnn := &methodAnnotations{Service: &serviceAnnotations{}}
			gotSigs, gotDeprecated := buildMethodSignatures(model, svc, method, mAnn, c)
			var gotParams [][]methodSignatureParam
			for _, sig := range gotSigs {
				gotParams = append(gotParams, sig.Params)
			}
			type result struct {
				Params     [][]methodSignatureParam
				Deprecated bool
			}
			want := result{Params: test.wantParams, Deprecated: test.wantDeprecated}
			got := result{Params: gotParams, Deprecated: gotDeprecated}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
