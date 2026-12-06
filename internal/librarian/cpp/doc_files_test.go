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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestWriteDocFiles(t *testing.T) {
	for _, test := range []struct {
		name             string
		library          *config.Library
		productPath      string
		meta             *serviceYAMLMetadata
		wantDocDir       string
		wantOptionsLine  string
		wantEnvPageLine  string
		wantAuthPageLine string
		wantEndPageLine  string
		wantUniPageLine  string
		wantRetPageLine  string
	}{
		{
			name: "standard google cloud library",
			library: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
			},
			productPath: "google/cloud/secretmanager/v1",
			meta: &serviceYAMLMetadata{
				Title: "Secret Manager API",
			},
			wantDocDir:       "google/cloud/secretmanager/doc",
			wantOptionsLine:  "@defgroup google-cloud-secretmanager-options Secret Manager API Configuration Options",
			wantEnvPageLine:  "@page secretmanager-env Environment Variables",
			wantAuthPageLine: "@page secretmanager-override-authentication How to Override the Authentication Credentials",
			wantEndPageLine:  "@page secretmanager-override-endpoint How to Override the Default Endpoint",
			wantUniPageLine:  "@page secretmanager-override-universe-domain How to Override the Default Universe Domain",
			wantRetPageLine:  "@page secretmanager-override-retry Override Retry, Backoff, and Idempotency Policies",
		},
		{
			name: "nested custom output directory derives group from output path",
			library: &config.Library{
				Name:   "sample",
				Output: "generator/integration_tests/sample",
			},
			productPath: "generator/integration_tests/sample/v1",
			meta: &serviceYAMLMetadata{
				Title: "Sample API",
			},
			wantDocDir:       "generator/integration_tests/sample/doc",
			wantOptionsLine:  "@defgroup generator-integration_tests-sample-options Sample API Configuration Options",
			wantEnvPageLine:  "@page sample-env Environment Variables",
			wantAuthPageLine: "@page sample-override-authentication How to Override the Authentication Credentials",
			wantEndPageLine:  "@page sample-override-endpoint How to Override the Default Endpoint",
			wantUniPageLine:  "@page sample-override-universe-domain How to Override the Default Universe Domain",
			wantRetPageLine:  "@page sample-override-retry Override Retry, Backoff, and Idempotency Policies",
		},
		{
			name: "falls back to product path when library output is empty and metadata is nil",
			library: &config.Library{
				Name: "widget",
			},
			productPath:      "google/cloud/widget",
			meta:             nil,
			wantDocDir:       "google/cloud/widget/doc",
			wantOptionsLine:  "@defgroup google-cloud-widget-options  Configuration Options",
			wantEnvPageLine:  "@page widget-env Environment Variables",
			wantAuthPageLine: "@page widget-override-authentication How to Override the Authentication Credentials",
			wantEndPageLine:  "@page widget-override-endpoint How to Override the Default Endpoint",
			wantUniPageLine:  "@page widget-override-universe-domain How to Override the Default Universe Domain",
			wantRetPageLine:  "@page widget-override-retry Override Retry, Backoff, and Idempotency Policies",
		},
		{
			name: "single segment output avoids leading hyphen in options group",
			library: &config.Library{
				Name:   "storage",
				Output: "storage",
			},
			productPath: "storage",
			meta: &serviceYAMLMetadata{
				Title: "Cloud Storage API",
			},
			wantDocDir:       "storage/doc",
			wantOptionsLine:  "@defgroup storage-options Cloud Storage API Configuration Options",
			wantEnvPageLine:  "@page storage-env Environment Variables",
			wantAuthPageLine: "@page storage-override-authentication How to Override the Authentication Credentials",
			wantEndPageLine:  "@page storage-override-endpoint How to Override the Default Endpoint",
			wantUniPageLine:  "@page storage-override-universe-domain How to Override the Default Universe Domain",
			wantRetPageLine:  "@page storage-override-retry Override Retry, Backoff, and Idempotency Policies",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			if err := writeDocFiles(test.library, test.productPath, test.meta); err != nil {
				t.Fatal(err)
			}

			checks := []struct {
				file     string
				wantLine string
				wantEnd  string
			}{
				{
					file:     "options.dox",
					wantLine: test.wantOptionsLine,
					wantEnd:  "*/\n",
				},
				{
					file:     "environment-variables.dox",
					wantLine: test.wantEnvPageLine,
					wantEnd:  "*/\n",
				},
				{
					file:     "override-authentication.dox",
					wantLine: test.wantAuthPageLine,
					wantEnd:  "// <!-- inject-authentication-pages-end -->\n",
				},
				{
					file:     "override-endpoint.dox",
					wantLine: test.wantEndPageLine,
					wantEnd:  "// <!-- inject-endpoint-pages-end -->\n",
				},
				{
					file:     "override-universe-domain.dox",
					wantLine: test.wantUniPageLine,
					wantEnd:  "// <!-- inject-universe-domain-pages-end -->\n",
				},
				{
					file:     "override-retry-policies.dox",
					wantLine: test.wantRetPageLine,
					wantEnd:  "// <!-- inject-retry-pages-end -->\n",
				},
			}
			for _, check := range checks {
				fullPath := filepath.Join(test.wantDocDir, check.file)
				raw, err := os.ReadFile(fullPath)
				if err != nil {
					t.Fatalf("reading %q: %v", fullPath, err)
				}
				content := string(raw)
				if !strings.HasPrefix(content, "/*!\n"+check.wantLine+"\n") {
					t.Errorf("%s header mismatch:\ngot prefix: %q\nwant prefix: %q", check.file, content[:min(len(content), 120)], "/*!\n"+check.wantLine+"\n")
				}
				if !strings.HasSuffix(content, check.wantEnd) {
					t.Errorf("%s suffix mismatch: want %q, got tail %q", check.file, check.wantEnd, content[max(0, len(content)-len(check.wantEnd)-10):])
				}
			}
		})
	}
}

func TestWriteDocFiles_ExactOptionsContent(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	lib := &config.Library{
		Name:   "accessapproval",
		Output: "google/cloud/accessapproval",
	}
	if err := writeDocFiles(lib, "google/cloud/accessapproval/v1", &serviceYAMLMetadata{
		Title: "Access Approval API",
	}); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile("google/cloud/accessapproval/doc/options.dox")
	if err != nil {
		t.Fatal(err)
	}
	want := `/*!
@defgroup google-cloud-accessapproval-options Access Approval API Configuration Options

This library uses the same mechanism (` + "`google::cloud::Options`" + `) and the common
[options](@ref options) as all other C++ client libraries for its configuration.
Some ` + "`*Option`" + ` classes, which are only used in this library, are documented in
this page.

@see @ref options - for an overview of client library configuration.
*/
`
	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteDocFiles_Error(t *testing.T) {
	for _, test := range []struct {
		name        string
		library     *config.Library
		productPath string
		wantErr     error
	}{
		{
			name:        "empty output and product path",
			library:     &config.Library{},
			productPath: "",
			wantErr:     ErrInvalidProductPath,
		},
		{
			name:        "absolute library output",
			library:     &config.Library{Output: "/etc/secret"},
			productPath: "google/cloud/secret/v1",
			wantErr:     ErrInvalidProductPath,
		},
		{
			name:        "parent traversal library output",
			library:     &config.Library{Output: "../escape"},
			productPath: "google/cloud/secret/v1",
			wantErr:     ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			gotErr := writeDocFiles(test.library, test.productPath, nil)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("writeDocFiles() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}

	t.Run("symlinked doc directory rejects writes", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		if err := os.MkdirAll("google/cloud/foo", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, "google/cloud/foo/doc"); err != nil {
			t.Fatal(err)
		}

		lib := &config.Library{Name: "foo", Output: "google/cloud/foo"}
		gotErr := writeDocFiles(lib, "google/cloud/foo/v1", &serviceYAMLMetadata{Title: "Foo"})
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("writeDocFiles() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		entries, err := os.ReadDir(outside)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("outside directory should remain empty, got %d entries", len(entries))
		}
	})

	t.Run("symlinked doc file rejects all writes", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		victim := filepath.Join(outside, "victim.dox")
		writeTestFile(t, victim, "DO_NOT_OVERWRITE\n")
		if err := os.MkdirAll("google/cloud/foo/doc", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, "google/cloud/foo/doc/options.dox"); err != nil {
			t.Fatal(err)
		}

		lib := &config.Library{Name: "foo", Output: "google/cloud/foo"}
		gotErr := writeDocFiles(lib, "google/cloud/foo/v1", &serviceYAMLMetadata{Title: "Foo"})
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("writeDocFiles() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		got, err := os.ReadFile(victim)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff("DO_NOT_OVERWRITE\n", string(got)); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestWriteDocFiles_PreservesInjectMarkers(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	docDir := filepath.Join("google/cloud/modelarmor/doc")
	writeTestFile(t, filepath.Join(docDir, "environment-variables.dox"), `/*!
@page modelarmor-env Environment Variables

<!-- inject-endpoint-env-vars-start -->
- `+"`GOOGLE_CLOUD_CPP_MODEL_ARMOR_ENDPOINT=...`"+`
<!-- inject-endpoint-env-vars-end -->
*/
`)
	writeTestFile(t, filepath.Join(docDir, "override-authentication.dox"), `/*!
@page modelarmor-override-authentication Auth

<!-- inject-service-account-snippet-start -->
`+"```cpp\n// custom auth snippet\n```"+`
<!-- inject-service-account-snippet-end -->

// <!-- inject-authentication-pages-start -->
/*! @page modelarmor-auth-sub Subpage */
// <!-- inject-authentication-pages-end -->
*/
`)

	lib := &config.Library{
		Name:   "modelarmor",
		Output: "google/cloud/modelarmor",
	}
	if err := writeDocFiles(lib, "google/cloud/modelarmor/v1", &serviceYAMLMetadata{Title: "Model Armor API"}); err != nil {
		t.Fatal(err)
	}

	gotEnv, err := os.ReadFile(filepath.Join(docDir, "environment-variables.dox"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotEnv), "GOOGLE_CLOUD_CPP_MODEL_ARMOR_ENDPOINT=...") {
		t.Errorf("environment-variables.dox lost injected content:\n%s", string(gotEnv))
	}

	gotAuth, err := os.ReadFile(filepath.Join(docDir, "override-authentication.dox"))
	if err != nil {
		t.Fatal(err)
	}
	for _, wantSub := range []string{
		"// custom auth snippet",
		"/*! @page modelarmor-auth-sub Subpage */",
		"// <!-- inject-authentication-pages-end -->",
	} {
		if !strings.Contains(string(gotAuth), wantSub) {
			t.Errorf("override-authentication.dox missing preserved content %q:\n%s", wantSub, string(gotAuth))
		}
	}
}
