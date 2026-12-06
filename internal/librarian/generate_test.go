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
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/cpp"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/testhelper"
	"github.com/googleapis/librarian/internal/yaml"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestGenerateCommand(t *testing.T) {

	const (
		lib1            = "library-one"
		lib1PreviewName = "library-one-preview"
		lib1Output      = "output1"
		lib2            = "library-two"
		lib2Output      = "output2"
		lib3            = "library-three"
		lib3PreviewName = "library-three-preview"
		lib3Output      = "output3"
	)
	lib1PreviewOutput := filepath.Join("preview", "internal", "output1")
	baseTempDir := t.TempDir()
	googleapisDir := createGoogleapisServiceConfigs(t, baseTempDir, map[string]string{
		"google/cloud/speech/v1":       "speech_v1.yaml",
		"grafeas/v1":                   "grafeas_v1.yaml",
		"google/cloud/texttospeech/v1": "texttospeech_v1.yaml",
	})

	allLibraries := map[string]string{
		lib1:            lib1Output,
		lib1PreviewName: lib1PreviewOutput,
		lib2:            lib2Output,
		lib3:            lib3Output,
	}

	for _, test := range []struct {
		name             string
		args             []string
		wantErr          error
		want             []string
		wantPostGenerate bool
	}{
		{
			name:    "no args",
			args:    []string{"librarian", "generate"},
			wantErr: errMissingLibraryOrAllFlag,
		},
		{
			name:    "both library and all flag",
			args:    []string{"librarian", "generate", "--all", lib1},
			wantErr: errBothLibraryAndAllFlag,
		},
		{
			name: "library name",
			args: []string{"librarian", "generate", lib1},
			want: []string{lib1},
		},
		{
			name: "preview variant",
			args: []string{"librarian", "generate", lib1PreviewName},
			want: []string{lib1PreviewName},
		},
		{
			name:    "preview variant missing",
			args:    []string{"librarian", "generate", lib2 + "-preview"},
			wantErr: errNoPreviewVariant,
		},
		{
			name:    "preview variant skipped",
			args:    []string{"librarian", "generate", lib3PreviewName},
			wantErr: errSkipGenerate,
		},
		{
			name:             "all flag",
			args:             []string{"librarian", "generate", "--all"},
			want:             []string{lib1, lib2, lib1PreviewName},
			wantPostGenerate: true,
		},
		{
			name:    "skip generate",
			args:    []string{"librarian", "generate", lib3},
			wantErr: errSkipGenerate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			cfg := sample.Config()
			cfg.Sources.Googleapis = &config.Source{Dir: googleapisDir}
			cfg.Libraries = []*config.Library{
				{
					Name:   lib1,
					Output: lib1Output,
					Preview: &config.Library{
						Output: lib1PreviewOutput,
						APIs: []*config.API{
							{Path: "google/cloud/speech/v1"},
						},
					},
					APIs: []*config.API{
						{Path: "google/cloud/speech/v1"},
						{Path: "grafeas/v1"},
					},
				},
				{
					Name:   lib2,
					Output: lib2Output,
					APIs: []*config.API{
						{Path: "google/cloud/texttospeech/v1"},
					},
				},
				{
					Name:         lib3,
					Output:       lib3Output,
					SkipGenerate: true,
					APIs: []*config.API{
						{Path: "google/cloud/speech/v1"},
					},
					Preview: &config.Library{
						SkipGenerate: true,
					},
				},
			}
			if err := yaml.Write(filepath.Join(tempDir, config.LibrarianYAML), cfg); err != nil {
				t.Fatal(err)
			}

			err := Run(t.Context(), test.args...)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Errorf("want error %v, got %v", test.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}

			generated := make(map[string]bool)
			for _, libName := range test.want {
				generated[libName] = true
			}
			for libName, outputDir := range allLibraries {
				// Simply always attempt to trim off the preview suffix. The
				// name used in the generated code is always sans -preview.
				expectedName := trimPreviewName(libName)
				readmePath := filepath.Join(tempDir, outputDir, "README.md")
				shouldExist := generated[libName]
				_, err = os.Stat(readmePath)
				if !shouldExist {
					if err == nil {
						t.Fatalf("expected file for %q to not be generated, but it exists", libName)
					}
					if !errors.Is(err, fs.ErrNotExist) {
						t.Fatalf("expected file for %q to not be generated, but got unexpected error: %v", libName, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("expected file to be generated for %q, but got error: %v", libName, err)
				}

				got, err := os.ReadFile(readmePath)
				if err != nil {
					t.Fatalf("could not read generated file for %q: %v", libName, err)
				}
				want := fmt.Sprintf("# %s\n\nGenerated library\n\n---\nFormatted\n", expectedName)
				if diff := cmp.Diff(want, string(got)); diff != "" {
					t.Errorf("mismatch for %q (-want +got):\n%s", libName, diff)
				}

				starterPath := filepath.Join(tempDir, outputDir, "STARTER.md")
				_, err = os.Stat(starterPath)
				if err != nil {
					t.Fatalf("expected STARTER.md to be generated for %q, but got error: %v", libName, err)
				}
				gotStarter, err := os.ReadFile(starterPath)
				if err != nil {
					t.Fatalf("could not read generated STARTER.md for %q: %v", libName, err)
				}
				wantStarter := fmt.Sprintf("# %s\n\nThis is a starter file.\n", expectedName)
				if diff := cmp.Diff(wantStarter, string(gotStarter)); diff != "" {
					t.Errorf("mismatch for STARTER.md for %q (-want +got):\n%s", libName, diff)
				}
			}

			if test.wantPostGenerate {
				postGeneratePath := filepath.Join(tempDir, "POST_GENERATE_README.md")
				if _, err := os.Stat(postGeneratePath); err != nil {
					t.Errorf("expected POST_GENERATE_README.md to exist, but got error: %v", err)
				}
			}
		})
	}
}

func TestGenerateSkip(t *testing.T) {
	const (
		lib1       = "library-one"
		lib1Output = "output1"
		lib2       = "library-two"
		lib2Output = "output2"
	)
	tempDir := t.TempDir()
	t.Chdir(tempDir)
	googleapisDir := createGoogleapisServiceConfigs(t, tempDir, map[string]string{
		"google/cloud/speech/v1":       "speech_v1.yaml",
		"google/cloud/texttospeech/v1": "texttospeech_v1.yaml",
	})

	allLibraries := map[string]string{
		lib1: lib1Output,
		lib2: lib2Output,
	}

	for _, test := range []struct {
		name    string
		args    []string
		wantErr error
		want    []string
	}{
		{
			name: "skip_generate with all flag",
			args: []string{"librarian", "generate", "--all"},
			want: []string{lib2},
		},
		{
			name:    "skip_generate with library name",
			args:    []string{"librarian", "generate", lib1},
			wantErr: errSkipGenerate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			configContent := fmt.Sprintf(`language: fake
version: v0.1.0
sources:
  googleapis:
    dir: %s
libraries:
  - name: %s
    output: %s
    skip_generate: true
    apis:
      - path: google/cloud/speech/v1
  - name: %s
    output: %s
    apis:
      - path: google/cloud/texttospeech/v1
`, googleapisDir, lib1, lib1Output, lib2, lib2Output)
			if err := os.WriteFile(filepath.Join(tempDir, config.LibrarianYAML), []byte(configContent), 0o644); err != nil {
				t.Fatal(err)
			}
			err := Run(t.Context(), test.args...)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("want error %v, got %v", test.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			generated := make(map[string]bool)
			for _, libName := range test.want {
				generated[libName] = true
			}
			for libName, outputDir := range allLibraries {
				readmePath := filepath.Join(tempDir, outputDir, "README.md")
				shouldExist := generated[libName]
				_, err := os.Stat(readmePath)
				if shouldExist && err != nil {
					t.Errorf("expected %q to be generated, but got error: %v", libName, err)
				}
				if !shouldExist {
					if err == nil {
						t.Errorf("expected %q to not be generated, but it exists", libName)
					} else if !errors.Is(err, fs.ErrNotExist) {
						t.Errorf("expected %q to not be generated, but got unexpected error: %v", libName, err)
					}
				}
			}
		})
	}
}

func TestGenerate_Java(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	// Create a fake protoc that just exits successfully.
	protocDir := filepath.Join(tempDir, "bin")
	if err := os.MkdirAll(protocDir, 0o755); err != nil {
		t.Fatal(err)
	}
	protocPath := filepath.Join(protocDir, "protoc")
	if err := os.WriteFile(protocPath, []byte("#!/bin/bash\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", protocDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	googleapisDir := createGoogleapisServiceConfigs(t, tempDir, map[string]string{
		"google/cloud/secretmanager/v1": "secretmanager_v1.yaml",
	})

	configContent := fmt.Sprintf(`language: java
sources:
  googleapis:
    dir: %s
libraries:
  - name: secretmanager
    output: out
    apis:
      - path: google/cloud/secretmanager/v1
`, googleapisDir)

	if err := os.WriteFile(filepath.Join(tempDir, config.LibrarianYAML), []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// We expect this to fail because there's no actual .srcjar to unzip,
	// but it SHOULD pass the "language does not support generation" check.
	err := Run(t.Context(), "librarian", "generate", "secretmanager")

	if err == nil {
		// If it somehow succeeded without any output, that's fine for this test.
		return
	}

	if errors.Is(err, errUnsupportedLanguage) {
		t.Errorf("expected Java to be supported, but got: %v", err)
	}
}

func TestGenerate_Cpp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	googleapisDir := filepath.Join(tempDir, "googleapis")
	protoDir := filepath.Join(googleapisDir, "google/cloud/secretmanager/v1")
	if err := os.MkdirAll(protoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(protoDir, "service.proto"), []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}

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
		},
	}
	descBytes, err := proto.Marshal(descSet)
	if err != nil {
		t.Fatal(err)
	}
	descFile := filepath.Join(tempDir, "descriptors.pb")
	if err := os.WriteFile(descFile, descBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	binDir := t.TempDir()
	fakeProtoc := `#!/bin/sh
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
	testhelper.WriteExecutable(t, filepath.Join(binDir, "protoc"), fakeProtoc)
	testhelper.WriteExecutable(t, filepath.Join(binDir, "clang-format"), "#!/bin/sh\nexit 0\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	// Seed a stale generated file and a hand-written file to verify cpp.Clean behavior.
	productDir := filepath.Join(tempDir, "google/cloud/secretmanager/v1")
	if err := os.MkdirAll(productDir, 0o755); err != nil {
		t.Fatal(err)
	}
	staleFile := filepath.Join(productDir, "stale_client.h")
	handwrittenFile := filepath.Join(productDir, "handwritten.h")
	if err := os.WriteFile(staleFile, []byte("// Generated by the Codegen C++ plugin.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(handwrittenFile, []byte("// Hand-written header.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Language: config.LanguageCpp,
		Sources: &config.Sources{
			Googleapis: &config.Source{Dir: googleapisDir},
		},
		Libraries: []*config.Library{
			{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
							ProductPath:          "google/cloud/secretmanager/v1",
							CopyrightYear:        "2021",
							RetryableStatusCodes: []string{"kUnavailable"},
						},
					},
				},
			},
		},
	}
	if err := yaml.Write(filepath.Join(tempDir, config.LibrarianYAML), cfg); err != nil {
		t.Fatal(err)
	}

	if err := Run(t.Context(), "librarian", "generate", "secretmanager"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(staleFile); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected stale file to be removed, stat err = %v", err)
	}
	if _, err := os.Stat(handwrittenFile); err != nil {
		t.Errorf("expected handwritten file to be preserved, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(productDir, "secret_manager_client.h")); err != nil {
		t.Errorf("expected generated client header, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(tempDir, "google/cloud/secretmanager/doc/options.dox")); err != nil {
		t.Errorf("expected generated doc/options.dox, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(tempDir, "ci/etc/expected_install_directories")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("single-library generate unexpectedly wrote expected_install_directories, stat err = %v", err)
	}

	// Verify cpp.Preflight runs before cpp.Clean: failing scaffold Bazel
	// resolution preserves stale_client.h instead of deleting it first.
	if err := os.WriteFile(staleFile, []byte("// Generated by the Codegen C++ plugin.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg.Libraries[0].Cpp.GenerateScaffold = new(true)
	if err := yaml.Write(filepath.Join(tempDir, config.LibrarianYAML), cfg); err != nil {
		t.Fatal(err)
	}
	preflightErr := Run(t.Context(), "librarian", "generate", "secretmanager")
	if !errors.Is(preflightErr, cpp.ErrMissingBazelTarget) {
		t.Fatalf("expected ErrMissingBazelTarget from preflight, got %v", preflightErr)
	}
	if _, err := os.Stat(staleFile); err != nil {
		t.Errorf("expected stale file to remain untouched when preflight fails, stat err = %v", err)
	}
}

func TestGenerate_CppPostGenerate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}

	for _, test := range []struct {
		name                     string
		args                     []string
		updateInstallDirectories bool
		wantInstallDirs          bool
	}{
		{
			name:                     "all flag with update_install_directories writes file",
			args:                     []string{"librarian", "generate", "--all"},
			updateInstallDirectories: true,
			wantInstallDirs:          true,
		},
		{
			name:                     "single library with update_install_directories writes file",
			args:                     []string{"librarian", "generate", "secretmanager"},
			updateInstallDirectories: true,
			wantInstallDirs:          true,
		},
		{
			name:                     "all flag without update_install_directories skips file",
			args:                     []string{"librarian", "generate", "--all"},
			updateInstallDirectories: false,
			wantInstallDirs:          false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)

			googleapisDir := filepath.Join(tempDir, "googleapis")
			protoDir := filepath.Join(googleapisDir, "google/cloud/secretmanager/v1")
			if err := os.MkdirAll(protoDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(protoDir, "service.proto"), []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
				t.Fatal(err)
			}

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
				},
			}
			descBytes, err := proto.Marshal(descSet)
			if err != nil {
				t.Fatal(err)
			}
			descFile := filepath.Join(tempDir, "descriptors.pb")
			if err := os.WriteFile(descFile, descBytes, 0o644); err != nil {
				t.Fatal(err)
			}

			binDir := t.TempDir()
			fakeProtoc := `#!/bin/sh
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
			testhelper.WriteExecutable(t, filepath.Join(binDir, "protoc"), fakeProtoc)
			testhelper.WriteExecutable(t, filepath.Join(binDir, "clang-format"), "#!/bin/sh\nexit 0\n")
			t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

			cfg := &config.Config{
				Language: config.LanguageCpp,
				Default: &config.Default{
					Cpp: &config.CppDefault{
						UpdateInstallDirectories: test.updateInstallDirectories,
					},
				},
				Sources: &config.Sources{
					Googleapis: &config.Source{Dir: googleapisDir},
				},
				Libraries: []*config.Library{
					{
						Name:   "secretmanager",
						Output: "google/cloud/secretmanager",
						Cpp: &config.CppLibrary{
							Services: []*config.CppService{
								{
									ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
									ProductPath:          "google/cloud/secretmanager/v1",
									CopyrightYear:        "2021",
									RetryableStatusCodes: []string{"kUnavailable"},
								},
							},
						},
					},
				},
			}
			if !test.updateInstallDirectories {
				cfg.Libraries[0].Cpp.GenerateScaffold = new(true)
				cfg.Libraries[0].Cpp.BazelDeps = []string{"@googleapis//google/cloud/secretmanager/v1:secretmanager_cc_grpc"}
				if err := os.MkdirAll(filepath.Join(tempDir, "cmake"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(tempDir, "cmake/GoogleCloudCppFeatures.cmake"), []byte("set(GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES # cmake-format: sort\n)\nset(GOOGLE_CLOUD_CPP_GA_LIBRARIES\n    # cmake-format: sort\n    \"accessapproval\")\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(tempDir, "libraries.bzl"), []byte("GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES = [\n]\nGOOGLE_CLOUD_CPP_GA_LIBRARIES = [\n    \"accessapproval\",\n]\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := yaml.Write(filepath.Join(tempDir, config.LibrarianYAML), cfg); err != nil {
				t.Fatal(err)
			}

			if err := Run(t.Context(), test.args...); err != nil {
				t.Fatal(err)
			}

			if !test.updateInstallDirectories {
				gotBzl, err := os.ReadFile(filepath.Join(tempDir, "libraries.bzl"))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(gotBzl), "\"secretmanager\",") {
					t.Errorf("expected UpdateFeatureLists to add secretmanager even when UpdateInstallDirectories is false:\n%s", string(gotBzl))
				}
			}

			installPath := filepath.Join(tempDir, "ci/etc/expected_install_directories")
			got, err := os.ReadFile(installPath)
			if !test.wantInstallDirs {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no expected_install_directories, err = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected expected_install_directories to be written: %v", err)
			}
			want := `.
./include
./include/google
./include/google/cloud
./include/google/cloud/secretmanager
./include/google/cloud/secretmanager/v1
./include/google/cloud/secretmanager/v1/internal
./include/google/cloud/secretmanager/v1/mocks
./lib64
./lib64/cmake
./lib64/cmake/google_cloud_cpp_secretmanager
./lib64/cmake/google_cloud_cpp_secretmanager_mocks
`
			if diff := cmp.Diff(want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// createGoogleapisServiceConfigs creates a mock googleapis directory structure
// with service config files for testing purposes.
// The configs map keys are api paths (e.g., "google/cloud/speech/v1")
// and values are the service config filenames (e.g., "speech_v1.yaml").
func createGoogleapisServiceConfigs(t *testing.T, tempDir string, configs map[string]string) string {
	t.Helper()
	googleapisDir := filepath.Join(tempDir, "googleapis")

	for apiPath, filename := range configs {
		dir := filepath.Join(googleapisDir, apiPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filename), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return googleapisDir
}

func TestDefaultOutput(t *testing.T) {
	for _, test := range []struct {
		name       string
		language   string
		libName    string
		api        string
		defaultOut string
		want       string
	}{
		{
			name:       "cpp",
			language:   config.LanguageCpp,
			libName:    "secretmanager",
			defaultOut: "google/cloud",
			want:       "google/cloud/secretmanager",
		},
		{
			name:       "dart",
			language:   config.LanguageDart,
			libName:    "google-cloud-secretmanager-v1",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "packages",
			want:       "packages/google-cloud-secretmanager-v1",
		},
		{
			name:       "go",
			language:   config.LanguageGo,
			libName:    "secretmanager",
			defaultOut: "path/to/repo",
			want:       "path/to/repo/secretmanager",
		},
		{
			name:       "rust",
			language:   config.LanguageRust,
			libName:    "google-cloud-secretmanager-v1",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "generated",
			want:       "generated/cloud/secretmanager/v1",
		},
		{
			name:       "python",
			language:   config.LanguagePython,
			libName:    "google-cloud-secretmanager-v1",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "packages",
			want:       "packages/google-cloud-secretmanager-v1",
		},
		{
			name:       "nodejs",
			language:   config.LanguageNodejs,
			libName:    "google-cloud-secretmanager",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "packages",
			want:       "packages/google-cloud-secretmanager",
		},
		{
			name:       "ruby",
			language:   config.LanguageRuby,
			libName:    "google-cloud-secret_manager-v1",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "",
			want:       "google-cloud-secret_manager-v1",
		},
		{
			name:       "unknown language",
			language:   config.LanguageUnknown,
			libName:    "google-cloud-secretmanager-v1",
			api:        "google/cloud/secretmanager/v1",
			defaultOut: "output",
			want:       "output",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := defaultOutput(test.language, test.libName, test.api, test.defaultOut)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
