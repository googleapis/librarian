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

package config

// CppDefault contains the default configuration shared by all C++ libraries.
type CppDefault struct {
	// DiscoveryProtoPath is the path to the root directory of protos generated
	// from Discovery documents (e.g., "protos").
	DiscoveryProtoPath string `yaml:"discovery_proto_path,omitempty"`

	// UpdateInstallDirectories indicates whether to update
	// ci/etc/expected_install_directories during full repository generation.
	UpdateInstallDirectories bool `yaml:"update_install_directories,omitempty"`

	// GenerateScaffold indicates whether to generate full library scaffold
	// files (README.md, BUILD.bazel, CMakeLists.txt, doc/main.dox) without
	// quickstart samples.
	GenerateScaffold *bool `yaml:"generate_scaffold,omitempty"`

	// ClangFormatConfig is an optional path to a clang-format configuration file.
	ClangFormatConfig string `yaml:"clang_format_config,omitempty"`

	// ClassCommentSubstitutions defines literal text replacements applied to
	// generated class comments.
	ClassCommentSubstitutions []*CppCommentSubstitution `yaml:"class_comment_substitutions,omitempty"`

	// MethodCommentSubstitutions defines literal text replacements applied to
	// generated method comments.
	MethodCommentSubstitutions []*CppCommentSubstitution `yaml:"method_comment_substitutions,omitempty"`

	// ParameterCommentSubstitutions defines literal text replacements applied to
	// generated method parameter comments.
	ParameterCommentSubstitutions []*CppCommentSubstitution `yaml:"parameter_comment_substitutions,omitempty"`
}

// CppLibrary contains C++-specific configuration for a library.
type CppLibrary struct {
	// ClangFormatConfig overrides the default clang-format configuration file
	// path for this library.
	ClangFormatConfig string `yaml:"clang_format_config,omitempty"`

	// LocalProtoPath is the root directory for local proto files (for example,
	// "." for golden integration tests or "googleapis/gapic-showcase/schema"
	// for showcase).
	LocalProtoPath string `yaml:"local_proto_path,omitempty"`

	// NamespaceRoot specifies an optional root path prefix relative to which
	// C++ namespaces are derived from service product paths (for example,
	// "generator/integration_tests"). When omitted, namespaces are derived
	// relative to "google/cloud/".
	NamespaceRoot string `yaml:"namespace_root,omitempty"`

	// OmitDocDir skips generating the library doc/*.dox files.
	OmitDocDir bool `yaml:"omit_doc_dir,omitempty"`

	// OmitInstallDirectories excludes this library's services from
	// ci/etc/expected_install_directories.
	OmitInstallDirectories bool `yaml:"omit_install_directories,omitempty"`

	// OmitMocksInstallDirectory excludes this library's
	// ./lib64/cmake/google_cloud_cpp_<library>_mocks entry from
	// ci/etc/expected_install_directories while keeping any include mock paths.
	OmitMocksInstallDirectory bool `yaml:"omit_mocks_install_directory,omitempty"`

	// GenerateScaffold overrides CppDefault.GenerateScaffold to control whether
	// library scaffold files (README.md, BUILD.bazel, CMakeLists.txt,
	// doc/main.dox) are generated without quickstart samples.
	GenerateScaffold *bool `yaml:"generate_scaffold,omitempty"`

	// BazelDeps overrides the auto-discovered googleapis_deps list in
	// generated BUILD.bazel files.
	BazelDeps []string `yaml:"bazel_deps,omitempty"`

	// AdditionalBazelDeps specifies additional_deps passed to
	// cc_gapic_library in generated BUILD.bazel files.
	AdditionalBazelDeps []string `yaml:"additional_bazel_deps,omitempty"`

	// CrossLibDeps specifies CROSS_LIB_DEPS passed to
	// google_cloud_cpp_add_gapic_library in generated CMakeLists.txt files.
	CrossLibDeps []string `yaml:"cross_lib_deps,omitempty"`

	// ClassCommentSubstitutions defines library-level literal text replacements
	// applied to generated class comments.
	ClassCommentSubstitutions []*CppCommentSubstitution `yaml:"class_comment_substitutions,omitempty"`

	// MethodCommentSubstitutions defines library-level literal text replacements
	// applied to generated method comments.
	MethodCommentSubstitutions []*CppCommentSubstitution `yaml:"method_comment_substitutions,omitempty"`

	// ParameterCommentSubstitutions defines library-level literal text
	// replacements applied to generated method parameter comments.
	ParameterCommentSubstitutions []*CppCommentSubstitution `yaml:"parameter_comment_substitutions,omitempty"`

	// Acronyms lists CamelCase tokens treated as single words when converting
	// service names to snake_case file prefixes and environment variables
	// (e.g., "BigQuery").
	Acronyms []string `yaml:"acronyms,omitempty"`

	// HTTPOperationServices configures polling and cancellation for custom HTTP
	// long-running operation services referenced by google.cloud.operation_service.
	HTTPOperationServices []*CppHTTPOperationService `yaml:"http_operation_services,omitempty"`

	// PaginationOverrides configures non-AIP-4233 pagination targets for RPCs
	// using max_results and page_token / next_page_token.
	PaginationOverrides []*CppPaginationOverride `yaml:"pagination_overrides,omitempty"`

	// Services lists the protobuf service targets generated for this library.
	Services []*CppService `yaml:"services,omitempty"`
}

// CppService configures C++ GAPIC code generation for a single proto service
// file.
type CppService struct {
	// ServiceProtoPath is the path to the service proto file relative to its
	// proto source root (e.g., "google/cloud/secretmanager/v1/service.proto").
	ServiceProtoPath string `yaml:"service_proto_path"`

	// ProductPath is the output directory relative to the repository root
	// (e.g., "google/cloud/secretmanager/v1").
	ProductPath string `yaml:"product_path"`

	// CopyrightYear is the initial copyright year emitted in generated file
	// license headers.
	CopyrightYear string `yaml:"copyright_year,omitempty"`

	// AdditionalProtoFiles lists additional .proto files whose services are
	// also generated alongside ServiceProtoPath.
	AdditionalProtoFiles []string `yaml:"additional_proto_files,omitempty"`

	// OmittedServices lists service names (short or fully qualified) in the
	// proto file to skip during generation.
	OmittedServices []string `yaml:"omitted_services,omitempty"`

	// OmittedRPCs lists RPC names (bare, service-qualified, or
	// signature-qualified) omitted from synchronous generation.
	OmittedRPCs []string `yaml:"omitted_rpcs,omitempty"`

	// GenAsyncRPCs lists RPC names for which asynchronous client methods are
	// generated.
	GenAsyncRPCs []string `yaml:"gen_async_rpcs,omitempty"`

	// RetryableStatusCodes lists gRPC status codes (optionally service-qualified)
	// treated as retryable transient errors.
	RetryableStatusCodes []string `yaml:"retryable_status_codes,omitempty"`

	// OmitRetryTraits omits generating the *_retry_traits.h header when retry
	// traits are provided by handwritten code.
	OmitRetryTraits bool `yaml:"omit_retry_traits,omitempty"`

	// OmitClient skips generating the *Client class, samples, and sources files.
	OmitClient bool `yaml:"omit_client,omitempty"`

	// OmitConnection skips generating the *Connection class and its supporting
	// policies, mocks, options, and decorators.
	OmitConnection bool `yaml:"omit_connection,omitempty"`

	// OmitStubFactory skips generating the default gRPC stub factory files.
	OmitStubFactory bool `yaml:"omit_stub_factory,omitempty"`

	// OmitStreamingUpdater omits the default streaming updater loop so a
	// handwritten streaming implementation can be supplied.
	OmitStreamingUpdater bool `yaml:"omit_streaming_updater,omitempty"`

	// OmitRepoMetadata skips generating .repo-metadata.json for this service.
	OmitRepoMetadata bool `yaml:"omit_repo_metadata,omitempty"`

	// GenerateRoundRobinDecorator generates the round-robin stub decorator pair.
	GenerateRoundRobinDecorator bool `yaml:"generate_round_robin_decorator,omitempty"`

	// GenerateRestTransport generates REST transport connection and stub files.
	GenerateRestTransport bool `yaml:"generate_rest_transport,omitempty"`

	// GenerateGrpcTransport controls whether gRPC transport files are generated.
	// Defaults to true when omitted.
	GenerateGrpcTransport *bool `yaml:"generate_grpc_transport,omitempty"`

	// Experimental adds an ExperimentalTag parameter to generated client and
	// connection constructors.
	Experimental bool `yaml:"experimental,omitempty"`

	// ExperimentalOperationContext threads an OperationContext parameter through
	// generated stub and long-running operation methods.
	ExperimentalOperationContext bool `yaml:"experimental_operation_context,omitempty"`

	// PreserveProtoFieldNamesInJSON preserves snake_case proto field names in
	// REST JSON serialization instead of converting to camelCase.
	PreserveProtoFieldNamesInJSON bool `yaml:"preserve_proto_field_names_in_json,omitempty"`

	// ProtoFileSource identifies the root containing ServiceProtoPath:
	// "googleapis" (default), "discovery_document", "local", or "showcase".
	ProtoFileSource string `yaml:"proto_file_source,omitempty"`

	// EndpointLocationStyle controls Make*Connection overloads:
	// "LOCATION_INDEPENDENT" (default), "LOCATION_DEPENDENT",
	// "LOCATION_DEPENDENT_COMPAT", or "LOCATION_OPTIONALLY_DEPENDENT".
	EndpointLocationStyle string `yaml:"endpoint_location_style,omitempty"`

	// ServiceEndpointEnvVar overrides the environment variable name used to
	// override the default service endpoint.
	ServiceEndpointEnvVar string `yaml:"service_endpoint_env_var,omitempty"`

	// EmulatorEndpointEnvVar specifies the environment variable name used to
	// configure an emulator endpoint.
	EmulatorEndpointEnvVar string `yaml:"emulator_endpoint_env_var,omitempty"`

	// ServiceConfigYAML overrides the path to the service config YAML file.
	ServiceConfigYAML string `yaml:"service_config_yaml,omitempty"`

	// ServiceNameMapping maps proto service names to generated C++ service names.
	ServiceNameMapping map[string]string `yaml:"service_name_mapping,omitempty"`

	// ServiceNameToComment maps effective C++ service names to replacement class
	// documentation comments.
	ServiceNameToComment map[string]string `yaml:"service_name_to_comment,omitempty"`

	// IdempotencyOverrides overrides the default idempotency classification for
	// specific RPCs.
	IdempotencyOverrides []*CppIdempotencyOverride `yaml:"idempotency_overrides,omitempty"`

	// BespokeMethods declares additional handwritten methods surfaced on
	// generated client and connection classes.
	BespokeMethods []*CppBespokeMethod `yaml:"bespoke_methods,omitempty"`

	// DisableOpenTelemetryTracing sets OpenTelemetryTracingOption to false in
	// generated option defaults.
	DisableOpenTelemetryTracing bool `yaml:"disable_opentelemetry_tracing,omitempty"`

	// MergeOptionsFn overrides the MergeOptions helper function called by
	// generated client constructors (e.g., "bigtable_internal::MergeOptions").
	MergeOptionsFn string `yaml:"merge_options_fn,omitempty"`

	// MergeOptionsHeader specifies an additional header included when
	// MergeOptionsFn is customized (e.g., "google/cloud/bigtable/options.h").
	MergeOptionsHeader string `yaml:"merge_options_header,omitempty"`

	// ClassCommentSubstitutions defines service-level literal text replacements
	// applied to generated class comments.
	ClassCommentSubstitutions []*CppCommentSubstitution `yaml:"class_comment_substitutions,omitempty"`

	// MethodCommentSubstitutions defines service-level literal text replacements
	// applied to generated method comments.
	MethodCommentSubstitutions []*CppCommentSubstitution `yaml:"method_comment_substitutions,omitempty"`

	// ParameterCommentSubstitutions defines service-level literal text
	// replacements applied to generated method parameter comments.
	ParameterCommentSubstitutions []*CppCommentSubstitution `yaml:"parameter_comment_substitutions,omitempty"`

	// Acronyms lists service-level CamelCase tokens treated as single words when
	// converting service names to snake_case.
	Acronyms []string `yaml:"acronyms,omitempty"`

	// HTTPOperationServices lists service-level custom HTTP long-running
	// operation service configurations.
	HTTPOperationServices []*CppHTTPOperationService `yaml:"http_operation_services,omitempty"`

	// PaginationOverrides lists service-level non-AIP-4233 pagination targets.
	PaginationOverrides []*CppPaginationOverride `yaml:"pagination_overrides,omitempty"`
}

// CppIdempotencyOverride overrides the idempotency classification for a single
// RPC.
type CppIdempotencyOverride struct {
	// RPCName is the service-qualified RPC name (e.g., "Service.Method").
	RPCName string `yaml:"rpc_name"`

	// Idempotency is either "IDEMPOTENT" or "NON_IDEMPOTENT".
	Idempotency string `yaml:"idempotency"`
}

// CppBespokeMethod declares a custom method added to generated C++ client and
// connection classes.
type CppBespokeMethod struct {
	// Name is the C++ method name.
	Name string `yaml:"name"`

	// ReturnType is the C++ return type of the method.
	ReturnType string `yaml:"return_type"`

	// Parameters is the C++ parameter list, including surrounding parentheses.
	Parameters string `yaml:"parameters"`

	// Comment is the optional Doxygen comment text emitted above the method.
	Comment string `yaml:"comment,omitempty"`
}

// CppCommentSubstitution defines a literal string substitution applied to
// generated Doxygen comments.
type CppCommentSubstitution struct {
	// Target is the exact substring to replace.
	Target string `yaml:"target"`

	// Replacement is the text substituted for Target.
	Replacement string `yaml:"replacement"`
}

// CppHTTPOperationService configures polling and cancellation for a custom HTTP
// long-running operation service referenced by google.cloud.operation_service.
type CppHTTPOperationService struct {
	// Service is the proto service name referenced by google.cloud.operation_service.
	Service string `yaml:"service"`

	// IncludeHeader is the protobuf header path defining the operation request
	// messages.
	IncludeHeader string `yaml:"include_header"`

	// GetOperationRequestType is the fully qualified C++ type of the
	// get-operation request message.
	GetOperationRequestType string `yaml:"get_operation_request_type"`

	// CancelOperationRequestType is the fully qualified C++ type of the
	// cancel-operation request message.
	CancelOperationRequestType string `yaml:"cancel_operation_request_type"`

	// OperationPathTemplate is the REST URL path template used to poll and
	// cancel operations.
	OperationPathTemplate string `yaml:"operation_path_template"`

	// DocumentationURL is the URL emitted for Long Running Operation links in
	// generated Doxygen comments. Defaults to https://google.aip.dev/151.
	DocumentationURL string `yaml:"documentation_url,omitempty"`
}

// CppPaginationOverride configures a non-AIP-4233 pagination target for RPCs
// using max_results and page_token / next_page_token.
type CppPaginationOverride struct {
	// FieldName is the repeated response field containing paginated items.
	FieldName string `yaml:"field_name"`

	// MessageType is the fully qualified protobuf message type of items in
	// FieldName.
	MessageType string `yaml:"message_type"`
}
