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

package dart

import (
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
	"github.com/googleapis/librarian/internal/yaml"
)

var (
	testdataDir, _ = filepath.Abs("../testdata")
)

func TestFromProtobuf(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: config.SpecProtobuf,
		ServiceConfig:       "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
		SpecificationSource: "google/cloud/secretmanager/v1",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: path.Join(testdataDir, "../../testdata/googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"api-keys-environment-variables": "GOOGLE_API_KEY,GEMINI_API_KEY",
			"issue-tracker-url":              "http://www.example.com/issues",
			"copyright-year":                 "2025",
			"not-for-publication":            "true",
			"version":                        "0.1.0",
			"sdk-version":                    "^3.9.0",
			"skip-format":                    "true",
			"package:google_cloud_rpc":       "^1.2.3",
			"package:http":                   "^4.5.6",
			"package:google_cloud_location":  "^7.8.9",
			"package:google_cloud_protobuf":  "^0.1.2",
			"proto:google.protobuf":          "package:google_cloud_protobuf/protobuf.dart",
			"proto:google.cloud.location":    "package:google_cloud_location/location.dart",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg.Codec); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		".gitattributes",
		"pubspec.yaml",
		"lib/secretmanager.dart",
		"lib/src/api.g.dart",
		"lib/src/version.dart",
		"lib/testing.dart",
		"LICENSE",
		"README.md",
		"skills/google_cloud_secretmanager_v1-tests/SKILL.md",
		"skills/google_cloud_secretmanager_v1-setup/SKILL.md",
	} {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if err != nil {
			t.Errorf("missing or cannot stat %s: %s", filename, err)
			continue
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}

	gitattributesContent := testhelper.ReadFile(t, outDir, ".gitattributes")
	wantGitattributes := `.gitattributes linguist-generated=true
LICENSE linguist-generated=true
README.md linguist-generated=true
pubspec.yaml linguist-generated=true
lib/secretmanager.dart linguist-generated=true
lib/src/api.g.dart linguist-generated=true
lib/src/version.dart linguist-generated=true
lib/testing.dart linguist-generated=true
skills/** linguist-generated=true
`
	if diff := cmp.Diff(wantGitattributes, gitattributesContent); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFromProtobuf_NoServices(t *testing.T) {
	requireProtoc(t)
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: config.SpecProtobuf,
		ServiceConfig:       "google/type/type.yaml",
		SpecificationSource: "google/type",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: path.Join(testdataDir, "../../testdata/googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"issue-tracker-url":             "http://www.example.com/issues",
			"copyright-year":                "2025",
			"not-for-publication":           "true",
			"version":                       "0.1.0",
			"sdk-version":                   "^3.9.0",
			"skip-format":                   "true",
			"package:google_cloud_protobuf": "^0.1.2",
			"proto:google.protobuf":         "package:google_cloud_protobuf/protobuf.dart",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(t.Context(), model, outDir, cfg.Codec); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		".gitattributes",
		"pubspec.yaml",
		"lib/type.dart",
		"lib/src/api.g.dart",
		"lib/src/version.dart",
		"LICENSE",
		"README.md",
	} {
		filename := path.Join(outDir, expected)
		stat, err := os.Stat(filename)
		if err != nil {
			t.Errorf("missing or cannot stat %s: %s", filename, err)
			continue
		}
		if stat.Mode().Perm()|0o666 != 0o666 {
			t.Errorf("generated files should not be executable %s: %o", filename, stat.Mode())
		}
	}

	gitattributesContent := testhelper.ReadFile(t, outDir, ".gitattributes")
	wantGitattributes := `.gitattributes linguist-generated=true
LICENSE linguist-generated=true
README.md linguist-generated=true
pubspec.yaml linguist-generated=true
lib/type.dart linguist-generated=true
lib/src/api.g.dart linguist-generated=true
lib/src/version.dart linguist-generated=true
`
	if diff := cmp.Diff(wantGitattributes, gitattributesContent); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerate_SDKVersion(t *testing.T) {
	type pubspec struct {
		Environment struct {
			SDK string `yaml:"sdk"`
		} `yaml:"environment"`
	}
	for _, test := range []struct {
		name       string
		sdkVersion string
		wantLine   string
	}{
		{
			name:       "caret",
			sdkVersion: "^3.10.0",
			wantLine:   "  sdk: ^3.10.0\n",
		},
		{
			name:       "range",
			sdkVersion: ">=3.9.0 <5.0.0",
			wantLine:   "  sdk: '>=3.9.0 <5.0.0'\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			options := maps.Clone(requiredConfig)
			options["skip-format"] = "true"
			options["sdk-version"] = test.sdkVersion
			if err := Generate(t.Context(), api.NewTestAPI(nil, nil, nil), outDir, options); err != nil {
				t.Fatal(err)
			}
			pubspecPath := filepath.Join(outDir, "pubspec.yaml")
			raw := testhelper.ReadFile(t, outDir, "pubspec.yaml")
			testhelper.CheckContains(t, "pubspec.yaml", raw, test.wantLine)
			got, err := yaml.Read[pubspec](pubspecPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.sdkVersion, got.Environment.SDK); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerate_MethodTimeouts(t *testing.T) {
	req := api.NewTestMessage("ThingRequest").WithPackage("google.test.v1").
		WithFields(api.NewTestField("name").WithType(api.TypezString))
	resp := api.NewTestMessage("Thing").WithPackage("google.test.v1")
	empty := api.NewTestMessage("Empty").WithPackage("google.protobuf")
	lroMeta := api.NewTestMessage("ThingMetadata").WithPackage("google.test.v1")
	operation := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	getOpReq := api.NewTestMessage("GetOperationRequest").WithPackage("google.longrunning").
		WithFields(api.NewTestField("name").WithType(api.TypezString))

	unaryGet := api.NewTestMethod("GetThing").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("name").Build()).
		WithInput(req).
		WithOutput(resp).
		WithIsSimple(true)
	unaryVoidPost := api.NewTestMethod("ResetThing").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("name").WithVerb("reset").Build()).
		WithBodyFieldPath("*").
		WithInput(req).
		WithOutput(empty).
		ReturnEmpty().
		WithIsSimple(true)
	streamingPost := api.NewTestMethod("StreamThings").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").WithVerb("stream").Build()).
		WithBodyFieldPath("*").
		WithInput(req).
		WithOutput(resp).
		WithServerSideStreaming()
	lroStart := api.NewTestMethod("StartThing").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").WithVerb("start").Build()).
		WithBodyFieldPath("*").
		WithInput(req).
		WithOutput(operation).
		WithOperationInfo(api.NewOperationInfoBuilder().
			WithResponseTypeID(resp.ID()).
			WithMetadataTypeID(lroMeta.ID()).
			Build())
	lroGetOp := api.NewTestMethod("GetOperation").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithVariableNamed("name").Build()).
		WithInput(getOpReq).
		WithOutput(operation)

	service := api.NewTestService("ThingService").
		WithPackage("google.test.v1").
		WithDefaultHost("test.googleapis.com").
		WithMethods(unaryGet, unaryVoidPost, streamingPost, lroStart, lroGetOp)

	model := api.NewTestAPI(
		[]*api.Message{req, resp, empty, lroMeta, operation, getOpReq},
		nil,
		[]*api.Service{service},
	).WithPackageName("google.test.v1")

	outDir := t.TempDir()
	options := maps.Clone(requiredConfig)
	options["skip-format"] = "true"
	options["package:google_cloud_longrunning"] = "^0.5.0"
	options["proto:google.longrunning"] = "package:google_cloud_longrunning/longrunning.dart"
	if err := Generate(t.Context(), model, outDir, options); err != nil {
		t.Fatal(err)
	}

	got := testhelper.ReadFile(t, outDir, "lib", "src", "api.g.dart")
	testhelper.CheckContains(t, "api.g.dart", got, "/// @docImport 'dart:async';")

	unaryBlock := testhelper.ExtractBlock(t, got, "  Future<Thing> getThing(", "\n  }")
	testhelper.CheckContains(t, "getThing", unaryBlock,
		"Future<Thing> getThing(ThingRequest request, {RetryRunner? retry, Duration? timeout}) async {",
		"final response = await _client.get(url, retry: retry ?? noRetry, timeout: timeout);",
	)
	testhelper.CheckNotContains(t, "getThing", unaryBlock, "streamWaitTimeout")

	voidBlock := testhelper.ExtractBlock(t, got, "  Future<void> resetThing(", "\n  }")
	testhelper.CheckContains(t, "resetThing", voidBlock,
		"Future<void> resetThing(ThingRequest request, {RetryRunner? retry, Duration? timeout}) async {",
		"await _client.post(url, body: request, retry: retry ?? noRetry, timeout: timeout);",
	)

	streamBlock := testhelper.ExtractBlock(t, got, "  Stream<Thing> streamThings(", "\n  }")
	testhelper.CheckContains(t, "streamThings", streamBlock,
		"Stream<Thing> streamThings(ThingRequest request, {RetryRunner? retry, Duration? timeout, Duration? streamWaitTimeout}) {",
		"retry: retry ?? noRetry,",
		"timeout: timeout,",
		"streamWaitTimeout: streamWaitTimeout)",
	)

	lroBlock := testhelper.ExtractBlock(t, got, "  Future<Operation<Thing, ThingMetadata>> startThing(", "\n  }")
	testhelper.CheckContains(t, "startThing", lroBlock,
		"Future<Operation<Thing, ThingMetadata>> startThing(ThingRequest request, {RetryRunner? retry, Duration? timeout}) async {",
		"final response = await _client.post(url, body: request, retry: retry ?? noRetry, timeout: timeout);",
	)

	getOpBlock := testhelper.ExtractBlock(t, got, "  Future<Operation<T, S>> getOperation<", "\n  }")
	testhelper.CheckContains(t, "getOperation", getOpBlock,
		"(Operation<T, S> request, {RetryRunner? retry, Duration? timeout}) async {",
		"final response = await _client.get(url, retry: retry ?? noRetry, timeout: timeout);",
	)

	testhelper.CheckContains(t, "api.g.dart", got,
		`/// If [timeout] is set, each request attempt must complete within [timeout]
  /// or it will fail with a [TimeoutException]. The timeout applies to each
  /// request attempt separately, and [retry] decides whether a request attempt
  /// that timed out is retried. For example, [ExponentialRetry.onCodes] treats
  /// a [TimeoutException] as [Code.deadlineExceeded]. If the final attempt
  /// fails with a [TimeoutException], then there is no guarantee that the
  /// server did not complete the request successfully.`,
		`/// If [timeout] is set, each request attempt must complete within [timeout]
  /// or it will fail with a [TimeoutException]. The timeout applies to each
  /// request attempt separately, and [retry] decides whether a request attempt
  /// that timed out is retried. For example, [ExponentialRetry.onCodes] treats
  /// a [TimeoutException] as [Code.deadlineExceeded]. The request will not be
  /// retried after the first [Thing] has been received.
  ///
  /// If [streamWaitTimeout] is set, the response must start and produce each
  /// subsequent [Thing] within [streamWaitTimeout]
  /// (excluding paused time) or fail with a [TimeoutException].`,
	)

	fakeBlock := testhelper.ExtractBlock(t, got, "base class FakeThingService implements ThingService {", "\n}")
	testhelper.CheckContains(t, "FakeThingService", fakeBlock,
		"final Future<Thing> Function(ThingRequest request, {RetryRunner? retry, Duration? timeout})? _getThing;",
		"final Stream<Thing> Function(ThingRequest request, {RetryRunner? retry, Duration? timeout, Duration? streamWaitTimeout})? _streamThings;",
		"final Future<Operation<T, S>> Function<T extends ProtoMessage, S extends ProtoMessage>(Operation<T, S> request, {RetryRunner? retry, Duration? timeout})? _getOperation;",
		"return getThing(request, retry: retry, timeout: timeout);",
		"return streamThings(request, retry: retry, timeout: timeout, streamWaitTimeout: streamWaitTimeout);",
		"return getOperation(request, retry: retry, timeout: timeout);",
	)

	skill := testhelper.ReadFile(t, outDir, "skills", "google_cloud_test_v1-tests", "SKILL.md")
	testhelper.CheckContains(t, "SKILL.md", skill,
		"getThing: (request, {retry, timeout}) async {",
		`  Future<Thing> getThing(
    ThingRequest request, {
    RetryRunner? retry,
    Duration? timeout,
  }) async {`,
	)
}

func TestGeneratedFiles(t *testing.T) {
	model := api.NewTestAPI([]*api.Message{}, []*api.Enum{}, []*api.Service{})
	annotate := newAnnotateModel(model)

	options := maps.Clone(requiredConfig)
	maps.Copy(options, map[string]string{"package:google_cloud_rpc": "^1.2.3", "package:http": "^4.5.6"})

	annotate.annotateModel(options)
	files := generatedFiles(model)
	if len(files) == 0 {
		t.Errorf("expected a non-empty list of template files from generatedFiles()")
	}

	// Validate that main.dart was replaced with {servicename}.dart.
	for _, fileInfo := range files {
		if filepath.Base(fileInfo.OutputPath) == "main.dart" {
			t.Errorf("expected the main.dart template to be generated as {servicename}.dart")
		}
	}
}

func TestTemplatesAvailable(t *testing.T) {
	var count = 0
	fs.WalkDir(dartTemplates, "templates", func(path string, d fs.DirEntry, err error) error {
		if filepath.Ext(path) != ".gotmpl" {
			return nil
		}
		if strings.Count(d.Name(), ".") == 1 {
			// skip partials
			return nil
		}
		count++
		return nil
	})

	if count == 0 {
		t.Errorf("no dart templates found")
	}
}

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func requireProtoc(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err != nil {
		t.Skip("skipping test because protoc is not installed")
	}
}
