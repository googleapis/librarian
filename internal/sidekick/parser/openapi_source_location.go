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
	"fmt"

	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

func indexOpenAPISourceLocations(model *api.APIBuilder, sourceFile, packageName, serviceName string, doc *libopenapi.DocumentModel[v3.Document]) {
	if doc.Model.Components != nil && doc.Model.Components.Schemas != nil {
		for name, msg := range doc.Model.Components.Schemas.FromOldest() {
			msgID := fmt.Sprintf(".%s.%s", packageName, name)
			model.AddSourceLocation(msgID, api.SourceLocation{File: sourceFile, Line: openAPISchemaProxyLine(msg)})
			schema := msg.Schema()
			if schema == nil || schema.Properties == nil {
				continue
			}
			for propName, prop := range schema.Properties.FromOldest() {
				fieldID := fmt.Sprintf("%s.%s", msgID, propName)
				model.AddSourceLocation(fieldID, api.SourceLocation{File: sourceFile, Line: openAPISchemaProxyLine(prop)})
			}
		}
	}
	if doc.Model.Paths == nil {
		return
	}
	serviceID := fmt.Sprintf(".%s.%s", packageName, serviceName)
	model.AddSourceLocation(serviceID, api.SourceLocation{File: sourceFile, Line: openAPIPathsLine(doc.Model.Paths)})
	if doc.Model.Paths.PathItems == nil {
		return
	}
	for _, item := range doc.Model.Paths.PathItems.FromOldest() {
		if item == nil {
			continue
		}
		operations := []*v3.Operation{
			item.Get,
			item.Put,
			item.Post,
			item.Delete,
			item.Options,
			item.Head,
			item.Patch,
			item.Trace,
		}
		for _, op := range operations {
			if op == nil {
				continue
			}
			opLine := openAPIOperationLine(op)
			methodID := fmt.Sprintf("%s.%s", serviceID, op.OperationId)
			model.AddSourceLocation(methodID, api.SourceLocation{File: sourceFile, Line: opLine})
			reqID := fmt.Sprintf("%s.%sRequest", serviceID, op.OperationId)
			model.AddSourceLocation(reqID, api.SourceLocation{File: sourceFile, Line: opLine})
			for _, p := range op.Parameters {
				model.AddSourceLocation(fmt.Sprintf("%s.%s", reqID, p.Name), api.SourceLocation{File: sourceFile, Line: openAPIParameterLine(p)})
			}
			if op.RequestBody != nil {
				model.AddSourceLocation(fmt.Sprintf("%s.body", reqID), api.SourceLocation{File: sourceFile, Line: openAPIRequestBodyLine(op.RequestBody, opLine)})
			}
		}
	}
}

func openAPISchemaProxyLine(proxy *base.SchemaProxy) int {
	if proxy == nil {
		return 0
	}
	low := proxy.GoLow()
	if low == nil {
		return 0
	}
	if n := low.GetKeyNode(); n != nil && n.Line > 0 {
		return n.Line
	}
	if n := low.GetValueNode(); n != nil {
		return n.Line
	}
	return 0
}

func openAPIPathsLine(paths *v3.Paths) int {
	if paths == nil {
		return 0
	}
	low := paths.GoLow()
	if low == nil {
		return 0
	}
	if n := low.GetKeyNode(); n != nil && n.Line > 0 {
		return n.Line
	}
	if n := low.GetRootNode(); n != nil {
		return n.Line
	}
	return 0
}

func openAPIOperationLine(op *v3.Operation) int {
	if op == nil {
		return 0
	}
	low := op.GoLow()
	if low == nil {
		return 0
	}
	if n := low.GetKeyNode(); n != nil && n.Line > 0 {
		return n.Line
	}
	if n := low.GetRootNode(); n != nil {
		return n.Line
	}
	return 0
}

func openAPIParameterLine(p *v3.Parameter) int {
	if p == nil {
		return 0
	}
	low := p.GoLow()
	if low == nil {
		return 0
	}
	if low.Reference != nil && low.IsReference() {
		if n := low.GetReferenceNode(); n != nil && n.Line > 0 {
			return n.Line
		}
	}
	if n := low.GetRootNode(); n != nil && n.Line > 0 {
		return n.Line
	}
	if n := low.GetKeyNode(); n != nil {
		return n.Line
	}
	return 0
}

func openAPIRequestBodyLine(rb *v3.RequestBody, fallback int) int {
	if rb != nil {
		if low := rb.GoLow(); low != nil {
			if n := low.GetKeyNode(); n != nil && n.Line > 0 {
				return n.Line
			}
			if n := low.GetRootNode(); n != nil && n.Line > 0 {
				return n.Line
			}
		}
	}
	return fallback
}
