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
	"maps"
	"slices"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"
)

const (
	// protoReservedRangeStart and protoReservedRangeEnd bound the field number
	// range reserved for Protobuf implementation use.
	protoReservedRangeStart int32 = 19000
	protoReservedRangeEnd   int32 = 19999
	// maxReservedRangeSpan guards against malformed or unbounded reserved ranges
	// (such as "reserved 100 to max;") when expanding individual reserved numbers.
	maxReservedRangeSpan int32 = 100000
)

// descriptorIndex indexes existing compiled Protobuf message descriptors by
// fully-qualified name (without leading dot), keeping synthetic MapEntry
// descriptors in a separate lookup table.
type descriptorIndex struct {
	messages   map[string]*descriptorpb.DescriptorProto
	mapEntries map[string]*descriptorpb.DescriptorProto
}

func newDescriptorIndex(fds *descriptorpb.FileDescriptorSet) *descriptorIndex {
	idx := &descriptorIndex{
		messages:   make(map[string]*descriptorpb.DescriptorProto),
		mapEntries: make(map[string]*descriptorpb.DescriptorProto),
	}
	if fds == nil {
		return idx
	}
	for _, file := range fds.GetFile() {
		pkg := file.GetPackage()
		for _, msg := range file.GetMessageType() {
			idx.indexMessage(pkg, msg)
		}
	}
	return idx
}

func (idx *descriptorIndex) indexMessage(prefix string, msg *descriptorpb.DescriptorProto) {
	qualified := msg.GetName()
	if prefix != "" {
		qualified = prefix + "." + qualified
	}
	if msg.GetOptions().GetMapEntry() {
		idx.mapEntries[qualified] = msg
		return
	}
	idx.messages[qualified] = msg
	for _, nested := range msg.GetNestedType() {
		idx.indexMessage(qualified, nested)
	}
}

func (idx *descriptorIndex) lookup(qualifiedName string) *descriptorpb.DescriptorProto {
	if idx == nil {
		return nil
	}
	return idx.messages[qualifiedName]
}

func (idx *descriptorIndex) lookupMapEntry(qualifiedName string) *descriptorpb.DescriptorProto {
	if idx == nil {
		return nil
	}
	return idx.mapEntries[qualifiedName]
}

// messageNumbering tracks field number assignment and reserved numbers for a
// single Protobuf message against its prior compiled descriptor, if any.
type messageNumbering struct {
	qualifiedName   string
	existing        *descriptorpb.DescriptorProto
	idx             *descriptorIndex
	existingByName  map[string]*descriptorpb.FieldDescriptorProto
	reserved        map[int32]bool
	seenCurrent     map[string]bool
	nextFieldNumber int32
}

func newMessageNumbering(qualifiedName string, idx *descriptorIndex) (*messageNumbering, error) {
	existing := idx.lookup(qualifiedName)
	mn := &messageNumbering{
		qualifiedName:   qualifiedName,
		existing:        existing,
		idx:             idx,
		existingByName:  make(map[string]*descriptorpb.FieldDescriptorProto),
		reserved:        make(map[int32]bool),
		seenCurrent:     make(map[string]bool),
		nextFieldNumber: 1,
	}
	if existing == nil {
		return mn, nil
	}

	var maxNext int32
	for _, r := range existing.GetReservedRange() {
		start := r.GetStart()
		end := r.GetEnd()
		if end <= start {
			continue
		}
		if end-start > maxReservedRangeSpan {
			return nil, fmt.Errorf("message %s has oversized reserved range [%d, %d)", qualifiedName, start, end)
		}
		for n := start; n < end; n++ {
			mn.reserved[n] = true
		}
		maxNext = max(maxNext, end)
	}
	for _, f := range existing.GetField() {
		mn.existingByName[f.GetName()] = f
		maxNext = max(maxNext, f.GetNumber()+1)
	}
	if maxNext > 0 {
		mn.nextFieldNumber = maxNext
	}
	return mn, nil
}

// assignFieldNumber preserves an existing field's number when its canonical
// type matches (or is an allowed Any->Struct/Value migration), returns an error
// on breaking type changes, and allocates the next available number for new fields.
func (mn *messageNumbering) assignFieldNumber(snakeName, wantTypeSpec string) (int32, error) {
	mn.seenCurrent[snakeName] = true
	if ef, ok := mn.existingByName[snakeName]; ok {
		existingTypeSpec, err := canonicalExistingFieldType(ef, mn.idx)
		if err != nil {
			return 0, fmt.Errorf("message %s field %s: %w", mn.qualifiedName, snakeName, err)
		}
		if existingTypeSpec == wantTypeSpec || isAllowedTypeMigration(existingTypeSpec, wantTypeSpec) {
			return ef.GetNumber(), nil
		}
		return 0, fmt.Errorf(
			"message %s has field %s whose type has changed from %q to %q",
			mn.qualifiedName, snakeName, existingTypeSpec, wantTypeSpec,
		)
	}

	if mn.nextFieldNumber >= protoReservedRangeStart && mn.nextFieldNumber <= protoReservedRangeEnd {
		mn.nextFieldNumber = protoReservedRangeEnd + 1
	}
	num := mn.nextFieldNumber
	mn.nextFieldNumber++
	return num, nil
}

// reservedNumbers returns the sorted union of pre-existing reserved numbers and
// numbers belonging to existing fields removed from the current message.
func (mn *messageNumbering) reservedNumbers() []int32 {
	if mn.existing == nil {
		return nil
	}
	all := maps.Clone(mn.reserved)
	for _, f := range mn.existing.GetField() {
		if !mn.seenCurrent[f.GetName()] {
			all[f.GetNumber()] = true
		}
	}
	if len(all) == 0 {
		return nil
	}
	nums := slices.Collect(maps.Keys(all))
	slices.Sort(nums)
	return nums
}

// formatReserved returns the comma-separated reserved field number list (never
// "to" ranges), or "" if the message has no reserved field numbers.
func (mn *messageNumbering) formatReserved() string {
	nums := mn.reservedNumbers()
	if len(nums) == 0 {
		return ""
	}
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.FormatInt(int64(n), 10)
	}
	return strings.Join(parts, ", ")
}

func isAllowedTypeMigration(existingTypeSpec, wantTypeSpec string) bool {
	if !strings.Contains(existingTypeSpec, "google.protobuf.Any") {
		return false
	}
	return strings.Contains(wantTypeSpec, "google.protobuf.Struct") ||
		strings.Contains(wantTypeSpec, "google.protobuf.Value")
}

func canonicalExistingFieldType(f *descriptorpb.FieldDescriptorProto, idx *descriptorIndex) (string, error) {
	if f.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED &&
		f.GetType() == descriptorpb.FieldDescriptorProto_TYPE_MESSAGE {
		if entry := idx.lookupMapEntry(strings.TrimPrefix(f.GetTypeName(), ".")); entry != nil {
			var keyField, valField *descriptorpb.FieldDescriptorProto
			for _, ef := range entry.GetField() {
				switch ef.GetName() {
				case "key":
					keyField = ef
				case "value":
					valField = ef
				}
			}
			if keyField == nil || valField == nil {
				return "", fmt.Errorf("malformed map entry %q", f.GetTypeName())
			}
			keyType, err := canonicalScalarOrMessageType(keyField)
			if err != nil {
				return "", err
			}
			valType, err := canonicalScalarOrMessageType(valField)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("map<%s, %s>", keyType, valType), nil
		}
	}
	baseType, err := canonicalScalarOrMessageType(f)
	if err != nil {
		return "", err
	}
	switch {
	case f.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED:
		return "repeated " + baseType, nil
	case f.GetProto3Optional():
		return "optional " + baseType, nil
	default:
		return baseType, nil
	}
}

func canonicalScalarOrMessageType(f *descriptorpb.FieldDescriptorProto) (string, error) {
	switch f.GetType() {
	case descriptorpb.FieldDescriptorProto_TYPE_BOOL:
		return "bool", nil
	case descriptorpb.FieldDescriptorProto_TYPE_INT32:
		return "int32", nil
	case descriptorpb.FieldDescriptorProto_TYPE_UINT32:
		return "uint32", nil
	case descriptorpb.FieldDescriptorProto_TYPE_INT64:
		return "int64", nil
	case descriptorpb.FieldDescriptorProto_TYPE_UINT64:
		return "uint64", nil
	case descriptorpb.FieldDescriptorProto_TYPE_FLOAT:
		return "float", nil
	case descriptorpb.FieldDescriptorProto_TYPE_DOUBLE:
		return "double", nil
	case descriptorpb.FieldDescriptorProto_TYPE_STRING:
		return "string", nil
	case descriptorpb.FieldDescriptorProto_TYPE_BYTES:
		return "bytes", nil
	case descriptorpb.FieldDescriptorProto_TYPE_FIXED32:
		return "fixed32", nil
	case descriptorpb.FieldDescriptorProto_TYPE_FIXED64:
		return "fixed64", nil
	case descriptorpb.FieldDescriptorProto_TYPE_SFIXED32:
		return "sfixed32", nil
	case descriptorpb.FieldDescriptorProto_TYPE_SFIXED64:
		return "sfixed64", nil
	case descriptorpb.FieldDescriptorProto_TYPE_SINT32:
		return "sint32", nil
	case descriptorpb.FieldDescriptorProto_TYPE_SINT64:
		return "sint64", nil
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		return strings.TrimPrefix(f.GetTypeName(), "."), nil
	default:
		return "", fmt.Errorf("unsupported descriptor field type %v", f.GetType())
	}
}
