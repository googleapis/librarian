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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestWriteScaffoldFiles(t *testing.T) {
	googleapisDir := t.TempDir()
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/modelarmor/v1/BUILD.bazel"), `load("@com_google_googleapis_imports//:imports.bzl", "cc_grpc_library", "cc_proto_library")

cc_proto_library(
    name = "modelarmor_cc_proto",
    deps = [":modelarmor_proto"],
)

cc_grpc_library(
    name = "modelarmor_cc_grpc",
    srcs = [":modelarmor_proto"],
    grpc_only = True,
    deps = [":modelarmor_cc_proto"],
)
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/sql/v1/BUILD.bazel"), `load("@com_google_googleapis_imports//:imports.bzl", "cc_proto_library")

cc_proto_library(
    name = "sql_cc_proto",
    deps = [":sql_proto"],
)
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/speech/v1/BUILD.bazel"), `cc_grpc_library(
    name = "speech_cc_grpc",
)
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/speech/v2/BUILD.bazel"), `cc_grpc_library(
    name = "speech_cc_grpc",
)
`)

	for _, test := range []struct {
		name           string
		repo           string
		library        *config.Library
		jobs           []serviceJob
		meta           *serviceYAMLMetadata
		wantReadme     string
		wantBuild      string
		wantCMake      string
		wantMainDox    string
		wantOmitMainDx bool
	}{
		{
			name: "standard GA library without quickstart",
			library: &config.Library{
				Name:          "modelarmor",
				Output:        "google/cloud/modelarmor",
				CopyrightYear: "2026",
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
				},
			},
			jobs: []serviceJob{
				{
					svc: &config.CppService{
						ServiceProtoPath: "google/cloud/modelarmor/v1/service.proto",
						ProductPath:      "google/cloud/modelarmor/v1",
					},
					outDir:      "google/cloud/modelarmor/v1",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/modelarmor/v1",
				},
			},
			meta: &serviceYAMLMetadata{
				Title:            "Model Armor API",
				Description:      "Protects AI applications from prompt injection.",
				DocumentationURI: "https://cloud.google.com/model-armor/docs",
			},
			wantReadme: `# Model Armor API C++ Client Library

This directory contains an idiomatic C++ client library for the
[Model Armor API][cloud-service-docs].

Protects AI applications from prompt injection.

While this library is **GA**, please note that the Google Cloud C++ client
libraries do **not** follow [Semantic Versioning](https://semver.org/).

## More Information

- Official documentation about the [Model Armor API][cloud-service-docs] service
- [Reference doxygen documentation][doxygen-link] for each release of this
  client library
- Detailed header comments in our [public ` + "`.h`" + `][source-link] files

[cloud-service-docs]: https://cloud.google.com/model-armor/docs
[doxygen-link]: https://cloud.google.com/cpp/docs/reference/modelarmor/latest/
[source-link]: https://github.com/googleapis/google-cloud-cpp/tree/main/google/cloud/modelarmor
`,
			wantBuild: `# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

load("//bazel:gapic.bzl", "cc_gapic_library")

package(default_visibility = ["//visibility:private"])

licenses(["notice"])  # Apache 2.0

service_dirs = ["v1/"]

googleapis_deps = [
    "@googleapis//google/cloud/modelarmor/v1:modelarmor_cc_grpc",
]

cc_gapic_library(
    name = "modelarmor",
    googleapis_deps = googleapis_deps,
    service_dirs = service_dirs,
)
`,
			wantCMake: `# ~~~
# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ~~~

include(GoogleCloudCppLibrary)

google_cloud_cpp_add_gapic_library(
    modelarmor "Model Armor API"
    SERVICE_DIRS "v1/")
`,
			wantMainDox: `/*!

@mainpage Model Armor API C++ Client Library

An idiomatic C++ client library for the [Model Armor API][cloud-service-docs].

Protects AI applications from prompt injection.

While this library is **GA**, please note that the Google Cloud C++ client
libraries do **not** follow [Semantic Versioning](https://semver.org/).

@tableofcontents{HTML:2}

## Main classes

<!-- inject-client-list-start -->
<!-- inject-client-list-end -->

## More Information

- @ref common-error-handling - describes how the library reports errors.
- @ref modelarmor-override-endpoint - describes how to override the default
  endpoint.
- @ref modelarmor-override-authentication - describes how to change the
  authentication credentials used by the library.
- @ref modelarmor-override-retry - describes how to change the default retry
  policies.
- @ref modelarmor-env - describes environment variables that can configure the
  behavior of the library.
- @ref modelarmor-override-universe-domain - describes how to override the default universe domain.

[cloud-service-docs]: https://cloud.google.com/model-armor/docs

*/
`,
		},
		{
			name: "experimental REST-only library with overrides, custom repo, and fallback metadata",
			repo: "custom-org/google-cloud-cpp",
			library: &config.Library{
				Name:   "sql",
				Output: "google/cloud/sql",
				Cpp: &config.CppLibrary{
					GenerateScaffold:    new(true),
					BazelDeps:           []string{"@googleapis//custom/sql/v1:sql_cc_proto"},
					AdditionalBazelDeps: []string{"//google/cloud:google_cloud_cpp_rest_internal"},
					CrossLibDeps:        []string{"common", "location"},
					OmitDocDir:          true,
				},
			},
			jobs: []serviceJob{
				{
					svc: &config.CppService{
						ServiceProtoPath:      "google/cloud/sql/v1/sql.proto",
						ProductPath:           "google/cloud/sql",
						CopyrightYear:         "2024",
						Experimental:          true,
						GenerateRestTransport: true,
						GenerateGrpcTransport: new(false),
					},
					outDir:      "google/cloud/sql",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/sql/v1",
				},
			},
			meta:           nil,
			wantOmitMainDx: true,
			wantReadme: `# sql C++ Client Library

:construction:

This directory contains an idiomatic C++ client library for the
[sql][cloud-service-docs].

This library is **experimental**. Its APIs are subject to change without notice.

Please, note that the Google Cloud C++ client libraries do **not** follow
[Semantic Versioning](https://semver.org/).

## More Information

- Official documentation about the [sql][cloud-service-docs] service
- [Reference doxygen documentation][doxygen-link] for each release of this
  client library
- Detailed header comments in our [public ` + "`.h`" + `][source-link] files

[cloud-service-docs]: https://cloud.google.com/sql
[doxygen-link]: https://cloud.google.com/cpp/docs/reference/sql/latest/
[source-link]: https://github.com/custom-org/google-cloud-cpp/tree/main/google/cloud/sql
`,
			wantBuild: `# Copyright 2024 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

load("//bazel:gapic.bzl", "cc_gapic_library")

package(default_visibility = ["//visibility:private"])

licenses(["notice"])  # Apache 2.0

service_dirs = [""]

googleapis_deps = [
    "@googleapis//custom/sql/v1:sql_cc_proto",
]

cc_gapic_library(
    name = "sql",
    additional_deps = [
        "//google/cloud:google_cloud_cpp_rest_internal",
        "//google/cloud:google_cloud_cpp_rest_protobuf_internal",
    ],
    experimental = True,
    googleapis_deps = googleapis_deps,
    service_dirs = service_dirs,
)
`,
			wantCMake: `# ~~~
# Copyright 2024 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ~~~

include(GoogleCloudCppLibrary)

google_cloud_cpp_add_gapic_library(
    sql "sql"
    EXPERIMENTAL
    REST_TRANSPORT
    SERVICE_DIRS "__EMPTY__"
    CROSS_LIB_DEPS "common" "location")
`,
		},
		{
			name: "multi-service library sorts service_dirs and deps",
			library: &config.Library{
				Name:          "speech",
				Output:        "google/cloud/speech",
				CopyrightYear: "2025",
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
				},
			},
			jobs: []serviceJob{
				{
					svc: &config.CppService{
						ServiceProtoPath: "google/cloud/speech/v2/cloud_speech.proto",
						ProductPath:      "google/cloud/speech/v2",
					},
					outDir:      "google/cloud/speech/v2",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/speech/v2",
				},
				{
					svc: &config.CppService{
						ServiceProtoPath: "google/cloud/speech/v1/cloud_speech.proto",
						ProductPath:      "google/cloud/speech/v1",
					},
					outDir:      "google/cloud/speech/v1",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/speech/v1",
				},
			},
			meta: &serviceYAMLMetadata{
				Title:            "Cloud Speech-to-Text API",
				DocumentationURI: "https://cloud.google.com/speech-to-text/docs",
			},
			wantReadme: `# Cloud Speech-to-Text API C++ Client Library

This directory contains an idiomatic C++ client library for the
[Cloud Speech-to-Text API][cloud-service-docs].

While this library is **GA**, please note that the Google Cloud C++ client
libraries do **not** follow [Semantic Versioning](https://semver.org/).

## More Information

- Official documentation about the [Cloud Speech-to-Text API][cloud-service-docs] service
- [Reference doxygen documentation][doxygen-link] for each release of this
  client library
- Detailed header comments in our [public ` + "`.h`" + `][source-link] files

[cloud-service-docs]: https://cloud.google.com/speech-to-text/docs
[doxygen-link]: https://cloud.google.com/cpp/docs/reference/speech/latest/
[source-link]: https://github.com/googleapis/google-cloud-cpp/tree/main/google/cloud/speech
`,
			wantBuild: `# Copyright 2025 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

load("//bazel:gapic.bzl", "cc_gapic_library")

package(default_visibility = ["//visibility:private"])

licenses(["notice"])  # Apache 2.0

service_dirs = [
    "v1/",
    "v2/",
]

googleapis_deps = [
    "@googleapis//google/cloud/speech/v1:speech_cc_grpc",
    "@googleapis//google/cloud/speech/v2:speech_cc_grpc",
]

cc_gapic_library(
    name = "speech",
    googleapis_deps = googleapis_deps,
    service_dirs = service_dirs,
)
`,
			wantCMake: `# ~~~
# Copyright 2025 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ~~~

include(GoogleCloudCppLibrary)

google_cloud_cpp_add_gapic_library(
    speech "Cloud Speech-to-Text API"
    SERVICE_DIRS "v1/" "v2/")
`,
			wantMainDox: `/*!

@mainpage Cloud Speech-to-Text API C++ Client Library

An idiomatic C++ client library for the [Cloud Speech-to-Text API][cloud-service-docs].

While this library is **GA**, please note that the Google Cloud C++ client
libraries do **not** follow [Semantic Versioning](https://semver.org/).

@tableofcontents{HTML:2}

## Main classes

<!-- inject-client-list-start -->
<!-- inject-client-list-end -->

## More Information

- @ref common-error-handling - describes how the library reports errors.
- @ref speech-override-endpoint - describes how to override the default
  endpoint.
- @ref speech-override-authentication - describes how to change the
  authentication credentials used by the library.
- @ref speech-override-retry - describes how to change the default retry
  policies.
- @ref speech-env - describes environment variables that can configure the
  behavior of the library.
- @ref speech-override-universe-domain - describes how to override the default universe domain.

[cloud-service-docs]: https://cloud.google.com/speech-to-text/docs

*/
`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			runDir := t.TempDir()
			t.Chdir(runDir)

			if err := writeScaffoldFiles(test.repo, test.library, test.jobs, test.meta); err != nil {
				t.Fatal(err)
			}

			if _, err := os.Stat(filepath.Join(test.library.Output, "quickstart")); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("quickstart directory should not be created, stat err = %v", err)
			}

			for _, check := range []struct {
				rel  string
				want string
			}{
				{"README.md", test.wantReadme},
				{"BUILD.bazel", test.wantBuild},
				{"CMakeLists.txt", test.wantCMake},
			} {
				got, err := os.ReadFile(filepath.Join(test.library.Output, check.rel))
				if err != nil {
					t.Fatalf("reading %s: %v", check.rel, err)
				}
				if diff := cmp.Diff(check.want, string(got)); diff != "" {
					t.Errorf("%s mismatch (-want +got):\n%s", check.rel, diff)
				}
			}

			mainDoxPath := filepath.Join(test.library.Output, "doc", "main.dox")
			gotMainDox, err := os.ReadFile(mainDoxPath)
			if test.wantOmitMainDx {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no doc/main.dox when OmitDocDir=true, err = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("reading doc/main.dox: %v", err)
			}
			if diff := cmp.Diff(test.wantMainDox, string(gotMainDox)); diff != "" {
				t.Errorf("doc/main.dox mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWriteScaffoldFiles_EnabledAndDisabledViaArtifacts(t *testing.T) {
	googleapisDir := t.TempDir()
	yamlPath := filepath.Join(googleapisDir, "google/cloud/alpha/v1/alpha_v1.yaml")
	writeTestFile(t, yamlPath, `type: google.api.Service
name: alpha.googleapis.com
title: Alpha Service
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/alpha/v1/BUILD.bazel"), `cc_grpc_library(
    name = "alpha_cc_grpc",
)
`)

	for _, test := range []struct {
		name             string
		generateScaffold *bool
		wantFiles        bool
	}{
		{
			name:             "omitted generate_scaffold",
			generateScaffold: nil,
		},
		{
			name:             "explicit false generate_scaffold",
			generateScaffold: new(false),
		},
		{
			name:             "explicit true generate_scaffold",
			generateScaffold: new(true),
			wantFiles:        true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			runDir := t.TempDir()
			t.Chdir(runDir)

			lib := &config.Library{
				Name:   "alpha",
				Output: "google/cloud/alpha",
				Cpp: &config.CppLibrary{
					GenerateScaffold: test.generateScaffold,
				},
			}
			jobs := []serviceJob{
				{
					svc:          &config.CppService{ServiceProtoPath: "google/cloud/alpha/v1/alpha.proto"},
					outDir:       "google/cloud/alpha/v1",
					diskYAMLPath: yamlPath,
					primaryRoot:  googleapisDir,
					protoDir:     "google/cloud/alpha/v1",
				},
			}
			if err := generateLibraryArtifacts(&config.Config{}, lib, jobs); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{"README.md", "BUILD.bazel", "CMakeLists.txt", "doc/main.dox"} {
				_, err := os.Stat(filepath.Join(lib.Output, rel))
				if test.wantFiles && err != nil {
					t.Errorf("expected scaffold file %s when enabled: %v", rel, err)
				}
				if !test.wantFiles && !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no scaffold file %s when disabled, err = %v", rel, err)
				}
			}
		})
	}
}

func TestWriteScaffoldFiles_Error(t *testing.T) {
	googleapisDir := t.TempDir()
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/loadonly/v1/BUILD.bazel"), `load("@com_google_googleapis_imports//:imports.bzl", "cc_grpc_library")
`)
	writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/ok/v1/BUILD.bazel"), `cc_grpc_library(
    name = "ok_cc_grpc",
)
`)

	for _, test := range []struct {
		name    string
		library *config.Library
		jobs    []serviceJob
		wantErr error
	}{
		{
			name:    "empty service jobs",
			library: &config.Library{Name: "empty", Output: "google/cloud/empty"},
			jobs:    nil,
			wantErr: ErrNoServices,
		},
		{
			name:    "missing BUILD.bazel without bazel_deps",
			library: &config.Library{Name: "missing", Output: "google/cloud/missing", Cpp: &config.CppLibrary{}},
			jobs: []serviceJob{
				{
					svc:         &config.CppService{ServiceProtoPath: "google/cloud/missing/v1/missing.proto"},
					outDir:      "google/cloud/missing/v1",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/missing/v1",
				},
			},
			wantErr: ErrMissingBazelTarget,
		},
		{
			name:    "BUILD.bazel only loads rule without invocation",
			library: &config.Library{Name: "loadonly", Output: "google/cloud/loadonly", Cpp: &config.CppLibrary{}},
			jobs: []serviceJob{
				{
					svc:         &config.CppService{ServiceProtoPath: "google/cloud/loadonly/v1/s.proto"},
					outDir:      "google/cloud/loadonly/v1",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/loadonly/v1",
				},
			},
			wantErr: ErrMissingBazelTarget,
		},
		{
			name:    "service outDir outside library output",
			library: &config.Library{Name: "ok", Output: "google/cloud/ok", Cpp: &config.CppLibrary{}},
			jobs: []serviceJob{
				{
					svc:         &config.CppService{ServiceProtoPath: "google/cloud/ok/v1/s.proto"},
					outDir:      "google/cloud/other/v1",
					primaryRoot: googleapisDir,
					protoDir:    "google/cloud/ok/v1",
				},
			},
			wantErr: ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			runDir := t.TempDir()
			t.Chdir(runDir)
			gotErr := writeScaffoldFiles("", test.library, test.jobs, nil)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("writeScaffoldFiles() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}

	t.Run("symlinked doc directory rejects all scaffold writes", func(t *testing.T) {
		workspace := t.TempDir()
		outside := t.TempDir()
		t.Chdir(workspace)

		if err := os.MkdirAll("google/cloud/ok", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, "google/cloud/ok/doc"); err != nil {
			t.Fatal(err)
		}

		lib := &config.Library{
			Name:   "ok",
			Output: "google/cloud/ok",
			Cpp:    &config.CppLibrary{GenerateScaffold: new(true)},
		}
		jobs := []serviceJob{
			{
				svc:         &config.CppService{ServiceProtoPath: "google/cloud/ok/v1/s.proto"},
				outDir:      "google/cloud/ok/v1",
				primaryRoot: googleapisDir,
				protoDir:    "google/cloud/ok/v1",
			},
		}
		gotErr := writeScaffoldFiles("", lib, jobs, nil)
		if !errors.Is(gotErr, ErrInvalidProductPath) {
			t.Fatalf("writeScaffoldFiles() error = %v, wantErr %v", gotErr, ErrInvalidProductPath)
		}
		for _, rel := range []string{"README.md", "BUILD.bazel", "CMakeLists.txt"} {
			if _, err := os.Stat(filepath.Join(lib.Output, rel)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("pre-validation should reject %s write before writing, err = %v", rel, err)
			}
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

func TestParseBazelTarget(t *testing.T) {
	for _, test := range []struct {
		name     string
		content  string
		ruleName string
		want     string
		wantOK   bool
	}{
		{
			name: "extracts cc_grpc_library ignoring load and comments",
			content: `load("@com_google_googleapis_imports//:imports.bzl", "cc_grpc_library", "cc_proto_library")

# cc_grpc_library(name = "commented_out")
cc_proto_library(
    name = "foo_cc_proto",
    deps = [":foo_proto"],
)

cc_grpc_library(
    name = 'foo_cc_grpc', # (paren in comment)
    srcs = [":foo_proto"],
    grpc_only = True,
    deps = [":foo_cc_proto"],
)
`,
			ruleName: "cc_grpc_library",
			want:     "foo_cc_grpc",
			wantOK:   true,
		},
		{
			name:     "handles parentheses inside string attribute",
			content:  "cc_proto_library(\n    # note (ignored)\n    tags = [\"(ignored)\"],\n    name = \"bar_cc_proto\",\n)\n",
			ruleName: "cc_proto_library",
			want:     "bar_cc_proto",
			wantOK:   true,
		},
		{
			name:     "returns false on unclosed rule",
			content:  "cc_grpc_library(\n    name = \"unclosed\"",
			ruleName: "cc_grpc_library",
			wantOK:   false,
		},
		{
			name: "handles hash comment and triple-quoted string before real name",
			content: `cc_proto_library(
    # name = "commented_name",
    tags = ["""multiline )
name = "inside_triple"
"""],
    name = "real_cc_proto",
)
`,
			ruleName: "cc_proto_library",
			want:     "real_cc_proto",
			wantOK:   true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, ok := parseBazelTarget(test.content, test.ruleName)
			if ok != test.wantOK {
				t.Fatalf("parseBazelTarget() ok = %v, want %v (got %q)", ok, test.wantOK, got)
			}
			if !strings.EqualFold(got, test.want) || got != test.want {
				t.Errorf("parseBazelTarget() = %q, want %q", got, test.want)
			}
		})
	}

	t.Run("prefers target matching proto stem when multiple rules exist", func(t *testing.T) {
		content := `cc_proto_library(
    name = "other_cc_proto",
    deps = [":other_proto"],
)

cc_proto_library(
    name = "target_cc_proto",
    deps = [":target_proto"],
)
`
		got, ok := parseBazelTargetForProto(content, "cc_proto_library", "target")
		if !ok || got != "target_cc_proto" {
			t.Errorf("parseBazelTargetForProto() = (%q, %v), want (\"target_cc_proto\", true)", got, ok)
		}
	})

	t.Run("resolves AdditionalProtoFiles bazel deps and preserves main.dox inject markers", func(t *testing.T) {
		googleapisDir := t.TempDir()
		runDir := t.TempDir()
		t.Chdir(runDir)

		writeTestFile(t, filepath.Join(googleapisDir, "google/cloud/foo/v1/BUILD.bazel"), `cc_grpc_library(
    name = "foo_cc_grpc",
    srcs = [":foo_proto"],
)
`)
		writeTestFile(t, filepath.Join(googleapisDir, "grafeas/v1/BUILD.bazel"), `cc_grpc_library(
    name = "grafeas_cc_grpc",
    srcs = [":grafeas_proto"],
)
`)
		writeTestFile(t, filepath.Join("google/cloud/foo/doc/main.dox"), `/*!
<!-- inject-client-list-start -->
- [FooClient](@ref google::cloud::foo_v1::FooClient)
<!-- inject-client-list-end -->
*/
`)

		lib := &config.Library{
			Name:          "foo",
			Output:        "google/cloud/foo",
			CopyrightYear: "2026",
			Cpp:           &config.CppLibrary{GenerateScaffold: new(true)},
		}
		jobs := []serviceJob{
			{
				svc: &config.CppService{
					ServiceProtoPath:     "google/cloud/foo/v1/foo.proto",
					AdditionalProtoFiles: []string{"grafeas/v1/grafeas.proto"},
					ProductPath:          "google/cloud/foo/v1",
				},
				outDir:      "google/cloud/foo/v1",
				primaryRoot: googleapisDir,
				protoDir:    "google/cloud/foo/v1",
			},
		}
		if err := writeScaffoldFiles("", lib, jobs, nil); err != nil {
			t.Fatal(err)
		}
		gotBuild, err := os.ReadFile("google/cloud/foo/BUILD.bazel")
		if err != nil {
			t.Fatal(err)
		}
		for _, wantDep := range []string{
			"@googleapis//google/cloud/foo/v1:foo_cc_grpc",
			"@googleapis//grafeas/v1:grafeas_cc_grpc",
		} {
			if !strings.Contains(string(gotBuild), wantDep) {
				t.Errorf("BUILD.bazel missing dep %q:\n%s", wantDep, string(gotBuild))
			}
		}
		gotMainDox, err := os.ReadFile("google/cloud/foo/doc/main.dox")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(gotMainDox), "[FooClient](@ref google::cloud::foo_v1::FooClient)") {
			t.Errorf("main.dox lost injected client list:\n%s", string(gotMainDox))
		}
	})
}
