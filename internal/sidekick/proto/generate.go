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
// returns their clean relative paths.
func Generate(
	ctx context.Context,
	model *api.API,
	outdir string,
	cfg *Config,
	_ *descriptorpb.FileDescriptorSet,
) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateModelMetadata(model); err != nil {
		return nil, err
	}
	c := newCodec(cfg)
	var relPaths []string
	for _, svc := range model.Services() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		relPath := serviceProtoRelPath(model.Name(), svc.Name(), model.Version())
		fileAnn := &ProtoFileAnnotation{
			RelPath:              relPath,
			CopyrightYear:        c.copyrightYear,
			BoilerPlate:          c.boilerPlate,
			DiscoveryDocumentURL: c.discoveryDocumentURL,
			Revision:             model.Revision(),
			Package:              resourcePackageName(model.Name(), svc.Name(), model.Version()),
			Imports: []string{
				"google/api/annotations.proto",
				"google/api/client.proto",
				"google/api/field_behavior.proto",
			},
		}
		err := parsedTemplates.GenerateElement(outdir, fileAnn, language.GeneratedFile{
			TemplatePath: "templates/proto.proto.gotmpl",
			OutputPath:   relPath,
		})
		if err != nil {
			return nil, err
		}
		relPaths = append(relPaths, relPath)
	}
	slices.Sort(relPaths)
	return relPaths, nil
}
