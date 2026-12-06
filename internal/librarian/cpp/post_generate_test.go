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
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestPostGenerate(t *testing.T) {
	for _, test := range []struct {
		name string
		cfg  *config.Config
		want string
	}{
		{
			name: "emits sorted deduplicated install directories and honors omit flags",
			cfg: &config.Config{
				Language: config.LanguageCpp,
				Libraries: []*config.Library{
					{
						Name:   "alpha",
						Output: "google/cloud/alpha",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath:     "google/cloud/alpha/v1/alpha.proto",
									AdditionalProtoFiles: []string{"google/extra/v1/extra.proto"},
									ProductPath:          "google/cloud/alpha/v1",
								},
								{
									ServiceProtoPath: "google/identity/alpha/v1/extra.proto",
									ProductPath:      "google/cloud/alpha/v1",
								},
							},
						},
					},
					{
						Name:   "beta",
						Output: "google/cloud/beta",
						Cpp: &config.CppLibrary{
							OmitMocksInstallDirectory: true,
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/beta/disks/v1/disks.proto",
									ProductPath:      "google/cloud/beta/disks/v1",
								},
							},
						},
					},
					{
						Name:   "gamma",
						Output: "google/cloud/gamma",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/gamma/v2/gamma.proto",
									ProductPath:      "google/cloud/gamma",
									OmitConnection:   true,
								},
							},
						},
					},
					{
						Name:   "excluded",
						Output: "generator/integration_tests/excluded",
						Cpp: &config.CppLibrary{
							OmitInstallDirectories: true,
							Services: []*config.CppService{
								{
									ServiceProtoPath: "generator/integration_tests/test.proto",
									ProductPath:      "generator/integration_tests/excluded/v1",
								},
							},
						},
					},
					nil,
					{
						Name: "non-cpp-entry",
					},
				},
			},
			want: `.
./include
./include/google
./include/google/cloud
./include/google/cloud/alpha
./include/google/cloud/alpha/v1
./include/google/cloud/alpha/v1/internal
./include/google/cloud/alpha/v1/mocks
./include/google/cloud/beta
./include/google/cloud/beta/disks
./include/google/cloud/beta/disks/v1
./include/google/cloud/beta/disks/v1/internal
./include/google/cloud/beta/disks/v1/mocks
./include/google/cloud/gamma
./include/google/cloud/gamma/internal
./include/google/extra
./include/google/extra/v1
./include/google/gamma
./include/google/gamma/v2
./include/google/identity
./include/google/identity/alpha
./include/google/identity/alpha/v1
./lib64
./lib64/cmake
./lib64/cmake/google_cloud_cpp_alpha
./lib64/cmake/google_cloud_cpp_alpha_mocks
./lib64/cmake/google_cloud_cpp_beta
./lib64/cmake/google_cloud_cpp_gamma
`,
		},
		{
			name: "derives library name from lib.Name or product path when output is empty",
			cfg: &config.Config{
				Language: config.LanguageCpp,
				Libraries: []*config.Library{
					{
						Name: "delta",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								nil,
								{
									ServiceProtoPath: "google/cloud/delta/v1/delta.proto",
									ProductPath:      "google/cloud/delta/v1",
								},
							},
						},
					},
					{
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "epsilon.proto",
									ProductPath:      "google/cloud/epsilon",
								},
							},
						},
					},
				},
			},
			want: `.
./include
./include/google
./include/google/cloud
./include/google/cloud/delta
./include/google/cloud/delta/v1
./include/google/cloud/delta/v1/internal
./include/google/cloud/delta/v1/mocks
./include/google/cloud/epsilon
./include/google/cloud/epsilon/internal
./include/google/cloud/epsilon/mocks
./lib64
./lib64/cmake
./lib64/cmake/google_cloud_cpp_delta
./lib64/cmake/google_cloud_cpp_delta_mocks
./lib64/cmake/google_cloud_cpp_epsilon
./lib64/cmake/google_cloud_cpp_epsilon_mocks
`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			repoDir := t.TempDir()
			if err := PostGenerate(t.Context(), repoDir, test.cfg); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(repoDir, "ci/etc/expected_install_directories"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPostGenerate_Error(t *testing.T) {
	for _, test := range []struct {
		name     string
		canceled bool
		cfg      *config.Config
		wantErr  error
	}{
		{
			name:     "canceled context",
			canceled: true,
			cfg:      &config.Config{},
			wantErr:  context.Canceled,
		},
		{
			name:    "nil config",
			cfg:     nil,
			wantErr: ErrMissingConfig,
		},
		{
			name: "empty product_path",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name: "alpha",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{ServiceProtoPath: "google/cloud/alpha/v1/alpha.proto"},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "empty service_proto_path",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name:   "alpha",
						Output: "google/cloud/alpha",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{ProductPath: "google/cloud/alpha/v1"},
							},
						},
					},
				},
			},
			wantErr: ErrMissingServiceProtoPath,
		},
		{
			name: "invalid library output",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name:   "alpha",
						Output: "../escape",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/alpha/v1/alpha.proto",
									ProductPath:      "../escape/v1",
								},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "parent traversal service_proto_path",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name:   "alpha",
						Output: "google/cloud/alpha",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "../../etc/evil.proto",
									ProductPath:      "google/cloud/alpha/v1",
								},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name: "absolute service_proto_path",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name:   "alpha",
						Output: "google/cloud/alpha",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "/etc/evil.proto",
									ProductPath:      "google/cloud/alpha/v1",
								},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name: "path traversal library name with empty output",
			cfg: &config.Config{
				Libraries: []*config.Library{
					{
						Name: "../../evil",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath:     "google/cloud/alpha/v1/alpha.proto",
									AdditionalProtoFiles: []string{"google/extra/v1/extra.proto"},
									ProductPath:          "google/cloud/alpha/v1",
								},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidLibraryName,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			if test.canceled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			gotErr := PostGenerate(ctx, t.TempDir(), test.cfg)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("PostGenerate() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}

	t.Run("symlinked expected_install_directories rejects overwrite", func(t *testing.T) {
		repoDir := t.TempDir()
		outside := t.TempDir()
		victim := filepath.Join(outside, "victim")
		writeTestFile(t, victim, "DO_NOT_OVERWRITE\n")

		if err := os.MkdirAll(filepath.Join(repoDir, "ci/etc"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, filepath.Join(repoDir, "ci/etc/expected_install_directories")); err != nil {
			t.Fatal(err)
		}

		cfg := &config.Config{
			Language: config.LanguageCpp,
			Libraries: []*config.Library{
				{
					Name:   "alpha",
					Output: "google/cloud/alpha",
					Cpp: &config.CppLibrary{
						Services: []*config.CppService{
							{
								ServiceProtoPath: "google/cloud/alpha/v1/alpha.proto",
								ProductPath:      "google/cloud/alpha/v1",
							},
						},
					},
				},
			},
		}
		gotErr := PostGenerate(t.Context(), repoDir, cfg)
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("PostGenerate() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		got, err := os.ReadFile(victim)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff("DO_NOT_OVERWRITE\n", string(got)); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("symlinked ci/etc directory rejects writes", func(t *testing.T) {
		repoDir := t.TempDir()
		outside := t.TempDir()
		if err := os.MkdirAll(filepath.Join(repoDir, "ci"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(repoDir, "ci/etc")); err != nil {
			t.Fatal(err)
		}

		gotErr := PostGenerate(t.Context(), repoDir, &config.Config{Language: config.LanguageCpp})
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("PostGenerate() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		entries, err := os.ReadDir(outside)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("outside directory should remain empty, got %d entries", len(entries))
		}
	})
}

func TestPostGenerate_FeatureLists(t *testing.T) {
	initialCMake := `# header
set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES # cmake-format: sort
)

set(GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES # cmake-format: sort
                                          "storage_grpc")

set(GOOGLE_CLOUD_CPP_GA_LIBRARIES
    # cmake-format: sort
    "accessapproval"
    "workstations")
`
	initialBzl := `# header
GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [
]

GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES = [
    "storage_grpc",
]

GOOGLE_CLOUD_CPP_GA_LIBRARIES = [
    "accessapproval",
    "workstations",
]
`

	for _, test := range []struct {
		name      string
		cfg       *config.Config
		wantCMake string
		wantBzl   string
	}{
		{
			name: "adds missing GA and experimental scaffold libraries in sorted order",
			cfg: &config.Config{
				Language: config.LanguageCpp,
				Libraries: []*config.Library{
					{
						Name:   "modelarmor",
						Output: "google/cloud/modelarmor",
						Cpp: &config.CppLibrary{
							GenerateScaffold: new(true),
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/modelarmor/v1/service.proto",
									ProductPath:      "google/cloud/modelarmor/v1",
								},
							},
						},
					},
					{
						Name:   "widget",
						Output: "google/cloud/widget",
						Cpp: &config.CppLibrary{
							GenerateScaffold: new(true),
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/widget/v1beta1/widget.proto",
									ProductPath:      "google/cloud/widget/v1beta1",
									Experimental:     true,
								},
							},
						},
					},
					{
						Name:   "accessapproval",
						Output: "google/cloud/accessapproval",
						Cpp: &config.CppLibrary{
							GenerateScaffold: new(true),
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/accessapproval/v1/accessapproval.proto",
									ProductPath:      "google/cloud/accessapproval/v1",
								},
							},
						},
					},
					{
						Name:   "storage_grpc",
						Output: "google/cloud/storage_grpc",
						Cpp: &config.CppLibrary{
							GenerateScaffold: new(true),
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/storage/v2/storage.proto",
									ProductPath:      "google/cloud/storage_grpc",
								},
							},
						},
					},
					{
						Name:   "legacy_noscaffold",
						Output: "google/cloud/legacy_noscaffold",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/legacy_noscaffold/v1/legacy.proto",
									ProductPath:      "google/cloud/legacy_noscaffold/v1",
								},
							},
						},
					},
					{
						Name:   "golden",
						Output: "generator/integration_tests/golden",
						Cpp: &config.CppLibrary{
							GenerateScaffold:       new(true),
							OmitInstallDirectories: true,
							Services: []*config.CppService{
								{
									ServiceProtoPath: "generator/integration_tests/test.proto",
									ProductPath:      "generator/integration_tests/golden/v1",
								},
							},
						},
					},
				},
			},
			wantCMake: `# header
set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES
    # cmake-format: sort
    "widget")

set(GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES # cmake-format: sort
                                          "storage_grpc")

set(GOOGLE_CLOUD_CPP_GA_LIBRARIES
    # cmake-format: sort
    "accessapproval"
    "modelarmor"
    "workstations")
`,
			wantBzl: `# header
GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [
    "widget",
]

GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES = [
    "storage_grpc",
]

GOOGLE_CLOUD_CPP_GA_LIBRARIES = [
    "accessapproval",
    "modelarmor",
    "workstations",
]
`,
		},
		{
			name: "inherits generate_scaffold and output from defaults",
			cfg: &config.Config{
				Language: config.LanguageCpp,
				Default: &config.Default{
					Output: "google/cloud",
					Cpp: &config.CppDefault{
						GenerateScaffold: new(true),
					},
				},
				Libraries: []*config.Library{
					{
						Name: "modelarmor",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/modelarmor/v1/service.proto",
									ProductPath:      "google/cloud/modelarmor/v1",
								},
							},
						},
					},
				},
			},
			wantCMake: `# header
set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES # cmake-format: sort
)

set(GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES # cmake-format: sort
                                          "storage_grpc")

set(GOOGLE_CLOUD_CPP_GA_LIBRARIES
    # cmake-format: sort
    "accessapproval"
    "modelarmor"
    "workstations")
`,
			wantBzl: `# header
GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [
]

GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES = [
    "storage_grpc",
]

GOOGLE_CLOUD_CPP_GA_LIBRARIES = [
    "accessapproval",
    "modelarmor",
    "workstations",
]
`,
		},
		{
			name: "leaves feature lists untouched when no scaffold libraries are missing",
			cfg: &config.Config{
				Language: config.LanguageCpp,
				Libraries: []*config.Library{
					{
						Name:   "accessapproval",
						Output: "google/cloud/accessapproval",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath: "google/cloud/accessapproval/v1/accessapproval.proto",
									ProductPath:      "google/cloud/accessapproval/v1",
								},
							},
						},
					},
				},
			},
			wantCMake: initialCMake,
			wantBzl:   initialBzl,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			repoDir := t.TempDir()
			writeTestFile(t, filepath.Join(repoDir, "cmake/GoogleCloudCppFeatures.cmake"), initialCMake)
			writeTestFile(t, filepath.Join(repoDir, "libraries.bzl"), initialBzl)

			if err := PostGenerate(t.Context(), repoDir, test.cfg); err != nil {
				t.Fatal(err)
			}
			gotAfterPostCMake, err := os.ReadFile(filepath.Join(repoDir, "cmake/GoogleCloudCppFeatures.cmake"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(initialCMake, string(gotAfterPostCMake)); diff != "" {
				t.Errorf("PostGenerate unexpectedly modified GoogleCloudCppFeatures.cmake:\n%s", diff)
			}

			if err := UpdateFeatureLists(t.Context(), repoDir, test.cfg); err != nil {
				t.Fatal(err)
			}

			gotCMake, err := os.ReadFile(filepath.Join(repoDir, "cmake/GoogleCloudCppFeatures.cmake"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantCMake, string(gotCMake)); diff != "" {
				t.Errorf("GoogleCloudCppFeatures.cmake mismatch (-want +got):\n%s", diff)
			}

			gotBzl, err := os.ReadFile(filepath.Join(repoDir, "libraries.bzl"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantBzl, string(gotBzl)); diff != "" {
				t.Errorf("libraries.bzl mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("symlinked libraries.bzl rejects modification", func(t *testing.T) {
		repoDir := t.TempDir()
		outside := t.TempDir()
		victim := filepath.Join(outside, "libraries.bzl")
		writeTestFile(t, victim, initialBzl)
		if err := os.Symlink(victim, filepath.Join(repoDir, "libraries.bzl")); err != nil {
			t.Fatal(err)
		}

		cfg := &config.Config{
			Language: config.LanguageCpp,
			Libraries: []*config.Library{
				{
					Name:   "modelarmor",
					Output: "google/cloud/modelarmor",
					Cpp: &config.CppLibrary{
						GenerateScaffold: new(true),
						Services: []*config.CppService{
							{
								ServiceProtoPath: "google/cloud/modelarmor/v1/service.proto",
								ProductPath:      "google/cloud/modelarmor/v1",
							},
						},
					},
				},
			},
		}
		gotErr := UpdateFeatureLists(t.Context(), repoDir, cfg)
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("UpdateFeatureLists() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
	})

	t.Run("preserves comments, honors custom Default.Output prefix, and graduates experimental to GA", func(t *testing.T) {
		repoDir := t.TempDir()
		writeTestFile(t, filepath.Join(repoDir, "cmake/GoogleCloudCppFeatures.cmake"), `set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES
    # cmake-format: sort
    # keep experimental comment
    "widget")

set(GOOGLE_CLOUD_CPP_GA_LIBRARIES
    # cmake-format: sort
    # keep ga comment
    "accessapproval"
    "workstations")
`)
		writeTestFile(t, filepath.Join(repoDir, "libraries.bzl"), `GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [
    # keep experimental bzl comment
    "widget",
]

GOOGLE_CLOUD_CPP_GA_LIBRARIES = [
    # keep ga bzl comment
    "accessapproval",
    "workstations",
]
`)
		cfg := &config.Config{
			Language: config.LanguageCpp,
			Default:  &config.Default{Output: "custom/cloud"},
			Libraries: []*config.Library{
				{
					Name: "widget",
					Cpp: &config.CppLibrary{
						GenerateScaffold: new(true),
						Services: []*config.CppService{
							{
								ServiceProtoPath: "google/cloud/widget/v1/widget.proto",
								ProductPath:      "custom/cloud/widget/v1",
								Experimental:     false,
							},
						},
					},
				},
			},
		}
		if err := UpdateFeatureLists(t.Context(), repoDir, cfg); err != nil {
			t.Fatal(err)
		}
		gotCMake, err := os.ReadFile(filepath.Join(repoDir, "cmake/GoogleCloudCppFeatures.cmake"))
		if err != nil {
			t.Fatal(err)
		}
		wantGradCMake := `set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES
    # cmake-format: sort
    # keep experimental comment
)

set(GOOGLE_CLOUD_CPP_GA_LIBRARIES
    # cmake-format: sort
    # keep ga comment
    "accessapproval"
    "widget"
    "workstations")
`
		if diff := cmp.Diff(wantGradCMake, string(gotCMake)); diff != "" {
			t.Errorf("CMake mismatch (-want +got):\n%s", diff)
		}
		gotBzl, err := os.ReadFile(filepath.Join(repoDir, "libraries.bzl"))
		if err != nil {
			t.Fatal(err)
		}
		wantGradBzl := `GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [
    # keep experimental bzl comment
]

GOOGLE_CLOUD_CPP_GA_LIBRARIES = [
    # keep ga bzl comment
    "accessapproval",
    "widget",
    "workstations",
]
`
		if diff := cmp.Diff(wantGradBzl, string(gotBzl)); diff != "" {
			t.Errorf("libraries.bzl mismatch (-want +got):\n%s", diff)
		}
	})
}
