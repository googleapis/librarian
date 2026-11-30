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

package config

import (
	"github.com/googleapis/librarian/internal/yaml"
)

const (
	// LanguageUnknown represents an unsupported or unspecified language.
	LanguageUnknown = "unknown"
	// LanguageAll is the identifier for all languages.
	LanguageAll = "all"
	// LanguageCsharp is the language identifier for C#.
	LanguageCsharp = "csharp"
	// LanguageDart is the language identifier for Dart.
	LanguageDart = "dart"
	// LanguageDotnet is the language identifier for .NET.
	LanguageDotnet = "dotnet"
	// LanguageFake is the language identifier for Fakes.
	LanguageFake = "fake"
	// LanguageGo is the language identifier for Go.
	LanguageGo = "go"
	// LanguageJava is the language identifier for Java.
	LanguageJava = "java"
	// LanguageNodejs is the language identifier for Node.js.
	LanguageNodejs = "nodejs"
	// LanguagePhp is the language identifier for PHP.
	LanguagePhp = "php"
	// LanguagePython is the language identifier for Python.
	LanguagePython = "python"
	// LanguageRuby is the language identifier for Ruby.
	LanguageRuby = "ruby"
	// LanguageRust is the language identifier for Rust.
	LanguageRust = "rust"
	// LanguageSwift is the language identifier for Swift.
	LanguageSwift = "swift"
)

// GoInternalCopy describes a private copy of an API's messages generated
// into an internal Go package.
type GoInternalCopy struct {
	// ImportPath is the Go import path of the copy, relative to
	// cloud.google.com/go, in canonical form and inside the library's own
	// module. It must contain an "internal" path element so that the copy
	// cannot be imported by users of the library, and must not overlap the
	// directory of another copy or of a generated client. Existing symlinks
	// below the library output directory are rejected before generation.
	ImportPath string `yaml:"import_path"`
	// Plugin is the required additional protoc plugin, without the
	// "protoc-gen-" prefix, for example "go-vtproto". The binary is looked
	// up in the Go tool bin directory, then on the PATH. Declare its Go
	// module under tools.go. The name must contain only letters, digits,
	// "-", or "_".
	Plugin string `yaml:"plugin"`
	// PluginOptions are passed as `--<plugin>_opt` values. The plugin must
	// write its output next to protoc-gen-go's, under the Go import path.
	// Layout options `paths=`, `module=`, and `M<file>=` import mappings are
	// rejected, including in comma-separated parameter lists.
	PluginOptions []string `yaml:"plugin_options,omitempty"`
	// ProtoPackage is the proto package of the copy. It must be a valid
	// proto package name that differs from the proto package of the API and
	// of every other copy.
	ProtoPackage string `yaml:"proto_package"`
}

// GoModule represents the Go-specific configuration for a library.
type GoModule struct {
	// DeleteGenerationOutputPaths is a list of paths to delete before generation.
	DeleteGenerationOutputPaths []string `yaml:"delete_generation_output_paths,omitempty"`
	// ModulePathVersion is the version of the Go module path.
	ModulePathVersion string `yaml:"module_path_version,omitempty"`
	// NestedModule is the name of a nested module directory.
	NestedModule string `yaml:"nested_module,omitempty"`
}

// GoAPI represents configuration for a single API within a Go module.
type GoAPI struct {
	// ClientPackage is the package name of the generated client.
	ClientPackage string `yaml:"client_package,omitempty"`
	// DIREGAPIC indicates whether generation uses DIREGAPIC (Discovery REST GAPICs).
	// This is typically false. Used for the GCE (compute) client.
	DIREGAPIC bool `yaml:"diregapic,omitempty"`
	// DisabledGeneratorFeatures provides a mechanism for disabling generator features
	// at the API level.
	// These features will be disabled if both specified in EnabledGeneratorFeatures and
	// DisabledGeneratorFeatures.
	DisabledGeneratorFeatures []string `yaml:"disabled_generator_features,omitempty"`
	// EnabledGeneratorFeatures provides a mechanism for enabling generator features
	// at the API level.
	EnabledGeneratorFeatures []string `yaml:"enabled_generator_features,omitempty"`
	// ImportPath is the Go import path for the API.
	ImportPath string `yaml:"import_path,omitempty"`
	// InternalCopies lists private copies of the API's messages to generate
	// into internal Go packages, so that an additional protoc plugin can run
	// on each copy without its output becoming part of the public API surface.
	// Each copy is generated from the proto files in the API directory,
	// without services, under a renamed proto package so that it can be
	// linked beside the public package. Copies require the open protobuf API
	// level. A copy directory holds generated code only and is removed
	// entirely before regeneration, so handwritten code must live outside it.
	InternalCopies []*GoInternalCopy `yaml:"internal_copies,omitempty"`
	// NestedProtos is a list of nested proto files.
	NestedProtos []string `yaml:"nested_protos,omitempty"`
	// NoMetadata indicates whether to skip generating gapic_metadata.json.
	// This is typically false.
	NoMetadata bool `yaml:"no_metadata,omitempty"`
	// NoSnippets indicates whether to skip generating snippets.
	// This is typically false.
	NoSnippets bool `yaml:"no_snippets,omitempty"`
	// ProtoAPILevel allows direct control of protobuf plugin's code generation
	// level. Values allowed are API_OPEN, API_HYBRID, and API_OPAQUE.
	// The default is unset, which relies on proto file annotations.
	// More info: https://protobuf.dev/reference/go/opaque-migration/
	ProtoAPILevel string `yaml:"proto_api_level,omitempty"`
	// ProtoOnly determines whether to generate a Proto-only client.
	// A proto-only client does not define a service in the proto files.
	ProtoOnly bool `yaml:"proto_only,omitempty"`
	// ProtoPackage is the proto package name.
	ProtoPackage string `yaml:"proto_package,omitempty"`
}

// RustDefault contains Rust-specific default configuration.
type RustDefault struct {
	// PackageDependencies is a list of default package dependencies. These
	// are inherited by all libraries. If a library defines its own
	// package_dependencies, the library-specific ones take precedence over
	// these defaults for dependencies with the same name.
	PackageDependencies []*RustPackageDependency `yaml:"package_dependencies,omitempty"`

	// DisabledRustdocWarnings is a list of rustdoc warnings to disable.
	DisabledRustdocWarnings []string `yaml:"disabled_rustdoc_warnings,omitempty"`

	// GenerateSetterSamples indicates whether to generate setter samples.
	GenerateSetterSamples string `yaml:"generate_setter_samples,omitempty"`

	// GenerateRpcSamples indicates whether to generate RPC samples.
	GenerateRpcSamples string `yaml:"generate_rpc_samples,omitempty"`

	// ResourceNameHeuristic indicates whether to apply heuristics to identify and generate resource names.
	ResourceNameHeuristic *bool `yaml:"resource_name_heuristic,omitempty"`

	// AllowGrpcAnyFields is a list of protobuf field IDs with google.protobuf.Any
	// permitted in gRPC/streaming RPCs (their fields will be dropped in prost conversion).
	AllowGrpcAnyFields []string `yaml:"allow_grpc_any_fields,omitempty"`

	// GrpcClient is the Rust type used for the inner gRPC client in generated transports.
	// Defaults to "gaxi::grpc::Client".
	GrpcClient string `yaml:"grpc_client,omitempty"`

	// DefaultTransport specifies the default transport protocol for unary methods ("grpc" or "http").
	// Defaults to "http".
	DefaultTransport string `yaml:"default_transport,omitempty"`
}

// RustModule defines a generation target within a veneer crate.
// Each module specifies what proto source to use, which template to apply,
// and where to output the generated code.
type RustModule struct {
	// GrpcClient is the Rust type used for the inner gRPC client in generated transports.
	// This overrides the crate-level setting. Defaults to "gaxi::grpc::Client".
	GrpcClient string `yaml:"grpc_client,omitempty"`

	// DisabledRustdocWarnings specifies rustdoc lints to disable. An empty slice explicitly enables all warnings.
	DisabledRustdocWarnings yaml.StringSlice `yaml:"disabled_rustdoc_warnings,omitempty"`

	// DefaultTransport specifies the default transport protocol for unary methods ("grpc" or "http").
	// This overrides the crate-level setting.
	DefaultTransport string `yaml:"default_transport,omitempty"`

	// DocumentationOverrides contains overrides for element documentation.
	DocumentationOverrides []RustDocumentationOverride `yaml:"documentation_overrides,omitempty"`

	// GenerateSetterSamples indicates whether to generate setter samples.
	GenerateSetterSamples string `yaml:"generate_setter_samples,omitempty"`

	// GenerateRpcSamples indicates whether to generate RPC samples.
	GenerateRpcSamples string `yaml:"generate_rpc_samples,omitempty"`

	// HasVeneer indicates whether this module has a handwritten wrapper.
	HasVeneer bool `yaml:"has_veneer,omitempty"`

	// IncludedIds is a list of proto IDs to include in generation.
	IncludedIds []string `yaml:"included_ids,omitempty"`

	// IncludeGrpcOnlyMethods indicates whether to include gRPC-only methods.
	IncludeGrpcOnlyMethods bool `yaml:"include_grpc_only_methods,omitempty"`

	// IdempotencyHook configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch.
	IdempotencyHook string `yaml:"idempotency_hook,omitempty"`

	// IncludeList is a list of proto files to include (e.g., "date.proto", "expr.proto").
	IncludeList yaml.StringSlice `yaml:"include_list,omitempty"`

	// IncludeStreamingMethods indicates whether to include gRPC streaming
	// methods.
	IncludeStreamingMethods bool `yaml:"include_streaming_methods,omitempty"`

	// HandwrittenSurface indicates whether the module or specific services have a handwritten surface.
	// Accepts "true" for all services, or a comma-separated list of service IDs.
	HandwrittenSurface string `yaml:"handwritten_surface,omitempty"`

	// InternalBuilders indicates whether generated builders should be internal to the crate.
	InternalBuilders bool `yaml:"internal_builders,omitempty"`

	// ExtensibleBuilders is a list of method IDs whose generated request builders expose pub(crate) internals.
	ExtensibleBuilders []string `yaml:"extensible_builders,omitempty"`

	// RedactedDebugFields lists fully qualified proto field or oneof IDs starting
	// with "." (like ".google.example.v1.Message.field") to redact in generated
	// Debug implementations. Entries merge with crate-level redacted_debug_fields.
	RedactedDebugFields []string `yaml:"redacted_debug_fields,omitempty"`

	// TracingTarget sets the target attribute on #[tracing::instrument] spans in
	// generated tracing stubs to a Rust path like "my_crate::tracing". It
	// overrides the crate-level setting.
	TracingTarget string `yaml:"tracing_target,omitempty"`

	// ModulePath is the Rust module path for converters
	// (e.g., "crate::generated::gapic::model").
	ModulePath string `yaml:"module_path,omitempty"`

	ModuleRoots map[string]string `yaml:"module_roots,omitempty"`

	// MessageModuleNameOverrides contains codec-level overrides for message module names in model.rs.
	MessageModuleNameOverrides map[string]string `yaml:"message_module_name_overrides,omitempty"`

	// NameOverrides contains codec-level overrides for type and service names.
	NameOverrides string `yaml:"name_overrides,omitempty"`

	// Output is the directory where generated code is written
	// (e.g., "src/storage/src/generated/gapic").
	Output string `yaml:"output"`

	// PostProcessProtos contains code to post-process generated protos.
	PostProcessProtos string `yaml:"post_process_protos,omitempty"`

	// ResourceNameHeuristic indicates whether to apply heuristics to identify and generate resource names.
	// This overrides the crate-level setting.
	ResourceNameHeuristic *bool `yaml:"resource_name_heuristic,omitempty"`

	// RootName is the key for the root directory in the source map.
	// It overrides the default root, googleapis, used by the rust+prost generator.
	RootName string `yaml:"root_name,omitempty"`

	// RoutingRequired indicates whether routing is required.
	RoutingRequired bool `yaml:"routing_required,omitempty"`

	// ServiceConfig is the path to the service config file.
	ServiceConfig string `yaml:"service_config,omitempty"`

	// SkippedIds is a list of proto IDs to skip in generation.
	SkippedIds []string `yaml:"skipped_ids,omitempty"`

	// SpecificationFormat overrides the library-level specification format.
	SpecificationFormat string `yaml:"specification_format,omitempty"`

	// APIPath is the proto path to generate from (e.g., "google/storage/v2").
	APIPath string `yaml:"api_path"`

	// Template specifies which generator template to use.
	// Valid values: "grpc-client", "http-client", "prost", "convert-prost", "mod", "storage".
	Template string `yaml:"template"`
}

// RustCrate contains Rust-specific library configuration. It inherits from
// RustDefault, allowing library-specific overrides of global settings.
type RustCrate struct {
	RustDefault `yaml:",inline"`

	// Modules specifies generation targets for veneer crates. Each module
	// defines a source proto path, output location, and template to use.
	Modules []*RustModule `yaml:"modules,omitempty"`

	// PerServiceFeatures enables per-service feature flags.
	PerServiceFeatures bool `yaml:"per_service_features,omitempty"`

	// ModulePath is the module path for the crate.
	ModulePath string `yaml:"module_path,omitempty"`

	// TemplateOverride overrides the default template.
	TemplateOverride string `yaml:"template_override,omitempty"`

	// PackageNameOverride overrides the package name.
	PackageNameOverride string `yaml:"package_name_override,omitempty"`

	// RootName is the root name for the crate.
	RootName string `yaml:"root_name,omitempty"`

	// DefaultFeatures is a list of default features to enable.
	DefaultFeatures []string `yaml:"default_features,omitempty"`

	// IncludeList is a list of proto files to include (e.g., "date.proto", "expr.proto").
	IncludeList []string `yaml:"include_list,omitempty"`

	// IncludedIds is a list of IDs to include.
	IncludedIds []string `yaml:"included_ids,omitempty"`

	// SkippedIds is a list of IDs to skip.
	SkippedIds []string `yaml:"skipped_ids,omitempty"`

	// DisabledClippyWarnings is a list of clippy warnings to disable.
	DisabledClippyWarnings []string `yaml:"disabled_clippy_warnings,omitempty"`

	// HandwrittenSurface indicates whether the crate or specific services have a handwritten surface.
	// Accepts "true" for all services, or a comma-separated list of service IDs.
	HandwrittenSurface string `yaml:"handwritten_surface,omitempty"`

	// ExtensibleBuilders is a list of method IDs whose generated request builders expose pub(crate) internals.
	ExtensibleBuilders []string `yaml:"extensible_builders,omitempty"`

	// RedactedDebugFields lists fully qualified proto field or oneof IDs starting
	// with "." (like ".google.example.v1.Message.field") to redact in generated
	// Debug implementations. For veneers, entries merge with module-level
	// redacted_debug_fields.
	RedactedDebugFields []string `yaml:"redacted_debug_fields,omitempty"`

	// TracingTarget sets the target attribute on #[tracing::instrument] spans in
	// generated tracing stubs to a Rust path like "my_crate::tracing".
	// Module-level tracing_target overrides this setting.
	TracingTarget string `yaml:"tracing_target,omitempty"`

	// HasVeneer indicates whether the crate has a veneer.
	HasVeneer bool `yaml:"has_veneer,omitempty"`

	// RoutingRequired indicates whether routing is required.
	RoutingRequired bool `yaml:"routing_required,omitempty"`

	// IncludeGrpcOnlyMethods indicates whether to include gRPC-only methods.
	IncludeGrpcOnlyMethods bool `yaml:"include_grpc_only_methods,omitempty"`

	// IdempotencyHook configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch.
	IdempotencyHook string `yaml:"idempotency_hook,omitempty"`

	// IncludeStreamingMethods indicates whether to include gRPC streaming
	// methods.
	IncludeStreamingMethods bool `yaml:"include_streaming_methods,omitempty"`

	// PostProcessProtos indicates whether to post-process protos.
	PostProcessProtos string `yaml:"post_process_protos,omitempty"`

	// DocumentationOverrides contains overrides for element documentation.
	DocumentationOverrides []RustDocumentationOverride `yaml:"documentation_overrides,omitempty"`

	// PaginationOverrides contains overrides for pagination configuration.
	PaginationOverrides []RustPaginationOverride `yaml:"pagination_overrides,omitempty"`

	// MessageModuleNameOverrides contains codec-level overrides for message module names in model.rs.
	MessageModuleNameOverrides map[string]string `yaml:"message_module_name_overrides,omitempty"`

	// NameOverrides contains codec-level overrides for type and service names.
	NameOverrides string `yaml:"name_overrides,omitempty"`

	// Discovery contains discovery-specific configuration for LRO polling.
	Discovery *RustDiscovery `yaml:"discovery,omitempty"`

	// QuickstartServiceOverride overrides the default heuristically selected service for the package-level quickstart.
	QuickstartServiceOverride string `yaml:"quickstart_service_override,omitempty"`

	// InternalModules is a list of kept extra modules that should have pub(crate) visibility instead of pub.
	InternalModules []string `yaml:"internal_modules,omitempty"`
}

// RustPackageDependency represents a package dependency configuration.
type RustPackageDependency struct {
	// Name is the dependency name. It is listed first so it appears at the top
	// of each dependency entry in YAML.
	Name string `yaml:"name"`

	// Ignore prevents this package from being mapped to an external crate.
	// When true, references to this package stay as `crate::` instead of being
	// mapped to the external crate name. This is used for self-referencing
	// packages like location and longrunning.
	Ignore bool `yaml:"ignore,omitempty"`

	// Package is the package name.
	Package string `yaml:"package"`

	// Source is the dependency source.
	Source string `yaml:"source,omitempty"`

	// Feature is the feature name for the dependency.
	Feature string `yaml:"feature,omitempty"`

	// ForceUsed forces the dependency to be used even if not referenced.
	ForceUsed bool `yaml:"force_used,omitempty"`

	// UsedIf specifies a condition for when the dependency is used.
	UsedIf string `yaml:"used_if,omitempty"`
}

// RustDocumentationOverride represents a documentation override for a specific element.
type RustDocumentationOverride struct {
	// ID is the fully qualified element ID (e.g., .google.cloud.dialogflow.v2.Message.field).
	ID string `yaml:"id"`

	// Match is the text to match in the documentation.
	Match string `yaml:"match"`

	// Replace is the replacement text.
	Replace string `yaml:"replace"`
}

// RustPaginationOverride represents a pagination override for a specific method.
type RustPaginationOverride struct {
	// ID is the fully qualified method ID (e.g., .google.cloud.sql.v1.Service.Method).
	ID string `yaml:"id"`

	// ItemField is the name of the field used for items.
	ItemField string `yaml:"item_field"`
}

// RustDiscovery contains discovery-specific configuration for LRO polling.
type RustDiscovery = CommonDiscovery

// RustPoller defines how to find a suitable poller RPC for discovery APIs.
type RustPoller = CommonPoller

// PythonPackage contains Python-specific library configuration. It inherits
// from PythonDefault, allowing library-specific overrides of global settings.
type PythonPackage struct {
	PythonDefault `yaml:",inline"`

	// OptArgsByAPI contains additional options passed to the generator.
	// In each entry, the key is the API path and the value is the list of
	// options to pass when generating that API.
	// Example: {"google/cloud/secrets/v1beta": ["python-gapic-name=secretmanager"]}
	OptArgsByAPI map[string][]string `yaml:"opt_args_by_api,omitempty"`

	// ProtoOnlyAPIs contains the list of API paths which are proto-only, so
	// should use regular protoc Python generation instead of GAPIC.
	ProtoOnlyAPIs []string `yaml:"proto_only_apis,omitempty"`

	// ClientDocumentationOverride allows the client_documentation field in
	// .repo-metadata.json to be overridden from the default that's inferred.
	// TODO(https://github.com/googleapis/librarian/issues/4175): reduce uses
	// of this field to only cases where it's really needed.
	ClientDocumentationOverride string `yaml:"client_documentation_override,omitempty"`

	// IssueTrackerOverride allows the issue_tracker field in
	// .repo-metadata.json to be overridden, to reduce diffs while migrating.
	// TODO(https://github.com/googleapis/librarian/issues/4175): remove this
	// field.
	IssueTrackerOverride string `yaml:"issue_tracker_override,omitempty"`

	// MetadataNameOverride allows the name in .repo-metadata.json (which is
	// also used as part of the client documentation URI) to be overridden. By
	// default, it's the package name, but older packages use the API short name
	// instead.
	MetadataNameOverride string `yaml:"metadata_name_override,omitempty"`

	// DefaultVersion is the default version of the API to use. When omitted,
	// the version in the first API path is used.
	DefaultVersion string `yaml:"default_version,omitempty"`
}

// PythonDefault contains Python-specific default configuration.
type PythonDefault struct {
	// AllowedNamespaces contains the list of allowed GAPIC namespaces.
	// If empty, all namespaces are allowed.
	AllowedNamespaces []string `yaml:"allowed_namespaces,omitempty"`

	// CommonGAPICPaths contains paths which are generated for any package
	// containing a GAPIC API. These are relative to the package's output
	// directory, and the string "{neutral-source}" is replaced with the path
	// to the version-neutral source code (e.g. "google/cloud/run"). If a
	// library defines its own common_gapic_paths, they will be appended to
	// the defaults.
	CommonGAPICPaths []string `yaml:"common_gapic_paths,omitempty"`

	// LibraryType is the type to emit in .repo-metadata.json.
	LibraryType string `yaml:"library_type,omitempty"`
}

// DartPackage contains Dart-specific library configuration.
type DartPackage struct {
	// APIKeysEnvironmentVariables is a comma-separated list of environment variable names
	// that can contain API keys (e.g., "GOOGLE_API_KEY,GEMINI_API_KEY").
	APIKeysEnvironmentVariables string `yaml:"api_keys_environment_variables,omitempty"`

	// Dependencies is a comma-separated list of dependencies.
	Dependencies string `yaml:"dependencies,omitempty"`

	// DevDependencies is a comma-separated list of development dependencies.
	DevDependencies string `yaml:"dev_dependencies,omitempty"`

	// ExtraImports is additional imports to include in the generated library.
	ExtraImports string `yaml:"extra_imports,omitempty"`

	// IncludeList is a list of proto files to include (e.g., "date.proto", "expr.proto").
	IncludeList []string `yaml:"include_list,omitempty"`

	// IssueTrackerURL is the URL for the issue tracker.
	IssueTrackerURL string `yaml:"issue_tracker_url,omitempty"`

	// LibraryPathOverride overrides the library path.
	LibraryPathOverride string `yaml:"library_path_override,omitempty"`

	// NameOverride overrides the package name
	NameOverride string `yaml:"name_override,omitempty"`

	// Packages maps Dart package names to version constraints.
	// Keys are in the format "package:googleapis_auth" and values are version strings like "^2.0.0".
	// These are merged with default settings, with library settings taking precedence.
	Packages map[string]string `yaml:"packages,omitempty"`

	// PartFile is the path to a part file to include in the generated library.
	PartFile string `yaml:"part_file,omitempty"`

	// Prefixes maps protobuf package names to Dart import prefixes.
	// Keys are in the format "prefix:google.protobuf" and values are the prefix names.
	// These are merged with default settings, with library settings taking precedence.
	Prefixes map[string]string `yaml:"prefixes,omitempty"`

	// Protos maps protobuf package names to Dart import paths.
	// Keys are in the format "proto:google.api" and values are import paths like "package:google_cloud_api/api.dart".
	// These are merged with default settings, with library settings taking precedence.
	Protos map[string]string `yaml:"protos,omitempty"`

	// ReadmeAfterTitleText is text to insert in the README after the title.
	ReadmeAfterTitleText string `yaml:"readme_after_title_text,omitempty"`

	// ReadmeQuickstartText is text to use for the quickstart section in the README.
	ReadmeQuickstartText string `yaml:"readme_quickstart_text,omitempty"`

	// RepositoryURL is the URL to the repository for this package.
	RepositoryURL string `yaml:"repository_url,omitempty"`

	// SDKVersion is the Dart SDK version constraint for the package
	// (e.g., "^3.9.0" or ">=3.9.0 <5.0.0").
	// This must be set in the default configuration.
	SDKVersion string `yaml:"sdk_version,omitempty"`

	// SkippedIds is a list of proto IDs to skip in generation.
	SkippedIds []string `yaml:"skipped_ids,omitempty"`

	// SupportsSSE indicates whether the target API supports Server-Sent Events (SSE) for methods
	// where `ServerSideStreaming` is `true`.
	SupportsSSE bool `yaml:"supports_sse,omitempty"`

	// TitleOverride overrides the API title.
	TitleOverride string `yaml:"title_override,omitempty"`

	// Version is the version of the dart package.
	Version string `yaml:"version,omitempty"`
}

// JavaDefault contains Java-specific default configuration.
type JavaDefault struct {
	// CustomGroupIDs maps API path prefixes (e.g., "google/shopping") to their
	// corresponding Maven Group IDs (e.g., "com.google.shopping").
	// Use this to override the default "com.google.cloud" Group ID for specific API
	// paths (e.g., maps, ads, shopping).
	CustomGroupIDs map[string]string `yaml:"custom_group_ids,omitempty"`
	// LibrariesBOMVersion is the version of the libraries-bom to use for Java.
	// This must be set in the default configuration.
	LibrariesBOMVersion string `yaml:"libraries_bom_version,omitempty"`
	// MinJavaVersion is the minimum Java version required, used only in README generation.
	// Defaults to 8 if unspecified.
	MinJavaVersion int `yaml:"min_java_version,omitempty"`
}

// JavaModule contains Java-specific library configuration.
// TODO(https://github.com/googleapis/librarian/issues/4130):
// add fill defaults for fields with default.
type JavaModule struct {
	// AlternateHeaders is the path to a file containing alternate license header text.
	AlternateHeaders string `yaml:"alternate_headers,omitempty"`

	// APIIDOverride is the ID of the API (e.g., "pubsub.googleapis.com"),
	// allows the "api_id" field in .repo-metadata.json to be overridden.
	// Defaults to "{library.api_shortname}.googleapis.com".
	APIIDOverride string `yaml:"api_id_override,omitempty"`

	// APIDescriptionOverride allows the "api_description" field in
	// .repo-metadata.json to be overridden.
	APIDescriptionOverride string `yaml:"api_description_override,omitempty"`

	// APIShortnameOverride allows the "api_shortname" field in
	// .repo-metadata.json to be overridden.
	APIShortnameOverride string `yaml:"api_shortname_override,omitempty"`

	// ArtifactID is the Maven artifact ID.
	ArtifactID string `yaml:"artifact_id,omitempty"`

	// ClientDocumentationOverride allows the "client_documentation" field in
	// .repo-metadata.json to be overridden.
	ClientDocumentationOverride string `yaml:"client_documentation_override,omitempty"`

	// CodeownerTeam is the GitHub team that owns the code.
	CodeownerTeam string `yaml:"codeowner_team,omitempty"`

	// ExcludedPOMs is a list of artifact ids, whose module should be excluded
	// when updating pom.xml and are omitted when counting new modules.
	ExcludedPOMs []string `yaml:"excluded_poms,omitempty"`

	// GroupID is the Maven group ID, defaults to "com.google.cloud".
	GroupID string `yaml:"group_id,omitempty"`

	// IssueTrackerOverride allows the "issue_tracker" field in .repo-metadata.json
	// to be overridden.
	IssueTrackerOverride string `yaml:"issue_tracker_override,omitempty"`

	// ReleasedVersion is the last released version of the library.
	// If omitted, it will be derived from the library version.
	// Note: It assumes a minor bump from the previous '.0' version
	// (e.g., '1.2.0-SNAPSHOT' -> '1.1.0') and does not support
	// deriving previous patch releases (e.g., '1.1.1').
	ReleasedVersion string `yaml:"released_version,omitempty"`

	// LibraryTypeOverride allows the "library_type" field in .repo-metadata.json
	// to be overridden.
	LibraryTypeOverride string `yaml:"library_type_override,omitempty"`

	// NamePrettyOverride allows the "name_pretty" field in .repo-metadata.json
	// to be overridden.
	NamePrettyOverride string `yaml:"name_pretty_override,omitempty"`

	// ProductDocumentationOverride allows the "product_documentation" field in
	// .repo-metadata.json to be overridden.
	ProductDocumentationOverride string `yaml:"product_documentation_override,omitempty"`

	// RecommendedPackage is the recommended package name.
	RecommendedPackage string `yaml:"recommended_package,omitempty"`

	// BillingNotRequired indicates whether the API does NOT require billing.
	// This is typically false.
	BillingNotRequired bool `yaml:"billing_not_required,omitempty"`

	// RestDocumentation is the URL for the REST documentation.
	RestDocumentation string `yaml:"rest_documentation,omitempty"`

	// RpcDocumentation is the URL for the RPC documentation.
	RpcDocumentation string `yaml:"rpc_documentation,omitempty"`

	// TransportOverride allows the "transport" field in .repo-metadata.json
	// to be overridden.
	// TODO(https://github.com/googleapis/librarian/issues/5561):
	// investigate and determine if can remove
	TransportOverride string `yaml:"transport_override,omitempty"`

	// SkipPOMUpdates indicates whether to skip updating pom.xml files.
	// TODO(https://github.com/googleapis/librarian/issues/5277):
	// re-evaluate together with ExcludedPOMs
	SkipPOMUpdates bool `yaml:"skip_pom_updates,omitempty"`

	// SkipAPIID indicates whether to skip adding api_id to .repo-metadata.json.
	SkipAPIID bool `yaml:"skip_api_id,omitempty"`
}

// AdditionalProto represents an additional proto file to include in generation.
type AdditionalProto struct {
	// Path is the path to the proto file, relative to the googleapis root.
	Path string `yaml:"path"`

	// GenerateProtoClasses indicates whether to include this proto in standard Protocol Buffer Java classes generation.
	GenerateProtoClasses bool `yaml:"generate_proto_classes,omitempty"`

	// CopyToOutput indicates whether to copy this proto to the output directory.
	CopyToOutput bool `yaml:"copy_to_output,omitempty"`
}

// JavaAPI represents configuration for a single API within a Java module.
type JavaAPI struct {
	// Monolithic indicates whether to merge all modules (proto, grpc, gapic)
	// into a single directory. This is currently only used for the grafeas library
	// to maintain its legacy code structure.
	Monolithic bool `yaml:"monolithic,omitempty"`

	// AdditionalProtos is a list of additional proto files to include in generation.
	// By default, these files are used purely as compilation dependencies for the GAPIC generator.
	// Note: google/cloud/common_resources.proto is included by default unless
	// OmitCommonResources is set to true.
	AdditionalProtos []*AdditionalProto `yaml:"additional_protos,omitempty"`

	// OmitCommonResources indicates whether to omit the default inclusion of
	// google/cloud/common_resources.proto.
	OmitCommonResources bool `yaml:"omit_common_resources,omitempty"`

	// ExcludedProtos is a list of proto files to exclude from generation.
	// It expects the full path starting from the root of the googleapis
	// directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto").
	ExcludedProtos []string `yaml:"excluded_protos,omitempty"`

	// GAPICArtifactIDOverride overrides the artifact ID for the GAPIC module.
	// It determines the module's directory name and is used to derive proto
	// and gRPC artifact IDs if they are not explicitly overridden.
	GAPICArtifactIDOverride string `yaml:"gapic_artifact_id_override,omitempty"`

	// GRPCArtifactIDOverride overrides the artifact ID for the gRPC module.
	// The artifact ID is also used as the name for the module's directory.
	GRPCArtifactIDOverride string `yaml:"grpc_artifact_id_override,omitempty"`

	// ProtoArtifactIDOverride overrides the artifact ID for the proto module.
	// The artifact ID is also used as the name for the module's directory.
	ProtoArtifactIDOverride string `yaml:"proto_artifact_id_override,omitempty"`

	// GenerateGAPIC indicates whether to generate the GAPIC client surface.
	// Defaults to true.
	GenerateGAPIC *bool `yaml:"generate_gapic,omitempty"`

	// GenerateProto indicates whether to generate proto module.
	// Defaults to true. If set to false, should also set generate_resource_names to false.
	GenerateProto *bool `yaml:"generate_proto,omitempty"`

	// GenerateGRPC indicates whether to generate grpc module.
	// Defaults to true.
	// TODO(https://github.com/googleapis/librarian/issues/6066):
	// remove after this is resolved
	GenerateGRPC *bool `yaml:"generate_grpc,omitempty"`

	// GenerateResourceNames indicates whether to extract resource names from the GAPIC phase.
	// Defaults to true.
	GenerateResourceNames *bool `yaml:"generate_resource_names,omitempty"`

	// CopyFiles is a list of file copies to perform after generation.
	// It applies to files in the GAPIC module.
	CopyFiles []*JavaFileCopy `yaml:"copy_files,omitempty"`

	// Samples determines whether to generate samples for the API,
	// default is true when omitted.
	Samples *bool `yaml:"samples,omitempty"`
}

// JavaFileCopy represents a file copy for Java.
type JavaFileCopy struct {
	// Source is the source path relative to the generated GAPIC module directory
	// (e.g., "src/main/java/com/google/storage/v2/gapic_metadata.json").
	// These paths are used before restructuring the output into Maven modules.
	Source string `yaml:"source"`
	// Destination is the destination path relative to the generated GAPIC module directory.
	// These paths are used before restructuring the output into Maven modules.
	Destination string `yaml:"destination"`
}

// DotnetPackage contains .NET-specific library configuration.
type DotnetPackage struct {
	// AdditionalServiceDescriptors is a list of extra service descriptors to include.
	AdditionalServiceDescriptors []string `yaml:"additional_service_descriptors,omitempty"`

	// Csproj contains configuration for .csproj file generation and overrides.
	Csproj *DotnetCsproj `yaml:"csproj,omitempty"`

	// Dependencies maps NuGet package IDs to version strings.
	Dependencies map[string]string `yaml:"dependencies,omitempty"`

	// Generator overrides the default generator (e.g., "proto").
	Generator string `yaml:"generator,omitempty"`

	// PackageGroup lists packages that must be released together.
	PackageGroup []string `yaml:"package_group,omitempty"`

	// Postgeneration contains post-generation shell commands or extra protos.
	Postgeneration []*DotnetPostgeneration `yaml:"postgeneration,omitempty"`

	// Pregeneration contains declarative proto mutations.
	Pregeneration []*DotnetPregeneration `yaml:"pregeneration,omitempty"`
}

// DotnetPregeneration represents a declarative proto mutation.
type DotnetPregeneration struct {
	// RenameMessage renames a message.
	RenameMessage *DotnetRenameMessage `yaml:"rename_message,omitempty"`

	// RemoveField removes a field from a message.
	RemoveField *DotnetRemoveField `yaml:"remove_field,omitempty"`

	// RenameRPC renames an RPC.
	RenameRPC *DotnetRenameRPC `yaml:"rename_rpc,omitempty"`
}

// DotnetRenameMessage contains rename message configuration.
type DotnetRenameMessage struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// DotnetRemoveField contains remove field configuration.
type DotnetRemoveField struct {
	Message string `yaml:"message"`
	Field   string `yaml:"field"`
}

// DotnetRenameRPC contains rename RPC configuration.
type DotnetRenameRPC struct {
	From     string `yaml:"from"`
	To       string `yaml:"to"`
	WireName string `yaml:"wire_name,omitempty"`
}

// DotnetPostgeneration represents a post-generation action.
type DotnetPostgeneration struct {
	// Run is a shell command to execute.
	Run string `yaml:"run,omitempty"`

	// ExtraProto is an extra proto file to compile.
	ExtraProto string `yaml:"extra_proto,omitempty"`
}

// DotnetCsproj contains configuration for .csproj file generation.
type DotnetCsproj struct {
	// Snippets contains XML fragments for .csproj files.
	Snippets *DotnetCsprojSnippets `yaml:"snippets,omitempty"`

	// IntegrationTests contains configuration for integration test projects.
	IntegrationTests *DotnetCsprojSnippets `yaml:"integration_tests,omitempty"`
}

// DotnetCsprojSnippets contains XML fragments to be merged into .csproj files.
type DotnetCsprojSnippets struct {
	// EmbeddedResources is a list of glob patterns for embedded resources.
	EmbeddedResources []string `yaml:"embedded_resources,omitempty"`
}

// NodejsDefault contains Node.js-specific default configuration.
type NodejsDefault struct {
	// CustomPackagePrefixes maps API path prefixes to their npm package prefixes.
	// Values can be:
	//   - An npm scope (e.g., "google/shopping/merchant": "@google-shopping"):
	//     the remainder path becomes the package name (e.g., "@google-shopping/accounts").
	//   - An npm scope with a partial package name (e.g., "google/area120": "@google/area120"):
	//     the remainder path is appended with a hyphen (e.g., "@google/area120-tables").
	//   - An npm scope with a full package name (e.g., "google/chat": "@google-apps/chat"):
	//     used as-is when there is no remainder path (e.g., "@google-apps/chat").
	CustomPackagePrefixes map[string]string `yaml:"custom_package_prefixes,omitempty"`
}

// NodejsPackage contains Node.js-specific library configuration.
type NodejsPackage struct {
	// AdditionalProtos is a list of additional proto files to include in generation.
	// This can be overridden at the API level.
	AdditionalProtos []string `yaml:"additional_protos,omitempty"`

	// BundleConfig is the path to a GAPIC bundle config file.
	BundleConfig string `yaml:"bundle_config,omitempty"`

	// DefaultVersion is the default version of the API to use. When omitted,
	// the version in the first API path is used.
	DefaultVersion string `yaml:"default_version,omitempty"`

	// Dependencies maps npm package names to version constraints.
	Dependencies map[string]string `yaml:"dependencies,omitempty"`

	// ESM indicates that generation should produce ES Modules (ESM) outputs.
	ESM bool `yaml:"esm,omitempty"`

	// ExtraProtocParameters is a list of extra parameters to pass to protoc.
	ExtraProtocParameters []string `yaml:"extra_protoc_parameters,omitempty"`

	// HandwrittenLayer indicates the library has a handwritten layer on top
	// of the generated code.
	HandwrittenLayer bool `yaml:"handwritten_layer,omitempty"`

	// MainService is the name of the main service for libraries with a
	// handwritten layer.
	MainService string `yaml:"main_service,omitempty"`

	// PackageName is the npm package name (e.g., "@google-cloud/access-approval").
	// For standard Google Cloud libraries ("google-cloud-*"), it is automatically
	// derived as "@google-cloud/<suffix>" if omitted. For non-cloud libraries,
	// this is required and must be configured explicitly or populated during
	// "librarian add".
	PackageName string `yaml:"package_name,omitempty"`

	// ClientDocumentationOverride allows the client_documentation field in
	// .repo-metadata.json to be overridden from the default that's inferred.
	ClientDocumentationOverride string `yaml:"client_documentation_override,omitempty"`

	// MetadataNameOverride allows the name field in .repo-metadata.json to be overridden.
	MetadataNameOverride string `yaml:"metadata_name_override,omitempty"`

	// NamePrettyOverride allows the name_pretty field in .repo-metadata.json to be overridden.
	NamePrettyOverride string `yaml:"name_pretty_override,omitempty"`
}

// NodejsAPI represents configuration for a single API within a Node.js package.
type NodejsAPI struct {
	// AdditionalProtos is a list of additional proto files to include in generation.
	AdditionalProtos []string `yaml:"additional_protos,omitempty"`

	// DIREGAPIC indicates whether generation uses DIREGAPIC (Discovery REST GAPICs).
	// This is typically false. Used for the GCE (compute) client.
	DIREGAPIC bool `yaml:"diregapic,omitempty"`

	// ExcludeProtos is a list of proto files to exclude from generation.
	// It expects the full path starting from the root of the googleapis
	// directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto").
	ExcludeProtos []string `yaml:"exclude_protos,omitempty"`

	// Mixins controls mixin behavior for this API (e.g., "none" to disable).
	// When set, this overrides the package-level mixins setting.
	Mixins string `yaml:"mixins,omitempty"`

	// OmitCommonResources indicates whether to omit the default inclusion of
	// google/cloud/common_resources.proto.
	OmitCommonResources bool `yaml:"omit_common_resources,omitempty"`

	// Path is the source path.
	Path string `yaml:"path,omitempty"`
}

// PHPDefault contains PHP-specific global default configuration.
type PHPDefault struct {
	// CommonResources indicates whether to include common resources in generation.
	// Must be configured either globally or per-API.
	CommonResources *bool `yaml:"common_resources,omitempty"`
}

// PHPAPI represents configuration for a single API within a PHP package.
type PHPAPI struct {
	// AdditionalProtos is a list of additional proto files to include in generation.
	AdditionalProtos []string `yaml:"additional_protos,omitempty"`

	// CommonResources indicates whether to include common resources in generation.
	// Must be configured either globally or per-API.
	CommonResources *bool `yaml:"common_resources,omitempty"`

	// ExcludedProtos is a list of proto files to exclude from generation.
	// It expects the full path starting from the root of the googleapis
	// directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto").
	ExcludedProtos []string `yaml:"excluded_protos,omitempty"`

	// GapicYAML is the GAPIC YAML configuration file, if provided.
	// It expects the path relative to the config root or the googleapis directory
	// (e.g., "google/cloud/aiplatform/v1/aiplatform_gapic.yaml").
	GapicYAML string `yaml:"gapic_yaml,omitempty"`

	// GenerateGAPIC indicates whether to generate the GAPIC client surface.
	// Defaults to true.
	GenerateGAPIC *bool `yaml:"generate_gapic,omitempty"`

	// ProtoPackage overrides the derived proto package for the API.
	ProtoPackage string `yaml:"proto_package,omitempty"`

	// Samples determines whether to generate samples for the API.
	// Default to true when omitted.
	Samples *bool `yaml:"samples,omitempty"`

	// StagingSubdir is the subdirectory in staging where the generated files should be placed.
	StagingSubdir string `yaml:"staging_subdir,omitempty"`
}

// RubyPackage contains Ruby-specific library configuration.
type RubyPackage struct {
	// DeleteGenerationOutputPaths is a list of paths relative to the output directory to delete after generation.
	DeleteGenerationOutputPaths []string `yaml:"delete_generation_output_paths,omitempty"`

	// ToysTasks is a list of toys tasks to execute after generation.
	ToysTasks []string `yaml:"toys_tasks,omitempty"`

	// WrapperOf contains the API versions (e.g. "v1:0.29") of versioned libraries that this library wraps.
	WrapperOf []string `yaml:"wrapper_of,omitempty"`
}

// RubyCloudOpts contains the options passed to the `--ruby_cloud_opt` argument of GAPIC generator Ruby.
// The library entries in the librarian.yaml hold the exact parameter names appearing in the option value.
type RubyCloudOpts struct {
	// EnvPrefix is the environment variable prefix.
	EnvPrefix string `yaml:"ruby-cloud-env-prefix,omitempty"`

	// ExtraDependencies contains extra runtime dependencies to the .gemspec file.
	ExtraDependencies string `yaml:"ruby-cloud-extra-dependencies,omitempty"`

	// FactoryMethodSuffix appends a suffix to client constructor helper methods.
	FactoryMethodSuffix string `yaml:"ruby-cloud-factory-method-suffix,omitempty"`

	// GemName overrides the gem name for multi-wrapper sub-gem generation.
	GemName string `yaml:"ruby-cloud-gem-name,omitempty"`

	// GemNamespace is the root Ruby namespace.
	GemNamespace string `yaml:"ruby-cloud-gem-namespace,omitempty"`

	// GenericEndpoint specifies whether the client is for a generic endpoint service without a fixed default host or default credentials.
	GenericEndpoint bool `yaml:"ruby-cloud-generic-endpoint,omitempty"`

	// MigrationVersion specifies the gem version milestone at which the library was migrated to GAPIC, generating a migration section in the README file.
	MigrationVersion string `yaml:"ruby-cloud-migration-version,omitempty"`

	// NamespaceOverride overrides token / segment replacements applied across all generated
	// module & class paths.
	NamespaceOverride string `yaml:"ruby-cloud-namespace-override,omitempty"`

	// PathOverride overrides file/directory paths under lib/ and proto_docs/.
	PathOverride string `yaml:"ruby-cloud-path-override,omitempty"`

	// RenamedFrom specifies the former gem name when a wrapper gem has been renamed (e.g. google-cloud-run for google-cloud-run-client).
	RenamedFrom string `yaml:"ruby-cloud-renamed-from,omitempty"`

	// ServiceOverride overrides generated service class names when proto package service
	// names don't match desired Ruby conventions.
	ServiceOverride string `yaml:"ruby-cloud-service-override,omitempty"`

	// Title overrides the gem title.
	Title string `yaml:"ruby-cloud-title,omitempty"`

	// WrapperGemOverride overrides a versioned client gem to a custom non-standard main wrapper gem name.
	WrapperGemOverride string `yaml:"ruby-cloud-wrapper-gem-override,omitempty"`

	// WrapperOf overrides the wrapper-of option for multi-wrapper sub-gem generation.
	WrapperOf string `yaml:"ruby-cloud-wrapper-of,omitempty"`

	// YardStrict enables or disables strict YARD syntax checks during generation.
	YardStrict string `yaml:"ruby-cloud-yard-strict,omitempty"`
}

// RubyAPI represents configuration for a single API within a Ruby package.
type RubyAPI struct {
	// AdditionalProtos is a list of additional proto files to include in generation.
	AdditionalProtos []string `yaml:"additional_protos,omitempty"`

	// DeleteGenerationOutputPaths is a list of directory paths relative to the output directory to delete after generation.
	DeleteGenerationOutputPaths []string `yaml:"delete_generation_output_paths,omitempty"`

	// RubyCloudOpts contains options passed to the Ruby Cloud GAPIC generator as the `--ruby_cloud_opt` option.
	RubyCloudOpts *RubyCloudOpts `yaml:"ruby_cloud_opts,omitempty"`
}
