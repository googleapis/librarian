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
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestRewriteIssueTrackerURI(t *testing.T) {
	for _, test := range []struct {
		name string
		uri  string
		want string
	}{
		{
			name: "rewrites standard issuetracker new issue URL",
			uri:  "https://issuetracker.google.com/issues/new?component=8675309&template=12345",
			want: "https://issuetracker.google.com/issues?q=componentid:8675309%20status=open",
		},
		{
			name: "rewrites issuetracker URL with component after ampersand",
			uri:  "https://issuetracker.google.com/issues/new?template=1&component=42",
			want: "https://issuetracker.google.com/issues?q=componentid:42%20status=open",
		},
		{
			name: "preserves non-issuetracker URL verbatim",
			uri:  "https://github.com/googleapis/google-cloud-cpp/issues/new",
			want: "https://github.com/googleapis/google-cloud-cpp/issues/new",
		},
		{
			name: "does not match alphabetic prefix before component",
			uri:  "https://issuetracker.google.com/issues/new?subcomponent=99",
			want: "https://issuetracker.google.com/issues/new?subcomponent=99",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := rewriteIssueTrackerURI(test.uri)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoadServiceYAMLMetadata(t *testing.T) {
	tmpDir := t.TempDir()
	fullYAML := filepath.Join(tmpDir, "full.yaml")
	writeTestFile(t, fullYAML, `type: google.api.Service
name: secretmanager.googleapis.com
title: Secret Manager API
publishing:
  documentation_uri: https://cloud.google.com/secret-manager/docs
  new_issue_uri: https://issuetracker.google.com/issues/new?component=784854&template=1380926
`)
	noPubYAML := filepath.Join(tmpDir, "nopub.yaml")
	writeTestFile(t, noPubYAML, `type: google.api.Service
name: test.googleapis.com
title: Test API
`)
	scaffoldYAML := filepath.Join(tmpDir, "scaffold.yaml")
	writeTestFile(t, scaffoldYAML, `type: google.api.Service
name: modelarmor.googleapis.com
title: Model Armor API
apis:
- name: google.cloud.location.Locations
- name: google.cloud.modelarmor.v1.ModelArmor
documentation:
  summary: Protects AI applications.
publishing:
  documentation_uri: https://cloud.google.com/model-armor/docs
  new_issue_uri: https://issuetracker.google.com/issues/new?component=1514910&template=0
  api_short_name: modelarmor
  library_settings:
  - version: google.cloud.modelarmor.v1
    launch_stage: GA
`)

	for _, test := range []struct {
		name string
		path string
		want *serviceYAMLMetadata
	}{
		{
			name: "empty path returns nil",
			path: "",
			want: nil,
		},
		{
			name: "missing file returns nil",
			path: filepath.Join(tmpDir, "does-not-exist.yaml"),
			want: nil,
		},
		{
			name: "parses full publishing metadata and rewrites issue tracker",
			path: fullYAML,
			want: &serviceYAMLMetadata{
				Title:            "Secret Manager API",
				Name:             "secretmanager.googleapis.com",
				DocumentationURI: "https://cloud.google.com/secret-manager/docs",
				IssueTracker:     "https://issuetracker.google.com/issues?q=componentid:784854%20status=open",
			},
		},
		{
			name: "parses title and name when publishing section is omitted",
			path: noPubYAML,
			want: &serviceYAMLMetadata{
				Title: "Test API",
				Name:  "test.googleapis.com",
			},
		},
		{
			name: "parses documentation summary, apis, api_short_name, and library_settings",
			path: scaffoldYAML,
			want: &serviceYAMLMetadata{
				Title:            "Model Armor API",
				Name:             "modelarmor.googleapis.com",
				Description:      "Protects AI applications.",
				APIs:             []string{"google.cloud.location.Locations", "google.cloud.modelarmor.v1.ModelArmor"},
				DocumentationURI: "https://cloud.google.com/model-armor/docs",
				IssueTracker:     "https://issuetracker.google.com/issues?q=componentid:1514910%20status=open",
				APIShortName:     "modelarmor",
				LibrarySettings: []*serviceLibrarySettingYAML{
					{Version: "google.cloud.modelarmor.v1", LaunchStage: "GA"},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := loadServiceYAMLMetadata(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoadServiceYAMLMetadata_Error(t *testing.T) {
	tmpDir := t.TempDir()
	badYAML := filepath.Join(tmpDir, "bad.yaml")
	writeTestFile(t, badYAML, "type: [unterminated\n")

	if _, gotErr := loadServiceYAMLMetadata(badYAML); gotErr == nil {
		t.Fatal("loadServiceYAMLMetadata() succeeded on malformed YAML, want error")
	}
}

func TestBuildAndWriteRepoMetadata(t *testing.T) {
	for _, test := range []struct {
		name        string
		library     *config.Library
		svc         *config.CppService
		productPath string
		meta        *serviceYAMLMetadata
		wantJSON    string
	}{
		{
			name: "writes stable metadata with exact alphabetical keys and 4-space indent",
			library: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
			},
			svc:         &config.CppService{},
			productPath: "google/cloud/secretmanager/v1",
			meta: &serviceYAMLMetadata{
				Title:            "Secret Manager API & <Tools>",
				Name:             "secretmanager.googleapis.com",
				DocumentationURI: "https://cloud.google.com/secret-manager/docs",
				IssueTracker:     "https://issuetracker.google.com/issues?q=componentid:784854%20status=open",
			},
			wantJSON: `{
    "api_id": "secretmanager.googleapis.com",
    "api_shortname": "secretmanager",
    "client_documentation": "https://cloud.google.com/cpp/docs/reference/secretmanager/latest",
    "distribution_name": "google-cloud-cpp",
    "issue_tracker": "https://issuetracker.google.com/issues?q=componentid:784854%20status=open",
    "language": "cpp",
    "library_type": "GAPIC_AUTO",
    "name_pretty": "Secret Manager API & <Tools>",
    "product_documentation": "https://cloud.google.com/secret-manager/docs",
    "release_level": "stable",
    "repo": "googleapis/google-cloud-cpp",
    "requires_billing": true
}
`,
		},
		{
			name: "writes preview release_level when experimental is true",
			library: &config.Library{
				Name:   "widget",
				Output: "google/cloud/widget",
			},
			svc:         &config.CppService{Experimental: true},
			productPath: "google/cloud/widget/v1",
			meta: &serviceYAMLMetadata{
				Title:            "Widget API",
				Name:             "widget.googleapis.com",
				DocumentationURI: "https://cloud.google.com/widget/docs",
				IssueTracker:     "https://github.com/example/issues",
			},
			wantJSON: `{
    "api_id": "widget.googleapis.com",
    "api_shortname": "widget",
    "client_documentation": "https://cloud.google.com/cpp/docs/reference/widget/latest",
    "distribution_name": "google-cloud-cpp",
    "issue_tracker": "https://github.com/example/issues",
    "language": "cpp",
    "library_type": "GAPIC_AUTO",
    "name_pretty": "Widget API",
    "product_documentation": "https://cloud.google.com/widget/docs",
    "release_level": "preview",
    "repo": "googleapis/google-cloud-cpp",
    "requires_billing": true
}
`,
		},
		{
			name: "skips when omit_repo_metadata is true",
			library: &config.Library{
				Name:   "widget",
				Output: "google/cloud/widget",
			},
			svc:         &config.CppService{OmitRepoMetadata: true},
			productPath: "google/cloud/widget/v1",
			meta: &serviceYAMLMetadata{
				Title:            "Widget API",
				Name:             "widget.googleapis.com",
				DocumentationURI: "https://cloud.google.com/widget/docs",
				IssueTracker:     "https://github.com/example/issues",
			},
		},
		{
			name: "skips when documentation_uri is missing",
			library: &config.Library{
				Name:   "widget",
				Output: "google/cloud/widget",
			},
			svc:         &config.CppService{},
			productPath: "google/cloud/widget/v1",
			meta: &serviceYAMLMetadata{
				Title:        "Widget API",
				Name:         "widget.googleapis.com",
				IssueTracker: "https://github.com/example/issues",
			},
		},
		{
			name: "skips when issue_tracker is missing",
			library: &config.Library{
				Name:   "widget",
				Output: "google/cloud/widget",
			},
			svc:         &config.CppService{},
			productPath: "google/cloud/widget/v1",
			meta: &serviceYAMLMetadata{
				Title:            "Widget API",
				Name:             "widget.googleapis.com",
				DocumentationURI: "https://cloud.google.com/widget/docs",
			},
		},
		{
			name: "skips when service YAML metadata is nil",
			library: &config.Library{
				Name:   "widget",
				Output: "google/cloud/widget",
			},
			svc:         &config.CppService{},
			productPath: "google/cloud/widget/v1",
			meta:        nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			meta, ok, err := buildRepoMetadata(test.library, test.svc, test.productPath, test.meta)
			if err != nil {
				t.Fatal(err)
			}
			wantWritten := test.wantJSON != ""
			if ok != wantWritten {
				t.Fatalf("buildRepoMetadata() ok = %v, want %v", ok, wantWritten)
			}
			if !ok {
				if _, err := os.Stat(filepath.Join(test.productPath, ".repo-metadata.json")); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no .repo-metadata.json to be written, stat err = %v", err)
				}
				return
			}
			if err := writeRepoMetadata(test.productPath, meta); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(test.productPath, ".repo-metadata.json"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantJSON, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildRepoMetadata_Error(t *testing.T) {
	_, _, gotErr := buildRepoMetadata(
		&config.Library{Output: "../escape"},
		&config.CppService{},
		"google/cloud/widget/v1",
		&serviceYAMLMetadata{
			Title:            "Widget API",
			Name:             "widget.googleapis.com",
			DocumentationURI: "https://cloud.google.com/widget/docs",
			IssueTracker:     "https://github.com/example/issues",
		},
	)
	if !errors.Is(gotErr, ErrInvalidProductPath) {
		t.Errorf("buildRepoMetadata() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
	}
}

func TestWriteRepoMetadata_SymlinkEscapeError(t *testing.T) {
	meta := &repoMetadata{
		APIID:    "foo.googleapis.com",
		Language: config.LanguageCpp,
	}

	t.Run("symlinked metadata file", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		victim := filepath.Join(outside, "victim.json")
		writeTestFile(t, victim, "DO_NOT_OVERWRITE\n")
		if err := os.MkdirAll("google/cloud/foo/v1", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, "google/cloud/foo/v1/.repo-metadata.json"); err != nil {
			t.Fatal(err)
		}

		gotErr := writeRepoMetadata("google/cloud/foo/v1", meta)
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("writeRepoMetadata() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		got, err := os.ReadFile(victim)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff("DO_NOT_OVERWRITE\n", string(got)); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("symlinked product directory", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		if err := os.MkdirAll("google/cloud/foo", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, "google/cloud/foo/v1"); err != nil {
			t.Fatal(err)
		}

		gotErr := writeRepoMetadata("google/cloud/foo/v1", meta)
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("writeRepoMetadata() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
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
