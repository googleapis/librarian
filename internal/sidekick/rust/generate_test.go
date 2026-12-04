// Copyright 2025 Google LLC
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

package rust

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	libconfig "github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
)

var (
	testdataDir, _      = filepath.Abs("../../testdata")
	localTestdataDir, _ = filepath.Abs("testdata")
	expectedInNosvc     = []string{
		"README.md",
		"Cargo.toml",
		path.Join("src", "lib.rs"),
		path.Join("src", "model.rs"),
		path.Join("src", "model", "debug.rs"),
		path.Join("src", "model", "deserialize.rs"),
		path.Join("src", "model", "serialize.rs"),
	}
	expectedInCrate = append(expectedInNosvc,
		path.Join("src", "builder.rs"),
		path.Join("src", "client.rs"),
		path.Join("src", "tracing.rs"),
		path.Join("src", "transport.rs"),
		path.Join("src", "stub.rs"),
		path.Join("src", "stub", "dynamic.rs"),
	)
	expectedInClient = []string{
		path.Join("mod.rs"),
		path.Join("model.rs"),
		path.Join("model", "debug.rs"),
		path.Join("model", "deserialize.rs"),
		path.Join("model", "serialize.rs"),
		path.Join("builder.rs"),
		path.Join("client.rs"),
		path.Join("tracing.rs"),
		path.Join("transport.rs"),
		path.Join("stub.rs"),
		path.Join("stub", "dynamic.rs"),
	}
	unexpectedInClient = []string{
		"README.md",
		"Cargo.toml",
		path.Join("src", "lib.rs"),
	}
	expectedInModule = []string{
		path.Join("mod.rs"),
		path.Join("debug.rs"),
		path.Join("deserialize.rs"),
		path.Join("serialize.rs"),
	}
	// The test search for API Version comments in the 50 lines prior
	// to the first #[cfg(feature = "${thing}")].
	versionDistance = 50
)

func TestCodecError(t *testing.T) {
	outDir := t.TempDir()

	goodConfig := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecOpenAPI,
		ServiceConfig:       path.Join(testdataDir, "googleapis/google/cloud/secretmanager/v1/secretmanager_v1.yaml"),
		SpecificationSource: path.Join(testdataDir, "secretmanager_openapi_v1.json"),
		Codec: map[string]string{
			"package:wkt": "source=google.protobuf,package=google-cloud-wkt",
		},
	}

	errorConfig := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecOpenAPI,
		ServiceConfig:       path.Join(testdataDir, "googleapis/google/cloud/secretmanager/v1/secretmanager_v1.yaml"),
		SpecificationSource: path.Join(testdataDir, "secretmanager_openapi_v1.json"),
		Codec: map[string]string{
			"--invalid--": "--invalid--",
		},
	}
	model, err := parser.CreateModel(errorConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model.Filter(nil), outDir, errorConfig); err == nil {
		t.Errorf("expected an error with invalid Codec options")
	}

	if err := GenerateStorage(t.Context(), outDir, model.Filter(nil), errorConfig, model.Filter(nil), goodConfig); err == nil {
		t.Errorf("expected an error with invalid Codec options for storage")
	}
	if err := GenerateStorage(t.Context(), outDir, model.Filter(nil), goodConfig, model.Filter(nil), errorConfig); err == nil {
		t.Errorf("expected an error with invalid Codec options for control")
	}
}

func TestRustFromOpenAPI(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecOpenAPI,
		ServiceConfig:       path.Join(testdataDir, "googleapis/google/cloud/secretmanager/v1/secretmanager_v1.yaml"),
		SpecificationSource: path.Join(testdataDir, "secretmanager_openapi_v1.json"),
		Codec: map[string]string{
			"package:wkt": "source=google.protobuf,package=google-cloud-wkt",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}
	for _, expected := range expectedInCrate {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	importsModelModules(t, path.Join(outDir, "src", "model.rs"))
}

func TestRustFromDiscovery(t *testing.T) {
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecDiscovery,
		ServiceConfig:       path.Join(testdataDir, "googleapis/google/cloud/compute/v1/small-compute_v1.yaml"),
		SpecificationSource: path.Join(testdataDir, "discovery/small-compute.v1.json"),
		Codec: map[string]string{
			"package:wkt":          "source=google.protobuf,package=google-cloud-wkt",
			"per-service-features": "true",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}
	for _, expected := range expectedInCrate {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	importsModelModules(t, path.Join(outDir, "src", "model.rs"))
	checkApiVersionComments(t, outDir)
}

func TestRustFromDiscoveryWithLro(t *testing.T) {
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecDiscovery,
		ServiceConfig:       path.Join(testdataDir, "googleapis/google/cloud/compute/v1/compute_v1.yaml"),
		SpecificationSource: path.Join(testdataDir, "discovery/small-compute.v1.json"),
		Codec: map[string]string{
			"package:wkt":          "source=google.protobuf,package=google-cloud-wkt",
			"per-service-features": "true",
		},
		Discovery: &api.Discovery{
			OperationID: ".google.cloud.compute.v1.Operation",
			Pollers: []*api.Poller{
				{
					Prefix:   "compute/v1/projects/{project}/zones/{zone}",
					MethodID: ".google.cloud.compute.v1.zoneOperations.get",
				},
				{
					Prefix:   "compute/v1/projects/{project}/regions/{region}",
					MethodID: ".google.cloud.compute.v1.regionOperations.get",
				},
				{
					Prefix:   "compute/v1/projects/{project}",
					MethodID: ".google.cloud.compute.v1.globalOperations.get",
				},
				{
					Prefix:   "compute/v1/",
					MethodID: ".google.cloud.compute.v1.globalOrganizationOperations.get",
				},
			},
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}
	for _, expected := range expectedInCrate {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	contentBytes, err := os.ReadFile(path.Join(outDir, "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	contents := string(contentBytes)
	got := extractBlock(t, contents, fmt.Sprintf("\n%s", lroOperationFeature), " = []\n")
	want := fmt.Sprintf("\n%s = []\n", lroOperationFeature)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s\n====\n%s", diff, contents)
	}
	got = extractBlock(t, contents, "\nautoscalers = ", "]\n")
	want = fmt.Sprintf("\nautoscalers = [\"%s\", ]\n", lroOperationFeature)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s\n====\n%s", diff, contents)
	}
}

func TestRustFromProtobuf(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
		SpecificationSource: "google/cloud/secretmanager/v1",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: path.Join(testdataDir, "googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"package:wkt":                   "source=google.protobuf,package=google-cloud-wkt",
			"package:google-cloud-api":      "source=google.api,package=google-cloud-api",
			"package:google-cloud-location": "source=google.cloud.location,package=google-cloud-location",
			"package:google-cloud-iam-v1":   "source=google.iam.v1,package=google-cloud-iam-v1",
			"package:google-cloud-type":     "source=google.type,package=google-cloud-type",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}
	for _, expected := range expectedInCrate {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	importsModelModules(t, path.Join(outDir, "src", "model.rs"))
}

func TestRustClient(t *testing.T) {
	requireProtoc(t)
	for _, override := range []string{"http-client", "grpc-client"} {
		outDir := t.TempDir()

		cfg := &parser.ModelConfig{
			SpecificationFormat: libconfig.SpecProtobuf,
			ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
			SpecificationSource: "google/cloud/secretmanager/v1",
			Source: &sources.SourceConfig{
				Sources: &sources.Sources{
					Googleapis: path.Join(testdataDir, "googleapis"),
				},
				ActiveRoots: []string{"googleapis"},
			},
			Codec: map[string]string{
				"copyright-year":                "2025",
				"template-override":             path.Join("templates", override),
				"package:wkt":                   "source=google.protobuf,package=google-cloud-wkt",
				"package:google-cloud-api":      "source=google.api,package=google-cloud-api",
				"package:google-cloud-location": "source=google.cloud.location,package=google-cloud-location",
				"package:google-cloud-iam-v1":   "source=google.iam.v1,package=google-cloud-iam-v1",
				"package:google-cloud-type":     "source=google.type,package=google-cloud-type",
			},
		}
		model, err := parser.CreateModel(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := Generate(t.Context(), model, outDir, cfg); err != nil {
			t.Fatal(err)
		}
		for _, expected := range expectedInClient {
			filename := path.Join(outDir, expected)
			stat, err := os.Stat(filename)
			if errors.Is(err, fs.ErrNotExist) {
				t.Errorf("missing %s: %s", filename, err)
			}
			if stat.Mode().Perm()|0o666 != 0o666 {
				t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
			}
		}
		for _, unexpected := range unexpectedInClient {
			filename := path.Join(outDir, unexpected)
			if stat, err := os.Stat(filename); err == nil {
				t.Errorf("did not expect file %s, got=%v", unexpected, stat)
			}
		}
		importsModelModules(t, path.Join(outDir, "model.rs"))
	}
}

func TestRustNosvc(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
		SpecificationSource: "google/cloud/secretmanager/v1",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: path.Join(testdataDir, "googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"copyright-year":                "2025",
			"template-override":             path.Join("templates", "nosvc"),
			"package:wkt":                   "source=google.protobuf,package=google-cloud-wkt",
			"package:google-cloud-api":      "source=google.api,package=google-cloud-api",
			"package:google-cloud-location": "source=google.cloud.location,package=google-cloud-location",
			"package:google-cloud-iam-v1":   "source=google.iam.v1,package=google-cloud-iam-v1",
			"package:google-cloud-type":     "source=google.type,package=google-cloud-type",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}
	for _, expected := range expectedInNosvc {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	importsModelModules(t, path.Join(outDir, "src", "model.rs"))
}

func TestRustModuleRpc(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		ServiceConfig:       "google/rpc/rpc_publish.yaml",
		SpecificationSource: "google/rpc",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: path.Join(testdataDir, "googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"copyright-year":    "2025",
			"template-override": "templates/mod",
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, path.Join(outDir, "rpc"), cfg); err != nil {
		t.Fatal(err)
	}

	for _, expected := range expectedInModule {
		filename := path.Join(outDir, "rpc", expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
	importsModelModules(t, path.Join(outDir, "rpc", "mod.rs"))
}

func TestRustBootstrapWkt(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		SpecificationSource: "google/protobuf",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				ProtobufSrc: localTestdataDir,
			},
			ActiveRoots: []string{"protobuf-src"},
			IncludeList: []string{"source_context.proto"},
		},
		Codec: map[string]string{
			"copyright-year":    "2025",
			"template-override": "templates/mod",
			"module-path":       "crate",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, path.Join(outDir, "wkt"), cfg); err != nil {
		t.Fatal(err)
	}

	for _, expected := range expectedInModule {
		filename := path.Join(outDir, "wkt", expected)
		stat, err := os.Stat(filename)
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("missing %s: %s", filename, err)
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}
}

func importsModelModules(t *testing.T, filename string) {
	t.Helper()
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(contents), "\r\n", "\n"), "\n")
	for _, want := range []string{"mod debug;", "mod serialize;", "mod deserialize;"} {
		if !slices.Contains(lines, want) {
			t.Errorf("expected file %s to have a line matching %q, got:\n%s", filename, want, contents)
		}
	}
}

func checkApiVersionComments(t *testing.T, outDir string) {
	t.Helper()
	contents, err := os.ReadFile(path.Join(outDir, "src", "client.rs"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(contents), "\r\n", "\n"), "\n")
	for _, test := range []struct {
		featureName string
		wantVersion string
	}{
		{
			featureName: "accelerator-types",
			wantVersion: "v1_20260131",
		},
		{
			featureName: "addresses",
			wantVersion: "v1_20260205",
		},
	} {
		t.Run(test.featureName, func(t *testing.T) {
			target := fmt.Sprintf(`#[cfg(feature = "%s")]`, test.featureName)
			anchor := slices.Index(lines, target)
			if anchor <= versionDistance {
				t.Fatalf("cannot find %s in generated client.rs file: \n%v", target, lines[0:versionDistance])
			}
			subHaystack := lines[anchor-versionDistance : anchor]
			found := slices.IndexFunc(subHaystack, func(line string) bool {
				return strings.Contains(line, test.wantVersion)
			})
			if found == -1 {
				t.Errorf("cannot find API version (%s) in client comments: %v", test.wantVersion, subHaystack)
			}
		})
	}
	checkNoCommentsWithoutApiVersion(t, lines)
}

func checkNoCommentsWithoutApiVersion(t *testing.T, lines []string) {
	target := `#[cfg(feature = "instances")]`
	anchor := slices.Index(lines, target)
	if anchor <= versionDistance {
		t.Fatalf("cannot find %s in generated client.rs file: \n%v", target, lines[0:versionDistance])
	}
	subHaystack := lines[anchor-versionDistance : anchor]
	found := slices.IndexFunc(subHaystack, func(line string) bool {
		return strings.Contains(line, " with API version ")
	})
	if found != -1 {
		t.Errorf("found unexpected API version line (%s) in client comments: %v", subHaystack[found], subHaystack)
	}
}

func requireProtoc(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err != nil {
		t.Skip("skipping test because protoc is not installed")
	}
}

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateExtensibleBuilders(t *testing.T) {
	msg := api.NewTestMessage("Request").WithPackage("test.v1")
	method1 := api.NewTestMethod("GetResource").
		WithInput(msg).
		WithOutput(msg).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().Build())
	method2 := api.NewTestMethod("ListResources").
		WithInput(msg).
		WithOutput(msg).
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().Build())
	svc1 := api.NewTestService("ExtensibleService").
		WithPackage("test.v1").
		WithMethods(method1, method2)

	method3 := api.NewTestMethod("OtherAction").
		WithInput(msg).
		WithOutput(msg).
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().Build())
	svc2 := api.NewTestService("PrivateService").
		WithPackage("test.v1").
		WithMethods(method3)

	model := api.NewTestAPI([]*api.Message{msg}, nil, []*api.Service{svc1, svc2}).
		WithPackageName("test.v1")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	outDir := t.TempDir()
	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":         "source=google.protobuf,package=google-cloud-wkt",
			"extensible-builders": ".test.v1.ExtensibleService.GetResource",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	builderBytes, err := os.ReadFile(filepath.Join(outDir, "src", "builder.rs"))
	if err != nil {
		t.Fatal(err)
	}
	builderRs := string(builderBytes)

	wantSnippets := []string{
		"pub(crate) stub: std::sync::Arc<dyn super::super::stub::dynamic::ExtensibleService>,",
		"pub struct GetResource(pub(crate) RequestBuilder<crate::model::Request>);",
		"pub struct ListResources(RequestBuilder<crate::model::Request>);",
		"stub: std::sync::Arc<dyn super::super::stub::dynamic::PrivateService>,",
		"pub struct OtherAction(RequestBuilder<crate::model::Request>);",
	}
	for _, want := range wantSnippets {
		if !strings.Contains(builderRs, want) {
			t.Errorf("builder.rs missing %q in:\n%s", want, builderRs)
		}
	}
}

func TestGenerateTracingTarget(t *testing.T) {
	for _, test := range []struct {
		name        string
		template    string
		tracingFile string
		want        string
	}{
		{
			name:        "default crate template omits target",
			tracingFile: filepath.Join("src", "tracing.rs"),
			want: `    #[tracing::instrument(level = tracing::Level::DEBUG, ret)]
    async fn get_resource(`,
		},
		{
			name:        "explicit crate template omits target",
			template:    "templates/crate",
			tracingFile: filepath.Join("src", "tracing.rs"),
			want: `    #[tracing::instrument(level = tracing::Level::DEBUG, ret)]
    async fn get_resource(`,
		},
		{
			name:        "grpc-client emits target",
			template:    "templates/grpc-client",
			tracingFile: "tracing.rs",
			want: `    #[tracing::instrument(target = "google_cloud_example::tracing", level = tracing::Level::DEBUG, ret)]
    async fn get_resource(`,
		},
		{
			name:        "http-client emits target",
			template:    "templates/http-client",
			tracingFile: "tracing.rs",
			want: `    #[tracing::instrument(target = "google_cloud_example::tracing", level = tracing::Level::DEBUG, ret)]
    async fn get_resource(`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msg := api.NewTestMessage("Request").WithPackage("google.cloud.test.v1")
			method := api.NewTestMethod("GetResource").
				WithInput(msg).
				WithOutput(msg).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().Build())
			svc := api.NewTestService("ExampleService").
				WithPackage("google.cloud.test.v1").
				WithMethods(method)
			model := api.NewTestAPI([]*api.Message{msg}, nil, []*api.Service{svc}).
				WithPackageName("google.cloud.test.v1")
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}

			codec := map[string]string{
				"package:wkt":           "source=google.protobuf,package=google-cloud-wkt",
				"package-name-override": "google-cloud-example",
			}
			if test.template != "" {
				codec["template-override"] = test.template
			}

			outDir := t.TempDir()
			cfg := &parser.ModelConfig{
				SpecificationFormat: libconfig.SpecProtobuf,
				Codec:               codec,
			}
			if err := Generate(t.Context(), model, outDir, cfg); err != nil {
				t.Fatal(err)
			}

			contents, err := os.ReadFile(filepath.Join(outDir, test.tracingFile))
			if err != nil {
				t.Fatal(err)
			}
			got := extractBlock(t, string(contents), "    #[tracing::instrument(", "    async fn get_resource(")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
