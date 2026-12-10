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

package api

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestService(t *testing.T) {
	m1 := NewMethodBuilder().WithName("M1").Build()
	m2 := NewMethodBuilder().WithName("M2").Build()
	model := NewAPIBuilder().WithName("test").BuildWithoutValidations()

	b := NewServiceBuilder().
		WithName("BookService").
		WithID(".test.BookService").
		WithPackage("test").
		WithDocumentation("Service docs.").
		WithDefaultHost("test.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/cloud-platform", "https://www.googleapis.com/auth/compute").
		WithDeprecated(true).
		WithMethods(m1).
		AddMethod(m2).
		WithModel(model).
		WithQuickstartMethod(m1)

	if diff := cmp.Diff([]string{
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/compute",
	}, b.OAuthScopes()); diff != "" {
		t.Errorf("ServiceBuilder.OAuthScopes() mismatch (-want +got):\n%s", diff)
	}

	got := b.Build()
	if got != b.Build() {
		t.Errorf("ServiceBuilder.Build() should preserve pointer identity")
	}

	got.SetAnnotations("svc-codec")

	want := &Service{
		name:          "BookService",
		id:            ".test.BookService",
		packagez:      "test",
		documentation: "Service docs.",
		defaultHost:   "test.googleapis.com",
		oauthScopes: []string{
			"https://www.googleapis.com/auth/cloud-platform",
			"https://www.googleapis.com/auth/compute",
		},
		deprecated:       true,
		methods:          []*Method{m1, m2},
		model:            model,
		quickstartMethod: m1,
		codec:            "svc-codec",
	}
	if diff := cmp.Diff(want, got, allowUnexported()); diff != "" {
		t.Errorf("Service mismatch (-want +got):\n%s", diff)
	}
	if got.Name() != want.name || got.ID() != want.id || got.Package() != want.packagez || got.Documentation() != want.documentation || got.DefaultHost() != want.defaultHost || !got.Deprecated() {
		t.Errorf("unexpected Service scalars: %+v", got)
	}
	if got.Model() != model || got.QuickstartMethod() != m1 || got.Codec() != "svc-codec" {
		t.Errorf("unexpected Service pointers: %+v", got)
	}
	scopes := got.OAuthScopes()
	if diff := cmp.Diff(want.oauthScopes, scopes); diff != "" {
		t.Errorf("Service.OAuthScopes() mismatch (-want +got):\n%s", diff)
	}
	scopes[0] = "mutated"
	if got.OAuthScopes()[0] != want.oauthScopes[0] {
		t.Errorf("Service.OAuthScopes() getter should return a defensive copy")
	}
	methods := got.Methods()
	if len(methods) != 2 || methods[0] != m1 || methods[1] != m2 {
		t.Errorf("Service slice inputs were not cloned")
	}

	methods[0] = nil
	if got.Methods()[0] != m1 {
		t.Errorf("Service.Methods() getter should return a defensive copy")
	}
}

func TestService_Clone(t *testing.T) {
	if (*Service)(nil).Clone() != nil {
		t.Errorf("(*Service)(nil).Clone() should return nil")
	}

	m1 := NewMethodBuilder().WithName("M1").Build()
	m2 := NewMethodBuilder().WithName("M2").Build()
	model := NewTestAPI(nil, nil, nil)

	orig := NewServiceBuilder().
		WithName("BookService").
		WithID(".test.BookService").
		WithPackage("test").
		WithDocumentation("Service docs.").
		WithDefaultHost("test.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/cloud-platform").
		WithDeprecated(true).
		WithMethods(m1, m2).
		WithModel(model).
		WithQuickstartMethod(m1).
		Build()
	orig.SetAnnotations("svc-codec")

	cloned := orig.Clone()
	if cloned == nil {
		t.Fatal("Service.Clone() returned nil")
	}
	if cloned == orig {
		t.Errorf("Service.Clone() should return a new instance pointer")
	}
	if cloned.Codec() != nil {
		t.Errorf("Service.Clone() should clear Codec, got %v", cloned.Codec())
	}
	if diff := cmp.Diff(orig.OAuthScopes(), cloned.OAuthScopes()); diff != "" {
		t.Errorf("Service.Clone() OAuthScopes mismatch (-want +got):\n%s", diff)
	}
	orig.oauthScopes[0] = "mutated"
	if cloned.OAuthScopes()[0] != "https://www.googleapis.com/auth/cloud-platform" {
		t.Errorf("Service.Clone() should defensively copy OAuthScopes, got %v", cloned.OAuthScopes())
	}
	clonedMethods := cloned.Methods()
	if len(clonedMethods) != 2 {
		t.Fatalf("expected 2 cloned methods, got %d", len(clonedMethods))
	}
	if clonedMethods[0] == m1 || clonedMethods[1] == m2 {
		t.Errorf("cloned methods should be new instances, not original pointers")
	}
	if clonedMethods[0].Service() != cloned || clonedMethods[1].Service() != cloned {
		t.Errorf("cloned methods should point to the cloned service")
	}
	if cloned.QuickstartMethod() == m1 {
		t.Errorf("cloned QuickstartMethod should point to the cloned method, not the original")
	}
	if cloned.QuickstartMethod() != clonedMethods[0] {
		t.Errorf("cloned QuickstartMethod should point to the corresponding cloned method")
	}
}

func TestServiceSetAnnotationsPanicsWhenAlreadySet(t *testing.T) {
	s := NewServiceBuilder().Build()
	s.SetAnnotations("first")
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling SetAnnotations a second time, got none")
		}
	}()
	s.SetAnnotations("second")
}

func TestService_WithOAuthScopes(t *testing.T) {
	in := []string{
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/compute.readonly",
	}
	s := NewTestService("Zones").WithOAuthScopes(in...)
	in[0] = "mutated-input"
	want := []string{
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/compute.readonly",
	}
	if diff := cmp.Diff(want, s.OAuthScopes()); diff != "" {
		t.Errorf("Service.WithOAuthScopes() mismatch (-want +got):\n%s", diff)
	}
}
