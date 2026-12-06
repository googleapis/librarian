// Copyright 2025 Google LLC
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

package librarian

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/golang"
	"github.com/googleapis/librarian/internal/librarian/java"
	"github.com/googleapis/librarian/internal/librarian/nodejs"
	"github.com/googleapis/librarian/internal/librarian/php"
	"github.com/googleapis/librarian/internal/librarian/python"
	"github.com/googleapis/librarian/internal/librarian/rust"
	"github.com/googleapis/librarian/internal/librarian/swift"
)

var (
	errNoExplicitOutput = errors.New("library requires an explicit output path")
)

// fillDefaults populates empty library fields from the provided defaults.
func fillDefaults(lib *config.Library, d *config.Default) *config.Library {
	if d == nil {
		return lib
	}
	if d.Keep != nil {
		lib.Keep = append(lib.Keep, d.Keep...)
	}
	if lib.Output == "" {
		lib.Output = d.Output
	}
	switch {
	case d.Cpp != nil:
		return fillCpp(lib, d)
	case d.Go != nil:
		return fillGo(lib, d)
	case d.Java != nil:
		return java.FillDefaultJava(lib, d)
	case d.Rust != nil:
		return fillRust(lib, d)
	case d.Dart != nil:
		return fillDart(lib, d)
	case d.Python != nil:
		return fillPython(lib, d)
	case d.Swift != nil:
		return fillSwift(lib, d)
	case d.PHP != nil:
		return fillPHP(lib, d)
	default:
		return lib
	}
}

// fillCpp populates empty C++-specific fields in lib from the provided default.
func fillCpp(lib *config.Library, d *config.Default) *config.Library {
	if d == nil || d.Cpp == nil {
		return lib
	}
	if lib.Cpp == nil {
		lib.Cpp = &config.CppLibrary{}
	} else {
		cppCopy := *lib.Cpp
		lib.Cpp = &cppCopy
	}
	if lib.Cpp.ClangFormatConfig == "" {
		lib.Cpp.ClangFormatConfig = d.Cpp.ClangFormatConfig
	}
	if lib.Cpp.GenerateScaffold == nil {
		lib.Cpp.GenerateScaffold = d.Cpp.GenerateScaffold
	}
	lib.Cpp.ClassCommentSubstitutions = slices.Concat(d.Cpp.ClassCommentSubstitutions, lib.Cpp.ClassCommentSubstitutions)
	lib.Cpp.MethodCommentSubstitutions = slices.Concat(d.Cpp.MethodCommentSubstitutions, lib.Cpp.MethodCommentSubstitutions)
	lib.Cpp.ParameterCommentSubstitutions = slices.Concat(d.Cpp.ParameterCommentSubstitutions, lib.Cpp.ParameterCommentSubstitutions)
	return lib
}

// fillPHP populates empty PHP-specific fields in lib from the provided default.
func fillPHP(lib *config.Library, d *config.Default) *config.Library {
	if d == nil || d.PHP == nil {
		return lib
	}
	for _, api := range lib.APIs {
		if api.PHP == nil {
			api.PHP = &config.PHPAPI{}
		}
		if api.PHP.CommonResources == nil && d.PHP.CommonResources != nil {
			api.PHP.CommonResources = d.PHP.CommonResources
		}
	}
	return lib
}

// fillGo populates empty Go-specific fields in lib from the provided default.
func fillGo(lib *config.Library, d *config.Default) *config.Library {
	if d == nil || d.Go == nil {
		return lib
	}
	for _, api := range lib.APIs {
		if api.Go == nil {
			api.Go = &config.GoAPI{}
		}
		api.Go.EnabledGeneratorFeatures = union(api.Go.EnabledGeneratorFeatures, d.Go.DefaultEnabledGeneratorFeatures)
	}
	return lib
}

// union returns the union of two string slices, de-duplicating elements
// while preserving their original insertion order. Go standard library does
// not provide a built-in order-preserving de-duplication helper.
func union(a, b []string) []string {
	seen := make(map[string]bool)
	var res []string
	for _, item := range a {
		if !seen[item] {
			seen[item] = true
			res = append(res, item)
		}
	}
	for _, item := range b {
		if !seen[item] {
			seen[item] = true
			res = append(res, item)
		}
	}
	return res
}

// fillRust populates empty Rust-specific fields in lib from the provided default.
func fillRust(lib *config.Library, d *config.Default) *config.Library {
	if lib.Rust == nil {
		lib.Rust = &config.RustCrate{}
	}
	lib.Rust.PackageDependencies = mergePackageDependencies(
		d.Rust.PackageDependencies,
		lib.Rust.PackageDependencies,
	)
	if len(lib.Rust.DisabledRustdocWarnings) == 0 {
		lib.Rust.DisabledRustdocWarnings = d.Rust.DisabledRustdocWarnings
	}
	if lib.Rust.ResourceNameHeuristic == nil {
		lib.Rust.ResourceNameHeuristic = d.Rust.ResourceNameHeuristic
	}
	if lib.Rust.GenerateSetterSamples == "" {
		lib.Rust.GenerateSetterSamples = d.Rust.GenerateSetterSamples
	}
	if lib.Rust.GenerateRpcSamples == "" {
		lib.Rust.GenerateRpcSamples = d.Rust.GenerateRpcSamples
	}
	if len(lib.Rust.AllowGrpcAnyFields) == 0 {
		lib.Rust.AllowGrpcAnyFields = d.Rust.AllowGrpcAnyFields
	}
	for _, mod := range lib.Rust.Modules {
		if mod.GenerateSetterSamples == "" {
			mod.GenerateSetterSamples = lib.Rust.GenerateSetterSamples
		}
		if mod.GenerateRpcSamples == "" {
			mod.GenerateRpcSamples = lib.Rust.GenerateRpcSamples
		}
	}
	return lib
}

func fillDart(lib *config.Library, d *config.Default) *config.Library {
	if lib.Version == "" {
		lib.Version = d.Dart.Version
	}
	if lib.Dart == nil {
		lib.Dart = &config.DartPackage{}
	}
	if lib.Dart.APIKeysEnvironmentVariables == "" {
		lib.Dart.APIKeysEnvironmentVariables = d.Dart.APIKeysEnvironmentVariables
	}
	if lib.Dart.IssueTrackerURL == "" {
		lib.Dart.IssueTrackerURL = d.Dart.IssueTrackerURL
	}
	if lib.Dart.SDKVersion == "" {
		lib.Dart.SDKVersion = d.Dart.SDKVersion
	}
	lib.Dart.Packages = mergeMaps(lib.Dart.Packages, d.Dart.Packages)
	lib.Dart.Prefixes = mergeMaps(lib.Dart.Prefixes, d.Dart.Prefixes)
	lib.Dart.Protos = mergeMaps(lib.Dart.Protos, d.Dart.Protos)
	lib.Dart.Dependencies = mergeDartDependencies(lib.Dart.Dependencies, d.Dart.Dependencies)
	return lib
}

// fillPython populates empty Python-specific fields in lib from the provided
// default.
func fillPython(lib *config.Library, d *config.Default) *config.Library {
	if lib.Python == nil {
		lib.Python = &config.PythonPackage{}
	}
	lib.Python.CommonGAPICPaths = append(d.Python.CommonGAPICPaths, lib.Python.CommonGAPICPaths...)
	if lib.Python.LibraryType == "" {
		lib.Python.LibraryType = d.Python.LibraryType
	}
	return lib
}

// fillSwift populates empty Swift-specific fields in lib from the provided default.
func fillSwift(lib *config.Library, d *config.Default) *config.Library {
	if lib.Swift == nil {
		lib.Swift = &config.SwiftPackage{}
	}
	lib.Swift.Dependencies = mergeSwiftDependencies(
		d.Swift.Dependencies,
		lib.Swift.Dependencies,
	)
	return lib
}

// mergeSwiftDependencies merges library dependencies with default dependencies,
// with library dependencies taking precedence for duplicates.
func mergeSwiftDependencies(defaults, lib []config.SwiftDependency) []config.SwiftDependency {
	seen := make(map[string]bool)
	var result []config.SwiftDependency
	for _, dep := range lib {
		seen[dep.Name] = true
		result = append(result, dep)
	}
	for _, dep := range defaults {
		if seen[dep.Name] {
			continue
		}
		result = append(result, dep)
	}
	return result
}

// mergeDartDependencies merges library dependencies with default dependencies.
// Duplicate dependencies in defaults will be ignored.
func mergeDartDependencies(libDeps, defaultDeps string) string {
	seen := make(map[string]bool)
	var deps []string
	for dep := range strings.SplitSeq(libDeps, ",") {
		dep = strings.TrimSpace(dep)
		if dep == "" {
			continue
		}
		seen[dep] = true
		deps = append(deps, dep)
	}
	for dep := range strings.SplitSeq(defaultDeps, ",") {
		dep = strings.TrimSpace(dep)
		if dep == "" || seen[dep] {
			continue
		}
		deps = append(deps, dep)
	}
	return strings.Join(deps, ",")
}

// mergePackageDependencies merges default and library package dependencies,
// with library dependencies taking precedence for duplicates.
func mergePackageDependencies(defaults, lib []*config.RustPackageDependency) []*config.RustPackageDependency {
	seen := make(map[string]bool)
	var result []*config.RustPackageDependency
	for _, dep := range lib {
		seen[dep.Name] = true
		result = append(result, dep)
	}
	for _, dep := range defaults {
		if seen[dep.Name] {
			continue
		}
		copied := *dep
		result = append(result, &copied)
	}
	return result
}

// isMixedLibrary reports whether the library is composed of both handwritten
// and librarian-generated code.
func isMixedLibrary(language string, lib *config.Library) bool {
	switch language {
	case config.LanguageRust:
		return rust.IsMixedLibrary(lib)
	case config.LanguageSwift:
		return swift.IsMixedLibrary(lib)
	case config.LanguageNodejs:
		return nodejs.IsMixedLibrary(lib)
	default:
		return false
	}
}

// libraryOutput returns the output path for a library. If the library has an
// explicit output path, it returns that. Otherwise, it computes the default
// output path based on the api path and default configuration.
func libraryOutput(language string, lib *config.Library, defaults *config.Default) string {
	if lib.Output != "" {
		return lib.Output
	}
	if isMixedLibrary(language, lib) {
		// Mixed or non-generated libraries require explicit output, so return empty if not set.
		return ""
	}
	apiPath := deriveAPIPath(language, lib.Name)
	if len(lib.APIs) > 0 && lib.APIs[0].Path != "" {
		apiPath = lib.APIs[0].Path
	}
	defaultOut := ""
	if defaults != nil {
		defaultOut = defaults.Output
	}
	return defaultOutput(language, lib.Name, apiPath, defaultOut)
}

// applyDefaults applies language-specific derivations and fills defaults.
func applyDefaults(language string, lib *config.Library, defaults *config.Default) (*config.Library, error) {
	lib.APIs = defaultAPIs(language, lib)
	if lib.Output == "" {
		if isMixedLibrary(language, lib) {
			return nil, fmt.Errorf("%s: %w", lib.Name, errNoExplicitOutput)
		}
		var apiPath string
		if len(lib.APIs) > 0 {
			apiPath = lib.APIs[0].Path
		}
		var defaultOut string
		if defaults != nil {
			defaultOut = defaults.Output
		}
		lib.Output = defaultOutput(language, lib.Name, apiPath, defaultOut)
	}
	return fillLibraryDefaults(language, fillDefaults(lib, defaults))
}

// defaultAPIs returns lib's APIs with default paths derived from the library
// name where applicable, without mutating lib.
func defaultAPIs(language string, lib *config.Library) []*config.API {
	if isMixedLibrary(language, lib) {
		return lib.APIs
	}
	if len(lib.APIs) == 0 {
		// Do not derive API path for some languages because the library name
		// doesn't contain all the required info.
		if canDeriveAPIPath(language) {
			return []*config.API{{Path: deriveAPIPath(language, lib.Name)}}
		}
		return nil
	}
	apis := make([]*config.API, len(lib.APIs))
	for i, api := range lib.APIs {
		copied := *api
		if copied.Path == "" {
			copied.Path = deriveAPIPath(language, lib.Name)
		}
		apis[i] = &copied
	}
	return apis
}

// canDeriveAPIPath reports whether the language's library name contains enough information to
// derive the API path.
func canDeriveAPIPath(language string) bool {
	switch language {
	case config.LanguageCpp, config.LanguageGo, config.LanguagePython, config.LanguageNodejs, config.LanguageJava, config.LanguagePhp, config.LanguageRuby:
		return false
	default:
		return true
	}
}

// mergeMaps merges key-values of src and dst maps.
// When a key in src is already present in dst, the value in dst will NOT be overwritten
// by the value associated with the key in src.
func mergeMaps(dst, src map[string]string) map[string]string {
	res := make(map[string]string)
	maps.Copy(res, src)
	if dst != nil {
		maps.Copy(res, dst)
	}
	return res
}

// fillLibraryDefaults populates language-specific default values for the library.
func fillLibraryDefaults(language string, lib *config.Library) (*config.Library, error) {
	switch language {
	case config.LanguageGo:
		return golang.Fill(lib)
	case config.LanguageJava:
		return java.Fill(lib)
	case config.LanguagePhp:
		return php.Fill(lib), nil
	case config.LanguagePython:
		return python.Fill(lib)
	case config.LanguageNodejs:
		return nodejs.Fill(lib), nil
	default:
		return lib, nil
	}
}

// FindLibrary returns a library with the given name from the config.
func FindLibrary(c *config.Config, name string) (*config.Library, error) {
	if c.Libraries == nil {
		return nil, fmt.Errorf("%w: %q", ErrLibraryNotFound, name)
	}
	for _, library := range c.Libraries {
		if library.Name == name {
			return library, nil
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrLibraryNotFound, name)
}

// resolvePreview returns a library where fields from lib.Preview override
// those in the base lib, if set. If lib.Preview is not set or lib itself is nil
// this returns nil.
func resolvePreview(lib *config.Library, language string) *config.Library {
	if lib == nil || lib.Preview == nil {
		return nil
	}
	res := *lib
	p := lib.Preview
	if p.Name != "" {
		res.Name = p.Name
	}
	if p.Version != "" {
		res.Version = p.Version
	}
	if p.APIs != nil {
		res.APIs = p.APIs
	}
	if p.CopyrightYear != "" {
		res.CopyrightYear = p.CopyrightYear
	}
	if p.Keep != nil {
		res.Keep = p.Keep
	}
	if p.Output != "" {
		res.Output = p.Output
	}
	if p.Roots != nil {
		res.Roots = p.Roots
	}
	if p.SkipGenerate {
		res.SkipGenerate = p.SkipGenerate
	}
	if p.SkipRelease {
		res.SkipRelease = p.SkipRelease
	}
	if p.SpecificationFormat != "" {
		res.SpecificationFormat = p.SpecificationFormat
	}
	switch language {
	case config.LanguageCpp:
		res.Cpp = mergeCpp(res.Cpp, p.Cpp)
	case config.LanguageDotnet:
		res.Dotnet = mergeDotnet(res.Dotnet, p.Dotnet)
	case config.LanguageDart:
		res.Dart = mergeDart(res.Dart, p.Dart)
	case config.LanguageGo:
		res.Go = mergeGo(res.Go, p.Go)
	case config.LanguageJava:
		res.Java = mergeJava(res.Java, p.Java)
	case config.LanguageNodejs:
		res.Nodejs = mergeNodejs(res.Nodejs, p.Nodejs)
	case config.LanguagePython:
		res.Python = mergePython(res.Python, p.Python)
	case config.LanguageRust:
		res.Rust = mergeRust(res.Rust, p.Rust)
	case config.LanguageRuby:
		res.Ruby = mergeRuby(res.Ruby, p.Ruby)
	case config.LanguageSwift:
		res.Swift = mergeSwift(res.Swift, p.Swift)
	}
	res.Preview = nil
	return &res
}

func mergeDotnet(dst, src *config.DotnetPackage) *config.DotnetPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.AdditionalServiceDescriptors != nil {
		res.AdditionalServiceDescriptors = src.AdditionalServiceDescriptors
	}
	res.Csproj = mergeDotnetCsproj(res.Csproj, src.Csproj)
	if src.Dependencies != nil {
		res.Dependencies = src.Dependencies
	}
	if src.Generator != "" {
		res.Generator = src.Generator
	}
	if src.PackageGroup != nil {
		res.PackageGroup = src.PackageGroup
	}
	if src.Postgeneration != nil {
		res.Postgeneration = src.Postgeneration
	}
	if src.Pregeneration != nil {
		res.Pregeneration = src.Pregeneration
	}
	return &res
}

func mergeDotnetCsproj(dst, src *config.DotnetCsproj) *config.DotnetCsproj {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	res.Snippets = mergeDotnetCsprojSnippets(res.Snippets, src.Snippets)
	res.IntegrationTests = mergeDotnetCsprojSnippets(res.IntegrationTests, src.IntegrationTests)
	return &res
}

func mergeDotnetCsprojSnippets(dst, src *config.DotnetCsprojSnippets) *config.DotnetCsprojSnippets {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.EmbeddedResources != nil {
		res.EmbeddedResources = src.EmbeddedResources
	}
	return &res
}

func mergeDart(dst, src *config.DartPackage) *config.DartPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.APIKeysEnvironmentVariables != "" {
		res.APIKeysEnvironmentVariables = src.APIKeysEnvironmentVariables
	}
	if src.Dependencies != "" {
		res.Dependencies = src.Dependencies
	}
	if src.DevDependencies != "" {
		res.DevDependencies = src.DevDependencies
	}
	if src.ExtraImports != "" {
		res.ExtraImports = src.ExtraImports
	}
	if src.IncludeList != nil {
		res.IncludeList = src.IncludeList
	}
	if src.IssueTrackerURL != "" {
		res.IssueTrackerURL = src.IssueTrackerURL
	}
	if src.LibraryPathOverride != "" {
		res.LibraryPathOverride = src.LibraryPathOverride
	}
	if src.NameOverride != "" {
		res.NameOverride = src.NameOverride
	}
	if src.Packages != nil {
		res.Packages = src.Packages
	}
	if src.PartFile != "" {
		res.PartFile = src.PartFile
	}
	if src.Prefixes != nil {
		res.Prefixes = src.Prefixes
	}
	if src.Protos != nil {
		res.Protos = src.Protos
	}
	if src.ReadmeAfterTitleText != "" {
		res.ReadmeAfterTitleText = src.ReadmeAfterTitleText
	}
	if src.ReadmeQuickstartText != "" {
		res.ReadmeQuickstartText = src.ReadmeQuickstartText
	}
	if src.RepositoryURL != "" {
		res.RepositoryURL = src.RepositoryURL
	}
	if src.SDKVersion != "" {
		res.SDKVersion = src.SDKVersion
	}
	if src.TitleOverride != "" {
		res.TitleOverride = src.TitleOverride
	}
	if src.Version != "" {
		res.Version = src.Version
	}
	return &res
}

func mergeGo(dst, src *config.GoModule) *config.GoModule {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.DeleteGenerationOutputPaths != nil {
		res.DeleteGenerationOutputPaths = src.DeleteGenerationOutputPaths
	}
	if src.ModulePathVersion != "" {
		res.ModulePathVersion = src.ModulePathVersion
	}
	if src.NestedModule != "" {
		res.NestedModule = src.NestedModule
	}
	return &res
}

func mergeJava(dst, src *config.JavaModule) *config.JavaModule {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.APIIDOverride != "" {
		res.APIIDOverride = src.APIIDOverride
	}
	if src.ArtifactID != "" {
		res.ArtifactID = src.ArtifactID
	}
	if src.APIDescriptionOverride != "" {
		res.APIDescriptionOverride = src.APIDescriptionOverride
	}
	if src.APIShortnameOverride != "" {
		res.APIShortnameOverride = src.APIShortnameOverride
	}
	if src.ClientDocumentationOverride != "" {
		res.ClientDocumentationOverride = src.ClientDocumentationOverride
	}
	if src.CodeownerTeam != "" {
		res.CodeownerTeam = src.CodeownerTeam
	}
	if src.ExcludedPOMs != nil {
		res.ExcludedPOMs = src.ExcludedPOMs
	}
	if src.GroupID != "" {
		res.GroupID = src.GroupID
	}
	if src.IssueTrackerOverride != "" {
		res.IssueTrackerOverride = src.IssueTrackerOverride
	}
	if src.ReleasedVersion != "" {
		res.ReleasedVersion = src.ReleasedVersion
	}
	if src.LibraryTypeOverride != "" {
		res.LibraryTypeOverride = src.LibraryTypeOverride
	}
	if src.NamePrettyOverride != "" {
		res.NamePrettyOverride = src.NamePrettyOverride
	}
	if src.ProductDocumentationOverride != "" {
		res.ProductDocumentationOverride = src.ProductDocumentationOverride
	}
	if src.RecommendedPackage != "" {
		res.RecommendedPackage = src.RecommendedPackage
	}
	if src.BillingNotRequired {
		res.BillingNotRequired = src.BillingNotRequired
	}
	if src.RestDocumentation != "" {
		res.RestDocumentation = src.RestDocumentation
	}
	if src.RpcDocumentation != "" {
		res.RpcDocumentation = src.RpcDocumentation
	}
	if src.TransportOverride != "" {
		res.TransportOverride = src.TransportOverride
	}
	if src.SkipPOMUpdates {
		res.SkipPOMUpdates = src.SkipPOMUpdates
	}
	if src.SkipAPIID {
		res.SkipAPIID = src.SkipAPIID
	}
	return &res
}

func mergeNodejs(dst, src *config.NodejsPackage) *config.NodejsPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.BundleConfig != "" {
		res.BundleConfig = src.BundleConfig
	}
	if src.Dependencies != nil {
		res.Dependencies = src.Dependencies
	}
	if src.AdditionalProtos != nil {
		res.AdditionalProtos = src.AdditionalProtos
	}
	if src.ESM {
		res.ESM = src.ESM
	}
	if src.ExtraProtocParameters != nil {
		res.ExtraProtocParameters = src.ExtraProtocParameters
	}
	if src.HandwrittenLayer {
		res.HandwrittenLayer = src.HandwrittenLayer
	}
	if src.MainService != "" {
		res.MainService = src.MainService
	}
	if src.PackageName != "" {
		res.PackageName = src.PackageName
	}
	if src.ClientDocumentationOverride != "" {
		res.ClientDocumentationOverride = src.ClientDocumentationOverride
	}
	if src.MetadataNameOverride != "" {
		res.MetadataNameOverride = src.MetadataNameOverride
	}
	if src.NamePrettyOverride != "" {
		res.NamePrettyOverride = src.NamePrettyOverride
	}
	return &res
}

func mergePython(dst, src *config.PythonPackage) *config.PythonPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.CommonGAPICPaths != nil {
		res.CommonGAPICPaths = src.CommonGAPICPaths
	}
	if src.AllowedNamespaces != nil {
		res.AllowedNamespaces = src.AllowedNamespaces
	}
	if src.LibraryType != "" {
		res.LibraryType = src.LibraryType
	}
	if src.OptArgsByAPI != nil {
		res.OptArgsByAPI = src.OptArgsByAPI
	}
	if src.ProtoOnlyAPIs != nil {
		res.ProtoOnlyAPIs = src.ProtoOnlyAPIs
	}
	if src.ClientDocumentationOverride != "" {
		res.ClientDocumentationOverride = src.ClientDocumentationOverride
	}
	if src.IssueTrackerOverride != "" {
		res.IssueTrackerOverride = src.IssueTrackerOverride
	}
	if src.MetadataNameOverride != "" {
		res.MetadataNameOverride = src.MetadataNameOverride
	}
	if src.DefaultVersion != "" {
		res.DefaultVersion = src.DefaultVersion
	}
	return &res
}

func mergeRust(dst, src *config.RustCrate) *config.RustCrate {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.PackageDependencies != nil {
		res.PackageDependencies = src.PackageDependencies
	}
	if src.DisabledRustdocWarnings != nil {
		res.DisabledRustdocWarnings = src.DisabledRustdocWarnings
	}
	if src.GenerateSetterSamples != "" {
		res.GenerateSetterSamples = src.GenerateSetterSamples
	}
	if src.GenerateRpcSamples != "" {
		res.GenerateRpcSamples = src.GenerateRpcSamples
	}
	if src.ResourceNameHeuristic != nil {
		res.ResourceNameHeuristic = src.ResourceNameHeuristic
	}
	if src.Modules != nil {
		res.Modules = src.Modules
	}
	if src.PerServiceFeatures {
		res.PerServiceFeatures = src.PerServiceFeatures
	}
	if src.ModulePath != "" {
		res.ModulePath = src.ModulePath
	}
	if src.TemplateOverride != "" {
		res.TemplateOverride = src.TemplateOverride
	}
	if src.PackageNameOverride != "" {
		res.PackageNameOverride = src.PackageNameOverride
	}
	if src.RootName != "" {
		res.RootName = src.RootName
	}
	if src.DefaultFeatures != nil {
		res.DefaultFeatures = src.DefaultFeatures
	}
	if src.IncludeList != nil {
		res.IncludeList = src.IncludeList
	}
	if src.IncludedIds != nil {
		res.IncludedIds = src.IncludedIds
	}
	if src.SkippedIds != nil {
		res.SkippedIds = src.SkippedIds
	}
	if src.DisabledClippyWarnings != nil {
		res.DisabledClippyWarnings = src.DisabledClippyWarnings
	}
	if src.HandwrittenSurface != "" {
		res.HandwrittenSurface = src.HandwrittenSurface
	}
	if src.ExtensibleBuilders != nil {
		res.ExtensibleBuilders = src.ExtensibleBuilders
	}
	if src.HasVeneer {
		res.HasVeneer = src.HasVeneer
	}
	if src.RoutingRequired {
		res.RoutingRequired = src.RoutingRequired
	}
	if src.IncludeGrpcOnlyMethods {
		res.IncludeGrpcOnlyMethods = src.IncludeGrpcOnlyMethods
	}
	if src.IncludeStreamingMethods {
		res.IncludeStreamingMethods = src.IncludeStreamingMethods
	}
	if len(src.AllowGrpcAnyFields) > 0 {
		res.AllowGrpcAnyFields = src.AllowGrpcAnyFields
	}
	if src.PostProcessProtos != "" {
		res.PostProcessProtos = src.PostProcessProtos
	}
	if src.DocumentationOverrides != nil {
		res.DocumentationOverrides = src.DocumentationOverrides
	}
	if src.PaginationOverrides != nil {
		res.PaginationOverrides = src.PaginationOverrides
	}
	if src.MessageModuleNameOverrides != nil {
		res.MessageModuleNameOverrides = src.MessageModuleNameOverrides
	}
	if src.NameOverrides != "" {
		res.NameOverrides = src.NameOverrides
	}
	res.Discovery = mergeCommonDiscovery(res.Discovery, src.Discovery)
	if src.QuickstartServiceOverride != "" {
		res.QuickstartServiceOverride = src.QuickstartServiceOverride
	}
	if src.InternalModules != nil {
		res.InternalModules = src.InternalModules
	}
	return &res
}

func mergeCommonDiscovery(dst, src *config.CommonDiscovery) *config.CommonDiscovery {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.OperationID != "" {
		res.OperationID = src.OperationID
	}
	if src.Pollers != nil {
		res.Pollers = src.Pollers
	}
	return &res
}

func mergeRuby(dst, src *config.RubyPackage) *config.RubyPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.DeleteGenerationOutputPaths != nil {
		res.DeleteGenerationOutputPaths = src.DeleteGenerationOutputPaths
	}
	if src.ToysTasks != nil {
		res.ToysTasks = src.ToysTasks
	}
	if src.WrapperOf != nil {
		res.WrapperOf = src.WrapperOf
	}
	return &res
}

func mergeSwift(dst, src *config.SwiftPackage) *config.SwiftPackage {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.Dependencies != nil {
		res.Dependencies = src.Dependencies
	}
	if src.DefaultVersion != "" {
		res.DefaultVersion = src.DefaultVersion
	}
	if src.IncludeList != nil {
		res.IncludeList = src.IncludeList
	}
	if src.Modules != nil {
		res.Modules = src.Modules
	}
	if src.PerServiceTraits {
		res.PerServiceTraits = src.PerServiceTraits
	}
	if src.DefaultTraits != nil {
		res.DefaultTraits = src.DefaultTraits
	}
	if src.QuickstartServiceOverride != "" {
		res.QuickstartServiceOverride = src.QuickstartServiceOverride
	}
	if src.IdempotencyHook != "" {
		res.IdempotencyHook = src.IdempotencyHook
	}
	res.Discovery = mergeCommonDiscovery(res.Discovery, src.Discovery)
	return &res
}

func mergeCpp(dst, src *config.CppLibrary) *config.CppLibrary {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.ClangFormatConfig != "" {
		res.ClangFormatConfig = src.ClangFormatConfig
	}
	if src.LocalProtoPath != "" {
		res.LocalProtoPath = src.LocalProtoPath
	}
	if src.NamespaceRoot != "" {
		res.NamespaceRoot = src.NamespaceRoot
	}
	if src.OmitDocDir {
		res.OmitDocDir = src.OmitDocDir
	}
	if src.OmitInstallDirectories {
		res.OmitInstallDirectories = src.OmitInstallDirectories
	}
	if src.OmitMocksInstallDirectory {
		res.OmitMocksInstallDirectory = src.OmitMocksInstallDirectory
	}
	if src.GenerateScaffold != nil {
		res.GenerateScaffold = src.GenerateScaffold
	}
	if src.BazelDeps != nil {
		res.BazelDeps = src.BazelDeps
	}
	if src.AdditionalBazelDeps != nil {
		res.AdditionalBazelDeps = src.AdditionalBazelDeps
	}
	if src.CrossLibDeps != nil {
		res.CrossLibDeps = src.CrossLibDeps
	}
	if src.ClassCommentSubstitutions != nil {
		res.ClassCommentSubstitutions = src.ClassCommentSubstitutions
	}
	if src.MethodCommentSubstitutions != nil {
		res.MethodCommentSubstitutions = src.MethodCommentSubstitutions
	}
	if src.ParameterCommentSubstitutions != nil {
		res.ParameterCommentSubstitutions = src.ParameterCommentSubstitutions
	}
	if src.Acronyms != nil {
		res.Acronyms = src.Acronyms
	}
	if src.HTTPOperationServices != nil {
		res.HTTPOperationServices = src.HTTPOperationServices
	}
	if src.PaginationOverrides != nil {
		res.PaginationOverrides = src.PaginationOverrides
	}
	if src.Services != nil {
		baseByProto := make(map[string][]*config.CppService, len(dst.Services))
		for _, svc := range dst.Services {
			if svc != nil && svc.ServiceProtoPath != "" {
				baseByProto[svc.ServiceProtoPath] = append(baseByProto[svc.ServiceProtoPath], svc)
			}
		}
		merged := make([]*config.CppService, len(src.Services))
		for i, svc := range src.Services {
			if svc == nil {
				continue
			}
			var base *config.CppService
			if queue := baseByProto[svc.ServiceProtoPath]; len(queue) > 0 {
				matchIdx := 0
				if svc.ProductPath != "" {
					for idx, candidate := range queue {
						if candidate.ProductPath == svc.ProductPath {
							matchIdx = idx
							break
						}
					}
				}
				base = queue[matchIdx]
				baseByProto[svc.ServiceProtoPath] = slices.Delete(queue, matchIdx, matchIdx+1)
			}
			merged[i] = mergeCppService(base, svc)
		}
		res.Services = merged
	}
	return &res
}

func mergeCppService(dst, src *config.CppService) *config.CppService {
	if src == nil {
		return dst
	}
	if dst == nil {
		return src
	}
	res := *dst
	if src.ServiceProtoPath != "" {
		res.ServiceProtoPath = src.ServiceProtoPath
	}
	if src.ProductPath != "" {
		res.ProductPath = src.ProductPath
	}
	if src.CopyrightYear != "" {
		res.CopyrightYear = src.CopyrightYear
	}
	if src.AdditionalProtoFiles != nil {
		res.AdditionalProtoFiles = src.AdditionalProtoFiles
	}
	if src.OmittedServices != nil {
		res.OmittedServices = src.OmittedServices
	}
	if src.OmittedRPCs != nil {
		res.OmittedRPCs = src.OmittedRPCs
	}
	if src.GenAsyncRPCs != nil {
		res.GenAsyncRPCs = src.GenAsyncRPCs
	}
	if src.RetryableStatusCodes != nil {
		res.RetryableStatusCodes = src.RetryableStatusCodes
	}
	if src.OmitClient {
		res.OmitClient = src.OmitClient
	}
	if src.OmitConnection {
		res.OmitConnection = src.OmitConnection
	}
	if src.OmitStubFactory {
		res.OmitStubFactory = src.OmitStubFactory
	}
	if src.OmitRetryTraits {
		res.OmitRetryTraits = src.OmitRetryTraits
	}
	if src.OmitStreamingUpdater {
		res.OmitStreamingUpdater = src.OmitStreamingUpdater
	}
	if src.OmitRepoMetadata {
		res.OmitRepoMetadata = src.OmitRepoMetadata
	}
	if src.GenerateRoundRobinDecorator {
		res.GenerateRoundRobinDecorator = src.GenerateRoundRobinDecorator
	}
	if src.GenerateRestTransport {
		res.GenerateRestTransport = src.GenerateRestTransport
	}
	if src.GenerateGrpcTransport != nil {
		res.GenerateGrpcTransport = src.GenerateGrpcTransport
	}
	if src.Experimental {
		res.Experimental = src.Experimental
	}
	if src.ExperimentalOperationContext {
		res.ExperimentalOperationContext = src.ExperimentalOperationContext
	}
	if src.PreserveProtoFieldNamesInJSON {
		res.PreserveProtoFieldNamesInJSON = src.PreserveProtoFieldNamesInJSON
	}
	if src.ProtoFileSource != "" {
		res.ProtoFileSource = src.ProtoFileSource
	}
	if src.EndpointLocationStyle != "" {
		res.EndpointLocationStyle = src.EndpointLocationStyle
	}
	if src.ServiceEndpointEnvVar != "" {
		res.ServiceEndpointEnvVar = src.ServiceEndpointEnvVar
	}
	if src.EmulatorEndpointEnvVar != "" {
		res.EmulatorEndpointEnvVar = src.EmulatorEndpointEnvVar
	}
	if src.ServiceConfigYAML != "" {
		res.ServiceConfigYAML = src.ServiceConfigYAML
	}
	if src.ServiceNameMapping != nil {
		res.ServiceNameMapping = src.ServiceNameMapping
	}
	if src.ServiceNameToComment != nil {
		res.ServiceNameToComment = src.ServiceNameToComment
	}
	if src.IdempotencyOverrides != nil {
		res.IdempotencyOverrides = src.IdempotencyOverrides
	}
	if src.BespokeMethods != nil {
		res.BespokeMethods = src.BespokeMethods
	}
	if src.DisableOpenTelemetryTracing {
		res.DisableOpenTelemetryTracing = src.DisableOpenTelemetryTracing
	}
	if src.MergeOptionsFn != "" {
		res.MergeOptionsFn = src.MergeOptionsFn
	}
	if src.MergeOptionsHeader != "" {
		res.MergeOptionsHeader = src.MergeOptionsHeader
	}
	if src.ClassCommentSubstitutions != nil {
		res.ClassCommentSubstitutions = src.ClassCommentSubstitutions
	}
	if src.MethodCommentSubstitutions != nil {
		res.MethodCommentSubstitutions = src.MethodCommentSubstitutions
	}
	if src.ParameterCommentSubstitutions != nil {
		res.ParameterCommentSubstitutions = src.ParameterCommentSubstitutions
	}
	if src.Acronyms != nil {
		res.Acronyms = src.Acronyms
	}
	if src.HTTPOperationServices != nil {
		res.HTTPOperationServices = src.HTTPOperationServices
	}
	if src.PaginationOverrides != nil {
		res.PaginationOverrides = src.PaginationOverrides
	}
	return &res
}
