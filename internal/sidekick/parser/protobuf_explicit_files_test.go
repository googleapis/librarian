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

package parser

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sources"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestProtobuf_ExplicitAndExtraProtoFiles(t *testing.T) {
	requireProtoc(t)

	tmpDir := t.TempDir()
	primaryRel := "a/service.proto"
	extraRel := "nested/a/service.proto"
	if err := os.MkdirAll(filepath.Join(tmpDir, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmpDir, "nested", "a"), 0o755); err != nil {
		t.Fatal(err)
	}

	primaryProto := `syntax = "proto3";
package primary.v1;

option go_package = "example.com/primary/v1;primarypb";
option csharp_namespace = "Example.Primary.V1";

// Primary service comment.
service PrimaryService {
  // Primary RPC comment.
  rpc GetItem(GetItemRequest) returns (Item) {}
}

// Primary request message.
message GetItemRequest {
  string name = 1;
}

// Primary response message.
message Item {
  string name = 1;
}
`
	extraProto := `syntax = "proto3";
package extra.v1;

option go_package = "example.com/extra/v1;extrapb";
option csharp_namespace = "Example.Extra.V1";

// Extra service should not become a primary service.
service ExtraService {
  rpc ListExtra(ExtraRequest) returns (ExtraRequest) {}
}

// Extra message comment preserved via SourceCodeInfo.
message ExtraRequest {
  // Extra field comment.
  string filter = 1;
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, primaryRel), []byte(primaryProto), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, extraRel), []byte(extraProto), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name               string
		explicitProtoFiles []string
	}{
		{
			name:               "single normalized explicit proto file",
			explicitProtoFiles: []string{"./a/service.proto"},
		},
		{
			name:               "duplicate explicit proto files are deduplicated",
			explicitProtoFiles: []string{"./a/service.proto", "a/service.proto", "a//service.proto"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &ModelConfig{
				SpecificationFormat: config.SpecProtobuf,
				ExplicitProtoFiles:  test.explicitProtoFiles,
				ExtraProtoFiles:     []string{"nested/a/service.proto"},
				ExtraImportPaths:    []string{tmpDir},
			}
			got, err := ParseProtobuf(cfg)
			if err != nil {
				t.Fatal(err)
			}

			// Only primary.v1.PrimaryService should be emitted as a primary service,
			// and file options must not conflict with nested/a/service.proto.
			if diff := cmp.Diff([]string{primaryRel}, got.ServiceProtoFiles()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff("example.com/primary/v1;primarypb", got.GoPackage()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff("Example.Primary.V1", got.CsharpNamespace()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if len(got.Services()) != 1 || got.Services()[0].ID() != ".primary.v1.PrimaryService" {
				t.Fatalf("Services() = %v, want only .primary.v1.PrimaryService", got.Services())
			}
			if len(got.Messages()) != 2 {
				t.Fatalf("len(Messages()) = %d, want 2 (no duplicate messages)", len(got.Messages()))
			}

			// Extra proto message must still be indexed with full SourceCodeInfo.
			extraMsg := got.Message(".extra.v1.ExtraRequest")
			if extraMsg == nil {
				t.Fatal("missing .extra.v1.ExtraRequest in symbol table")
			}
			if diff := cmp.Diff(extraRel, extraMsg.SourceFile()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if extraMsg.SourceLine() == 0 {
				t.Errorf("extraMsg.SourceLine() = 0, want > 0")
			}
			if diff := cmp.Diff(" Extra message comment preserved via SourceCodeInfo.\n", extraMsg.RawDocumentation()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(" Extra field comment.\n", extraMsg.Fields()[0].RawDocumentation()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}

			// Cross-file SourceLocation must index extra service & method too.
			if file, line, ok := got.SourceLocation("extra.v1.ExtraService.ListExtra"); !ok || file != extraRel || line == 0 {
				t.Errorf("SourceLocation(extra.v1.ExtraService.ListExtra) = (%q, %d, %v), want (%q, >0, true)", file, line, ok, extraRel)
			}
		})
	}
}

func TestProtobuf_ExplicitProtoFiles_Error(t *testing.T) {
	t.Run("no valid paths", func(t *testing.T) {
		_, gotErr := ParseProtobuf(&ModelConfig{
			ExplicitProtoFiles: []string{"", " . "},
		})
		if !errors.Is(gotErr, ErrNoExplicitProtoFiles) {
			t.Errorf("ParseProtobuf() error = %v, want %v", gotErr, ErrNoExplicitProtoFiles)
		}
	})

	t.Run("exact match rejects suffix-only match", func(t *testing.T) {
		descriptors := []*descriptorpb.FileDescriptorProto{
			{Name: new("nested/a/service.proto")},
		}
		_, gotErr := matchDescriptorsExact(descriptors, []string{"a/service.proto"})
		if !errors.Is(gotErr, ErrExplicitProtoFileNotFound) {
			t.Errorf("matchDescriptorsExact() error = %v, want %v", gotErr, ErrExplicitProtoFileNotFound)
		}
	})
}

func TestProtobuf_MixinSourceCodeInfoAndHTTPRules(t *testing.T) {
	requireProtoc(t)

	scPath := filepath.Join(t.TempDir(), "service.yaml")
	scYAML := `type: google.api.Service
name: test.googleapis.com
title: Test API
apis:
  - name: test.LroService
  - name: google.cloud.location.Locations
  - name: google.longrunning.Operations
http:
  rules:
    - selector: google.cloud.location.Locations.GetLocation
      get: /v1/{name=projects/*/locations/*}
      additional_bindings:
        - get: /v1/{name=locations/*}
`
	if err := os.WriteFile(scPath, []byte(scYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &ModelConfig{
		SpecificationFormat: config.SpecProtobuf,
		ServiceConfig:       scPath,
		ExplicitProtoFiles:  []string{"test_operation_info.proto"},
		ExtraProtoFiles: []string{
			"google/cloud/location/locations.proto",
			"google/longrunning/operations.proto",
		},
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis:  "../../testdata/googleapis",
				ProtobufSrc: "testdata",
			},
			ActiveRoots: []string{"googleapis", "protobuf-src"},
		},
	}

	got, err := ParseProtobuf(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Primary service must be the only generated service.
	if len(got.Services()) != 1 || got.Services()[0].ID() != ".test.LroService" {
		t.Fatalf("Services() = %v, want only .test.LroService", got.Services())
	}

	// Mixin request message must keep SourceCodeInfo from req.ProtoFile rather
	// than being overwritten by compiled Go descriptors.
	locReq := got.Message(".google.cloud.location.GetLocationRequest")
	if locReq == nil {
		t.Fatal("missing .google.cloud.location.GetLocationRequest")
	}
	if diff := cmp.Diff("google/cloud/location/locations.proto", locReq.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if locReq.SourceLine() == 0 {
		t.Errorf("locReq.SourceLine() = 0, want > 0")
	}
	if locReq.RawDocumentation() == "" {
		t.Errorf("locReq.RawDocumentation() is empty, want raw proto comments from locations.proto")
	}

	// GetLocation matched serviceConfig.Http.Rules -> MixinFromHTTPRules == true,
	// RawHTTP comes from serviceConfig.Http.Rules (with additional_bindings),
	// RawDocumentation preserves locations.proto comments while Documentation
	// keeps the serviceConfig override.
	getLoc := got.Method(".test.LroService.GetLocation")
	if getLoc == nil {
		t.Fatal("missing .test.LroService.GetLocation")
	}
	if !getLoc.MixinFromHTTPRules() {
		t.Errorf("GetLocation.MixinFromHTTPRules() = false, want true")
	}
	if diff := cmp.Diff("google/cloud/location/locations.proto", getLoc.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if getLoc.SourceLine() == 0 {
		t.Errorf("GetLocation.SourceLine() = 0, want > 0")
	}
	if !strings.Contains(getLoc.RawDocumentation(), "Gets information about a location.") {
		t.Errorf("GetLocation.RawDocumentation() = %q, want comment from locations.proto", getLoc.RawDocumentation())
	}
	if !strings.Contains(getLoc.Documentation(), "Locations") {
		t.Errorf("GetLocation.Documentation() = %q, want serviceConfig default override", getLoc.Documentation())
	}
	wantLocHTTP := &api.RawHTTPRule{
		Verb: "GET",
		Path: "/v1/{name=projects/*/locations/*}",
		AdditionalBindings: []*api.RawHTTPRule{
			{
				Verb: "GET",
				Path: "/v1/{name=locations/*}",
			},
		},
	}
	if diff := cmp.Diff(wantLocHTTP, getLoc.RawHTTP()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// GetOperation was NOT listed in serviceConfig.Http.Rules (auto-injected by
	// withLongrunning) -> MixinFromHTTPRules == false, while RawDocumentation
	// still comes from operations.proto.
	getOp := got.Method(".test.LroService.GetOperation")
	if getOp == nil {
		t.Fatal("missing .test.LroService.GetOperation")
	}
	if getOp.MixinFromHTTPRules() {
		t.Errorf("auto-injected GetOperation.MixinFromHTTPRules() = true, want false")
	}
	if diff := cmp.Diff("google/longrunning/operations.proto", getOp.SourceFile()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if getOp.SourceLine() == 0 {
		t.Errorf("GetOperation.SourceLine() = 0, want > 0")
	}
	if !strings.Contains(getOp.RawDocumentation(), "Gets the latest state of a long-running operation.") {
		t.Errorf("GetOperation.RawDocumentation() = %q, want comment from operations.proto", getOp.RawDocumentation())
	}
}

func TestProtobuf_MixinSingleEntryAndSelfMixGuard(t *testing.T) {
	requireProtoc(t)

	t.Run("single-entry apis mixin allowed when ExtraProtoFiles supplies mixin proto", func(t *testing.T) {
		scPath := filepath.Join(t.TempDir(), "single.yaml")
		scYAML := `type: google.api.Service
name: test.googleapis.com
title: Test API
apis:
  - name: google.cloud.location.Locations
http:
  rules:
    - selector: google.cloud.location.Locations.GetLocation
      get: /v1/{name=projects/*/locations/*}
`
		if err := os.WriteFile(scPath, []byte(scYAML), 0o644); err != nil {
			t.Fatal(err)
		}

		got, err := ParseProtobuf(&ModelConfig{
			SpecificationFormat: config.SpecProtobuf,
			ServiceConfig:       scPath,
			ExplicitProtoFiles:  []string{"test_service.proto"},
			ExtraProtoFiles:     []string{"google/cloud/location/locations.proto"},
			Source: &sources.SourceConfig{
				Sources: &sources.Sources{
					Googleapis:  "../../testdata/googleapis",
					ProtobufSrc: "testdata",
				},
				ActiveRoots: []string{"googleapis", "protobuf-src"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Method(".test.TestService.GetLocation") == nil {
			t.Fatal("expected GetLocation mixin method from single-entry apis declaration")
		}
	})

	t.Run("self-mixing prevented for standalone Operations service", func(t *testing.T) {
		scPath := filepath.Join(t.TempDir(), "ops.yaml")
		scYAML := `type: google.api.Service
name: longrunning.googleapis.com
title: Long Running Operations API
apis:
  - name: google.longrunning.Operations
  - name: google.cloud.location.Locations
http:
  rules:
    - selector: google.longrunning.Operations.GetOperation
      get: /v1/{name=operations/**}
`
		if err := os.WriteFile(scPath, []byte(scYAML), 0o644); err != nil {
			t.Fatal(err)
		}

		got, err := ParseProtobuf(&ModelConfig{
			SpecificationFormat: config.SpecProtobuf,
			ServiceConfig:       scPath,
			ExplicitProtoFiles:  []string{"google/longrunning/operations.proto"},
			Source: &sources.SourceConfig{
				Sources: &sources.Sources{
					Googleapis: "../../testdata/googleapis",
				},
				ActiveRoots: []string{"googleapis"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		svc := got.Service(".google.longrunning.Operations")
		if svc == nil {
			t.Fatal("missing .google.longrunning.Operations")
		}
		// Operations must not mix itself into itself; GetOperation should be
		// its own native method with MixinFromHTTPRules() == false.
		getOp := got.Method(".google.longrunning.Operations.GetOperation")
		if getOp == nil {
			t.Fatal("missing .google.longrunning.Operations.GetOperation")
		}
		if getOp.MixinFromHTTPRules() {
			t.Errorf("standalone Operations.GetOperation should not be treated as a mixin")
		}
	})
}
