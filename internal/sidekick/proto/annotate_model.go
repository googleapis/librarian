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
	"github.com/googleapis/librarian/internal/sidekick/api"
	"google.golang.org/protobuf/types/descriptorpb"
)

// ModelAnnotation holds all generated Protobuf file annotations for an API.
type ModelAnnotation struct {
	CommonFiles  []*ProtoFileAnnotation
	ServiceFiles []*ProtoFileAnnotation
}

// ProtoFileAnnotation holds the template view model for a single generated .proto file.
type ProtoFileAnnotation struct {
	RelPath              string
	CopyrightYear        string
	BoilerPlate          []string
	DiscoveryDocumentURL string
	Revision             string
	Package              string
	Imports              []string
	Service              *ServiceAnnotation
	Messages             []*MessageAnnotation
}

// ExportFileAnnotation holds the template view model for a C++ IWYU proto
// export header (*_proto_export.h).
type ExportFileAnnotation struct {
	RelPath       string
	CopyrightYear string
	BoilerPlate   []string
	IncludeGuard  string
	Includes      []string
}

func (c *codec) annotateModel(model *api.API, existingDescriptors *descriptorpb.FileDescriptorSet) (*ModelAnnotation, error) {
	part := partitionModel(model)
	descriptors := newDescriptorIndex(existingDescriptors)
	commonPkg := commonPackageName(model.Name(), model.Version())

	for _, e := range model.Enums() {
		c.annotateEnum(e)
	}

	commonFiles := make([]*ProtoFileAnnotation, 0, len(part.commonFiles))
	for _, cf := range part.commonFiles {
		msgAnns := make([]*MessageAnnotation, 0, len(cf.messages))
		for _, m := range cf.messages {
			ma, err := c.annotateMessage(model, m, messageContext{
				protoName:     m.Name(),
				qualifiedName: commonPkg + "." + m.Name(),
				enclosingPkg:  commonPkg,
				commonPkg:     commonPkg,
				nestingDepth:  0,
				descriptors:   descriptors,
			})
			if err != nil {
				return nil, err
			}
			msgAnns = append(msgAnns, ma)
		}
		commonFiles = append(commonFiles, &ProtoFileAnnotation{
			RelPath:              cf.relPath,
			CopyrightYear:        c.copyrightYear,
			BoilerPlate:          c.boilerPlate,
			DiscoveryDocumentURL: c.discoveryDocumentURL,
			Revision:             model.Revision(),
			Package:              commonPkg,
			Imports:              cf.imports,
			Messages:             msgAnns,
		})
	}

	serviceFiles := make([]*ProtoFileAnnotation, 0, len(part.serviceFiles))
	for _, sf := range part.serviceFiles {
		res, err := c.annotateService(model, sf.service, commonPkg, descriptors)
		if err != nil {
			return nil, err
		}
		serviceFiles = append(serviceFiles, &ProtoFileAnnotation{
			RelPath:              sf.relPath,
			CopyrightYear:        c.copyrightYear,
			BoilerPlate:          c.boilerPlate,
			DiscoveryDocumentURL: c.discoveryDocumentURL,
			Revision:             model.Revision(),
			Package:              resourcePackageName(model.Name(), sf.service.Name(), model.Version()),
			Imports:              sf.imports,
			Service:              res.annotation,
			Messages:             res.requestMessages,
		})
	}

	ann := &ModelAnnotation{
		CommonFiles:  commonFiles,
		ServiceFiles: serviceFiles,
	}
	model.SetAnnotations(ann)
	return ann, nil
}

// buildExportFiles computes ExportFileAnnotation entries purely read-only from
// model partitioning without calling SetAnnotations on model or any AST node.
func (c *codec) buildExportFiles(model *api.API) []*ExportFileAnnotation {
	part := partitionModel(model)
	exports := make([]*ExportFileAnnotation, 0, len(part.serviceFiles))
	for _, sf := range part.serviceFiles {
		exports = append(exports, &ExportFileAnnotation{
			RelPath:       sf.exportRelPath,
			CopyrightYear: c.copyrightYear,
			BoilerPlate:   c.boilerPlate,
			IncludeGuard:  formatHeaderIncludeGuard(sf.exportRelPath),
			Includes:      sf.exportIncludes,
		})
	}
	return exports
}
