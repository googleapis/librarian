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

package librarian

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/yaml"
)

// offboardTestSources uses commit+sha256 without dir to verify offboard never
// fetches sources or reads protos from disk.
var offboardTestSources = &config.Sources{
	Googleapis: &config.Source{
		Commit: "94ccedca05acb0bb60780789e93371c9e4100ddc",
		SHA256: "fff40946e897d96bbdccd566cb993048a87029b7e08eacee3fe99eac792721ba",
	},
}

func writeOffboardConfig(t *testing.T, cfg *config.Config) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
		t.Fatal(err)
	}
}

func assertOffboardErrorNoMutation(t *testing.T, cfg *config.Config, target string, wantErr error) {
	t.Helper()
	writeOffboardConfig(t, cfg)
	wantYAML, err := os.ReadFile(config.LibrarianYAML)
	if err != nil {
		t.Fatal(err)
	}
	gotErr := Run(t.Context(), "librarian", "offboard", target)
	if !errors.Is(gotErr, wantErr) {
		t.Errorf("Run(offboard %q) error = %v, want %v", target, gotErr, wantErr)
	}
	gotYAML, err := os.ReadFile(config.LibrarianYAML)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(wantYAML), string(gotYAML)); diff != "" {
		t.Errorf("librarian.yaml mutated (-want +got):\n%s", diff)
	}
}

func TestOffboardCommand(t *testing.T) {
	for _, test := range []struct {
		name        string
		language    string
		defaultCfg  *config.Default
		libraryName string
		extraLibs   []*config.Library
		lib         *config.Library
		want        *config.Library
	}{
		{
			name:       "rust standard library",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			lib: &config.Library{
				Name:                "google-cloud-beyondcorp-appconnections-v1",
				Version:             "1.16.0",
				Comment:             "legacy comment",
				CopyrightYear:       "2025",
				APIs:                []*config.API{{Path: "google/cloud/beyondcorp/appconnections/v1"}},
				Keep:                []string{"Cargo.toml"},
				Roots:               []string{"googleapis"},
				SkipGenerate:        true,
				SkipRelease:         true,
				SpecificationFormat: config.SpecProtobuf,
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{{Name: "wkt", Package: "google-cloud-wkt"}},
				},
			},
			want: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "1.16.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
		{
			name:       "rust custom api path preserves resolved output",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			lib: &config.Library{
				Name:          "google-cloud-trace-v1",
				Version:       "1.10.0",
				CopyrightYear: "2025",
				APIs:          []*config.API{{Path: "google/devtools/cloudtrace/v1"}},
				Rust:          &config.RustCrate{PackageNameOverride: "google-cloud-trace-v1"},
			},
			want: &config.Library{
				Name:          "google-cloud-trace-v1",
				Version:       "1.10.0",
				CopyrightYear: "2025",
				Offboarded:    true,
				Output:        "src/generated/devtools/cloudtrace/v1",
			},
		},
		{
			name:       "rust custom output with roots and skip_release",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			lib: &config.Library{
				Name:          "google-cloud-showcase-v1beta1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "schema/google/showcase/v1beta1"}},
				Output:        "src/generated/showcase/",
				Roots:         []string{"showcase", "googleapis"},
				SkipRelease:   true,
			},
			want: &config.Library{
				Name:          "google-cloud-showcase-v1beta1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Output:        "src/generated/showcase",
			},
		},
		{
			name:       "rust veneer preserves output and title_override",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			lib: &config.Library{
				Name:          "google-cloud-storage",
				Version:       "0.35.0",
				CopyrightYear: "2025",
				TitleOverride: "Cloud Storage API",
				Output:        "src/storage",
				Rust: &config.RustCrate{
					Modules: []*config.RustModule{{Output: "src/storage/src/generated/gapic", APIPath: "google/storage/v2"}},
				},
			},
			want: &config.Library{
				Name:          "google-cloud-storage",
				Version:       "0.35.0",
				CopyrightYear: "2025",
				TitleOverride: "Cloud Storage API",
				Offboarded:    true,
				Output:        "src/storage",
			},
		},
		{
			name:       "swift standard library without override",
			language:   config.LanguageSwift,
			defaultCfg: &config.Default{Output: "generated"},
			lib: &config.Library{
				Name:          "google-cloud-tpu-v2",
				Version:       "0.7.0",
				CopyrightYear: "2026",
			},
			want: &config.Library{
				Name:          "google-cloud-tpu-v2",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
		},
		{
			name:       "swift preserves non-default library_name_override and clears skip_generate",
			language:   config.LanguageSwift,
			defaultCfg: &config.Default{Output: "generated"},
			lib: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				SkipGenerate:  true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
					IncludeList:         []string{"foo.proto"},
				},
			},
			want: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
				},
			},
		},
		{
			name:       "swift veneer collapses output to package root and strips redundant override",
			language:   config.LanguageSwift,
			defaultCfg: &config.Default{Output: "generated"},
			lib: &config.Library{
				Name:          "google-cloud-storage",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Output:        "pkgs/swift-google-cloud-storage/Sources/generated/StorageControlProtos",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudStorage",
					Modules: []*config.SwiftModule{
						{Output: "pkgs/swift-google-cloud-storage/Sources/generated/StorageControlProtos", APIPath: "google/storage/control/v2"},
					},
				},
			},
			want: &config.Library{
				Name:          "google-cloud-storage",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Output:        "pkgs/swift-google-cloud-storage",
			},
		},
		{
			name:       "swift migrates legacy package-version tombstone",
			language:   config.LanguageSwift,
			defaultCfg: &config.Default{Output: "generated"},
			lib: &config.Library{
				Name:          "google-cloud-timeseriesinsights-v1",
				Version:       "0.5.0",
				CopyrightYear: "2026",
				Output:        "generated/swift-google-cloud-timeseriesinsights-v1/Sources/GoogleCloudTimeseriesInsightsV1/version",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudTimeseriesInsightsV1",
					Modules: []*config.SwiftModule{
						{Output: "generated/swift-google-cloud-timeseriesinsights-v1/Sources/GoogleCloudTimeseriesInsightsV1/version", ModuleType: "package-version"},
					},
				},
			},
			want: &config.Library{
				Name:          "google-cloud-timeseriesinsights-v1",
				Version:       "0.5.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudTimeseriesInsightsV1",
				},
			},
		},
		{
			name:       "go clears output and language config",
			language:   config.LanguageGo,
			defaultCfg: &config.Default{Output: "."},
			lib: &config.Library{
				Name:          "secretmanager",
				Version:       "1.14.0",
				CopyrightYear: "2025",
				TitleOverride: "Secret Manager API",
				Output:        "custom/secretmanager",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Keep:          []string{"README.md"},
				Postprocess:   &config.Postprocess{RemoveFile: []string{"foo.txt"}},
				Go:            &config.GoModule{ModulePathVersion: "v1"},
			},
			want: &config.Library{
				Name:          "secretmanager",
				Version:       "1.14.0",
				CopyrightYear: "2025",
				TitleOverride: "Secret Manager API",
				Offboarded:    true,
			},
		},
		{
			name:     "python clears output and language config",
			language: config.LanguagePython,
			lib: &config.Library{
				Name:          "google-cloud-secret-manager",
				Version:       "2.20.0",
				CopyrightYear: "2024",
				Output:        "packages/google-cloud-secret-manager",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				SkipRelease:   true,
				Python:        &config.PythonPackage{DefaultVersion: "v1"},
			},
			want: &config.Library{
				Name:          "google-cloud-secret-manager",
				Version:       "2.20.0",
				CopyrightYear: "2024",
				Offboarded:    true,
			},
		},
		{
			name:       "java clears output and passes validation",
			language:   config.LanguageJava,
			defaultCfg: &config.Default{Output: ".", Java: &config.JavaDefault{LibrariesBOMVersion: "26.0.0"}},
			extraLibs: []*config.Library{
				{Name: "google-cloud-java", Version: "1.0.0"},
				{Name: "google-cloud-pom-parent", Version: "1.0.0"},
			},
			lib: &config.Library{
				Name:          "secretmanager",
				Version:       "2.50.0",
				CopyrightYear: "2025",
				Output:        "java-secretmanager",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Java:          &config.JavaModule{ReleasedVersion: "2.49.0"},
			},
			want: &config.Library{
				Name:          "secretmanager",
				Version:       "2.50.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
		{
			name:       "dart clears output and passes validation",
			language:   config.LanguageDart,
			defaultCfg: &config.Default{Output: "generated", Dart: &config.DartPackage{SDKVersion: "^3.9.0"}},
			lib: &config.Library{
				Name:          "google_cloud_secretmanager_v1",
				Version:       "0.2.0",
				CopyrightYear: "2025",
				Output:        "generated/google_cloud_secretmanager_v1",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Dart:          &config.DartPackage{Dependencies: "http"},
			},
			want: &config.Library{
				Name:          "google_cloud_secretmanager_v1",
				Version:       "0.2.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
		{
			name:     "ruby clears output and language config",
			language: config.LanguageRuby,
			lib: &config.Library{
				Name:          "google-cloud-secret_manager-v1",
				Version:       "1.2.0",
				CopyrightYear: "2025",
				Output:        "google-cloud-secret_manager-v1",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Ruby:          &config.RubyPackage{ToysTasks: []string{"test"}},
			},
			want: &config.Library{
				Name:          "google-cloud-secret_manager-v1",
				Version:       "1.2.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
		{
			name:     "fake clears output and apis",
			language: config.LanguageFake,
			lib: &config.Library{
				Name:          "fake-lib",
				Version:       "0.1.0",
				CopyrightYear: "2026",
				Output:        "out/fake-lib",
				APIs:          []*config.API{{Path: "google/cloud/fake/v1"}},
			},
			want: &config.Library{
				Name:          "fake-lib",
				Version:       "0.1.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
		},
		{
			name:        "library preview name offboards preview variant only",
			language:    config.LanguageGo,
			libraryName: "secretmanager-preview",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.14.0",
				APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Preview: &config.Library{
					Version: "1.15.0-preview.1",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
				},
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.14.0",
				APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Preview: &config.Library{
					Version:    "1.15.0-preview.1",
					Offboarded: true,
				},
			},
		},
		{
			name:        "rust preview name preserves preview output",
			language:    config.LanguageRust,
			defaultCfg:  &config.Default{Output: "src/generated"},
			libraryName: "google-cloud-secretmanager-v1-preview",
			lib: &config.Library{
				Name:    "google-cloud-secretmanager-v1",
				Version: "1.0.0",
				Preview: &config.Library{
					Version: "1.1.0-preview.1",
					Output:  "src/generated/preview/secretmanager/v1",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
				},
			},
			want: &config.Library{
				Name:    "google-cloud-secretmanager-v1",
				Version: "1.0.0",
				Preview: &config.Library{
					Version:    "1.1.0-preview.1",
					Output:     "src/generated/preview/secretmanager/v1",
					Offboarded: true,
				},
			},
		},
		{
			name:       "offboarding stable after preview preserves offboarded preview",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			lib: &config.Library{
				Name:          "google-cloud-secretmanager-v1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				Preview: &config.Library{
					Version:    "1.1.0-preview.1",
					Output:     "src/generated/preview/secretmanager/v1",
					Offboarded: true,
				},
			},
			want: &config.Library{
				Name:          "google-cloud-secretmanager-v1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Preview: &config.Library{
					Version:    "1.1.0-preview.1",
					Output:     "src/generated/preview/secretmanager/v1",
					Offboarded: true,
				},
			},
		},
		{
			name:     "ruby versioned gem offboards after wrapper is offboarded",
			language: config.LanguageRuby,
			extraLibs: []*config.Library{
				{Name: "google-cloud-secret_manager", Version: "1.0.0", Offboarded: true},
			},
			lib: &config.Library{
				Name:          "google-cloud-secret_manager-v1",
				Version:       "1.2.0",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			want: &config.Library{
				Name:          "google-cloud-secret_manager-v1",
				Version:       "1.2.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Language:  test.language,
				Sources:   offboardTestSources,
				Default:   test.defaultCfg,
				Libraries: append(slices.Clone(test.extraLibs), test.lib),
			}
			writeOffboardConfig(t, cfg)
			target := test.libraryName
			if target == "" {
				target = test.lib.Name
			}
			if err := Run(t.Context(), "librarian", "offboard", target); err != nil {
				t.Fatal(err)
			}
			gotCfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			got, err := FindLibrary(gotCfg, trimPreviewName(target))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}

			firstYAML, err := os.ReadFile(config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if err := Run(t.Context(), "librarian", "offboard", target); err != nil {
				t.Fatal(err)
			}
			secondYAML, err := os.ReadFile(config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(firstYAML), string(secondYAML)); diff != "" {
				t.Errorf("second offboard not idempotent (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOffboardCommand_Error(t *testing.T) {
	cfg := &config.Config{
		Language:  config.LanguageRust,
		Sources:   offboardTestSources,
		Libraries: []*config.Library{{Name: "google-cloud-secretmanager-v1"}},
	}
	for _, test := range []struct {
		name        string
		args        []string
		writeConfig bool
		wantErr     error
	}{
		{
			name:        "no args",
			args:        []string{"librarian", "offboard"},
			writeConfig: true,
			wantErr:     errWrongLibraryCount,
		},
		{
			name:        "too many args",
			args:        []string{"librarian", "offboard", "lib1", "lib2"},
			writeConfig: true,
			wantErr:     errWrongLibraryCount,
		},
		{
			name:        "missing library",
			args:        []string{"librarian", "offboard", "nonexistent"},
			writeConfig: true,
			wantErr:     ErrLibraryNotFound,
		},
		{
			name:    "missing librarian.yaml",
			args:    []string{"librarian", "offboard", "google-cloud-secretmanager-v1"},
			wantErr: fs.ErrNotExist,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if test.writeConfig {
				if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
					t.Fatal(err)
				}
			}
			if gotErr := Run(t.Context(), test.args...); !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Run(%v) error = %v, wantErr %v", test.args, gotErr, test.wantErr)
			}
		})
	}
}

func TestOffboardCommand_ErrorNoMutation(t *testing.T) {
	for _, test := range []struct {
		name      string
		language  string
		target    string
		libraries []*config.Library
		wantErr   error
	}{
		{
			name:     "preview library name without preview variant",
			language: config.LanguageGo,
			target:   "secretmanager-preview",
			libraries: []*config.Library{
				{Name: "secretmanager", APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}}},
			},
			wantErr: errNoPreviewVariant,
		},
		{
			name:     "stable library with active preview fails fast",
			language: config.LanguageGo,
			target:   "secretmanager",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
					},
				},
			},
			wantErr: errActivePreview,
		},
		{
			name:     "ruby versioned gem referenced by active wrapper fails fast",
			language: config.LanguageRuby,
			target:   "google-cloud-secret_manager-v1",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-secret_manager",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name:    "google-cloud-secret_manager-v1",
					Version: "1.2.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				},
			},
			wantErr: errActiveRubyWrapper,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Language:  test.language,
				Sources:   offboardTestSources,
				Libraries: test.libraries,
			}
			assertOffboardErrorNoMutation(t, cfg, test.target, test.wantErr)
		})
	}
}

func TestOffboardCommand_API(t *testing.T) {
	for _, test := range []struct {
		name       string
		language   string
		defaultCfg *config.Default
		target     string
		libraries  []*config.Library
		want       []*config.Library
	}{
		{
			name:     "go multi-api removes only offboarded version",
			language: config.LanguageGo,
			target:   "google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{
					Name:    "shopping",
					Version: "1.5.0",
					APIs: []*config.API{
						{Path: "google/shopping/merchant/accounts/v1"},
						{
							Path: "google/shopping/merchant/accounts/v1beta",
							Go:   &config.GoAPI{ImportPath: "shopping/merchant/accounts/apiv1beta", NoSnippets: true},
						},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "shopping",
					Version: "1.5.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				},
			},
		},
		{
			name:       "java multi-api removes only offboarded version and api config",
			language:   config.LanguageJava,
			defaultCfg: &config.Default{Java: &config.JavaDefault{LibrariesBOMVersion: "26.50.0"}},
			target:     "google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{Name: "google-cloud-java", Version: "1.50.0"},
				{Name: "google-cloud-pom-parent", Version: "1.50.0"},
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.2.0-SNAPSHOT",
					APIs: []*config.API{
						{Path: "google/shopping/merchant/accounts/v1"},
						{
							Path: "google/shopping/merchant/accounts/v1beta",
							Java: &config.JavaAPI{GAPICArtifactIDOverride: "google-shopping-merchant-accounts-v1beta"},
						},
					},
				},
			},
			want: []*config.Library{
				{Name: "google-cloud-java", Version: "1.50.0"},
				{Name: "google-cloud-pom-parent", Version: "1.50.0"},
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.2.0-SNAPSHOT",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				},
			},
		},
		{
			name:       "php multi-api removes only offboarded version and api config",
			language:   config.LanguagePhp,
			defaultCfg: &config.Default{PHP: &config.PHPDefault{CommonResources: new(false)}},
			target:     "google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.3.0",
					APIs: []*config.API{
						{Path: "google/shopping/merchant/accounts/v1"},
						{
							Path: "google/shopping/merchant/accounts/v1beta",
							PHP:  &config.PHPAPI{StagingSubdir: "AccountsV1beta"},
						},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.3.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				},
			},
		},
		{
			name:     "python multi-api removes per-api fields and updates default_version",
			language: config.LanguagePython,
			target:   "google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.4.0",
					APIs: []*config.API{
						{Path: "google/shopping/merchant/accounts/v1"},
						{Path: "google/shopping/merchant/accounts/v1beta"},
					},
					Python: &config.PythonPackage{
						DefaultVersion: "v1beta",
						OptArgsByAPI: map[string][]string{
							"google/shopping/merchant/accounts/v1":     {"python-gapic-name=accounts_v1"},
							"google/shopping/merchant/accounts/v1beta": {"python-gapic-name=accounts_v1beta"},
						},
						ProtoOnlyAPIs: []string{"google/shopping/merchant/accounts/v1beta"},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.4.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
					Python: &config.PythonPackage{
						DefaultVersion: "v1",
						OptArgsByAPI: map[string][]string{
							"google/shopping/merchant/accounts/v1": {"python-gapic-name=accounts_v1"},
						},
					},
				},
			},
		},
		{
			name:     "nodejs multi-api updates default_version and preserves package_name",
			language: config.LanguageNodejs,
			target:   "google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.1.0",
					APIs: []*config.API{
						{Path: "google/shopping/merchant/accounts/v1"},
						{Path: "google/shopping/merchant/accounts/v1beta"},
					},
					Nodejs: &config.NodejsPackage{
						PackageName:    "@google-shopping/accounts",
						DefaultVersion: "v1beta",
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.1.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
					Nodejs: &config.NodejsPackage{
						PackageName:    "@google-shopping/accounts",
						DefaultVersion: "v1",
					},
				},
			},
		},
		{
			name:     "last explicit api in go offboards entire library",
			language: config.LanguageGo,
			target:   "google/area120/tables/v1alpha1",
			libraries: []*config.Library{
				{
					Name:          "area120",
					Version:       "0.8.0",
					CopyrightYear: "2024",
					APIs:          []*config.API{{Path: "google/area120/tables/v1alpha1"}},
					SkipGenerate:  true,
				},
			},
			want: []*config.Library{
				{
					Name:          "area120",
					Version:       "0.8.0",
					CopyrightYear: "2024",
					Offboarded:    true,
				},
			},
		},
		{
			name:       "rust derived api path offboards entire library",
			language:   config.LanguageRust,
			defaultCfg: &config.Default{Output: "src/generated"},
			target:     "google/cloud/beyondcorp/appconnections/v1",
			libraries: []*config.Library{
				{
					Name:          "google-cloud-beyondcorp-appconnections-v1",
					Version:       "1.16.0",
					CopyrightYear: "2025",
				},
			},
			want: []*config.Library{
				{
					Name:          "google-cloud-beyondcorp-appconnections-v1",
					Version:       "1.16.0",
					CopyrightYear: "2025",
					Offboarded:    true,
				},
			},
		},
		{
			name:       "swift custom api path preserves output when offboarded via api",
			language:   config.LanguageSwift,
			defaultCfg: &config.Default{Output: "generated"},
			target:     "google/devtools/cloudtrace/v1",
			libraries: []*config.Library{
				{
					Name:          "google-cloud-trace-v1",
					Version:       "1.10.0",
					CopyrightYear: "2026",
					APIs:          []*config.API{{Path: "google/devtools/cloudtrace/v1"}},
				},
			},
			want: []*config.Library{
				{
					Name:          "google-cloud-trace-v1",
					Version:       "1.10.0",
					CopyrightYear: "2026",
					Offboarded:    true,
					Output:        "generated/swift-google-devtools-cloudtrace-v1",
				},
			},
		},
		{
			name:     "ruby versioned api offboards only versioned gem",
			language: config.LanguageRuby,
			target:   "google/cloud/secretmanager/v1beta1",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-secret_manager",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name:    "google-cloud-secret_manager-v1beta1",
					Version: "0.5.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta1"}},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-cloud-secret_manager",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name:       "google-cloud-secret_manager-v1beta1",
					Version:    "0.5.0",
					Offboarded: true,
				},
			},
		},
		{
			name:     "ruby unversioned api offboards wrapper gem",
			language: config.LanguageRuby,
			target:   "google/cloud/secretmanager",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-secret_manager",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name:    "google-cloud-secret_manager-v1",
					Version: "1.2.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				},
			},
			want: []*config.Library{
				{
					Name:       "google-cloud-secret_manager",
					Version:    "1.0.0",
					Offboarded: true,
				},
				{
					Name:    "google-cloud-secret_manager-v1",
					Version: "1.2.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				},
			},
		},
		{
			name:     "preview api prefix removes single api from multi-api preview",
			language: config.LanguageGo,
			target:   "preview/google/cloud/secretmanager/v1beta",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs: []*config.API{
							{Path: "google/cloud/secretmanager/v1"},
							{Path: "google/cloud/secretmanager/v1beta"},
						},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					},
				},
			},
		},
		{
			name:     "preview api prefix offboards preview when last preview api removed",
			language: config.LanguageGo,
			target:   "preview/google/cloud/secretmanager/v1beta",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version:    "1.15.0-preview.1",
						Offboarded: true,
					},
				},
			},
		},
		{
			name:     "unprefixed api removes matching api from both base and preview",
			language: config.LanguageGo,
			target:   "google/cloud/secretmanager/v1beta",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs: []*config.API{
						{Path: "google/cloud/secretmanager/v1"},
						{Path: "google/cloud/secretmanager/v1beta"},
					},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs: []*config.API{
							{Path: "google/cloud/secretmanager/v1"},
							{Path: "google/cloud/secretmanager/v1beta"},
						},
					},
				},
			},
			want: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					},
				},
			},
		},
		{
			name:     "unprefixed api offboards both base and preview when last api matches both",
			language: config.LanguageGo,
			target:   "google/cloud/secretmanager/v1beta",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1beta"}},
					},
				},
			},
			want: []*config.Library{
				{
					Name:       "secretmanager",
					Version:    "1.14.0",
					Offboarded: true,
					Preview: &config.Library{
						Version:    "1.15.0-preview.1",
						Offboarded: true,
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Language:  test.language,
				Sources:   offboardTestSources,
				Default:   test.defaultCfg,
				Libraries: test.libraries,
			}
			writeOffboardConfig(t, cfg)
			if err := Run(t.Context(), "librarian", "offboard", test.target); err != nil {
				t.Fatal(err)
			}
			got, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got.Libraries); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOffboardCommand_APIError(t *testing.T) {
	for _, test := range []struct {
		name      string
		language  string
		target    string
		libraries []*config.Library
		wantErr   error
	}{
		{
			name:     "unknown api path",
			language: config.LanguageGo,
			target:   "google/cloud/nonexistent/v1",
			libraries: []*config.Library{
				{Name: "secretmanager", APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}}},
			},
			wantErr: ErrLibraryNotFound,
		},
		{
			name:     "already offboarded api path",
			language: config.LanguageGo,
			target:   "google/cloud/secretmanager/v1",
			libraries: []*config.Library{
				{Name: "secretmanager", Offboarded: true},
			},
			wantErr: ErrLibraryNotFound,
		},
		{
			name:     "unprefixed api removing last stable api fails fast when preview keeps other apis",
			language: config.LanguageGo,
			target:   "google/cloud/secretmanager/v1",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.14.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs: []*config.API{
							{Path: "google/cloud/secretmanager/v1"},
							{Path: "google/cloud/secretmanager/v1beta"},
						},
					},
				},
			},
			wantErr: errActivePreview,
		},
		{
			name:     "ruby versioned api referenced by active wrapper fails fast",
			language: config.LanguageRuby,
			target:   "google/cloud/secretmanager/v1",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-secret_manager",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name:    "google-cloud-secret_manager-v1",
					Version: "1.2.0",
					APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				},
			},
			wantErr: errActiveRubyWrapper,
		},
		{
			name:     "rust mixed library module api returns error without mutating config",
			language: config.LanguageRust,
			target:   "google/storage/v2",
			libraries: []*config.Library{
				{
					Name:   "google-cloud-storage",
					Output: "src/storage",
					Rust: &config.RustCrate{
						Modules: []*config.RustModule{
							{APIPath: "google/storage/v2", Output: "src/storage/src/generated/gapic", Template: "grpc-client"},
						},
					},
				},
			},
			wantErr: errMixedLibraryAPI,
		},
		{
			name:     "swift mixed library module api returns error without mutating config",
			language: config.LanguageSwift,
			target:   "google/storage/v2",
			libraries: []*config.Library{
				{
					Name:   "google-cloud-storage",
					Output: "generated/storage",
					Swift: &config.SwiftPackage{
						Modules: []*config.SwiftModule{
							{APIPath: "google/storage/v2", Output: "generated/storage/Sources/Storage"},
						},
					},
				},
			},
			wantErr: errMixedLibraryAPI,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Language:  test.language,
				Sources:   offboardTestSources,
				Libraries: test.libraries,
			}
			assertOffboardErrorNoMutation(t, cfg, test.target, test.wantErr)
		})
	}
}
