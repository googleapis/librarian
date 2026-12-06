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
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
)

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
		{
			name: "additional proto matching mixin is not duplicated in ExtraProtoFiles or omitted",
			cfg:  &config.Config{},
			lib:  &config.Library{Name: "secretmanager", Cpp: &config.CppLibrary{}},
			svc: &config.CppService{
				ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
				ProductPath:          "google/cloud/secretmanager/v1",
				AdditionalProtoFiles: []string{"google/cloud/location/locations.proto"},
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageCpp,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ExplicitProtoFiles:  []string{"google/cloud/secretmanager/v1/service.proto"},
				ExtraProtoFiles: []string{
					"google/cloud/location/locations.proto",
					"google/iam/v1/iam_policy.proto",
					"google/longrunning/operations.proto",
				},
				ServiceConfig: "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					Sources:     baseSrc,
					ActiveRoots: []string{"protobuf-src", "googleapis"},
				},
			},
			wantOmitted: []string{
				"google.iam.v1.IAMPolicy",
				"google.longrunning.Operations",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan, err := buildServiceModelConfigs(test.cfg, test.lib, test.svc, baseSrc, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, plan.modelConfigs[0]); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantOmitted, plan.mixinOmitted); diff != "" {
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

	plan, err := buildServiceModelConfigs(&config.Config{}, lib, svc, baseSrc, nil)
	if err != nil {
		t.Fatal(err)
	}
	gotCfgs, gotOmitted := plan.modelConfigs, plan.mixinOmitted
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
			Acronyms:                      []string{"IAM"},
			HTTPOperationServices:         []*config.CppHTTPOperationService{{Service: "GlobalOperations"}},
			PaginationOverrides:           []*config.CppPaginationOverride{{FieldName: "items", MessageType: "Item"}},
		},
	}
	svc := &config.CppService{
		ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
		ProductPath:                   "google/cloud/secretmanager/v1/",
		OmittedServices:               []string{"ExistingOmitted"},
		ClassCommentSubstitutions:     []*config.CppCommentSubstitution{svcSub},
		MethodCommentSubstitutions:    []*config.CppCommentSubstitution{svcSub},
		ParameterCommentSubstitutions: []*config.CppCommentSubstitution{svcSub},
		Acronyms:                      []string{"KMS"},
		HTTPOperationServices:         []*config.CppHTTPOperationService{{Service: "ZoneOperations"}},
		PaginationOverrides:           []*config.CppPaginationOverride{{FieldName: "rows", MessageType: "Row"}},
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
		Acronyms:                      []string{"IAM", "KMS"},
		HTTPOperationServices:         []*config.CppHTTPOperationService{{Service: "GlobalOperations"}, {Service: "ZoneOperations"}},
		PaginationOverrides:           []*config.CppPaginationOverride{{FieldName: "items", MessageType: "Item"}, {FieldName: "rows", MessageType: "Row"}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
