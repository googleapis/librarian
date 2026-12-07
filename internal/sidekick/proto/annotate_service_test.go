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

package proto

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateService_RPCOrderVsRequestMessageOrder(t *testing.T) {
	// Raw method order: "get" < "getHealth".
	// Formatted names: "GetReservationSlotsGetResponse" > "GetHealth".
	// RPCs MUST follow raw method order; Request messages MUST follow sorted formatted order!
	resp := api.NewTestMessage("ReservationSlotsGetResponse")
	op := api.NewTestMessage("Operation")

	getReq := api.NewTestMessage("getRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	getHealthReq := api.NewTestMessage("getHealthRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)

	getHealth := api.NewTestMethod("getHealth").
		WithAPIVersion("2026-11-01").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("getHealth").Build()).
		WithInput(getHealthReq).
		WithOutput(op).
		WithSignatures(api.NewTestMethodSignature("project"))

	getMethod := api.NewTestMethod("get").
		WithAPIVersion("2026-11-01").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("get").Build()).
		WithInput(getReq).
		WithOutput(resp).
		WithSignatures(api.NewTestMethodSignature("project"))

	// Intentionally pass methods unsorted to verify deterministic sorting.
	svc := api.NewTestService("reservationSlots").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes(
			"https://www.googleapis.com/auth/compute.readonly",
			"https://www.googleapis.com/auth/cloud-platform",
		).
		WithMethods(getHealth, getMethod)

	model := api.NewTestAPI(
		[]*api.Message{resp, op, getReq, getHealthReq},
		nil,
		[]*api.Service{svc},
	).WithName("compute").WithVersion("v1")

	c := newCodec(&Config{})
	res, err := c.annotateService(model, svc, "google.cloud.cpp.compute.v1", nil)
	if err != nil {
		t.Fatalf("annotateService() error: %v", err)
	}

	var gotRPCOrder []string
	for _, m := range res.annotation.Methods {
		gotRPCOrder = append(gotRPCOrder, m.Name)
	}
	wantRPCOrder := []string{"GetReservationSlotsGetResponse", "GetHealth"}
	if diff := cmp.Diff(wantRPCOrder, gotRPCOrder); diff != "" {
		t.Errorf("RPC order mismatch (-want +got):\n%s", diff)
	}

	var gotReqOrder []string
	for _, msg := range res.requestMessages {
		gotReqOrder = append(gotReqOrder, msg.Name)
	}
	wantReqOrder := []string{"GetHealthRequest", "GetReservationSlotsGetResponseRequest"}
	if diff := cmp.Diff(wantReqOrder, gotReqOrder); diff != "" {
		t.Errorf("request message order mismatch (-want +got):\n%s", diff)
	}

	wantScopes := []OAuthScopeAnnotation{
		{Scope: "https://www.googleapis.com/auth/cloud-platform", IsLast: false},
		{Scope: "https://www.googleapis.com/auth/compute.readonly", IsLast: true},
	}
	if diff := cmp.Diff(wantScopes, res.annotation.OAuthScopes); diff != "" {
		t.Errorf("OAuthScopes mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateService_Error(t *testing.T) {
	c := newCodec(&Config{})
	for _, test := range []struct {
		name string
		svc  *api.Service
	}{
		{
			name: "missing default_host",
			svc: api.NewTestService("addresses").
				WithOAuthScopes("https://www.googleapis.com/auth/compute"),
		},
		{
			name: "empty oauth_scopes",
			svc: api.NewTestService("addresses").
				WithDefaultHost("compute.googleapis.com"),
		},
		{
			name: "conflicting api_version across methods",
			svc: api.NewTestService("addresses").
				WithDefaultHost("compute.googleapis.com").
				WithOAuthScopes("https://www.googleapis.com/auth/compute").
				WithMethods(
					api.NewTestMethod("a").WithAPIVersion("2025-01-01").WithVerb("GET").
						WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("a").Build()).ReturnEmpty(),
					api.NewTestMethod("b").WithAPIVersion("2026-11-01").WithVerb("GET").
						WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("b").Build()).ReturnEmpty(),
				),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model := api.NewTestAPI(nil, nil, []*api.Service{test.svc}).
				WithName("compute").WithVersion("v1")
			if _, err := c.annotateService(model, test.svc, "google.cloud.cpp.compute.v1", nil); err == nil {
				t.Error("annotateService() expected error, got nil")
			}
		})
	}
}
