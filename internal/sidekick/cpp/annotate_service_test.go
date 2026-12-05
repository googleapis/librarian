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

func TestAnnotateService(t *testing.T) {
	for _, test := range []struct {
		name               string
		service            *api.Service
		setupCodec         func(*codec)
		wantName           string
		wantOriginalName   string
		wantFilePrefix     string
		wantOmitted        bool
		wantEndpointEnvVar string
		wantAuthorityVar   string
		wantPublicNS       string
		wantOptionsGroup   string
		wantClientGuard    string
		wantRetryCodes     []string
		wantHasLocation    bool
	}{
		{
			name: "strips trailing Service suffix and computes header guards and env vars",
			service: api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithDefaultHost("secretmanager.googleapis.com"),
			setupCodec: func(c *codec) {
				c.RetryableStatusCodes = []string{"kUnavailable", "SecretManagerService.kInternal", "Other.kAborted"}
			},
			wantName:           "SecretManagerService",
			wantOriginalName:   "SecretManagerService",
			wantFilePrefix:     "secret_manager",
			wantEndpointEnvVar: "GOOGLE_CLOUD_CPP_SECRET_MANAGER_SERVICE_ENDPOINT",
			wantAuthorityVar:   "GOOGLE_CLOUD_CPP_SECRET_MANAGER_SERVICE_AUTHORITY",
			wantPublicNS:       "secretmanager_v1",
			wantOptionsGroup:   "google-cloud-secretmanager-options",
			wantClientGuard:    "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H",
			wantRetryCodes:     []string{"kInternal", "kUnavailable"},
		},
		{
			name:    "applies service_name_mapping while keeping original proto name for env var",
			service: api.NewTestService("Publisher").WithPackage("google.pubsub.v1"),
			setupCodec: func(c *codec) {
				c.ServiceNameMapping = map[string]string{"Publisher": "TopicAdmin"}
			},
			wantName:           "TopicAdmin",
			wantOriginalName:   "Publisher",
			wantFilePrefix:     "topic_admin",
			wantEndpointEnvVar: "GOOGLE_CLOUD_CPP_PUBLISHER_ENDPOINT",
			wantAuthorityVar:   "GOOGLE_CLOUD_CPP_PUBLISHER_AUTHORITY",
			wantPublicNS:       "secretmanager_v1",
			wantOptionsGroup:   "google-cloud-secretmanager-options",
			wantClientGuard:    "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_TOPIC_ADMIN_CLIENT_H",
		},
		{
			name:    "marks omitted service by short name and custom env var",
			service: api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			setupCodec: func(c *codec) {
				c.OmittedServices = map[string]bool{"DeprecatedService": true}
				c.ServiceEndpointEnvVar = "CUSTOM_ENDPOINT"
				c.EndpointLocationStyle = endpointLocationOptionallyDependent
			},
			wantName:           "DeprecatedService",
			wantOriginalName:   "DeprecatedService",
			wantFilePrefix:     "deprecated",
			wantOmitted:        true,
			wantEndpointEnvVar: "CUSTOM_ENDPOINT",
			wantAuthorityVar:   "CUSTOM_AUTHORITY",
			wantPublicNS:       "secretmanager_v1",
			wantOptionsGroup:   "google-cloud-secretmanager-options",
			wantClientGuard:    "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_DEPRECATED_CLIENT_H",
			wantHasLocation:    true,
		},
		{
			name:    "marks omitted service by full name",
			service: api.NewTestService("DeprecatedService").WithPackage("google.cloud.test.v1"),
			setupCodec: func(c *codec) {
				c.OmittedServices = map[string]bool{"google.cloud.test.v1.DeprecatedService": true}
			},
			wantName:           "DeprecatedService",
			wantOriginalName:   "DeprecatedService",
			wantFilePrefix:     "deprecated",
			wantOmitted:        true,
			wantEndpointEnvVar: "GOOGLE_CLOUD_CPP_DEPRECATED_SERVICE_ENDPOINT",
			wantAuthorityVar:   "GOOGLE_CLOUD_CPP_DEPRECATED_SERVICE_AUTHORITY",
			wantPublicNS:       "secretmanager_v1",
			wantOptionsGroup:   "google-cloud-secretmanager-options",
			wantClientGuard:    "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_DEPRECATED_CLIENT_H",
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
			if diff := cmp.Diff(test.wantName, got.Name); diff != "" {
				t.Errorf("Name mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantOriginalName, got.OriginalName); diff != "" {
				t.Errorf("OriginalName mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantFilePrefix, got.FilePrefix); diff != "" {
				t.Errorf("FilePrefix mismatch (-want +got):\n%s", diff)
			}
			if got.Omitted != test.wantOmitted {
				t.Errorf("Omitted = %v, want %v", got.Omitted, test.wantOmitted)
			}
			if diff := cmp.Diff(test.wantEndpointEnvVar, got.ServiceEndpointEnvVar); diff != "" {
				t.Errorf("ServiceEndpointEnvVar mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantAuthorityVar, got.ServiceAuthorityEnvVar); diff != "" {
				t.Errorf("ServiceAuthorityEnvVar mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantPublicNS, got.Namespaces.Public); diff != "" {
				t.Errorf("Namespaces.Public mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantOptionsGroup, got.Namespaces.OptionsGroup); diff != "" {
				t.Errorf("Namespaces.OptionsGroup mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantClientGuard, got.ClientHeaderGuard); diff != "" {
				t.Errorf("ClientHeaderGuard mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantRetryCodes, got.RetryableStatusCodes); diff != "" {
				t.Errorf("RetryableStatusCodes mismatch (-want +got):\n%s", diff)
			}
			if got.HasLocationEndpointParam != test.wantHasLocation {
				t.Errorf("HasLocationEndpointParam = %v, want %v", got.HasLocationEndpointParam, test.wantHasLocation)
			}
		})
	}
}

func TestAnnotateService_Error(t *testing.T) {
	svc := api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1")
	model := api.NewTestAPI(nil, nil, []*api.Service{svc})
	c := newTestCodec()
	c.ServiceEndpointEnvVar = "INVALID_ENV_VAR"
	err := c.annotateModel(model)
	if !errors.Is(err, ErrInvalidEndpointEnvVar) {
		t.Errorf("annotateModel() error = %v, want %v", err, ErrInvalidEndpointEnvVar)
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
