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

package discovery

import (
	"fmt"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

func indexSourceLocations(model *api.APIBuilder, sourceFile string, doc *document) {
	pkg := model.PackageName()
	for _, s := range doc.Schemas {
		id := fmt.Sprintf(".%s.%s", pkg, s.ID)
		model.AddSourceLocation(id, api.SourceLocation{File: sourceFile, Line: s.line})
		indexSchemaProperties(model, sourceFile, id, s)
	}
	for _, r := range doc.Resources {
		indexResourceSourceLocations(model, sourceFile, pkg, r)
	}
}

func indexSchemaProperties(model *api.APIBuilder, fileName, parentID string, s *schema) {
	if s == nil {
		return
	}
	for _, prop := range s.Properties {
		indexPropertySourceLocations(model, fileName, parentID, prop.Name, prop.Schema)
	}
}

func indexPropertySourceLocations(model *api.APIBuilder, fileName, parentID, name string, s *schema) {
	if s == nil {
		return
	}
	fieldID := fmt.Sprintf("%s.%s", parentID, name)
	model.AddSourceLocation(fieldID, api.SourceLocation{File: fileName, Line: s.line})
	switch {
	case s.Type == "array":
		if s.ItemSchema == nil {
			return
		}
		if s.ItemSchema.Type == "object" && s.ItemSchema.Properties != nil {
			indexSchemaProperties(model, fileName, fieldID, s.ItemSchema)
		} else {
			indexEnumValueSourceLocations(model, fileName, fieldID, s.ItemSchema)
		}
	case s.Type == "object" && s.Format == "" && s.AdditionalProperties != nil:
		if s.AdditionalProperties.Ref == "" {
			indexEnumValueSourceLocations(model, fileName, fieldID, s.AdditionalProperties)
		}
	case s.Type == "object" && s.Properties != nil:
		indexSchemaProperties(model, fileName, fieldID, s)
	default:
		indexEnumValueSourceLocations(model, fileName, fieldID, s)
	}
}

func indexEnumValueSourceLocations(model *api.APIBuilder, fileName, enumID string, s *schema) {
	if s == nil || s.Enums == nil {
		return
	}
	for i, evName := range s.Enums {
		line := 0
		if i < len(s.enumLines) {
			line = s.enumLines[i]
		}
		model.AddSourceLocation(fmt.Sprintf("%s.%s", enumID, evName), api.SourceLocation{File: fileName, Line: line})
	}
}

func indexResourceSourceLocations(model *api.APIBuilder, fileName, pkg string, r *resource) {
	if len(r.Methods) != 0 {
		serviceID := fmt.Sprintf(".%s.%s", pkg, r.Name)
		model.AddSourceLocation(serviceID, api.SourceLocation{File: fileName, Line: r.line})
		for _, m := range r.Methods {
			methodID := fmt.Sprintf("%s.%s", serviceID, m.Name)
			model.AddSourceLocation(methodID, api.SourceLocation{File: fileName, Line: m.line})
			reqID := fmt.Sprintf("%s.%sRequest", serviceID, m.Name)
			model.AddSourceLocation(reqID, api.SourceLocation{File: fileName, Line: m.line})
			for _, p := range m.Parameters {
				indexPropertySourceLocations(model, fileName, reqID, p.Name, &p.schema)
			}
			if m.Request != nil {
				bodyLine := m.requestLine
				if bodyLine == 0 {
					bodyLine = m.line
				}
				model.AddSourceLocation(fmt.Sprintf("%s.body", reqID), api.SourceLocation{File: fileName, Line: bodyLine})
			}
		}
	}
	for _, child := range r.Resources {
		indexResourceSourceLocations(model, fileName, pkg, child)
	}
}
