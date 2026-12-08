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
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestValidateServiceProductPath(t *testing.T) {
	for _, test := range []struct {
		name          string
		libraryOutput string
		productPath   string
		want          string
	}{
		{
			name:          "nested version under library output",
			libraryOutput: "google/cloud/secretmanager",
			productPath:   "google/cloud/secretmanager/v1/",
			want:          "google/cloud/secretmanager/v1",
		},
		{
			name:          "product path equals library output",
			libraryOutput: "google/cloud/storage",
			productPath:   "google/cloud/storage",
			want:          "google/cloud/storage",
		},
		{
			name:          "empty library output accepts valid relative product path",
			libraryOutput: "",
			productPath:   "google/cloud/widget/v1",
			want:          "google/cloud/widget/v1",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := validateServiceProductPath(test.libraryOutput, test.productPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateServiceProductPath_Error(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name          string
		libraryOutput string
		productPath   string
		wantErr       error
	}{
		{
			name:          "parent traversal library output",
			libraryOutput: "..",
			productPath:   "google/cloud/foo",
			wantErr:       ErrInvalidProductPath,
		},
		{
			name:          "absolute library output",
			libraryOutput: cwd,
			productPath:   "google/cloud/foo",
			wantErr:       ErrInvalidProductPath,
		},
		{
			name:          "whitespace library output",
			libraryOutput: "   ",
			productPath:   "google/cloud/foo",
			wantErr:       ErrInvalidProductPath,
		},
		{
			name:          "prefix collision sibling directory",
			libraryOutput: "google/cloud/foo",
			productPath:   "google/cloud/foobar/v1",
			wantErr:       ErrInvalidProductPath,
		},
		{
			name:          "backslash in product path",
			libraryOutput: "google/cloud/foo",
			productPath:   `google\cloud\foo\v1`,
			wantErr:       ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := validateServiceProductPath(test.libraryOutput, test.productPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validateServiceProductPath() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestValidateProtoPath_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:    "empty path",
			input:   "",
			wantErr: ErrMissingServiceProtoPath,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: ErrMissingServiceProtoPath,
		},
		{
			name:    "parent traversal",
			input:   "../../etc/evil.proto",
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name:    "absolute path",
			input:   "/etc/evil.proto",
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name:    "dot path",
			input:   ".",
			wantErr: ErrInvalidServiceProtoPath,
		},
		{
			name:    "backslash path",
			input:   `google\cloud\evil.proto`,
			wantErr: ErrInvalidServiceProtoPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := validateProtoPath(test.input)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validateProtoPath(%q) error = %v, wantErr %v", test.input, gotErr, test.wantErr)
			}
		})
	}
}

func TestValidatePathWithinRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "victim.txt")
	writeTestFile(t, outsideFile, "DO_NOT_TOUCH\n")

	if err := os.MkdirAll(filepath.Join(root, "google/cloud/foo/v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "google/cloud/foo/v1/internal")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "google/cloud/foo/v1/linked.txt")); err != nil {
		t.Fatal(err)
	}
	notADirRoot := filepath.Join(root, "regular_file")
	writeTestFile(t, notADirRoot, "file")

	t.Run("nonexistent root succeeds", func(t *testing.T) {
		if err := validatePathWithinRoot(filepath.Join(root, "new-root"), "ci/etc/expected_install_directories"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("valid nested path with nonexistent leaf succeeds", func(t *testing.T) {
		if err := validatePathWithinRoot(root, "google/cloud/foo/v1/mocks/mock_client.h"); err != nil {
			t.Fatal(err)
		}
	})

	for _, test := range []struct {
		name    string
		rootDir string
		relPath string
		wantErr error
	}{
		{
			name:    "symlinked intermediate directory",
			rootDir: root,
			relPath: "google/cloud/foo/v1/internal/stub.h",
			wantErr: ErrInvalidProductPath,
		},
		{
			name:    "symlinked target file",
			rootDir: root,
			relPath: "google/cloud/foo/v1/linked.txt",
			wantErr: ErrInvalidProductPath,
		},
		{
			name:    "non-directory root",
			rootDir: notADirRoot,
			relPath: "google/cloud/foo",
			wantErr: ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := validatePathWithinRoot(test.rootDir, test.relPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("validatePathWithinRoot() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}
