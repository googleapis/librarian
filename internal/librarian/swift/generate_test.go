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

package swift

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
)

const (
	googleapisRoot = "../../../internal/testdata/googleapis"
	showcaseRoot   = "../../../internal/testdata/gapic-showcase"
	discoveryRoot  = "fake/path/to/testdata/discovery"
)

func absPath(t *testing.T, p string) string {
	t.Helper()
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func defaultSwiftConfig(t *testing.T) *config.SwiftPackage {
	// A package providing the `google.protobuf` API is required, as that package provides the
	// well-known types and the support for `Any`.
	t.Helper()
	return &config.SwiftPackage{
		Dependencies: []config.SwiftDependency{
			{Name: "FakeWkt", ApiPackage: "google.protobuf"},
		},
	}
}

func TestDefaultLibraryName(t *testing.T) {
	for _, test := range []struct {
		api  string
		want string
	}{
		{"google/cloud/secretmanager/v1", "google-cloud-secretmanager-v1"},
		{"google/maps/addressvalidation/v1", "google-maps-addressvalidation-v1"},
		{"google/api/v1", "google-api-v1"},
		{"grafeas/v1", "grafeas-v1"},
	} {
		t.Run(test.api, func(t *testing.T) {
			got := DefaultLibraryName(test.api)
			if got != test.want {
				t.Errorf("DefaultLibraryName(%q) = %q, want %q", test.api, got, test.want)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	testhelper.RequireCommand(t, "protoc")

	googleapisDir, err := filepath.Abs("../../testdata/googleapis")
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	libraries := []*config.Library{
		{
			Name:                "GoogleType",
			APIs:                []*config.API{{Path: "google/type"}},
			SpecificationFormat: config.SpecProtobuf,
			Swift:               defaultSwiftConfig(t),
		},
	}
	for _, library := range libraries {
		library.Output = filepath.Join(outDir, "generated", library.Name)
	}
	src := &sources.Sources{
		Googleapis: googleapisDir,
	}
	cfg := &config.Config{}

	for _, library := range libraries {
		if err := Generate(t.Context(), cfg, library, src); err != nil {
			t.Fatal(err)
		}
	}

	for _, library := range libraries {
		expectedFile := filepath.Join(library.Output, "README.md")
		if _, err := os.Stat(expectedFile); err != nil {
			t.Errorf("Stat(%s) returned error: %v", expectedFile, err)
		}
	}
}

func TestGenerateWithService(t *testing.T) {
	testhelper.RequireCommand(t, "protoc")

	googleapisDir, err := filepath.Abs("../../testdata/googleapis")
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	library := &config.Library{
		Name:                "google-cloud-secretmanager-v1",
		APIs:                []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		CopyrightYear:       "2038",
		SpecificationFormat: config.SpecProtobuf,
		Swift: &config.SwiftPackage{
			Dependencies: []config.SwiftDependency{
				{Name: "GoogleWKT", ApiPackage: "google.protobuf"},
				{Name: "GoogleGax", RequiredByServices: true},
				{Name: "GoogleAuth", RequiredByServices: true},
				{Name: "GoogleCloudLocation", ApiPackage: "google.cloud.location"},
				{Name: "GoogleIamV1", ApiPackage: "google.iam.v1"},
			},
			LibraryNameOverride: "GoogleCloudSecretManagerV1",
		},
	}
	library.Output = filepath.Join(outDir, "generated", "google-cloud-secretmanager-v1")
	src := &sources.Sources{Googleapis: googleapisDir}
	cfg := &config.Config{}
	if err := Generate(t.Context(), cfg, library, src); err != nil {
		t.Fatal(err)
	}

	wantFiles := []string{
		"README.md",
		".repo-metadata.json",
		"Package.swift",
	}
	for _, name := range wantFiles {
		expectedFile := filepath.Join(library.Output, name)
		if _, err := os.Stat(expectedFile); err != nil {
			t.Errorf("Stat(%s) returned error: %v", expectedFile, err)
		}
	}
}

func TestFormat(t *testing.T) {
	testhelper.RequireCommand(t, "swift-format")

	outDir := t.TempDir()
	libraryDir := filepath.Join(outDir, "LibraryOutput")
	moduleDir := filepath.Join(outDir, "ModuleOutput")

	for _, dir := range []string{libraryDir, moduleDir} {
		sourcesDir := filepath.Join(dir, "Sources")
		if err := os.MkdirAll(sourcesDir, 0o755); err != nil {
			t.Fatal(err)
		}
		filePath := filepath.Join(sourcesDir, "test.swift")
		// Write a file that needs formatting.
		if err := os.WriteFile(filePath, []byte("func foo(){\n  print(\"hello\")\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	library := &config.Library{
		Output: libraryDir,
		Swift: &config.SwiftPackage{
			Modules: []*config.SwiftModule{
				{
					Output: moduleDir,
				},
			},
		},
	}

	if err := Format(t.Context(), library); err != nil {
		t.Fatal(err)
	}

	// Verify that files in both directories were actually formatted.
	wantContent := []byte("func foo() {\n  print(\"hello\")\n}\n")
	for _, dir := range []string{libraryDir, moduleDir} {
		filePath := filepath.Join(dir, "Sources", "test.swift")
		gotContent, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gotContent, wantContent) {
			t.Errorf("ReadFile(%s) = %q, want %q", filePath, gotContent, wantContent)
		}
	}
}

func TestLibraryToModelConfig(t *testing.T) {
	for _, test := range []struct {
		name    string
		library *config.Library
		api     *config.API
		pc      *config.Protoc
		want    *parser.ModelConfig
	}{
		{
			name: "minimal config with protoc",
			library: &config.Library{
				Name:    "google-cloud-secretmanager",
				Version: "1.2.3",
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
			},
			pc: &config.Protoc{Version: "29.3"},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Protoc:              &config.Protoc{Version: "29.3"},
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"googleapis"},
				},
			},
		},
		{
			name: "showcase",
			library: &config.Library{
				Name:  "google-cloud-showcase",
				Roots: []string{"showcase", "googleapis"},
			},
			api: &config.API{
				Path: "schema/google/showcase/v1beta1",
			},
			pc: &config.Protoc{Version: "29.3"},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "schema/google/showcase/v1beta1",
				ServiceConfig:       "schema/google/showcase/v1beta1/showcase_v1beta1.yaml",
				Protoc:              &config.Protoc{Version: "29.3"},
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"showcase", "googleapis"},
				},
			},
		},
		{
			name: "minimal config",
			library: &config.Library{
				Name:    "google-cloud-secretmanager",
				Version: "1.2.3",
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"googleapis"},
				},
			},
		},
		{
			name: "minimal config preview",
			library: &config.Library{
				Name:    "google-cloud-secretmanager",
				Version: "0.2.3",
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"googleapis"},
				},
			},
		},
		{
			name: "explicit specification format",
			library: &config.Library{
				Name:                "google-cloud-secretmanager",
				Version:             "1.2.3",
				SpecificationFormat: config.SpecProtobuf,
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"googleapis"},
				},
			},
		},
		{
			name: "library level included_ids",
			library: &config.Library{
				Name:                "google-cloud-secretmanager",
				Version:             "1.2.3",
				SpecificationFormat: config.SpecProtobuf,
				Swift: &config.SwiftPackage{
					IncludedIDs: []string{".google.cloud.secretmanager.v1.SecretManagerService.GetSecret"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecProtobuf,
				SpecificationSource: "google/cloud/secretmanager/v1",
				ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"googleapis"},
				},
				Override: api.ModelOverride{
					IncludedIDs: []string{".google.cloud.secretmanager.v1.SecretManagerService.GetSecret"},
				},
			},
		},
		{
			name: "discovery config",
			library: &config.Library{
				Name:                "google-cloud-compute-v1",
				Version:             "1.2.3",
				Roots:               []string{"discovery", "googleapis"},
				SpecificationFormat: config.SpecDiscovery,
			},
			api: &config.API{
				Path: "discoveries/compute.v1.json",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecDiscovery,
				SpecificationSource: "discoveries/compute.v1.json",
				ServiceConfig:       "google/cloud/compute/v1/compute_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"discovery", "googleapis"},
				},
			},
		},
		{
			name: "discovery config with LRO",
			library: &config.Library{
				Name:                "google-cloud-compute-v1",
				Version:             "1.2.3",
				Roots:               []string{"discovery", "googleapis"},
				SpecificationFormat: config.SpecDiscovery,
				Swift: &config.SwiftPackage{
					Discovery: &config.SwiftDiscovery{
						OperationID: ".google.cloud.compute.v1.",
						Pollers: []config.SwiftPoller{
							{
								Prefix:   "compute/v1/projects/{project}/zones/{zone}",
								MethodID: ".google.cloud.compute.v1.zoneOperations.get",
							},
						},
					},
				},
			},
			api: &config.API{
				Path: "discoveries/compute.v1.json",
			},
			want: &parser.ModelConfig{
				Language:            config.LanguageSwift,
				SpecificationFormat: config.SpecDiscovery,
				SpecificationSource: "discoveries/compute.v1.json",
				ServiceConfig:       "google/cloud/compute/v1/compute_v1.yaml",
				Source: &sources.SourceConfig{
					ActiveRoots: []string{"discovery", "googleapis"},
				},
				Discovery: &api.Discovery{
					OperationID: ".google.cloud.compute.v1.",
					Pollers: []*api.Poller{
						{
							Prefix:   "compute/v1/projects/{project}/zones/{zone}",
							MethodID: ".google.cloud.compute.v1.zoneOperations.get",
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			srcs := &sources.Sources{
				Discovery:  absPath(t, discoveryRoot),
				Googleapis: absPath(t, googleapisRoot),
				Showcase:   absPath(t, showcaseRoot),
			}
			if test.want.Source == nil {
				t.Fatal("bad test expectation: test.want.Sources should not be nil")
			}
			// Avoid typing this in every input
			test.want.Source.Sources = srcs

			got, err := libraryToModelConfig(test.library, test.api, srcs, test.pc)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerate_Offboarded(t *testing.T) {
	for _, test := range []struct {
		name           string
		cfg            *config.Config
		src            *sources.Sources
		library        *config.Library
		wantModuleName string
		wantVersion    string
	}{
		{
			name: "nil config and sources without protos",
			cfg:  nil,
			src:  nil,
			library: &config.Library{
				Name:          "google-cloud-tpu-v2",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
			wantModuleName: "GoogleCloudTpuV2",
			wantVersion:    "0.7.0",
		},
		{
			name: "missing proto sources and bypasses dependency resolution and modules",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{Name: "google-gax", Version: "1.0.0"},
				},
			},
			src: &sources.Sources{
				Googleapis: filepath.Join(t.TempDir(), "does-not-exist"),
			},
			library: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.8.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
					Dependencies: []config.SwiftDependency{
						{Name: "GoogleGax", Path: "pkgs/google-gax"},
					},
					Modules: []*config.SwiftModule{
						{Output: "should/not/run", APIPath: "google/cloud/missing/v1"},
					},
				},
			},
			wantModuleName: "GoogleCloudBeyondCorpAppConnectionsV1",
			wantVersion:    "0.8.0",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := filepath.Join(t.TempDir(), "swift-"+test.library.Name)
			test.library.Output = outDir

			if err := Generate(t.Context(), test.cfg, test.library, test.src); err != nil {
				t.Fatal(err)
			}

			// Verify dependency versions were not resolved onto offboarded libraries.
			if test.library.Swift != nil && len(test.library.Swift.Dependencies) > 0 {
				if got := test.library.Swift.Dependencies[0].Version; got != "" {
					t.Errorf("dependency version = %q, want empty (ResolveDependencyVersions should be skipped)", got)
				}
			}

			wantFiles := []string{
				".spi.yml",
				"Package.swift",
				"README.md",
				filepath.Join("Sources", test.wantModuleName, test.wantModuleName+".docc", "Index.md"),
				filepath.Join("Sources", test.wantModuleName, "PackageVersion.swift"),
			}
			for _, rel := range wantFiles {
				if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
					t.Errorf("Stat(%s) returned error: %v", rel, err)
				}
			}
			testhelper.CheckFileNotExist(t, outDir, ".repo-metadata.json")

			versionContent := testhelper.ReadFile(t, outDir, "Sources", test.wantModuleName, "PackageVersion.swift")
			testhelper.CheckContains(t, "PackageVersion.swift", versionContent,
				`static let version: Swift.String = "`+test.wantVersion+`"`,
			)
		})
	}
}

func TestGenerate_OffboardedFormatAndBuild(t *testing.T) {
	testhelper.RequireCommand(t, "swift-format")

	outDir := filepath.Join(t.TempDir(), "swift-google-cloud-beyondcorp-appconnections-v1")
	library := &config.Library{
		Name:          "google-cloud-beyondcorp-appconnections-v1",
		Version:       "0.8.0",
		CopyrightYear: "2026",
		Offboarded:    true,
		Output:        outDir,
		Swift: &config.SwiftPackage{
			LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
		},
	}

	if err := Generate(t.Context(), nil, library, nil); err != nil {
		t.Fatal(err)
	}
	if err := Format(t.Context(), library); err != nil {
		t.Fatal(err)
	}

	lintCmd := exec.CommandContext(
		t.Context(),
		"swift-format", "lint", "--strict", "-r",
		filepath.Join(outDir, "Sources"),
		filepath.Join(outDir, "Package.swift"),
	)
	if out, err := lintCmd.CombinedOutput(); err != nil {
		t.Fatalf("swift-format lint --strict failed: %v\n%s", err, out)
	}

	t.Run("swift build", func(t *testing.T) {
		if testing.Short() {
			t.Skip("slow test: compiles swift tombstone package")
		}
		testhelper.RequireCommand(t, "swift")

		args := []string{"build", "--package-path", outDir, "-Xswiftc", "-warnings-as-errors"}
		if _, err := os.Stat("/usr/bin/gcc"); err == nil {
			args = append(args, "-Xcc", "--gcc-toolchain=/usr", "-Xcxx", "--gcc-toolchain=/usr")
		}
		cmd := exec.CommandContext(t.Context(), "swift", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("swift %v failed: %v\n%s", args, err, out)
		}
	})
}

func TestFormat_OffboardedIgnoresModules(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, shell script stub does not work")
	}
	binDir := t.TempDir()
	argsFile := filepath.Join(t.TempDir(), "args.txt")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\n"
	testhelper.WriteExecutable(t, filepath.Join(binDir, "swift-format"), stub)
	t.Setenv("PATH", binDir)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	rootDir := filepath.Join(t.TempDir(), "swift-google-cloud-tpu-v2")
	staleModuleDir := filepath.Join(rootDir, "Sources", "GoogleCloudTpuV2", "version")
	library := &config.Library{
		Name:       "google-cloud-tpu-v2",
		Offboarded: true,
		Output:     rootDir,
		Swift: &config.SwiftPackage{
			Modules: []*config.SwiftModule{
				{Output: staleModuleDir},
			},
		},
	}

	if err := Format(t.Context(), library); err != nil {
		t.Fatal(err)
	}

	gotArgs := strings.Fields(testhelper.ReadFile(t, argsFile))
	wantArgs := []string{"format", "--in-place", "--recursive", rootDir}
	if diff := cmp.Diff(wantArgs, gotArgs); diff != "" {
		t.Errorf("swift-format args mismatch (-want +got):\n%s", diff)
	}
}
