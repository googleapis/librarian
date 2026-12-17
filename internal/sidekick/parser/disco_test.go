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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
	"github.com/googleapis/librarian/internal/sources"
)

func TestDisco_Parse(t *testing.T) {
	cfg := &ModelConfig{
		// Mixing Compute and Secret Manager like this is fine in tests.
		SpecificationSource: discoSourceFile,
		ServiceConfig:       secretManagerYamlFullPath,
	}
	got, err := ParseDisco(cfg)
	if err != nil {
		t.Fatal(err)
	}
	wantName := "secretmanager"
	wantTitle := "Secret Manager API"
	wantDescription := "Stores sensitive data such as API keys, passwords, and certificates.\nProvides convenience while improving security."
	wantPackageName := "google.cloud.secretmanager.v1"
	if got.Name() != wantName {
		t.Errorf("want = %q; got = %q", wantName, got.Name())
	}
	if got.Title() != wantTitle {
		t.Errorf("want = %q; got = %q", wantTitle, got.Title())
	}
	if diff := cmp.Diff(wantDescription, got.Description()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if got.PackageName() != wantPackageName {
		t.Errorf("want = %q; got = %q", wantPackageName, got.PackageName())
	}
}

func TestDisco_FindSources(t *testing.T) {
	cfg := ModelConfig{
		SpecificationSource: discoSourceFileRelative,
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: mainTestdataDir,
			},
			ActiveRoots: []string{"undefined", "googleapis"},
		},
	}
	got, err := ParseDisco(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	wantName := "compute"
	wantTitle := "Compute Engine API"
	wantDescription := "Creates and runs virtual machines on Google Cloud Platform. "
	if got.Name() != wantName {
		t.Errorf("want = %q; got = %q", wantName, got.Name())
	}
	if got.Title() != wantTitle {
		t.Errorf("want = %q; got = %q", wantTitle, got.Title())
	}
	if diff := cmp.Diff(wantDescription, got.Description()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

}

func TestDisco_ParseNoServiceConfig(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationSource: discoSourceFile,
	}
	got, err := ParseDisco(cfg)
	if err != nil {
		t.Fatal(err)
	}
	wantName := "compute"
	wantTitle := "Compute Engine API"
	wantDescription := "Creates and runs virtual machines on Google Cloud Platform. "
	if got.Name() != wantName {
		t.Errorf("want = %q; got = %q", wantName, got.Name())
	}
	if got.Title() != wantTitle {
		t.Errorf("want = %q; got = %q", wantTitle, got.Title())
	}
	if diff := cmp.Diff(wantDescription, got.Description()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDisco_ParsePagination(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationSource: discoSourceFile,
	}
	model, err := ParseDisco(cfg)
	if err != nil {
		t.Fatal(err)
	}
	api.UpdateMethodPagination(nil, model)
	wantID := "..zones.list"
	got := model.Method(wantID)
	if got == nil {
		t.Fatalf("expected method %s in the API model", wantID)
	}
	wantPagination := api.NewTestField("pageToken").
		WithID("..zones.listRequest.pageToken").
		WithType(api.TypezString).
		WithTypezID("string").
		WithOptional()
	if diff := cmp.Diff(wantPagination, got.Pagination(), apitest.AllowUnexported(), apitest.IgnoreModels(), apitest.IgnoreFieldNames("documentation")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDisco_ParsePaginationAggregate(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationSource: discoSourceFile,
	}
	model, err := ParseDisco(cfg)
	if err != nil {
		t.Fatal(err)
	}
	api.UpdateMethodPagination(nil, model)
	wantID := "..machineTypes.aggregatedList"
	got := model.Method(wantID)
	if got == nil {
		t.Fatalf("expected method %s in the API model", wantID)
	}
	wantPagination := api.NewTestField("pageToken").
		WithID("..machineTypes.aggregatedListRequest.pageToken").
		WithType(api.TypezString).
		WithTypezID("string").
		WithOptional()
	if diff := cmp.Diff(wantPagination, got.Pagination(), apitest.AllowUnexported(), apitest.IgnoreModels(), apitest.IgnoreFieldNames("documentation")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDisco_ParseDeprecatedEnum(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationSource: discoSourceFile,
	}
	model, err := ParseDisco(cfg)
	if err != nil {
		t.Fatal(err)
	}
	wantEnum := api.NewTestEnum("code").
		WithID("..AcceleratorTypeAggregatedList.warning.code")
	got := model.Enum(wantEnum.ID())
	if got == nil {
		t.Fatalf("expected method %s in the API model", wantEnum.ID())
	}
	if len(got.Values()) < 7 {
		t.Fatalf("expected at least 7 values in the enum value list, got=%v", got)
	}
	if !got.Values()[6].Deprecated() {
		t.Errorf("expected a deprecated enum value, got=%v", got.Values()[6])
	}
}

func TestDisco_ParseBadFiles(t *testing.T) {
	for _, cfg := range []*ModelConfig{
		{SpecificationSource: "-invalid-file-name-", ServiceConfig: secretManagerYamlFullPath},
		{SpecificationSource: discoSourceFile, ServiceConfig: "-invalid-file-name-"},
		{SpecificationSource: secretManagerYamlFullPath, ServiceConfig: secretManagerYamlFullPath},
	} {
		if got, err := ParseDisco(cfg); err == nil {
			t.Fatalf("expected error with missing source file, got=%v", got)
		}
	}
}

func TestDisco_SourceLocationPreservesRelativePath(t *testing.T) {
	cfg := &ModelConfig{
		SpecificationFormat: config.SpecDiscovery,
		SpecificationSource: discoSourceFileRelative,
		ServiceConfig:       secretManagerYamlFullPath,
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: mainTestdataDir,
			},
			ActiveRoots: []string{"googleapis"},
		},
	}
	model, err := CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	zone := model.Service(".google.cloud.secretmanager.v1.zones")
	if zone == nil {
		t.Fatal("missing service .google.cloud.secretmanager.v1.zones")
	}
	loc := zone.SourceLocation()
	if loc.File != discoSourceFileRelative || loc.Line <= 0 {
		t.Errorf("zones.SourceLocation() = %+v, want File=%q and Line > 0", loc, discoSourceFileRelative)
	}
	meth := model.Method(".google.cloud.secretmanager.v1.zones.get")
	if meth == nil {
		t.Fatal("missing method .google.cloud.secretmanager.v1.zones.get")
	}
	mLoc := meth.SourceLocation()
	if mLoc.File != discoSourceFileRelative || mLoc.Line <= loc.Line {
		t.Errorf("zones.get.SourceLocation() = %+v, want File=%q and Line > %d", mLoc, discoSourceFileRelative, loc.Line)
	}
}
