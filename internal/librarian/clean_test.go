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
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestCleanOutput(t *testing.T) {
	for _, test := range []struct {
		name    string
		files   []string
		keep    []string
		want    []string
		wantErr bool
	}{
		{
			name:  "removes all except keep list",
			files: []string{"Cargo.toml", "README.md", "src/lib.rs"},
			keep:  []string{"Cargo.toml"},
			want:  []string{"Cargo.toml"},
		},
		{
			name:    "empty directory with keep list",
			files:   []string{},
			keep:    []string{"Cargo.toml"},
			wantErr: true,
		},
		{
			name:  "only kept file",
			files: []string{"Cargo.toml"},
			keep:  []string{"Cargo.toml"},
			want:  []string{"Cargo.toml"},
		},
		{
			name:    "keep file not found",
			files:   []string{"README.md", "src/lib.rs"},
			keep:    []string{"Cargo.toml"},
			wantErr: true,
		},
		{
			name:  "keep multiple files",
			files: []string{"Cargo.toml", "README.md", "src/lib.rs"},
			keep:  []string{"Cargo.toml", "README.md"},
			want:  []string{"Cargo.toml", "README.md"},
		},
		{
			name:  "empty keep list",
			files: []string{"Cargo.toml", "README.md"},
			keep:  []string{},
			want:  []string{},
		},
		{
			name:  "keep nested files",
			files: []string{"Cargo.toml", "README.md", "src/lib.rs", "src/operation.rs", "src/endpoint.rs"},
			keep:  []string{"src/operation.rs", "src/endpoint.rs"},
			want:  []string{"src/endpoint.rs", "src/operation.rs"},
		},
		{
			// While it would definitely be odd to use "./" here, the
			// most common case for canonicalizing is for Windows where
			// the directory separator is a backslash. This test ensures
			// the logic is tested even on Unix.
			name:  "keep entries are canonicalized",
			files: []string{"Cargo.toml", "README.md", "src/lib.rs"},
			keep:  []string{"./Cargo.toml"},
			want:  []string{"Cargo.toml"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range test.files {
				path := filepath.Join(dir, f)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("test"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err := checkAndClean(dir, test.keep)
			if test.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range test.files {
				if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
					got = append(got, f)
				}
			}
			slices.Sort(got)
			slices.Sort(test.want)
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

// checkAndClean() needs to work when adding a library. In that case the
// destination does not exist.
func TestCheckAndCleanMissingDirectory(t *testing.T) {
	for _, test := range []struct {
		name string
		keep []string
	}{
		{
			name: "no keep files",
			keep: []string{},
		},
		{
			name: "with keep files",
			keep: []string{"README.md", "src/something-else-to-keep.md"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "does-not-exist")
			if err := checkAndClean(path, test.keep); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCleanLibraries_SkipClean(t *testing.T) {
	type libSetup struct {
		name      string
		skipClean bool
		keep      []string
		files     []string
		wantFiles []string
	}
	for _, test := range []struct {
		name     string
		language string
		libs     []libSetup
	}{
		{
			name:     "default skip_clean false deletes unkept files",
			language: config.LanguageSwift,
			libs: []libSetup{
				{
					name:      "lib1",
					skipClean: false,
					keep:      []string{"KEEP.md"},
					files:     []string{"KEEP.md", "generated.swift", "nested/file.swift"},
					wantFiles: []string{"KEEP.md"},
				},
			},
		},
		{
			name:     "skip_clean true preserves all destination files",
			language: config.LanguageSwift,
			libs: []libSetup{
				{
					name:      "lib1",
					skipClean: true,
					files:     []string{"existing.proto", "nested/common_000.proto"},
					wantFiles: []string{"existing.proto", "nested/common_000.proto"},
				},
			},
		},
		{
			name:     "skip_clean true skips keep file existence check",
			language: config.LanguageSwift,
			libs: []libSetup{
				{
					name:      "lib1",
					skipClean: true,
					keep:      []string{"missing.md"},
					files:     []string{"existing.proto"},
					wantFiles: []string{"existing.proto"},
				},
			},
		},
		{
			name:     "fake language default skip_clean false deletes README",
			language: config.LanguageFake,
			libs: []libSetup{
				{
					name:      "lib1",
					skipClean: false,
					files:     []string{"README.md", "other.txt"},
					wantFiles: []string{"other.txt"},
				},
			},
		},
		{
			name:     "fake language skip_clean true preserves README",
			language: config.LanguageFake,
			libs: []libSetup{
				{
					name:      "lib1",
					skipClean: true,
					files:     []string{"README.md", "other.txt"},
					wantFiles: []string{"README.md", "other.txt"},
				},
			},
		},
		{
			name:     "mixed batch applies skip_clean per library",
			language: config.LanguageSwift,
			libs: []libSetup{
				{
					name:      "preserved",
					skipClean: true,
					files:     []string{"a.proto", "sub/b.proto"},
					wantFiles: []string{"a.proto", "sub/b.proto"},
				},
				{
					name:      "cleaned",
					skipClean: false,
					keep:      []string{"keep.txt"},
					files:     []string{"keep.txt", "delete.txt"},
					wantFiles: []string{"keep.txt"},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			var libs []*config.Library
			dirs := make(map[string]string)
			for _, setup := range test.libs {
				outDir := filepath.Join(root, setup.name)
				dirs[setup.name] = outDir
				for _, f := range setup.files {
					path := filepath.Join(outDir, f)
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte("existing"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				libs = append(libs, &config.Library{
					Name:      setup.name,
					Output:    outDir,
					Keep:      setup.keep,
					SkipClean: setup.skipClean,
				})
			}

			if err := cleanLibraries(test.language, libs); err != nil {
				t.Fatalf("cleanLibraries() error = %v", err)
			}

			for _, setup := range test.libs {
				outDir := dirs[setup.name]
				var got []string
				for _, f := range setup.files {
					if _, err := os.Stat(filepath.Join(outDir, f)); err == nil {
						got = append(got, f)
					}
				}
				slices.Sort(got)
				want := slices.Clone(setup.wantFiles)
				slices.Sort(want)
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("library %q files mismatch (-want +got):\n%s", setup.name, diff)
				}
			}
		})
	}
}
