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
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestGenerate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	googleapisDir := filepath.Join(tmpDir, "googleapis")
	protobufSrcDir := filepath.Join(tmpDir, "protobuf", "src")
	if err := os.MkdirAll(protobufSrcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/service.proto"), "syntax = \"proto3\";\n")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_v1.yaml"), `type: google.api.Service
name: secretmanager.googleapis.com
title: Secret Manager API
apis:
- name: google.cloud.secretmanager.v1.SecretManagerService
- name: google.cloud.location.Locations
- name: google.iam.v1.IAMPolicy
- name: google.longrunning.Operations
publishing:
  documentation_uri: https://cloud.google.com/secret-manager/docs
  new_issue_uri: https://issuetracker.google.com/issues/new?component=784854&template=1380926
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v2/service.proto"), "syntax = \"proto3\";\n")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v2/secretmanager_v2.yaml"), `type: google.api.Service
name: secretmanager.googleapis.com
title: Secret Manager V2 API
apis:
- name: google.cloud.secretmanager.v2.SecretManagerV2Service
`)

	descSet := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    new("google/cloud/secretmanager/v1/service.proto"),
				Package: new("google.cloud.secretmanager.v1"),
				Syntax:  new("proto3"),
				Options: &descriptorpb.FileOptions{
					CsharpNamespace: new("Google.Cloud.SecretManager.V1"),
					PhpNamespace:    new("Google\\Cloud\\SecretManager\\V1"),
					GoPackage:       new("cloud.google.com/go/secretmanager/apiv1/secretmanagerpb;secretmanagerpb"),
				},
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("SecretManagerService")},
					{Name: new("OmittedHelperService")},
				},
			},
			{
				Name:    new("google/cloud/secretmanager/v1/resources.proto"),
				Package: new("google.cloud.secretmanager.v1"),
				Syntax:  new("proto3"),
				MessageType: []*descriptorpb.DescriptorProto{
					{Name: new("Secret")},
				},
			},
			{
				Name:    new("grafeas/v1/grafeas.proto"),
				Package: new("grafeas.v1"),
				Syntax:  new("proto3"),
				Options: &descriptorpb.FileOptions{
					CsharpNamespace: new("Grafeas.V1"),
					PhpNamespace:    new("Grafeas\\V1"),
					GoPackage:       new("google.golang.org/genproto/googleapis/grafeas/v1;grafeas"),
				},
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("Grafeas")},
				},
			},
			{
				Name:    new("google/cloud/secretmanager/v2/service.proto"),
				Package: new("google.cloud.secretmanager.v2"),
				Syntax:  new("proto3"),
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("SecretManagerV2Service")},
				},
			},
		},
	}
	descBytes, err := proto.Marshal(descSet)
	if err != nil {
		t.Fatal(err)
	}
	descFile := filepath.Join(tmpDir, "descriptors.pb")
	if err := os.WriteFile(descFile, descBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	argsLog := filepath.Join(tmpDir, "protoc-args.log")
	bin := t.TempDir()
	fakeProtoc := `#!/bin/sh
echo "$@" >> "` + argsLog + `"
out=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--descriptor_set_out" ]; then
    out="$2"
    shift 2
    continue
  fi
  shift
done
cp "` + descFile + `" "$out"
`
	testhelper.WriteExecutable(t, filepath.Join(bin, "protoc"), fakeProtoc)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	cfg := &config.Config{
		Language: config.LanguageCpp,
	}
	lib := &config.Library{
		Name:          "secretmanager",
		Output:        "google/cloud/secretmanager",
		CopyrightYear: "2021",
		Cpp: &config.CppLibrary{
			Services: []*config.CppService{
				{
					ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
					ProductPath:      "google/cloud/secretmanager/v1",
					AdditionalProtoFiles: []string{
						"google/cloud/secretmanager/v1/resources.proto",
						"grafeas/v1/grafeas.proto",
					},
					OmittedServices:      []string{"OmittedHelperService"},
					RetryableStatusCodes: []string{"kUnavailable"},
				},
				{
					ServiceProtoPath: "google/cloud/secretmanager/v2/service.proto",
					ProductPath:      "google/cloud/secretmanager/v2",
					CopyrightYear:    "2025",
				},
			},
		},
	}
	src := &sources.Sources{
		Googleapis:  googleapisDir,
		ProtobufSrc: protobufSrcDir,
	}

	if err := Generate(t.Context(), cfg, lib, src); err != nil {
		t.Fatal(err)
	}

	for _, wantFile := range []string{
		"google/cloud/secretmanager/v1/secret_manager_client.h",
		"google/cloud/secretmanager/v1/internal/secret_manager_retry_traits.h",
		"google/cloud/secretmanager/v1/internal/secret_manager_sources.cc",
		"google/cloud/secretmanager/v1/grafeas_client.h",
		"google/cloud/secretmanager/v1/internal/grafeas_option_defaults.cc",
		"google/cloud/secretmanager/v1/internal/grafeas_stub.h",
		"google/cloud/secretmanager/v2/secret_manager_v2_client.h",
	} {
		content, err := os.ReadFile(wantFile)
		if err != nil {
			t.Fatalf("expected generated file %q: %v", wantFile, err)
		}
		if !strings.Contains(string(content), generatedFileMarker) {
			t.Errorf("file %q missing codegen marker:\n%s", wantFile, string(content))
		}
	}
	grafeasStub, err := os.ReadFile("google/cloud/secretmanager/v1/internal/grafeas_stub.h")
	if err != nil {
		t.Fatal(err)
	}
	for _, wantSub := range []string{
		`// source: grafeas/v1/grafeas.proto`,
		`#include "grafeas/v1/grafeas.grpc.pb.h"`,
		`#include "grafeas/v1/grafeas.pb.h"`,
	} {
		if !strings.Contains(string(grafeasStub), wantSub) {
			t.Errorf("grafeas_stub.h missing %q:\n%s", wantSub, string(grafeasStub))
		}
	}
	if _, err := os.Stat("google/cloud/secretmanager/v1/omitted_helper_client.h"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("omitted service unexpectedly generated client header (err=%v)", err)
	}

	// Verify sequential last-writer-wins doc/*.dox generation and .repo-metadata.json generation.
	gotOptionsDox, err := os.ReadFile("google/cloud/secretmanager/doc/options.dox")
	if err != nil {
		t.Fatalf("expected generated options.dox: %v", err)
	}
	if !strings.Contains(string(gotOptionsDox), "@defgroup google-cloud-secretmanager-options Secret Manager V2 API Configuration Options") {
		t.Errorf("options.dox did not reflect last service title:\n%s", string(gotOptionsDox))
	}
	for _, doxName := range []string{
		"environment-variables.dox",
		"override-authentication.dox",
		"override-endpoint.dox",
		"override-retry-policies.dox",
		"override-universe-domain.dox",
	} {
		if _, err := os.Stat(filepath.Join("google/cloud/secretmanager/doc", doxName)); err != nil {
			t.Errorf("expected generated doc file %q: %v", doxName, err)
		}
	}
	gotMeta, err := os.ReadFile("google/cloud/secretmanager/v1/.repo-metadata.json")
	if err != nil {
		t.Fatalf("expected generated v1/.repo-metadata.json: %v", err)
	}
	if !strings.Contains(string(gotMeta), `"issue_tracker": "https://issuetracker.google.com/issues?q=componentid:784854%20status=open"`) {
		t.Errorf("unexpected v1/.repo-metadata.json:\n%s", string(gotMeta))
	}
	if _, err := os.Stat("google/cloud/secretmanager/v2/.repo-metadata.json"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("v2 without publishing metadata unexpectedly wrote .repo-metadata.json (err=%v)", err)
	}

	// Verify protoc received --proto_path <protobufSrcDir> before --proto_path <googleapisDir>,
	// plus the explicit proto file, additional proto files, and mixin proto files.
	argsBytes, err := os.ReadFile(argsLog)
	if err != nil {
		t.Fatal(err)
	}
	argsStr := string(argsBytes)
	pbIdx := strings.Index(argsStr, "--proto_path "+protobufSrcDir)
	gaIdx := strings.Index(argsStr, "--proto_path "+googleapisDir)
	if pbIdx < 0 || gaIdx < 0 || pbIdx > gaIdx {
		t.Errorf("expected --proto_path %q before --proto_path %q in protoc args:\n%s", protobufSrcDir, googleapisDir, argsStr)
	}
	for _, wantArg := range []string{
		"google/cloud/secretmanager/v1/service.proto",
		"google/cloud/secretmanager/v1/resources.proto",
		"google/cloud/location/locations.proto",
		"google/iam/v1/iam_policy.proto",
		"google/longrunning/operations.proto",
	} {
		if !strings.Contains(argsStr, wantArg) {
			t.Errorf("expected protoc args to contain %q:\n%s", wantArg, argsStr)
		}
	}

	// Verify caller inputs were not mutated.
	if lib.Cpp.Services[0].CopyrightYear != "" {
		t.Errorf("service CopyrightYear mutated to %q, want empty", lib.Cpp.Services[0].CopyrightYear)
	}
	if len(lib.Cpp.Services[0].OmittedServices) != 1 {
		t.Errorf("service OmittedServices mutated to %v, want length 1", lib.Cpp.Services[0].OmittedServices)
	}
}

func TestGenerateLibraryArtifacts(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	yamlA := filepath.Join(tmpDir, "a.yaml")
	writeTestFile(t, yamlA, `type: google.api.Service
name: alpha.googleapis.com
title: Alpha Service
publishing:
  documentation_uri: https://cloud.google.com/alpha/docs
  new_issue_uri: https://issuetracker.google.com/issues/new?component=111
`)
	yamlB := filepath.Join(tmpDir, "b.yaml")
	writeTestFile(t, yamlB, `type: google.api.Service
name: beta.googleapis.com
title: Beta Service
`)

	for _, test := range []struct {
		name         string
		lib          *config.Library
		jobs         []serviceJob
		wantDocTitle string
		wantMetaAPI  string
	}{
		{
			name: "omit_doc_dir skips doc files while still writing repo metadata",
			lib: &config.Library{
				Name:   "alpha",
				Output: "google/cloud/alpha",
				Cpp:    &config.CppLibrary{OmitDocDir: true},
			},
			jobs: []serviceJob{
				{
					svc:          &config.CppService{ServiceProtoPath: "a.proto"},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlA,
				},
			},
			wantMetaAPI: "alpha.googleapis.com",
		},
		{
			name: "omit_client skips doc files and earlier writable metadata survives later skipped service",
			lib: &config.Library{
				Name:   "alpha",
				Output: "google/cloud/alpha",
				Cpp:    &config.CppLibrary{},
			},
			jobs: []serviceJob{
				{
					svc:          &config.CppService{ServiceProtoPath: "a.proto", OmitClient: true},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlA,
				},
				{
					svc:          &config.CppService{ServiceProtoPath: "b.proto", OmitClient: true},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlB,
				},
			},
			wantMetaAPI: "alpha.googleapis.com",
		},
		{
			name: "later non-omit-client service wins options title while omit_repo_metadata skips metadata",
			lib: &config.Library{
				Name:   "alpha",
				Output: "google/cloud/alpha",
				Cpp:    &config.CppLibrary{},
			},
			jobs: []serviceJob{
				{
					svc:          &config.CppService{ServiceProtoPath: "a.proto", OmitRepoMetadata: true},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlA,
				},
				{
					svc:          &config.CppService{ServiceProtoPath: "b.proto"},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlB,
				},
			},
			wantDocTitle: "Beta Service",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			runDir := t.TempDir()
			t.Chdir(runDir)

			if err := generateLibraryArtifacts(test.lib, test.jobs); err != nil {
				t.Fatal(err)
			}
			optPath := filepath.Join(test.lib.Output, "doc", "options.dox")
			gotDoc, err := os.ReadFile(optPath)
			if test.wantDocTitle == "" {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no options.dox, err = %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("reading options.dox: %v", err)
				}
				if !strings.Contains(string(gotDoc), test.wantDocTitle) {
					t.Errorf("options.dox missing %q:\n%s", test.wantDocTitle, string(gotDoc))
				}
			}

			metaPath := filepath.Join(test.jobs[0].outDir, ".repo-metadata.json")
			gotMeta, err := os.ReadFile(metaPath)
			if test.wantMetaAPI == "" {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no .repo-metadata.json, err = %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("reading .repo-metadata.json: %v", err)
				}
				if !strings.Contains(string(gotMeta), test.wantMetaAPI) {
					t.Errorf(".repo-metadata.json missing %q:\n%s", test.wantMetaAPI, string(gotMeta))
				}
			}
		})
	}
}

func TestBuildServiceModelConfigs(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	googleapisDir := filepath.Join(tmpDir, "googleapis")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_gapic.yaml"), "ignored: true\n")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_v1.yaml"), `type: google.api.Service
name: secretmanager.googleapis.com
title: Secret Manager API
apis:
- name: google.cloud.secretmanager.v1.SecretManagerService
- name: google.cloud.location.Locations
- name: google.iam.v1.IAMPolicy
- name: google.longrunning.Operations
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/longrunning/longrunning.yaml"), `type: google.api.Service
name: longrunning.googleapis.com
title: Longrunning API
apis:
- name: google.longrunning.Operations
`)
	localRoot := filepath.Join(tmpDir, "local-root")
	writeTestFile(t, filepath.Join(localRoot, "generator/integration_tests/test.yaml"), `type: google.api.Service
name: test.googleapis.com
title: Test API
apis:
- name: google.test.v1.TestService
- name: google.cloud.location.Locations
`)
	showcaseRoot := filepath.Join(tmpDir, "showcase-schema")
	writeTestFile(t, filepath.Join(showcaseRoot, "google/showcase/v1beta1/showcase_v1beta1.yaml"), `type: google.api.Service
name: showcase.googleapis.com
title: Showcase API
apis:
- name: google.showcase.v1beta1.Echo
- name: google.iam.v1.IAMPolicy
`)
	writeTestFile(t, filepath.Join(tmpDir, "workspace/custom.yaml"), `type: google.api.Service
name: custom.googleapis.com
title: Custom API
`)

	baseSrc := &sources.Sources{
		Googleapis:  googleapisDir,
		ProtobufSrc: filepath.Join(tmpDir, "protobuf", "src"),
		Discovery:   filepath.Join(tmpDir, "src-discovery"),
		Showcase:    filepath.Join(tmpDir, "src-showcase"),
	}

	for _, test := range []struct {
		name        string
		cfg         *config.Config
		lib         *config.Library
		svc         *config.CppService
		want        *parser.ModelConfig
		wantOmitted []string
	}{
		{
			name: "googleapis service extracts mixins and additional protos",
			cfg:  &config.Config{Default: &config.Default{Cpp: &config.CppDefault{DiscoveryProtoPath: "protos"}}},
			lib:  &config.Library{Name: "secretmanager", Cpp: &config.CppLibrary{}},
			svc: &config.CppService{
				ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
				ProductPath:          "google/cloud/secretmanager/v1",
				AdditionalProtoFiles: []string{"google/cloud/secretmanager/v1/resources.proto"},
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ExplicitProtoFiles:  []string{"google/cloud/secretmanager/v1/service.proto"},
				ExtraProtoFiles: []string{
					"google/cloud/secretmanager/v1/resources.proto",
					"google/cloud/location/locations.proto",
					"google/iam/v1/iam_policy.proto",
					"google/longrunning/operations.proto",
				},
				ServiceConfig: "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					Sources: &sources.Sources{
						Googleapis:  baseSrc.Googleapis,
						ProtobufSrc: baseSrc.ProtobufSrc,
						Discovery:   "protos",
						Showcase:    baseSrc.Showcase,
					},
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
			wantOmitted: []string{
				"google.cloud.location.Locations",
				"google.iam.v1.IAMPolicy",
				"google.longrunning.Operations",
			},
		},
		{
			name: "standalone mixin service does not self-append mixin proto",
			cfg:  &config.Config{},
			lib:  &config.Library{Name: "longrunning", Cpp: &config.CppLibrary{}},
			svc: &config.CppService{
				ServiceProtoPath: "google/longrunning/operations.proto",
				ProductPath:      "google/cloud/longrunning",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/longrunning",
				ExplicitProtoFiles:  []string{"google/longrunning/operations.proto"},
				ServiceConfig:       "google/longrunning/longrunning.yaml",
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
		},
		{
			name: "discovery_document passes DiscoveryProtoPath in ExtraImportPaths",
			cfg:  &config.Config{Default: &config.Default{Cpp: &config.CppDefault{DiscoveryProtoPath: "protos"}}},
			lib:  &config.Library{Name: "compute", Cpp: &config.CppLibrary{}},
			svc: &config.CppService{
				ServiceProtoPath: "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:      "google/cloud/compute/disks/v1",
				ProtoFileSource:  protoSourceDiscoveryDocument,
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/compute/disks/v1",
				ExplicitProtoFiles:  []string{"google/cloud/compute/disks/v1/disks.proto"},
				ExtraImportPaths:    []string{"protos"},
				Source: &sources.SourceConfig{
					Sources: &sources.Sources{
						Googleapis:  baseSrc.Googleapis,
						ProtobufSrc: baseSrc.ProtobufSrc,
						Discovery:   "protos",
						Showcase:    baseSrc.Showcase,
					},
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
		},
		{
			name: "showcase uses LocalProtoPath in ExtraImportPaths and discovers yaml",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "echo",
				Cpp:  &config.CppLibrary{LocalProtoPath: showcaseRoot},
			},
			svc: &config.CppService{
				ServiceProtoPath: "google/showcase/v1beta1/echo.proto",
				ProductPath:      "google/showcase/v1beta1",
				ProtoFileSource:  protoSourceShowcase,
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/showcase/v1beta1",
				ExplicitProtoFiles:  []string{"google/showcase/v1beta1/echo.proto"},
				ExtraProtoFiles:     []string{"google/iam/v1/iam_policy.proto"},
				ExtraImportPaths:    []string{showcaseRoot},
				ServiceConfig:       filepath.Join(showcaseRoot, "google/showcase/v1beta1/showcase_v1beta1.yaml"),
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
			wantOmitted: []string{"google.iam.v1.IAMPolicy"},
		},
		{
			name: "local service resolves ServiceConfigYAML relative to LocalProtoPath",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "golden",
				Cpp:  &config.CppLibrary{LocalProtoPath: localRoot},
			},
			svc: &config.CppService{
				ServiceProtoPath:  "generator/integration_tests/test.proto",
				ProductPath:       "generator/integration_tests/golden/v1",
				ProtoFileSource:   protoSourceLocal,
				ServiceConfigYAML: "generator/integration_tests/test.yaml",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "generator/integration_tests",
				ExplicitProtoFiles:  []string{"generator/integration_tests/test.proto"},
				ExtraProtoFiles:     []string{"google/cloud/location/locations.proto"},
				ExtraImportPaths:    []string{localRoot},
				ServiceConfig:       filepath.Join(localRoot, "generator/integration_tests/test.yaml"),
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
			wantOmitted: []string{"google.cloud.location.Locations"},
		},
		{
			name: "local service resolves workspace-relative ServiceConfigYAML",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "golden",
				Cpp:  &config.CppLibrary{LocalProtoPath: "."},
			},
			svc: &config.CppService{
				ServiceProtoPath:  "generator/integration_tests/test2.proto",
				ProductPath:       "generator/integration_tests/golden/v1",
				ProtoFileSource:   protoSourceLocal,
				ServiceConfigYAML: "workspace/custom.yaml",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "generator/integration_tests",
				ExplicitProtoFiles:  []string{"generator/integration_tests/test2.proto"},
				ExtraImportPaths:    []string{"."},
				ServiceConfig:       "workspace/custom.yaml",
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
		},
		{
			name: "local service falls back to sourceCfg.Resolve for explicit ServiceConfigYAML",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "local",
				Cpp:  &config.CppLibrary{LocalProtoPath: localRoot},
			},
			svc: &config.CppService{
				ServiceProtoPath:  "generator/integration_tests/test.proto",
				ProductPath:       "generator/integration_tests/local/v1",
				ProtoFileSource:   protoSourceLocal,
				ServiceConfigYAML: "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "generator/integration_tests",
				ExplicitProtoFiles:  []string{"generator/integration_tests/test.proto"},
				ExtraProtoFiles: []string{
					"google/cloud/location/locations.proto",
					"google/iam/v1/iam_policy.proto",
					"google/longrunning/operations.proto",
				},
				ExtraImportPaths: []string{localRoot},
				ServiceConfig:    "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
			wantOmitted: []string{
				"google.cloud.location.Locations",
				"google.iam.v1.IAMPolicy",
				"google.longrunning.Operations",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotCfgs, gotOmitted, _, err := buildServiceModelConfigs(test.cfg, test.lib, test.svc, baseSrc, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, gotCfgs[0]); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantOmitted, gotOmitted); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildServiceModelConfigs_AdditionalProtoFiles(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	googleapisDir := filepath.Join(tmpDir, "googleapis")
	writeTestFile(t, filepath.Join(googleapisDir, "google/devtools/containeranalysis/v1/containeranalysis_v1.yaml"), `type: google.api.Service
name: containeranalysis.googleapis.com
title: Container Analysis API
apis:
- name: google.devtools.containeranalysis.v1.ContainerAnalysis
- name: google.iam.v1.IAMPolicy
`)
	baseSrc := &sources.Sources{
		Googleapis:  googleapisDir,
		ProtobufSrc: filepath.Join(tmpDir, "protobuf", "src"),
	}
	lib := &config.Library{Name: "containeranalysis", Cpp: &config.CppLibrary{}}
	svc := &config.CppService{
		ServiceProtoPath: "google/devtools/containeranalysis/v1/containeranalysis.proto",
		ProductPath:      "google/cloud/containeranalysis/v1",
		AdditionalProtoFiles: []string{
			"grafeas/v1/grafeas.proto",
			"grafeas/v1/grafeas.proto",
			"google/devtools/containeranalysis/v1/containeranalysis.proto",
		},
	}

	gotCfgs, gotOmitted, _, err := buildServiceModelConfigs(&config.Config{}, lib, svc, baseSrc, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantSource := &sources.SourceConfig{
		Sources:     baseSrc,
		ActiveRoots: []string{"protobuf-src", "googleapis"},
	}
	wantCfgs := []*parser.ModelConfig{
		{
			Language:            config.LanguageCpp,
			SpecificationFormat: config.SpecProtobuf,
			SpecificationSource: "google/devtools/containeranalysis/v1",
			ExplicitProtoFiles:  []string{"google/devtools/containeranalysis/v1/containeranalysis.proto"},
			ExtraProtoFiles: []string{
				"grafeas/v1/grafeas.proto",
				"google/iam/v1/iam_policy.proto",
			},
			ServiceConfig: "google/devtools/containeranalysis/v1/containeranalysis_v1.yaml",
			Source:        wantSource,
		},
		{
			Language:            config.LanguageCpp,
			SpecificationFormat: config.SpecProtobuf,
			SpecificationSource: "grafeas/v1",
			ExplicitProtoFiles:  []string{"grafeas/v1/grafeas.proto"},
			ExtraProtoFiles: []string{
				"google/devtools/containeranalysis/v1/containeranalysis.proto",
				"google/iam/v1/iam_policy.proto",
			},
			ServiceConfig: "google/devtools/containeranalysis/v1/containeranalysis_v1.yaml",
			Source:        wantSource,
		},
	}
	if diff := cmp.Diff(wantCfgs, gotCfgs); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"google.iam.v1.IAMPolicy"}, gotOmitted); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGroupCodeGenJobs(t *testing.T) {
	modelA := &parser.ModelConfig{ExplicitProtoFiles: []string{"a.proto"}}
	modelB := &parser.ModelConfig{ExplicitProtoFiles: []string{"b.proto"}}
	svcReadOnly := &config.CppService{
		ServiceProtoPath: "a.proto",
		ProductPath:      "google/cloud/foo/v1",
		CopyrightYear:    "2021",
		OmittedServices:  []string{"WriteService"},
	}
	svcWriteOnly := &config.CppService{
		ServiceProtoPath: "a.proto",
		ProductPath:      "google/cloud/foo/v1",
		CopyrightYear:    "2022",
		OmittedServices:  []string{"ReadService"},
	}
	svcDup := *svcReadOnly
	svcB := &config.CppService{
		ServiceProtoPath: "b.proto",
		ProductPath:      "google/cloud/foo/v1",
		CopyrightYear:    "2023",
	}

	got := groupCodeGenJobs([]codeGenJob{
		{protoPath: "a.proto", outDir: "google/cloud/foo/v1", modelConfig: modelA, effectiveSvc: svcReadOnly},
		{protoPath: "b.proto", outDir: "google/cloud/foo/v1", modelConfig: modelB, effectiveSvc: svcB},
		// Exact duplicate of the first job should be deduplicated.
		{protoPath: "a.proto", outDir: "google/cloud/foo/v1", modelConfig: modelA, effectiveSvc: &svcDup},
		// Distinct split-omitted_services job on the same (outDir, protoPath) stays in the same bucket in order.
		{protoPath: "a.proto", outDir: "google/cloud/foo/v1", modelConfig: modelA, effectiveSvc: svcWriteOnly},
	})
	want := [][]codeGenJob{
		{
			{protoPath: "a.proto", outDir: "google/cloud/foo/v1", modelConfig: modelA, effectiveSvc: svcReadOnly},
			{protoPath: "a.proto", outDir: "google/cloud/foo/v1", modelConfig: modelA, effectiveSvc: svcWriteOnly},
		},
		{
			{protoPath: "b.proto", outDir: "google/cloud/foo/v1", modelConfig: modelB, effectiveSvc: svcB},
		},
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(codeGenJob{})); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerate_OverlappingServices(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	googleapisDir := filepath.Join(tmpDir, "googleapis")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/dup/v1/dup.proto"), "syntax = \"proto3\";\n")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/split/v1/split.proto"), "syntax = \"proto3\";\n")

	descSet := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    new("google/cloud/dup/v1/dup.proto"),
				Package: new("google.cloud.dup.v1"),
				Syntax:  new("proto3"),
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("DupService")},
				},
			},
			{
				Name:    new("google/cloud/split/v1/split.proto"),
				Package: new("google.cloud.split.v1"),
				Syntax:  new("proto3"),
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("AlphaService")},
					{Name: new("BetaService")},
				},
			},
		},
	}
	descBytes, err := proto.Marshal(descSet)
	if err != nil {
		t.Fatal(err)
	}
	descFile := filepath.Join(tmpDir, "descriptors.pb")
	if err := os.WriteFile(descFile, descBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	callsLog := filepath.Join(tmpDir, "protoc-calls.log")
	bin := t.TempDir()
	fakeProtoc := `#!/bin/sh
echo "call" >> "` + callsLog + `"
out=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--descriptor_set_out" ]; then
    out="$2"
    shift 2
    continue
  fi
  shift
done
cp "` + descFile + `" "$out"
`
	testhelper.WriteExecutable(t, filepath.Join(bin, "protoc"), fakeProtoc)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	lib := &config.Library{
		Name:   "overlap",
		Output: "google/cloud/overlap",
		Cpp: &config.CppLibrary{
			Services: []*config.CppService{
				// Two identical entries on the same (outDir, protoPath) must deduplicate.
				{
					ServiceProtoPath: "google/cloud/dup/v1/dup.proto",
					ProductPath:      "google/cloud/overlap/dup/v1",
					CopyrightYear:    "2023",
				},
				{
					ServiceProtoPath: "google/cloud/dup/v1/dup.proto",
					ProductPath:      "google/cloud/overlap/dup/v1",
					CopyrightYear:    "2023",
				},
				// Two split-omitted_services entries on the same (outDir, protoPath) must both run sequentially.
				{
					ServiceProtoPath: "google/cloud/split/v1/split.proto",
					ProductPath:      "google/cloud/overlap/split/v1",
					CopyrightYear:    "2021",
					OmittedServices:  []string{"BetaService"},
				},
				{
					ServiceProtoPath: "google/cloud/split/v1/split.proto",
					ProductPath:      "google/cloud/overlap/split/v1",
					CopyrightYear:    "2022",
					OmittedServices:  []string{"AlphaService"},
				},
			},
		},
	}
	src := &sources.Sources{Googleapis: googleapisDir}

	if err := Generate(t.Context(), &config.Config{Language: config.LanguageCpp}, lib, src); err != nil {
		t.Fatal(err)
	}

	alphaClient, err := os.ReadFile("google/cloud/overlap/split/v1/alpha_client.h")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(alphaClient), "// Copyright 2021 Google LLC") {
		t.Errorf("alpha_client.h missing 2021 copyright header:\n%s", string(alphaClient))
	}
	betaClient, err := os.ReadFile("google/cloud/overlap/split/v1/beta_client.h")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(betaClient), "// Copyright 2022 Google LLC") {
		t.Errorf("beta_client.h missing 2022 copyright header:\n%s", string(betaClient))
	}
	if _, err := os.Stat("google/cloud/overlap/dup/v1/dup_client.h"); err != nil {
		t.Errorf("expected dup_client.h to be generated: %v", err)
	}

	callsBytes, err := os.ReadFile(callsLog)
	if err != nil {
		t.Fatal(err)
	}
	calls := strings.Split(strings.TrimSpace(string(callsBytes)), "\n")
	if len(calls) != 3 {
		t.Errorf("got %d protoc calls, want 3 (1 deduplicated dup + 2 split-omitted services)", len(calls))
	}
}

func TestEffectiveServiceConfig(t *testing.T) {
	libSub := &config.CppCommentSubstitution{Target: "old1", Replacement: "new1"}
	svcSub := &config.CppCommentSubstitution{Target: "old2", Replacement: "new2"}
	lib := &config.Library{
		Name:          "secretmanager",
		CopyrightYear: "2021",
		Cpp: &config.CppLibrary{
			ClassCommentSubstitutions:     []*config.CppCommentSubstitution{libSub},
			MethodCommentSubstitutions:    []*config.CppCommentSubstitution{libSub},
			ParameterCommentSubstitutions: []*config.CppCommentSubstitution{libSub},
		},
	}
	svc := &config.CppService{
		ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
		ProductPath:                   "google/cloud/secretmanager/v1/",
		OmittedServices:               []string{"ExistingOmitted"},
		ClassCommentSubstitutions:     []*config.CppCommentSubstitution{svcSub},
		MethodCommentSubstitutions:    []*config.CppCommentSubstitution{svcSub},
		ParameterCommentSubstitutions: []*config.CppCommentSubstitution{svcSub},
	}

	got := effectiveServiceConfig(lib, svc, "google/cloud/secretmanager/v1", []string{"ExistingOmitted", "google.iam.v1.IAMPolicy"})
	want := &config.CppService{
		ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
		ProductPath:                   "google/cloud/secretmanager/v1",
		CopyrightYear:                 "2021",
		OmittedServices:               []string{"ExistingOmitted", "google.iam.v1.IAMPolicy"},
		ClassCommentSubstitutions:     []*config.CppCommentSubstitution{libSub, svcSub},
		MethodCommentSubstitutions:    []*config.CppCommentSubstitution{libSub, svcSub},
		ParameterCommentSubstitutions: []*config.CppCommentSubstitution{libSub, svcSub},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerate_Error(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	writeTestFile(t, filepath.Join(tmpDir, "google/cloud/bad/v1/bad.yaml"), "type: google.api.Service\n: [unterminated\n")
	src := &sources.Sources{Googleapis: tmpDir}

	for _, test := range []struct {
		name    string
		lib     *config.Library
		src     *sources.Sources
		wantErr error
	}{
		{
			name:    "nil library",
			lib:     nil,
			src:     src,
			wantErr: ErrMissingLibrary,
		},
		{
			name:    "missing cpp config",
			lib:     &config.Library{Name: "secretmanager"},
			src:     src,
			wantErr: ErrMissingCppConfig,
		},
		{
			name:    "empty services",
			lib:     &config.Library{Name: "secretmanager", Cpp: &config.CppLibrary{}},
			src:     src,
			wantErr: ErrNoServices,
		},
		{
			name: "only nil service entries",
			lib: &config.Library{
				Name: "secretmanager",
				Cpp:  &config.CppLibrary{Services: []*config.CppService{nil}},
			},
			src:     src,
			wantErr: ErrNoServices,
		},
		{
			name: "nil sources",
			lib: &config.Library{
				Name: "secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{ServiceProtoPath: "a.proto", ProductPath: "google/cloud/a/v1"},
					},
				},
			},
			src:     nil,
			wantErr: ErrMissingSources,
		},
		{
			name: "empty service_proto_path",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{ProductPath: "google/cloud/secretmanager/v1"},
					},
				},
			},
			src:     src,
			wantErr: ErrMissingServiceProtoPath,
		},
		{
			name: "product_path outside library output",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{ServiceProtoPath: "a.proto", ProductPath: "google/cloud/other/v1"},
					},
				},
			},
			src:     src,
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "malformed service config yaml",
			lib: &config.Library{
				Name:   "bad",
				Output: "google/cloud/bad",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{ServiceProtoPath: "google/cloud/bad/v1/bad.proto", ProductPath: "google/cloud/bad/v1"},
					},
				},
			},
			src:     src,
			wantErr: serviceconfig.ErrReadServiceConfig,
		},
		{
			name: "unrecognized proto_file_source",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
							ProductPath:      "google/cloud/secretmanager/v1",
							ProtoFileSource:  "discovery",
						},
					},
				},
			},
			src:     src,
			wantErr: ErrUnsupportedProtoFileSource,
		},
		{
			name: "traversal service_proto_path",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath: "../../etc/evil.proto",
							ProductPath:      "google/cloud/secretmanager/v1",
						},
					},
				},
			},
			src:     src,
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name: "traversal additional_proto_files",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
							ProductPath:          "google/cloud/secretmanager/v1",
							AdditionalProtoFiles: []string{"../evil.proto"},
						},
					},
				},
			},
			src:     src,
			wantErr: ErrInvalidServiceProtoPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := Generate(t.Context(), &config.Config{}, test.lib, test.src)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Generate() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}

	t.Run("symlinked product_path rejects generate", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		if err := os.MkdirAll("google/cloud/foo", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, "google/cloud/foo/v1"); err != nil {
			t.Fatal(err)
		}

		lib := &config.Library{
			Name:   "foo",
			Output: "google/cloud/foo",
			Cpp: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/foo/v1/foo.proto",
						ProductPath:      "google/cloud/foo/v1",
					},
				},
			},
		}
		gotErr := Generate(t.Context(), &config.Config{}, lib, &sources.Sources{Googleapis: workspace})
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Errorf("Generate() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
	})

	t.Run("canceled context skips protoc invocation", func(t *testing.T) {
		workspace := t.TempDir()
		t.Chdir(workspace)
		t.Setenv("PATH", t.TempDir())

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		lib := &config.Library{
			Name:   "secretmanager",
			Output: "google/cloud/secretmanager",
			Cpp: &config.CppLibrary{
				OmitDocDir: true,
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
						ProductPath:      "google/cloud/secretmanager/v1",
						OmitRepoMetadata: true,
					},
				},
			},
		}
		gotErr := Generate(ctx, &config.Config{}, lib, &sources.Sources{Googleapis: workspace})
		if !errors.Is(gotErr, context.Canceled) {
			t.Errorf("Generate() error = %v, wantErr %v", gotErr, context.Canceled)
		}
	})
}
