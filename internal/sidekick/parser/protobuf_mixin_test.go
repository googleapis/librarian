// Copyright 2025 Google LLC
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

package parser

import (
	"testing"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestProtobuf_LocationMixin(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
		},
		Apis: []*apipb.Api{
			{
				Name: "google.cloud.location.Locations",
			},
			{
				Name: "test.googleapis.com.TestService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.cloud.location.Locations.GetLocation",
					Pattern: &httpRuleGet{
						Get: "/v1/{name=projects/*/locations/*}",
					},
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_service.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.cloud.location.Locations" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	if test.Method(".test.TestService.GetLocation") == nil {
		t.Fatal("Cannot find .test.TestService.GetLocation")
	}

	want := api.NewTestMethod("GetLocation").
		WithID(".test.TestService.GetLocation").
		WithDocumentation("Provides the [Locations][google.cloud.location.Locations] service functionality in this service.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithVariable(api.NewPathVariableBuilder("name").
				WithLiteral("projects").
				WithMatch().
				WithLiteral("locations").
				WithMatch().
				Build()).
			Build()).
		WithQueryParameters().
		WithSourceServiceID(".google.cloud.location.Locations").
		WithInputTypeID(".google.cloud.location.GetLocationRequest").
		WithOutputTypeID(".google.cloud.location.Location")
	apitest.CheckMethod(t, service, "GetLocation", want, apitest.IgnoreProtoMetadata())
}

func TestProtobuf_IAMMixin(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
		},
		Apis: []*apipb.Api{
			{
				Name: "google.iam.v1.IAMPolicy",
			},
			{
				Name: "test.googleapis.com.TestService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.iam.v1.IAMPolicy.GetIamPolicy",
					Pattern: &httpRulePost{
						Post: "/v1/{resource=services/*}:getIamPolicy",
					},
					Body: "*",
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_service.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.iam.v1.IAMPolicy" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}

	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	if test.Method(".test.TestService.GetIamPolicy") == nil {
		t.Fatal("Cannot find .test.TestService.GetIamPolicy")
	}
	want := api.NewTestMethod("GetIamPolicy").
		WithID(".test.TestService.GetIamPolicy").
		WithDocumentation("Provides the [IAMPolicy][google.iam.v1.IAMPolicy] service functionality in this service.").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithVariable(api.NewPathVariableBuilder("resource").
				WithLiteral("services").
				WithMatch().
				Build()).
			WithVerb("getIamPolicy").
			Build()).
		WithQueryParameters().
		WithBodyFieldPath("*").
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithInputTypeID(".google.iam.v1.GetIamPolicyRequest").
		WithOutputTypeID(".google.iam.v1.Policy")
	apitest.CheckMethod(t, service, "GetIamPolicy", want, apitest.IgnoreProtoMetadata())
}

func TestProtobuf_OperationMixin(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
			Rules: []*serviceconfig.DocumentationRule{
				{
					Selector:    "google.longrunning.Operations.GetOperation",
					Description: "Custom docs.",
				},
			},
		},
		Apis: []*apipb.Api{
			{
				Name: "google.longrunning.Operations",
			},
			{
				Name: "test.googleapis.com.TestService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.longrunning.Operations.GetOperation",
					Pattern: &httpRuleGet{
						Get: "/v2/{name=operations/*}",
					},
					Body: "*",
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_service.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.longrunning.Operations" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	if test.Method(".test.TestService.GetOperation") == nil {
		t.Fatal("Cannot find .test.TestService.GetOperation")
	}

	want := api.NewTestMethod("GetOperation").
		WithID(".test.TestService.GetOperation").
		WithDocumentation("Custom docs.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v2").
			WithVariable(api.NewPathVariableBuilder("name").
				WithLiteral("operations").
				WithMatch().
				Build()).
			Build()).
		WithQueryParameters().
		WithBodyFieldPath("*").
		WithSourceServiceID(".google.longrunning.Operations").
		WithInputTypeID(".google.longrunning.GetOperationRequest").
		WithOutputTypeID(".google.longrunning.Operation").
		WithRawSignatures(api.NewTestMethodSignature("name"))
	apitest.CheckMethod(t, service, "GetOperation", want, apitest.IgnoreProtoMetadata())
}

func TestProtobuf_OperationMixinNoEmpty(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
			Rules: []*serviceconfig.DocumentationRule{
				{
					Selector:    "google.longrunning.Operations.GetOperation",
					Description: "Custom docs.",
				},
				{
					Selector:    "google.longrunning.Operations.CancelOperation",
					Description: "Custom docs.",
				},
			},
		},
		Apis: []*apipb.Api{
			{
				Name: "google.longrunning.Operations",
			},
			{
				Name: "test.googleapis.com.TestService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.longrunning.Operations.GetOperation",
					Pattern: &httpRuleGet{
						Get: "/v2/{name=operations/*}",
					},
					Body: "*",
				},
				{
					Selector: "google.longrunning.Operations.CancelOperation",
					Pattern: &httpRuleDelete{
						Delete: "/v2/{name=operations/*}",
					},
					Body: "*",
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_noempty_mixin.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.longrunning.Operations" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}
	service := test.Service(".test.TestService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.TestService")
	}
	if test.Method(".test.TestService.GetOperation") == nil {
		t.Fatal("Cannot find .test.TestService.GetOperation")
	}

	want := api.NewTestMethod("CancelOperation").
		WithID(".test.TestService.CancelOperation").
		WithDocumentation("Custom docs.").
		WithVerb("DELETE").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v2").
			WithVariable(api.NewPathVariableBuilder("name").
				WithLiteral("operations").
				WithMatch().
				Build()).
			Build()).
		WithQueryParameters().
		WithBodyFieldPath("*").
		ReturnEmpty().
		WithSourceServiceID(".google.longrunning.Operations").
		WithInputTypeID(".google.longrunning.CancelOperationRequest").
		WithOutputTypeID(".google.protobuf.Empty").
		WithRawSignatures(api.NewTestMethodSignature("name"))
	apitest.CheckMethod(t, service, "CancelOperation", want, apitest.IgnoreProtoMetadata())
	got := test.Message(".google.protobuf.Empty")
	if got == nil {
		t.Fatal("Cannot find .google.protobuf.Empty")
	}
	apitest.CheckMessage(t, got, api.NewTestMessage("Empty").
		WithPackage("google.protobuf"), apitest.IgnoreProtoMetadata())
}

func TestProtobuf_DuplicateMixin(t *testing.T) {
	requireProtoc(t)
	serviceConfig := &serviceconfig.Service{
		Name:  "test.googleapis.com",
		Title: "Test API",
		Documentation: &serviceconfig.Documentation{
			Summary:  "Used for testing generation.",
			Overview: "Test Overview",
			Rules: []*serviceconfig.DocumentationRule{
				{
					Selector:    "google.longrunning.Operations.GetOperation",
					Description: "Custom docs.",
				},
			},
		},
		Apis: []*apipb.Api{
			{
				Name: "google.longrunning.Operations",
			},
			{
				Name: "test.googleapis.com.LroService",
			},
		},
		Http: &annotations.Http{
			Rules: []*httpRule{
				{
					Selector: "google.longrunning.Operations.GetOperation",
					Pattern: &httpRuleGet{
						Get: "/v2/{name=operations/*}",
					},
					Body: "*",
				},
			},
		},
	}
	test, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "test_duplicate_mixin.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range test.Services() {
		if service.ID() == ".google.longrunning.Operations" {
			t.Fatalf("Mixin %s should not be in list of services to generate", service.ID())
		}
	}
	service := test.Service(".test.LroService")
	if service == nil {
		t.Fatalf("Cannot find service %s in API State", ".test.LroService")
	}
	if test.Method(".test.LroService.GetOperation") == nil {
		t.Fatal("Cannot find .test.LroService.GetOperation")
	}

	want := api.NewTestMethod("GetOperation").
		WithID(".test.LroService.GetOperation").
		WithDocumentation("Source file docs.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("v1").
			WithVariable(api.NewPathVariableBuilder("name").
				WithLiteral("operations").
				WithMatch().
				Build()).
			Build()).
		WithQueryParameters().
		WithSourceServiceID(".test.LroService").
		WithInputTypeID(".google.longrunning.GetOperationRequest").
		WithOutputTypeID(".google.longrunning.Operation")
	apitest.CheckMethod(t, service, "GetOperation", want, apitest.IgnoreProtoMetadata())
}

func TestProtobuf_MixinDeclaredAPIsAndProtoRawHTTP(t *testing.T) {
	lroOpts := &descriptorpb.MethodOptions{}
	proto.SetExtension(lroOpts, longrunningpb.E_OperationInfo, &longrunningpb.OperationInfo{
		ResponseType: "Widget",
		MetadataType: "OperationMetadata",
	})
	proto.SetExtension(lroOpts, eHttp, &httpRule{
		Pattern: &httpRulePost{
			Post: "/v1/{parent=projects/*}/widgets",
		},
		Body: "*",
	})
	srcFile := &descriptorpb.FileDescriptorProto{
		Name:    new("test/v1/widget.proto"),
		Package: new("test.v1"),
		Syntax:  new("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: new("CreateWidgetRequest"),
				Field: []*descriptorpb.FieldDescriptorProto{
					{
						Name:   new("parent"),
						Number: proto.Int32(1),
						Label:  descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:   descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
					},
				},
			},
			{Name: new("Widget")},
			{Name: new("OperationMetadata")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name: new("WidgetService"),
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       new("CreateWidget"),
						InputType:  new(".test.v1.CreateWidgetRequest"),
						OutputType: new(".google.longrunning.Operation"),
						Options:    lroOpts,
					},
				},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"test/v1/widget.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{srcFile},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{srcFile},
	}

	baseHTTPRules := []*httpRule{
		{
			Selector: "google.longrunning.Operations.ListOperations",
			Pattern:  &httpRuleGet{Get: "/v1/operations"},
		},
		{
			Selector: "google.longrunning.Operations.WaitOperation",
			Pattern:  &httpRulePost{Post: "/v1/{name=projects/*/operations/*}:wait"},
			Body:     "*",
		},
	}

	for _, test := range []struct {
		name               string
		apis               []*apipb.Api
		wantMixinInCfgAPIs bool
	}{
		{
			name: "operations omitted from serviceConfig.Apis sets MixinInServiceConfigAPIs false",
			apis: []*apipb.Api{
				{Name: "test.v1.WidgetService"},
			},
			wantMixinInCfgAPIs: false,
		},
		{
			name: "operations listed in serviceConfig.Apis sets MixinInServiceConfigAPIs true",
			apis: []*apipb.Api{
				{Name: "test.v1.WidgetService"},
				{Name: "google.longrunning.Operations"},
			},
			wantMixinInCfgAPIs: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			sc := &serviceconfig.Service{
				Name:  "widget.googleapis.com",
				Title: "Widget API",
				Apis:  test.apis,
				Http:  &annotations.Http{Rules: baseHTTPRules},
			}
			got, err := makeAPIForProtobuf(sc, req)
			if err != nil {
				t.Fatal(err)
			}

			native := got.Method(".test.v1.WidgetService.CreateWidget")
			if native == nil {
				t.Fatal("missing CreateWidget method")
			}
			wantNativeHTTP := &api.RawHTTPRule{
				Verb: "POST",
				Path: "/v1/{parent=projects/*}/widgets",
				Body: "*",
			}
			if diff := cmp.Diff(wantNativeHTTP, native.RawHTTP()); diff != "" {
				t.Errorf("native RawHTTP mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(wantNativeHTTP, native.ProtoRawHTTP()); diff != "" {
				t.Errorf("native ProtoRawHTTP mismatch (-want +got):\n%s", diff)
			}
			if native.MixinInServiceConfigAPIs() {
				t.Errorf("native MixinInServiceConfigAPIs() = true, want false")
			}

			listOps := got.Method(".test.v1.WidgetService.ListOperations")
			if listOps == nil {
				t.Fatal("missing ListOperations mixin method")
			}
			if !listOps.MixinFromHTTPRules() {
				t.Errorf("ListOperations.MixinFromHTTPRules() = false, want true")
			}
			if listOps.MixinInServiceConfigAPIs() != test.wantMixinInCfgAPIs {
				t.Errorf("ListOperations.MixinInServiceConfigAPIs() = %v, want %v", listOps.MixinInServiceConfigAPIs(), test.wantMixinInCfgAPIs)
			}
			if diff := cmp.Diff(&api.RawHTTPRule{Verb: "GET", Path: "/v1/operations"}, listOps.RawHTTP()); diff != "" {
				t.Errorf("ListOperations RawHTTP mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(&api.RawHTTPRule{Verb: "GET", Path: "/v1/{name=operations}"}, listOps.ProtoRawHTTP()); diff != "" {
				t.Errorf("ListOperations ProtoRawHTTP mismatch (-want +got):\n%s", diff)
			}

			waitOp := got.Method(".test.v1.WidgetService.WaitOperation")
			if waitOp == nil {
				t.Fatal("missing WaitOperation mixin method")
			}
			if !waitOp.MixinFromHTTPRules() {
				t.Errorf("WaitOperation.MixinFromHTTPRules() = false, want true")
			}
			if waitOp.MixinInServiceConfigAPIs() != test.wantMixinInCfgAPIs {
				t.Errorf("WaitOperation.MixinInServiceConfigAPIs() = %v, want %v", waitOp.MixinInServiceConfigAPIs(), test.wantMixinInCfgAPIs)
			}
			if diff := cmp.Diff(&api.RawHTTPRule{Verb: "POST", Path: "/v1/{name=projects/*/operations/*}:wait", Body: "*"}, waitOp.RawHTTP()); diff != "" {
				t.Errorf("WaitOperation RawHTTP mismatch (-want +got):\n%s", diff)
			}
			if waitOp.ProtoRawHTTP() != nil {
				t.Errorf("WaitOperation.ProtoRawHTTP() = %+v, want nil", waitOp.ProtoRawHTTP())
			}

			getOp := got.Method(".test.v1.WidgetService.GetOperation")
			if getOp == nil {
				t.Fatal("missing auto-injected GetOperation method")
			}
			if getOp.MixinFromHTTPRules() {
				t.Errorf("GetOperation.MixinFromHTTPRules() = true, want false")
			}
			if getOp.MixinInServiceConfigAPIs() != test.wantMixinInCfgAPIs {
				t.Errorf("GetOperation.MixinInServiceConfigAPIs() = %v, want %v", getOp.MixinInServiceConfigAPIs(), test.wantMixinInCfgAPIs)
			}
		})
	}
}
