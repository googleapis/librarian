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

package proto

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/tool/protoc"
)

const testDiscoveryDoc = `{
  "kind": "discovery#restDescription",
  "discoveryVersion": "v1",
  "id": "widget:v1",
  "name": "widget",
  "version": "v1",
  "revision": "20261106",
  "title": "Widget API",
  "description": "API for widgets.",
  "rootUrl": "https://widget.googleapis.com/",
  "servicePath": "widget/v1/",
  "auth": {
    "oauth2": {
      "scopes": {
        "https://www.googleapis.com/auth/cloud-platform": {
          "description": "Full access"
        }
      }
    }
  },
  "schemas": {
    "Widget": {
      "id": "Widget",
      "type": "object",
      "description": "A widget resource.",
      "properties": {
        "description": {
          "type": "string",
          "description": "Widget description."
        },
        "name": {
          "type": "string",
          "description": "Widget name."
        }
      }
    },
    "Operation": {
      "id": "Operation",
      "type": "object",
      "description": "A long-running operation.",
      "properties": {
        "name": {
          "type": "string",
          "description": "Operation name."
        }
      }
    }
  },
  "resources": {
    "widgets": {
      "methods": {
        "get": {
          "id": "widget.widgets.get",
          "path": "projects/{project}/widgets/{widget}",
          "httpMethod": "GET",
          "description": "Gets a widget.",
          "parameters": {
            "project": {
              "type": "string",
              "required": true,
              "location": "path",
              "description": "Project ID."
            },
            "widget": {
              "type": "string",
              "required": true,
              "location": "path",
              "description": "Widget name."
            }
          },
          "parameterOrder": ["project", "widget"],
          "response": {
            "$ref": "Widget"
          },
          "scopes": ["https://www.googleapis.com/auth/cloud-platform"]
        },
        "insert": {
          "id": "widget.widgets.insert",
          "path": "projects/{project}/widgets",
          "httpMethod": "POST",
          "description": "Creates a widget.",
          "parameters": {
            "project": {
              "type": "string",
              "required": true,
              "location": "path",
              "description": "Project ID."
            }
          },
          "parameterOrder": ["project"],
          "request": {
            "$ref": "Widget"
          },
          "response": {
            "$ref": "Operation"
          },
          "scopes": ["https://www.googleapis.com/auth/cloud-platform"]
        }
      }
    },
    "globalOperations": {
      "methods": {
        "get": {
          "id": "widget.globalOperations.get",
          "path": "projects/{project}/global/operations/{operation}",
          "httpMethod": "GET",
          "description": "Gets an operation.",
          "parameters": {
            "project": {
              "type": "string",
              "required": true,
              "location": "path",
              "description": "Project ID."
            },
            "operation": {
              "type": "string",
              "required": true,
              "location": "path",
              "description": "Operation name."
            }
          },
          "parameterOrder": ["project", "operation"],
          "response": {
            "$ref": "Operation"
          },
          "scopes": ["https://www.googleapis.com/auth/cloud-platform"]
        }
      }
    }
  }
}`

func writeTestDiscoverySource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "widget_v1.json")
	if err := os.WriteFile(path, []byte(testDiscoveryDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func availableTestProtocConfig(t *testing.T) *config.Protoc {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err == nil {
		return nil
	}
	pc := &config.Protoc{Version: "33.2"}
	if binPath, err := protoc.BinaryPath(pc.Version); err == nil {
		if _, err := os.Stat(binPath); err == nil {
			return pc
		}
	}
	t.Skip("skipping test because protoc is not installed")
	return nil
}

func TestGenerate_FreshWithExportsAndNonInterference(t *testing.T) {
	discoveryDir := writeTestDiscoverySource(t)
	outDir := t.TempDir()
	exportDir := t.TempDir()

	// Seed hand-maintained files in the product directory and an unrelated
	// sibling product directory with invalid proto syntax to verify Generate
	// preserves hand-maintained files and never scans unrelated products.
	internalDir := filepath.Join(outDir, "google", "cloud", "widget", "v1", "internal")
	if err := os.MkdirAll(internalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	productRoot := filepath.Join(outDir, "google", "cloud", "widget")
	buildBazel := filepath.Join(productRoot, "BUILD.bazel")
	if err := os.WriteFile(buildBazel, []byte("# hand-maintained\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	internalReadme := filepath.Join(internalDir, "README.md")
	if err := os.WriteFile(internalReadme, []byte("# keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unrelatedDir := filepath.Join(outDir, "google", "cloud", "bigtable", "v2")
	if err := os.MkdirAll(unrelatedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	unrelatedProto := filepath.Join(unrelatedDir, "bigtable.proto")
	if err := os.WriteFile(unrelatedProto, []byte("invalid proto syntax\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{Language: config.LanguageProto}
	lib := &config.Library{
		Name:                "widget",
		Output:              outDir,
		CopyrightYear:       "2026",
		SkipClean:           true,
		SpecificationFormat: config.SpecDiscovery,
		Roots:               []string{"discovery"},
		APIs:                []*config.API{{Path: "widget_v1.json"}},
		Proto: &config.ProtoPackage{
			DiscoveryDocumentURL: "file:///workspace/widget_v1.json",
			ExportOutput:         exportDir,
			OperationServices:    []string{"GlobalOperations"},
		},
	}
	src := &sources.Sources{Discovery: discoveryDir}

	files, err := Generate(t.Context(), cfg, lib, src)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	wantFiles := []string{
		filepath.Join(outDir, "google", "cloud", "widget", "global_operations", "v1", "global_operations.proto"),
		filepath.Join(outDir, "google", "cloud", "widget", "v1", "internal", "common_000.proto"),
		filepath.Join(outDir, "google", "cloud", "widget", "v1", "internal", "common_001.proto"),
		filepath.Join(outDir, "google", "cloud", "widget", "widgets", "v1", "widgets.proto"),
		filepath.Join(exportDir, "google", "cloud", "widget", "global_operations", "v1", "global_operations_proto_export.h"),
		filepath.Join(exportDir, "google", "cloud", "widget", "widgets", "v1", "widgets_proto_export.h"),
	}
	if diff := cmp.Diff(wantFiles, files); diff != "" {
		t.Fatalf("Generate() returned files mismatch (-want +got):\n%s", diff)
	}

	for _, f := range files {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("expected generated file %q to exist: %v", f, err)
		}
	}

	// Verify OperationServices prevented operation_service on GlobalOperations,
	// while widgets.proto emitted operation_service = "GlobalOperations".
	widgetsProto, err := os.ReadFile(filepath.Join(outDir, "google", "cloud", "widget", "widgets", "v1", "widgets.proto"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(widgetsProto), `option (google.cloud.operation_service) = "GlobalOperations";`) {
		t.Errorf("widgets.proto missing operation_service option:\n%s", widgetsProto)
	}
	if !strings.Contains(string(widgetsProto), "// file:///workspace/widget_v1.json\n") {
		t.Errorf("widgets.proto missing discovery_document_url comment:\n%s", widgetsProto)
	}
	opsProto, err := os.ReadFile(filepath.Join(outDir, "google", "cloud", "widget", "global_operations", "v1", "global_operations.proto"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(opsProto), "option (google.cloud.operation_service)") {
		t.Errorf("global_operations.proto should not emit operation_service option:\n%s", opsProto)
	}

	// Hand-maintained files and unrelated products must remain untouched.
	for _, keep := range []string{buildBazel, internalReadme, unrelatedProto} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("expected non-generated file %q to be preserved: %v", keep, err)
		}
	}
}

func TestGenerate_WithoutExportOutput(t *testing.T) {
	discoveryDir := writeTestDiscoverySource(t)
	outDir := t.TempDir()

	cfg := &config.Config{Language: config.LanguageProto}
	lib := &config.Library{
		Name:                "widget",
		Output:              outDir,
		CopyrightYear:       "2026",
		SpecificationFormat: config.SpecDiscovery,
		Roots:               []string{"discovery"},
		APIs:                []*config.API{{Path: "widget_v1.json"}},
	}
	src := &sources.Sources{Discovery: discoveryDir}

	files, err := Generate(t.Context(), cfg, lib, src)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_proto_export.h") {
			t.Errorf("unexpected export header generated when ExportOutput is empty: %s", f)
		}
	}
	if len(files) != 4 {
		t.Errorf("got %d generated files, want 4: %v", len(files), files)
	}
}

func TestGenerate_PreservesFieldNumbersAndCleansStaleCommon(t *testing.T) {
	pc := availableTestProtocConfig(t)
	discoveryDir := writeTestDiscoverySource(t)
	outDir := t.TempDir()
	protobufSrcDir := t.TempDir()

	// Seed an existing common_001.proto (with custom field numbers + deleted field)
	// and a stale common_099.proto that imports from protobufSrcDir to verify:
	// 1. Existing field numbers are preserved via ParseProtobufDescriptors.
	// 2. Deleted fields are converted to reserved numbers.
	// 3. src.ProtobufSrc is passed as a -I proto path.
	// 4. Stale common_099.proto is removed after generation while BUILD.bazel stays.
	internalDir := filepath.Join(outDir, "google", "cloud", "widget", "v1", "internal")
	if err := os.MkdirAll(internalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wktStubDir := filepath.Join(protobufSrcDir, "custom", "ext")
	if err := os.MkdirAll(wktStubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wktStubDir, "marker.proto"), []byte("syntax = \"proto3\";\npackage custom.ext;\nmessage Marker {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	existingWidgetProto := `syntax = "proto3";

package google.cloud.cpp.widget.v1;

import "custom/ext/marker.proto";

message Widget {
  optional string name = 7 [json_name = "name"];
  optional string legacy = 4 [json_name = "legacy"];
}
`
	if err := os.WriteFile(filepath.Join(internalDir, "common_001.proto"), []byte(existingWidgetProto), 0o644); err != nil {
		t.Fatal(err)
	}
	staleCommon := filepath.Join(internalDir, "common_099.proto")
	if err := os.WriteFile(staleCommon, []byte("syntax = \"proto3\";\npackage google.cloud.cpp.widget.v1;\nmessage Stale {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	buildFile := filepath.Join(internalDir, "BUILD.bazel")
	if err := os.WriteFile(buildFile, []byte("# keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Language: config.LanguageProto,
		Tools:    &config.Tools{Protoc: pc},
	}
	lib := &config.Library{
		Name:                "widget",
		Output:              outDir,
		CopyrightYear:       "2026",
		SkipClean:           true,
		SpecificationFormat: config.SpecDiscovery,
		Roots:               []string{"discovery"},
		APIs:                []*config.API{{Path: "widget_v1.json"}},
	}
	src := &sources.Sources{
		Discovery:   discoveryDir,
		ProtobufSrc: protobufSrcDir,
	}

	if _, err := Generate(t.Context(), cfg, lib, src); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	// Verify Widget preserved field number 7 for name, reserved 4 for deleted
	// legacy, and assigned 8 to new field description.
	gotCommon, err := os.ReadFile(filepath.Join(internalDir, "common_001.proto"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(gotCommon)
	for _, wantSubstr := range []string{
		"reserved 4;",
		`optional string description = 8 [json_name = "description"];`,
		`optional string name = 7 [json_name = "name"];`,
	} {
		if !strings.Contains(content, wantSubstr) {
			t.Errorf("common_001.proto missing %q:\n%s", wantSubstr, content)
		}
	}

	// Verify stale common_099.proto was deleted while BUILD.bazel was preserved.
	if _, err := os.Stat(staleCommon); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected stale %q to be deleted, stat err = %v", staleCommon, err)
	}
	if _, err := os.Stat(buildFile); err != nil {
		t.Errorf("expected %q to be preserved: %v", buildFile, err)
	}
}

func TestGenerate_CorruptedExistingProtoFailsFast(t *testing.T) {
	pc := availableTestProtocConfig(t)
	discoveryDir := writeTestDiscoverySource(t)
	outDir := t.TempDir()

	internalDir := filepath.Join(outDir, "google", "cloud", "widget", "v1", "internal")
	if err := os.MkdirAll(internalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	brokenPath := filepath.Join(internalDir, "common_000.proto")
	originalContent := "syntax = \"proto3\";\nmessage Broken { invalid\n"
	if err := os.WriteFile(brokenPath, []byte(originalContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Language: config.LanguageProto,
		Tools:    &config.Tools{Protoc: pc},
	}
	lib := &config.Library{
		Name:                "widget",
		Output:              outDir,
		CopyrightYear:       "2026",
		SkipClean:           true,
		SpecificationFormat: config.SpecDiscovery,
		Roots:               []string{"discovery"},
		APIs:                []*config.API{{Path: "widget_v1.json"}},
	}
	src := &sources.Sources{Discovery: discoveryDir}

	_, err := Generate(t.Context(), cfg, lib, src)
	if err == nil {
		t.Fatal("Generate() with corrupted existing proto expected error, got nil")
	}
	if errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("Generate() failed due to missing protoc rather than corrupted proto: %v", err)
	}
	if !strings.Contains(err.Error(), "error calling protoc") {
		t.Errorf("Generate() error = %v, want protoc compilation error", err)
	}

	// Confirm fail-fast: corrupted file must not have been overwritten.
	got, err := os.ReadFile(brokenPath)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(originalContent, string(got)); diff != "" {
		t.Errorf("corrupted proto should not be overwritten on error (-want +got):\n%s", diff)
	}
}

func TestGenerate_Errors(t *testing.T) {
	discoveryDir := writeTestDiscoverySource(t)
	src := &sources.Sources{Discovery: discoveryDir}

	for _, test := range []struct {
		name string
		ctx  func(t *testing.T) context.Context
		lib  *config.Library
	}{
		{
			name: "canceled context",
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			lib: &config.Library{
				Name:                "widget",
				Output:              t.TempDir(),
				SpecificationFormat: config.SpecDiscovery,
				APIs:                []*config.API{{Path: "widget_v1.json"}},
			},
		},
		{
			name: "nil library",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib:  nil,
		},
		{
			name: "non-discovery specification format",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib: &config.Library{
				Name:                "widget",
				Output:              t.TempDir(),
				SpecificationFormat: config.SpecProtobuf,
				APIs:                []*config.API{{Path: "widget_v1.json"}},
			},
		},
		{
			name: "no APIs",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib: &config.Library{
				Name:                "widget",
				Output:              t.TempDir(),
				SpecificationFormat: config.SpecDiscovery,
			},
		},
		{
			name: "multiple APIs",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib: &config.Library{
				Name:                "widget",
				Output:              t.TempDir(),
				SpecificationFormat: config.SpecDiscovery,
				APIs:                []*config.API{{Path: "a.json"}, {Path: "b.json"}},
			},
		},
		{
			name: "empty output directory",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib: &config.Library{
				Name:                "widget",
				SpecificationFormat: config.SpecDiscovery,
				APIs:                []*config.API{{Path: "widget_v1.json"}},
			},
		},
		{
			name: "missing discovery file",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			lib: &config.Library{
				Name:                "widget",
				Output:              t.TempDir(),
				SpecificationFormat: config.SpecDiscovery,
				Roots:               []string{"discovery"},
				APIs:                []*config.API{{Path: "missing.json"}},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Generate(test.ctx(t), &config.Config{Language: config.LanguageProto}, test.lib, src); err == nil {
				t.Errorf("Generate() expected error for %q, got nil", test.name)
			}
		})
	}
}

func TestCleanStaleCommonProtos(t *testing.T) {
	outDir := t.TempDir()
	internalDir := filepath.Join(outDir, "google", "cloud", "compute", "v1", "internal")
	if err := os.MkdirAll(internalDir, 0o755); err != nil {
		t.Fatal(err)
	}

	files := []string{
		"common_000.proto",
		"common_001.proto",
		"common_002.proto",
		"BUILD.bazel",
		"CMakeLists.txt",
		"handwritten.proto",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(internalDir, name), []byte("content\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	generated := []string{
		"google/cloud/compute/v1/internal/common_000.proto",
		"google/cloud/compute/v1/internal/common_001.proto",
	}
	if err := cleanStaleCommonProtos(outDir, "compute", "v1", generated); err != nil {
		t.Fatalf("cleanStaleCommonProtos() error = %v", err)
	}

	wantRemaining := []string{
		"BUILD.bazel",
		"CMakeLists.txt",
		"common_000.proto",
		"common_001.proto",
		"handwritten.proto",
	}
	entries, err := os.ReadDir(internalDir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if diff := cmp.Diff(wantRemaining, got); diff != "" {
		t.Errorf("remaining files mismatch (-want +got):\n%s", diff)
	}
}
