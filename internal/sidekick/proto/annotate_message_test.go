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
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestAnnotateMessage_NestedAndReservedTemplateRender(t *testing.T) {
	dataItem := api.NewTestMessage("data").
		WithDocumentation("Synthetic nested doc that must NOT be emitted.").
		WithFields(
			api.NewTestField("key").WithType(api.TypezString).WithOptional().WithDocumentation("Key name."),
			api.NewTestField("value").WithType(api.TypezString).WithOptional().WithDocumentation("Key value."),
		)
	warning := api.NewTestMessage("warning").
		WithDocumentation("Also must NOT be emitted.").
		WithMessages(dataItem).
		WithFields(
			api.NewTestField("code").WithType(api.TypezString).WithOptional().WithDocumentation("Warning code."),
			api.NewTestField("data").WithMessageType(dataItem).WithRepeated().WithDocumentation("Metadata entries."),
		)
	op := api.NewTestMessage("Operation").
		WithDocumentation("Represents an Operation.").
		WithMessages(warning).
		WithFields(
			api.NewTestField("warning").WithMessageType(warning).WithOptional().WithDocumentation("Optional warning."),
			api.NewTestField("accessKey").WithType(api.TypezString).WithOptional().WithDocumentation("Secret key."),
		)

	model := api.NewTestAPI([]*api.Message{op}, nil, nil)
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Operation"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(14)), End: new(int32(15))},
						},
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("access_key", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
							testFieldDesc("deleted_old", 3, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
							testFieldDesc("warning", 5, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, ".google.cloud.cpp.compute.v1.Operation.Warning", true),
						},
						NestedType: []*descriptorpb.DescriptorProto{
							{
								Name: new("Warning"),
								Field: []*descriptorpb.FieldDescriptorProto{
									testFieldDesc("code", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
									testFieldDesc("data", 4, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.cloud.cpp.compute.v1.Operation.Warning.DataItem", false),
								},
							},
						},
					},
				},
			},
		},
	}

	c := newCodec(&Config{})
	ann, err := c.annotateMessage(model, op, messageContext{
		protoName:     "Operation",
		qualifiedName: "google.cloud.cpp.compute.v1.Operation",
		enclosingPkg:  "google.cloud.cpp.compute.v1",
		commonPkg:     "google.cloud.cpp.compute.v1",
		nestingDepth:  0,
		descriptors:   newDescriptorIndex(fds),
	})
	if err != nil {
		t.Fatalf("annotateMessage() error: %v", err)
	}

	got, err := parsedTemplates.Execute("templates/partials/message", ann)
	if err != nil {
		t.Fatalf("Execute(message) error: %v", err)
	}

	want := `// Represents an Operation.
message Operation {
  reserved 3, 14;
  // Secret key.
  optional string access_key = 1 [debug_redact = true, json_name = "accessKey"];

  message Warning {
    // Warning code.
    optional string code = 2 [json_name = "code"];

    message DataItem {
      // Key name.
      optional string key = 1 [json_name = "key"];

      // Key value.
      optional string value = 2 [json_name = "value"];
    }

    // Metadata entries.
    repeated DataItem data = 4 [json_name = "data"];
  }

  // Optional warning.
  optional Warning warning = 5 [json_name = "warning"];
}
`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rendered message mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateMessage_EmptyMessage(t *testing.T) {
	empty := api.NewTestMessage("StrictPriorityPolicy").
		WithDocumentation("Specify configuration for StrictPriorityPolicy.")
	model := api.NewTestAPI([]*api.Message{empty}, nil, nil)
	c := newCodec(&Config{})

	ann, err := c.annotateMessage(model, empty, messageContext{
		protoName:     "StrictPriorityPolicy",
		qualifiedName: "google.cloud.cpp.compute.v1.StrictPriorityPolicy",
		enclosingPkg:  "google.cloud.cpp.compute.v1",
		commonPkg:     "google.cloud.cpp.compute.v1",
	})
	if err != nil {
		t.Fatalf("annotateMessage() error: %v", err)
	}
	got, err := parsedTemplates.Execute("templates/partials/message", ann)
	if err != nil {
		t.Fatalf("Execute(message) error: %v", err)
	}
	want := `// Specify configuration for StrictPriorityPolicy.
message StrictPriorityPolicy {}
`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rendered empty message mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateMessage_NestedFirstAfterReserved(t *testing.T) {
	accelItem := api.NewTestMessage("accelerators").WithFields(
		api.NewTestField("count").WithType(api.TypezInt32).WithOptional().WithDocumentation("Card count."),
	)
	mt := api.NewTestMessage("MachineType").
		WithMessages(accelItem).
		WithFields(
			api.NewTestField("accelerators").WithMessageType(accelItem).WithRepeated().WithDocumentation("Accelerator list."),
		)
	model := api.NewTestAPI([]*api.Message{mt}, nil, nil)
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("MachineType"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(14)), End: new(int32(15))},
						},
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("accelerators", 1, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.cloud.cpp.compute.v1.MachineType.AcceleratorsItem", false),
						},
					},
				},
			},
		},
	}

	c := newCodec(&Config{})
	ann, err := c.annotateMessage(model, mt, messageContext{
		protoName:     "MachineType",
		qualifiedName: "google.cloud.cpp.compute.v1.MachineType",
		enclosingPkg:  "google.cloud.cpp.compute.v1",
		commonPkg:     "google.cloud.cpp.compute.v1",
		descriptors:   newDescriptorIndex(fds),
	})
	if err != nil {
		t.Fatalf("annotateMessage() error: %v", err)
	}
	got, err := parsedTemplates.Execute("templates/partials/message", ann)
	if err != nil {
		t.Fatalf("Execute(message) error: %v", err)
	}
	want := `message MachineType {
  reserved 14;
  message AcceleratorsItem {
    // Card count.
    optional int32 count = 1 [json_name = "count"];
  }

  // Accelerator list.
  repeated AcceleratorsItem accelerators = 1 [json_name = "accelerators"];
}
`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rendered MachineType mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateMessage_Error(t *testing.T) {
	// Build a chain of nested inline messages exceeding maxMessageNestingDepth (32).
	cur := api.NewTestMessage("leaf").WithFields(
		api.NewTestField("val").WithType(api.TypezString).WithOptional(),
	)
	for i := range maxMessageNestingDepth + 1 {
		child := cur
		name := fmt.Sprintf("level%d", i)
		cur = api.NewTestMessage(name).
			WithMessages(child).
			WithFields(api.NewTestField("child").WithMessageType(child).WithOptional())
	}
	model := api.NewTestAPI([]*api.Message{cur}, nil, nil)
	c := newCodec(&Config{})
	_, err := c.annotateMessage(model, cur, messageContext{
		protoName:     cur.Name(),
		qualifiedName: "test." + cur.Name(),
		enclosingPkg:  "test",
		commonPkg:     "test",
	})
	if err == nil {
		t.Error("expected maximum nesting depth error, got nil")
	}
}

func TestAnnotateRequestMessage_SortingAndResourceSuffix(t *testing.T) {
	// Ref name already ending in Resource must not duplicate "_resource".
	bodyType := api.NewTestMessage("CustomResource")
	reqMsg := api.NewTestMessage("insertRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("zone").WithType(api.TypezString).WithDocumentation("Zone name."),
		api.NewTestField("body").WithMessageType(bodyType).WithOptional(),
		api.NewTestField("project").WithType(api.TypezString).WithDocumentation("Project ID."),
		api.NewTestField("requestId").WithType(api.TypezString).WithOptional().WithDocumentation("Request ID."),
	)
	method := api.NewTestMethod("insert").
		WithInput(reqMsg).
		WithBodyFieldPath("body")
	model := api.NewTestAPI([]*api.Message{bodyType, reqMsg}, nil, nil)

	c := newCodec(&Config{})
	ann, err := c.annotateRequestMessage(
		model,
		method,
		"InsertCustom",
		"google.cloud.cpp.compute.customs.v1",
		"google.cloud.cpp.compute.v1",
		true,
		nil,
	)
	if err != nil {
		t.Fatalf("annotateRequestMessage() error: %v", err)
	}

	// Sorted ASCII keys: "custom_resource" < "project" < "requestId" < "zone".
	var gotNames []string
	var gotJSONNames []string
	var gotOpFields []string
	for _, f := range ann.Fields {
		gotNames = append(gotNames, f.Name)
		gotJSONNames = append(gotJSONNames, f.JSONName)
		if f.OperationRequestField != "" {
			gotOpFields = append(gotOpFields, f.OperationRequestField)
		}
	}
	if diff := cmp.Diff([]string{"custom_resource", "project", "request_id", "zone"}, gotNames); diff != "" {
		t.Errorf("request field order mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"__json_request_body", "project", "requestId", "zone"}, gotJSONNames); diff != "" {
		t.Errorf("request json_names mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"project", "zone"}, gotOpFields); diff != "" {
		t.Errorf("operation_request_field mismatch (-want +got):\n%s", diff)
	}
}
