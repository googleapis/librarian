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
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/config"
	internalproto "github.com/googleapis/librarian/internal/proto"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	sidekickproto "github.com/googleapis/librarian/internal/sidekick/proto"
	"github.com/googleapis/librarian/internal/sources"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Generate generates Protobuf definitions (and optional C++ IWYU export headers)
// for a Discovery-based library and returns the list of generated file paths.
func Generate(ctx context.Context, cfg *config.Config, library *config.Library, src *sources.Sources) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if library == nil {
		return nil, errors.New("library is required")
	}
	if library.SpecificationFormat != config.SpecDiscovery {
		return nil, fmt.Errorf("proto generator requires specification_format %q, got %q", config.SpecDiscovery, library.SpecificationFormat)
	}
	if len(library.APIs) != 1 || library.APIs[0] == nil || library.APIs[0].Path == "" {
		return nil, fmt.Errorf("proto generator requires exactly one API with a non-empty path, got %d", len(library.APIs))
	}
	if library.Output == "" {
		return nil, errors.New("library output directory is required")
	}

	var pc *config.Protoc
	if cfg != nil && cfg.Tools != nil {
		pc = cfg.Tools.Protoc
	}

	modelCfg := &parser.ModelConfig{
		Language:            config.LanguageProto,
		SpecificationFormat: config.SpecDiscovery,
		SpecificationSource: library.APIs[0].Path,
		Source:              sources.NewSourceConfig(src, library.Roots),
		Protoc:              pc,
	}
	model, err := parser.CreateModel(modelCfg)
	if err != nil {
		return nil, err
	}
	if err := validatePathSegment("API name", model.Name()); err != nil {
		return nil, err
	}
	if err := validatePathSegment("API version", model.Version()); err != nil {
		return nil, err
	}

	existingDescriptors, err := loadExistingDescriptors(library.Output, model.Name(), src, pc)
	if err != nil {
		return nil, err
	}

	protoCfg := buildProtoConfig(library)
	protoRelPaths, err := sidekickproto.Generate(ctx, model, library.Output, protoCfg, existingDescriptors)
	if err != nil {
		return nil, err
	}
	if err := cleanStaleCommonProtos(library.Output, model.Name(), model.Version(), protoRelPaths); err != nil {
		return nil, err
	}

	files := make([]string, 0, len(protoRelPaths))
	for _, rel := range protoRelPaths {
		files = append(files, filepath.Join(library.Output, filepath.FromSlash(rel)))
	}

	if library.Proto != nil && library.Proto.ExportOutput != "" {
		exportRelPaths, err := sidekickproto.GenerateExports(ctx, model, library.Proto.ExportOutput, protoCfg)
		if err != nil {
			return nil, err
		}
		for _, rel := range exportRelPaths {
			files = append(files, filepath.Join(library.Proto.ExportOutput, filepath.FromSlash(rel)))
		}
	}

	return files, nil
}

func buildProtoConfig(library *config.Library) *sidekickproto.Config {
	copyrightYear := library.CopyrightYear
	if copyrightYear == "" {
		copyrightYear = strconv.Itoa(time.Now().UTC().Year())
	}
	protoCfg := &sidekickproto.Config{
		CopyrightYear: copyrightYear,
	}
	if library.Proto != nil {
		protoCfg.DiscoveryDocumentURL = library.Proto.DiscoveryDocumentURL
		protoCfg.OperationServices = library.Proto.OperationServices
	}
	return protoCfg
}

func loadExistingDescriptors(outputDir, product string, src *sources.Sources, pc *config.Protoc) (*descriptorpb.FileDescriptorSet, error) {
	absOutput, err := filepath.Abs(outputDir)
	if err != nil {
		return nil, fmt.Errorf("resolving output directory %q: %w", outputDir, err)
	}
	productRel := path.Join("google", "cloud", product)
	productDir := filepath.Join(absOutput, filepath.FromSlash(productRel))

	existingFiles, err := internalproto.Gather(productDir, productRel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("gathering existing protos in %q: %w", productDir, err)
	}
	if len(existingFiles) == 0 {
		return nil, nil
	}

	protoPaths := []string{absOutput}
	if src != nil {
		if src.Googleapis != "" {
			protoPaths = append(protoPaths, src.Googleapis)
		}
		if src.ProtobufSrc != "" {
			protoPaths = append(protoPaths, src.ProtobufSrc)
		}
	}

	fds, err := parser.ParseProtobufDescriptors(existingFiles, protoPaths, pc)
	if err != nil {
		return nil, fmt.Errorf("parsing existing protos in %q: %w", productDir, err)
	}
	return fds, nil
}

// cleanStaleCommonProtos removes existing common_*.proto files under
// <outputDir>/google/cloud/<product>/<version>/internal that were not emitted
// in generatedRelPaths, leaving non-common files untouched.
func cleanStaleCommonProtos(outputDir, product, version string, generatedRelPaths []string) error {
	internalRel := path.Join("google", "cloud", product, version, "internal")
	internalDir := filepath.Join(outputDir, filepath.FromSlash(internalRel))

	entries, err := os.ReadDir(internalDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}

	generated := make(map[string]bool, len(generatedRelPaths))
	for _, rel := range generatedRelPaths {
		generated[filepath.ToSlash(rel)] = true
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "common_") || !strings.HasSuffix(name, ".proto") {
			continue
		}
		if generated[path.Join(internalRel, name)] {
			continue
		}
		if err := os.Remove(filepath.Join(internalDir, name)); err != nil {
			return err
		}
	}
	return nil
}

func validatePathSegment(label, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", label)
	}
	if value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
		return fmt.Errorf("invalid %s %q: must be a clean path segment", label, value)
	}
	return nil
}
