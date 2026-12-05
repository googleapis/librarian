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

// Package cpp orchestrates C++ GAPIC client library generation in Librarian.
package cpp

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
	sidekickcpp "github.com/googleapis/librarian/internal/sidekick/cpp"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"golang.org/x/sync/errgroup"
)

const (
	protoSourceGoogleapis        = "googleapis"
	protoSourceDiscoveryDocument = "discovery_document"
	protoSourceLocal             = "local"
	protoSourceShowcase          = "showcase"
)

var (
	// ErrMissingCppConfig indicates that library.Cpp is nil.
	ErrMissingCppConfig = errors.New("library is missing cpp configuration")
	// ErrNoServices indicates that library.Cpp.Services is empty.
	ErrNoServices = errors.New("cpp library configuration defines no services")
	// ErrMissingSources indicates that a nil Sources struct was provided.
	ErrMissingSources = errors.New("cpp generation requires non-nil sources")
	// ErrMissingServiceProtoPath indicates that a CppService has an empty service_proto_path.
	ErrMissingServiceProtoPath = errors.New("cpp service requires a non-empty service_proto_path")
)

// Generate parses each configured protobuf service in library and invokes the
// C++ sidekick codec concurrently.
func Generate(ctx context.Context, cfg *config.Config, library *config.Library, src *sources.Sources) error {
	if library == nil {
		return ErrMissingLibrary
	}
	if library.Cpp == nil {
		return fmt.Errorf("library %q: %w", library.Name, ErrMissingCppConfig)
	}
	if len(library.Cpp.Services) == 0 {
		return fmt.Errorf("library %q: %w", library.Name, ErrNoServices)
	}
	if src == nil {
		return ErrMissingSources
	}

	var pc *config.Protoc
	if cfg != nil && cfg.Tools != nil {
		pc = cfg.Tools.Protoc
	}

	type serviceJob struct {
		svc          *config.CppService
		outDir       string
		modelConfig  *parser.ModelConfig
		effectiveSvc *config.CppService
	}
	jobs := make([]serviceJob, 0, len(library.Cpp.Services))
	for _, svc := range library.Cpp.Services {
		if svc == nil {
			continue
		}
		if strings.TrimSpace(svc.ServiceProtoPath) == "" {
			return fmt.Errorf("library %q: %w", library.Name, ErrMissingServiceProtoPath)
		}
		outDir, err := validateServiceProductPath(library.Output, svc.ProductPath)
		if err != nil {
			return err
		}
		modelCfg, err := serviceToModelConfig(cfg, library, svc, src, pc)
		if err != nil {
			return fmt.Errorf("service %q: %w", svc.ServiceProtoPath, err)
		}
		jobs = append(jobs, serviceJob{
			svc:          svc,
			outDir:       outDir,
			modelConfig:  modelCfg,
			effectiveSvc: effectiveServiceConfig(library, svc, outDir),
		})
	}
	if len(jobs) == 0 {
		return fmt.Errorf("library %q: %w", library.Name, ErrNoServices)
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.GOMAXPROCS(0))
	for _, job := range jobs {
		g.Go(func() error {
			model, err := parser.CreateModel(job.modelConfig)
			if err != nil {
				return fmt.Errorf("parsing service %q: %w", job.svc.ServiceProtoPath, err)
			}
			if err := sidekickcpp.Generate(gctx, model, job.outDir, job.effectiveSvc); err != nil {
				return fmt.Errorf("generating service %q: %w", job.svc.ServiceProtoPath, err)
			}
			return nil
		})
	}
	return g.Wait()
}

func serviceToModelConfig(cfg *config.Config, library *config.Library, svc *config.CppService, src *sources.Sources, pc *config.Protoc) (*parser.ModelConfig, error) {
	effectiveSrc, activeRoots, primaryRoot := resolveProtoSources(cfg, library, svc, src)
	sourceCfg := sources.NewSourceConfig(effectiveSrc, activeRoots)

	protoSlash := filepath.ToSlash(svc.ServiceProtoPath)
	protoDir := path.Dir(protoSlash)
	protoBase := path.Base(protoSlash)
	sourceCfg.IncludeList = []string{protoBase}

	specSource := protoDir
	if svc.ProtoFileSource == protoSourceLocal && library.Cpp != nil && library.Cpp.LocalProtoPath != "" && library.Cpp.LocalProtoPath != "." {
		specSource = filepath.Join(library.Cpp.LocalProtoPath, filepath.FromSlash(protoDir))
	}

	serviceConfigPath := svc.ServiceConfigYAML
	if serviceConfigPath == "" && primaryRoot != "" {
		found, err := serviceconfig.Find(primaryRoot, protoDir, config.LanguageCpp)
		if err != nil {
			return nil, err
		}
		serviceConfigPath = found.ServiceConfig
	}

	return &parser.ModelConfig{
		Language:            config.LanguageCpp,
		SpecificationFormat: config.SpecProtobuf,
		SpecificationSource: specSource,
		ServiceConfig:       serviceConfigPath,
		Source:              sourceCfg,
		Protoc:              pc,
	}, nil
}

// resolveProtoSources builds a non-mutated copy of src and ordered active roots
// with protobuf-src placed first so pinned well-known type protos take
// precedence over protoc's built-in includes.
func resolveProtoSources(cfg *config.Config, library *config.Library, svc *config.CppService, src *sources.Sources) (*sources.Sources, []string, string) {
	effective := *src
	if cfg != nil && cfg.Default != nil && cfg.Default.Cpp != nil && cfg.Default.Cpp.DiscoveryProtoPath != "" {
		effective.Discovery = cfg.Default.Cpp.DiscoveryProtoPath
	}
	if library.Cpp != nil && library.Cpp.LocalProtoPath != "" && svc.ProtoFileSource == protoSourceShowcase {
		effective.Showcase = library.Cpp.LocalProtoPath
	}

	var roots []string
	addRoot := func(name, dir string) {
		if dir == "" || slices.Contains(roots, name) {
			return
		}
		roots = append(roots, name)
	}

	// Keep protobuf-src first so protoc resolves pinned well-known types before
	// built-in protoc headers and googleapis imports.
	addRoot("protobuf-src", effective.ProtobufSrc)

	var primaryRoot string
	switch svc.ProtoFileSource {
	case protoSourceDiscoveryDocument:
		primaryRoot = effective.Discovery
		addRoot("discovery", effective.Discovery)
		addRoot("googleapis", effective.Googleapis)
	case protoSourceShowcase:
		primaryRoot = effective.Showcase
		addRoot("showcase", effective.Showcase)
		addRoot("googleapis", effective.Googleapis)
	case protoSourceLocal:
		if library.Cpp != nil && library.Cpp.LocalProtoPath != "" {
			primaryRoot = library.Cpp.LocalProtoPath
		}
		addRoot("googleapis", effective.Googleapis)
		addRoot("discovery", effective.Discovery)
	case "", protoSourceGoogleapis:
		primaryRoot = effective.Googleapis
		addRoot("googleapis", effective.Googleapis)
		addRoot("discovery", effective.Discovery)
		addRoot("showcase", effective.Showcase)
	default:
		primaryRoot = effective.Googleapis
		addRoot("googleapis", effective.Googleapis)
	}
	return &effective, roots, primaryRoot
}

func effectiveServiceConfig(library *config.Library, svc *config.CppService, productPath string) *config.CppService {
	copied := *svc
	copied.ProductPath = productPath
	if copied.CopyrightYear == "" {
		copied.CopyrightYear = library.CopyrightYear
	}
	if library.Cpp != nil {
		copied.ClassCommentSubstitutions = slices.Concat(library.Cpp.ClassCommentSubstitutions, svc.ClassCommentSubstitutions)
		copied.MethodCommentSubstitutions = slices.Concat(library.Cpp.MethodCommentSubstitutions, svc.MethodCommentSubstitutions)
		copied.ParameterCommentSubstitutions = slices.Concat(library.Cpp.ParameterCommentSubstitutions, svc.ParameterCommentSubstitutions)
	}
	return &copied
}
