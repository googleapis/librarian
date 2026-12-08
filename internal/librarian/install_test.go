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
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/testhelper"
	"github.com/googleapis/librarian/internal/yaml"
)

func TestInstallCommand_WithLanguage(t *testing.T) {
	for _, lang := range []string{"dart", "fake", "rust", "swift"} {
		t.Run(lang, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := Run(t.Context(), "librarian", "install", lang); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestInstallCommand_FromConfig(t *testing.T) {
	for _, lang := range []string{config.LanguageDart, config.LanguageFake, config.LanguageRust, config.LanguageSwift} {
		t.Run(lang, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			cfg := &config.Config{
				Language: lang,
			}
			if err := yaml.Write(filepath.Join(tmpDir, config.LibrarianYAML), cfg); err != nil {
				t.Fatal(err)
			}
			if err := Run(t.Context(), "librarian", "install"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestInstallCommand_Cpp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	bin := t.TempDir()
	testhelper.WriteExecutable(t, filepath.Join(bin, "clang-format"), "#!/bin/sh\necho 'clang-format version 19.1.0'\n")
	t.Setenv("PATH", bin)

	t.Run("with language argument", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := Run(t.Context(), "librarian", "install", config.LanguageCpp); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("from config", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)
		cfg := &config.Config{Language: config.LanguageCpp}
		if err := yaml.Write(filepath.Join(tmpDir, config.LibrarianYAML), cfg); err != nil {
			t.Fatal(err)
		}
		if err := Run(t.Context(), "librarian", "install"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestGenerate(t *testing.T) {
	const (
		libraryName = "test-library"
		outputDir   = "output"
	)
	library := &config.Library{
		Name:   libraryName,
		Output: outputDir,
	}
	cfg := &config.Config{
		Language: config.LanguageFake,
	}

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	if err := generateLibraries(t.Context(), cfg, []*config.Library{library}, nil); err != nil {
		t.Fatal(err)
	}

	readmePath := filepath.Join(outputDir, "README.md")
	content, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	want := "# test-library\n\nGenerated library\n\n---\nFormatted\n"
	if diff := cmp.Diff(want, string(content)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCleanLibraries(t *testing.T) {
	const (
		libraryName = "test-library"
		outputDir   = "output"
	)
	library := &config.Library{
		Name:   libraryName,
		Output: outputDir,
	}
	cfg := &config.Config{
		Language: config.LanguageFake,
	}

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	if err := generateLibraries(t.Context(), cfg, []*config.Library{library}, nil); err != nil {
		t.Fatal(err)
	}

	if err := cleanLibraries(cfg.Language, []*config.Library{library}); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(library.Output, "README.md"))
	wantErr := fs.ErrNotExist
	if !errors.Is(err, wantErr) {
		t.Errorf("after cleaning, checking for README.md error = %v, wantErr %v", err, wantErr)
	}
}

func TestFakeClean_Error(t *testing.T) {
	const (
		libraryName = "test-library"
		outputDir   = "output"
	)
	library := &config.Library{
		Name:   libraryName,
		Output: outputDir,
	}
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	if err := os.MkdirAll(library.Output, 0o755); err != nil {
		t.Fatal(err)
	}
	err := fakeClean(library)
	wantErr := fs.ErrNotExist
	if !errors.Is(err, wantErr) {
		t.Errorf("fakeClean(), error = %v, wantErr %v", err, wantErr)
	}
}
