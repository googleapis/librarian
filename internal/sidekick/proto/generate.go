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

// Package proto implements a sidekick codec that generates Protobuf
// definitions and C++ IWYU export headers from Discovery-based API models.
package proto

import (
	"context"
	"embed"
	"slices"

	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
	"google.golang.org/protobuf/types/descriptorpb"
)

var (
	//go:embed all:templates
	templates       embed.FS
	parsedTemplates = language.MustParseTemplates(templates)
)

// Config configures Protobuf and export header generation from an API model.
type Config struct {
	// CopyrightYear is the copyright year written into generated file headers.
	CopyrightYear string
	// DiscoveryDocumentURL is the source URL comment written into generated
	// proto file preambles.
	DiscoveryDocumentURL string
	// OperationServices lists PascalCase service names that implement
	// long-running operation polling (for example, "GlobalOperations").
	OperationServices []string
}

// Generate renders service and common .proto files for model into outdir and
// returns their sorted clean relative paths.
func Generate(
	ctx context.Context,
	model *api.API,
	outdir string,
	cfg *Config,
	existingDescriptors *descriptorpb.FileDescriptorSet,
) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateModelMetadata(model); err != nil {
		return nil, err
	}
	c := newCodec(cfg)
	modelAnn, err := c.annotateModel(model, existingDescriptors)
	if err != nil {
		return nil, err
	}

	allFiles := make([]*ProtoFileAnnotation, 0, len(modelAnn.CommonFiles)+len(modelAnn.ServiceFiles))
	allFiles = append(allFiles, modelAnn.CommonFiles...)
	allFiles = append(allFiles, modelAnn.ServiceFiles...)

	relPaths := make([]string, 0, len(allFiles))
	for _, fileAnn := range allFiles {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		err := parsedTemplates.GenerateElement(outdir, fileAnn, language.GeneratedFile{
			TemplatePath: "templates/proto.proto.gotmpl",
			OutputPath:   fileAnn.RelPath,
		})
		if err != nil {
			return nil, err
		}
		relPaths = append(relPaths, fileAnn.RelPath)
	}
	slices.Sort(relPaths)
	return relPaths, nil
}

// GenerateExports renders C++ IWYU proto export headers (*_proto_export.h) for
// model into outdir and returns their sorted clean relative paths.
//
// GenerateExports is strictly read-only with respect to model and never calls
// SetAnnotations on model or any AST node, so it is safe to call both
// standalone and immediately after Generate on the same *api.API instance.
func GenerateExports(ctx context.Context, model *api.API, outdir string, cfg *Config) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateModelMetadata(model); err != nil {
		return nil, err
	}
	c := newCodec(cfg)
	exports := c.buildExportFiles(model)

	relPaths := make([]string, 0, len(exports))
	for _, exportAnn := range exports {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		err := parsedTemplates.GenerateElement(outdir, exportAnn, language.GeneratedFile{
			TemplatePath: "templates/export.h.gotmpl",
			OutputPath:   exportAnn.RelPath,
		})
		if err != nil {
			return nil, err
		}
		relPaths = append(relPaths, exportAnn.RelPath)
	}
	slices.Sort(relPaths)
	return relPaths, nil
}
