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
	"testing"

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
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := DefaultLibraryName(googleapisDir, test.apiPath)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("DefaultLibraryName() error = %v, wantErr %v", gotErr, test.wantErr)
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

	// Standard GA API with service YAML apis filter, mixin, helper proto, and gRPC retry config.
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
    launch_stage: GA
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/service.proto"), `syntax = "proto3";
package google.cloud.modelarmor.v1;
// service CommentedOutService {}
service ModelArmor {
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
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/modelarmor_v1_grpc_service_config.json"), `{
  "methodConfig": [{
    "retryPolicy": {
      "retryableStatusCodes": ["DEADLINE_EXCEEDED", "UNAVAILABLE", "DEADLINE_EXCEEDED"]
    }
  }]
}`)

	// Experimental API using path version fallback and non-cloud proto root.
	writeTestFile(t, filepath.Join(googleapisDir, "google/devtools/widget/v1beta1/widget.proto"), `syntax = "proto3";
package google.devtools.widget.v1beta1;
service WidgetService {}
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/secretmanager/v2/service.proto"), `syntax = "proto3";
package google.cloud.secretmanager.v2;
service SecretManagerV2 {}
`)

	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.Library
	}{
		{
			name: "adds new GA library with scaffold enabled and sorted retry codes",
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
							RetryableStatusCodes: []string{"kDeadlineExceeded", "kUnavailable"},
						},
					},
				},
			},
		},
		{
			name: "adds new experimental library using version fallback",
			lib: &config.Library{
				Name:          "widget",
				CopyrightYear: "2026",
				APIs:          []*config.API{{Path: "google/devtools/widget/v1beta1"}},
			},
			want: &config.Library{
				Name:          "widget",
				CopyrightYear: "2026",
				Output:        "google/cloud/widget",
				APIs:          []*config.API{{Path: "google/devtools/widget/v1beta1"}},
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
					Services: []*config.CppService{
						{
							ServiceProtoPath: "google/devtools/widget/v1beta1/widget.proto",
							ProductPath:      "google/cloud/widget/v1beta1",
							Experimental:     true,
						},
					},
				},
			},
		},
		{
			name: "expanding existing library preserves unset GenerateScaffold and existing service",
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
							ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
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
							ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
							ProductPath:      "google/cloud/secretmanager/v1",
							CopyrightYear:    "2021",
						},
						{
							ServiceProtoPath: "google/cloud/secretmanager/v2/service.proto",
							ProductPath:      "google/cloud/secretmanager/v2",
						},
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Add(test.lib, googleapisDir)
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
			name: "directory without service declarations",
			lib: &config.Library{
				Name: "nosvc",
				APIs: []*config.API{{Path: "google/cloud/nosvc/v1"}},
			},
			wantErr: ErrNoServiceProto,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := Add(test.lib, googleapisDir)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("Add() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}
