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
	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/testhelper"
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

func TestGenerate_OffboardedNonTombstone(t *testing.T) {
	const existingSentinel = "keep-untouched"
	googleapisDir := createGoogleapisServiceConfigs(t, t.TempDir(), map[string]string{
		"google/cloud/speech/v1": "speech_v1.yaml",
	})
	activeSources := &config.Sources{Googleapis: &config.Source{Dir: googleapisDir}}

	for _, test := range []struct {
		name           string
		args           []string
		sources        *config.Sources
		libraries      []*config.Library
		seedFiles      map[string]string
		wantGenerated  []string
		wantUntouched  map[string]string
		wantNotCreated []string
	}{
		{
			name:    "all skips offboarded and generates active",
			args:    []string{"librarian", "generate", "--all"},
			sources: activeSources,
			libraries: []*config.Library{
				{Name: "active-lib", Output: "active", APIs: []*config.API{{Path: "google/cloud/speech/v1"}}},
				{Name: "old-lib", Output: "old", Offboarded: true},
			},
			seedFiles:     map[string]string{"old/README.md": existingSentinel},
			wantGenerated: []string{"active"},
			wantUntouched: map[string]string{"old/README.md": existingSentinel},
		},
		{
			name: "all succeeds cleanly when every library is offboarded without sources",
			args: []string{"librarian", "generate", "--all"},
			libraries: []*config.Library{
				{Name: "old-one", Output: "old1", Offboarded: true},
				{Name: "old-two", Output: "old2", Offboarded: true},
			},
			seedFiles:     map[string]string{"old1/README.md": existingSentinel},
			wantUntouched: map[string]string{"old1/README.md": existingSentinel},
		},
		{
			name:    "all generates active base and skips offboarded preview",
			args:    []string{"librarian", "generate", "--all"},
			sources: activeSources,
			libraries: []*config.Library{
				{
					Name:   "active-lib",
					Output: "active",
					APIs:   []*config.API{{Path: "google/cloud/speech/v1"}},
					Preview: &config.Library{
						Output:     "active-preview",
						Offboarded: true,
					},
				},
			},
			wantGenerated:  []string{"active"},
			wantNotCreated: []string{"active-preview/README.md"},
		},
		{
			name:    "all generates active base and skips skip_generate preview",
			args:    []string{"librarian", "generate", "--all"},
			sources: activeSources,
			libraries: []*config.Library{
				{
					Name:   "active-lib",
					Output: "active",
					APIs:   []*config.API{{Path: "google/cloud/speech/v1"}},
					Preview: &config.Library{
						Output:       "active-preview",
						SkipGenerate: true,
					},
				},
			},
			wantGenerated:  []string{"active"},
			wantNotCreated: []string{"active-preview/README.md"},
		},
		{
			name: "single offboarded library skips cleanly without sources",
			args: []string{"librarian", "generate", "old-lib"},
			libraries: []*config.Library{
				{Name: "old-lib", Output: "old", Offboarded: true},
			},
			seedFiles:     map[string]string{"old/README.md": existingSentinel},
			wantUntouched: map[string]string{"old/README.md": existingSentinel},
		},
		{
			name: "single preview variant with preview offboarded skips cleanly",
			args: []string{"librarian", "generate", "active-lib-preview"},
			libraries: []*config.Library{
				{
					Name:   "active-lib",
					Output: "active",
					Preview: &config.Library{
						Output:     "active-preview",
						Offboarded: true,
					},
				},
			},
			seedFiles:     map[string]string{"active-preview/README.md": existingSentinel},
			wantUntouched: map[string]string{"active-preview/README.md": existingSentinel},
		},
		{
			name: "single preview variant with base offboarded skips cleanly",
			args: []string{"librarian", "generate", "old-lib-preview"},
			libraries: []*config.Library{
				{
					Name:       "old-lib",
					Output:     "old",
					Offboarded: true,
					Preview: &config.Library{
						Output: "old-preview",
					},
				},
			},
			seedFiles:     map[string]string{"old-preview/README.md": existingSentinel},
			wantUntouched: map[string]string{"old-preview/README.md": existingSentinel},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			seedFiles(t, tempDir, test.seedFiles)
			cfg := &config.Config{
				Language:  config.LanguageFake,
				Sources:   test.sources,
				Libraries: test.libraries,
			}
			if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
				t.Fatal(err)
			}

			if err := Run(t.Context(), test.args...); err != nil {
				t.Fatal(err)
			}
			for _, dir := range test.wantGenerated {
				if _, err := os.Stat(filepath.Join(tempDir, dir, "README.md")); err != nil {
					t.Errorf("expected generated README.md in %q: %v", dir, err)
				}
			}
			if len(test.wantUntouched) > 0 {
				gotUntouched := make(map[string]string, len(test.wantUntouched))
				for rel := range test.wantUntouched {
					gotUntouched[rel] = testhelper.ReadFile(t, tempDir, rel)
				}
				if diff := cmp.Diff(test.wantUntouched, gotUntouched); diff != "" {
					t.Errorf("mismatch (-want +got):\n%s", diff)
				}
			}
			for _, rel := range test.wantNotCreated {
				testhelper.CheckFileNotExist(t, tempDir, rel)
			}
		})
	}
}

func TestGenerate_OffboardedNonTombstone_Error(t *testing.T) {
	for _, test := range []struct {
		name      string
		args      []string
		libraries []*config.Library
		wantErr   error
	}{
		{
			name: "all preserves skip_generate error when non-offboarded library has skip_generate",
			args: []string{"librarian", "generate", "--all"},
			libraries: []*config.Library{
				{Name: "old-lib", Output: "old", Offboarded: true},
				{Name: "skipped-lib", Output: "skipped", SkipGenerate: true},
			},
			wantErr: errAllSkipGenerate,
		},
		{
			name: "all preserves skip_generate error when offboarded library also has skip_generate",
			args: []string{"librarian", "generate", "--all"},
			libraries: []*config.Library{
				{Name: "old-lib", Output: "old", Offboarded: true, SkipGenerate: true},
			},
			wantErr: errAllSkipGenerate,
		},
		{
			name: "single offboarded library with skip_generate returns errSkipGenerate",
			args: []string{"librarian", "generate", "old-lib"},
			libraries: []*config.Library{
				{Name: "old-lib", Output: "old", Offboarded: true, SkipGenerate: true},
			},
			wantErr: errSkipGenerate,
		},
		{
			name: "single preview variant skip_generate takes precedence over offboarded",
			args: []string{"librarian", "generate", "old-lib-preview"},
			libraries: []*config.Library{
				{
					Name:   "old-lib",
					Output: "old",
					Preview: &config.Library{
						Output:       "old-preview",
						Offboarded:   true,
						SkipGenerate: true,
					},
				},
			},
			wantErr: errSkipGenerate,
		},
		{
			name: "single preview variant inherits parent skip_generate",
			args: []string{"librarian", "generate", "old-lib-preview"},
			libraries: []*config.Library{
				{
					Name:         "old-lib",
					Output:       "old",
					SkipGenerate: true,
					Preview: &config.Library{
						Output: "old-preview",
					},
				},
			},
			wantErr: errSkipGenerate,
		},
		{
			name: "single preview variant parent skip_generate takes precedence over offboarded",
			args: []string{"librarian", "generate", "old-lib-preview"},
			libraries: []*config.Library{
				{
					Name:         "old-lib",
					Output:       "old",
					SkipGenerate: true,
					Offboarded:   true,
					Preview: &config.Library{
						Output: "old-preview",
					},
				},
			},
			wantErr: errSkipGenerate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			t.Chdir(tempDir)
			cfg := &config.Config{
				Language:  config.LanguageFake,
				Libraries: test.libraries,
			}
			if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
				t.Fatal(err)
			}

			gotErr := Run(t.Context(), test.args...)
			if !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("Run() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestGenerate_OffboardedRust(t *testing.T) {
	googleapisDir, err := filepath.Abs("../testdata/googleapis")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("all offboarded generates tombstone without sources and cleans empty subdirs", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)
		stubExecutables(t, "cargo", "taplo")

		outDir := filepath.Join("src", "generated", "cloud", "beyondcorp", "appconnections", "v1")
		seedFiles(t, outDir, map[string]string{
			"Cargo.toml":          "old cargo",
			"README.md":           "old readme",
			".repo-metadata.json": "{}",
			"src/lib.rs":          "pub struct OldClient;",
			"src/client.rs":       "pub struct Client;",
			"src/model/types.rs":  "pub struct Foo;",
			"src/stub/dynamic.rs": "pub trait Stub {}",
		})
		cfg := &config.Config{
			Language: config.LanguageRust,
			Default:  &config.Default{Output: "src/generated"},
			Libraries: []*config.Library{
				{
					Name:          "google-cloud-beyondcorp-appconnections-v1",
					Version:       "1.16.0",
					CopyrightYear: "2025",
					Offboarded:    true,
				},
			},
		}
		if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
			t.Fatal(err)
		}

		if err := Run(t.Context(), "librarian", "generate", "--all"); err != nil {
			t.Fatal(err)
		}

		for _, removed := range []string{
			".repo-metadata.json",
			"src/client.rs",
			"src/model",
			"src/stub",
		} {
			testhelper.CheckFileNotExist(t, outDir, removed)
		}
		cargoContent := testhelper.ReadFile(t, outDir, "Cargo.toml")
		testhelper.CheckContains(t, "Cargo.toml", cargoContent,
			`name                   = "google-cloud-beyondcorp-appconnections-v1"`,
			`version                = "1.16.0"`,
			`(Decommissioned)`,
		)
		testhelper.CheckNotContains(t, "Cargo.toml", cargoContent, "[dependencies]")
		if _, err := os.Stat(filepath.Join(outDir, "README.md")); err != nil {
			t.Errorf("expected README.md: %v", err)
		}
		if _, err := os.Stat(filepath.Join(outDir, "src", "lib.rs")); err != nil {
			t.Errorf("expected src/lib.rs: %v", err)
		}
		docIndex := testhelper.ReadFile(t, "src", "generated", "_libraries.json")
		if diff := cmp.Diff("{}\n", docIndex); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("single offboarded library updates doc index excluding offboarded and keeping active", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)
		stubExecutables(t, "cargo", "taplo")

		cfg := &config.Config{
			Language: config.LanguageRust,
			Sources: &config.Sources{
				Googleapis: &config.Source{Dir: googleapisDir},
			},
			Default: &config.Default{Output: "src/generated"},
			Libraries: []*config.Library{
				{
					Name:          "google-cloud-beyondcorp-appconnections-v1",
					Version:       "1.16.0",
					CopyrightYear: "2025",
					Offboarded:    true,
				},
				{
					Name:          "google-cloud-secretmanager-v1",
					Version:       "1.0.0",
					CopyrightYear: "2025",
				},
			},
		}
		if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
			t.Fatal(err)
		}

		if err := Run(t.Context(), "librarian", "generate", "google-cloud-beyondcorp-appconnections-v1"); err != nil {
			t.Fatal(err)
		}

		docIndex := testhelper.ReadFile(t, "src", "generated", "_libraries.json")
		testhelper.CheckNotContains(t, "_libraries.json", docIndex, "google-cloud-beyondcorp-appconnections-v1")
		testhelper.CheckContains(t, "_libraries.json", docIndex, "google-cloud-secretmanager-v1")
	})

	t.Run("skip_generate takes precedence over offboarded in rust", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)
		cfg := &config.Config{
			Language: config.LanguageRust,
			Libraries: []*config.Library{
				{
					Name:         "google-cloud-beyondcorp-appconnections-v1",
					Offboarded:   true,
					SkipGenerate: true,
				},
			},
		}
		if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
			t.Fatal(err)
		}
		gotErr := Run(t.Context(), "librarian", "generate", "google-cloud-beyondcorp-appconnections-v1")
		if !errors.Is(gotErr, errSkipGenerate) {
			t.Fatalf("Run() error = %v, want %v", gotErr, errSkipGenerate)
		}
	})

	t.Run("missing googleapis source errors when active library requires doc index", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)
		cfg := &config.Config{
			Language: config.LanguageRust,
			Default:  &config.Default{Output: "src/generated"},
			Libraries: []*config.Library{
				{Name: "google-cloud-beyondcorp-appconnections-v1", Offboarded: true},
				{Name: "google-cloud-secretmanager-v1"},
			},
		}
		if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
			t.Fatal(err)
		}
		gotErr := Run(t.Context(), "librarian", "generate", "google-cloud-beyondcorp-appconnections-v1")
		if !errors.Is(gotErr, ErrMissingGoogleapisSource) {
			t.Fatalf("Run() error = %v, want %v", gotErr, ErrMissingGoogleapisSource)
		}
	})

	t.Run("all tombstones both offboarded stable and offboarded preview without protos", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)
		stubExecutables(t, "cargo", "taplo")

		stableOut := filepath.Join("src", "generated", "cloud", "beyondcorp", "appconnections", "v1")
		previewOut := filepath.Join("src", "generated", "preview", "cloud", "beyondcorp", "appconnections", "v1")
		seedFiles(t, stableOut, map[string]string{"src/client.rs": "// old stable"})
		seedFiles(t, previewOut, map[string]string{"src/client.rs": "// old preview"})

		cfg := &config.Config{
			Language: config.LanguageRust,
			Default:  &config.Default{Output: "src/generated"},
			Libraries: []*config.Library{
				{
					Name:          "google-cloud-beyondcorp-appconnections-v1",
					Version:       "1.16.0",
					CopyrightYear: "2025",
					Offboarded:    true,
					Preview: &config.Library{
						Version:    "1.17.0-preview.1",
						Output:     previewOut,
						Offboarded: true,
					},
				},
			},
		}
		if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
			t.Fatal(err)
		}

		if err := Run(t.Context(), "librarian", "generate", "--all"); err != nil {
			t.Fatal(err)
		}

		for _, dir := range []string{stableOut, previewOut} {
			testhelper.CheckFileNotExist(t, dir, "src", "client.rs")
			for _, f := range []string{"Cargo.toml", "README.md", filepath.Join("src", "lib.rs")} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Errorf("expected tombstone file %q in %q: %v", f, dir, err)
				}
			}
		}
	})
}

func TestGenerate_OffboardedSwift(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	stubExecutables(t, "swift-format")

	outDir := filepath.Join("generated", "swift-google-cloud-beyondcorp-appconnections-v1")
	seedFiles(t, outDir, map[string]string{
		"Package.swift":        "// old package",
		".spi.yml":             "old spi",
		"README.md":            "old readme",
		".repo-metadata.json":  "{}",
		"Snippets/Quick.swift": "// old snippet",
		"Tests/OldTests.swift": "// old test",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/Clients.swift":                "// old clients",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/version/PackageVersion.swift": "// legacy version",
	})
	cfg := &config.Config{
		Language: config.LanguageSwift,
		Default:  &config.Default{Output: "generated"},
		Libraries: []*config.Library{
			{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
				},
			},
		},
	}
	if err := yaml.Write(config.LibrarianYAML, cfg); err != nil {
		t.Fatal(err)
	}

	if err := Run(t.Context(), "librarian", "generate", "--all"); err != nil {
		t.Fatal(err)
	}

	for _, removed := range []string{
		".repo-metadata.json",
		"Snippets",
		"Tests",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/Clients.swift",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/version",
	} {
		testhelper.CheckFileNotExist(t, outDir, removed)
	}
	for _, wantFile := range []string{
		".spi.yml",
		"Package.swift",
		"README.md",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/GoogleCloudBeyondCorpAppConnectionsV1.docc/Index.md",
		"Sources/GoogleCloudBeyondCorpAppConnectionsV1/PackageVersion.swift",
	} {
		if _, err := os.Stat(filepath.Join(outDir, wantFile)); err != nil {
			t.Errorf("expected tombstone file %q: %v", wantFile, err)
		}
	}
	pkgVersion := testhelper.ReadFile(t, outDir, "Sources", "GoogleCloudBeyondCorpAppConnectionsV1", "PackageVersion.swift")
	testhelper.CheckContains(t, "PackageVersion.swift", pkgVersion, `static let version: Swift.String = "0.7.0"`)
	docIndex := testhelper.ReadFile(t, "generated", "_libraries.json")
	if diff := cmp.Diff("{}\n", docIndex); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestSupportsTombstone(t *testing.T) {
	for _, test := range []struct {
		language string
		want     bool
	}{
		{config.LanguageRust, true},
		{config.LanguageSwift, true},
		{config.LanguageDart, false},
		{config.LanguageDotnet, false},
		{config.LanguageFake, false},
		{config.LanguageGo, false},
		{config.LanguageJava, false},
		{config.LanguageNodejs, false},
		{config.LanguagePhp, false},
		{config.LanguagePython, false},
		{config.LanguageRuby, false},
	} {
		t.Run(test.language, func(t *testing.T) {
			if got := supportsTombstone(test.language); got != test.want {
				t.Errorf("supportsTombstone(%q) = %v, want %v", test.language, got, test.want)
			}
		})
	}
}

func seedFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func stubExecutables(t *testing.T, names ...string) {
	t.Helper()
	binDir := t.TempDir()
	for _, name := range names {
		testhelper.WriteExecutable(t, filepath.Join(binDir, name), "#!/bin/sh\nexit 0\n")
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
