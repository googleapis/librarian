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

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractSection(t *testing.T) {
	doc := "# Title\n\n## First\n\nLine 1\n### Sub\nLine 2\n\n## Second\n\nOther\n"
	for _, test := range []struct {
		name    string
		heading string
		want    string
		wantErr bool
	}{
		{
			name:    "middle section with subsection",
			heading: "## First",
			want:    "## First\n\nLine 1\n### Sub\nLine 2",
		},
		{
			name:    "final section",
			heading: "## Second",
			want:    "## Second\n\nOther",
		},
		{
			name:    "missing section",
			heading: "## Missing",
			wantErr: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := extractSection(doc, test.heading)
			if test.wantErr {
				if err == nil {
					t.Fatalf("extractSection(%q) expected error, got %q", test.heading, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("extractSection(%q) unexpected error: %v", test.heading, err)
			}
			if got != test.want {
				t.Errorf("extractSection(%q) =\n%q\nwant:\n%q", test.heading, got, test.want)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "doc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(
		"# Repo\n\n## Coding Style\n\n- Keep it simple.\n\n## Codebase Map\n\n- Use internal/yaml.\n\n## Other\n\nIgnored.\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "CONTRIBUTING.md"), []byte(
		"# Contributing\n\n## Commit messages\n\nUse conventional commits.\n\n## Review\n\nIgnored.\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "doc", "howwewritego.md"), []byte(
		"# How We Write Go\n\nClear is better than clever.\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}

	gotBytes, err := generate(dir)
	if err != nil {
		t.Fatalf("generate() unexpected error: %v", err)
	}
	got := string(gotBytes)
	for _, want := range []string{
		"DO NOT EDIT",
		"## Coding Style",
		"- Keep it simple.",
		"## Codebase Map",
		"- Use internal/yaml.",
		"## Commit messages",
		"Use conventional commits.",
		"# How We Write Go",
		"Clear is better than clever.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated styleguide missing %q", want)
		}
	}
	if strings.Contains(got, "Ignored.") {
		t.Errorf("generated styleguide unexpectedly included unrelated section")
	}
}
