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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/yaml"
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

func TestGenerateSkipClean(t *testing.T) {
	baseTempDir := t.TempDir()
	googleapisDir := createGoogleapisServiceConfigs(t, baseTempDir, map[string]string{
		"google/cloud/speech/v1": "speech_v1.yaml",
	})

	for _, test := range []struct {
		name      string
		config    string
		args      []string
		outputDir string
		wantErr   error
	}{
		{
			name: "default skip_clean false runs clean before generate",
			config: fmt.Sprintf(`language: fake
version: v0.1.0
sources:
  googleapis:
    dir: %s
libraries:
  - name: library-one
    output: output1
    apis:
      - path: google/cloud/speech/v1
`, googleapisDir),
			args:      []string{"librarian", "generate", "library-one"},
			outputDir: "output1",
			// fakeClean attempts to remove README.md when output1 exists;
			// failing with fs.ErrNotExist proves cleaning ran by default.
			wantErr: fs.ErrNotExist,
		},
		{
			name: "skip_clean true preserves destination files before generate",
			config: fmt.Sprintf(`language: fake
version: v0.1.0
sources:
  googleapis:
    dir: %s
libraries:
  - name: library-one
    output: output1
    skip_clean: true
    apis:
      - path: google/cloud/speech/v1
`, googleapisDir),
			args:      []string{"librarian", "generate", "library-one"},
			outputDir: "output1",
		},
		{
			name: "skip_clean true on preview skips clean for preview output",
			config: fmt.Sprintf(`language: fake
version: v0.1.0
sources:
  googleapis:
    dir: %s
libraries:
  - name: library-one
    output: output1
    apis:
      - path: google/cloud/speech/v1
    preview:
      output: output1-preview
      skip_clean: true
`, googleapisDir),
			args:      []string{"librarian", "generate", "library-one-preview"},
			outputDir: "output1-preview",
		},
		{
			name: "skip_clean true inherited by preview skips clean",
			config: fmt.Sprintf(`language: fake
version: v0.1.0
sources:
  googleapis:
    dir: %s
libraries:
  - name: library-one
    output: output1
    skip_clean: true
    apis:
      - path: google/cloud/speech/v1
    preview:
      output: output1-preview
`, googleapisDir),
			args:      []string{"librarian", "generate", "library-one-preview"},
			outputDir: "output1-preview",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			if err := os.WriteFile(filepath.Join(tempDir, config.LibrarianYAML), []byte(test.config), 0o644); err != nil {
				t.Fatal(err)
			}

			outDir := filepath.Join(tempDir, test.outputDir)
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				t.Fatal(err)
			}
			existingPath := filepath.Join(outDir, "existing.txt")
			if err := os.WriteFile(existingPath, []byte("keep me\n"), 0o644); err != nil {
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
				t.Fatalf("Run() error = %v", err)
			}

			gotExisting, err := os.ReadFile(existingPath)
			if err != nil {
				t.Fatalf("expected existing file to be preserved: %v", err)
			}
			if diff := cmp.Diff("keep me\n", string(gotExisting)); diff != "" {
				t.Errorf("existing file content mismatch (-want +got):\n%s", diff)
			}
			readmePath := filepath.Join(outDir, "README.md")
			if _, err := os.Stat(readmePath); err != nil {
				t.Errorf("expected README.md to be generated: %v", err)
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

func TestGenerate_Proto(t *testing.T) {
	tempDir := t.TempDir()
	protosDir := filepath.Join(tempDir, "protos")
	discoveryDir := filepath.Join(tempDir, "discovery")
	googleapisDir := filepath.Join(tempDir, "googleapis")
	binDir := filepath.Join(tempDir, "bin")
	for _, dir := range []string{protosDir, discoveryDir, googleapisDir, binDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// Fake clang-format no-op so this test runs hermetically without requiring
	// clang-format on PATH.
	fakeClangFormat := filepath.Join(binDir, "clang-format")
	if err := os.WriteFile(fakeClangFormat, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	discoveryJSON := `{
  "kind": "discovery#restDescription",
  "discoveryVersion": "v1",
  "id": "widget:v1",
  "name": "widget",
  "version": "v1",
  "revision": "20261106",
  "rootUrl": "https://widget.googleapis.com/",
  "servicePath": "widget/v1/",
  "schemas": {
    "Widget": {
      "id": "Widget",
      "type": "object",
      "properties": {
        "name": {"type": "string"}
      }
    }
  },
  "resources": {
    "widgets": {
      "methods": {
        "get": {
          "id": "widget.widgets.get",
          "path": "projects/{project}/widgets/{widget}",
          "httpMethod": "GET",
          "parameters": {
            "project": {"type": "string", "required": true, "location": "path"},
            "widget": {"type": "string", "required": true, "location": "path"}
          },
          "parameterOrder": ["project", "widget"],
          "response": {"$ref": "Widget"},
          "scopes": ["https://www.googleapis.com/auth/cloud-platform"]
        }
      }
    }
  }
}`
	if err := os.WriteFile(filepath.Join(discoveryDir, "widget_v1.json"), []byte(discoveryJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Place a hand-maintained file in protosDir to confirm skip_clean preserves it.
	keepFile := filepath.Join(protosDir, "google", "cloud", "widget", "BUILD.bazel")
	if err := os.MkdirAll(filepath.Dir(keepFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keepFile, []byte("# keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	configContent := fmt.Sprintf(`language: proto
sources:
  googleapis:
    dir: %s
  discovery:
    dir: %s
libraries:
  - name: widget
    output: .
    copyright_year: "2026"
    skip_clean: true
    specification_format: discovery
    roots:
      - discovery
      - googleapis
    apis:
      - path: widget_v1.json
    proto:
      discovery_document_url: file:///workspace/widget_v1.json
      export_output: ..
`, googleapisDir, discoveryDir)
	if err := os.WriteFile(filepath.Join(protosDir, config.LibrarianYAML), []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(protosDir)
	if err := Run(t.Context(), "librarian", "generate", "widget"); err != nil {
		t.Fatalf("Run(generate widget) error = %v", err)
	}

	for _, path := range []string{
		keepFile,
		filepath.Join(protosDir, "google", "cloud", "widget", "widgets", "v1", "widgets.proto"),
		filepath.Join(protosDir, "google", "cloud", "widget", "v1", "internal", "common_000.proto"),
		filepath.Join(tempDir, "google", "cloud", "widget", "widgets", "v1", "widgets_proto_export.h"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected file %q to exist: %v", path, err)
		}
	}
}

func TestCleanLibraries_Proto(t *testing.T) {
	for _, test := range []struct {
		name      string
		skipClean bool
		wantExist bool
	}{
		{
			name:      "default skip_clean false cleans output",
			skipClean: false,
			wantExist: false,
		},
		{
			name:      "skip_clean true preserves output",
			skipClean: true,
			wantExist: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			file := filepath.Join(outDir, "existing.proto")
			if err := os.WriteFile(file, []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			lib := &config.Library{
				Name:      "compute",
				Output:    outDir,
				SkipClean: test.skipClean,
			}
			if err := cleanLibraries(config.LanguageProto, []*config.Library{lib}); err != nil {
				t.Fatalf("cleanLibraries() error = %v", err)
			}
			_, err := os.Stat(file)
			if test.wantExist && err != nil {
				t.Errorf("expected %q to exist, got err = %v", file, err)
			}
			if !test.wantExist && !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("expected %q to be deleted, got err = %v", file, err)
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
			name:       "proto",
			language:   config.LanguageProto,
			libName:    "compute",
			defaultOut: "protos",
			want:       "protos/compute",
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
