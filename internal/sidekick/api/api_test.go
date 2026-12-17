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

func TestAPI(t *testing.T) {
	msg1 := NewMessageBuilder().WithName("Msg1").WithID(".test.Msg1").Build()
	msg2 := NewMessageBuilder().WithName("Msg2").WithID(".test.Msg2").Build()
	extMsg := NewMessageBuilder().WithName("ExtMsg").WithID(".ext.Msg").Build()
	en := NewEnumBuilder().WithName("En").WithID(".test.En").Build()
	extEn := NewEnumBuilder().WithName("ExtEn").WithID(".ext.En").Build()
	svc := NewServiceBuilder().WithName("Svc").WithID(".test.Svc").Build()
	r1 := NewResourceBuilder().WithType("test.googleapis.com/R1").Build()
	r2 := NewResourceBuilder().WithType("test.googleapis.com/R2").Build()

	b := NewAPIBuilder().
		WithName("test").
		WithPackageName("testpkg").
		WithTitle("Test API").
		WithDescription("Test description.").
		WithRevision("v1").
		WithVersion("v1beta1").
		WithRubyPackage("Test::V1").
		WithPhpNamespace("Test\\V1").
		WithCsharpNamespace("Test.V1").
		WithGoPackage("cloud.google.com/go/test/apiv1/testpb;testpb").
		WithMessages(msg1).
		AppendMessage(msg2).
		WithExternalMessages(extMsg).
		WithEnums(en).
		WithExternalEnums(extEn).
		WithServices(svc).
		WithResourceDefinitions(r1).
		AppendResourceDefinitions(r2).
		WithQuickstartService(svc).
		AddMessage(msg1).
		AddEnum(en).
		AddService(svc).
		AddResource(r1)
	if b.Version() != "v1beta1" {
		t.Errorf("APIBuilder.Version() = %q, want %q", b.Version(), "v1beta1")
	}
	got := b.BuildWithoutValidations()

	got.SetAnnotations("api-codec")

	want := &API{
		name:                "test",
		packageName:         "testpkg",
		title:               "Test API",
		description:         "Test description.",
		revision:            "v1",
		version:             "v1beta1",
		rubyPackage:         "Test::V1",
		phpNamespace:        "Test\\V1",
		csharpNamespace:     "Test.V1",
		goPackage:           "cloud.google.com/go/test/apiv1/testpb;testpb",
		messages:            []*Message{msg1, msg2},
		externalMessages:    []*Message{extMsg},
		enums:               []*Enum{en},
		externalEnums:       []*Enum{extEn},
		services:            []*Service{svc},
		resourceDefinitions: []*Resource{r1, r2},
		quickstartService:   svc,
		messageByID:         map[string]*Message{".test.Msg1": msg1},
		enumByID:            map[string]*Enum{".test.En": en},
		serviceByID:         map[string]*Service{".test.Svc": svc},
		methodByID:          map[string]*Method{},
		resourceByType:      map[string]*Resource{"test.googleapis.com/R1": r1},
		mapByID:             map[string]*Map{},
		codec:               "api-codec",
	}
	if diff := cmp.Diff(want, got, allowUnexported(), ignoreModels()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	gotViaGetters := &API{
		name:                got.Name(),
		packageName:         got.PackageName(),
		title:               got.Title(),
		description:         got.Description(),
		revision:            got.Revision(),
		version:             got.Version(),
		rubyPackage:         got.RubyPackage(),
		phpNamespace:        got.PhpNamespace(),
		csharpNamespace:     got.CsharpNamespace(),
		goPackage:           got.GoPackage(),
		messages:            got.Messages(),
		externalMessages:    got.ExternalMessages(),
		enums:               got.Enums(),
		externalEnums:       got.ExternalEnums(),
		services:            got.Services(),
		resourceDefinitions: got.ResourceDefinitions(),
		quickstartService:   got.QuickstartService(),
		messageByID:         map[string]*Message{".test.Msg1": got.Message(".test.Msg1")},
		enumByID:            map[string]*Enum{".test.En": got.Enum(".test.En")},
		serviceByID:         map[string]*Service{".test.Svc": got.Service(".test.Svc")},
		methodByID:          map[string]*Method{},
		resourceByType:      map[string]*Resource{"test.googleapis.com/R1": got.Resource("test.googleapis.com/R1")},
		mapByID:             map[string]*Map{},
		codec:               got.Codec(),
	}
	if diff := cmp.Diff(want, gotViaGetters, allowUnexported(), ignoreModels()); diff != "" {
		t.Fatalf("mismatch (-want +got):\n%s", diff)
	}

	gotViaGetters.messages[0] = nil
	gotViaGetters.externalMessages[0] = nil
	gotViaGetters.enums[0] = nil
	gotViaGetters.externalEnums[0] = nil
	gotViaGetters.services[0] = nil
	gotViaGetters.resourceDefinitions[0] = nil
	if got.Messages()[0] != msg1 || got.ExternalMessages()[0] != extMsg || got.Enums()[0] != en || got.ExternalEnums()[0] != extEn || got.Services()[0] != svc || got.ResourceDefinitions()[0] != r1 {
		t.Errorf("API slice getters should return defensive copies")
	}

	a2 := NewAPIBuilderFrom(got).WithName("test2").BuildWithoutValidations()
	if a2.Name() != "test2" || a2.Version() != want.version || len(a2.Messages()) != 2 || a2.Message(".test.Msg1") != msg1 {
		t.Errorf("NewAPIBuilderFrom should copy fields, maps, and slices: %+v", a2)
	}

	ann := NewAnnotatedAPI("only-codec")
	if ann.Codec() != "only-codec" {
		t.Errorf("NewAnnotatedAPI().Codec() = %v, want %q", ann.Codec(), "only-codec")
	}
}

func TestAPIBuilder_UpdatePackageNameAndBuild(t *testing.T) {
	msg := NewTestMessage("Book").WithPackage("test.v1")
	built, err := NewAPIBuilder().
		WithMessages(msg).
		AddMessage(msg).
		UpdatePackageName().
		WithOverride(ModelOverride{
			Name:        "books",
			Title:       "Books API",
			Description: "Books API docs.",
		}).
		Build()
	if err != nil {
		t.Fatalf("Build() failed: %v", err)
	}
	if built.PackageName() != "test.v1" || built.Name() != "books" || built.Title() != "Books API" || built.Description() != "Books API docs." {
		t.Errorf("unexpected built API metadata: %+v", built)
	}
}

func TestAPIBuilder_UpdatePackageName_WellKnownMixins(t *testing.T) {
	mixinLocationSvc := NewTestService("Locations").WithPackage("google.cloud.location")
	mixinIAMSvc := NewTestService("IAMPolicy").WithPackage("google.iam.v1")
	mixinLongrunningSvc := NewTestService("Operations").WithPackage("google.longrunning")
	mixinLongrunningMsg := NewTestMessage("Operation").WithPackage("google.longrunning")
	primarySvc := NewTestService("Grafeas").WithPackage("grafeas.v1")
	primaryMsg := NewTestMessage("Note").WithPackage("grafeas.v1")
	primaryEnum := NewTestEnum("NoteKind").WithPackage("grafeas.v1")

	for _, test := range []struct {
		name           string
		presetPkg      string
		services       []*Service
		messages       []*Message
		enums          []*Enum
		wantPkg        string
		skipValidation bool
	}{
		{
			name:     "mixin service before primary service selects primary",
			services: []*Service{mixinLocationSvc, primarySvc},
			wantPkg:  "grafeas.v1",
		},
		{
			name:     "primary service before mixin service selects primary",
			services: []*Service{primarySvc, mixinLocationSvc},
			wantPkg:  "grafeas.v1",
		},
		{
			name:     "mixin service with message-only primary selects message package",
			services: []*Service{mixinIAMSvc},
			messages: []*Message{primaryMsg},
			wantPkg:  "grafeas.v1",
		},
		{
			name:     "mixin service with enum-only primary selects enum package",
			services: []*Service{mixinLongrunningSvc},
			enums:    []*Enum{primaryEnum},
			wantPkg:  "grafeas.v1",
		},
		{
			name:     "standalone mixin service falls back to mixin package",
			services: []*Service{mixinLongrunningSvc},
			wantPkg:  "google.longrunning",
		},
		{
			name:     "standalone mixin message falls back to mixin package",
			messages: []*Message{mixinLongrunningMsg},
			wantPkg:  "google.longrunning",
		},
		{
			name:      "pre-set mixin package is preserved",
			presetPkg: "google.longrunning",
			services:  []*Service{primarySvc},
			wantPkg:   "google.longrunning",
			// primarySvc has package grafeas.v1 while packageName is pre-set to google.longrunning.
			skipValidation: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			built := NewAPIBuilder().
				WithPackageName(test.presetPkg).
				WithServices(test.services...).
				WithMessages(test.messages...).
				WithEnums(test.enums...).
				UpdatePackageName().
				BuildWithoutValidations()
			if diff := cmp.Diff(test.wantPkg, built.PackageName()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if !test.skipValidation {
				if err := Validate(built); err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
			}
		})
	}
}

func TestAPISetAnnotationsPanicsWhenAlreadySet(t *testing.T) {
	a := NewAPIBuilder().BuildWithoutValidations()
	a.SetAnnotations("first")
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling SetAnnotations a second time, got none")
		}
	}()
	a.SetAnnotations("second")
}
