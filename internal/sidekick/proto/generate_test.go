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
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func buildEndToEndTestModel() (*api.API, *descriptorpb.FileDescriptorSet) {
	statusEnum := api.NewTestEnum("status").WithValues(
		api.NewTestEnumValue("DEFAULT", 0),
		api.NewTestEnumValue("READY", 1).WithDocumentation("Resource is ready."),
	)
	network := api.NewTestMessage("Network").
		WithDocumentation("Represents a Network resource.").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString).WithOptional().WithDocumentation("Network name."),
		)
	subnetwork := api.NewTestMessage("Subnetwork").
		WithDocumentation("Represents a Subnetwork resource.").
		WithEnums(statusEnum).
		WithFields(
			api.NewTestField("accessKey").WithType(api.TypezString).WithOptional().WithDocumentation("Access key."),
			api.NewTestField("status").WithEnumType(statusEnum).WithOptional().WithDocumentation("Current status."),
		)
	operation := api.NewTestMessage("Operation").
		WithDocumentation("Represents an Operation.").
		WithFields(
			api.NewTestField("name").WithType(api.TypezString).WithOptional().WithDocumentation("Operation name."),
		)

	getNetReq := api.NewTestMessage("getNetRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("network").WithType(api.TypezString).WithDocumentation("Network name."),
		api.NewTestField("project").WithType(api.TypezString).WithDocumentation("Project ID."),
	)
	getNet := api.NewTestMethod("get").
		WithAPIVersion("2026-11-01").
		WithDocumentation("Returns the specified network.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("global").WithLiteral("networks").
			WithVariableNamed("network").Build()).
		WithInput(getNetReq).
		WithOutput(network).
		WithSignatures(api.NewTestMethodSignature("project", "network"))

	insertNetReq := api.NewTestMessage("insertNetRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString).WithDocumentation("Project ID."),
		api.NewTestField("body").WithMessageType(network).WithOptional(),
	)
	insertNet := api.NewTestMethod("insert").
		WithAPIVersion("2026-11-01").
		WithDocumentation("Creates a network.").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("global").WithLiteral("networks").Build()).
		WithInput(insertNetReq).
		WithBodyFieldPath("body").
		WithOutput(operation).
		WithSignatures(api.NewTestMethodSignature("project", "body"))

	getSubReq := api.NewTestMessage("getSubRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString).WithDocumentation("Project ID."),
		api.NewTestField("region").WithType(api.TypezString).WithDocumentation("Region name."),
		api.NewTestField("subnetwork").WithType(api.TypezString).WithDocumentation("Subnetwork name."),
	)
	getSub := api.NewTestMethod("get").
		WithAPIVersion("2026-11-01").
		WithDocumentation("Returns the specified subnetwork.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("regions").WithVariableNamed("region").
			WithLiteral("subnetworks").WithVariableNamed("subnetwork").Build()).
		WithInput(getSubReq).
		WithOutput(subnetwork).
		WithSignatures(api.NewTestMethodSignature("project", "region", "subnetwork"))

	netSvc := api.NewTestService("networks").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/compute").
		WithMethods(getNet, insertNet)
	subSvc := api.NewTestService("subnetworks").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/compute").
		WithMethods(getSub)

	model := api.NewTestAPI(
		[]*api.Message{network, operation, subnetwork, getNetReq, insertNetReq, getSubReq},
		nil,
		[]*api.Service{netSvc, subSvc},
	).WithName("compute").WithVersion("v1").WithRevision("20261106")

	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.networks.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("GetNetworkRequest"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(3)), End: new(int32(4))},
						},
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("network", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", false),
							testFieldDesc("project", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", false),
						},
					},
				},
			},
		},
	}
	return model, fds
}

func TestGenerateAndGenerateExports_SequentialSameModel(t *testing.T) {
	model, fds := buildEndToEndTestModel()
	protoOutDir := t.TempDir()
	exportOutDir := t.TempDir()
	cfg := &Config{
		CopyrightYear:        "2026",
		DiscoveryDocumentURL: "file:///workspace/generator/discovery/compute_public_google_rest_v1.json",
	}

	gotProtoPaths, err := Generate(t.Context(), model, protoOutDir, cfg, fds)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	wantProtoPaths := []string{
		"google/cloud/compute/networks/v1/networks.proto",
		"google/cloud/compute/subnetworks/v1/subnetworks.proto",
		"google/cloud/compute/v1/internal/common_000.proto",
		"google/cloud/compute/v1/internal/common_001.proto",
	}
	if diff := cmp.Diff(wantProtoPaths, gotProtoPaths); diff != "" {
		t.Fatalf("Generate() paths mismatch (-want +got):\n%s", diff)
	}

	// Verify generated service proto file (permissions + exact content).
	netProtoPath := filepath.Join(protoOutDir, "google/cloud/compute/networks/v1/networks.proto")
	info, err := os.Stat(netProtoPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 != 0 {
		t.Errorf("generated file should not be executable: %s (%o)", netProtoPath, info.Mode())
	}
	gotNetProto, err := os.ReadFile(netProtoPath)
	if err != nil {
		t.Fatal(err)
	}
	wantNetProto := `// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Generated by the C++ microgenerator.
// If you make any local changes, they will be lost.
// file:///workspace/generator/discovery/compute_public_google_rest_v1.json
// revision: 20261106

syntax = "proto3";

package google.cloud.cpp.compute.networks.v1;

import "google/api/annotations.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/cloud/compute/v1/internal/common_000.proto";
import "google/cloud/extended_operations.proto";

// Service for the networks resource.
// https://cloud.google.com/compute/docs/reference/rest/v1/networks
service Networks {
  option (google.api.default_host) = "compute.googleapis.com";
  option (google.api.api_version) = "2026-11-01";
  option (google.api.oauth_scopes) =
      "https://www.googleapis.com/auth/compute";

  // Returns the specified network.
  // https://cloud.google.com/compute/docs/reference/rest/v1/networks/get
  rpc GetNetwork(GetNetworkRequest) returns (google.cloud.cpp.compute.v1.Network) {
    option (google.api.http) = {
      get: "/compute/v1/projects/{project}/global/networks/{network}"
    };
    option (google.api.method_signature) = "project,network";
  }

  // Creates a network.
  // https://cloud.google.com/compute/docs/reference/rest/v1/networks/insert
  rpc InsertNetwork(InsertNetworkRequest) returns (google.cloud.cpp.compute.v1.Operation) {
    option (google.api.http) = {
      post: "/compute/v1/projects/{project}/global/networks"
      body: "network_resource"
    };
    option (google.api.method_signature) = "project,network_resource";
    option (google.cloud.operation_service) = "GlobalOperations";
  }
}

// Request message for GetNetwork.
message GetNetworkRequest {
  reserved 3;
  // Network name.
  string network = 1 [(google.api.field_behavior) = REQUIRED, json_name = "network"];

  // Project ID.
  string project = 2 [(google.api.field_behavior) = REQUIRED, json_name = "project"];
}

// Request message for InsertNetwork.
message InsertNetworkRequest {
  // The Network for this request.
  optional google.cloud.cpp.compute.v1.Network network_resource = 1 [json_name = "__json_request_body"];

  // Project ID.
  string project = 2 [(google.api.field_behavior) = REQUIRED, (google.cloud.operation_request_field) = "project", json_name = "project"];
}
`
	if diff := cmp.Diff(wantNetProto, string(gotNetProto)); diff != "" {
		t.Errorf("networks.proto mismatch (-want +got):\n%s", diff)
	}

	// Verify common proto with debug_redact and enum comments (including empty DEFAULT:).
	gotSubCommon, err := os.ReadFile(filepath.Join(protoOutDir, "google/cloud/compute/v1/internal/common_001.proto"))
	if err != nil {
		t.Fatal(err)
	}
	wantSubCommon := `// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Generated by the C++ microgenerator.
// If you make any local changes, they will be lost.
// file:///workspace/generator/discovery/compute_public_google_rest_v1.json
// revision: 20261106

syntax = "proto3";

package google.cloud.cpp.compute.v1;

// Represents a Subnetwork resource.
message Subnetwork {
  // Access key.
  optional string access_key = 1 [debug_redact = true, json_name = "accessKey"];

  // Current status.
  // DEFAULT:
  // READY: Resource is ready.
  optional string status = 2 [json_name = "status"];
}
`
	if diff := cmp.Diff(wantSubCommon, string(gotSubCommon)); diff != "" {
		t.Errorf("common_002.proto mismatch (-want +got):\n%s", diff)
	}

	// Now call GenerateExports immediately after Generate on the SAME *api.API!
	// This MUST NOT panic on SetAnnotations double-call!
	gotExportPaths, err := GenerateExports(t.Context(), model, exportOutDir, cfg)
	if err != nil {
		t.Fatalf("GenerateExports() after Generate() error: %v", err)
	}
	wantExportPaths := []string{
		"google/cloud/compute/networks/v1/networks_proto_export.h",
		"google/cloud/compute/subnetworks/v1/subnetworks_proto_export.h",
	}
	if diff := cmp.Diff(wantExportPaths, gotExportPaths); diff != "" {
		t.Fatalf("GenerateExports() paths mismatch (-want +got):\n%s", diff)
	}

	// Verify networks_proto_export.h includes common_001.pb.h via strings.Contains("subnetworks", "networks")!
	gotNetExport, err := os.ReadFile(filepath.Join(exportOutDir, "google/cloud/compute/networks/v1/networks_proto_export.h"))
	if err != nil {
		t.Fatal(err)
	}
	wantNetExport := `// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Generated by the Codegen C++ plugin.
// If you make any local changes, they will be lost.

// The contents of internal/common_xxx.proto files are subject to change, and it
// is not recommended to include their respective headers directly. Including
// the <service>.pb.h file transitively provides all the necessary proto
// definitions. However, it is not IWYU friendly. Including this header file
// uses IWYU pragmas to export the internal/common_xxx.pb.h files as an
// IWYU-friendly alternative.

#ifndef GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_COMPUTE_NETWORKS_V1_NETWORKS_PROTO_EXPORT_H
#define GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_COMPUTE_NETWORKS_V1_NETWORKS_PROTO_EXPORT_H

// IWYU pragma: begin_exports
#include "google/cloud/compute/v1/internal/common_000.pb.h"
#include "google/cloud/compute/v1/internal/common_001.pb.h"
// IWYU pragma: end_exports

#endif  // GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_COMPUTE_NETWORKS_V1_NETWORKS_PROTO_EXPORT_H
`
	if diff := cmp.Diff(wantNetExport, string(gotNetExport)); diff != "" {
		t.Errorf("networks_proto_export.h mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateExports_StandaloneReadOnly(t *testing.T) {
	model, _ := buildEndToEndTestModel()
	outDir := t.TempDir()
	cfg := &Config{CopyrightYear: "2026"}

	paths, err := GenerateExports(t.Context(), model, outDir, cfg)
	if err != nil {
		t.Fatalf("GenerateExports() error: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("GenerateExports() returned %d files, want 2", len(paths))
	}
	if model.Codec() != nil {
		t.Error("GenerateExports() must leave model.Codec() nil")
	}
}

func TestGenerate_Error(t *testing.T) {
	for _, test := range []struct {
		name  string
		ctx   func(t *testing.T) context.Context
		model *api.API
	}{
		{
			name: "canceled context",
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			model: api.NewTestAPI(nil, nil, nil).WithName("compute").WithVersion("v1"),
		},
		{
			name:  "nil model",
			ctx:   func(t *testing.T) context.Context { return t.Context() },
			model: nil,
		},
		{
			name:  "missing API name",
			ctx:   func(t *testing.T) context.Context { return t.Context() },
			model: api.NewTestAPI(nil, nil, nil).WithName("").WithVersion("v1"),
		},
		{
			name:  "missing API version",
			ctx:   func(t *testing.T) context.Context { return t.Context() },
			model: api.NewTestAPI(nil, nil, nil).WithName("compute").WithVersion(""),
		},
		{
			name: "missing service default host",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			model: api.NewTestAPI(nil, nil, []*api.Service{
				api.NewTestService("addresses"),
			}).WithName("compute").WithVersion("v1"),
		},
		{
			name:  "path traversal in API name",
			ctx:   func(t *testing.T) context.Context { return t.Context() },
			model: api.NewTestAPI(nil, nil, nil).WithName("../compute").WithVersion("v1"),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Generate(test.ctx(t), test.model, t.TempDir(), &Config{}, nil); err == nil {
				t.Error("Generate() expected error, got nil")
			}
			if _, err := GenerateExports(test.ctx(t), test.model, t.TempDir(), &Config{}); err == nil {
				t.Error("GenerateExports() expected error, got nil")
			}
		})
	}
}
