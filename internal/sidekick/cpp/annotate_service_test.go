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
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateService(t *testing.T) {
	for _, test := range []struct {
		name           string
		service        *api.Service
		setupCodec     func(*codec)
		want           *serviceAnnotations
		wantFilePrefix string
		wantEndpoint   string
		wantAuthority  string
		wantGuard      string
		wantRetryCodes []string
		wantLocParam   bool
		wantOptDep     bool
		wantCompatOpt  bool
	}{
		{
			name: "strips trailing Service suffix and computes header guards and env vars",
			service: api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithDefaultHost("secretmanager.googleapis.com"),
			setupCodec: func(c *codec) {
				c.RetryableStatusCodes = []string{"kUnavailable", "SecretManagerService.kInternal", "Other.kAborted"}
			},
			want: &serviceAnnotations{
				Name:            "SecretManagerService",
				OriginalName:    "SecretManagerService",
				Namespaces:      cppNamespaces{Public: "secretmanager_v1", OptionsGroup: "google-cloud-secretmanager-options"},
				ProtoFileName:   "google/cloud/secretmanager/v1/service.proto",
				ServiceEndpoint: "secretmanager.googleapis.com",
			},
			wantFilePrefix: "secret_manager",
			wantEndpoint:   "GOOGLE_CLOUD_CPP_SECRET_MANAGER_SERVICE_ENDPOINT",
			wantAuthority:  "GOOGLE_CLOUD_CPP_SECRET_MANAGER_SERVICE_AUTHORITY",
			wantGuard:      "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H",
			wantRetryCodes: []string{"kInternal", "kUnavailable"},
		},
		{
			name:    "applies service_name_mapping while keeping original proto name for env var",
			service: api.NewTestService("Publisher").WithPackage("google.pubsub.v1"),
			setupCodec: func(c *codec) {
				c.ServiceNameMapping = map[string]string{"Publisher": "TopicAdmin"}
			},
			want: &serviceAnnotations{
				Name:          "TopicAdmin",
				OriginalName:  "Publisher",
				Namespaces:    cppNamespaces{Public: "secretmanager_v1", OptionsGroup: "google-cloud-secretmanager-options"},
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantFilePrefix: "topic_admin",
			wantEndpoint:   "GOOGLE_CLOUD_CPP_PUBLISHER_ENDPOINT",
			wantAuthority:  "GOOGLE_CLOUD_CPP_PUBLISHER_AUTHORITY",
			wantGuard:      "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_TOPIC_ADMIN_CLIENT_H",
			wantRetryCodes: []string{"kUnavailable"},
		},
		{
			name:    "custom env var, location style, and namespace_root",
			service: api.NewTestService("DemoService").WithPackage("custom.tests.demo.v1"),
			setupCodec: func(c *codec) {
				c.ProductPath = "custom/tests/demo/v1"
				c.NamespaceRoot = "custom/tests"
				c.ServiceEndpointEnvVar = "CUSTOM_ENDPOINT"
				c.EndpointLocationStyle = endpointLocationOptionallyDependent
			},
			want: &serviceAnnotations{
				Name:          "DemoService",
				OriginalName:  "DemoService",
				Namespaces:    cppNamespaces{Public: "demo_v1", OptionsGroup: "custom-tests-demo-options"},
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantFilePrefix: "demo",
			wantEndpoint:   "CUSTOM_ENDPOINT",
			wantAuthority:  "CUSTOM_AUTHORITY",
			wantGuard:      "GOOGLE_CLOUD_CPP_CUSTOM_TESTS_DEMO_V1_DEMO_CLIENT_H",
			wantRetryCodes: []string{"kUnavailable"},
			wantLocParam:   true,
			wantOptDep:     true,
			wantCompatOpt:  true,
		},
		{
			name:    "omit_retry_traits allows filtered empty per-service codes",
			service: api.NewTestService("WidgetService").WithPackage("google.cloud.secretmanager.v1"),
			setupCodec: func(c *codec) {
				c.OmitRetryTraits = true
				c.RetryableStatusCodes = []string{"OtherService.kUnavailable"}
			},
			want: &serviceAnnotations{
				Name:          "WidgetService",
				OriginalName:  "WidgetService",
				Namespaces:    cppNamespaces{Public: "secretmanager_v1", OptionsGroup: "google-cloud-secretmanager-options"},
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantFilePrefix: "widget",
			wantEndpoint:   "GOOGLE_CLOUD_CPP_WIDGET_SERVICE_ENDPOINT",
			wantAuthority:  "GOOGLE_CLOUD_CPP_WIDGET_SERVICE_AUTHORITY",
			wantGuard:      "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_WIDGET_CLIENT_H",
		},
		{
			name:    "short-circuits omitted service by short name",
			service: api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			setupCodec: func(c *codec) {
				c.OmittedServices = map[string]bool{"DeprecatedService": true}
				c.ServiceEndpointEnvVar = "INVALID_ENV_VAR_IGNORED_WHEN_OMITTED"
			},
			want: &serviceAnnotations{
				Omitted: true,
			},
		},
		{
			name:    "short-circuits omitted service by full name",
			service: api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			setupCodec: func(c *codec) {
				c.OmittedServices = map[string]bool{"google.cloud.test.v1.DeprecatedService": true}
			},
			want: &serviceAnnotations{
				Omitted: true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := api.NewTestAPI(nil, nil, []*api.Service{test.service})
			c := newTestCodec()
			if test.setupCodec != nil {
				test.setupCodec(c)
			}
			if err := c.annotateModel(model); err != nil {
				t.Fatal(err)
			}
			got, ok := test.service.Codec().(*serviceAnnotations)
			if !ok {
				t.Fatalf("expected *serviceAnnotations, got %T", test.service.Codec())
			}
			opts := []cmp.Option{
				cmpopts.IgnoreUnexported(serviceAnnotations{}),
				cmpopts.IgnoreTypes(serviceIncludes{}),
				cmpopts.IgnoreFields(serviceAnnotations{}, "Model", "ClassComments", "GrpcServiceName"),
			}
			if diff := cmp.Diff(test.want, got, opts...); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if got.Omitted {
				return
			}
			if got.FilePrefix() != test.wantFilePrefix {
				t.Errorf("FilePrefix() = %q, want %q", got.FilePrefix(), test.wantFilePrefix)
			}
			if got.ServiceEndpointEnvVar() != test.wantEndpoint {
				t.Errorf("ServiceEndpointEnvVar() = %q, want %q", got.ServiceEndpointEnvVar(), test.wantEndpoint)
			}
			if got.ServiceAuthorityEnvVar() != test.wantAuthority {
				t.Errorf("ServiceAuthorityEnvVar() = %q, want %q", got.ServiceAuthorityEnvVar(), test.wantAuthority)
			}
			if got.PublicHeaderGuardPrefix()+"_CLIENT_H" != test.wantGuard {
				t.Errorf("PublicHeaderGuardPrefix()+_CLIENT_H = %q, want %q", got.PublicHeaderGuardPrefix()+"_CLIENT_H", test.wantGuard)
			}
			if !strings.Contains(got.InternalHeaderGuardPrefix(), "_INTERNAL_") {
				t.Errorf("InternalHeaderGuardPrefix() = %q, expected _INTERNAL_", got.InternalHeaderGuardPrefix())
			}
			if !strings.Contains(got.MockHeaderGuardPrefix(), "_MOCKS_MOCK_") {
				t.Errorf("MockHeaderGuardPrefix() = %q, expected _MOCKS_MOCK_", got.MockHeaderGuardPrefix())
			}
			if diff := cmp.Diff(test.wantRetryCodes, got.RetryableStatusCodes()); diff != "" {
				t.Errorf("RetryableStatusCodes() mismatch (-want +got):\n%s", diff)
			}
			if got.HasLocationEndpointParam() != test.wantLocParam {
				t.Errorf("HasLocationEndpointParam() = %v, want %v", got.HasLocationEndpointParam(), test.wantLocParam)
			}
			if got.IsLocationOptionallyDependent() != test.wantOptDep {
				t.Errorf("IsLocationOptionallyDependent() = %v, want %v", got.IsLocationOptionallyDependent(), test.wantOptDep)
			}
			if got.HasLocationCompatOrOptional() != test.wantCompatOpt {
				t.Errorf("HasLocationCompatOrOptional() = %v, want %v", got.HasLocationCompatOrOptional(), test.wantCompatOpt)
			}
		})
	}
}

func TestAnnotateService_OmittedAndInactiveSkipped(t *testing.T) {
	newMessages := func() (*api.Message, *api.Message, *api.Message) {
		reqMsg := api.NewTestMessage("WidgetRequest").
			WithPackage("google.cloud.widget.v1").
			WithFields(
				api.NewTestField("name").WithType(api.TypezString),
				api.NewTestField("request_id").WithType(api.TypezString).WithFormatUUID4(true),
				api.NewTestField("old_field").WithType(api.TypezString).WithDeprecated(true),
			)
		respMsg := api.NewTestMessage("Widget").WithPackage("google.cloud.widget.v1")
		opMsg := api.NewTestMessage("Operation").WithPackage("google.cloud.widget.v1")
		return reqMsg, respMsg, opMsg
	}

	t.Run("omitted service ignores unsupported HTTP verb and unknown operation service", func(t *testing.T) {
		reqMsg, _, opMsg := newMessages()
		badMethod := api.NewTestMethod("UnsupportedMethod").
			WithInput(reqMsg).
			WithOutput(opMsg).
			WithOperationService("UnsupportedOpSvc").
			WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/items"})
		svc := api.NewTestService("OmittedService").
			WithPackage("google.cloud.widget.v1").
			WithMethods(badMethod)
		model := api.NewTestAPI([]*api.Message{reqMsg, opMsg}, nil, []*api.Service{svc})
		c := newTestCodec()
		c.OmittedServices = map[string]bool{"OmittedService": true}
		if err := c.annotateModel(model); err != nil {
			t.Fatal(err)
		}
		got, ok := svc.Codec().(*serviceAnnotations)
		if !ok {
			t.Fatalf("expected *serviceAnnotations, got %T", svc.Codec())
		}
		if diff := cmp.Diff(&serviceAnnotations{Omitted: true}, got, cmpopts.IgnoreUnexported(serviceAnnotations{}), cmpopts.IgnoreTypes(serviceIncludes{})); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("omitted RPC and inactive mixin are skipped without leaking request_id or deprecation includes", func(t *testing.T) {
		reqMsg, respMsg, opMsg := newMessages()
		activeMethod := api.NewTestMethod("GetWidget").
			WithInput(reqMsg).
			WithOutput(respMsg).
			WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=widgets/*}"})
		omittedMethod := api.NewTestMethod("OmittedBadMethod").
			WithInput(reqMsg).
			WithOutput(opMsg).
			WithOperationService("UnsupportedOpSvc").
			WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/omitted"}).
			WithRawMethodSignatures("old_field").
			WithConfiguredAutoPopulatedFieldNames("request_id")
		inactiveMixin := api.NewTestMethod("CancelOperation").
			WithInput(reqMsg).
			WithOutput(opMsg).
			WithSourceServiceID(".google.longrunning.Operations").
			WithMixinFromHTTPRules(true).
			WithMixinInServiceConfigAPIs(false).
			WithOperationService("UnsupportedOpSvc").
			WithRawHTTP(&api.RawHTTPRule{Verb: "custom", Path: "/v1/mixin"}).
			WithRawMethodSignatures("old_field").
			WithConfiguredAutoPopulatedFieldNames("request_id")

		svc := api.NewTestService("WidgetService").
			WithPackage("google.cloud.widget.v1").
			WithMethods(activeMethod, omittedMethod, inactiveMixin)
		model := api.NewTestAPI([]*api.Message{reqMsg, respMsg, opMsg}, nil, []*api.Service{svc})
		c := newTestCodec()
		c.OmittedRPCs = []string{"OmittedBadMethod"}
		if err := c.annotateModel(model); err != nil {
			t.Fatal(err)
		}
		got, ok := svc.Codec().(*serviceAnnotations)
		if !ok {
			t.Fatalf("expected *serviceAnnotations, got %T", svc.Codec())
		}
		var gotMethods []string
		for _, m := range got.Methods {
			gotMethods = append(gotMethods, m.Name())
		}
		if diff := cmp.Diff([]string{"GetWidget"}, gotMethods); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if got.HasRequestID() {
			t.Error("HasRequestID() = true, want false when request_id appears only on omitted/inactive methods")
		}
		if slices.Contains(got.ClientCcIncludes, includeEntry{Path: "google/cloud/internal/disable_deprecation_warnings.inc"}) {
			t.Error("ClientCcIncludes unexpectedly contains disable_deprecation_warnings.inc")
		}
		if slices.Contains(got.ConnectionImplHeaderIncludes.Local, "google/cloud/internal/invocation_id_generator.h") {
			t.Error("ConnectionImplHeaderIncludes unexpectedly contains invocation_id_generator.h")
		}
	})
}

func TestAnnotateService_Error(t *testing.T) {
	for _, test := range []struct {
		name       string
		service    *api.Service
		setupCodec func(*codec)
		wantErr    error
	}{
		{
			name:    "invalid endpoint env var",
			service: api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1"),
			setupCodec: func(c *codec) {
				c.ServiceEndpointEnvVar = "INVALID_ENV_VAR"
			},
			wantErr: ErrInvalidEndpointEnvVar,
		},
		{
			name:    "invalid mapped service name",
			service: api.NewTestService("EvilService").WithPackage("google.cloud.secretmanager.v1"),
			setupCodec: func(c *codec) {
				c.ServiceNameMapping = map[string]string{"EvilService": "../../outside"}
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name:    "invalid proto service name",
			service: api.NewTestService("../Evil").WithPackage("google.cloud.secretmanager.v1"),
			wantErr: ErrInvalidServiceName,
		},
		{
			name:    "service with only other-service qualified retry codes fails",
			service: api.NewTestService("WidgetService").WithPackage("google.cloud.secretmanager.v1"),
			setupCodec: func(c *codec) {
				c.RetryableStatusCodes = []string{"OtherService.kUnavailable"}
			},
			wantErr: ErrMissingRetryableStatusCodes,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := api.NewTestAPI(nil, nil, []*api.Service{test.service})
			c := newTestCodec()
			if test.setupCodec != nil {
				test.setupCodec(c)
			}
			gotErr := c.annotateModel(model)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("annotateModel() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestActiveAsyncMethods(t *testing.T) {
	omittedAsync := api.NewTestMethod("DropDatabase")
	includedAsync := api.NewTestMethod("GetDatabase")
	other := api.NewTestMethod("ListDatabases")
	mixin := api.NewTestMethod("GetLocation").WithSourceServiceID(".google.cloud.location.Locations")
	svc := api.NewTestService("DatabaseAdmin").
		WithPackage("google.test.v1").
		WithMethods(omittedAsync, includedAsync, other, mixin)

	got := activeAsyncMethods(svc, []string{"GetDatabase", "DatabaseAdmin.DropDatabase", "GetLocation"})
	wantNames := []string{"DropDatabase", "GetDatabase"}
	var gotNames []string
	for _, m := range got {
		gotNames = append(gotNames, m.Name())
	}
	if diff := cmp.Diff(wantNames, gotNames); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
