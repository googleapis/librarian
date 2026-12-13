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

func TestLroAnnotations(t *testing.T) {
	discoveryConfig := &api.Discovery{
		OperationID: "..Operation",
		Pollers: []*api.Poller{
			{Prefix: "compute/v1/projects/{project}/zones/{zone}", MethodID: "..zoneOperations.get"},
			{Prefix: "compute/v1/projects/{project}/regions/{region}", MethodID: "..regionOperations.get"},
		},
	}
	model, err := ComputeDiscoWithLros(t, discoveryConfig)
	if err != nil {
		t.Fatal(err)
	}

	want := api.NewTestMethod("insert").
		WithID("..instances.insert").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").
			WithLiteral("v1").
			WithLiteral("projects").
			WithVariableNamed("project").
			WithLiteral("zones").
			WithVariableNamed("zone").
			WithLiteral("instances").
			Build()).
		WithQueryParameters(
			"requestId",
			"sourceInstanceTemplate",
			"sourceMachineImage",
		).
		WithBodyFieldPath("body").
		WithDiscoveryLro(api.NewDiscoveryLroBuilder().
			WithPollingPathParameters("project", "zone").
			Build()).
		WithInputTypeID("..instances.insertRequest").
		WithOutputTypeID("..Operation").
		WithRawSignatures(api.NewTestMethodSignature("project", "zone", "body"))
	got := model.Method(want.ID())
	if got == nil {
		t.Fatalf("missing method %s in model", want.ID())
	}
	if diff := cmp.Diff(want, got, apitest.AllowUnexported(), apitest.IgnoreModels(), apitest.IgnoreMethodFields("documentation")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// The parser should have injected a mixin method.
	wantMixin := api.NewMethodBuilder().
		WithName("getOperation").
		WithID("..instances.getOperation").
		WithPathInfo(api.NewPathInfoBuilder().
			WithBindings(api.NewPathBindingBuilder().
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("compute").
					WithLiteral("v1").
					WithLiteral("projects").
					WithVariableNamed("project").
					WithLiteral("zones").
					WithVariableNamed("zone").
					WithLiteral("operations").
					WithVariableNamed("operation").
					Build()).
				WithQueryParameters().
				Build()).
			WithBodyFieldPath("").
			Build()).
		WithInputTypeID("..zoneOperations.getRequest").
		WithOutputTypeID("..Operation").
		WithSourceServiceID("..zoneOperations").
		WithIsLroPoller(true).
		Build()
	gotMixin := model.Method(wantMixin.ID())
	if gotMixin == nil {
		t.Fatalf("missing method %s in model", wantMixin.ID())
	}
	if diff := cmp.Diff(wantMixin, gotMixin, apitest.AllowUnexported(), apitest.IgnoreModels(), apitest.IgnoreMethodFields("documentation", "service")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestLroAnnotationsError(t *testing.T) {
	discoveryConfig := &api.Discovery{
		OperationID: "..Operation",
		Pollers: []*api.Poller{
			{Prefix: "p/{project}/l/{zone}", MethodID: "..Operations.get_1"},
			{Prefix: "p/{project}/l/{region}", MethodID: "..Operations.get_2"},
		},
	}

	// None of the real services does this, but we want the parser to report an
	// error if it ever does.
	operation := newDiscoveryTestMessage("Operation")
	badService := newDiscoveryTestService("Service").
		WithMethods(
			api.NewTestMethod("create_foo").
				WithOutput(operation).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("p").
					WithVariableNamed("project").
					WithLiteral("l").
					WithVariableNamed("zone").
					WithLiteral("foo").
					WithVariableNamed("id").
					Build()).
				WithQueryParameters(),
			api.NewTestMethod("create_bar").
				WithOutput(operation).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("p").
					WithVariableNamed("project").
					WithLiteral("l").
					WithVariableNamed("region").
					WithLiteral("foo").
					WithVariableNamed("id").
					Build()).
				WithQueryParameters(),
		)
	pollerService := newDiscoveryTestService("Operations").
		WithMethods(
			api.NewTestMethod("get_1").
				WithOutput(operation).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("p").
					WithVariableNamed("project").
					WithLiteral("l").
					WithVariableNamed("zone").
					WithLiteral("operations").
					WithVariableNamed("operation").
					Build()).
				WithQueryParameters(),
			api.NewTestMethod("get_2").
				WithOutput(operation).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().
					WithLiteral("p").
					WithVariableNamed("project").
					WithLiteral("l").
					WithVariableNamed("region").
					WithLiteral("operations").
					WithVariableNamed("operation").
					Build()).
				WithQueryParameters(),
		)

	model := api.NewTestAPI([]*api.Message{operation}, nil, []*api.Service{badService, pollerService})
	if api.AddDiscoveryLroAnnotations(model, discoveryConfig) == nil {
		t.Errorf("expected an error, got %v", badService)
	}
}
