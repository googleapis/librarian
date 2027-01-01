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

package librarian

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/rust"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/yaml"
)

func TestValidateLibraries(t *testing.T) {
	for _, test := range []struct {
		name string
		cfg  *config.Config
	}{
		{
			name: "valid libraries",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{Name: "google-cloud-secretmanager-v1"},
					{Name: "google-cloud-storage-v1"},
				},
			},
		},
		{
			name: "allowed duplicate api paths for ruby",
			cfg: &config.Config{
				Language: config.LanguageRuby,
				Libraries: []*config.Library{
					{
						Name: "google-cloud-example",
						APIs: []*config.API{{Path: "google/cloud/example/v1"}},
					},
					{
						Name: "google-cloud-example-v1",
						APIs: []*config.API{{Path: "google/cloud/example/v1"}},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateLibraries(test.cfg); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidateLibraries_Error(t *testing.T) {
	for _, test := range []struct {
		name      string
		libraries []*config.Library
		wantErr   error
	}{
		{
			name: "duplicate library names",
			libraries: []*config.Library{
				{Name: "google-cloud-secretmanager-v1"},
				{Name: "google-cloud-secretmanager-v1"},
			},
			wantErr: errDuplicateLibraryName,
		},
		{
			name: "duplicate api paths",
			libraries: []*config.Library{
				{
					Name: "lib1",
					APIs: []*config.API{{Path: "google/iam/v1"}},
				},
				{
					Name: "lib2",
					APIs: []*config.API{{Path: "google/iam/v1"}},
				},
			},
			wantErr: errDuplicateAPIPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Libraries: test.libraries,
			}
			err := validateLibraries(cfg)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("expected %v, got %v", test.wantErr, err)
			}
		})
	}
}

func TestValidateTools(t *testing.T) {
	for _, test := range []struct {
		name   string
		config *config.Config
	}{
		{
			name:   "no tools",
			config: &config.Config{},
		},
		{
			name: "valid tools",
			config: &config.Config{
				Tools: &config.Tools{
					Cargo: []*config.CargoTool{
						{Name: "taplo-cli", Version: "0.10.0"},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateTools(test.config); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidateTools_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		config  *config.Config
		wantErr error
	}{
		{
			name: "missing version",
			config: &config.Config{
				Tools: &config.Tools{
					Cargo: []*config.CargoTool{
						{Name: "taplo-cli"},
					},
				},
			},
			wantErr: rust.ErrMissingToolVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateTools(test.config)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("expected %v, got %v", test.wantErr, err)
			}
		})
	}
}

func TestFormatConfig(t *testing.T) {
	for _, test := range []struct {
		name  string
		input *config.Config
		got   func(*config.Config) []string
		want  []string
	}{
		{
			name: "sorts libraries by name",
			input: &config.Config{
				Libraries: []*config.Library{
					{Name: "google-cloud-storage-v1"},
					{Name: "google-cloud-bigquery-v1"},
					{Name: "google-cloud-secretmanager-v1"},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, lib := range c.Libraries {
					names = append(names, lib.Name)
				}
				return names
			},
			want: []string{
				"google-cloud-bigquery-v1",
				"google-cloud-secretmanager-v1",
				"google-cloud-storage-v1",
			},
		},
		{
			name: "sorts apis by version",
			input: &config.Config{
				Libraries: []*config.Library{
					{
						Name: "lib",
						APIs: []*config.API{
							{Path: "google/cloud/storage/v1"},
							{Path: "google/cloud/storage/v2"},
						},
					},
				},
			},
			got: func(c *config.Config) []string {
				var paths []string
				for _, api := range c.Libraries[0].APIs {
					paths = append(paths, api.Path)
				}
				return paths
			},
			want: []string{
				"google/cloud/storage/v2",
				"google/cloud/storage/v1",
			},
		},
		{
			name: "sorts default rust dependencies by name",
			input: &config.Config{
				Default: &config.Default{
					Rust: &config.RustDefault{
						PackageDependencies: []*config.RustPackageDependency{
							{Name: "z"},
							{Name: "a"},
						},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, dep := range c.Default.Rust.PackageDependencies {
					names = append(names, dep.Name)
				}
				return names
			},
			want: []string{"a", "z"},
		},
		{
			name: "sorts library rust dependencies by name",
			input: &config.Config{
				Libraries: []*config.Library{
					{
						Name: "lib",
						Rust: &config.RustCrate{
							PackageDependencies: []*config.RustPackageDependency{
								{Name: "y"},
								{Name: "b"},
							},
						},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, dep := range c.Libraries[0].Rust.PackageDependencies {
					names = append(names, dep.Name)
				}
				return names
			},
			want: []string{"b", "y"},
		},
		{
			name: "sorts default swift dependencies by name",
			input: &config.Config{
				Default: &config.Default{
					Swift: &config.SwiftDefault{
						Dependencies: []config.SwiftDependency{
							{Name: "z"},
							{Name: "a"},
						},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, dep := range c.Default.Swift.Dependencies {
					names = append(names, dep.Name)
				}
				return names
			},
			want: []string{"a", "z"},
		},
		{
			name: "sorts library swift dependencies by name",
			input: &config.Config{
				Libraries: []*config.Library{
					{
						Name: "lib",
						Swift: &config.SwiftPackage{
							Dependencies: []config.SwiftDependency{
								{Name: "y"},
								{Name: "b"},
							},
						},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, dep := range c.Libraries[0].Swift.Dependencies {
					names = append(names, dep.Name)
				}
				return names
			},
			want: []string{"b", "y"},
		},
		{
			name: "sorts cargo tools by name",
			input: &config.Config{
				Tools: &config.Tools{
					Cargo: []*config.CargoTool{
						{Name: "taplo-cli", Version: "0.10.0"},
						{Name: "cargo-semver-checks", Version: "0.46.0"},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, tool := range c.Tools.Cargo {
					names = append(names, tool.Name)
				}
				return names
			},
			want: []string{"cargo-semver-checks", "taplo-cli"},
		},
		{
			name: "sorts pnpm tools by name",
			input: &config.Config{
				Tools: &config.Tools{
					PNPM: []*config.PNPMTool{
						{Name: "gapic-tools", Version: "1.0.5"},
						{Name: "gapic-generator-typescript", Version: "1.0.0"},
						{Name: "gapic-node-processing", Version: "0.1.7"},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, tool := range c.Tools.PNPM {
					names = append(names, tool.Name)
				}
				return names
			},
			want: []string{
				"gapic-generator-typescript",
				"gapic-node-processing",
				"gapic-tools",
			},
		},
		{
			name: "sorts pip tools by name",
			input: &config.Config{
				Tools: &config.Tools{
					Pip: []*config.PipTool{
						{Name: "synthtool", Version: "abc123"},
						{Name: "nox", Version: "2024.1.1"},
					},
				},
			},
			got: func(c *config.Config) []string {
				var names []string
				for _, tool := range c.Tools.Pip {
					names = append(names, tool.Name)
				}
				return names
			},
			want: []string{"nox", "synthtool"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := formatConfig(test.input)
			got := test.got(cfg)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTidyCommand(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)
	configPath := filepath.Join(tempDir, config.LibrarianYAML)
	configContent := fmt.Sprintf(`language: rust
version: %s
sources:
  googleapis:
    commit: 94ccedca05acb0bb60780789e93371c9e4100ddc
    sha256: fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba
libraries:
  - name: google-cloud-storage-v1
    version: "1.0.0"
  - name: google-cloud-bigquery-v1
    version: "2.0.0"
`, sample.LibrarianVersion)
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), "librarian", "tidy"); err != nil {
		t.Fatal(err)
	}

	cfg, err := yaml.Read[config.Config](configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Version != sample.LibrarianVersion {
		t.Errorf("version = %q, want %q", cfg.Version, sample.LibrarianVersion)
	}

	var got []string
	for _, lib := range cfg.Libraries {
		got = append(got, lib.Name)
	}
	want := []string{
		"google-cloud-bigquery-v1",
		"google-cloud-storage-v1",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestTidy_DerivableFields(t *testing.T) {
	googleapisSource := &config.Sources{
		Googleapis: &config.Source{
			Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
			SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
		},
	}
	for _, test := range []struct {
		name                    string
		config                  *config.Config
		wantPath                string
		wantNumLibs             int
		wantNumAPIs             int
		wantSpecificationFormat string
	}{
		{
			name: "derivable fields removed",
			config: &config.Config{
				Sources: googleapisSource,
				Libraries: []*config.Library{
					{
						Name:                "google-cloud-accessapproval-v1",
						SpecificationFormat: config.SpecProtobuf,
						APIs: []*config.API{
							{
								Path: "google/cloud/accessapproval/v1",
							},
						},
					},
				},
			},
			wantPath:                "",
			wantNumLibs:             1,
			wantNumAPIs:             0,
			wantSpecificationFormat: "",
		},
		{
			name: "non-derivable path not removed",
			config: &config.Config{
				Sources: googleapisSource,
				Libraries: []*config.Library{
					{
						Name: "google-cloud-aiplatform-v1-schema-predict-instance",
						APIs: []*config.API{
							{
								Path: "src/generated/cloud/aiplatform/schema/predict/instance",
							},
						},
					},
				},
			},
			wantPath:    "src/generated/cloud/aiplatform/schema/predict/instance",
			wantNumLibs: 1,
			wantNumAPIs: 1,
		},
		{
			name: "api removed if only derivable path",
			config: &config.Config{
				Sources: googleapisSource,
				Libraries: []*config.Library{
					{
						Name: "google-cloud-orgpolicy-v1",
						APIs: []*config.API{
							{
								Path: "google/cloud/orgpolicy/v1",
							},
						},
					},
				},
			},
			wantPath:    "",
			wantNumLibs: 1,
			wantNumAPIs: 0,
		},
		{
			name: "do not derive api path for Python library",
			config: &config.Config{
				Language: config.LanguagePython,
				Sources:  googleapisSource,
				Libraries: []*config.Library{
					{
						Name: "google-shopping-type",
						APIs: []*config.API{
							{
								Path: "google/shopping/type",
							},
						},
					},
				},
			},
			wantPath:    "google/shopping/type",
			wantNumLibs: 1,
			wantNumAPIs: 1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			if err := RunTidyOnConfig(t.Context(), tempDir, test.config); err != nil {
				t.Fatal(err)
			}
			cfg, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
			if err != nil {
				t.Fatal(err)
			}

			if len(cfg.Libraries) != test.wantNumLibs {
				t.Fatalf("wrong number of libraries")
			}
			lib := cfg.Libraries[0]
			if len(lib.APIs) != test.wantNumAPIs {
				t.Fatalf("wrong number of apis")
			}
			if test.wantNumAPIs > 0 {
				ch := lib.APIs[0]
				if ch.Path != test.wantPath {
					t.Errorf("path should be %s, got %q", test.wantPath, ch.Path)
				}
			}
			if lib.SpecificationFormat != test.wantSpecificationFormat {
				t.Errorf("specification_format = %q, want %q", lib.SpecificationFormat, test.wantSpecificationFormat)
			}
		})
	}
}

func TestTidy_DuplicateError(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &config.Config{
		Language: config.LanguageRust,
		Sources: &config.Sources{
			Googleapis: &config.Source{
				Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
				SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
			},
		},
		Libraries: []*config.Library{
			{
				Name:    "google-cloud-storage-v1",
				Version: "1.0.0",
			},
			{
				Name:    "google-cloud-storage-v1",
				Version: "2.0.0",
			},
		},
	}

	err := RunTidyOnConfig(t.Context(), tempDir, cfg)
	if err == nil {
		t.Fatal("expected error for duplicate library")
	}
	if !errors.Is(err, errDuplicateLibraryName) {
		t.Errorf("expected %v, got %v", errDuplicateLibraryName, err)
	}
}

func TestTidy_DerivableOutput(t *testing.T) {
	googleapisSource := &config.Sources{
		Googleapis: &config.Source{
			Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
			SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
		},
	}
	for _, test := range []struct {
		name     string
		language string
		libName  string
		output   string
	}{
		{
			name:     "rust derivable output",
			language: config.LanguageRust,
			libName:  "google-cloud-secretmanager-v1",
			output:   "generated/cloud/secretmanager/v1",
		},
		{
			name:     "java derivable output",
			language: config.LanguageJava,
			libName:  "secretmanager",
			output:   "generated/java-secretmanager",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			lib := &config.Library{
				Name:   test.libName,
				Output: test.output,
				Roots:  []string{"googleapis"},
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			}
			if test.language == config.LanguageJava {
				lib.Java = &config.JavaModule{ReleasedVersion: "1.0.0"}
			}
			cfg := &config.Config{
				Language: test.language,
				Default: &config.Default{
					Output: "generated/",
					Java: &config.JavaDefault{
						LibrariesBOMVersion: "1.0.0",
					},
				},
				Sources:   googleapisSource,
				Libraries: []*config.Library{lib},
			}
			if test.language == config.LanguageJava {
				cfg.Libraries = append(cfg.Libraries, &config.Library{Name: "google-cloud-java", Version: "1.0.0"}, &config.Library{Name: "google-cloud-pom-parent", Version: "1.0.0"})
			}
			if err := RunTidyOnConfig(t.Context(), tempDir, cfg); err != nil {
				t.Fatal(err)
			}
			got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
			if err != nil {
				t.Fatal(err)
			}
			expectedLen := 1
			if test.language == config.LanguageJava {
				expectedLen = 3
			}
			if len(got.Libraries) != expectedLen {
				t.Fatalf("expected %d library, got %d", expectedLen, len(got.Libraries))
			}
			if got.Libraries[0].Output != "" {
				t.Errorf("expected output to be empty, got %q", got.Libraries[0].Output)
			}
		})
	}
}

func TestTidy_DerivableAPIPath(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &config.Config{
		Language: config.LanguageDart,
		Default: &config.Default{
			Output: "generated/",
			Dart: &config.DartPackage{
				SDKVersion: "^3.9.0",
			},
		},
		Sources: &config.Sources{
			Googleapis: &config.Source{
				Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
				SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
			},
		},
		Libraries: []*config.Library{
			{
				Name:  "google_cloud_secretmanager_v1",
				Roots: []string{"googleapis"},
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			},
		},
	}
	if err := RunTidyOnConfig(t.Context(), tempDir, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Libraries) != 1 {
		t.Fatalf("expected 1 library, got %d", len(got.Libraries))
	}
	if len(got.Libraries[0].APIs) != 0 {
		t.Fatalf("expected 0 APIs, got %d", len(got.Libraries[0].APIs))
	}
}

func TestTidy_DerivableRoots(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &config.Config{
		Language: config.LanguageRust,
		Default: &config.Default{
			Output: "generated/",
		},
		Sources: &config.Sources{
			Googleapis: &config.Source{
				Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
				SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
			},
		},
		Libraries: []*config.Library{
			{
				Name:  "google-cloud-secretmanager-v1",
				Roots: []string{"googleapis"},
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			},
		},
	}
	if err := RunTidyOnConfig(t.Context(), tempDir, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Libraries) != 1 {
		t.Fatalf("expected 1 library, got %d", len(got.Libraries))
	}
	if got.Libraries[0].Roots != nil {
		t.Errorf("expected roots to be nil, got %q", got.Libraries[0].Roots)
	}
}

func TestTidy_UnusedSections(t *testing.T) {
	for _, test := range []struct {
		name        string
		cfg         *config.Config
		wantTools   *config.Tools
		wantDefault *config.Default
	}{
		{
			name: "empty sections removed",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "commit"},
				},
				Tools:   &config.Tools{},
				Default: &config.Default{},
			},
			wantTools:   nil,
			wantDefault: nil,
		},
		{
			name: "non-empty sections preserved",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "commit"},
				},
				Tools:   &config.Tools{Cargo: []*config.CargoTool{{Name: "taplo", Version: "1.0"}}},
				Default: &config.Default{Output: "output"},
			},
			wantTools:   &config.Tools{Cargo: []*config.CargoTool{{Name: "taplo", Version: "1.0"}}},
			wantDefault: &config.Default{Output: "output"},
		},
		{
			name: "maven preserved",
			cfg: &config.Config{
				Language:  config.LanguageJava,
				Libraries: []*config.Library{{Name: "google-cloud-java", Version: "1.0.0"}, {Name: "google-cloud-pom-parent", Version: "1.0.0"}},
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "commit"},
				},
				Tools: &config.Tools{Maven: []*config.MavenTool{{Name: "artifact", Version: "1.2.3"}}},
				Default: &config.Default{
					Java: &config.JavaDefault{
						LibrariesBOMVersion: "1.0",
					},
				},
			},
			wantTools: &config.Tools{Maven: []*config.MavenTool{{Name: "artifact", Version: "1.2.3"}}},
			wantDefault: &config.Default{
				Java: &config.JavaDefault{
					LibrariesBOMVersion: "1.0",
				},
			},
		},
		{
			name: "protoc preserved",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "commit"},
				},
				Tools:   &config.Tools{Protoc: &config.Protoc{Version: "33.2", SHA256: "123abc"}},
				Default: &config.Default{},
			},
			wantTools:   &config.Tools{Protoc: &config.Protoc{Version: "33.2", SHA256: "123abc"}},
			wantDefault: nil,
		},
		{
			name: "gems preserved",
			cfg: &config.Config{
				Language: config.LanguageRuby,
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "commit"},
				},
				Tools: &config.Tools{
					Gem: []*config.GemTool{
						{
							Name:    "gapic-generator",
							Version: "0.49.0",
						},
						{
							Name:    "grpc",
							Version: "1.78.1",
						},
					},
				},
				Default: &config.Default{},
			},
			wantTools: &config.Tools{
				Gem: []*config.GemTool{
					{
						Name:    "gapic-generator",
						Version: "0.49.0",
					},
					{
						Name:    "grpc",
						Version: "1.78.1",
					},
				},
			},
			wantDefault: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			if err := RunTidyOnConfig(t.Context(), tempDir, test.cfg); err != nil {
				t.Fatal(err)
			}
			got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantTools, got.Tools); diff != "" {
				t.Errorf("Tools mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantDefault, got.Default); diff != "" {
				t.Errorf("Default mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTidy_MissingGoogleApisSource(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &config.Config{
		Language: config.LanguageRust,
		Libraries: []*config.Library{
			{
				Name:    "google-cloud-storage-v1",
				Version: "1.0.0",
			},
			{
				Name:    "google-cloud-bigquery-v1",
				Version: "2.0.0",
			},
		},
	}
	err := RunTidyOnConfig(t.Context(), tempDir, cfg)
	if err == nil {
		t.Fatalf("expected error, got %v", nil)
	}
	if !errors.Is(err, errNoGoogleapiSourceInfo) {
		t.Errorf("mismatch error want %v got %v", errNoGoogleapiSourceInfo, err)
	}
}

func TestTidy_SkipGenerate(t *testing.T) {
	tempDir := t.TempDir()
	cfg := &config.Config{
		Language: config.LanguageRust,
		Sources: &config.Sources{
			Googleapis: &config.Source{
				Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
				SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
			},
		},
		Libraries: []*config.Library{
			{
				Name:         "google-cloud-storage",
				SkipGenerate: true,
				Output:       "src/storage",
			},
		},
	}
	if err := RunTidyOnConfig(t.Context(), tempDir, cfg); err != nil {
		t.Fatal(err)
	}
	cfg, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Libraries) != 1 {
		t.Fatalf("expected 1 library, got %d", len(cfg.Libraries))
	}
	if !cfg.Libraries[0].SkipGenerate {
		t.Errorf("expected skip_generate to be true for mixed library, got false")
	}
}

func TestTidy_Offboarded(t *testing.T) {
	googleapisSource := &config.Sources{
		Googleapis: &config.Source{
			Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
			SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
		},
	}
	for _, test := range []struct {
		name string
		cfg  *config.Config
		want []*config.Library
	}{
		{
			name: "rust offboarded strips derivable output with trailing slash and preserves offboarded",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources:  googleapisSource,
				Default:  &config.Default{Output: "src/generated"},
				Libraries: []*config.Library{
					{
						Name:       "google-cloud-beyondcorp-appconnections-v1",
						Version:    "1.16.0",
						Offboarded: true,
						Output:     "src/generated/cloud/beyondcorp/appconnections/v1/",
					},
				},
			},
			want: []*config.Library{
				{
					Name:       "google-cloud-beyondcorp-appconnections-v1",
					Version:    "1.16.0",
					Offboarded: true,
				},
			},
		},
		{
			name: "rust offboarded preserves non-default output",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources:  googleapisSource,
				Default:  &config.Default{Output: "src/generated"},
				Libraries: []*config.Library{
					{
						Name:       "google-cloud-showcase-v1beta1",
						Version:    "1.0.0",
						Offboarded: true,
						Output:     "src/generated/showcase",
					},
				},
			},
			want: []*config.Library{
				{
					Name:       "google-cloud-showcase-v1beta1",
					Version:    "1.0.0",
					Offboarded: true,
					Output:     "src/generated/showcase",
				},
			},
		},
		{
			name: "non-offboarded veneer with no apis keeps output even if it matches default",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources:  googleapisSource,
				Default:  &config.Default{Output: "src/generated"},
				Libraries: []*config.Library{
					{
						Name:    "google-cloud-timeseriesinsights-v1",
						Version: "2.0.0",
						Output:  "src/generated/cloud/timeseriesinsights/v1",
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-cloud-timeseriesinsights-v1",
					Version: "2.0.0",
					Output:  "src/generated/cloud/timeseriesinsights/v1",
				},
			},
		},
		{
			name: "rust offboarded handles nil default without panicking",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources:  googleapisSource,
				Libraries: []*config.Library{
					{
						Name:       "google-cloud-secretmanager-v1",
						Version:    "1.0.0",
						Offboarded: true,
						Output:     "cloud/secretmanager/v1",
					},
					{
						Name:       "google-cloud-showcase-v1beta1",
						Version:    "1.0.0",
						Offboarded: true,
						Output:     "src/generated/showcase",
					},
				},
			},
			want: []*config.Library{
				{
					Name:       "google-cloud-secretmanager-v1",
					Version:    "1.0.0",
					Offboarded: true,
				},
				{
					Name:       "google-cloud-showcase-v1beta1",
					Version:    "1.0.0",
					Offboarded: true,
					Output:     "src/generated/showcase",
				},
			},
		},
		{
			name: "swift offboarded strips derivable output and preserves overrides",
			cfg: &config.Config{
				Language: config.LanguageSwift,
				Sources:  googleapisSource,
				Default:  &config.Default{Output: "generated"},
				Libraries: []*config.Library{
					{
						Name:       "google-cloud-beyondcorp-appconnections-v1",
						Version:    "0.7.0",
						Offboarded: true,
						Output:     "generated/swift-google-cloud-beyondcorp-appconnections-v1",
						Swift: &config.SwiftPackage{
							LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
							PackageNameOverride: "swift-custom-beyondcorp",
						},
					},
				},
			},
			want: []*config.Library{
				{
					Name:       "google-cloud-beyondcorp-appconnections-v1",
					Version:    "0.7.0",
					Offboarded: true,
					Swift: &config.SwiftPackage{
						LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
						PackageNameOverride: "swift-custom-beyondcorp",
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			if err := RunTidyOnConfig(t.Context(), tempDir, test.cfg); err != nil {
				t.Fatal(err)
			}
			got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got.Libraries); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTidy_PreservesComments(t *testing.T) {
	for _, test := range []struct {
		name string
		cfg  *config.Config
	}{
		{
			name: "single-line comments",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources: &config.Sources{
					Comment: "sources comment",
					Googleapis: &config.Source{
						Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
						SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
					},
				},
				Tools: &config.Tools{
					Comment: "tools comment",
					Cargo: []*config.CargoTool{
						{
							Name:    "taplo",
							Version: "1.0",
						},
					},
				},
				Default: &config.Default{
					Output: "src/generated",
				},
				Libraries: []*config.Library{
					{
						Name:    "google-cloud-storage",
						Version: "1.0.0",
						Comment: "special comment about storage config",
						APIs: []*config.API{
							{
								Path: "google/cloud/storage/v1",
							},
						},
					},
				},
			},
		},
		{
			name: "multiline long comments",
			cfg: &config.Config{
				Language: config.LanguageRust,
				Sources: &config.Sources{
					Comment: "Line 1: sources comment explaining repository choices in detail.\nLine 2: additional context on why this specific commit is pinned and how updates are managed.\n",
					Googleapis: &config.Source{
						Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
						SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
					},
				},
				Tools: &config.Tools{
					Comment: `Line 1: tools comment explaining required toolchain versions and rationale.
Line 2: more details regarding tool versions and installation procedures.`,
					Cargo: []*config.CargoTool{
						{
							Name:    "taplo",
							Version: "1.0",
						},
					},
				},
				Default: &config.Default{
					Output: "src/generated",
				},
				Libraries: []*config.Library{
					{
						Name:    "google-cloud-storage",
						Version: "1.0.0",
						Comment: `Line 1: this library requires a long multiline comment to describe its complex configuration requirements in full detail.
Line 2: additional instructions and context for this client library across multiple lines of documentation.
Line 3: third line with UTF-8 characters: café, résumé, åäö, 中文.`,
						APIs: []*config.API{
							{
								Path: "google/cloud/storage/v1",
							},
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			if err := RunTidyOnConfig(t.Context(), tempDir, test.cfg); err != nil {
				t.Fatal(err)
			}
			got, err := yaml.Read[config.Config](filepath.Join(tempDir, config.LibrarianYAML))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.cfg, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTidy_CopyrightYear(t *testing.T) {
	for _, test := range []struct {
		name              string
		inputYAML         string
		wantHeaderLine    string
		wantCopyrightYear string
	}{
		{
			name: "configured copyright year",
			inputYAML: `# Copyright 2024 Google LLC
language: rust
copyright_year: "2024"
sources:
  googleapis:
    commit: 94ccedca05acb0bb60780789e93371c9e4100ddc
    sha256: fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba
`,
			wantHeaderLine:    "# Copyright 2024 Google LLC\n",
			wantCopyrightYear: "2024",
		},
		{
			name: "omitted copyright year defaults to current year",
			inputYAML: `language: rust
sources:
  googleapis:
    commit: 94ccedca05acb0bb60780789e93371c9e4100ddc
    sha256: fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba
`,
			wantHeaderLine:    fmt.Sprintf("# Copyright %s Google LLC\n", strconv.Itoa(time.Now().Year())),
			wantCopyrightYear: "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			if err := os.WriteFile(config.LibrarianYAML, []byte(test.inputYAML), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := Run(t.Context(), "librarian", "tidy"); err != nil {
				t.Fatal(err)
			}
			first, err := os.ReadFile(config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(first), test.wantHeaderLine) {
				t.Errorf("got YAML =\n%s\nwant prefix %q", string(first), test.wantHeaderLine)
			}
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantCopyrightYear, cfg.CopyrightYear); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if err := Run(t.Context(), "librarian", "tidy"); err != nil {
				t.Fatal(err)
			}
			second, err := os.ReadFile(config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(first), string(second)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateSources(t *testing.T) {
	for _, test := range []struct {
		name string
		cfg  *config.Config
	}{
		{
			name: "commit sources",
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "abc", SHA256: "sha"},
					Showcase:   &config.Source{Commit: "def", SHA256: "sha"},
				},
			},
		},
		{
			name: "showcase release version",
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "abc", SHA256: "sha"},
					Showcase:   &config.Source{Version: "0.45.0", SHA256: "sha"},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateSources(test.cfg); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidateSources_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		cfg     *config.Config
		wantErr error
	}{
		{
			name:    "missing sources",
			cfg:     &config.Config{},
			wantErr: errNoGoogleapiSourceInfo,
		},
		{
			name: "missing googleapis",
			cfg: &config.Config{
				Sources: &config.Sources{
					Showcase: &config.Source{Version: "0.45.0", SHA256: "sha"},
				},
			},
			wantErr: errNoGoogleapiSourceInfo,
		},
		{
			name: "conflicting commit and version on showcase",
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Commit: "abc", SHA256: "sha"},
					Showcase:   &config.Source{Commit: "def", Version: "0.45.0", SHA256: "sha"},
				},
			},
			wantErr: errConflictingSourceRef,
		},
		{
			name: "unsupported version on googleapis",
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Version: "1.0.0", SHA256: "sha"},
				},
			},
			wantErr: errUnsupportedSourceVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := validateSources(test.cfg)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validateSources() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}
