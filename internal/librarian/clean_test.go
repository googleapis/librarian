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
	"path/filepath"
	"slices"
	"testing"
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

func TestCheckAndClean_PrunesEmptySubdirectories(t *testing.T) {
	for _, test := range []struct {
		name           string
		files          []string
		keep           []string
		trailingSlash  bool
		wantPresent    []string
		wantRemovedDir []string
	}{
		{
			name:           "prunes all empty subdirectories and preserves root",
			files:          []string{"Cargo.toml", ".repo-metadata.json", "src/lib.rs", "src/model/types.rs", "src/stub/nested/dynamic.rs"},
			keep:           nil,
			wantRemovedDir: []string{"src", "src/model", "src/stub", "src/stub/nested"},
		},
		{
			name:           "preserves ancestor directories of kept files and prunes empty siblings",
			files:          []string{"Cargo.toml", "src/keep.rs", "src/model/types.rs", "tests/integration/a.rs"},
			keep:           []string{"src/keep.rs"},
			wantPresent:    []string{"src", "src/keep.rs"},
			wantRemovedDir: []string{"src/model", "tests", "tests/integration"},
		},
		{
			name:           "trailing slash on root dir preserves root",
			files:          []string{"Snippets/Quickstart.swift", "Sources/Mod/version/PackageVersion.swift"},
			keep:           nil,
			trailingSlash:  true,
			wantRemovedDir: []string{"Snippets", "Sources"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range test.files {
				p := filepath.Join(dir, f)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			target := dir
			if test.trailingSlash {
				target += string(os.PathSeparator)
			}
			if err := checkAndClean(target, test.keep); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(dir); err != nil {
				t.Fatalf("root dir %q should still exist: %v", dir, err)
			}
			for _, p := range test.wantPresent {
				if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
					t.Errorf("expected %q to exist: %v", p, err)
				}
			}
			for _, d := range test.wantRemovedDir {
				if _, err := os.Stat(filepath.Join(dir, d)); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected empty subdir %q to be removed, stat err = %v", d, err)
				}
			}
		})
	}
}
