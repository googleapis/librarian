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
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

// FieldAnnotation holds the template view model for a Protobuf message field.
type FieldAnnotation struct {
	NestedMessage         *MessageAnnotation
	DocLines              []string
	IsRepeated            bool
	IsOptional            bool
	IsMap                 bool
	Type                  string
	MapValueType          string
	Name                  string
	Number                int32
	Required              bool
	OperationRequestField string
	DebugRedact           bool
	JSONName              string
}

type fieldContext struct {
	enclosingPkg          string
	commonPkg             string
	qualifiedEnclosing    string
	nestingDepth          int
	hasValueSibling       bool
	operationRequestField string
	descriptors           *descriptorIndex
	numbering             *messageNumbering
}

type resolvedFieldType struct {
	localType     string
	qualifiedType string
	nestedMsg     *api.Message
	nestedName    string
	isStringType  bool
}

func (c *codec) annotateField(model *api.API, f *api.Field, fctx fieldContext) (*FieldAnnotation, error) {
	snakeName := camelCaseToSnakeCase(f.Name())
	indentLevel := fctx.nestingDepth + 1

	var docLines []string
	if f.Documentation() != "" {
		docLines = append(docLines, formatCommentBlock(formatDocDescription(f.Documentation()), indentLevel)...)
	}

	ann := &FieldAnnotation{
		Name:                  snakeName,
		OperationRequestField: fctx.operationRequestField,
		JSONName:              f.Name(),
	}

	var wantTypeSpec string
	var nestedMsg *api.Message
	var nestedName string

	if f.Map() {
		mapType := resolveMapType(model, f)
		if mapType == nil || mapType.Value() == nil {
			return nil, fmt.Errorf("field %s.%s: missing map value type", fctx.qualifiedEnclosing, f.Name())
		}
		resolved, err := resolveScalarOrMessageType(model, mapType.Value(), f.Name(), true, fctx)
		if err != nil {
			return nil, fmt.Errorf("field %s.%s: %w", fctx.qualifiedEnclosing, f.Name(), err)
		}
		ann.IsMap = true
		ann.MapValueType = resolved.localType
		wantTypeSpec = fmt.Sprintf("map<string, %s>", resolved.qualifiedType)
		nestedMsg = resolved.nestedMsg
		nestedName = resolved.nestedName
	} else {
		resolved, err := resolveScalarOrMessageType(model, f, f.Name(), f.Repeated(), fctx)
		if err != nil {
			return nil, fmt.Errorf("field %s.%s: %w", fctx.qualifiedEnclosing, f.Name(), err)
		}
		ann.Type = resolved.localType
		nestedMsg = resolved.nestedMsg
		nestedName = resolved.nestedName

		var introducer string
		switch {
		case f.Repeated():
			ann.IsRepeated = true
			introducer = "repeated "
		case !f.Optional():
			ann.Required = true
		default:
			ann.IsOptional = true
			introducer = "optional "
		}
		wantTypeSpec = introducer + resolved.qualifiedType
		ann.DebugRedact = shouldDebugRedact(resolved.isStringType, snakeName, fctx.hasValueSibling)

		// Enum comments are emitted only on singular enum fields (not repeated or map).
		if !f.Repeated() && f.Typez() == api.TypezEnum {
			if enum := resolveFieldEnumType(model, f); enum != nil {
				enumAnn := c.annotateEnum(enum)
				docLines = append(docLines, enumAnn.commentLines(indentLevel)...)
			}
		}
	}

	ann.DocLines = docLines

	if nestedMsg != nil {
		nestedAnn, err := c.annotateMessage(model, nestedMsg, messageContext{
			protoName:     nestedName,
			qualifiedName: fctx.qualifiedEnclosing + "." + nestedName,
			enclosingPkg:  fctx.enclosingPkg,
			commonPkg:     fctx.commonPkg,
			nestingDepth:  fctx.nestingDepth + 1,
			descriptors:   fctx.descriptors,
		})
		if err != nil {
			return nil, err
		}
		ann.NestedMessage = nestedAnn
	}

	num, err := fctx.numbering.assignFieldNumber(snakeName, wantTypeSpec)
	if err != nil {
		return nil, err
	}
	ann.Number = num

	f.SetAnnotations(ann)
	return ann, nil
}

func (c *codec) annotateRequestBodyField(
	bodyField *api.Field,
	refName string,
	resourceFieldName string,
	commonPkg string,
	numbering *messageNumbering,
) (*FieldAnnotation, error) {
	qualifiedType := commonPkg + "." + refName
	wantTypeSpec := "optional " + qualifiedType
	num, err := numbering.assignFieldNumber(resourceFieldName, wantTypeSpec)
	if err != nil {
		return nil, err
	}
	ann := &FieldAnnotation{
		DocLines:   formatCommentBlock(fmt.Sprintf("The %s for this request.", refName), 1),
		IsOptional: true,
		Type:       qualifiedType,
		Name:       resourceFieldName,
		Number:     num,
		JSONName:   "__json_request_body",
	}
	bodyField.SetAnnotations(ann)
	return ann, nil
}

func resolveScalarOrMessageType(
	model *api.API,
	target *api.Field,
	rawFieldName string,
	isRepeatedOrMap bool,
	fctx fieldContext,
) (resolvedFieldType, error) {
	switch target.Typez() {
	case api.TypezBool:
		return resolvedFieldType{localType: "bool", qualifiedType: "bool"}, nil
	case api.TypezInt32:
		return resolvedFieldType{localType: "int32", qualifiedType: "int32"}, nil
	case api.TypezUint32:
		return resolvedFieldType{localType: "uint32", qualifiedType: "uint32"}, nil
	case api.TypezFloat:
		return resolvedFieldType{localType: "float", qualifiedType: "float"}, nil
	case api.TypezDouble:
		return resolvedFieldType{localType: "double", qualifiedType: "double"}, nil
	case api.TypezString, api.TypezBytes, api.TypezInt64, api.TypezUint64, api.TypezEnum:
		return resolvedFieldType{localType: "string", qualifiedType: "string", isStringType: true}, nil
	case api.TypezMessage:
		if isStringBackedWKT(target.TypezID()) {
			return resolvedFieldType{localType: "string", qualifiedType: "string", isStringType: true}, nil
		}
		if wktName, ok := supportedProtobufWKT(target.TypezID()); ok {
			return resolvedFieldType{localType: wktName, qualifiedType: wktName}, nil
		}
		refMsg := resolveFieldMessageType(model, target)
		if refMsg == nil {
			return resolvedFieldType{}, fmt.Errorf("unresolved message type %q", target.TypezID())
		}
		if refMsg.Parent() != nil {
			nestedName := capitalizeFirstLetter(rawFieldName)
			if isRepeatedOrMap {
				nestedName = capitalizeFirstLetter(rawFieldName + "Item")
			}
			return resolvedFieldType{
				localType:     nestedName,
				qualifiedType: fctx.qualifiedEnclosing + "." + nestedName,
				nestedMsg:     refMsg,
				nestedName:    nestedName,
			}, nil
		}
		qualifiedType := fctx.commonPkg + "." + refMsg.Name()
		localType := qualifiedType
		if fctx.enclosingPkg == fctx.commonPkg {
			localType = refMsg.Name()
		}
		return resolvedFieldType{localType: localType, qualifiedType: qualifiedType}, nil
	default:
		return resolvedFieldType{}, fmt.Errorf("unsupported field type %s", target.Typez())
	}
}

func resolveFieldEnumType(model *api.API, f *api.Field) *api.Enum {
	if f.EnumType() != nil {
		return f.EnumType()
	}
	if model != nil && f.TypezID() != "" {
		return model.Enum(f.TypezID())
	}
	return nil
}

// shouldDebugRedact reports whether a non-map field requires debug_redact = true.
func shouldDebugRedact(isStringType bool, snakeName string, hasValueSibling bool) bool {
	if !isStringType {
		return false
	}
	if snakeName == "key" && hasValueSibling {
		return false
	}
	return slices.Contains(strings.Split(snakeName, "_"), "key")
}
