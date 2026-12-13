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

package java

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/semver"
)

func TestFill(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.Library
	}{
		{
			name: "do not overwrite output",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "custom-output",
			},
			want: &config.Library{
				Name:   "secretmanager",
				Output: "custom-output",
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "fill samples default",
			lib: &config.Library{
				Name: "secretmanager",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
				},
			},
			want: &config.Library{
				Name: "secretmanager",
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples:               new(true),
							GenerateGAPIC:         new(true),
							GenerateProto:         new(true),
							GenerateGRPC:          new(true),
							GenerateResourceNames: new(true),
						},
					},
				},
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not overwrite samples override",
			lib: &config.Library{
				Name: "secretmanager",
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples: new(false),
						},
					},
				},
			},
			want: &config.Library{
				Name: "secretmanager",
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples:               new(false),
							GenerateGAPIC:         new(true),
							GenerateProto:         new(true),
							GenerateGRPC:          new(true),
							GenerateResourceNames: new(true),
						},
					},
				},
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not overwrite non-default group id",
			lib: &config.Library{
				Name: "secretmanager",
				Java: &config.JavaModule{
					GroupID: "com.google.custom",
				},
			},
			want: &config.Library{
				Name: "secretmanager",
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.custom",
				},
			},
		},
		{
			name: "fill default artifact id",
			lib: &config.Library{
				Name: "secretmanager",
			},
			want: &config.Library{
				Name: "secretmanager",
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not overwrite artifact id",
			lib: &config.Library{
				Name: "secretmanager",
				Java: &config.JavaModule{
					ArtifactID: "custom-secretmanager",
				},
			},
			want: &config.Library{
				Name: "secretmanager",
				Java: &config.JavaModule{
					ArtifactID: "custom-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "fill released version from version",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ArtifactID:      "google-cloud-secretmanager",
					GroupID:         "com.google.cloud",
					ReleasedVersion: "1.1.0",
				},
			},
		},
		{
			name: "do not fill released version if skip generate",
			lib: &config.Library{
				Name:         "secretmanager",
				Version:      "1.2.0-SNAPSHOT",
				SkipGenerate: true,
			},
			want: &config.Library{
				Name:         "secretmanager",
				Version:      "1.2.0-SNAPSHOT",
				SkipGenerate: true,
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not fill released version if offboarded",
			lib: &config.Library{
				Name:       "secretmanager",
				Version:    "1.2.0-SNAPSHOT",
				Offboarded: true,
			},
			want: &config.Library{
				Name:       "secretmanager",
				Version:    "1.2.0-SNAPSHOT",
				Offboarded: true,
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not fail deriving released version for 1.0.0-SNAPSHOT if offboarded",
			lib: &config.Library{
				Name:       "secretmanager",
				Version:    "1.0.0-SNAPSHOT",
				Offboarded: true,
			},
			want: &config.Library{
				Name:       "secretmanager",
				Version:    "1.0.0-SNAPSHOT",
				Offboarded: true,
				Java: &config.JavaModule{
					ArtifactID: "google-cloud-secretmanager",
					GroupID:    "com.google.cloud",
				},
			},
		},
		{
			name: "do not overwrite released version",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ReleasedVersion: "1.1.5",
				},
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ArtifactID:      "google-cloud-secretmanager",
					GroupID:         "com.google.cloud",
					ReleasedVersion: "1.1.5",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Fill(test.lib)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTidy(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.Library
	}{
		{
			name: "do not tidy custom output",
			lib: &config.Library{
				Name:   "secretmanager",
				Output: "custom-output",
			},
			want: &config.Library{
				Name:   "secretmanager",
				Output: "custom-output",
			},
		},
		{
			name: "tidy flags default",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples:               new(true),
							GenerateGAPIC:         new(true),
							GenerateProto:         new(true),
							GenerateGRPC:          new(true),
							GenerateResourceNames: new(true),
						},
					},
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			},
		},
		{
			name: "tidy rest and rpc documentation matching sdk.yaml",
			lib: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/aiplatform/v1"},
				},
				Java: &config.JavaModule{
					RestDocumentation: "https://cloud.google.com/vertex-ai/docs/reference/rest",
					RpcDocumentation:  "https://cloud.google.com/vertex-ai/docs/reference/rpc",
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/aiplatform/v1"},
				},
			},
		},
		{
			name: "do not tidy rest and rpc documentation differing from sdk.yaml",
			lib: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/aiplatform/v1"},
				},
				Java: &config.JavaModule{
					RestDocumentation: "https://custom.example.com/rest",
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/aiplatform/v1"},
				},
				Java: &config.JavaModule{
					RestDocumentation: "https://custom.example.com/rest",
				},
			},
		},
		{
			name: "do not tidy false flags",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples:               new(false),
							GenerateGAPIC:         new(false),
							GenerateProto:         new(false),
							GenerateGRPC:          new(false),
							GenerateResourceNames: new(false),
						},
					},
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							Samples:               new(false),
							GenerateGAPIC:         new(false),
							GenerateProto:         new(false),
							GenerateGRPC:          new(false),
							GenerateResourceNames: new(false),
						},
					},
				},
			},
		},
		{
			name: "tidy default grpc when proto is false",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							GenerateProto: new(false),
							GenerateGRPC:  new(true),
						},
					},
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							GenerateProto: new(false),
						},
					},
				},
			},
		},
		{
			name: "tidy empty additional protos",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							AdditionalProtos: []*config.AdditionalProto{
								{Path: ""},
								{Path: "google/cloud/common_resources.proto"},
							},
						},
					},
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							AdditionalProtos: []*config.AdditionalProto{
								{Path: "google/cloud/common_resources.proto"},
							},
						},
					},
				},
			},
		},
		{
			name: "tidy nil additional protos",
			lib: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
						Java: &config.JavaAPI{
							AdditionalProtos: []*config.AdditionalProto{
								nil,
							},
						},
					},
				},
			},
			want: &config.Library{
				APIs: []*config.API{
					{
						Path: "google/cloud/secretmanager/v1",
					},
				},
			},
		},
		{
			name: "tidy default group id",
			lib: &config.Library{
				Java: &config.JavaModule{
					GroupID: "com.google.cloud",
				},
			},
			want: &config.Library{},
		},
		{
			name: "do not tidy custom group id",
			lib: &config.Library{
				Java: &config.JavaModule{
					GroupID: "com.google.analytics",
				},
			},
			want: &config.Library{
				Java: &config.JavaModule{
					GroupID: "com.google.analytics",
				},
			},
		},
		{
			name: "tidy redundant keep files",
			lib: &config.Library{
				Name: "vision",
				APIs: []*config.API{
					{
						Path: "google/cloud/vision/v1",
					},
				},
				Java: &config.JavaModule{
					GroupID:    "com.google.cloud",
					ArtifactID: "google-cloud-vision",
				},
				Keep: []string{
					"google-cloud-vision/src/main/java/com/google/cloud/vision/v1/stub/Version.java",
					"google-cloud-vision/src/test/java/com/google/cloud/vision/it/ITSystemTest.java",
					"google-cloud-vision/src/test/java/com/google/cloud/vision/v1/it/ITSystemTest.java",
					"google-cloud-vision/src/test/resources/placeholder.txt",
					"google-cloud-vision/src/main/resources/META-INF/native-image/reflect-config.json",
					"proto-google-cloud-vision-v1/src/main/java/com/google/cloud/vision/v1/ImageName.java",
				},
			},
			want: &config.Library{
				Name: "vision",
				APIs: []*config.API{
					{
						Path: "google/cloud/vision/v1",
					},
				},
				Keep: []string{
					"google-cloud-vision/src/main/resources/META-INF/native-image/reflect-config.json",
					"google-cloud-vision/src/test/java/com/google/cloud/vision/it/ITSystemTest.java",
					"google-cloud-vision/src/test/resources/placeholder.txt",
					"proto-google-cloud-vision-v1/src/main/java/com/google/cloud/vision/v1/ImageName.java",
				},
			},
		},
		{
			name: "tidy released version if same as derived",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ReleasedVersion: "1.1.0",
				},
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
			},
		},
		{
			name: "do not tidy released version if different from derived",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ReleasedVersion: "1.1.2",
				},
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0-SNAPSHOT",
				Java: &config.JavaModule{
					ReleasedVersion: "1.1.2",
				},
			},
		},
		{
			name: "do not tidy released version if version is not a snapshot",
			lib: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0",
				Java: &config.JavaModule{
					ReleasedVersion: "1.2.0",
				},
			},
			want: &config.Library{
				Name:    "secretmanager",
				Version: "1.2.0",
				Java: &config.JavaModule{
					ReleasedVersion: "1.2.0",
				},
			},
		},
		{
			name: "tidy minimal offboarded library",
			lib: &config.Library{
				Name:          "secretmanager",
				Version:       "1.14.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
			want: &config.Library{
				Name:          "secretmanager",
				Version:       "1.14.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Tidy(test.lib)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	for _, test := range []struct {
		name      string
		libraries []*config.Library
	}{
		{
			name: "valid java config",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					Java: &config.JavaModule{
						ReleasedVersion: "1.2.3",
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
		{
			name: "skipped library does not require released_version",
			libraries: []*config.Library{
				{
					Name:         "google-cloud-java",
					Version:      "1.2.3",
					SkipGenerate: true,
				},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
		{
			name: "valid java config with derivable released version",
			libraries: []*config.Library{
				{
					Name:    "secretmanager",
					Version: "1.2.0-SNAPSHOT",
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
		{
			name: "valid java skipped duplicate api paths",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					APIs: []*config.API{
						{Path: "google/iam/v1"},
						{Path: "google/iam/v1"},
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		}, {
			name: "skipped duplicate api paths",
			libraries: []*config.Library{
				{
					Name: "iam",
					APIs: []*config.API{
						{Path: "google/iam/v1"},
						{Path: "google/iam/v1"},
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
		{
			name: "minimal offboarded library",
			libraries: []*config.Library{
				{
					Name:          "secretmanager",
					Version:       "1.14.0",
					CopyrightYear: "2025",
					Offboarded:    true,
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
		{
			name: "offboarded library skips released_version validation",
			libraries: []*config.Library{
				{
					Name:       "secretmanager",
					Version:    "1.14.0",
					Offboarded: true,
					Java: &config.JavaModule{
						ReleasedVersion: "invalid-semver",
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Default: &config.Default{
					Java: &config.JavaDefault{
						LibrariesBOMVersion: "1.2.3",
					},
				},
				Libraries: test.libraries,
			}
			if err := Validate(cfg); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestValidate_Error(t *testing.T) {
	for _, test := range []struct {
		name          string
		libraries     []*config.Library
		wantErr       error
		wantErrString string
	}{
		{
			name: "invalid version",
			libraries: []*config.Library{
				{Name: "secretmanager", Version: "invalid-semver"},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: semver.ErrInvalidVersion,
		},
		{
			name: "invalid version with skip generate",
			libraries: []*config.Library{
				{Name: "secretmanager", Version: "invalid-semver", SkipGenerate: true},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: semver.ErrInvalidVersion,
		},
		{
			name: "invalid released version",
			libraries: []*config.Library{
				{Name: "secretmanager", Java: &config.JavaModule{ReleasedVersion: "invalid-semver"}},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: semver.ErrInvalidVersion,
		},
		{
			name: "omit common resources conflict",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					Java: &config.JavaModule{ReleasedVersion: "1.2.3"},
					APIs: []*config.API{
						{
							Path: "google/cloud/conflict/v1",
							Java: &config.JavaAPI{
								OmitCommonResources: true,
								AdditionalProtos: []*config.AdditionalProto{
									{Path: "google/cloud/common_resources.proto"},
								},
							},
						},
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: ErrOmitCommonResourcesConflict,
		},
		{
			name: "duplicate api path",
			libraries: []*config.Library{
				{
					Name: "secretmanager",
					APIs: []*config.API{
						{Path: "google/cloud/secretmanager/v1"},
						{Path: "google/cloud/secretmanager/v1"},
					},
				},
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: errDuplicateAPIPath,
		},
		{
			name: "missing google-cloud-java",
			libraries: []*config.Library{
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: errLibraryNotFound,
		},
		{
			name: "missing google-cloud-pom-parent",
			libraries: []*config.Library{
				{Name: "google-cloud-java", Version: "1.2.3"},
			},
			wantErr: errLibraryNotFound,
		},
		{
			name: "missing google-cloud-java version",
			libraries: []*config.Library{
				{Name: "google-cloud-java"},
				{Name: "google-cloud-pom-parent", Version: "1.2.3"},
			},
			wantErr: errLibraryMissingVersion,
		},
		{
			name:      "missing both required libraries",
			libraries: []*config.Library{},
			wantErr:   errLibraryNotFound,
		},
		{
			name: "missing google-cloud-pom-parent version",
			libraries: []*config.Library{
				{Name: "google-cloud-java", Version: "1.2.3"},
				{Name: "google-cloud-pom-parent"},
			},
			wantErr: errLibraryMissingVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Default: &config.Default{
					Java: &config.JavaDefault{
						LibrariesBOMVersion: "1.2.3",
					},
				},
				Libraries: test.libraries,
			}
			err := Validate(cfg)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, test.wantErr)
			}
			if test.wantErrString != "" && err != nil && err.Error() != test.wantErrString {
				t.Errorf("Validate() error string = %q, want %q", err.Error(), test.wantErrString)
			}
		})
	}
}

func TestTidyKeep(t *testing.T) {
	for _, test := range []struct {
		name string
		keep []string
		want []string
	}{
		{
			name: "nil keep",
			keep: nil,
			want: nil,
		},
		{
			name: "empty keep",
			keep: []string{},
			want: nil,
		},
		{
			name: "no redundant files",
			keep: []string{"foo/bar.java", "baz/qux.java"},
			want: []string{"baz/qux.java", "foo/bar.java"},
		},
		{
			name: "redundant files and sorting",
			keep: []string{
				"google-cloud-vision/src/main/java/com/google/cloud/vision/v1/stub/Version.java",
				"google-cloud-vision/src/test/java/com/google/cloud/vision/it/ITSystemTest.java",
				"google-cloud-vision/src/test/java/com/google/cloud/vision/v1/it/ITSystemTest.java",
				"google-cloud-vision/src/test/resources/placeholder.txt",
				"google-cloud-vision/src/main/resources/META-INF/native-image/reflect-config.json",
				"proto-google-cloud-vision-v1/src/main/java/com/google/cloud/vision/v1/ImageName.java",
			},
			want: []string{
				"google-cloud-vision/src/main/resources/META-INF/native-image/reflect-config.json",
				"google-cloud-vision/src/test/java/com/google/cloud/vision/it/ITSystemTest.java",
				"google-cloud-vision/src/test/resources/placeholder.txt",
				"proto-google-cloud-vision-v1/src/main/java/com/google/cloud/vision/v1/ImageName.java",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := tidyKeep(test.keep)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeriveLastReleasedVersion(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
	}{
		{input: "1.2.0-SNAPSHOT", want: "1.1.0"},
		{input: "1.10.0-SNAPSHOT", want: "1.9.0"},
		{input: "0.87.0-SNAPSHOT", want: "0.86.0"},
		{input: "0.0.1-SNAPSHOT", want: "0.0.0"},
		{input: "1.10.1-SNAPSHOT", want: "1.10.0"},
		{input: "0.214.0-beta-SNAPSHOT", want: "0.213.0-beta"},
		{input: "0.214.0-beta", want: "0.214.0-beta"},
		{input: "1.2.3", want: "1.2.3"},
	} {
		t.Run(test.input, func(t *testing.T) {
			got, err := deriveLastReleasedVersion(test.input)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeriveLastReleasedVersion_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:    "invalid version",
			input:   "1.invalid.0-SNAPSHOT",
			wantErr: semver.ErrInvalidVersion,
		},
		{
			name:    "v1.0.0 snapshot",
			input:   "1.0.0-SNAPSHOT",
			wantErr: ErrCannotDeriveReleasedVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := deriveLastReleasedVersion(test.input)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestValidate_GlobalConfig(t *testing.T) {
	cfg := &config.Config{
		Default: &config.Default{
			Java: &config.JavaDefault{
				LibrariesBOMVersion: "1.2.3",
			},
		},
		Libraries: []*config.Library{
			{Name: "google-cloud-java", Version: "1.2.3"},
			{Name: "google-cloud-pom-parent", Version: "1.2.3"},
		},
	}
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_GlobalConfigError(t *testing.T) {
	for _, test := range []struct {
		name    string
		def     *config.Default
		wantErr error
	}{
		{
			name:    "nil default",
			def:     nil,
			wantErr: errBOMVersionMissing,
		},
		{
			name: "empty bom version",
			def: &config.Default{
				Java: &config.JavaDefault{
					LibrariesBOMVersion: "",
				},
			},
			wantErr: errBOMVersionMissing,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{
				Default: test.def,
				Libraries: []*config.Library{
					{Name: "google-cloud-java", Version: "1.2.3"},
					{Name: "google-cloud-pom-parent", Version: "1.2.3"},
				},
			}
			got := Validate(cfg)
			if !errors.Is(got, test.wantErr) {
				t.Errorf("Validate() error = %v, wantErr %v", got, test.wantErr)
			}
		})
	}
}

func TestDefaultOutput(t *testing.T) {
	for _, test := range []struct {
		name          string
		libName       string
		defaultOutput string
		want          string
	}{
		{
			name:          "standard",
			libName:       "secretmanager",
			defaultOutput: "packages",
			want:          "packages/java-secretmanager",
		},
		{
			name:          "empty default",
			libName:       "secretmanager",
			defaultOutput: "",
			want:          "java-secretmanager",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := DefaultOutput(test.libName, test.defaultOutput)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFillDefaultJava(t *testing.T) {
	defaults := &config.Default{
		Java: &config.JavaDefault{
			CustomGroupIDs: map[string]string{
				"google/shopping":  "com.google.shopping",
				"google/exact/v1":  "com.google.exact",
				"google/maps":      "com.google.maps",
				"google/ads":       "com.google.api-ads",
				"google/analytics": "com.google.analytics",
			},
		},
	}
	for _, test := range []struct {
		name     string
		lib      *config.Library
		defaults *config.Default
		want     *config.Library
	}{
		{
			name: "shopping library",
			lib: &config.Library{
				Name: "shopping-merchant-issue-resolution",
				APIs: []*config.API{
					{Path: "google/shopping/merchant/issueresolution/v1"},
					{Path: "google/shopping/merchant/issueresolution/v1beta"},
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "shopping-merchant-issue-resolution",
				APIs: []*config.API{
					{Path: "google/shopping/merchant/issueresolution/v1"},
					{Path: "google/shopping/merchant/issueresolution/v1beta"},
				},
				Java: &config.JavaModule{
					GroupID: "com.google.shopping",
				},
			},
		},
		{
			name: "do not override custom artifact id",
			lib: &config.Library{
				Name: "custom-shopping",
				APIs: []*config.API{
					{Path: "google/shopping/merchant/issueresolution/v1"},
					{Path: "google/shopping/merchant/issueresolution/v1beta"},
				},
				Java: &config.JavaModule{
					ArtifactID: "custom-shopping-id",
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "custom-shopping",
				APIs: []*config.API{
					{Path: "google/shopping/merchant/issueresolution/v1"},
					{Path: "google/shopping/merchant/issueresolution/v1beta"},
				},
				Java: &config.JavaModule{
					ArtifactID: "custom-shopping-id",
					GroupID:    "com.google.shopping",
				},
			},
		},
		{
			name: "maps library",
			lib: &config.Library{
				Name: "maps-routeoptimization",
				APIs: []*config.API{{Path: "google/maps/routeoptimization/v1"}},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "maps-routeoptimization",
				APIs: []*config.API{{Path: "google/maps/routeoptimization/v1"}},
				Java: &config.JavaModule{
					GroupID: "com.google.maps",
				},
			},
		},
		{
			name: "ads library",
			lib: &config.Library{
				Name: "admanager",
				APIs: []*config.API{{Path: "google/ads/admanager/v1"}},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "admanager",
				APIs: []*config.API{{Path: "google/ads/admanager/v1"}},
				Java: &config.JavaModule{
					GroupID: "com.google.api-ads",
				},
			},
		},
		{
			name: "analytics library",
			lib: &config.Library{
				Name: "analytics-admin",
				APIs: []*config.API{
					{Path: "google/analytics/admin/v1beta"},
					{Path: "google/analytics/admin/v1alpha"},
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "analytics-admin",
				APIs: []*config.API{
					{Path: "google/analytics/admin/v1beta"},
					{Path: "google/analytics/admin/v1alpha"},
				},
				Java: &config.JavaModule{
					GroupID: "com.google.analytics",
				},
			},
		},
		{
			name: "do not fill if group id already set",
			lib: &config.Library{
				Name: "common-protos",
				APIs: []*config.API{
					{Path: "google/shopping/type"},
				},
				Java: &config.JavaModule{
					GroupID: "com.google.api.grpc",
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "common-protos",
				APIs: []*config.API{
					{Path: "google/shopping/type"},
				},
				Java: &config.JavaModule{
					GroupID: "com.google.api.grpc",
				},
			},
		},
		{
			name: "prefix match respects path segment boundaries",
			lib: &config.Library{
				Name: "shopping-foo",
				APIs: []*config.API{
					{Path: "google/shopping-foo/v1"},
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "shopping-foo",
				APIs: []*config.API{
					{Path: "google/shopping-foo/v1"},
				},
				Java: &config.JavaModule{},
			},
		},
		{
			name: "no matching api prefix leaves group id empty",
			lib: &config.Library{
				Name: "unknown",
				APIs: []*config.API{{Path: "google/unknown/v1"}},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "unknown",
				APIs: []*config.API{{Path: "google/unknown/v1"}},
				Java: &config.JavaModule{},
			},
		},
		{
			name: "library does not change with nil map",
			lib: &config.Library{
				Name: "lib",
				APIs: []*config.API{{Path: "google/example/v1"}},
			},
			defaults: &config.Default{
				Java: &config.JavaDefault{},
			},
			want: &config.Library{
				Name: "lib",
				APIs: []*config.API{{Path: "google/example/v1"}},
				Java: &config.JavaModule{},
			},
		},
		{
			name: "api path exact match",
			lib: &config.Library{
				Name: "exact",
				APIs: []*config.API{
					{Path: "google/exact/v1"},
				},
			},
			defaults: defaults,
			want: &config.Library{
				Name: "exact",
				APIs: []*config.API{
					{Path: "google/exact/v1"},
				},
				Java: &config.JavaModule{
					GroupID: "com.google.exact",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := FillDefaultJava(test.lib, test.defaults)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
