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

package swift

import (
	"fmt"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type fieldAnnotations struct {
	// Name is the name of the field in the generated `struct`.
	//
	// The naming convention in Swift is to use camelCase, same as OpenAPI and discovery doc. However, most of the
	// Google Cloud services use Protobuf where the convention is `snake_case`.
	Name string

	// FieldType is name type of the field in the generated `struct`.
	//
	// This includes the optional (`T?`), repeated (`[T]`), and map (`[K: V]`) decorators.
	FieldType string

	// BaseFieldType is `FieldType` without optional/repeated decorations.
	//
	// This is used in the templates, which sometimes need to refer to the underlying type.
	BaseFieldType string

	// KeyType is the key's Swift type for maps and empty otherwise.
	KeyType string

	// ValueType is the value's Swift type for maps and empty otherwise.
	ValueType string

	// PackageName is the name of the source specification (Protobuf) package defining the type of this field.
	PackageName string

	// DocLines is the field documentation broken by lines with any filtering / corrections for Swift.
	DocLines []string

	// OneOfChecker is the name of a function to set the oneof containing this field.
	//
	// This is empty for fields that are not part of a oneof group.
	OneOfChecker string

	// Recursive is true if the field is a recursive reference to another message.
	Recursive bool

	// Decoding controls how the field is decoded.
	Decoding DecodingStyle

	// Encoding controls how the field is encoded.
	Encoding EncodingStyle

	// UrlSafeValue is true if the value is a `bytes` and should be serialized
	// and deserialized using URL-safe encoding.
	UrlSafeValue bool

	// Model points to the annotations for the model.
	Model *modelAnnotations

	// The name of the field on the underlying SwiftProtobuf type.
	ProtoFieldName string

	// The PascalCase name of the field on the underlying SwiftProtobuf type (used for hasField helpers).
	ProtoFieldNamePascal string

	// PrimitiveFieldType is the raw Swift type name without any decorators or boxing wrappers (e.g. `Node`).
	//
	// This differs from `BaseFieldType` for recursive message fields: for recursive fields,
	// `BaseFieldType` is boxed as `GoogleWKT.WKTRecursive<Node>` for struct property declarations,
	// whereas `PrimitiveFieldType` remains the raw unwrapped type `Node` so that conversions can call
	// `WktPackage.WKTRecursive(value: try Node(proto: proto.childNode))`.
	PrimitiveFieldType string

	// ValueField holds the value field of a map, for inspecting whether the value is an object or enum.
	ValueField *api.Field

	// LROAnyConverter names the converter to use for this `Any` field, or is
	// empty to convert it generically.
	//
	// Only the `Any` fields of `google.longrunning.Operation` set this. See
	// `annotateLROAnyFields`.
	LROAnyConverter string

	// DiagnoseType is true when declarations naming this field's type need
	// `@diagnose` to suppress a deprecation warning.
	//
	// Naming a deprecated message or enum warns even when the field itself is
	// not deprecated. A deprecated field needs nothing: Swift does not report
	// deprecated references inside a deprecated declaration.
	DiagnoseType bool
}

// DecodingStyle defines an enumeration for decoding fields.
type DecodingStyle int

// EncodingStyle defines an enumeration for encoding fields.
type EncodingStyle int

const (
	// DecodingSimple means that the field is decoded using a simple `.decode()`
	// call.
	DecodingSimple DecodingStyle = iota

	// DecodingOptional means that the field is decoded using a
	// `.decodeIfPresent()` call.
	DecodingOptional

	// DecodingExplicitNull means that the field is decoded using
	// `.contains()` and `.decode()`, preserving explicit JSON `null` values.
	DecodingExplicitNull

	// DecodingMapCustomKey means that the field is a map, with non-string keys
	// and requires mapping through a string-keyed temporary.
	DecodingMapCustomKey
)

const (
	// EncodingSimple means that the field is encoded using a simple `.encode()` call.
	EncodingSimple EncodingStyle = iota

	// EncodingOptional means that the field is encoded using an `.encodeIfPresent()` call.
	EncodingOptional

	// EncodingSingularEnum means that the field is a non-optional singular enum
	// encoded only when its value differs from the default value.
	EncodingSingularEnum

	// EncodingMapCustomKey means that the field is a map, with non-string keys
	// and requires mapping through a string-keyed temporary.
	EncodingMapCustomKey
)

// IsStringKeyed returns true if the field is a map field and the key is a
// string type.
func (a *fieldAnnotations) IsStringKeyed() bool {
	return a.KeyType == "Swift.String"
}

// IsDecodingSimple is used in templates to check for simple decoding.
func (a *fieldAnnotations) IsDecodingSimple() bool {
	return a.Decoding == DecodingSimple
}

// IsDecodingOptional is used in templates to check for optional decoding.
func (a *fieldAnnotations) IsDecodingOptional() bool {
	return a.Decoding == DecodingOptional
}

// IsDecodingExplicitNull is used in templates to check for explicit-null decoding.
func (a *fieldAnnotations) IsDecodingExplicitNull() bool {
	return a.Decoding == DecodingExplicitNull
}

// IsDecodingMapCustomKey is used in templates to check for custom-key map decoding.
func (a *fieldAnnotations) IsDecodingMapCustomKey() bool {
	return a.Decoding == DecodingMapCustomKey
}

// IsEncodingSimple is used in templates to check for simple encoding.
func (a *fieldAnnotations) IsEncodingSimple() bool {
	return a.Encoding == EncodingSimple
}

// IsEncodingOptional is used in templates to check for optional encoding.
func (a *fieldAnnotations) IsEncodingOptional() bool {
	return a.Encoding == EncodingOptional
}

// IsEncodingSingularEnum is used in templates to check for non-optional singular enum encoding.
func (a *fieldAnnotations) IsEncodingSingularEnum() bool {
	return a.Encoding == EncodingSingularEnum
}

// IsEncodingMapCustomKey is used in templates to check for custom-key map encoding.
func (a *fieldAnnotations) IsEncodingMapCustomKey() bool {
	return a.Encoding == EncodingMapCustomKey
}

func (c *codec) annotateField(field *api.Field, model *modelAnnotations) (*fieldAnnotations, error) {
	parts, err := c.fieldTypeName(field)
	if err != nil {
		return nil, err
	}
	docLines, err := c.formatDocumentation(field.Documentation(), field.Scopes())
	if err != nil {
		return nil, err
	}
	packageName, err := c.fieldPackage(field)
	if err != nil {
		return nil, err
	}

	annotations := &fieldAnnotations{
		Name:                 camelCase(field.Name()),
		FieldType:            parts.Full,
		BaseFieldType:        parts.Base,
		KeyType:              parts.Key,
		ValueType:            parts.Value,
		PackageName:          packageName,
		DocLines:             docLines,
		Decoding:             DecodingSimple,
		Encoding:             EncodingSimple,
		Model:                model,
		ProtoFieldName:       protoFieldName(field.Name()),
		ProtoFieldNamePascal: protoFieldNamePascal(field.Name()),
	}
	// Swift value types (structs) cannot contain recursive references directly because their
	// size must be known at compile time. To break the cycle, we wrap the reference in a box type
	// when the following conditions are met:
	// 1. field.Recursive: The field is part of a recursive reference cycle.
	// 2. field.Singular(): Repeated fields ([T]) and Maps ([K: V]) store their elements dynamically
	//    on the heap, so they do not cause compile-time infinite struct size issues.
	// 3. !field.IsOneOf: Oneof fields are nested inside a Swift enum which handles recursive boxing
	//    automatically using the native indirect case mechanism.
	if field.Recursive() && field.Singular() && !field.IsOneOf() {
		annotations.Recursive = true
		annotations.BaseFieldType = fmt.Sprintf("%s.WKTRecursive<%s>", wellKnownSwiftPackage, parts.Base)
		annotations.FieldType = annotations.BaseFieldType + "?"
		annotations.Decoding = DecodingOptional
		annotations.Encoding = EncodingOptional
	}
	if field.Typez() == api.TypezMap {
		if !annotations.IsStringKeyed() {
			annotations.Decoding = DecodingMapCustomKey
			annotations.Encoding = EncodingMapCustomKey
		}
		mapType, err := lookupMap(c.Model, field)
		if err != nil {
			return nil, err
		}
		if mapType.Key() == nil || mapType.Value() == nil {
			return nil, fmt.Errorf("map field %q missing key or value", field.ID())
		}
		// Multiple map fields can share the same synthetic Map entry, so avoid
		// re-annotating its key and value fields if already annotated.
		if mapType.Key().Codec() == nil {
			if _, err := c.annotateField(mapType.Key(), model); err != nil {
				return nil, err
			}
		}
		if mapType.Value().Codec() == nil {
			if _, err := c.annotateField(mapType.Value(), model); err != nil {
				return nil, err
			}
		}
		annotations.ValueField = mapType.Value()
	}
	if field.Optional() {
		annotations.Decoding = DecodingOptional
		annotations.Encoding = EncodingOptional
	} else if field.Singular() && field.IsEnum() && !field.IsOneOf() {
		annotations.Encoding = EncodingSingularEnum
	}
	if isExplicitNullField(field) {
		annotations.Decoding = DecodingExplicitNull
	}
	if field.IsOneOf() && field.Group() != nil {
		if oneofAnn, ok := field.Group().Codec().(*oneOfAnnotations); ok {
			annotations.OneOfChecker = oneofAnn.Checker
		}
	}
	if c.UrlSafeForBytes {
		if field.Typez() == api.TypezBytes {
			annotations.UrlSafeValue = true
		}
		if field.Typez() == api.TypezMap && annotations.ValueType == "Foundation.Data" {
			annotations.UrlSafeValue = true
		}
	}
	// PrimitiveFieldType represents a single unwrapped primitive or message element type (e.g. `Node`).
	// For map fields, parts.Base is the full dictionary type `[K: V]`,
	// (which is not a single primitive/scalar type) so PrimitiveFieldType remains empty
	// and map entry components are inspected via KeyType, ValueType, and ValueField instead.
	if field.Typez() != api.TypezMap {
		annotations.PrimitiveFieldType = parts.Base
	}
	deprecatedType, err := c.fieldTypeDeprecated(field)
	if err != nil {
		return nil, err
	}
	annotations.DiagnoseType = deprecatedType && !field.Deprecated()
	field.SetAnnotations(annotations)
	return annotations, nil
}

// isExplicitNullField reports whether a field preserves explicit JSON `null`
// presence (`google.protobuf.Value` or `google.protobuf.NullValue` as a singular,
// optional, or oneof field).
func isExplicitNullField(field *api.Field) bool {
	return field.Singular() && (field.TypezID() == api.WktValueID || field.TypezID() == api.WktNullValueID)
}

// fieldTypeDeprecated reports whether the message or enum naming this field's
// type is deprecated. For maps it inspects the value type.
func (c *codec) fieldTypeDeprecated(field *api.Field) (bool, error) {
	if field.Typez() == api.TypezMap {
		mapType, err := lookupMap(c.Model, field)
		if err != nil {
			return false, err
		}
		return c.fieldTypeDeprecated(mapType.Value())
	}
	switch field.Typez() {
	case api.TypezMessage:
		m, err := lookupMessage(c.Model, field.TypezID())
		if err != nil {
			return false, err
		}
		return m.Deprecated(), nil
	case api.TypezEnum:
		e, err := lookupEnum(c.Model, field.TypezID())
		if err != nil {
			return false, err
		}
		return e.Deprecated(), nil
	}
	return false, nil
}

func (c *codec) fieldPackage(field *api.Field) (string, error) {
	if field.Typez() == api.TypezMap {
		mapType, err := lookupMap(c.Model, field)
		if err != nil {
			return "", err
		}
		return c.fieldPackage(mapType.Value())
	}
	switch field.Typez() {
	case api.TypezMessage:
		m, err := lookupMessage(c.Model, field.TypezID())
		if err != nil {
			return "", err
		}
		return m.Package(), nil
	case api.TypezEnum:
		e, err := lookupEnum(c.Model, field.TypezID())
		if err != nil {
			return "", err
		}
		return e.Package(), nil
	}
	return "", nil
}
