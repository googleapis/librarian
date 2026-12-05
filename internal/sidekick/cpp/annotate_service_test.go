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
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateService(t *testing.T) {
	for _, test := range []struct {
		name               string
		service            *api.Service
		serviceNameMapping map[string]string
		omittedServices    map[string]bool
		want               *serviceAnnotations
	}{
		{
			name:    "strips trailing Service suffix and computes header guards",
			service: api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1"),
			want: &serviceAnnotations{
				Name:                             "SecretManagerService",
				FilePrefix:                       "secret_manager",
				ClientHeaderGuard:                "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H",
				ConnectionHeaderGuard:            "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CONNECTION_H",
				IdempotencyPolicyHeaderGuard:     "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CONNECTION_IDEMPOTENCY_POLICY_H",
				MockConnectionHeaderGuard:        "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H",
				OptionDefaultsHeaderGuard:        "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_OPTION_DEFAULTS_H",
				OptionsHeaderGuard:               "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_OPTIONS_H",
				RetryTraitsHeaderGuard:           "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_RETRY_TRAITS_H",
				TracingConnectionHeaderGuard:     "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_TRACING_CONNECTION_H",
				ConnectionImplHeaderGuard:        "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_CONNECTION_IMPL_H",
				StubFactoryHeaderGuard:           "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_STUB_FACTORY_H",
				AuthDecoratorHeaderGuard:         "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_AUTH_DECORATOR_H",
				LoggingDecoratorHeaderGuard:      "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_LOGGING_DECORATOR_H",
				MetadataDecoratorHeaderGuard:     "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_METADATA_DECORATOR_H",
				StubHeaderGuard:                  "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_STUB_H",
				TracingStubHeaderGuard:           "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_TRACING_STUB_H",
				RoundRobinDecoratorHeaderGuard:   "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_ROUND_ROBIN_DECORATOR_H",
				RestConnectionHeaderGuard:        "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_REST_CONNECTION_H",
				RestConnectionImplHeaderGuard:    "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_REST_CONNECTION_IMPL_H",
				RestLoggingDecoratorHeaderGuard:  "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_REST_LOGGING_DECORATOR_H",
				RestMetadataDecoratorHeaderGuard: "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_REST_METADATA_DECORATOR_H",
				RestStubFactoryHeaderGuard:       "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_REST_STUB_FACTORY_H",
				RestStubHeaderGuard:              "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_INTERNAL_SECRET_MANAGER_REST_STUB_H",
			},
		},
		{
			name:               "applies service_name_mapping",
			service:            api.NewTestService("Publisher").WithPackage("google.pubsub.v1"),
			serviceNameMapping: map[string]string{"Publisher": "TopicAdmin"},
			want: &serviceAnnotations{
				Name:       "TopicAdmin",
				FilePrefix: "topic_admin",
			},
		},
		{
			name:            "marks omitted service by short name",
			service:         api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			omittedServices: map[string]bool{"DeprecatedService": true},
			want: &serviceAnnotations{
				Name:       "DeprecatedService",
				FilePrefix: "deprecated",
				Omitted:    true,
			},
		},
		{
			name:            "marks omitted service by full name",
			service:         api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			omittedServices: map[string]bool{"google.cloud.test.v1.DeprecatedService": true},
			want: &serviceAnnotations{
				Name:       "DeprecatedService",
				FilePrefix: "deprecated",
				Omitted:    true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := api.NewTestAPI(nil, nil, []*api.Service{test.service})
			c := newTestCodec()
			c.ServiceNameMapping = test.serviceNameMapping
			if test.omittedServices != nil {
				c.OmittedServices = test.omittedServices
			}
			if err := c.annotateModel(model); err != nil {
				t.Fatal(err)
			}
			got, ok := test.service.Codec().(*serviceAnnotations)
			if !ok {
				t.Fatalf("expected *serviceAnnotations, got %T", test.service.Codec())
			}
			opts := []cmp.Option{cmpopts.IgnoreFields(serviceAnnotations{}, "Model", "License", "SourcesLicense")}
			if test.want.ClientHeaderGuard == "" {
				opts = append(opts, cmpopts.IgnoreFields(serviceAnnotations{},
					"ClientHeaderGuard",
					"ConnectionHeaderGuard",
					"IdempotencyPolicyHeaderGuard",
					"MockConnectionHeaderGuard",
					"OptionDefaultsHeaderGuard",
					"OptionsHeaderGuard",
					"RetryTraitsHeaderGuard",
					"TracingConnectionHeaderGuard",
					"ConnectionImplHeaderGuard",
					"StubFactoryHeaderGuard",
					"AuthDecoratorHeaderGuard",
					"LoggingDecoratorHeaderGuard",
					"MetadataDecoratorHeaderGuard",
					"StubHeaderGuard",
					"TracingStubHeaderGuard",
					"RoundRobinDecoratorHeaderGuard",
					"RestConnectionHeaderGuard",
					"RestConnectionImplHeaderGuard",
					"RestLoggingDecoratorHeaderGuard",
					"RestMetadataDecoratorHeaderGuard",
					"RestStubFactoryHeaderGuard",
					"RestStubHeaderGuard",
				))
			}
			if diff := cmp.Diff(test.want, got, opts...); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServiceNameToFilePath(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "strips Service suffix", input: "SecretManagerService", want: "secret_manager"},
		{name: "preserves literal Service name", input: "Service", want: "service"},
		{name: "bigquery exception", input: "BigQueryReadService", want: "bigquery_read"},
		{name: "acronym boundary", input: "IAMPolicyService", want: "iam_policy"},
		{name: "digit boundary", input: "CloudV2Service", want: "cloud_v2"},
		{name: "dotted components", input: "Foo.BarService", want: "foo/bar"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := serviceNameToFilePath(test.input)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
