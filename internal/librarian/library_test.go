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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestFillDefaults(t *testing.T) {
	defaults := &config.Default{
		Keep:   []string{"CHANGES.md"},
		Output: "src/generated/",
	}
	for _, test := range []struct {
		name     string
		defaults *config.Default
		lib      *config.Library
		want     *config.Library
	}{
		{
			name:     "fills empty fields",
			defaults: defaults,
			lib:      &config.Library{},
			want: &config.Library{
				Keep:   []string{"CHANGES.md"},
				Output: "src/generated/",
			},
		},
		{
			name:     "preserves existing values",
			defaults: defaults,
			lib: &config.Library{
				Output: "custom/output/",
			},
			want: &config.Library{
				Keep:   []string{"CHANGES.md"},
				Output: "custom/output/",
			},
		},
		{
			name:     "partial fill",
			defaults: defaults,
			lib:      &config.Library{Output: "custom/output/"},
			want: &config.Library{
				Keep:   []string{"CHANGES.md"},
				Output: "custom/output/",
			},
		},
		{
			name:     "nil defaults",
			defaults: nil,
			lib:      &config.Library{Output: "foo/"},
			want:     &config.Library{Output: "foo/"},
		},
		{
			name: "cpp defaults",
			defaults: &config.Default{
				Cpp: &config.CppDefault{
					ClangFormatConfig: ".clang-format",
					GenerateScaffold:  new(true),
					ClassCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_class", Replacement: "new_class"},
					},
					MethodCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_method", Replacement: "new_method"},
					},
					ParameterCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_param", Replacement: "new_param"},
					},
				},
			},
			lib: &config.Library{Output: "google/cloud/secretmanager"},
			want: &config.Library{
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					ClangFormatConfig: ".clang-format",
					GenerateScaffold:  new(true),
					ClassCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_class", Replacement: "new_class"},
					},
					MethodCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_method", Replacement: "new_method"},
					},
					ParameterCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "old_param", Replacement: "new_param"},
					},
				},
			},
		},
		{
			name: "cpp defaults do not override library clang-format config or generate_scaffold and preserve substitution order",
			defaults: &config.Default{
				Cpp: &config.CppDefault{
					ClangFormatConfig: ".clang-format",
					GenerateScaffold:  new(true),
					ClassCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "def_class", Replacement: "new_def_class"},
					},
				},
			},
			lib: &config.Library{
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					ClangFormatConfig: "custom/.clang-format",
					GenerateScaffold:  new(false),
					ClassCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "lib_class", Replacement: "new_lib_class"},
					},
				},
			},
			want: &config.Library{
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					ClangFormatConfig: "custom/.clang-format",
					GenerateScaffold:  new(false),
					ClassCommentSubstitutions: []*config.CppCommentSubstitution{
						{Target: "def_class", Replacement: "new_def_class"},
						{Target: "lib_class", Replacement: "new_lib_class"},
					},
				},
			},
		},
		{
			name: "dart defaults",
			defaults: &config.Default{
				Dart: &config.DartPackage{
					APIKeysEnvironmentVariables: "apiKey-1,apiKey-2",
					Dependencies:                "dep-1,dep-2",
					IssueTrackerURL:             "https://issue-tracker-example/dart",
					Packages: map[string]string{
						"package:one": "^1.2.3",
						"package:two": "^2.0.0",
					},
					Prefixes: map[string]string{
						"prefix:google.logging.type": "logging_type",
					},
					Protos: map[string]string{
						"proto:google.api":          "package:google_cloud_api/api.dart",
						"proto:google.cloud.common": "package:google_cloud_common/common.dart",
					},
					SDKVersion: "^3.10.0",
					Version:    "0.4.0",
				},
			},
			lib: &config.Library{Output: "foo/"},
			want: &config.Library{
				Output:  "foo/",
				Version: "0.4.0",
				Dart: &config.DartPackage{
					APIKeysEnvironmentVariables: "apiKey-1,apiKey-2",
					Dependencies:                "dep-1,dep-2",
					IssueTrackerURL:             "https://issue-tracker-example/dart",
					Packages:                    map[string]string{"package:one": "^1.2.3", "package:two": "^2.0.0"},
					Prefixes: map[string]string{
						"prefix:google.logging.type": "logging_type",
					},
					Protos: map[string]string{
						"proto:google.api":          "package:google_cloud_api/api.dart",
						"proto:google.cloud.common": "package:google_cloud_common/common.dart",
					},
					SDKVersion: "^3.10.0",
				},
			},
		},
		{
			name: "dart defaults do not override library params",
			defaults: &config.Default{
				Dart: &config.DartPackage{
					APIKeysEnvironmentVariables: "apiKey-1,apiKey-2",
					Dependencies:                "dep-1,dep-2",
					IssueTrackerURL:             "https://issue-tracker-example/dart",
					Packages: map[string]string{
						"package:one": "^1.2.3",
						"package:two": "^2.0.0",
					},
					Prefixes: map[string]string{
						"prefix:google.logging.type": "logging_type",
					},
					Protos: map[string]string{
						"proto:google.api":          "package:google_cloud_api/api.dart",
						"proto:google.cloud.common": "package:google_cloud_common/common.dart",
					},
					SDKVersion: "^3.10.0",
					Version:    "0.4.0",
				},
			},
			lib: &config.Library{
				Output:  "foo/",
				Version: "0.5.0",
				Dart: &config.DartPackage{
					APIKeysEnvironmentVariables: "apiKey-3,apiKey-4",
					Dependencies:                "dep-1,dep-3,dep-4",
					IssueTrackerURL:             "https://another-issue-tracker-example/dart",
					Packages: map[string]string{
						"package:three": "^1.0.0",
					},
					Prefixes: map[string]string{
						"prefix:google.logging.type": "logging_type_v2",
					},
					Protos: map[string]string{
						"proto:google.cloud.location": "package:google_cloud_location/location.dart",
					},
					SDKVersion: "^3.11.0",
				},
			},
			want: &config.Library{
				Output:  "foo/",
				Version: "0.5.0",
				Dart: &config.DartPackage{
					APIKeysEnvironmentVariables: "apiKey-3,apiKey-4",
					Dependencies:                "dep-1,dep-3,dep-4,dep-2",
					IssueTrackerURL:             "https://another-issue-tracker-example/dart",
					Packages: map[string]string{
						"package:one":   "^1.2.3",
						"package:two":   "^2.0.0",
						"package:three": "^1.0.0",
					},
					Prefixes: map[string]string{
						"prefix:google.logging.type": "logging_type_v2",
					},
					Protos: map[string]string{
						"proto:google.cloud.location": "package:google_cloud_location/location.dart",
						"proto:google.api":            "package:google_cloud_api/api.dart",
						"proto:google.cloud.common":   "package:google_cloud_common/common.dart",
					},
					SDKVersion: "^3.11.0",
				},
			},
		},
		{
			name: "swift defaults",
			defaults: &config.Default{
				Swift: &config.SwiftDefault{
					Dependencies: []config.SwiftDependency{
						{Name: "wkt", URL: "https://github.com/googleapis/swift-protobuf"},
					},
				},
			},
			lib: &config.Library{Output: "foo/"},
			want: &config.Library{
				Output: "foo/",
				Swift: &config.SwiftPackage{
					Dependencies: []config.SwiftDependency{
						{Name: "wkt", URL: "https://github.com/googleapis/swift-protobuf"},
					},
				},
			},
		},
		{
			name: "swift defaults do not override library params",
			defaults: &config.Default{
				Swift: &config.SwiftDefault{
					Dependencies: []config.SwiftDependency{
						{Name: "wkt", URL: "https://github.com/googleapis/swift-protobuf"},
						{Name: "gax", URL: "https://github.com/googleapis/gax-swift"},
					},
				},
			},
			lib: &config.Library{
				Output: "foo/",
				Swift: &config.SwiftPackage{
					Dependencies: []config.SwiftDependency{
						{Name: "wkt", URL: "https://github.com/custom/swift-protobuf"},
					},
				},
			},
			want: &config.Library{
				Output: "foo/",
				Swift: &config.SwiftPackage{
					Dependencies: []config.SwiftDependency{
						{Name: "wkt", URL: "https://github.com/custom/swift-protobuf"},
						{Name: "gax", URL: "https://github.com/googleapis/gax-swift"},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := fillDefaults(test.lib, test.defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillDefaults_Rust(t *testing.T) {
	defaults := &config.Default{
		Rust: &config.RustDefault{
			PackageDependencies: []*config.RustPackageDependency{
				{Name: "wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
				{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
			},
			DisabledRustdocWarnings: []string{"broken_intra_doc_links"},
			GenerateSetterSamples:   "true",
			GenerateRpcSamples:      "true",
			AllowGrpcAnyFields:      []string{".google.test.Any.field"},
		},
	}
	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.Library
	}{
		{
			name: "fills rust defaults",
			lib: &config.Library{
				Rust: &config.RustCrate{
					Modules: []*config.RustModule{{}},
				},
			},
			want: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
						{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
					},
					DisabledRustdocWarnings: []string{"broken_intra_doc_links"},
					GenerateSetterSamples:   "true",
					GenerateRpcSamples:      "true",
					AllowGrpcAnyFields:      []string{".google.test.Any.field"},
					Modules: []*config.RustModule{
						{
							GenerateSetterSamples: "true",
							GenerateRpcSamples:    "true",
						},
					},
				},
			},
		},
		{
			name: "merges package dependencies",
			lib: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "custom", Package: "custom-pkg"},
					},
					GenerateSetterSamples: "true",
					GenerateRpcSamples:    "true",
				},
			},
			want: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "custom", Package: "custom-pkg"},
						{Name: "wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
						{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
					},
					DisabledRustdocWarnings: []string{"broken_intra_doc_links"},
					GenerateSetterSamples:   "true",
					GenerateRpcSamples:      "true",
					AllowGrpcAnyFields:      []string{".google.test.Any.field"},
				},
			},
		},
		{
			name: "library overrides default",
			lib: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "wkt", Package: "custom-wkt"},
					},
					GenerateSetterSamples: "false",
					GenerateRpcSamples:    "false",
				},
			},
			want: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "wkt", Package: "custom-wkt"},
						{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
					},
					DisabledRustdocWarnings: []string{"broken_intra_doc_links"},
					GenerateSetterSamples:   "false",
					GenerateRpcSamples:      "false",
					AllowGrpcAnyFields:      []string{".google.test.Any.field"},
				},
			},
		},
		{
			name: "preserves existing warnings",
			lib: &config.Library{
				Rust: &config.RustCrate{
					DisabledRustdocWarnings: []string{"custom_warning"},
				},
			},
			want: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
						{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
					},
					DisabledRustdocWarnings: []string{"custom_warning"},
					GenerateSetterSamples:   "true",
					GenerateRpcSamples:      "true",
					AllowGrpcAnyFields:      []string{".google.test.Any.field"},
				},
			},
		},
		{
			name: "module overrides defaults",
			lib: &config.Library{
				Rust: &config.RustCrate{
					Modules: []*config.RustModule{
						{
							GenerateSetterSamples: "false",
							GenerateRpcSamples:    "false",
						},
					},
				},
			},
			want: &config.Library{
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
						{Name: "iam_v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
					},
					DisabledRustdocWarnings: []string{"broken_intra_doc_links"},
					GenerateSetterSamples:   "true",
					GenerateRpcSamples:      "true",
					AllowGrpcAnyFields:      []string{".google.test.Any.field"},
					Modules: []*config.RustModule{
						{
							GenerateSetterSamples: "false",
							GenerateRpcSamples:    "false",
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := fillDefaults(test.lib, defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillDefaults_Python(t *testing.T) {
	for _, test := range []struct {
		name     string
		lib      *config.Library
		defaults *config.PythonDefault
		want     *config.Library
	}{
		{
			name: "common_gapic_paths only in defaults",
			lib:  &config.Library{},
			defaults: &config.PythonDefault{
				CommonGAPICPaths: []string{"a", "b"},
			},
			want: &config.Library{
				Python: &config.PythonPackage{
					CommonGAPICPaths: []string{"a", "b"},
				},
			},
		},
		{
			name: "common_gapic_paths only in package",
			lib: &config.Library{
				Python: &config.PythonPackage{
					CommonGAPICPaths: []string{"a", "b"},
				},
			},
			defaults: &config.PythonDefault{},
			want: &config.Library{
				Python: &config.PythonPackage{
					CommonGAPICPaths: []string{"a", "b"},
				},
			},
		},
		{
			name: "common_gapic_paths merged",
			lib: &config.Library{
				Python: &config.PythonPackage{
					CommonGAPICPaths: []string{"c", "d"},
				},
			},
			defaults: &config.PythonDefault{
				CommonGAPICPaths: []string{"a", "b"},
			},
			want: &config.Library{
				Python: &config.PythonPackage{
					CommonGAPICPaths: []string{"a", "b", "c", "d"},
				},
			},
		},
		{
			name: "library type defaults",
			lib:  &config.Library{},
			defaults: &config.PythonDefault{
				LibraryType: "GAPIC_AUTO",
			},
			want: &config.Library{
				Python: &config.PythonPackage{
					LibraryType: "GAPIC_AUTO",
				},
			},
		},
		{
			name: "library type overridden",
			lib: &config.Library{
				Python: &config.PythonPackage{
					LibraryType: "CORE",
				},
			},
			defaults: &config.PythonDefault{
				LibraryType: "GAPIC_AUTO",
			},
			want: &config.Library{
				Python: &config.PythonPackage{
					LibraryType: "CORE",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaults := &config.Default{
				Python: test.defaults,
			}
			got := fillDefaults(test.lib, defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillDefaults_Go(t *testing.T) {
	for _, test := range []struct {
		name     string
		lib      *config.Library
		defaults *config.GoDefault
		want     *config.Library
	}{
		{
			name: "default features populated when GoAPI is nil",
			lib: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/foo/v1"},
				},
			},
			defaults: &config.GoDefault{
				DefaultEnabledGeneratorFeatures: []string{"F_one", "F_two"},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							EnabledGeneratorFeatures: []string{"F_one", "F_two"},
						},
					},
				},
			},
		},
		{
			name: "default features populated when GoAPI has empty features",
			lib: &config.Library{
				Go: &config.GoModule{},
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							ImportPath: "foo/apiv1",
						},
					},
				},
			},
			defaults: &config.GoDefault{
				DefaultEnabledGeneratorFeatures: []string{"F_one", "F_two"},
			},
			want: &config.Library{
				Go: &config.GoModule{},
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							ImportPath:               "foo/apiv1",
							EnabledGeneratorFeatures: []string{"F_one", "F_two"},
						},
					},
				},
			},
		},
		{
			name: "existing features union-ed with defaults",
			lib: &config.Library{
				Go: &config.GoModule{},
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							EnabledGeneratorFeatures: []string{"F_custom"},
						},
					},
				},
			},
			defaults: &config.GoDefault{
				DefaultEnabledGeneratorFeatures: []string{"F_one", "F_two"},
			},
			want: &config.Library{
				Go: &config.GoModule{},
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							EnabledGeneratorFeatures: []string{"F_custom", "F_one", "F_two"},
						},
					},
				},
			},
		},
		{
			name: "duplicates are de-duplicated in union. The defaults come at the end.",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							EnabledGeneratorFeatures: []string{"F_one", "F_custom"},
						},
					},
				},
			},
			defaults: &config.GoDefault{
				DefaultEnabledGeneratorFeatures: []string{"F_one", "F_two"},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/foo/v1",
						Go: &config.GoAPI{
							EnabledGeneratorFeatures: []string{"F_one", "F_custom", "F_two"},
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaults := &config.Default{
				Go: test.defaults,
			}
			got := fillDefaults(test.lib, defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillDefaults_PHP(t *testing.T) {
	for _, test := range []struct {
		name     string
		lib      *config.Library
		defaults *config.PHPDefault
		want     *config.Library
	}{
		{
			name: "fills common_resources default when nil",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			},
			defaults: &config.PHPDefault{
				CommonResources: new(true),
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						PHP: &config.PHPAPI{
							CommonResources: new(true),
						},
					},
				},
			},
		},
		{
			name: "does not override API level common_resources",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						PHP: &config.PHPAPI{
							CommonResources: new(false),
						},
					},
				},
			},
			defaults: &config.PHPDefault{
				CommonResources: new(true),
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						PHP: &config.PHPAPI{
							CommonResources: new(false),
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaults := &config.Default{
				PHP: test.defaults,
			}
			got := fillDefaults(test.lib, defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestApplyDefaults(t *testing.T) {
	for _, test := range []struct {
		name        string
		language    string
		output      string
		rust        *config.RustCrate
		apis        []*config.API
		wantOutput  string
		wantAPIPath string
		nilDefaults bool
	}{
		{
			name:       "empty output derives path from api",
			language:   config.LanguageRust,
			apis:       []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			wantOutput: "src/generated/cloud/secretmanager/v1",
		},
		{
			name:       "explicit output keeps explicit path",
			language:   config.LanguageRust,
			output:     "custom/output",
			apis:       []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			wantOutput: "custom/output",
		},
		{
			name:       "empty output uses default for non-rust",
			language:   config.LanguageGo,
			apis:       []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			wantOutput: "src/generated/google-cloud-secretmanager-v1",
		},
		{
			name:        "rust with no apis creates default and derives path",
			language:    config.LanguageRust,
			apis:        nil,
			wantOutput:  "src/generated/cloud/secretmanager/v1",
			wantAPIPath: "google/cloud/secretmanager/v1",
		},
		{
			name:       "veneer rust with no apis does not derive path",
			language:   config.LanguageRust,
			output:     "src/storage/test/v1",
			rust:       &config.RustCrate{Modules: []*config.RustModule{{APIPath: "google/storage/v2"}}},
			apis:       nil,
			wantOutput: "src/storage/test/v1",
		},
		{
			name:       "veneer with explicit output succeeds",
			language:   config.LanguageRust,
			rust:       &config.RustCrate{Modules: []*config.RustModule{{APIPath: "google/storage/v2"}}},
			output:     "src/storage",
			wantOutput: "src/storage",
		},
		{
			name:        "rust lib without service config",
			language:    config.LanguageRust,
			apis:        []*config.API{{Path: "google/cloud/orgpolicy/v1"}},
			wantOutput:  "src/generated/cloud/orgpolicy/v1",
			wantAPIPath: "google/cloud/orgpolicy/v1",
		},
		{
			name:       "Go lib without api path",
			language:   config.LanguageGo,
			wantOutput: "src/generated/google-cloud-secretmanager-v1",
		},
		{
			name:        "nil defaults is handled safely",
			language:    config.LanguageGo,
			nilDefaults: true,
			wantOutput:  "google-cloud-secretmanager-v1",
		},
		{
			name:       "java empty output derives path",
			language:   config.LanguageJava,
			wantOutput: "src/generated/java-google-cloud-secretmanager-v1",
		},
		{
			name:        "java nil defaults is handled safely",
			language:    config.LanguageJava,
			nilDefaults: true,
			wantOutput:  "java-google-cloud-secretmanager-v1",
		},
		{
			name:     "php fills library defaults",
			language: config.LanguagePhp,
			apis: []*config.API{
				{
					Path: "google/cloud/secretmanager/v1",
				},
			},
			wantOutput: "src/generated/google-cloud-secretmanager-v1",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			lib := &config.Library{
				Name:   "google-cloud-secretmanager-v1",
				Output: test.output,
				APIs:   test.apis,
				Rust:   test.rust,
			}
			var defaults *config.Default
			if !test.nilDefaults {
				defaults = &config.Default{
					Output: "src/generated",
				}
			}
			got, err := applyDefaults(test.language, lib, defaults)
			if err != nil {
				t.Fatal(err)
			}
			if got.Output != test.wantOutput {
				t.Errorf("got output %q, want %q", got.Output, test.wantOutput)
			}
			if len(got.APIs) > 0 {
				ch := got.APIs[0]
				if test.wantAPIPath != "" && ch.Path != test.wantAPIPath {
					t.Errorf("got %q, want %q", ch.Path, test.wantAPIPath)
				}
			}
		})
	}
}

func TestApplyDefaults_Error(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		lib      *config.Library
		wantErr  error
	}{
		{
			name:     "veneer without output returns error",
			language: config.LanguageRust,
			lib: &config.Library{
				Name: "storage",
				Rust: &config.RustCrate{
					Modules: []*config.RustModule{{APIPath: "google/storage/v2"}},
				},
			},
			wantErr: errNoExplicitOutput,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaults := &config.Default{
				Output: "src/generated",
			}
			_, err := applyDefaults(test.language, test.lib, defaults)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("got error %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestApplyDefaults_Nodejs(t *testing.T) {
	lib := &config.Library{
		Name: "google-cloud-secretmanager",
		APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
	}
	got, err := applyDefaults(config.LanguageNodejs, lib, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Nodejs == nil {
		t.Fatal("got.Nodejs is nil")
	}
	wantPackageName := "@google-cloud/secretmanager"
	if diff := cmp.Diff(wantPackageName, got.Nodejs.PackageName); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCanDeriveAPIPath(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		want     bool
	}{
		{
			name:     "cpp",
			language: config.LanguageCpp,
			want:     false,
		},
		{
			name:     "dart",
			language: config.LanguageDart,
			want:     true,
		},
		{
			name:     "go",
			language: config.LanguageGo,
		},
		{
			name:     "java",
			language: config.LanguageJava,
		},
		{
			name:     "python",
			language: config.LanguagePython,
		},
		{
			name:     "nodejs",
			language: config.LanguageNodejs,
		},
		{
			name:     "ruby",
			language: config.LanguageRuby,
			want:     false,
		},
		{
			name:     "rust",
			language: config.LanguageRust,
			want:     true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := canDeriveAPIPath(test.language)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIsMixedLibrary(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		lib      *config.Library
		want     bool
	}{
		{
			name:     "rust is mixed library",
			language: config.LanguageRust,
			lib: &config.Library{
				Rust: &config.RustCrate{
					Modules: []*config.RustModule{{APIPath: "google/storage/v2"}},
				},
			},
			want: true,
		},
		{
			name:     "rust is not mixed library",
			language: config.LanguageRust,
			lib:      &config.Library{},
			want:     false,
		},
		{
			name:     "nodejs handwritten tool is mixed library",
			language: config.LanguageNodejs,
			lib: &config.Library{
				Output: "packages/typeless-sample-bot",
				APIs:   nil,
			},
			want: true,
		},
		{
			name:     "nodejs gapic lib is not mixed library",
			language: config.LanguageNodejs,
			lib: &config.Library{
				Output: "packages/gapic-lib",
				APIs:   []*config.API{{Path: "google/example/v1"}},
			},
			want: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isMixedLibrary(test.language, test.lib); got != test.want {
				t.Errorf("isMixedLibrary(%q, %+v) = %v, want %v", test.language, test.lib, got, test.want)
			}
		})
	}
}

func TestResolvePreview(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		lib      *config.Library
		want     *config.Library
	}{
		{
			name: "nil lib returns nil",
			lib:  nil,
			want: nil,
		},
		{
			name: "no preview returns nil",
			lib:  &config.Library{Name: "foo"},
			want: nil,
		},
		{
			name:     "overrides all supported fields Go",
			language: config.LanguageGo,
			lib: &config.Library{
				Name:                "base-name",
				Version:             "1.0.0",
				CopyrightYear:       "2024",
				Keep:                []string{"base-keep"},
				Output:              "base-out",
				Roots:               []string{"base-root"},
				SkipGenerate:        false,
				SkipRelease:         false,
				SpecificationFormat: "protobuf",
				Go: &config.GoModule{
					ModulePathVersion: "v1",
				},
				Preview: &config.Library{
					Name:                "preview-name",
					Version:             "1.1.0-alpha",
					APIs:                []*config.API{{Path: "preview/api"}},
					CopyrightYear:       "2025",
					Keep:                []string{"preview-keep"},
					Output:              "preview-out",
					Roots:               []string{"preview-root"},
					SkipGenerate:        true,
					SkipRelease:         true,
					SpecificationFormat: "discovery",
					Go: &config.GoModule{
						NestedModule: "v2",
					},
				},
			},
			want: &config.Library{
				Name:                "preview-name",
				Version:             "1.1.0-alpha",
				APIs:                []*config.API{{Path: "preview/api"}},
				CopyrightYear:       "2025",
				Keep:                []string{"preview-keep"},
				Output:              "preview-out",
				Roots:               []string{"preview-root"},
				SkipGenerate:        true,
				SkipRelease:         true,
				SpecificationFormat: "discovery",
				Go: &config.GoModule{
					ModulePathVersion: "v1",
					NestedModule:      "v2",
				},
				Preview: nil,
			},
		},
		{
			name:     "overrides all supported fields Ruby",
			language: config.LanguageRuby,
			lib: &config.Library{
				Name: "base-name",
				Ruby: &config.RubyPackage{
					DeleteGenerationOutputPaths: []string{"a"},
					WrapperOf:                   []string{"a"},
				},
				Preview: &config.Library{
					Ruby: &config.RubyPackage{
						DeleteGenerationOutputPaths: []string{"b"},
						WrapperOf:                   []string{"b"},
					},
				},
			},
			want: &config.Library{
				Name: "base-name",
				Ruby: &config.RubyPackage{
					DeleteGenerationOutputPaths: []string{"b"},
					WrapperOf:                   []string{"b"},
				},
				Preview: nil,
			},
		},
		{
			name:     "overrides all supported fields Cpp",
			language: config.LanguageCpp,
			lib: &config.Library{
				Name: "base-name",
				Cpp: &config.CppLibrary{
					LocalProtoPath: "base-proto",
				},
				Preview: &config.Library{
					Cpp: &config.CppLibrary{
						LocalProtoPath: "preview-proto",
					},
				},
			},
			want: &config.Library{
				Name: "base-name",
				Cpp: &config.CppLibrary{
					LocalProtoPath: "preview-proto",
				},
				Preview: nil,
			},
		},
		{
			name:     "overrides all supported fields Swift",
			language: config.LanguageSwift,
			lib: &config.Library{
				Name: "base-name",
				Swift: &config.SwiftPackage{
					IncludeList: []string{"a"},
				},
				Preview: &config.Library{
					Swift: &config.SwiftPackage{
						IncludeList: []string{"b"},
					},
				},
			},
			want: &config.Library{
				Name: "base-name",
				Swift: &config.SwiftPackage{
					IncludeList: []string{"b"},
				},
				Preview: nil,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolvePreview(test.lib, test.language)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolvePreview_NoMutation(t *testing.T) {
	lib := &config.Library{
		Name: "base",
		Keep: []string{"base-keep"},
		APIs: []*config.API{{Path: "base-api"}},
		Go: &config.GoModule{
			ModulePathVersion: "v1",
		},
		Preview: &config.Library{
			Keep: []string{"preview-keep"},
			APIs: []*config.API{{Path: "preview-api"}},
			Go: &config.GoModule{
				NestedModule: "v2",
			},
		},
	}

	want := *lib

	_ = resolvePreview(lib, config.LanguageGo)

	if diff := cmp.Diff(want, *lib); diff != "" {
		t.Errorf("resolvePreview mutated the input library (-want +got):\n%s", diff)
	}
}

func TestMergeDotnet(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.DotnetPackage
		src  *config.DotnetPackage
		want *config.DotnetPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.DotnetPackage{Generator: "foo"},
			src:  nil,
			want: &config.DotnetPackage{Generator: "foo"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.DotnetPackage{Generator: "bar"},
			want: &config.DotnetPackage{Generator: "bar"},
		},
		{
			name: "merges all fields",
			dst: &config.DotnetPackage{
				Generator: "foo",
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"base-res"},
					},
					IntegrationTests: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"base-test-res"},
					},
				},
			},
			src: &config.DotnetPackage{
				AdditionalServiceDescriptors: []string{"desc"},
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"new-res"},
					},
					IntegrationTests: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"new-test-res"},
					},
				},
				Dependencies: map[string]string{"dep": "v1"},
				Generator:    "bar",
				PackageGroup: []string{"group"},
				Postgeneration: []*config.DotnetPostgeneration{
					{Run: "post"},
				},
				Pregeneration: []*config.DotnetPregeneration{
					{RenameMessage: &config.DotnetRenameMessage{From: "A", To: "B"}},
				},
			},
			want: &config.DotnetPackage{
				AdditionalServiceDescriptors: []string{"desc"},
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"new-res"},
					},
					IntegrationTests: &config.DotnetCsprojSnippets{
						EmbeddedResources: []string{"new-test-res"},
					},
				},
				Dependencies: map[string]string{"dep": "v1"},
				Generator:    "bar",
				PackageGroup: []string{"group"},
				Postgeneration: []*config.DotnetPostgeneration{
					{Run: "post"},
				},
				Pregeneration: []*config.DotnetPregeneration{
					{RenameMessage: &config.DotnetRenameMessage{From: "A", To: "B"}},
				},
			},
		},
		{
			name: "nested snippets nil branch coverage",
			dst: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
				},
			},
			src: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					IntegrationTests: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"test"}},
				},
			},
			want: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets:         &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
					IntegrationTests: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"test"}},
				},
			},
		},
		{
			name: "nested src snippets nil branch coverage",
			dst: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					IntegrationTests: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"test"}},
				},
			},
			src: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
				},
			},
			want: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets:         &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
					IntegrationTests: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"test"}},
				},
			},
		},
		{
			name: "embedded resources nil branch coverage",
			dst: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
				},
			},
			src: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{},
				},
			},
			want: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{
					Snippets: &config.DotnetCsprojSnippets{EmbeddedResources: []string{"res"}},
				},
			},
		},
		{
			name: "src.Csproj nil branch coverage",
			dst: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{},
			},
			src: &config.DotnetPackage{},
			want: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{},
			},
		},
		{
			name: "dst.Csproj nil branch coverage",
			dst:  &config.DotnetPackage{},
			src: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{},
			},
			want: &config.DotnetPackage{
				Csproj: &config.DotnetCsproj{},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeDotnet(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeDart(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.DartPackage
		src  *config.DartPackage
		want *config.DartPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.DartPackage{Version: "1.0.0"},
			src:  nil,
			want: &config.DartPackage{Version: "1.0.0"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.DartPackage{Version: "2.0.0"},
			want: &config.DartPackage{Version: "2.0.0"},
		},
		{
			name: "merges all fields",
			dst: &config.DartPackage{
				Version: "1.0.0",
			},
			src: &config.DartPackage{
				APIKeysEnvironmentVariables: "KEYS",
				Dependencies:                "deps",
				DevDependencies:             "dev-deps",
				ExtraImports:                "imports",
				IncludeList:                 []string{"proto"},
				IssueTrackerURL:             "url",
				LibraryPathOverride:         "path",
				NameOverride:                "name",
				Packages:                    map[string]string{"p": "v"},
				PartFile:                    "part",
				Prefixes:                    map[string]string{"pre": "val"},
				Protos:                      map[string]string{"pro": "path"},
				ReadmeAfterTitleText:        "after",
				ReadmeQuickstartText:        "quick",
				RepositoryURL:               "repo",
				SDKVersion:                  "sdk",
				TitleOverride:               "title",
				Version:                     "2.0.0",
			},
			want: &config.DartPackage{
				APIKeysEnvironmentVariables: "KEYS",
				Dependencies:                "deps",
				DevDependencies:             "dev-deps",
				ExtraImports:                "imports",
				IncludeList:                 []string{"proto"},
				IssueTrackerURL:             "url",
				LibraryPathOverride:         "path",
				NameOverride:                "name",
				Packages:                    map[string]string{"p": "v"},
				PartFile:                    "part",
				Prefixes:                    map[string]string{"pre": "val"},
				Protos:                      map[string]string{"pro": "path"},
				ReadmeAfterTitleText:        "after",
				ReadmeQuickstartText:        "quick",
				RepositoryURL:               "repo",
				SDKVersion:                  "sdk",
				TitleOverride:               "title",
				Version:                     "2.0.0",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeDart(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeGo(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.GoModule
		src  *config.GoModule
		want *config.GoModule
	}{
		{
			name: "nil src returns dst",
			dst:  &config.GoModule{ModulePathVersion: "v1"},
			src:  nil,
			want: &config.GoModule{ModulePathVersion: "v1"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.GoModule{ModulePathVersion: "v2"},
			want: &config.GoModule{ModulePathVersion: "v2"},
		},
		{
			name: "merges all fields",
			dst:  &config.GoModule{ModulePathVersion: "v1"},
			src: &config.GoModule{
				DeleteGenerationOutputPaths: []string{"p"},
				ModulePathVersion:           "v2",
				NestedModule:                "nested",
			},
			want: &config.GoModule{
				DeleteGenerationOutputPaths: []string{"p"},
				ModulePathVersion:           "v2",
				NestedModule:                "nested",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeGo(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeJava(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.JavaModule
		src  *config.JavaModule
		want *config.JavaModule
	}{
		{
			name: "nil src returns dst",
			dst:  &config.JavaModule{GroupID: "com.google"},
			src:  nil,
			want: &config.JavaModule{GroupID: "com.google"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.JavaModule{GroupID: "com.other"},
			want: &config.JavaModule{GroupID: "com.other"},
		},
		{
			name: "merges all fields",
			dst:  &config.JavaModule{GroupID: "com.google"},
			src: &config.JavaModule{
				APIIDOverride:                "id",
				APIDescriptionOverride:       "desc",
				APIShortnameOverride:         "short",
				ArtifactID:                   "new-artifact",
				ClientDocumentationOverride:  "doc",
				CodeownerTeam:                "team",
				ExcludedPOMs:                 []string{"ex-pom"},
				GroupID:                      "com.new",
				IssueTrackerOverride:         "issue",
				LibraryTypeOverride:          "type",
				NamePrettyOverride:           "pretty",
				ProductDocumentationOverride: "prod-doc",
				RecommendedPackage:           "rec",
				BillingNotRequired:           true,
				RestDocumentation:            "rest",
				RpcDocumentation:             "rpc",
				TransportOverride:            "grpc",
				SkipPOMUpdates:               true,
				SkipAPIID:                    true,
			},
			want: &config.JavaModule{
				APIIDOverride:                "id",
				APIDescriptionOverride:       "desc",
				APIShortnameOverride:         "short",
				ArtifactID:                   "new-artifact",
				ClientDocumentationOverride:  "doc",
				CodeownerTeam:                "team",
				ExcludedPOMs:                 []string{"ex-pom"},
				GroupID:                      "com.new",
				IssueTrackerOverride:         "issue",
				LibraryTypeOverride:          "type",
				NamePrettyOverride:           "pretty",
				ProductDocumentationOverride: "prod-doc",
				RecommendedPackage:           "rec",
				BillingNotRequired:           true,
				RestDocumentation:            "rest",
				RpcDocumentation:             "rpc",
				TransportOverride:            "grpc",
				SkipPOMUpdates:               true,
				SkipAPIID:                    true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeJava(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeNodejs(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.NodejsPackage
		src  *config.NodejsPackage
		want *config.NodejsPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.NodejsPackage{PackageName: "foo"},
			src:  nil,
			want: &config.NodejsPackage{PackageName: "foo"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.NodejsPackage{PackageName: "bar"},
			want: &config.NodejsPackage{PackageName: "bar"},
		},
		{
			name: "merges all fields",
			dst:  &config.NodejsPackage{PackageName: "foo"},
			src: &config.NodejsPackage{
				BundleConfig:                "bundle",
				Dependencies:                map[string]string{"d": "v"},
				ExtraProtocParameters:       []string{"p"},
				AdditionalProtos:            []string{"proto"},
				HandwrittenLayer:            true,
				MainService:                 "service",
				PackageName:                 "bar",
				ClientDocumentationOverride: "doc",
			},
			want: &config.NodejsPackage{
				BundleConfig:                "bundle",
				Dependencies:                map[string]string{"d": "v"},
				ExtraProtocParameters:       []string{"p"},
				AdditionalProtos:            []string{"proto"},
				HandwrittenLayer:            true,
				MainService:                 "service",
				PackageName:                 "bar",
				ClientDocumentationOverride: "doc",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeNodejs(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergePython(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.PythonPackage
		src  *config.PythonPackage
		want *config.PythonPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.PythonPackage{LibraryType: "GAPIC"},
			src:  nil,
			want: &config.PythonPackage{LibraryType: "GAPIC"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.PythonPackage{LibraryType: "GAPIC"},
			want: &config.PythonPackage{LibraryType: "GAPIC"},
		},
		{
			name: "merges all fields",
			dst:  &config.PythonPackage{LibraryType: "GAPIC"},
			src: &config.PythonPackage{
				CommonGAPICPaths:            []string{"p"},
				AllowedNamespaces:           []string{"ns"},
				LibraryType:                 "NEW",
				OptArgsByAPI:                map[string][]string{"a": {"o"}},
				ProtoOnlyAPIs:               []string{"proto"},
				ClientDocumentationOverride: "client-doc",
				IssueTrackerOverride:        "issue",
				MetadataNameOverride:        "meta",
				DefaultVersion:              "v1",
			},
			want: &config.PythonPackage{
				CommonGAPICPaths:            []string{"p"},
				AllowedNamespaces:           []string{"ns"},
				LibraryType:                 "NEW",
				OptArgsByAPI:                map[string][]string{"a": {"o"}},
				ProtoOnlyAPIs:               []string{"proto"},
				ClientDocumentationOverride: "client-doc",
				IssueTrackerOverride:        "issue",
				MetadataNameOverride:        "meta",
				DefaultVersion:              "v1",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergePython(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeRust(t *testing.T) {
	resourceHeuristic := false
	for _, test := range []struct {
		name string
		dst  *config.RustCrate
		src  *config.RustCrate
		want *config.RustCrate
	}{
		{
			name: "nil src returns dst",
			dst:  &config.RustCrate{PackageNameOverride: "foo"},
			src:  nil,
			want: &config.RustCrate{PackageNameOverride: "foo"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.RustCrate{PackageNameOverride: "bar"},
			want: &config.RustCrate{PackageNameOverride: "bar"},
		},
		{
			name: "merges all fields",
			dst: &config.RustCrate{
				PackageNameOverride: "foo",
				Discovery: &config.RustDiscovery{
					OperationID: "op-old",
				},
			},
			src: &config.RustCrate{
				PackageDependencies:       []*config.RustPackageDependency{{Name: "dep"}},
				DisabledRustdocWarnings:   []string{"w"},
				GenerateSetterSamples:     "true",
				GenerateRpcSamples:        "true",
				ResourceNameHeuristic:     &resourceHeuristic,
				AllowGrpcAnyFields:        []string{".any.field"},
				Modules:                   []*config.RustModule{{Output: "out"}},
				PerServiceFeatures:        true,
				ModulePath:                "path",
				TemplateOverride:          "temp",
				PackageNameOverride:       "bar",
				RootName:                  "root",
				DefaultFeatures:           []string{"f"},
				IncludeList:               []string{"inc"},
				IncludedIds:               []string{"iid"},
				SkippedIds:                []string{"sid"},
				DisabledClippyWarnings:    []string{"clip"},
				ExtensibleBuilders:        []string{".a.b.C.D"},
				HasVeneer:                 true,
				RoutingRequired:           true,
				IncludeGrpcOnlyMethods:    true,
				IncludeStreamingMethods:   true,
				PostProcessProtos:         "post",
				DocumentationOverrides:    []config.RustDocumentationOverride{{ID: "id"}},
				PaginationOverrides:       []config.RustPaginationOverride{{ID: "pid"}},
				NameOverrides:             "name",
				Discovery:                 &config.RustDiscovery{OperationID: "op-new", Pollers: []config.RustPoller{{Prefix: "pre"}}},
				QuickstartServiceOverride: "quick",
				InternalModules:           []string{"internal_mod"},
			},
			want: &config.RustCrate{
				PackageDependencies:       []*config.RustPackageDependency{{Name: "dep"}},
				DisabledRustdocWarnings:   []string{"w"},
				GenerateSetterSamples:     "true",
				GenerateRpcSamples:        "true",
				ResourceNameHeuristic:     &resourceHeuristic,
				AllowGrpcAnyFields:        []string{".any.field"},
				Modules:                   []*config.RustModule{{Output: "out"}},
				PerServiceFeatures:        true,
				ModulePath:                "path",
				TemplateOverride:          "temp",
				PackageNameOverride:       "bar",
				RootName:                  "root",
				DefaultFeatures:           []string{"f"},
				IncludeList:               []string{"inc"},
				IncludedIds:               []string{"iid"},
				SkippedIds:                []string{"sid"},
				DisabledClippyWarnings:    []string{"clip"},
				ExtensibleBuilders:        []string{".a.b.C.D"},
				HasVeneer:                 true,
				RoutingRequired:           true,
				IncludeGrpcOnlyMethods:    true,
				IncludeStreamingMethods:   true,
				PostProcessProtos:         "post",
				DocumentationOverrides:    []config.RustDocumentationOverride{{ID: "id"}},
				PaginationOverrides:       []config.RustPaginationOverride{{ID: "pid"}},
				NameOverrides:             "name",
				Discovery:                 &config.RustDiscovery{OperationID: "op-new", Pollers: []config.RustPoller{{Prefix: "pre"}}},
				QuickstartServiceOverride: "quick",
				InternalModules:           []string{"internal_mod"},
			},
		},
		{
			name: "src discovery fields nil branch coverage",
			dst: &config.RustCrate{
				Discovery: &config.RustDiscovery{
					OperationID: "op",
					Pollers:     []config.RustPoller{{Prefix: "p"}},
				},
			},
			src: &config.RustCrate{
				Discovery: &config.RustDiscovery{},
			},
			want: &config.RustCrate{
				Discovery: &config.RustDiscovery{
					OperationID: "op",
					Pollers:     []config.RustPoller{{Prefix: "p"}},
				},
			},
		},
		{
			name: "src.Discovery nil branch coverage",
			dst: &config.RustCrate{
				Discovery: &config.RustDiscovery{},
			},
			src: &config.RustCrate{},
			want: &config.RustCrate{
				Discovery: &config.RustDiscovery{},
			},
		},
		{
			name: "dst.Discovery nil branch coverage",
			dst:  &config.RustCrate{},
			src: &config.RustCrate{
				Discovery: &config.RustDiscovery{},
			},
			want: &config.RustCrate{
				Discovery: &config.RustDiscovery{},
			},
		},
		{
			name: "replaces message module name overrides",
			dst: &config.RustCrate{
				MessageModuleNameOverrides: map[string]string{
					"id1": "mod1",
					"id2": "mod2",
				},
			},
			src: &config.RustCrate{
				MessageModuleNameOverrides: map[string]string{
					"id3": "mod3",
				},
			},
			want: &config.RustCrate{
				MessageModuleNameOverrides: map[string]string{
					"id3": "mod3",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeRust(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeRuby(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.RubyPackage
		src  *config.RubyPackage
		want *config.RubyPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.RubyPackage{WrapperOf: []string{"a"}},
			src:  nil,
			want: &config.RubyPackage{WrapperOf: []string{"a"}},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.RubyPackage{WrapperOf: []string{"b"}},
			want: &config.RubyPackage{WrapperOf: []string{"b"}},
		},
		{
			name: "merges wrapper of",
			dst:  &config.RubyPackage{WrapperOf: []string{"a"}},
			src:  &config.RubyPackage{WrapperOf: []string{"b"}},
			want: &config.RubyPackage{WrapperOf: []string{"b"}},
		},
		{
			name: "merges delete generation output paths",
			dst:  &config.RubyPackage{DeleteGenerationOutputPaths: []string{"a"}},
			src:  &config.RubyPackage{DeleteGenerationOutputPaths: []string{"b"}},
			want: &config.RubyPackage{DeleteGenerationOutputPaths: []string{"b"}},
		},
		{
			name: "merges toys tasks",
			dst:  &config.RubyPackage{ToysTasks: []string{"a"}},
			src:  &config.RubyPackage{ToysTasks: []string{"b"}},
			want: &config.RubyPackage{ToysTasks: []string{"b"}},
		},
		{
			name: "merges all fields",
			dst: &config.RubyPackage{
				DeleteGenerationOutputPaths: []string{"a"},
				ToysTasks:                   []string{"a"},
				WrapperOf:                   []string{"a"},
			},
			src: &config.RubyPackage{
				DeleteGenerationOutputPaths: []string{"b"},
				ToysTasks:                   []string{"b"},
				WrapperOf:                   []string{"b"},
			},
			want: &config.RubyPackage{
				DeleteGenerationOutputPaths: []string{"b"},
				ToysTasks:                   []string{"b"},
				WrapperOf:                   []string{"b"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeRuby(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeSwift(t *testing.T) {
	for _, test := range []struct {
		name string
		dst  *config.SwiftPackage
		src  *config.SwiftPackage
		want *config.SwiftPackage
	}{
		{
			name: "nil src returns dst",
			dst:  &config.SwiftPackage{IncludeList: []string{"a"}},
			src:  nil,
			want: &config.SwiftPackage{IncludeList: []string{"a"}},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.SwiftPackage{IncludeList: []string{"b"}},
			want: &config.SwiftPackage{IncludeList: []string{"b"}},
		},
		{
			name: "merges all fields",
			dst: &config.SwiftPackage{
				Dependencies:     []config.SwiftDependency{{Name: "dep1"}},
				DefaultVersion:   "1.0.0",
				IncludeList:      []string{"a"},
				Modules:          []*config.SwiftModule{{Output: "out1"}},
				PerServiceTraits: false,
				DefaultTraits:    []string{"trait1"},
				Discovery: &config.SwiftDiscovery{
					OperationID: "op1",
				},
				QuickstartServiceOverride: "Service1",
			},
			src: &config.SwiftPackage{
				Dependencies:     []config.SwiftDependency{{Name: "dep2"}},
				DefaultVersion:   "2.0.0",
				IncludeList:      []string{"b"},
				Modules:          []*config.SwiftModule{{Output: "out2"}},
				PerServiceTraits: true,
				DefaultTraits:    []string{"trait2"},
				Discovery: &config.SwiftDiscovery{
					OperationID: "op2",
				},
				QuickstartServiceOverride: "Service2",
				IdempotencyHook:           "resolveIdempotency",
			},
			want: &config.SwiftPackage{
				Dependencies:     []config.SwiftDependency{{Name: "dep2"}},
				DefaultVersion:   "2.0.0",
				IncludeList:      []string{"b"},
				Modules:          []*config.SwiftModule{{Output: "out2"}},
				PerServiceTraits: true,
				DefaultTraits:    []string{"trait2"},
				Discovery: &config.SwiftDiscovery{
					OperationID: "op2",
				},
				QuickstartServiceOverride: "Service2",
				IdempotencyHook:           "resolveIdempotency",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeSwift(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMergeCpp(t *testing.T) {
	subA := &config.CppCommentSubstitution{Target: "a", Replacement: "b"}
	subB := &config.CppCommentSubstitution{Target: "c", Replacement: "d"}
	for _, test := range []struct {
		name string
		dst  *config.CppLibrary
		src  *config.CppLibrary
		want *config.CppLibrary
	}{
		{
			name: "nil src returns dst",
			dst:  &config.CppLibrary{LocalProtoPath: "base"},
			src:  nil,
			want: &config.CppLibrary{LocalProtoPath: "base"},
		},
		{
			name: "nil dst returns src",
			dst:  nil,
			src:  &config.CppLibrary{LocalProtoPath: "override"},
			want: &config.CppLibrary{LocalProtoPath: "override"},
		},
		{
			name: "merges all library and matching service fields",
			dst: &config.CppLibrary{
				ClangFormatConfig: "base/.clang-format",
				LocalProtoPath:    "base",
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
						ProductPath:      "google/cloud/secretmanager/v1",
						CopyrightYear:    "2021",
					},
				},
			},
			src: &config.CppLibrary{
				ClangFormatConfig:             "override/.clang-format",
				LocalProtoPath:                "override",
				NamespaceRoot:                 "generator/integration_tests",
				OmitDocDir:                    true,
				OmitInstallDirectories:        true,
				OmitMocksInstallDirectory:     true,
				GenerateScaffold:              new(true),
				BazelDeps:                     []string{"@googleapis//custom:target"},
				AdditionalBazelDeps:           []string{"//google/cloud:extra"},
				CrossLibDeps:                  []string{"common"},
				ClassCommentSubstitutions:     []*config.CppCommentSubstitution{subA},
				MethodCommentSubstitutions:    []*config.CppCommentSubstitution{subA},
				ParameterCommentSubstitutions: []*config.CppCommentSubstitution{subA},
				Services: []*config.CppService{
					{
						ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
						ProductPath:                   "google/cloud/secretmanager/v1beta1",
						CopyrightYear:                 "2026",
						AdditionalProtoFiles:          []string{"extra.proto"},
						OmittedServices:               []string{"OldService"},
						OmittedRPCs:                   []string{"OldRPC"},
						GenAsyncRPCs:                  []string{"GetSecret"},
						RetryableStatusCodes:          []string{"kUnavailable"},
						OmitClient:                    true,
						OmitConnection:                true,
						OmitStubFactory:               true,
						OmitStreamingUpdater:          true,
						OmitRepoMetadata:              true,
						GenerateRoundRobinDecorator:   true,
						GenerateRestTransport:         true,
						GenerateGrpcTransport:         new(false),
						Experimental:                  true,
						ExperimentalOperationContext:  true,
						PreserveProtoFieldNamesInJSON: true,
						ProtoFileSource:               "discovery_document",
						EndpointLocationStyle:         "LOCATION_DEPENDENT",
						ServiceEndpointEnvVar:         "SECRET_ENDPOINT",
						EmulatorEndpointEnvVar:        "SECRET_EMULATOR",
						ServiceConfigYAML:             "override.yaml",
						ServiceNameMapping:            map[string]string{"Old": "New"},
						ServiceNameToComment:          map[string]string{"New": "New comment"},
						IdempotencyOverrides:          []*config.CppIdempotencyOverride{{RPCName: "S.M", Idempotency: "IDEMPOTENT"}},
						BespokeMethods:                []*config.CppBespokeMethod{{Name: "Wait", ReturnType: "Status", Parameters: "()", Comment: "Wait."}},
						DisableOpenTelemetryTracing:   true,
						MergeOptionsFn:                "bigtable_internal::MergeOptions",
						MergeOptionsHeader:            "google/cloud/bigtable/options.h",
						ClassCommentSubstitutions:     []*config.CppCommentSubstitution{subB},
						MethodCommentSubstitutions:    []*config.CppCommentSubstitution{subB},
						ParameterCommentSubstitutions: []*config.CppCommentSubstitution{subB},
					},
					{
						ServiceProtoPath: "google/cloud/new/v1/new.proto",
						ProductPath:      "google/cloud/new/v1",
					},
				},
			},
			want: &config.CppLibrary{
				ClangFormatConfig:             "override/.clang-format",
				LocalProtoPath:                "override",
				NamespaceRoot:                 "generator/integration_tests",
				OmitDocDir:                    true,
				OmitInstallDirectories:        true,
				OmitMocksInstallDirectory:     true,
				GenerateScaffold:              new(true),
				BazelDeps:                     []string{"@googleapis//custom:target"},
				AdditionalBazelDeps:           []string{"//google/cloud:extra"},
				CrossLibDeps:                  []string{"common"},
				ClassCommentSubstitutions:     []*config.CppCommentSubstitution{subA},
				MethodCommentSubstitutions:    []*config.CppCommentSubstitution{subA},
				ParameterCommentSubstitutions: []*config.CppCommentSubstitution{subA},
				Services: []*config.CppService{
					{
						ServiceProtoPath:              "google/cloud/secretmanager/v1/service.proto",
						ProductPath:                   "google/cloud/secretmanager/v1beta1",
						CopyrightYear:                 "2026",
						AdditionalProtoFiles:          []string{"extra.proto"},
						OmittedServices:               []string{"OldService"},
						OmittedRPCs:                   []string{"OldRPC"},
						GenAsyncRPCs:                  []string{"GetSecret"},
						RetryableStatusCodes:          []string{"kUnavailable"},
						OmitClient:                    true,
						OmitConnection:                true,
						OmitStubFactory:               true,
						OmitStreamingUpdater:          true,
						OmitRepoMetadata:              true,
						GenerateRoundRobinDecorator:   true,
						GenerateRestTransport:         true,
						GenerateGrpcTransport:         new(false),
						Experimental:                  true,
						ExperimentalOperationContext:  true,
						PreserveProtoFieldNamesInJSON: true,
						ProtoFileSource:               "discovery_document",
						EndpointLocationStyle:         "LOCATION_DEPENDENT",
						ServiceEndpointEnvVar:         "SECRET_ENDPOINT",
						EmulatorEndpointEnvVar:        "SECRET_EMULATOR",
						ServiceConfigYAML:             "override.yaml",
						ServiceNameMapping:            map[string]string{"Old": "New"},
						ServiceNameToComment:          map[string]string{"New": "New comment"},
						IdempotencyOverrides:          []*config.CppIdempotencyOverride{{RPCName: "S.M", Idempotency: "IDEMPOTENT"}},
						BespokeMethods:                []*config.CppBespokeMethod{{Name: "Wait", ReturnType: "Status", Parameters: "()", Comment: "Wait."}},
						DisableOpenTelemetryTracing:   true,
						MergeOptionsFn:                "bigtable_internal::MergeOptions",
						MergeOptionsHeader:            "google/cloud/bigtable/options.h",
						ClassCommentSubstitutions:     []*config.CppCommentSubstitution{subB},
						MethodCommentSubstitutions:    []*config.CppCommentSubstitution{subB},
						ParameterCommentSubstitutions: []*config.CppCommentSubstitution{subB},
					},
					{
						ServiceProtoPath: "google/cloud/new/v1/new.proto",
						ProductPath:      "google/cloud/new/v1",
					},
				},
			},
		},
		{
			name: "preserves unmatched base service fields on partial preview override",
			dst: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
						ProductPath:          "google/cloud/secretmanager/v1",
						CopyrightYear:        "2021",
						RetryableStatusCodes: []string{"kUnavailable"},
					},
				},
			},
			src: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
						Experimental:     true,
					},
				},
			},
			want: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
						ProductPath:          "google/cloud/secretmanager/v1",
						CopyrightYear:        "2021",
						RetryableStatusCodes: []string{"kUnavailable"},
						Experimental:         true,
					},
				},
			},
		},
		{
			name: "preserves distinct base entries sharing the same service_proto_path in order",
			dst: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath:     "google/cloud/bigquery/storage/v1/storage.proto",
						ProductPath:          "google/cloud/bigquery/storage/v1",
						CopyrightYear:        "2021",
						OmittedServices:      []string{"BigQueryWrite"},
						OmitStreamingUpdater: true,
					},
					{
						ServiceProtoPath: "google/cloud/bigquery/storage/v1/storage.proto",
						ProductPath:      "google/cloud/bigquery/storage/v1",
						CopyrightYear:    "2022",
						OmittedServices:  []string{"BigQueryRead"},
					},
				},
			},
			src: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/bigquery/storage/v1/storage.proto",
						Experimental:     true,
					},
					{
						ServiceProtoPath: "google/cloud/bigquery/storage/v1/storage.proto",
						Experimental:     true,
					},
				},
			},
			want: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath:     "google/cloud/bigquery/storage/v1/storage.proto",
						ProductPath:          "google/cloud/bigquery/storage/v1",
						CopyrightYear:        "2021",
						OmittedServices:      []string{"BigQueryWrite"},
						OmitStreamingUpdater: true,
						Experimental:         true,
					},
					{
						ServiceProtoPath: "google/cloud/bigquery/storage/v1/storage.proto",
						ProductPath:      "google/cloud/bigquery/storage/v1",
						CopyrightYear:    "2022",
						OmittedServices:  []string{"BigQueryRead"},
						Experimental:     true,
					},
				},
			},
		},
		{
			name: "matches duplicate service_proto_path by product_path when specified",
			dst: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/pubsub/v1/pubsub.proto",
						ProductPath:      "google/cloud/pubsub",
						OmitClient:       true,
					},
					{
						ServiceProtoPath: "google/pubsub/v1/pubsub.proto",
						ProductPath:      "google/cloud/pubsub/admin",
						CopyrightYear:    "2023",
					},
				},
			},
			src: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/pubsub/v1/pubsub.proto",
						ProductPath:      "google/cloud/pubsub/admin",
						Experimental:     true,
					},
				},
			},
			want: &config.CppLibrary{
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/pubsub/v1/pubsub.proto",
						ProductPath:      "google/cloud/pubsub/admin",
						CopyrightYear:    "2023",
						Experimental:     true,
					},
				},
			},
		},
		{
			name: "merges library and service extensibility overrides and OmitRetryTraits",
			dst: &config.CppLibrary{
				Acronyms: []string{"IAM"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{Service: "GlobalOperations"},
				},
				PaginationOverrides: []*config.CppPaginationOverride{
					{FieldName: "jobs", MessageType: "Job"},
				},
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/foo/v1/foo.proto",
						ProductPath:      "google/cloud/foo/v1",
						Acronyms:         []string{"V1"},
					},
				},
			},
			src: &config.CppLibrary{
				Acronyms: []string{"KMS"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{Service: "ZoneOperations"},
				},
				PaginationOverrides: []*config.CppPaginationOverride{
					{FieldName: "rows", MessageType: "Row"},
				},
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/foo/v1/foo.proto",
						OmitRetryTraits:  true,
						Acronyms:         []string{"Custom"},
						HTTPOperationServices: []*config.CppHTTPOperationService{
							{Service: "RegionOperations"},
						},
						PaginationOverrides: []*config.CppPaginationOverride{
							{FieldName: "models", MessageType: "Model"},
						},
					},
				},
			},
			want: &config.CppLibrary{
				Acronyms: []string{"KMS"},
				HTTPOperationServices: []*config.CppHTTPOperationService{
					{Service: "ZoneOperations"},
				},
				PaginationOverrides: []*config.CppPaginationOverride{
					{FieldName: "rows", MessageType: "Row"},
				},
				Services: []*config.CppService{
					{
						ServiceProtoPath: "google/cloud/foo/v1/foo.proto",
						ProductPath:      "google/cloud/foo/v1",
						OmitRetryTraits:  true,
						Acronyms:         []string{"Custom"},
						HTTPOperationServices: []*config.CppHTTPOperationService{
							{Service: "RegionOperations"},
						},
						PaginationOverrides: []*config.CppPaginationOverride{
							{FieldName: "models", MessageType: "Model"},
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mergeCpp(test.dst, test.src)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillCpp_DoesNotMutateInput(t *testing.T) {
	origSub := &config.CppCommentSubstitution{Target: "svc", Replacement: "lib"}
	origCpp := &config.CppLibrary{
		ClassCommentSubstitutions: []*config.CppCommentSubstitution{origSub},
	}
	lib := &config.Library{
		Name: "foo",
		Cpp:  origCpp,
	}
	d := &config.Default{
		Cpp: &config.CppDefault{
			ClangFormatConfig: ".clang-format",
			GenerateScaffold:  new(true),
			ClassCommentSubstitutions: []*config.CppCommentSubstitution{
				{Target: "def", Replacement: "default"},
			},
		},
	}

	got := fillCpp(lib, d)
	if got.Cpp == origCpp {
		t.Fatal("fillCpp mutated input Cpp pointer instead of shallow copying")
	}
	if origCpp.ClangFormatConfig != "" || origCpp.GenerateScaffold != nil || len(origCpp.ClassCommentSubstitutions) != 1 {
		t.Errorf("input origCpp mutated: %+v", origCpp)
	}
	if len(got.Cpp.ClassCommentSubstitutions) != 2 {
		t.Errorf("got len(ClassCommentSubstitutions) = %d, want 2", len(got.Cpp.ClassCommentSubstitutions))
	}
}
