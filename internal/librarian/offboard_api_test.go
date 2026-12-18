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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/yaml"
)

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
			name:     "ruby multi-wrapper unversioned api removes only matching sub-service",
			language: config.LanguageRuby,
			target:   "google/cloud/workflows/executions",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-workflows",
					Version: "1.0.0",
					APIs: []*config.API{
						{Path: "google/cloud/workflows/v1"},
						{
							Path: "google/cloud/workflows/executions/v1",
							Ruby: &config.RubyAPI{
								RubyCloudOpts: &config.RubyCloudOpts{
									GemName: "google-cloud-workflows-executions",
								},
							},
						},
					},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
			want: []*config.Library{
				{
					Name:    "google-cloud-workflows",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/workflows/v1"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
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
		{
			name:     "unprefixed api removes matching api from preview only",
			language: config.LanguageGo,
			target:   "google/cloud/secretmanager/v1beta",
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
			name:     "python preview api removes per-api fields and updates default_version",
			language: config.LanguagePython,
			target:   "preview/google/shopping/merchant/accounts/v1beta",
			libraries: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.4.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
					Preview: &config.Library{
						Version: "1.5.0-preview.1",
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
			},
			want: []*config.Library{
				{
					Name:    "google-shopping-merchant-accounts",
					Version: "1.4.0",
					APIs:    []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
					Preview: &config.Library{
						Version: "1.5.0-preview.1",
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
			name:     "preview api prefix with unmatched path returns not found",
			language: config.LanguageGo,
			target:   "preview/google/cloud/secretmanager/v1beta",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					},
				},
			},
			wantErr: ErrLibraryNotFound,
		},
		{
			name:     "empty preview api prefix returns not found",
			language: config.LanguageGo,
			target:   "preview/",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Preview: &config.Library{
						Version: "1.15.0-preview.1",
						APIs:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					},
				},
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
			name:     "ruby versioned api listed only by wrapper returns not found",
			language: config.LanguageRuby,
			target:   "google/cloud/configdelivery/v1alpha",
			libraries: []*config.Library{
				{
					Name:    "google-cloud-config_delivery",
					Version: "1.0.0",
					APIs:    []*config.API{{Path: "google/cloud/configdelivery/v1alpha"}},
					Ruby:    &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
			wantErr: ErrLibraryNotFound,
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
