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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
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
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_v1.yaml"), "type: google.api.Service\nname: secretmanager.googleapis.com\ntitle: Secret Manager API\n")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v2/service.proto"), "syntax = \"proto3\";\n")

	descSet := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    new("google/cloud/secretmanager/v1/service.proto"),
				Package: new("google.cloud.secretmanager.v1"),
				Syntax:  new("proto3"),
				Service: []*descriptorpb.ServiceDescriptorProto{
					{Name: new("SecretManagerService")},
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
					ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
					ProductPath:          "google/cloud/secretmanager/v1",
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

	// Verify protoc received --proto_path <protobufSrcDir> before --proto_path <googleapisDir>.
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

	// Verify caller inputs were not mutated.
	if lib.Cpp.Services[0].CopyrightYear != "" {
		t.Errorf("service CopyrightYear mutated to %q, want empty", lib.Cpp.Services[0].CopyrightYear)
	}
}

func TestServiceToModelConfig(t *testing.T) {
	tmpDir := t.TempDir()
	googleapisDir := filepath.Join(tmpDir, "googleapis")
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/secretmanager_v1.yaml"), "type: google.api.Service\nname: secretmanager.googleapis.com\ntitle: Secret Manager API\n")

	baseSrc := &sources.Sources{
		Googleapis:  googleapisDir,
		ProtobufSrc: filepath.Join(tmpDir, "protobuf", "src"),
		Discovery:   filepath.Join(tmpDir, "src-discovery"),
		Showcase:    filepath.Join(tmpDir, "src-showcase"),
	}

	for _, test := range []struct {
		name string
		cfg  *config.Config
		lib  *config.Library
		svc  *config.CppService
		want *parser.ModelConfig
	}{
		{
			name: "googleapis service puts protobuf-src before googleapis",
			cfg:  &config.Config{Default: &config.Default{Cpp: &config.CppDefault{DiscoveryProtoPath: "protos"}}},
			lib:  &config.Library{Name: "secretmanager", Cpp: &config.CppLibrary{}},
			svc: &config.CppService{
				ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
				ProductPath:      "google/cloud/secretmanager/v1",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					Sources: &sources.Sources{
						Googleapis:  baseSrc.Googleapis,
						ProtobufSrc: baseSrc.ProtobufSrc,
						Discovery:   "protos",
						Showcase:    baseSrc.Showcase,
					},
					ActiveRoots: []string{"protobuf-src", "googleapis", "discovery", "showcase"},
					IncludeList: []string{"service.proto"},
				},
			},
		},
		{
			name: "discovery_document uses DiscoveryProtoPath as primary root",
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
				Source: &sources.SourceConfig{
					Sources: &sources.Sources{
						Googleapis:  baseSrc.Googleapis,
						ProtobufSrc: baseSrc.ProtobufSrc,
						Discovery:   "protos",
						Showcase:    baseSrc.Showcase,
					},
					ActiveRoots: []string{"protobuf-src", "discovery", "googleapis"},
					IncludeList: []string{"disks.proto"},
				},
			},
		},
		{
			name: "showcase uses LocalProtoPath as showcase root",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "echo",
				Cpp:  &config.CppLibrary{LocalProtoPath: "googleapis/gapic-showcase/schema"},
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
				Source: &sources.SourceConfig{
					Sources: &sources.Sources{
						Googleapis:  baseSrc.Googleapis,
						ProtobufSrc: baseSrc.ProtobufSrc,
						Discovery:   baseSrc.Discovery,
						Showcase:    "googleapis/gapic-showcase/schema",
					},
					ActiveRoots: []string{"protobuf-src", "showcase", "googleapis"},
					IncludeList: []string{"echo.proto"},
				},
			},
		},
		{
			name: "local service honors explicit ServiceConfigYAML and LocalProtoPath",
			cfg:  &config.Config{},
			lib: &config.Library{
				Name: "golden",
				Cpp:  &config.CppLibrary{LocalProtoPath: "local-root"},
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
				SpecificationSource: filepath.Join("local-root", "generator", "integration_tests"),
				ServiceConfig:       "generator/integration_tests/test.yaml",
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis", "discovery"},
					IncludeList: []string{"test.proto"},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := serviceToModelConfig(test.cfg, test.lib, test.svc, baseSrc, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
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
		ClassCommentSubstitutions:     []*config.CppCommentSubstitution{svcSub},
		MethodCommentSubstitutions:    []*config.CppCommentSubstitution{svcSub},
		ParameterCommentSubstitutions: []*config.CppCommentSubstitution{svcSub},
	}

	got := effectiveServiceConfig(lib, svc, "google/cloud/secretmanager/v1")
	want := &config.CppService{
		ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
		ProductPath:                   "google/cloud/secretmanager/v1",
		CopyrightYear:                 "2021",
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
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := Generate(t.Context(), &config.Config{}, test.lib, test.src)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Generate() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}
