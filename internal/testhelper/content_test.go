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

package testhelper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	want := "hello\nworld\n"
	if err := os.WriteFile(filepath.Join(sub, "sample.txt"), []byte(want), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ReadFile(t, dir, "nested", "sample.txt")
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCheckContains(t *testing.T) {
	CheckContains(t, "sample.swift", "alpha beta gamma")
	CheckContains(t, "sample.swift", "alpha beta gamma", "alpha", "gamma")
	if gotErr := missingContentError("sample.swift", "alpha beta", "beta"); gotErr != nil {
		t.Errorf("missingContentError() unexpected error: %v", gotErr)
	}
}

func TestCheckContains_Error(t *testing.T) {
	if gotErr := missingContentError("sample.swift", "alpha beta", "gamma"); gotErr == nil {
		t.Fatal("missingContentError() expected error for missing substring, got nil")
	}
}

func TestCheckNotContains(t *testing.T) {
	CheckNotContains(t, "sample.swift", "alpha beta gamma")
	CheckNotContains(t, "sample.swift", "alpha beta gamma", "delta", "epsilon")
	if gotErr := unexpectedContentError("sample.swift", "alpha beta", "gamma"); gotErr != nil {
		t.Errorf("unexpectedContentError() unexpected error: %v", gotErr)
	}
}

func TestCheckNotContains_Error(t *testing.T) {
	if gotErr := unexpectedContentError("sample.swift", "alpha beta", "alpha"); gotErr == nil {
		t.Fatal("unexpectedContentError() expected error for present substring, got nil")
	}
}

func TestCheckFileNotExist(t *testing.T) {
	dir := t.TempDir()
	CheckFileNotExist(t, dir, "missing.txt")
	if gotErr := fileNotExistError(filepath.Join(dir, "missing.txt")); gotErr != nil {
		t.Errorf("fileNotExistError() unexpected error: %v", gotErr)
	}
}

func TestCheckFileNotExist_Error(t *testing.T) {
	dir := t.TempDir()
	existingFile := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(existingFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	existingDir := filepath.Join(dir, "subdir")
	if err := os.Mkdir(existingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		path string
	}{
		{name: "empty path", path: ""},
		{name: "existing file", path: existingFile},
		{name: "existing directory", path: existingDir},
		{name: "stat error", path: filepath.Join(existingFile, "child")},
	} {
		t.Run(test.name, func(t *testing.T) {
			if gotErr := fileNotExistError(test.path); gotErr == nil {
				t.Fatalf("fileNotExistError(%q) expected error, got nil", test.path)
			}
		})
	}
}

func TestExtractBlock(t *testing.T) {
	content := "header\nfunc foo() {\n  return 1\n}\nfunc bar() {}\n"
	for _, test := range []struct {
		name     string
		startStr string
		endStr   string
		want     string
	}{
		{
			name:     "function body",
			startStr: "func foo() {",
			endStr:   "}\n",
			want:     "func foo() {\n  return 1\n}\n",
		},
		{
			name:     "end delimiter appears in start delimiter",
			startStr: "func foo() {\n",
			endStr:   "\n",
			want:     "func foo() {\n  return 1\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := ExtractBlock(t, content, test.startStr, test.endStr)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestExtractBlock_Error(t *testing.T) {
	content := "header\nfunc foo() {\n  return 1\n}\n"
	for _, test := range []struct {
		name     string
		startStr string
		endStr   string
	}{
		{name: "empty start", startStr: "", endStr: "}\n"},
		{name: "empty end", startStr: "func foo() {", endStr: ""},
		{name: "missing start", startStr: "func baz() {", endStr: "}\n"},
		{name: "missing end", startStr: "func foo() {", endStr: "MISSING_END"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, gotErr := extractBlock(content, test.startStr, test.endStr); gotErr == nil {
				t.Fatalf("extractBlock(%q, %q) expected error, got nil", test.startStr, test.endStr)
			}
		})
	}
}
