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
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestDefaultLibraryName(t *testing.T) {
	googleapisDir := t.TempDir()
	writeTestFile(t, filepath.Join(googleapisDir, "google/devtools/artifactregistry/v1/artifactregistry_v1.yaml"), `type: google.api.Service
name: artifactregistry.googleapis.com
title: Artifact Registry API
publishing:
  api_short_name: ArtifactRegistry
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/modelarmor_v1.yaml"), `type: google.api.Service
name: modelarmor.googleapis.com
title: Model Armor API
publishing:
  api_short_name: modelarmor
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/hyphenated/v1/hyphenated_v1.yaml"), `type: google.api.Service
name: hyphenated.googleapis.com
title: Hyphenated API
publishing:
  api_short_name: BigQuery-Connection
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/badshort/v1/badshort_v1.yaml"), `type: google.api.Service
name: badshort.googleapis.com
title: Bad Short API
publishing:
  api_short_name: 123bad
`)

	for _, test := range []struct {
		name    string
		apiPath string
		want    string
	}{
		{
			name:    "uses api_short_name from service yaml",
			apiPath: "google/devtools/artifactregistry/v1",
			want:    "artifactregistry",
		},
		{
			name:    "uses lowercase api_short_name for cloud api",
			apiPath: "google/cloud/modelarmor/v1",
			want:    "modelarmor",
		},
		{
			name:    "falls back to normalized path when yaml absent",
			apiPath: "google/cloud/dialogflow/cx/v3",
			want:    "dialogflow_cx",
		},
		{
			name:    "sanitizes hyphenated api_short_name",
			apiPath: "google/cloud/hyphenated/v1",
			want:    "bigquery_connection",
		},
		{
			name:    "falls back for versionless google path",
			apiPath: "google/rpc",
			want:    "rpc",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := DefaultLibraryName(googleapisDir, test.apiPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDefaultLibraryName_Error(t *testing.T) {
	googleapisDir := t.TempDir()
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/badshort/v1/badshort_v1.yaml"), `type: google.api.Service
name: badshort.googleapis.com
title: Bad Short API
publishing:
  api_short_name: 123bad
`)
	for _, test := range []struct {
		name    string
		apiPath string
		wantErr error
	}{
		{
			name:    "empty api path",
			apiPath: "",
			wantErr: ErrInvalidAPIPath,
		},
		{
			name:    "parent traversal api path",
			apiPath: "../outside",
			wantErr: ErrInvalidAPIPath,
		},
		{
			name:    "root only path",
			apiPath: "google/cloud",
			wantErr: ErrInvalidAPIPath,
		},
		{
			name:    "digit prefixed short name",
			apiPath: "google/cloud/badshort/v1",
			wantErr: ErrInvalidLibraryName,
		},
		{
			name:    "digit prefixed fallback path",
			apiPath: "google/cloud/123bad/v1",
			wantErr: ErrInvalidLibraryName,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := DefaultLibraryName(googleapisDir, test.apiPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("DefaultLibraryName() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestFindExistingLibrary(t *testing.T) {
	googleapisDir := t.TempDir()
	libraries := []*config.Library{
		{
			Name: "secretmanager",
			APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		},
		{
			Name: "bigquery_connection",
			Cpp: &config.CppLibrary{
				Services: []*config.CppService{
					{ServiceProtoPath: "google/cloud/bigquery/connection/v1beta1/connection.proto"},
				},
			},
		},
	}

	for _, test := range []struct {
		name     string
		apiPath  string
		wantName string
	}{
		{
			name:     "exact API match",
			apiPath:  "google/cloud/secretmanager/v1",
			wantName: "secretmanager",
		},
		{
			name:     "sibling version match via versionless base",
			apiPath:  "google/cloud/secretmanager/v2",
			wantName: "secretmanager",
		},
		{
			name:     "derived name match via service proto base",
			apiPath:  "google/cloud/bigquery/connection/v1",
			wantName: "bigquery_connection",
		},
		{
			name:    "unmatched API returns nil",
			apiPath: "google/cloud/kms/v1",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := FindExistingLibrary(libraries, googleapisDir, test.apiPath)
			if err != nil {
				t.Fatal(err)
			}
			gotName := ""
			if got != nil {
				gotName = got.Name
			}
			if gotName != test.wantName {
				t.Errorf("FindExistingLibrary(%q) = %q, want %q", test.apiPath, gotName, test.wantName)
			}
		})
	}
}

func TestHasAPI(t *testing.T) {
	lib := &config.Library{
		Name: "secretmanager",
		APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		Cpp: &config.CppLibrary{
			Services: []*config.CppService{
				{
					ServiceProtoPath:     "google/cloud/secretmanager/v2/service.proto",
					AdditionalProtoFiles: []string{"google/cloud/secretmanager/logging/v1/logs.proto"},
				},
			},
		},
	}

	for _, test := range []struct {
		name    string
		lib     *config.Library
		apiPath string
		want    bool
	}{
		{
			name:    "nil library",
			lib:     nil,
			apiPath: "google/cloud/secretmanager/v1",
			want:    false,
		},
		{
			name:    "matches APIs entry",
			lib:     lib,
			apiPath: "google/cloud/secretmanager/v1",
			want:    true,
		},
		{
			name:    "matches service proto directory",
			lib:     lib,
			apiPath: "google/cloud/secretmanager/v2",
			want:    true,
		},
		{
			name:    "matches additional proto directory",
			lib:     lib,
			apiPath: "google/cloud/secretmanager/logging/v1",
			want:    true,
		},
		{
			name:    "unmatched api path",
			lib:     lib,
			apiPath: "google/cloud/kms/v1",
			want:    false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := HasAPI(test.lib, test.apiPath)
			if got != test.want {
				t.Errorf("HasAPI(%q) = %v, want %v", test.apiPath, got, test.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	googleapisDir := t.TempDir()
	currentYear := strconv.Itoa(time.Now().UTC().Year())

	// Standard GA API whose library_settings says BETA: GA v1 URL version stays non-experimental.
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/modelarmor_v1.yaml"), `type: google.api.Service
name: modelarmor.googleapis.com
title: Model Armor API
apis:
- name: google.cloud.location.Locations
- name: google.cloud.modelarmor.v1.ModelArmor
publishing:
  api_short_name: modelarmor
  library_settings:
  - version: google.cloud.modelarmor.v1
    launch_stage: BETA
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/service.proto"), `syntax = "proto3";
package google.cloud.modelarmor.v1;
// service CommentedOutService {}
option (google.api.default_host) = "first line\nservice FakeQuotedService {\n}";
service ModelArmor
{
  rpc GetTemplate(GetTemplateRequest) returns (Template);
}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/helper.proto"), `syntax = "proto3";
package google.cloud.modelarmor.v1;
/* service IgnoredUnlistedService {} */
service UnlistedHelper {
  rpc Ping(PingRequest) returns (PingResponse);
}
`)

	// Experimental API using path version fallback and non-cloud proto root.
	writeTestFile(t, filepath.Join(googleapisDir, "google/devtools/widget/v1beta1/widget.proto"), `syntax = "proto3";
package google.devtools.widget.v1beta1;
service WidgetService {}
`)
	// REST-only API detected from BUILD.bazel.
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/sql/v1/sql.proto"), `syntax = "proto3";
package google.cloud.sql.v1;
service SqlService {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/sql/v1/BUILD.bazel"), `cc_proto_library(name = "sql_cc_proto")
cc_gapic_library(
    name = "sql_cc_gapic",
    transport = "rest",
)
`)
	// Sub-API under a single library output (preserve sub-API segment before version).
	writeTestFile(t, filepath.Join(googleapisDir, "google/shopping/merchant/accounts/v1/accounts.proto"), `syntax = "proto3";
package google.shopping.merchant.accounts.v1;
service AccountsService {}
`)
	// Multi-service expansion in existing API directory.
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/existing.proto"), `syntax = "proto3";
package google.cloud.secretmanager.v1;
service ExistingV1 {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v1/extra.proto"), `syntax = "proto3";
package google.cloud.secretmanager.v1;
service ExtraV1 {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v2/service.proto"), `syntax = "proto3";
package google.cloud.secretmanager.v2;
service SecretManagerV2 {}
`)

	for _, test := range []struct {
		name          string
		defaultOutput string
		lib           *config.Library
		want          *config.Library
	}{
		{
			name: "adds new GA library with scaffold enabled, default retry code, and GA version even if launch_stage is BETA",
			lib: &config.Library{
				Name:          "modelarmor",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "google/cloud/modelarmor/v1"}},
			},
			want: &config.Library{
				Name:          "modelarmor",
				CopyrightYear: "2026",
				Output:        "google/cloud/modelarmor",
				APIs:          []*config.API{{Path: "google/cloud/modelarmor/v1"}},
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
					Services: []*config.CppService{
						{
							ServiceProtoPath:     "google/cloud/modelarmor/v1/service.proto",
							ProductPath:          "google/cloud/modelarmor/v1",
							RetryableStatusCodes: []string{"kUnavailable"},
						},
					},
				},
			},
		},
		{
			name:          "uses defaultOutput and stamps current CopyrightYear when library CopyrightYear is empty",
			defaultOutput: "custom/out",
			lib: &config.Library{
				Name: "widget",
				APIs: []*config.API{{Path: "google/devtools/widget/v1beta1"}},
			},
			want: &config.Library{
				Name:   "widget",
				Output: "custom/out/widget",
				APIs:   []*config.API{{Path: "google/devtools/widget/v1beta1"}},
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
					Services: []*config.CppService{
						{
							ServiceProtoPath:     "google/devtools/widget/v1beta1/widget.proto",
							ProductPath:          "custom/out/widget/v1beta1",
							CopyrightYear:        currentYear,
							RetryableStatusCodes: []string{"kUnavailable"},
							Experimental:         true,
						},
					},
				},
			},
		},
		{
			name: "detects REST-only transport from BUILD.bazel",
			lib: &config.Library{
				Name:          "sql",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "google/cloud/sql/v1"}},
			},
			want: &config.Library{
				Name:          "sql",
				CopyrightYear: "2026",
				Output:        "google/cloud/sql",
				APIs:          []*config.API{{Path: "google/cloud/sql/v1"}},
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
					Services: []*config.CppService{
						{
							ServiceProtoPath:      "google/cloud/sql/v1/sql.proto",
							ProductPath:           "google/cloud/sql/v1",
							RetryableStatusCodes:  []string{"kUnavailable"},
							GenerateRestTransport: true,
							GenerateGrpcTransport: new(false),
						},
					},
				},
			},
		},
		{
			name: "preserves sub-API segment in product_path",
			lib: &config.Library{
				Name:          "merchantapi",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
			},
			want: &config.Library{
				Name:          "merchantapi",
				CopyrightYear: "2026",
				Output:        "google/cloud/merchantapi",
				APIs:          []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
					Services: []*config.CppService{
						{
							ServiceProtoPath:     "google/shopping/merchant/accounts/v1/accounts.proto",
							ProductPath:          "google/cloud/merchantapi/accounts/v1",
							RetryableStatusCodes: []string{"kUnavailable"},
						},
					},
				},
			},
		},
		{
			name: "expanding existing library appends newly discovered proto in same API dir and sibling version",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
					{Path: "google/cloud/secretmanager/v2"},
				},
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath: "google/cloud/secretmanager/v1/existing.proto",
							ProductPath:      "google/cloud/secretmanager/v1",
							CopyrightYear:    "2021",
						},
					},
				},
			},
			want: &config.Library{
				Name:   "secretmanager",
				Output: "google/cloud/secretmanager",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
					{Path: "google/cloud/secretmanager/v2"},
				},
				Cpp: &config.CppLibrary{
					Services: []*config.CppService{
						{
							ServiceProtoPath: "google/cloud/secretmanager/v1/existing.proto",
							ProductPath:      "google/cloud/secretmanager/v1",
							CopyrightYear:    "2021",
						},
						{
							ServiceProtoPath:     "google/cloud/secretmanager/v1/extra.proto",
							ProductPath:          "google/cloud/secretmanager/v1",
							CopyrightYear:        currentYear,
							RetryableStatusCodes: []string{"kUnavailable"},
						},
						{
							ServiceProtoPath:     "google/cloud/secretmanager/v2/service.proto",
							ProductPath:          "google/cloud/secretmanager/v2",
							CopyrightYear:        currentYear,
							RetryableStatusCodes: []string{"kUnavailable"},
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Add(test.lib, googleapisDir, test.defaultOutput)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAdd_Error(t *testing.T) {
	googleapisDir := t.TempDir()
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/nosvc/v1/messages.proto"), `syntax = "proto3";
package google.cloud.nosvc.v1;
message OnlyMessage {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/a/v1/a.proto"), `syntax = "proto3";
package google.cloud.a.v1;
service ServiceA {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/b/v1/b.proto"), `syntax = "proto3";
package google.cloud.b.v1;
service ServiceB {}
`)

	for _, test := range []struct {
		name    string
		lib     *config.Library
		wantErr error
	}{
		{
			name:    "nil library",
			lib:     nil,
			wantErr: ErrMissingLibrary,
		},
		{
			name: "invalid library name",
			lib: &config.Library{
				Name: "../bad",
			},
			wantErr: ErrInvalidLibraryName,
		},
		{
			name: "digit-prefixed library name",
			lib: &config.Library{
				Name: "123lib",
			},
			wantErr: ErrInvalidLibraryName,
		},
		{
			name: "directory without service declarations",
			lib: &config.Library{
				Name: "nosvc",
				APIs: []*config.API{{Path: "google/cloud/nosvc/v1"}},
			},
			wantErr: ErrNoServiceProto,
		},
		{
			name: "colliding product_path across distinct api dirs",
			lib: &config.Library{
				Name:          "collision",
				CopyrightYear: "2026",
				APIs: []*config.API{
					{Path: "google/cloud/a/v1"},
					{Path: "google/cloud/b/v1"},
				},
			},
			wantErr: ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := Add(test.lib, googleapisDir, "")
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Add() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}
