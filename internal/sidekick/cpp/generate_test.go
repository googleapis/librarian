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
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerate_Gating(t *testing.T) {
	for _, test := range []struct {
		name      string
		svcCfg    *config.CppService
		services  []*api.Service
		wantFiles []string
	}{
		{
			name: "all 43 files enabled",
			svcCfg: &config.CppService{
				ServiceProtoPath:            "google/cloud/secretmanager/v1/service.proto",
				ProductPath:                 "google/cloud/secretmanager/v1",
				CopyrightYear:               "2021",
				GenerateRestTransport:       true,
				GenerateRoundRobinDecorator: true,
				RetryableStatusCodes:        []string{"kUnavailable"},
			},
			services: []*api.Service{
				api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1"),
			},
			wantFiles: []string{
				"internal/secret_manager_auth_decorator.cc",
				"internal/secret_manager_auth_decorator.h",
				"internal/secret_manager_connection_impl.cc",
				"internal/secret_manager_connection_impl.h",
				"internal/secret_manager_logging_decorator.cc",
				"internal/secret_manager_logging_decorator.h",
				"internal/secret_manager_metadata_decorator.cc",
				"internal/secret_manager_metadata_decorator.h",
				"internal/secret_manager_option_defaults.cc",
				"internal/secret_manager_option_defaults.h",
				"internal/secret_manager_rest_connection_impl.cc",
				"internal/secret_manager_rest_connection_impl.h",
				"internal/secret_manager_rest_logging_decorator.cc",
				"internal/secret_manager_rest_logging_decorator.h",
				"internal/secret_manager_rest_metadata_decorator.cc",
				"internal/secret_manager_rest_metadata_decorator.h",
				"internal/secret_manager_rest_stub.cc",
				"internal/secret_manager_rest_stub.h",
				"internal/secret_manager_rest_stub_factory.cc",
				"internal/secret_manager_rest_stub_factory.h",
				"internal/secret_manager_retry_traits.h",
				"internal/secret_manager_round_robin_decorator.cc",
				"internal/secret_manager_round_robin_decorator.h",
				"internal/secret_manager_sources.cc",
				"internal/secret_manager_stub.cc",
				"internal/secret_manager_stub.h",
				"internal/secret_manager_stub_factory.cc",
				"internal/secret_manager_stub_factory.h",
				"internal/secret_manager_tracing_connection.cc",
				"internal/secret_manager_tracing_connection.h",
				"internal/secret_manager_tracing_stub.cc",
				"internal/secret_manager_tracing_stub.h",
				"mocks/mock_secret_manager_connection.h",
				"samples/secret_manager_client_samples.cc",
				"secret_manager_client.cc",
				"secret_manager_client.h",
				"secret_manager_connection.cc",
				"secret_manager_connection.h",
				"secret_manager_connection_idempotency_policy.cc",
				"secret_manager_connection_idempotency_policy.h",
				"secret_manager_options.h",
				"secret_manager_rest_connection.cc",
				"secret_manager_rest_connection.h",
			},
		},
		{
			name: "rest only without retry traits",
			svcCfg: &config.CppService{
				ServiceProtoPath:      "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:           "google/cloud/compute/disks/v1",
				CopyrightYear:         "2023",
				GenerateGrpcTransport: new(false),
				GenerateRestTransport: true,
			},
			services: []*api.Service{
				api.NewTestService("Disks").WithPackage("google.cloud.cpp.compute.disks.v1"),
			},
			wantFiles: []string{
				"disks_client.cc",
				"disks_client.h",
				"disks_connection.cc",
				"disks_connection.h",
				"disks_connection_idempotency_policy.cc",
				"disks_connection_idempotency_policy.h",
				"disks_options.h",
				"disks_rest_connection.cc",
				"disks_rest_connection.h",
				"internal/disks_option_defaults.cc",
				"internal/disks_option_defaults.h",
				"internal/disks_rest_connection_impl.cc",
				"internal/disks_rest_connection_impl.h",
				"internal/disks_rest_logging_decorator.cc",
				"internal/disks_rest_logging_decorator.h",
				"internal/disks_rest_metadata_decorator.cc",
				"internal/disks_rest_metadata_decorator.h",
				"internal/disks_rest_stub.cc",
				"internal/disks_rest_stub.h",
				"internal/disks_rest_stub_factory.cc",
				"internal/disks_rest_stub_factory.h",
				"internal/disks_sources.cc",
				"internal/disks_tracing_connection.cc",
				"internal/disks_tracing_connection.h",
				"mocks/mock_disks_connection.h",
				"samples/disks_client_samples.cc",
			},
		},
		{
			name: "omit client connection and stub factory",
			svcCfg: &config.CppService{
				ServiceProtoPath: "google/storage/v2/storage.proto",
				ProductPath:      "google/cloud/storage",
				CopyrightYear:    "2022",
				OmitClient:       true,
				OmitConnection:   true,
				OmitStubFactory:  true,
			},
			services: []*api.Service{
				api.NewTestService("Storage").WithPackage("google.storage.v2"),
			},
			wantFiles: []string{
				"internal/storage_auth_decorator.cc",
				"internal/storage_auth_decorator.h",
				"internal/storage_logging_decorator.cc",
				"internal/storage_logging_decorator.h",
				"internal/storage_metadata_decorator.cc",
				"internal/storage_metadata_decorator.h",
				"internal/storage_stub.cc",
				"internal/storage_stub.h",
				"internal/storage_tracing_stub.cc",
				"internal/storage_tracing_stub.h",
			},
		},
		{
			name: "omitted service produces no files",
			svcCfg: &config.CppService{
				ServiceProtoPath: "google/cloud/test/v1/test.proto",
				ProductPath:      "google/cloud/test/v1",
				CopyrightYear:    "2026",
				OmittedServices:  []string{"SkippedService"},
			},
			services: []*api.Service{
				api.NewTestService("SkippedService").WithPackage("google.cloud.test.v1"),
			},
			wantFiles: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model := api.NewTestAPI(nil, nil, test.services)
			if err := Generate(t.Context(), model, outDir, test.svcCfg); err != nil {
				t.Fatal(err)
			}
			gotFiles := collectFiles(t, outDir)
			if diff := cmp.Diff(test.wantFiles, gotFiles); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerate_Content(t *testing.T) {
	outDir := t.TempDir()
	svc := api.NewTestService("SecretManagerService").WithPackage("google.cloud.secretmanager.v1")
	model := api.NewTestAPI(nil, nil, []*api.Service{svc})
	svcCfg := &config.CppService{
		ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
		ProductPath:      "google/cloud/secretmanager/v1",
		CopyrightYear:    "2021",
	}
	if err := Generate(t.Context(), model, outDir, svcCfg); err != nil {
		t.Fatal(err)
	}

	wantLicense2021 := expectedLicenseHeader("2021", "google/cloud/secretmanager/v1/service.proto")
	wantLicense2024 := expectedLicenseHeader("2024", "google/cloud/secretmanager/v1/service.proto")

	for _, test := range []struct {
		name    string
		relPath string
		want    string
	}{
		{
			name:    "header file has license banner and header guards",
			relPath: "secret_manager_client.h",
			want: wantLicense2021 + "\n" +
				"#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n" +
				"#define GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n\n" +
				"#endif  // GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_SECRET_MANAGER_CLIENT_H\n",
		},
		{
			name:    "source file has license and banner",
			relPath: "secret_manager_client.cc",
			want:    wantLicense2021,
		},
		{
			name:    "sources file clamps copyright year to 2024",
			relPath: "internal/secret_manager_sources.cc",
			want:    wantLicense2024,
		},
		{
			name:    "mock header guard includes mocks directory",
			relPath: "mocks/mock_secret_manager_connection.h",
			want: wantLicense2021 + "\n" +
				"#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n" +
				"#define GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n\n" +
				"#endif  // GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_MOCKS_MOCK_SECRET_MANAGER_CONNECTION_H\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotBytes, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(test.relPath)))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(gotBytes)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerate_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		model   *api.API
		outdir  string
		svcCfg  *config.CppService
		wantErr error
	}{
		{
			name:    "nil model",
			model:   nil,
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{ProductPath: "google/cloud/test/v1"},
			wantErr: ErrMissingModel,
		},
		{
			name:    "nil service config",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  nil,
			wantErr: ErrMissingServiceConfig,
		},
		{
			name:    "missing product path",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{},
			wantErr: ErrMissingProductPath,
		},
		{
			name:    "escaping product path",
			model:   api.NewTestAPI(nil, nil, nil),
			outdir:  t.TempDir(),
			svcCfg:  &config.CppService{ProductPath: "../escape"},
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "mapped service name escaping outdir",
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("Evil").WithPackage("google.cloud.test.v1"),
			}),
			outdir: t.TempDir(),
			svcCfg: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Evil": "../../outside"},
			},
			wantErr: ErrOutputPathEscape,
		},
		{
			name: "empty outdir",
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("WidgetService").WithPackage("google.cloud.test.v1"),
			}),
			outdir:  "",
			svcCfg:  &config.CppService{ProductPath: "google/cloud/test/v1"},
			wantErr: ErrOutputPathEscape,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := Generate(t.Context(), test.model, test.outdir, test.svcCfg)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Generate() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestValidateOutputPath_Error(t *testing.T) {
	outDir := t.TempDir()
	for _, test := range []struct {
		name    string
		outdir  string
		relPath string
		wantErr error
	}{
		{
			name:    "empty relPath",
			outdir:  outDir,
			relPath: "",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "absolute relPath",
			outdir:  outDir,
			relPath: "/etc/passwd",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "parent traversal",
			outdir:  outDir,
			relPath: "../escape.h",
			wantErr: ErrOutputPathEscape,
		},
		{
			name:    "nested parent traversal",
			outdir:  outDir,
			relPath: "internal/../../escape.h",
			wantErr: ErrOutputPathEscape,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := validateOutputPath(test.outdir, test.relPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validateOutputPath(%q, %q) error = %v, wantErr %v", test.outdir, test.relPath, gotErr, test.wantErr)
			}
		})
	}
}

func collectFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

func expectedLicenseHeader(year, protoFile string) string {
	var b strings.Builder
	b.WriteString("// Copyright " + year + " Google LLC\n")
	for _, line := range license.HeaderBulk() {
		if strings.HasPrefix(line, "     https://") {
			b.WriteString("// " + line + "\n")
			continue
		}
		b.WriteString("//" + line + "\n")
	}
	b.WriteString("\n")
	b.WriteString("// Generated by the Codegen C++ plugin.\n")
	b.WriteString("// If you make any local changes, they will be lost.\n")
	b.WriteString("// source: " + protoFile + "\n")
	return b.String()
}
