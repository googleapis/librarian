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
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/types/descriptorpb"
)

func testFieldDesc(
	name string,
	num int32,
	typ descriptorpb.FieldDescriptorProto_Type,
	label descriptorpb.FieldDescriptorProto_Label,
	typeName string,
	proto3Optional bool,
) *descriptorpb.FieldDescriptorProto {
	f := &descriptorpb.FieldDescriptorProto{
		Name:   new(name),
		Number: new(num),
		Type:   typ.Enum(),
		Label:  label.Enum(),
	}
	if typeName != "" {
		f.TypeName = new(typeName)
	}
	if proto3Optional {
		f.Proto3Optional = new(true)
	}
	return f
}

func testMapEntryDesc(
	name string,
	valType descriptorpb.FieldDescriptorProto_Type,
	valTypeName string,
) *descriptorpb.DescriptorProto {
	return &descriptorpb.DescriptorProto{
		Name:    new(name),
		Options: &descriptorpb.MessageOptions{MapEntry: new(true)},
		Field: []*descriptorpb.FieldDescriptorProto{
			testFieldDesc("key", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", false),
			testFieldDesc("value", 2, valType, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, valTypeName, false),
		},
	}
}

func TestDescriptorIndex_NilAndEmpty(t *testing.T) {
	idx := newDescriptorIndex(nil)
	if idx.lookup("google.cloud.cpp.compute.v1.Address") != nil {
		t.Fatal("expected nil lookup on empty descriptor index")
	}
	mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Address", idx)
	if err != nil {
		t.Fatalf("newMessageNumbering() error: %v", err)
	}
	n1, err := mn.assignFieldNumber("alpha", "optional string")
	if err != nil {
		t.Fatalf("assignFieldNumber(alpha) error: %v", err)
	}
	n2, err := mn.assignFieldNumber("beta", "optional int32")
	if err != nil {
		t.Fatalf("assignFieldNumber(beta) error: %v", err)
	}
	if diff := cmp.Diff([]int32{1, 2}, []int32{n1, n2}); diff != "" {
		t.Errorf("field numbers mismatch (-want +got):\n%s", diff)
	}
	if got := mn.reservedNumbers(); len(got) != 0 {
		t.Errorf("reservedNumbers() = %v, want empty", got)
	}
}

func TestMessageNumbering_PreserveDeleteAndReserve(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    new("common_000.proto"),
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Disk"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(2)), End: new(int32(3))},
							{Start: new(int32(5)), End: new(int32(7))},
						},
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("name", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
							testFieldDesc("removed_field", 3, descriptorpb.FieldDescriptorProto_TYPE_INT32, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
							testFieldDesc("labels", 4, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.cloud.cpp.compute.v1.Disk.LabelsEntry", false),
							testFieldDesc("required_id", 8, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", false),
						},
						NestedType: []*descriptorpb.DescriptorProto{
							testMapEntryDesc("LabelsEntry", descriptorpb.FieldDescriptorProto_TYPE_STRING, ""),
							{
								Name: new("Inner"),
								Field: []*descriptorpb.FieldDescriptorProto{
									testFieldDesc("code", 4, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
								},
							},
						},
					},
				},
			},
		},
	}

	idx := newDescriptorIndex(fds)
	if idx.lookup("google.cloud.cpp.compute.v1.Disk.LabelsEntry") != nil {
		t.Fatal("MapEntry must not be indexed as a regular message")
	}
	if idx.lookup("google.cloud.cpp.compute.v1.Disk.Inner") == nil {
		t.Fatal("nested message Disk.Inner must be indexed")
	}

	mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Disk", idx)
	if err != nil {
		t.Fatalf("newMessageNumbering() error: %v", err)
	}

	got := make(map[string]int32)
	for _, field := range []struct {
		name string
		spec string
	}{
		{name: "added_field", spec: "optional bool"},
		{name: "labels", spec: "map<string, string>"},
		{name: "name", spec: "optional string"},
		{name: "required_id", spec: "string"},
	} {
		num, err := mn.assignFieldNumber(field.name, field.spec)
		if err != nil {
			t.Fatalf("assignFieldNumber(%s) error: %v", field.name, err)
		}
		got[field.name] = num
	}

	want := map[string]int32{
		"added_field": 9, // max(reserved end 7, max field 8+1 = 9)
		"labels":      4,
		"name":        1,
		"required_id": 8,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("assigned numbers mismatch (-want +got):\n%s", diff)
	}

	// Reserved ranges [2,3), [5,7) + deleted field 3 -> sorted individual numbers [2, 3, 5, 6].
	if diff := cmp.Diff([]int32{2, 3, 5, 6}, mn.reservedNumbers()); diff != "" {
		t.Errorf("reservedNumbers() mismatch (-want +got):\n%s", diff)
	}

	// Verify nested message numbers are preserved independently.
	nestedMN, err := newMessageNumbering("google.cloud.cpp.compute.v1.Disk.Inner", idx)
	if err != nil {
		t.Fatalf("newMessageNumbering(Inner) error: %v", err)
	}
	codeNum, err := nestedMN.assignFieldNumber("code", "optional string")
	if err != nil {
		t.Fatalf("assignFieldNumber(code) error: %v", err)
	}
	if codeNum != 4 {
		t.Errorf("Inner.code number = %d, want 4", codeNum)
	}
}

func TestMessageNumbering_NewFieldAfterReservedRangeEnd(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Sparse"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(10)), End: new(int32(12))},
						},
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("id", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
						},
					},
				},
			},
		},
	}
	idx := newDescriptorIndex(fds)
	mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Sparse", idx)
	if err != nil {
		t.Fatalf("newMessageNumbering() error: %v", err)
	}
	if _, err := mn.assignFieldNumber("id", "optional string"); err != nil {
		t.Fatal(err)
	}
	newNum, err := mn.assignFieldNumber("fresh", "optional string")
	if err != nil {
		t.Fatal(err)
	}
	if newNum != 12 {
		t.Errorf("fresh field number = %d, want 12 (reserved range end)", newNum)
	}
}

func TestMessageNumbering_AnyToStructAndValueMigration(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Payload"),
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("metadata", 3, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, ".google.protobuf.Any", true),
							testFieldDesc("items", 7, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.protobuf.Any", false),
							testFieldDesc("attrs", 9, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.cloud.cpp.compute.v1.Payload.AttrsEntry", false),
						},
						NestedType: []*descriptorpb.DescriptorProto{
							testMapEntryDesc("AttrsEntry", descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, ".google.protobuf.Any"),
						},
					},
				},
			},
		},
	}

	idx := newDescriptorIndex(fds)
	mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Payload", idx)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		field string
		want  int32
		spec  string
	}{
		{field: "metadata", want: 3, spec: "optional google.protobuf.Struct"},
		{field: "items", want: 7, spec: "repeated google.protobuf.Value"},
		{field: "attrs", want: 9, spec: "map<string, google.protobuf.Value>"},
	} {
		got, err := mn.assignFieldNumber(test.field, test.spec)
		if err != nil {
			t.Fatalf("assignFieldNumber(%s) unexpected error: %v", test.field, err)
		}
		if got != test.want {
			t.Errorf("assignFieldNumber(%s) = %d, want %d", test.field, got, test.want)
		}
	}
}

func TestMessageNumbering_SkipsProtobufReservedRange(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("test"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Huge"),
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("prev", 18999, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
						},
					},
				},
			},
		},
	}
	idx := newDescriptorIndex(fds)
	mn, err := newMessageNumbering("test.Huge", idx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mn.assignFieldNumber("prev", "optional string"); err != nil {
		t.Fatal(err)
	}
	got, err := mn.assignFieldNumber("next", "optional string")
	if err != nil {
		t.Fatal(err)
	}
	if got != 20000 {
		t.Errorf("next field number = %d, want 20000", got)
	}
}

func TestMessageNumbering_Error(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Package: new("google.cloud.cpp.compute.v1"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("Breaking"),
						Field: []*descriptorpb.FieldDescriptorProto{
							testFieldDesc("scalar", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL, "", true),
							testFieldDesc("tags", 2, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_LABEL_REPEATED, ".google.cloud.cpp.compute.v1.Breaking.TagsEntry", false),
						},
						NestedType: []*descriptorpb.DescriptorProto{
							testMapEntryDesc("TagsEntry", descriptorpb.FieldDescriptorProto_TYPE_STRING, ""),
						},
					},
					{
						Name: new("UnboundedReserve"),
						ReservedRange: []*descriptorpb.DescriptorProto_ReservedRange{
							{Start: new(int32(100)), End: new(int32(536870912))},
						},
					},
				},
			},
		},
	}
	idx := newDescriptorIndex(fds)

	for _, test := range []struct {
		name  string
		field string
		spec  string
	}{
		{name: "scalar type changed", field: "scalar", spec: "optional int32"},
		{name: "optional to repeated", field: "scalar", spec: "repeated string"},
		{name: "optional to required", field: "scalar", spec: "string"},
		{name: "map value type changed", field: "tags", spec: "map<string, int32>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			mn, err := newMessageNumbering("google.cloud.cpp.compute.v1.Breaking", idx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := mn.assignFieldNumber(test.field, test.spec); err == nil {
				t.Errorf("assignFieldNumber(%s, %q) expected breaking-change error, got nil", test.field, test.spec)
			}
		})
	}

	t.Run("oversized reserved range", func(t *testing.T) {
		if _, err := newMessageNumbering("google.cloud.cpp.compute.v1.UnboundedReserve", idx); err == nil {
			t.Error("expected error for oversized reserved range, got nil")
		}
	})
}
