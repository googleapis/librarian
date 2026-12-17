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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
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
		extraProtoFiles    []string
	}{
		{
			name:               "single normalized explicit proto file",
			explicitProtoFiles: []string{"./a/service.proto"},
			extraProtoFiles:    []string{"nested/a/service.proto"},
		},
		{
			name:               "duplicate explicit proto files are deduplicated",
			explicitProtoFiles: []string{"./a/service.proto", "a/service.proto", "a//service.proto"},
			extraProtoFiles:    []string{"nested/a/service.proto"},
		},
		{
			name:               "overlapping explicit and extra proto files are deduplicated",
			explicitProtoFiles: []string{"./a/service.proto"},
			extraProtoFiles:    []string{"./a/service.proto", "nested/a/service.proto"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := &ModelConfig{
				SpecificationFormat: config.SpecProtobuf,
				ExplicitProtoFiles:  test.explicitProtoFiles,
				ExtraProtoFiles:     test.extraProtoFiles,
				ExtraImportPaths:    []string{tmpDir},
			}
			got, err := ParseProtobuf(cfg)
			if err != nil {
				t.Fatal(err)
			}

			// Only primary.v1.PrimaryService should be emitted as a primary service,
			// and file options must not conflict with nested/a/service.proto.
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

			// Extra proto message must still be indexed with SourceLocation.
			extraMsg := got.Message(".extra.v1.ExtraRequest")
			if extraMsg == nil {
				t.Fatal("missing .extra.v1.ExtraRequest in symbol table")
			}
			if diff := cmp.Diff(extraRel, extraMsg.SourceLocation().File); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if extraMsg.SourceLocation().Line == 0 {
				t.Errorf("extraMsg.SourceLocation().Line = 0, want > 0")
			}

			// Cross-file SourceLocation must index extra service & method too.
			if loc := got.SourceLocation("extra.v1.ExtraService.ListExtra"); loc.File != extraRel || loc.Line == 0 {
				t.Errorf("SourceLocation(extra.v1.ExtraService.ListExtra) = %+v, want {File:%q Line:>0}", loc, extraRel)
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

	t.Run("extra proto files without explicit proto files", func(t *testing.T) {
		_, gotErr := ParseProtobuf(&ModelConfig{
			SpecificationSource: "testdata",
			ExtraProtoFiles:     []string{"nested/a/service.proto"},
		})
		if !errors.Is(gotErr, ErrExtraProtoFilesRequiresExplicit) {
			t.Errorf("ParseProtobuf() error = %v, want %v", gotErr, ErrExtraProtoFilesRequiresExplicit)
		}
	})
}
