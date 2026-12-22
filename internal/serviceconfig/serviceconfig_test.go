// Copyright 2024 Google LLC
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

package serviceconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/testing/protocmp"
)

const googleapisDir = "../testdata/googleapis"

func TestRead(t *testing.T) {
	got, err := Read(filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := &Service{
		Name:  "secretmanager.googleapis.com",
		Title: "Secret Manager API",
		Documentation: &Documentation{
			Summary: "Stores sensitive data such as API keys, passwords, and certificates.\nProvides convenience while improving security.",
		},
	}
	opts := cmp.Options{
		protocmp.Transform(),
		protocmp.IgnoreFields(&Service{}, "apis", "authentication", "config_version", "http", "publishing"),
		protocmp.IgnoreFields(&Documentation{}, "overview", "rules"),
	}
	if diff := cmp.Diff(want, got, opts); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// TestNoGenprotoServiceConfigImports verifies that the genproto serviceconfig
// dependency is isolated to this package.
func TestNoGenprotoServiceConfigImports(t *testing.T) {
	const genprotoImport = "google.golang.org/genproto/googleapis/api/serviceconfig"
	root := filepath.Join("..", "..")

	var violations []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil ||
			!strings.HasSuffix(path, ".go") ||
			strings.Contains(path, "/vendor/") ||
			strings.Contains(path, "/testdata/") ||
			strings.Contains(path, "internal/serviceconfig/") {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.Contains(string(content), genprotoImport) {
			relPath, _ := filepath.Rel(root, path)
			violations = append(violations, relPath)
		}
		return nil
	})
	if len(violations) > 0 {
		t.Errorf("Found %d file(s) importing %q outside of internal/serviceconfig:\n  %s",
			len(violations), genprotoImport, strings.Join(violations, "\n  "))
	}
}

func TestFind(t *testing.T) {
	for _, test := range []struct {
		name    string
		api     string
		want    *API
		wantErr bool
	}{
		{
			name: "found with title",
			api:  "google/cloud/secretmanager/v1",
			want: &API{
				Description:      "Stores sensitive data such as API keys, passwords, and certificates.\nProvides convenience while improving security.",
				Path:             "google/cloud/secretmanager/v1",
				ServiceConfig:    "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				NewIssueURI:      "https://issuetracker.google.com/issues/new?component=784854&template=1380926",
				DocumentationURI: "https://cloud.google.com/secret-manager/docs/overview",
				OpenAPI:          "testdata/secretmanager_openapi_v1.json",
				ServiceName:      "secretmanager.googleapis.com",
				ShortName:        "secretmanager",
				Title:            "Secret Manager API",
			},
		},
		{
			name: "not service config has title override",
			api:  "google/cloud/orgpolicy/v1",
			want: &API{
				Path:             "google/cloud/orgpolicy/v1",
				Title:            "Organization Policy Types",
				DocumentationURI: "https://cloud.google.com/resource-manager/docs/organization-policy/overview",
			},
		},
		{
			name: "directory does not exist",
			api:  "google/cloud/nonexistent/v1",
			want: &API{
				Path: "google/cloud/nonexistent/v1",
			},
			wantErr: true,
		},
		{
			name: "service config override",
			api:  "google/cloud/aiplatform/v1/schema/predict/instance",
			want: &API{
				Path:                 "google/cloud/aiplatform/v1/schema/predict/instance",
				ServiceConfig:        "google/cloud/aiplatform/v1/schema/aiplatform_v1.yaml",
				ServiceName:          "aiplatform.googleapis.com",
				ShortName:            "aiplatform",
				Title:                "Vertex AI API",
				Transports:           map[string]Transport{config.LanguagePython: GRPC},
				SkipRESTNumericEnums: []string{"python"},
			},
		},
		{
			name: "openapi",
			api:  "testdata/secretmanager_openapi_v1.json",
			want: &API{
				Description:      "Stores sensitive data such as API keys, passwords, and certificates.\nProvides convenience while improving security.",
				Path:             "google/cloud/secretmanager/v1",
				OpenAPI:          "testdata/secretmanager_openapi_v1.json",
				ServiceConfig:    "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Title:            "Secret Manager API",
				NewIssueURI:      "https://issuetracker.google.com/issues/new?component=784854&template=1380926",
				DocumentationURI: "https://cloud.google.com/secret-manager/docs/overview",
				ServiceName:      "secretmanager.googleapis.com",
				ShortName:        "secretmanager",
			},
		},
		{
			name: "discovery",
			api:  "discoveries/compute.v1.json",
			want: &API{
				Description:          "Compute Engine is an infrastructure as a service (IaaS) product that offers self-managed virtual machine (VM) instances and bare metal instances.",
				Discovery:            "discoveries/compute.v1.json",
				DocumentationURI:     "https://cloud.google.com/compute/",
				NewIssueURI:          "https://issuetracker.google.com/issues/new?component=187134&template=0",
				Path:                 "google/cloud/compute/v1",
				ServiceConfig:        "google/cloud/compute/v1/compute_v1.yaml",
				ServiceName:          "compute.googleapis.com",
				ShortName:            "compute",
				Title:                "Google Compute Engine API",
				Transports:           map[string]Transport{config.LanguageAll: Rest},
				SkipRESTNumericEnums: []string{"all"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Find(googleapisDir, test.api, config.LanguageGo)
			if err != nil {
				if !test.wantErr {
					t.Fatal(err)
				}
				return
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFindGRPCServiceConfig(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want string
	}{
		{
			name: "found",
			path: "google/cloud/secretmanager/v1",
			want: "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
		},
		{
			name: "not found",
			path: "google/cloud/orgpolicy/v1",
			want: "",
		},
		{
			name: "directory does not exist",
			path: "google/cloud/nonexistent/v1",
			want: "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := FindGRPCServiceConfig(googleapisDir, test.path)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestFindGRPCServiceConfigMultipleFiles(t *testing.T) {
	dir := t.TempDir()
	apiPath := "google/example/v1"
	apiDir := filepath.Join(dir, apiPath)
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"foo_grpc_service_config.json", "bar_grpc_service_config.json"} {
		if err := os.WriteFile(filepath.Join(apiDir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, err := FindGRPCServiceConfig(dir, apiPath)
	if err == nil {
		t.Fatal("expected error for multiple gRPC service config files")
	}
}

func TestFindGAPICConfig(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want string
	}{
		{
			name: "found",
			path: "google/cloud/secretmanager/v1",
			want: "google/cloud/secretmanager/v1/secretmanager_gapic.yaml",
		},
		{
			name: "not found",
			path: "google/cloud/orgpolicy/v1",
			want: "",
		},
		{
			name: "directory does not exist",
			path: "google/cloud/nonexistent/v1",
			want: "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := FindGAPICConfig(googleapisDir, test.path)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestFindGAPICConfigMultipleFiles(t *testing.T) {
	dir := t.TempDir()
	apiPath := "google/example/v1"
	apiDir := filepath.Join(dir, apiPath)
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"foo_gapic.yaml", "bar_gapic.yaml"} {
		if err := os.WriteFile(filepath.Join(apiDir, name), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, err := FindGAPICConfig(dir, apiPath)
	if err == nil {
		t.Fatal("expected error for multiple GAPIC config files")
	}
}

func TestPopulateFromServiceConfig(t *testing.T) {
	for _, test := range []struct {
		name string
		api  *API
		cfg  *Service
		want *API
	}{
		{
			name: "populate everything from service config",
			api:  &API{},
			cfg: &Service{
				Title: "service config title",
				Publishing: &annotations.Publishing{
					DocumentationUri: "service config doc uri",
					NewIssueUri:      "service config new issue uri",
					ApiShortName:     "service config short name",
				},
			},
			want: &API{
				Title:            "service config title",
				DocumentationURI: "service config doc uri",
				NewIssueURI:      "service config new issue uri",
				ShortName:        "service config short name",
			},
		},
		{
			name: "no publishing",
			api: &API{
				DocumentationURI: "override doc uri",
			},
			cfg: &Service{
				Title: "service config title",
			},
			want: &API{
				Title:            "service config title",
				DocumentationURI: "override doc uri",
			},
		},
		{
			name: "everything overridden",
			api: &API{
				Title:            "override title",
				DocumentationURI: "override doc uri",
				NewIssueURI:      "override new issue uri",
				ShortName:        "override short name",
			},
			cfg: &Service{
				Title: "service config title",
				Publishing: &annotations.Publishing{
					DocumentationUri: "service config doc uri",
					NewIssueUri:      "service config new issue uri",
					ApiShortName:     "service config short name",
				},
			},
			want: &API{
				Title:            "override title",
				DocumentationURI: "override doc uri",
				NewIssueURI:      "override new issue uri",
				ShortName:        "override short name",
			},
		},
		{
			name: "default short name",
			api:  &API{},
			cfg: &Service{
				Name: "accessapproval.googleapis.com",
			},
			want: &API{
				ServiceName: "accessapproval.googleapis.com",
				ShortName:   "accessapproval",
			},
		},
		{
			name: "shortname from service config",
			api:  &API{},
			cfg: &Service{
				Publishing: &annotations.Publishing{
					ApiShortName: "short name from service",
				},
			},
			want: &API{
				ShortName: "short name from service",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := populateFromServiceConfig(test.api, test.cfg)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSortAPIs(t *testing.T) {
	for _, test := range []struct {
		name string
		apis []*config.API
		want []string
	}{
		{
			name: "stable before unstable",
			apis: []*config.API{
				{Path: "google/cloud/secretmanager/v1beta1"},
				{Path: "google/cloud/secretmanager/v1"},
			},
			want: []string{
				"google/cloud/secretmanager/v1",
				"google/cloud/secretmanager/v1beta1",
			},
		},
		{
			name: "higher stable version before lower",
			apis: []*config.API{
				{Path: "google/cloud/secretmanager/v1"},
				{Path: "google/cloud/secretmanager/v2"},
			},
			want: []string{
				"google/cloud/secretmanager/v2",
				"google/cloud/secretmanager/v1",
			},
		},
		{
			name: "higher unstable version before lower (string comparison)",
			apis: []*config.API{
				{Path: "google/cloud/secretmanager/v1beta2"},
				{Path: "google/cloud/secretmanager/v1beta1"},
			},
			want: []string{
				"google/cloud/secretmanager/v1beta2",
				"google/cloud/secretmanager/v1beta1",
			},
		},
		{
			name: "no version (lower depth before higher)",
			apis: []*config.API{
				{Path: "google/cloud/secretmanager/v1/subpath"},
				{Path: "google/cloud/secretmanager"},
			},
			want: []string{
				"google/cloud/secretmanager",
				"google/cloud/secretmanager/v1/subpath",
			},
		},
		{
			name: "version before no version",
			apis: []*config.API{
				{Path: "google/cloud/secretmanager"},
				{Path: "google/cloud/secretmanager/v1"},
			},
			want: []string{
				"google/cloud/secretmanager/v1",
				"google/cloud/secretmanager",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			SortAPIs(test.apis)
			var got []string
			for _, api := range test.apis {
				got = append(got, api.Path)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestExtractMixins(t *testing.T) {
	dir := t.TempDir()
	writeSvcCfg := func(apiPath, filename, body string) {
		t.Helper()
		fullDir := filepath.Join(dir, apiPath)
		if err := os.MkdirAll(fullDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(fullDir, filename), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeSvcCfg("google/example/both/v1", "both_v1.yaml", `type: google.api.Service
config_version: 3
name: both.googleapis.com
apis:
- name: google.example.both.v1.BothService
- name: google.iam.v1.IAMPolicy
- name: google.cloud.location.Locations
`)
	writeSvcCfg("google/cloud/location", "location.yaml", `type: google.api.Service
config_version: 3
name: location.googleapis.com
apis:
- name: google.cloud.location.Locations
- name: google.iam.v1.IAMPolicy
`)
	writeSvcCfg("google/iam/v1", "iam_v1.yaml", `type: google.api.Service
config_version: 3
name: iam.googleapis.com
apis:
- name: google.iam.v1.IAMPolicy
`)

	for _, test := range []struct {
		name    string
		apiPath string
		want    []string
	}{
		{
			name:    "both mixins sorted",
			apiPath: "google/example/both/v1",
			want: []string{
				"google.cloud.location.Locations",
				"google.iam.v1.IAMPolicy",
			},
		},
		{
			name:    "skips self-owned locations",
			apiPath: "google/cloud/location",
			want: []string{
				"google.iam.v1.IAMPolicy",
			},
		},
		{
			name:    "skips self-owned iam",
			apiPath: "google/iam/v1",
			want:    nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := extractMixins(dir, test.apiPath, config.LanguageJava)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveMixinProtos(t *testing.T) {
	dir := t.TempDir()
	apiDir := filepath.Join(dir, "google/example/v1")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(apiDir, "example_v1.yaml"), []byte(`type: google.api.Service
config_version: 3
name: example.googleapis.com
apis:
- name: google.example.v1.ExampleService
- name: google.cloud.location.Locations
- name: google.iam.v1.IAMPolicy
`), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name   string
		mixins *[]string
		want   []string
	}{
		{
			name: "derives from service config when nil",
			want: []string{"google/cloud/location/locations.proto", "google/iam/v1/iam_policy.proto"},
		},
		{
			name:   "explicit empty list suppresses derivation",
			mixins: &[]string{},
			want:   nil,
		},
		{
			name:   "explicit override wins over service config",
			mixins: &[]string{"google.iam.v1.IAMPolicy"},
			want:   []string{"google/iam/v1/iam_policy.proto"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := &config.API{Path: "google/example/v1", Mixins: test.mixins}
			got, err := ResolveMixinProtos(dir, api, config.LanguageJava)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveMixinProtos_Googleapis(t *testing.T) {
	for _, test := range []struct {
		name    string
		apiPath string
		want    []string
	}{
		{
			name:    "locations mixin (developerconnect)",
			apiPath: "google/cloud/developerconnect/v1",
			want: []string{
				"google/cloud/location/locations.proto",
			},
		},
		{
			name:    "locations mixin (secretmanager)",
			apiPath: "google/cloud/secretmanager/v1",
			want: []string{
				"google/cloud/location/locations.proto",
			},
		},
		{
			name:    "no mixins (dataproc)",
			apiPath: "google/cloud/dataproc/v1",
			want:    nil,
		},
		{
			name:    "nonexistent api",
			apiPath: "google/cloud/nonexistent/v1",
			want:    nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := &config.API{Path: test.apiPath}
			got, err := ResolveMixinProtos(googleapisDir, api, config.LanguageGo)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveMixinProtos_Error(t *testing.T) {
	invalidDir := t.TempDir()
	apiDir := filepath.Join(invalidDir, "google/example/v1")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Write an invalid service config (invalid YAML but has correct type header).
	content := []byte("type: google.api.Service\ninvalid: { {\n")
	if err := os.WriteFile(filepath.Join(apiDir, "example_v1.yaml"), content, 0o644); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name    string
		root    string
		mixins  *[]string
		wantErr error
	}{
		{
			name:    "unknown mixin",
			root:    t.TempDir(),
			mixins:  &[]string{"google.example.v1.Unknown"},
			wantErr: ErrUnknownMixin,
		},
		{
			name:    "invalid service config",
			root:    invalidDir,
			wantErr: ErrReadServiceConfig,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := &config.API{Path: "google/example/v1", Mixins: test.mixins}
			_, gotErr := ResolveMixinProtos(test.root, api, config.LanguageJava)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("ResolveMixinProtos() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestCheckRedundantMixinProtos(t *testing.T) {
	for _, test := range []struct {
		name             string
		mixinProtos      []string
		additionalProtos []string
	}{
		{
			name:             "no mixins",
			additionalProtos: []string{"google/cloud/location/locations.proto"},
		},
		{
			name:        "no additional protos",
			mixinProtos: []string{"google/cloud/location/locations.proto"},
		},
		{
			name:             "no duplicates",
			mixinProtos:      []string{"google/cloud/location/locations.proto"},
			additionalProtos: []string{"google/cloud/common_resources.proto"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := CheckRedundantMixinProtos(test.mixinProtos, test.additionalProtos); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCheckRedundantMixinProtos_Error(t *testing.T) {
	mixinProtos := []string{"google/cloud/location/locations.proto", "google/iam/v1/iam_policy.proto"}
	additionalProtos := []string{"google/cloud/common_resources.proto", "google/iam/v1/iam_policy.proto"}
	gotErr := CheckRedundantMixinProtos(mixinProtos, additionalProtos)
	if !errors.Is(gotErr, ErrRedundantMixinProto) {
		t.Errorf("CheckRedundantMixinProtos() error = %v, wantErr %v", gotErr, ErrRedundantMixinProto)
	}
}
