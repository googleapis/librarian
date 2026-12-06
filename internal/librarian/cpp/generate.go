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
	"os"
	"path"
	"path/filepath"
	"reflect"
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

// mixinProtoByService maps well-known mixin API names listed in a service
// config YAML's apis section to their corresponding proto file paths.
var mixinProtoByService = map[string]string{
	"google.cloud.location.Locations": "google/cloud/location/locations.proto",
	"google.iam.v1.IAMPolicy":         "google/iam/v1/iam_policy.proto",
	"google.longrunning.Operations":   "google/longrunning/operations.proto",
}

var (
	// ErrMissingCppConfig indicates that library.Cpp is nil.
	ErrMissingCppConfig = errors.New("library is missing cpp configuration")
	// ErrNoServices indicates that library.Cpp.Services is empty.
	ErrNoServices = errors.New("cpp library configuration defines no services")
	// ErrMissingSources indicates that a nil Sources struct was provided.
	ErrMissingSources = errors.New("cpp generation requires non-nil sources")
	// ErrMissingServiceProtoPath indicates that a CppService has an empty service_proto_path.
	ErrMissingServiceProtoPath = errors.New("cpp service requires a non-empty service_proto_path")
	// ErrUnsupportedProtoFileSource indicates that a CppService specifies an unrecognized proto_file_source.
	ErrUnsupportedProtoFileSource = errors.New("unsupported cpp proto_file_source")
)

type serviceJob struct {
	svc          *config.CppService
	outDir       string
	diskYAMLPath string
	primaryRoot  string
	protoDir     string
}

type serviceModelPlan struct {
	modelConfigs []*parser.ModelConfig
	mixinOmitted []string
	diskYAMLPath string
	primaryRoot  string
	protoDir     string
}

type codeGenJob struct {
	protoPath    string
	outDir       string
	modelConfig  *parser.ModelConfig
	effectiveSvc *config.CppService
}

// Preflight validates a library's C++ service plan and external build
// metadata (such as scaffold Bazel dependencies) before existing generated
// directories are cleaned.
func Preflight(cfg *config.Config, library *config.Library, src *sources.Sources) error {
	artifactJobs, _, err := prepareJobs(cfg, library, src)
	if err != nil {
		return err
	}
	if shouldGenerateScaffold(library) {
		if _, err := libraryBaseDir(library, artifactJobs[0].outDir); err != nil {
			return err
		}
		if _, err := resolveScaffoldBazelDeps(library, artifactJobs); err != nil {
			return err
		}
	}
	return nil
}

// Generate parses each configured protobuf service in library, writes
// library-level documentation and repository metadata sequentially in
// configured service order, and invokes the C++ sidekick codec concurrently
// across distinct (product_path, proto_path) targets.
func Generate(ctx context.Context, cfg *config.Config, library *config.Library, src *sources.Sources) error {
	artifactJobs, codeGenJobs, err := prepareJobs(cfg, library, src)
	if err != nil {
		return err
	}

	if err := generateLibraryArtifacts(cfg, library, artifactJobs); err != nil {
		return err
	}

	buckets := groupCodeGenJobs(codeGenJobs)
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.GOMAXPROCS(0))
	for _, bucket := range buckets {
		g.Go(func() error {
			for _, job := range bucket {
				if err := gctx.Err(); err != nil {
					return err
				}
				model, err := parser.CreateModel(job.modelConfig)
				if err != nil {
					return fmt.Errorf("parsing service %q: %w", job.protoPath, err)
				}
				if err := sidekickcpp.Generate(gctx, model, job.outDir, library.Cpp, job.effectiveSvc); err != nil {
					return fmt.Errorf("generating service %q: %w", job.protoPath, err)
				}
			}
			return nil
		})
	}
	return g.Wait()
}

func prepareJobs(cfg *config.Config, library *config.Library, src *sources.Sources) ([]serviceJob, []codeGenJob, error) {
	if library == nil {
		return nil, nil, ErrMissingLibrary
	}
	if library.Cpp == nil {
		return nil, nil, fmt.Errorf("%w: library %q", ErrMissingCppConfig, library.Name)
	}
	if len(library.Cpp.Services) == 0 {
		return nil, nil, fmt.Errorf("%w: library %q", ErrNoServices, library.Name)
	}
	if src == nil {
		return nil, nil, ErrMissingSources
	}

	var pc *config.Protoc
	if cfg != nil && cfg.Tools != nil {
		pc = cfg.Tools.Protoc
	}

	artifactJobs := make([]serviceJob, 0, len(library.Cpp.Services))
	codeGenJobs := make([]codeGenJob, 0, len(library.Cpp.Services))
	for _, svc := range library.Cpp.Services {
		if svc == nil {
			continue
		}
		if _, err := validateProtoPath(svc.ServiceProtoPath); err != nil {
			return nil, nil, fmt.Errorf("%w: library %q", err, library.Name)
		}
		outDir, err := validateServiceProductPath(library.Output, svc.ProductPath)
		if err != nil {
			return nil, nil, err
		}
		if err := validatePathWithinRoot(".", outDir); err != nil {
			return nil, nil, err
		}
		plan, err := buildServiceModelConfigs(cfg, library, svc, src, pc)
		if err != nil {
			return nil, nil, fmt.Errorf("service %q: %w", svc.ServiceProtoPath, err)
		}
		artifactJobs = append(artifactJobs, serviceJob{
			svc:          svc,
			outDir:       outDir,
			diskYAMLPath: plan.diskYAMLPath,
			primaryRoot:  plan.primaryRoot,
			protoDir:     plan.protoDir,
		})
		baseEffective := effectiveServiceConfig(library, svc, outDir, plan.mixinOmitted)
		for _, modelCfg := range plan.modelConfigs {
			targetProto := modelCfg.ExplicitProtoFiles[0]
			svcCopy := *baseEffective
			svcCopy.ServiceProtoPath = targetProto
			codeGenJobs = append(codeGenJobs, codeGenJob{
				protoPath:    targetProto,
				outDir:       outDir,
				modelConfig:  modelCfg,
				effectiveSvc: &svcCopy,
			})
		}
	}
	if len(artifactJobs) == 0 {
		return nil, nil, fmt.Errorf("%w: library %q", ErrNoServices, library.Name)
	}
	return artifactJobs, codeGenJobs, nil
}

type codeGenKey struct {
	outDir    string
	protoPath string
}

// groupCodeGenJobs buckets jobs by (outDir, protoPath) in encounter order so
// overlapping output files never race across goroutines, while deduplicating
// exact duplicate entries and preserving distinct multi-pass entries (such as
// split omitted_services) sequentially in config order.
func groupCodeGenJobs(jobs []codeGenJob) [][]codeGenJob {
	keys := make([]codeGenKey, 0, len(jobs))
	byKey := make(map[codeGenKey][]codeGenJob, len(jobs))
	for _, job := range jobs {
		key := codeGenKey{outDir: job.outDir, protoPath: job.protoPath}
		bucket, exists := byKey[key]
		if !exists {
			keys = append(keys, key)
		}
		if slices.ContainsFunc(bucket, func(prev codeGenJob) bool {
			return reflect.DeepEqual(prev.modelConfig, job.modelConfig) &&
				reflect.DeepEqual(prev.effectiveSvc, job.effectiveSvc)
		}) {
			continue
		}
		byKey[key] = append(bucket, job)
	}
	buckets := make([][]codeGenJob, 0, len(keys))
	for _, key := range keys {
		buckets = append(buckets, byKey[key])
	}
	return buckets
}

func generateLibraryArtifacts(cfg *config.Config, library *config.Library, jobs []serviceJob) error {
	type docEntry struct {
		productPath string
		meta        *serviceYAMLMetadata
	}
	var docOrder []string
	docByDir := make(map[string]docEntry)
	var metadataOrder []string
	metadataByDir := make(map[string]*repoMetadata)
	var scaffoldGAClientMeta *serviceYAMLMetadata
	var scaffoldClientMeta *serviceYAMLMetadata
	var scaffoldFallbackMeta *serviceYAMLMetadata

	repo := ""
	if cfg != nil {
		repo = cfg.Repo
	}

	for i := range jobs {
		job := &jobs[i]
		meta, err := loadServiceYAMLMetadata(job.diskYAMLPath)
		if err != nil {
			return fmt.Errorf("service %q: %w", job.svc.ServiceProtoPath, err)
		}
		if meta != nil {
			if scaffoldFallbackMeta == nil {
				scaffoldFallbackMeta = meta
			}
			if !job.svc.OmitClient {
				if scaffoldClientMeta == nil {
					scaffoldClientMeta = meta
				}
				if !job.svc.Experimental && scaffoldGAClientMeta == nil {
					scaffoldGAClientMeta = meta
				}
			}
		}
		if !library.Cpp.OmitDocDir && !job.svc.OmitClient {
			libDir, err := libraryBaseDir(library, job.outDir)
			if err != nil {
				return fmt.Errorf("service %q: %w", job.svc.ServiceProtoPath, err)
			}
			existing, seen := docByDir[libDir]
			if !seen {
				docOrder = append(docOrder, libDir)
			}
			if !seen || meta != nil {
				docByDir[libDir] = docEntry{productPath: job.outDir, meta: meta}
			} else {
				docByDir[libDir] = docEntry{productPath: job.outDir, meta: existing.meta}
			}
		}
		repoMeta, ok, err := buildRepoMetadata(repo, library, job.svc, job.outDir, meta)
		if err != nil {
			return fmt.Errorf("service %q: %w", job.svc.ServiceProtoPath, err)
		}
		if ok {
			if _, seen := metadataByDir[job.outDir]; !seen {
				metadataOrder = append(metadataOrder, job.outDir)
			}
			metadataByDir[job.outDir] = repoMeta
		}
	}

	if shouldGenerateScaffold(library) {
		scaffoldMeta := scaffoldGAClientMeta
		if scaffoldMeta == nil {
			scaffoldMeta = scaffoldClientMeta
		}
		if scaffoldMeta == nil {
			scaffoldMeta = scaffoldFallbackMeta
		}
		if err := writeScaffoldFiles(repo, library, jobs, scaffoldMeta); err != nil {
			return fmt.Errorf("library %q scaffold files: %w", library.Name, err)
		}
	}
	for _, libDir := range docOrder {
		entry := docByDir[libDir]
		if err := writeDocFiles(library, entry.productPath, entry.meta); err != nil {
			return fmt.Errorf("library %q doc files: %w", library.Name, err)
		}
	}
	for _, outDir := range metadataOrder {
		if err := writeRepoMetadata(outDir, metadataByDir[outDir]); err != nil {
			return fmt.Errorf("library %q repo metadata: %w", library.Name, err)
		}
	}
	return nil
}

// buildServiceModelConfigs creates one ModelConfig per target proto file in
// [svc.ServiceProtoPath, ...svc.AdditionalProtoFiles], matching protoc's
// per-file plugin invocation in google-cloud-cpp's standalone_main.cc while
// passing sibling target protos and mixin protos via ExtraProtoFiles so
// cross-package file options do not collide.
func buildServiceModelConfigs(cfg *config.Config, library *config.Library, svc *config.CppService, src *sources.Sources, pc *config.Protoc) (*serviceModelPlan, error) {
	effectiveSrc, activeRoots, extraImportPaths, primaryRoot, err := resolveProtoSources(cfg, library, svc, src)
	if err != nil {
		return nil, err
	}
	sourceCfg := sources.NewSourceConfig(effectiveSrc, activeRoots)

	protoSlash, err := validateProtoPath(svc.ServiceProtoPath)
	if err != nil {
		return nil, err
	}
	protoDir := path.Dir(protoSlash)

	serviceConfigPath, diskYAMLPath, err := resolveServiceConfigYAML(primaryRoot, protoDir, svc.ServiceConfigYAML, sourceCfg)
	if err != nil {
		return nil, err
	}

	targetProtos := []string{protoSlash}
	seenTargets := map[string]bool{protoSlash: true}
	for _, additional := range svc.AdditionalProtoFiles {
		if strings.TrimSpace(additional) == "" {
			continue
		}
		cleaned, err := validateProtoPath(additional)
		if err != nil {
			return nil, err
		}
		if seenTargets[cleaned] {
			continue
		}
		seenTargets[cleaned] = true
		targetProtos = append(targetProtos, cleaned)
	}

	var mixinServices []mixinServiceRef
	var mixinOmitted []string
	if diskYAMLPath != "" {
		mixinServices, err = mixinServicesFromYAML(diskYAMLPath)
		if err != nil {
			return nil, err
		}
		for _, m := range mixinServices {
			if seenTargets[m.protoPath] {
				continue
			}
			mixinOmitted = append(mixinOmitted, m.serviceFullName)
		}
	}

	modelCfgs := make([]*parser.ModelConfig, 0, len(targetProtos))
	for _, targetProto := range targetProtos {
		var extraProtos []string
		seenExtras := map[string]bool{targetProto: true}
		addExtra := func(p string) {
			if p == "" || seenExtras[p] {
				return
			}
			seenExtras[p] = true
			extraProtos = append(extraProtos, p)
		}
		for _, other := range targetProtos {
			addExtra(other)
		}
		for _, m := range mixinServices {
			if seenTargets[m.protoPath] {
				continue
			}
			addExtra(m.protoPath)
		}
		modelCfgs = append(modelCfgs, &parser.ModelConfig{
			Language:            config.LanguageCpp,
			SpecificationFormat: config.SpecProtobuf,
			SpecificationSource: path.Dir(targetProto),
			ExplicitProtoFiles:  []string{targetProto},
			ExtraProtoFiles:     extraProtos,
			ExtraImportPaths:    extraImportPaths,
			ServiceConfig:       serviceConfigPath,
			Source:              sourceCfg,
			Protoc:              pc,
		})
	}

	return &serviceModelPlan{
		modelConfigs: modelCfgs,
		mixinOmitted: mixinOmitted,
		diskYAMLPath: diskYAMLPath,
		primaryRoot:  primaryRoot,
		protoDir:     protoDir,
	}, nil
}

type mixinServiceRef struct {
	serviceFullName string
	protoPath       string
}

func mixinServicesFromYAML(yamlPath string) ([]mixinServiceRef, error) {
	sc, err := serviceconfig.Read(yamlPath)
	if err != nil {
		return nil, err
	}
	var out []mixinServiceRef
	for _, a := range sc.GetApis() {
		name := a.GetName()
		protoPath, ok := mixinProtoByService[name]
		if !ok {
			continue
		}
		out = append(out, mixinServiceRef{
			serviceFullName: name,
			protoPath:       protoPath,
		})
	}
	return out, nil
}

// resolveServiceConfigYAML resolves the service config YAML path for parser
// consumption and returns both the ModelConfig.ServiceConfig value and the
// filesystem path (if present on disk) for inspecting mixin APIs.
func resolveServiceConfigYAML(primaryRoot, protoDir, explicitYAML string, sourceCfg *sources.SourceConfig) (string, string, error) {
	if explicitYAML != "" {
		if isRegularFile(explicitYAML) {
			return explicitYAML, explicitYAML, nil
		}
		if primaryRoot != "" {
			candidate := filepath.Join(primaryRoot, filepath.FromSlash(explicitYAML))
			if isRegularFile(candidate) {
				if sourceCfg.Resolve(explicitYAML) == candidate {
					return explicitYAML, candidate, nil
				}
				return candidate, candidate, nil
			}
		}
		if resolved := sourceCfg.Resolve(explicitYAML); resolved != explicitYAML && isRegularFile(resolved) {
			return explicitYAML, resolved, nil
		}
		return explicitYAML, "", nil
	}
	if primaryRoot == "" {
		return "", "", nil
	}
	scAPI, err := serviceconfig.Find(primaryRoot, protoDir, config.LanguageCpp)
	if err != nil {
		return "", "", err
	}
	if scAPI == nil || scAPI.ServiceConfig == "" {
		return "", "", nil
	}
	relPath := filepath.ToSlash(scAPI.ServiceConfig)
	fullPath := filepath.Join(primaryRoot, filepath.FromSlash(relPath))
	if sourceCfg.Resolve(relPath) == fullPath {
		return relPath, fullPath, nil
	}
	return fullPath, fullPath, nil
}

func isRegularFile(p string) bool {
	stat, err := os.Stat(p)
	return err == nil && !stat.IsDir()
}

// resolveProtoSources builds a non-mutated copy of src, ordered active roots
// (with protobuf-src first so pinned well-known type protos precede protoc's
// built-in includes), extra import paths, and the primary proto root directory.
func resolveProtoSources(cfg *config.Config, library *config.Library, svc *config.CppService, src *sources.Sources) (*sources.Sources, []string, []string, string, error) {
	effective := *src
	if cfg != nil && cfg.Default != nil && cfg.Default.Cpp != nil && cfg.Default.Cpp.DiscoveryProtoPath != "" {
		effective.Discovery = cfg.Default.Cpp.DiscoveryProtoPath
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
	addRoot("googleapis", effective.Googleapis)

	var extraImportPaths []string
	addExtraImport := func(dir string) {
		if dir == "" || slices.Contains(extraImportPaths, dir) {
			return
		}
		extraImportPaths = append(extraImportPaths, dir)
	}

	var primaryRoot string
	switch svc.ProtoFileSource {
	case protoSourceDiscoveryDocument:
		primaryRoot = effective.Discovery
		addExtraImport(effective.Discovery)
	case protoSourceShowcase:
		if library.Cpp != nil && library.Cpp.LocalProtoPath != "" {
			primaryRoot = library.Cpp.LocalProtoPath
		} else {
			primaryRoot = effective.Showcase
		}
		addExtraImport(primaryRoot)
	case protoSourceLocal:
		if library.Cpp != nil && library.Cpp.LocalProtoPath != "" {
			primaryRoot = library.Cpp.LocalProtoPath
		}
		addExtraImport(primaryRoot)
	case "", protoSourceGoogleapis:
		primaryRoot = effective.Googleapis
	default:
		return nil, nil, nil, "", fmt.Errorf("%w: %q", ErrUnsupportedProtoFileSource, svc.ProtoFileSource)
	}
	return &effective, roots, extraImportPaths, primaryRoot, nil
}

func effectiveServiceConfig(library *config.Library, svc *config.CppService, productPath string, extraOmittedServices []string) *config.CppService {
	copied := *svc
	copied.ProductPath = productPath
	if copied.CopyrightYear == "" {
		copied.CopyrightYear = library.CopyrightYear
	}
	if len(extraOmittedServices) > 0 {
		omitted := slices.Clone(svc.OmittedServices)
		for _, name := range extraOmittedServices {
			if !slices.Contains(omitted, name) {
				omitted = append(omitted, name)
			}
		}
		copied.OmittedServices = omitted
	}
	if library.Cpp != nil {
		copied.ClassCommentSubstitutions = slices.Concat(library.Cpp.ClassCommentSubstitutions, svc.ClassCommentSubstitutions)
		copied.MethodCommentSubstitutions = slices.Concat(library.Cpp.MethodCommentSubstitutions, svc.MethodCommentSubstitutions)
		copied.ParameterCommentSubstitutions = slices.Concat(library.Cpp.ParameterCommentSubstitutions, svc.ParameterCommentSubstitutions)
		copied.Acronyms = slices.Concat(library.Cpp.Acronyms, svc.Acronyms)
		copied.HTTPOperationServices = slices.Concat(library.Cpp.HTTPOperationServices, svc.HTTPOperationServices)
		copied.PaginationOverrides = slices.Concat(library.Cpp.PaginationOverrides, svc.PaginationOverrides)
	}
	return &copied
}
