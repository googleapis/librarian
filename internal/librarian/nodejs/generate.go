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

// Package nodejs provides Node.js-specific functionality for librarian.
package nodejs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/filesystem"
	"github.com/googleapis/librarian/internal/proto"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/tool/protoc"
	"golang.org/x/sync/errgroup"
)

const (
	cloudCommonResourcesProto = "google/cloud/common_resources.proto"
	protosPathPrefix          = "protos/"
	stagingDirName            = ".librarian-staging"

	// mixinsNone is the generator's --mixins value for an empty mixins list.
	mixinsNone = "none"
	// mixinsSeparator separates service names in the generator's --mixins
	// value.
	mixinsSeparator = ";"
)

var (
	// ErrConflictingMixins is returned when an API sets both the API-level
	// mixins field and the deprecated nodejs.mixins field.
	//
	// TODO(https://github.com/googleapis/librarian/issues/8052): remove with
	// the deprecated nodejs.mixins field.
	ErrConflictingMixins = errors.New("both mixins and nodejs.mixins are set; remove the deprecated nodejs.mixins")

	errToolNotInstalled    = errors.New("tool not installed in librarian cache")
	errProtoNotFound       = errors.New("no proto is found in api")
	errPackageNameRequired = errors.New("nodejs.package_name is required; non-cloud libraries must be configured in librarian.yaml or populated during librarian add")
)

type buildGeneratorArgsParams struct {
	generatorPath string
	protoc        *config.Protoc
	api           *config.API
	library       *config.Library
	googleapisDir string
	stagingDir    string
	nodejsAPI     *config.NodejsAPI
}

// IsMixedLibrary reports whether the library has handwritten code wrapping
// generated or librarian-managed code.
func IsMixedLibrary(lib *config.Library) bool {
	return lib.Output != "" && len(lib.APIs) == 0
}

// Generate generates a Node.js client library.
func Generate(ctx context.Context, cfg *config.Config, library *config.Library, srcs *sources.Sources) error {
	if library.Nodejs == nil || library.Nodejs.PackageName == "" {
		return fmt.Errorf("library %q: %w", library.Name, errPackageNameRequired)
	}
	googleapisDir := srcs.Googleapis
	outdir, err := filepath.Abs(library.Output)
	if err != nil {
		return fmt.Errorf("failed to resolve output directory path: %w", err)
	}
	if err := os.MkdirAll(outdir, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	repoRoot := filepath.Dir(filepath.Dir(outdir))
	if err := generateAPIs(ctx, cfg, library, googleapisDir, repoRoot); err != nil {
		return err
	}
	if err := runPostProcessor(ctx, cfg, library, googleapisDir, repoRoot, outdir); err != nil {
		return fmt.Errorf("failed to run post processor: %w", err)
	}
	if library.Name == "google-cloud-compute" {
		if err := injectV1SmallExports(outdir); err != nil {
			return fmt.Errorf("failed to inject v1small exports: %w", err)
		}
	}
	return nil
}

func generateAPIs(ctx context.Context, cfg *config.Config, library *config.Library, googleapisDir, repoRoot string) error {
	var protocConfig *config.Protoc
	if cfg.Tools != nil {
		protocConfig = cfg.Tools.Protoc
	}
	// Use errgroup.WithContext to fail fast on the first error and cancel any
	// in-flight protoc subprocesses, matching the fail-fast behavior of other
	// languages and generateLibraries.
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(runtime.GOMAXPROCS(0))
	for index, api := range library.APIs {
		// TODO(https://github.com/googleapis/google-cloud-node/issues/8149): Do not
		// generate v1small. This package is not meant to be used and will be
		// deprecated and removed in a future major release. Remove this workaround once resolved.
		if api.Path == "google/cloud/compute/v1small" {
			continue
		}
		group.Go(func() error {
			if err := generateAPI(groupCtx, generateAPIParams{
				apiIndex:      index,
				api:           api,
				library:       library,
				googleapisDir: googleapisDir,
				repoRoot:      repoRoot,
				protoc:        protocConfig,
			}); err != nil {
				return fmt.Errorf("failed to generate api %q: %w", api.Path, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func requireCachedTool(toolName string) (string, error) {
	binDir, err := getBinDir()
	if err != nil {
		return "", fmt.Errorf("failed to get bin directory: %w", err)
	}
	toolPath := filepath.Join(binDir, toolName)
	info, err := os.Stat(toolPath)
	if err != nil {
		return "", fmt.Errorf("tool %s %w at %s (did you run 'librarian install nodejs'?): %w", toolName, errToolNotInstalled, toolPath, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("tool path %s is a directory: %w", toolPath, errToolNotInstalled)
	}
	return toolPath, nil
}

func buildStagingSubdirName(index int, apiPath string) string {
	slug := strings.ReplaceAll(apiPath, "/", "_")
	return fmt.Sprintf("%d_%s", index, slug)
}

type generateAPIParams struct {
	apiIndex      int
	api           *config.API
	library       *config.Library
	googleapisDir string
	repoRoot      string
	protoc        *config.Protoc
}

func generateAPI(ctx context.Context, params generateAPIParams) error {
	generatorPath, err := requireCachedTool("gapic-generator-typescript")
	if err != nil {
		return err
	}
	if _, err := requireCachedTool("compileProtos"); err != nil {
		return err
	}
	if _, err := requireCachedTool("gapic-node-processing"); err != nil {
		return err
	}
	stagingDir := filepath.Join(params.repoRoot, stagingDirName, params.library.Name, buildStagingSubdirName(params.apiIndex, params.api.Path))
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return err
	}
	absGoogleapisDir, err := filepath.Abs(params.googleapisDir)
	if err != nil {
		return fmt.Errorf("failed to resolve googleapis directory path: %w", err)
	}
	nodejsAPI := resolveNodejsAPI(params.library, params.api)
	protos, err := collectProtos(absGoogleapisDir, nodejsAPI)
	if err != nil {
		return err
	}
	args, err := buildGeneratorArgs(buildGeneratorArgsParams{
		generatorPath: generatorPath,
		protoc:        params.protoc,
		api:           params.api,
		library:       params.library,
		googleapisDir: absGoogleapisDir,
		stagingDir:    stagingDir,
		nodejsAPI:     nodejsAPI,
	})
	if err != nil {
		return err
	}
	toolsEnv, err := getToolsEnv()
	if err != nil {
		return err
	}
	cmdArgs := append(args[1:], protos...)
	return command.RunInDirWithEnv(ctx, absGoogleapisDir, toolsEnv, args[0], cmdArgs...)
}

// resolveNodejsAPI returns the Node.js-specific configuration for the given API,
// applying default values if no explicit configuration is found in the library.
func resolveNodejsAPI(library *config.Library, api *config.API) *config.NodejsAPI {
	res := &config.NodejsAPI{
		Path: api.Path,
	}
	omitCommon := false
	if api.Nodejs != nil {
		res.ExcludeProtos = append(res.ExcludeProtos, api.Nodejs.ExcludeProtos...)
		omitCommon = api.Nodejs.OmitCommonResources
		res.DIREGAPIC = api.Nodejs.DIREGAPIC
		res.OmitCommonResources = api.Nodejs.OmitCommonResources
	}
	var protos []string
	if !omitCommon {
		protos = append(protos, cloudCommonResourcesProto)
	}
	// Add package-level additional protos.
	if library.Nodejs != nil {
		protos = append(protos, library.Nodejs.AdditionalProtos...)
	}
	if api.Nodejs != nil {
		protos = append(protos, api.Nodejs.AdditionalProtos...)
	}
	res.AdditionalProtos = unique(protos)
	return res
}

func unique(ss []string) []string {
	m := make(map[string]bool)
	var res []string
	for _, s := range ss {
		if _, ok := m[s]; !ok {
			m[s] = true
			res = append(res, s)
		}
	}
	return res
}

func collectProtos(absGoogleapisDir string, nodejsAPI *config.NodejsAPI) ([]string, error) {
	apiDir := filepath.Join(absGoogleapisDir, nodejsAPI.Path)
	protos, err := proto.Gather(apiDir, nodejsAPI.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to find protos: %w", err)
	}
	if len(protos) == 0 {
		return nil, fmt.Errorf("%w: %s", errProtoNotFound, nodejsAPI.Path)
	}
	for index := range protos {
		rel, err := filepath.Rel(absGoogleapisDir, protos[index])
		if err != nil {
			return nil, fmt.Errorf("failed to make path %s relative: %w", protos[index], err)
		}
		protos[index] = rel
	}
	protos = append(protos, nodejsAPI.AdditionalProtos...)
	protos = slices.DeleteFunc(protos, func(p string) bool {
		return slices.Contains(nodejsAPI.ExcludeProtos, p)
	})
	return protos, nil
}

// buildGeneratorArgs constructs the gapic-generator-typescript arguments,
// excluding proto files.
func buildGeneratorArgs(params buildGeneratorArgsParams) ([]string, error) {
	protocPath, err := protoc.BinaryPathOrSystem(params.protoc)
	if err != nil {
		return nil, fmt.Errorf("failed to find protoc: %w", err)
	}

	args := []string{
		params.generatorPath,
		"--protoc=" + protocPath,
		"--common-proto-path=.",
		"-I", ".",
		"--output-dir", params.stagingDir,
	}

	grpcConfigPath, err := serviceconfig.FindGRPCServiceConfig(params.googleapisDir, params.api.Path)
	if err != nil {
		return nil, err
	}
	if grpcConfigPath != "" {
		args = append(args, "--grpc-service-config", grpcConfigPath)
	}

	apiMetadata, err := serviceconfig.Find(params.googleapisDir, params.api.Path, config.LanguageNodejs)
	if err != nil {
		return nil, err
	}
	if apiMetadata != nil && apiMetadata.ServiceConfig != "" {
		args = append(args, "--service-yaml", apiMetadata.ServiceConfig)
	}

	args = append(args, "--package-name", params.library.Nodejs.PackageName)
	args = append(args, "--metadata")

	// Only pass --transport for non-default values (default is grpc+rest).
	transport := serviceconfig.GRPCRest
	if apiMetadata != nil {
		transport = apiMetadata.Transport(config.LanguageNodejs)
	}
	if transport != serviceconfig.GRPCRest {
		args = append(args, "--transport", string(transport))
	}
	if apiMetadata != nil && apiMetadata.HasRESTNumericEnums(config.LanguageNodejs) {
		args = append(args, "--rest-numeric-enums")
	}

	if params.nodejsAPI.DIREGAPIC {
		args = append(args, "--diregapic")
	}

	if params.library.Nodejs != nil {
		if params.library.Nodejs.BundleConfig != "" {
			args = append(args, "--bundle-config", params.library.Nodejs.BundleConfig)
		}
		if params.library.Nodejs.ESM {
			args = append(args, "--format=esm")
		}
		for _, param := range params.library.Nodejs.ExtraProtocParameters {
			args = append(args, "--"+param)
		}
		if params.library.Nodejs.HandwrittenLayer {
			args = append(args, "--handwritten-layer")
		}
		if params.library.Nodejs.MainService != "" {
			args = append(args, "--main-service", params.library.Nodejs.MainService)
		}
	}
	mixins, err := mixinsArg(params.api)
	if err != nil {
		return nil, err
	}
	if mixins != "" {
		args = append(args, "--mixins", mixins)
	}
	return args, nil
}

// mixinsArg returns the value of the generator's --mixins flag for api, or
// the empty string when the flag should be omitted so that the generator
// derives the mixins from service.yaml. The generator replaces the
// service.yaml mixins with the flag's semicolon-separated service names, and
// treats "none" as an empty list.
//
// Unlike Java and PHP, librarian does not derive mixins for Node.js: an unset
// api.Mixins means no flag.
func mixinsArg(api *config.API) (string, error) {
	// TODO(https://github.com/googleapis/librarian/issues/8052): remove the
	// legacy nodejs.mixins handling below (fallback and conflict check) once
	// google-cloud-node uses the API-level mixins field.
	var legacy string
	if api.Nodejs != nil {
		legacy = api.Nodejs.Mixins
	}
	if api.Mixins == nil {
		return legacy, nil
	}
	if legacy != "" {
		return "", fmt.Errorf("%w: %s", ErrConflictingMixins, api.Path)
	}
	if len(*api.Mixins) == 0 {
		return mixinsNone, nil
	}
	return strings.Join(*api.Mixins, mixinsSeparator), nil
}

// runPostProcessor combines versioned API outputs from the staging directory into
// the output directory using gapic-node-processing, then compiles protos.
func runPostProcessor(ctx context.Context, cfg *config.Config, library *config.Library, googleapisDir, repoRoot, outDir string) error {
	if err := movePackageFromStaging(ctx, library, repoRoot, outDir); err != nil {
		return err
	}
	// Remove .OwlBot.yaml produced by the generator. Librarian replaces
	// OwlBot so this file is no longer needed.
	if err := os.Remove(filepath.Join(outDir, ".OwlBot.yaml")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to remove .OwlBot.yaml: %w", err)
	}

	if err := restoreCopyrightYear(outDir, library.CopyrightYear); err != nil {
		return fmt.Errorf("failed to restore copyright year: %w", err)
	}
	if !slices.Contains(library.Keep, ".repo-metadata.json") {
		if err := writeRepoMetadata(cfg, library, googleapisDir, outDir); err != nil {
			return fmt.Errorf("failed to write repo metadata: %w", err)
		}
	}

	if err := copyMissingProtos(googleapisDir, outDir); err != nil {
		return fmt.Errorf("failed to copy missing protos: %w", err)
	}
	runArgs := compileProtosArgs(library)
	toolsEnv, err := getToolsEnv()
	if err != nil {
		return err
	}

	compileProtosPath, err := requireCachedTool("compileProtos")
	if err != nil {
		return err
	}

	if err := command.RunInDirWithEnv(ctx, outDir, toolsEnv, compileProtosPath, runArgs...); err != nil {
		return fmt.Errorf("failed to compile protos: %w", err)
	}

	// librarian.js is a custom script some libraries use for post-processing.
	// It has nothing to do with the Librarian CLI tool.
	// We execute it from the repository root because many scripts (e.g. secretmanager)
	// use root-relative paths: https://github.com/googleapis/google-cloud-node/blob/1b44bd187289552199b4566f1201974730623a3a/packages/google-cloud-secretmanager/librarian.js#L35
	// TODO(https://github.com/googleapis/librarian/issues/5040) remove librarian.js once it's part
	// of the gapic-generator-typescript
	librarianScript := filepath.Join(outDir, "librarian.js")
	if _, err := os.Stat(librarianScript); err == nil {
		if err := command.RunInDirWithEnv(ctx, repoRoot, toolsEnv, "node", librarianScript); err != nil {
			return fmt.Errorf("librarian.js failed: %w", err)
		}
	}
	// TODO(https://github.com/googleapis/librarian/issues/6442): remove this if block
	// once all readme are generated in google-cloud-node.
	if !slices.Contains(library.Keep, "README.md") {
		if err := generateReadme(cfg, library, googleapisDir, outDir); err != nil {
			return fmt.Errorf("failed to generate README.md: %w", err)
		}
	}
	// Remove google/cloud/common_resources.proto from the protos directory.
	// We don't need it in the repo (it isn't in googleapis-gen) and we don't
	// want it to be in the diff.
	if err := os.Remove(filepath.Join(outDir, "protos", cloudCommonResourcesProto)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to remove %s: %w", cloudCommonResourcesProto, err)
	}
	return nil
}

func compileProtosArgs(library *config.Library) []string {
	if library.Nodejs != nil && library.Nodejs.ESM {
		return []string{"esm/src", "--no-comments", "--esm"}
	}
	return []string{"src", "--no-comments"}
}

// movePackageFromStaging moves the generated code for a single package from
// the staging directory (in the repo root) to the package-specific directory.
func movePackageFromStaging(ctx context.Context, library *config.Library, repoRoot, outDir string) error {
	// combine-library wipes the destination directory before writing generated
	// files (src/, protos/). Save the keep files it would delete, then restore
	// them afterward.
	backupDir, err := os.MkdirTemp(filepath.Dir(outDir), "librarian-backup-*")
	if err != nil {
		return fmt.Errorf("failed to create backup dir: %w", err)
	}
	defer os.RemoveAll(backupDir)
	// Backup keep files.
	if err := moveKeep(library.Keep, outDir, backupDir); err != nil {
		return err
	}

	stagingDir := filepath.Join(repoRoot, stagingDirName, library.Name)
	combineArgs := []string{
		"combine-library",
		"--source-path", stagingDir,
		"--destination-path", outDir,
		"--default-version", resolveDefaultVersion(library),
	}
	if library.Nodejs != nil && library.Nodejs.ESM {
		combineArgs = append(combineArgs, "--is-esm")
	}
	toolsEnv, err := getToolsEnv()
	if err != nil {
		return err
	}
	combineToolPath, err := requireCachedTool("gapic-node-processing")
	if err != nil {
		return err
	}
	if err := command.RunWithEnv(ctx, toolsEnv, combineToolPath, combineArgs...); err != nil {
		return fmt.Errorf("combine-library: %w", err)
	}
	// Restore keep files.
	if err := moveKeep(library.Keep, backupDir, outDir); err != nil {
		return err
	}
	// Copy generated samples from staging into the output directory.
	// combine-library only handles src/ and protos/; samples are generated
	// by gapic-generator-typescript but left in staging.
	if err := copySamplesFromStaging(stagingDir, outDir); err != nil {
		return fmt.Errorf("failed to copy samples from staging: %w", err)
	}
	if err := os.RemoveAll(stagingDir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to remove package staging: %w", err)
	}
	return nil
}

// restoreCopyrightYear replaces the copyright year in generated source files
// with the original year from the library configuration.
func restoreCopyrightYear(outDir, year string) error {
	if year == "" {
		return nil
	}
	re := regexp.MustCompile(`Copyright \d{4} Google`)
	replacement := fmt.Appendf(nil, "Copyright %s Google", year)
	for _, dir := range []string{"src", "test"} {
		d := filepath.Join(outDir, dir)
		if _, err := os.Stat(d); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if err := replaceCopyrightInDir(d, re, replacement); err != nil {
			return err
		}
	}
	return nil
}

// replaceCopyrightInDir walks dir and replaces copyright years in .ts and .js
// files using the provided regex and replacement.
func replaceCopyrightInDir(dir string, re *regexp.Regexp, replacement []byte) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".ts" && ext != ".js" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		updated := re.ReplaceAll(content, replacement)
		if bytes.Equal(updated, content) {
			return nil
		}
		return os.WriteFile(path, updated, 0o644)
	})
}

// TODO(https://github.com/googleapis/librarian/issues/6340): Remove this function
// and all .repo-metadata.json generation once the documentation pipeline is
// migrated to read from librarian.yaml directly.
// writeRepoMetadata generates .repo-metadata.json for the library.
func writeRepoMetadata(cfg *config.Config, library *config.Library, googleapisDir, outDir string) error {
	if len(library.APIs) == 0 {
		return nil
	}
	metadata, err := generateRepoMetadata(cfg, library, googleapisDir)
	if err != nil {
		return err
	}
	if err := metadata.Write(outDir); err != nil {
		return err
	}
	// Go's json.MarshalIndent escapes HTML characters by default, but we want a
	// literal ampersand in the .repo-metadata.json.
	path := filepath.Join(outDir, ".repo-metadata.json")
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content = bytes.ReplaceAll(content, []byte(`\u0026`), []byte(`&`))
	return os.WriteFile(path, content, 0o644)
}

// copyMissingProtos reads *_proto_list.json files under outDir/src/ and copies
// any referenced protos that are missing from outDir/protos/ using the source
// files in googleapisDir. The generator copies the API's own protos but not
// transitive dependencies (e.g. google/logging/type/log_severity.proto).
func copyMissingProtos(googleapisDir, outDir string) error {
	googleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		return fmt.Errorf("failed to resolve googleapis directory: %w", err)
	}
	lists, err := filepath.Glob(filepath.Join(outDir, "src", "*", "*_proto_list.json"))
	if err != nil {
		return fmt.Errorf("failed to glob proto list files: %w", err)
	}
	for _, listPath := range lists {
		data, err := os.ReadFile(listPath)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", listPath, err)
		}
		var entries []string
		if err := json.Unmarshal(data, &entries); err != nil {
			return fmt.Errorf("failed to parse %s: %w", listPath, err)
		}
		listDir := filepath.Dir(listPath)
		for _, entry := range entries {
			absPath := filepath.Clean(filepath.Join(listDir, entry))
			if _, err := os.Stat(absPath); err == nil {
				continue
			}
			// Extract the proto-relative path after "protos/".
			_, relPath, ok := strings.Cut(entry, protosPathPrefix)
			if !ok {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
				return fmt.Errorf("failed to create directory for %s: %w", absPath, err)
			}
			srcPath := filepath.Join(googleapisDir, relPath)
			if err := filesystem.CopyFile(srcPath, absPath); err != nil {
				return fmt.Errorf("failed to copy %s to %s: %w", srcPath, absPath, err)
			}
		}
	}
	return nil
}

// copySamplesFromStaging copies generated sample files from the staging
// directory into the output directory. The generator writes samples to
// <stagingDir>/<version>/samples/generated/<version>/ but
// combine-library does not move them.
func copySamplesFromStaging(stagingDir, outDir string) error {
	versions, err := os.ReadDir(stagingDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // staging dir may not exist
		}
		return err
	}
	for _, v := range versions {
		if !v.IsDir() {
			continue
		}
		samplesDir := filepath.Join(stagingDir, v.Name(), "samples")
		if _, err := os.Stat(samplesDir); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if err := filepath.WalkDir(samplesDir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(samplesDir, path)
			if err != nil {
				return err
			}
			dst := filepath.Join(outDir, "samples", rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, content, 0o644)
		}); err != nil {
			return err
		}
	}
	return nil
}

// DefaultOutput returns the output path for a library.
func DefaultOutput(name, defaultOutput string) string {
	return filepath.Join(defaultOutput, name)
}

// resolveDefaultVersion returns the default API version (v1, v1beta etc) for
// a library, using the Node-specific override if present, or the path of the
// first API otherwise. If the library has no override and no APIs, an empty
// string is returned.
// TODO(https://github.com/googleapis/librarian/issues/6357): remove default version.
func resolveDefaultVersion(library *config.Library) string {
	if library.Nodejs != nil && library.Nodejs.DefaultVersion != "" {
		return library.Nodejs.DefaultVersion
	}
	if len(library.APIs) == 0 {
		return ""
	}
	return filepath.Base(library.APIs[0].Path)
}

// TODO(https://github.com/googleapis/google-cloud-node/issues/8149):
// This function is a temporary workaround to preserve v1small exports in the compute library.
// It must be deleted once v1small is formally deprecated and removed.
func injectV1SmallExports(outDir string) error {
	indexPath := filepath.Join(outDir, "src", "index.ts")
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	content := string(data)

	// Avoid double injection if the function is called multiple times.
	if strings.Contains(content, "v1small") {
		return nil
	}

	// 1. Inject the import
	importLine := "import * as v1small from './v1small';\nimport * as v1 from './v1';"
	updated := strings.Replace(content, "import * as v1 from './v1';", importLine, 1)
	if updated == content {
		return fmt.Errorf("could not find v1 import in %s", indexPath)
	}
	content = updated

	// 2. Inject into export blocks (both named and default)
	// We search for \"{v1,\" and replace with \"{v1small, v1,\"
	updated = strings.ReplaceAll(content, "{v1,", "{v1small, v1,")
	if updated == content {
		return fmt.Errorf("could not find v1 export in %s", indexPath)
	}
	content = updated

	return os.WriteFile(indexPath, []byte(content), 0o644)
}

func moveKeep(files []string, srcDir, dstDir string) error {
	for _, name := range files {
		src := filepath.Join(srcDir, name)
		if _, err := os.Stat(src); err != nil {
			continue // file doesn't exist, nothing to save
		}
		dst := filepath.Join(dstDir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("failed to create destination subdirectory for %s: %w", name, err)
		}
		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("failed to move %s: %w", name, err)
		}
	}
	return nil
}
