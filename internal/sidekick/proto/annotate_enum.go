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

import "github.com/googleapis/librarian/internal/sidekick/api"

// EnumAnnotation holds Protobuf comment metadata for a Discovery string enum.
type EnumAnnotation struct {
	Values []*EnumValueAnnotation
}

func (c *codec) annotateEnum(e *api.Enum) *EnumAnnotation {
	if existing, ok := e.Codec().(*EnumAnnotation); ok {
		return existing
	}
	values := e.Values()
	annValues := make([]*EnumValueAnnotation, len(values))
	for i, ev := range values {
		annValues[i] = c.annotateEnumValue(ev)
	}
	ann := &EnumAnnotation{
		Values: annValues,
	}
	e.SetAnnotations(ann)
	return ann
}

func (e *EnumAnnotation) commentLines(indentLevel int) []string {
	entries := make([]keyValue, len(e.Values))
	for i, v := range e.Values {
		entries[i] = keyValue{Key: v.Name, Value: v.Description}
	}
	return formatCommentKeyValueList(entries, indentLevel)
}
