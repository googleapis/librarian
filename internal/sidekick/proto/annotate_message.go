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

const maxMessageNestingDepth = 32

// MessageAnnotation holds the template view model for a top-level or nested
// Protobuf message.
type MessageAnnotation struct {
	Name            string
	DocLines        []string
	ReservedNumbers []int32
	Fields          []*FieldAnnotation
	IsEmpty         bool
}

type messageContext struct {
	protoName     string
	qualifiedName string
	enclosingPkg  string
	commonPkg     string
	nestingDepth  int
	descriptors   *descriptorIndex
}

func (c *codec) annotateMessage(model *api.API, msg *api.Message, mctx messageContext) (*MessageAnnotation, error) {
	if mctx.nestingDepth > maxMessageNestingDepth {
		return nil, fmt.Errorf("message %s exceeded maximum nesting depth of %d", mctx.qualifiedName, maxMessageNestingDepth)
	}

	numbering, err := newMessageNumbering(mctx.qualifiedName, mctx.descriptors)
	if err != nil {
		return nil, err
	}

	for _, o := range msg.OneOfs() {
		c.annotateOneOf(o)
	}

	fields := msg.Fields()
	slices.SortFunc(fields, func(a, b *api.Field) int {
		return strings.Compare(a.Name(), b.Name())
	})
	hasValueSibling := slices.ContainsFunc(fields, func(f *api.Field) bool {
		return f.Name() == "value"
	})

	annFields := make([]*FieldAnnotation, 0, len(fields))
	for _, f := range fields {
		fa, err := c.annotateField(model, f, fieldContext{
			enclosingPkg:       mctx.enclosingPkg,
			commonPkg:          mctx.commonPkg,
			qualifiedEnclosing: mctx.qualifiedName,
			nestingDepth:       mctx.nestingDepth,
			hasValueSibling:    hasValueSibling,
			descriptors:        mctx.descriptors,
			numbering:          numbering,
		})
		if err != nil {
			return nil, err
		}
		annFields = append(annFields, fa)
	}

	// Top-level schema messages emit doc comments; nested inline messages omit them.
	var docLines []string
	if mctx.nestingDepth == 0 && msg.Documentation() != "" {
		docLines = formatCommentBlock(formatDocDescription(msg.Documentation()), 0)
	}

	reserved := numbering.reservedNumbers()
	ann := &MessageAnnotation{
		Name:            mctx.protoName,
		DocLines:        docLines,
		ReservedNumbers: reserved,
		Fields:          annFields,
		IsEmpty:         len(annFields) == 0 && len(reserved) == 0,
	}
	msg.SetAnnotations(ann)
	return ann, nil
}

type requestMessageFieldEntry struct {
	sortKey     string
	isBody      bool
	field       *api.Field
	bodyRefName string
}

func (c *codec) annotateRequestMessage(
	model *api.API,
	m *api.Method,
	formattedMethodName string,
	resourcePkg string,
	commonPkg string,
	returnsOperation bool,
	descriptors *descriptorIndex,
) (*MessageAnnotation, error) {
	input := resolveMethodInput(model, m)
	if input == nil {
		return nil, fmt.Errorf("method %s: missing input message", m.Name())
	}
	reqName := formattedMethodName + "Request"
	qualifiedName := resourcePkg + "." + reqName
	numbering, err := newMessageNumbering(qualifiedName, descriptors)
	if err != nil {
		return nil, err
	}

	bodyFieldPath := ""
	if m.PathInfo() != nil {
		bodyFieldPath = m.PathInfo().BodyFieldPath()
	}

	rawFields := input.Fields()
	entries := make([]requestMessageFieldEntry, 0, len(rawFields))
	hasValueSibling := false
	for _, f := range rawFields {
		if bodyFieldPath != "" && f.Name() == bodyFieldPath {
			refMsg := resolveFieldMessageType(model, f)
			if refMsg == nil {
				return nil, fmt.Errorf("method %s: unresolved request body type %q", m.Name(), f.TypezID())
			}
			entries = append(entries, requestMessageFieldEntry{
				sortKey:     formatRequestResourceFieldName(refMsg.Name()),
				isBody:      true,
				field:       f,
				bodyRefName: refMsg.Name(),
			})
			continue
		}
		if f.Name() == "value" {
			hasValueSibling = true
		}
		entries = append(entries, requestMessageFieldEntry{
			sortKey: f.Name(),
			field:   f,
		})
	}
	slices.SortFunc(entries, func(a, b requestMessageFieldEntry) int {
		return strings.Compare(a.sortKey, b.sortKey)
	})

	annFields := make([]*FieldAnnotation, 0, len(entries))
	for _, entry := range entries {
		if entry.isBody {
			fa, err := c.annotateRequestBodyField(entry.field, entry.bodyRefName, entry.sortKey, commonPkg, numbering)
			if err != nil {
				return nil, err
			}
			annFields = append(annFields, fa)
			continue
		}
		opReqField := ""
		if returnsOperation && isOperationRequestFieldName(entry.field.Name()) {
			opReqField = camelCaseToSnakeCase(entry.field.Name())
		}
		fa, err := c.annotateField(model, entry.field, fieldContext{
			enclosingPkg:          resourcePkg,
			commonPkg:             commonPkg,
			qualifiedEnclosing:    qualifiedName,
			nestingDepth:          0,
			hasValueSibling:       hasValueSibling,
			operationRequestField: opReqField,
			descriptors:           descriptors,
			numbering:             numbering,
		})
		if err != nil {
			return nil, err
		}
		annFields = append(annFields, fa)
	}

	reserved := numbering.reservedNumbers()
	ann := &MessageAnnotation{
		Name:            reqName,
		DocLines:        formatCommentBlock(fmt.Sprintf("Request message for %s.", formattedMethodName), 0),
		ReservedNumbers: reserved,
		Fields:          annFields,
		IsEmpty:         len(annFields) == 0 && len(reserved) == 0,
	}
	input.SetAnnotations(ann)
	return ann, nil
}

func formatRequestResourceFieldName(refName string) string {
	name := camelCaseToSnakeCase(refName)
	if !strings.HasSuffix(name, "_resource") {
		name += "_resource"
	}
	return name
}

func isOperationRequestFieldName(rawName string) bool {
	return rawName == "project" || rawName == "zone" || rawName == "region"
}
