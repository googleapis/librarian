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

package discovery

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
)

func TestService(t *testing.T) {
	model, err := ComputeDisco(t, nil)
	if err != nil {
		t.Fatal(err)
	}

	id := "..zones"
	got := model.Service(id)
	if got == nil {
		t.Fatalf("expected service %s in the API model", id)
	}
	getMethod := api.NewTestMethod("get").
		WithID("..zones.get").
		WithDocumentation("Returns the specified Zone resource.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").
			WithLiteral("v1").
			WithLiteral("projects").
			WithVariableNamed("project").
			WithLiteral("zones").
			WithVariableNamed("zone").
			Build()).
		WithQueryParameters().
		WithBodyFieldPath("").
		WithInputTypeID("..zones.getRequest").
		WithOutputTypeID("..Zone").
		WithRawSignatures(api.NewTestMethodSignature("project", "zone"))

	listMethod := api.NewTestMethod("list").
		WithID("..zones.list").
		WithDocumentation("Retrieves the list of Zone resources available to the specified project.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").
			WithLiteral("v1").
			WithLiteral("projects").
			WithVariableNamed("project").
			WithLiteral("zones").
			Build()).
		WithQueryParameters(
			"filter",
			"maxResults",
			"orderBy",
			"pageToken",
			"returnPartialSuccess",
		).
		WithBodyFieldPath("").
		WithInputTypeID("..zones.listRequest").
		WithOutputTypeID("..ZoneList").
		WithRawSignatures(api.NewTestMethodSignature("project"))

	want := newDiscoveryTestService("zones").
		WithDocumentation("Service for the `zones` resource.").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes(
			"https://www.googleapis.com/auth/cloud-platform",
			"https://www.googleapis.com/auth/compute",
			"https://www.googleapis.com/auth/compute.readonly",
		).
		WithMethods(getMethod, listMethod)
	apitest.CheckService(t, got, want)
}

func TestServiceOAuthScopes(t *testing.T) {
	for _, test := range []struct {
		name     string
		contents string
		want     []string
	}{
		{
			name: "sorted deduplicated union ignoring empty scopes",
			contents: `{
				"name": "compute",
				"version": "v1",
				"rootUrl": "https://compute.googleapis.com/",
				"resources": {
					"widgets": {
						"methods": {
							"list": {
								"path": "widgets",
								"httpMethod": "GET",
								"scopes": [
									"https://www.googleapis.com/auth/compute.readonly",
									"",
									"https://www.googleapis.com/auth/cloud-platform"
								]
							},
							"insert": {
								"path": "widgets",
								"httpMethod": "POST",
								"scopes": [
									"https://www.googleapis.com/auth/compute",
									"https://www.googleapis.com/auth/cloud-platform",
									""
								]
							}
						}
					}
				}
			}`,
			want: []string{
				"https://www.googleapis.com/auth/cloud-platform",
				"https://www.googleapis.com/auth/compute",
				"https://www.googleapis.com/auth/compute.readonly",
			},
		},
		{
			name: "no scopes on any method",
			contents: `{
				"name": "compute",
				"version": "v1",
				"rootUrl": "https://compute.googleapis.com/",
				"resources": {
					"widgets": {
						"methods": {
							"get": {
								"path": "widgets",
								"httpMethod": "GET"
							}
						}
					}
				}
			}`,
			want: nil,
		},
		{
			name: "only empty scope entries",
			contents: `{
				"name": "compute",
				"version": "v1",
				"rootUrl": "https://compute.googleapis.com/",
				"resources": {
					"widgets": {
						"methods": {
							"get": {
								"path": "widgets",
								"httpMethod": "GET",
								"scopes": ["", ""]
							}
						}
					}
				}
			}`,
			want: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, err := NewAPI(nil, "", []byte(test.contents), nil)
			if err != nil {
				t.Fatalf("NewAPI() failed: %v", err)
			}
			svc := model.Service("..widgets")
			if svc == nil {
				t.Fatalf("expected service %q in model", "..widgets")
			}
			if diff := cmp.Diff(test.want, svc.OAuthScopes()); diff != "" {
				t.Errorf("OAuthScopes() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServiceDeprecated(t *testing.T) {
	model, err := ComputeDisco(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	ab := api.NewAPIBuilderFrom(model)
	doc := document{}
	input := resource{
		Name:       "TestDeprecated",
		Deprecated: true,
	}
	if err := addService(ab, &doc, &input); err != nil {
		t.Fatal(err)
	}
	want := newDiscoveryTestService("TestDeprecated").
		WithDocumentation("Service for the `TestDeprecated` resource.").
		WithDeprecated(true)
	got := ab.Service(want.ID())
	if got == nil {
		t.Fatalf("missing service %s", want.ID())
	}
	apitest.CheckService(t, got, want)
}

func TestServiceMessages(t *testing.T) {
	model, err := ComputeDisco(t, nil)
	if err != nil {
		t.Fatal(err)
	}

	getMessage := model.Message("..zones.getRequest")
	if getMessage == nil {
		t.Fatalf("expected message %s in the API model", "..zones.getRequest")
	}
	listMessage := model.Message("..zones.listRequest")
	if listMessage == nil {
		t.Fatalf("expected message %s in the API model", "..zones.listRequest")
	}

	want := newDiscoveryTestMessage("zones").
		WithID("..zones").
		WithDocumentation("Synthetic messages for the [zones][.zones] service").
		WithMessages(getMessage, listMessage).
		WithServicePlaceholder()
	got := model.Message(want.ID())
	if got == nil {
		t.Fatalf("expected service %s in the API model", want.ID())
	}
	apitest.CheckMessage(t, got, want)
}

// newDiscoveryTestMessage creates a Message with an empty package, matching
// Discovery parser output for APIs without a service config.
func newDiscoveryTestMessage(name string) *api.Message {
	return api.NewTestMessage(name).WithPackage("")
}

// newDiscoveryTestService creates a Service with an empty package, matching
// Discovery parser output for APIs without a service config.
func newDiscoveryTestService(name string) *api.Service {
	return api.NewTestService(name).WithPackage("")
}

func TestServiceTopLevelMethodErrors(t *testing.T) {
	model, err := ComputeDisco(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	ab := api.NewAPIBuilderFrom(model)
	doc := document{}
	input := resource{
		Methods: []*method{
			{MediaUpload: &mediaUpload{}},
		},
	}
	if err := addServiceRecursive(ab, &doc, &input); err == nil {
		t.Errorf("expected error in addServiceRecursive invalid top-level method, got=%v", ab.Services())
	}
}

func TestServiceChildMethodErrors(t *testing.T) {
	model, err := ComputeDisco(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	ab := api.NewAPIBuilderFrom(model)
	doc := document{}
	input := resource{
		Resources: []*resource{
			{
				Methods: []*method{
					{MediaUpload: &mediaUpload{}},
				},
			},
		},
	}
	if err := addServiceRecursive(ab, &doc, &input); err == nil {
		t.Errorf("expected error in addServiceRecursive invalid child method, got=%v", ab.Services())
	}
}
