# librarian.yaml Schema

This document describes the schema for the librarian.yaml.

## Root Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `language` | string | Is the language for this workspace (go, python, rust). |
| `version` | string | Is the librarian tool version to use. |
| `repo` | string | Is the repository name, such as "googleapis/google-cloud-python". It is used for:<br>- Providing to the Java GAPIC generator for observability features.<br>- Generating the .repo-metadata.json. |
| `sources` | [Sources](#sources-configuration) (optional) | References external source repositories. |
| `tools` | [Tools](#tools-configuration) (optional) | Defines required tools. |
| `default` | [Default](#default-configuration) (optional) | Contains default settings for all libraries. They apply to all libraries unless overridden. |
| `libraries` | list of [Library](#library-configuration) (optional) | Contains configuration overrides for libraries that need special handling, and differ from default settings. |

## Sources Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `comment` | string | Is an optional comment explaining configuration choices. It supports UTF-8 text. Multiline comments are supported, but may be reformatted when tidying. |
| `conformance` | [Source](#source-configuration) (optional) | Is the path to the `conformance-tests` repository, used as include directory for `protoc`. |
| `discovery` | [Source](#source-configuration) (optional) | Is the discovery-artifact-manager repository configuration. |
| `googleapis` | [Source](#source-configuration) (optional) | Is the googleapis repository configuration. |
| `protobuf` | [Source](#source-configuration) (optional) | Is the path to the `protobuf` repository, used as include directory for `protoc`. |
| `showcase` | [Source](#source-configuration) (optional) | Is the showcase repository configuration. |

## Source Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `commit` | string | Is the git commit hash or tag to use. |
| `dir` | string | Is a local directory path to use instead of fetching. If set, Commit and SHA256 are ignored. |
| `sha256` | string | Is the expected hash of the tarball for this commit. |
| `subpath` | string | Is a directory inside the fetched archive that should be treated as the root for operations. |

## Tools Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `comment` | string | Is an optional comment explaining configuration choices. It supports UTF-8 text. Multiline comments are supported, but may be reformatted when tidying. |
| `cargo` | list of [CargoTool](#cargotool-configuration) (optional) | Defines tools to install via cargo. |
| `composer` | list of [ComposerTool](#composertool-configuration) (optional) | Defines tools to install via Composer. |
| `go` | list of [GoTool](#gotool-configuration) (optional) | Defines tools to install via go. |
| `gem` | list of [GemTool](#gemtool-configuration) (optional) | Defines tools to install via gem. |
| `maven` | list of [MavenTool](#maventool-configuration) (optional) | Defines tools to install via Maven. |
| `pip` | list of [PipTool](#piptool-configuration) (optional) | Defines tools to install via pip. |
| `pnpm` | list of [PNPMTool](#pnpmtool-configuration) (optional) | Defines tools to install via pnpm. |
| `protoc` | [Protoc](#protoc-configuration) (optional) | Defines the protoc installation. |
| `swift` | list of [SwiftTool](#swifttool-configuration) (optional) | Defines tools to install via Swift. |

## CargoTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the cargo package name. |
| `version` | string | Is the version to install. |

## ComposerTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the composer package name. |
| `version` | string | Is the version to install. |
| `repo` | string | Is the GitHub repository to fetch the tool from (e.g. github.com/googleapis/gapic-generator-php). |
| `sha256` | string | Is the SHA256 checksum of the package. |
| `local_path` | string | Is the path to a local composer project. When present, Version, Repo, and SHA256 are ignored. |
| `entrypoint` | string | Is the path to the main script to execute. If set, an executable wrapper is generated for this tool. |

## GemTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the gem name. |
| `version` | string | Is the version to install. |

## GoTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the go module name. |
| `version` | string | Is the version to install. |

## MavenTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the Maven tool name. It is used as the filename for the generated executable wrapper script. |
| `version` | string | Is the version to install. |
| `group_id` | string | Is the Maven artifact group ID. |
| `artifact_id` | string | Is the Maven artifact ID. |
| `classifier` | string | Is the classifier of the Maven artifact. |
| `packaging` | string | Is the Maven packaging. Acceptable values are lowercase "jar" and "exe". If the packaging is "exe", the wrapper script executes it directly. Otherwise, it executes the tool using "java -jar". |
| `local_path` | string | Is the path to a local Maven project directory containing a pom.xml file. When present, version, group_id, artifact_id are ignored. |
| `main_class` | string | Is the fully qualified main class name to execute (used with -cp). |

## PipTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the pip package name. |
| `version` | string | Is the version to install. |
| `package` | string | Is the pip install specifier (e.g., "pkg@git+https://..."). |
| `local_path` | string | Is the path to a local Python package to install. |

## PNPMTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the pnpm package name. |
| `version` | string | Is the version to install. |
| `package` | string | Is the URL or path of the package to install. |
| `sha256` | string | Is the SHA256 checksum of the package. |
| `checksum` | string | Is a deprecated alias for SHA256. |
| `build` | list of string | Defines the commands to run to build the tool after installation. |
| `src_dir` | string | Is the path to the directory inside the fetched archive that should be treated as the root for operations. |

## Protoc Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `version` | string | Is the version to install. |
| `sha256` | string | Is the default SHA256 checksum of the package (used for linux-x86_64 if not specified in sha256_by_platform). |
| `sha256_by_platform` | map[string]string | Defines SHA256 checksums indexed by the release platform name (e.g., "linux-x86_64", "osx-aarch_64", "osx-x86_64", "win64", "win32"). |

## Default Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `keep` | list of string | Lists files and directories to preserve during regeneration. These represent critical custom handwritten files (e.g., package.json, custom configs, and handwritten tests) and semi-handmade documentation files (README.md, CHANGELOG.md, .readme-partials.yaml) that are not natively generated from proto schemas but are strictly required by the post-processor's markdown generation and release tracking passes. |
| `output` | string | Is the directory where code is written. For example, for Rust this is src/generated. |
| `tag_format` | string | Is the template for git tags, such as "{name}/v{version}". |
| `cpp` | [CppDefault](#cppdefault-configuration) (optional) | Contains C++-specific default configuration. |
| `dart` | [DartPackage](#dartpackage-configuration) (optional) | Contains Dart-specific default configuration. |
| `dotnet` | [DotnetPackage](#dotnetpackage-configuration) (optional) | Contains .NET-specific default configuration. |
| `go` | [GoDefault](#godefault-configuration) (optional) | Contains Go-specific default configuration. |
| `java` | [JavaDefault](#javadefault-configuration) (optional) | Contains Java-specific default configuration. |
| `nodejs` | [NodejsDefault](#nodejsdefault-configuration) (optional) | Contains Node.js-specific default configuration. |
| `php` | [PHPDefault](#phpdefault-configuration) (optional) | Contains PHP-specific default configuration. |
| `rust` | [RustDefault](#rustdefault-configuration) (optional) | Contains Rust-specific default configuration. |
| `python` | [PythonDefault](#pythondefault-configuration) (optional) | Contains Python-specific default configuration. |
| `swift` | [SwiftDefault](#swiftdefault-configuration) (optional) | Contains Swift-specific default configuration. |

## Library Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the library name, such as "secretmanager" or "storage". |
| `version` | string | Is the library version. |
| `comment` | string | Is an optional comment explaining configuration choices. It supports UTF-8 text. Multiline comments are supported, but may be reformatted when tidying.<br><br>For example, it can be used in pair with [Library.SkipGenerate] to record a reason or link to a bug:<br><br>skip_generate: true comment: "Generation is skipped due to https://github.com/googleapis/librarian/issues/1234" |
| `preview` | [Library](#library-configuration) (optional) | Signifies that this API has a preview variant, and it contains overrides specific to the preview API variant. This is merged with the containing [Library], preferring those [Library.Preview] values that are set over their counterpart in the containing configuration.<br><br>The most common overrides are [Library.Version] and [Library.APIs], with the former containing a pre-release version based on the containing version of the stable client, and the latter being a subset of APIs, typically omitting alpha and beta paths.<br><br>The [Library.Output] may be a different location and derived on a per-language basis, but will not be serialized in the configuration.<br><br>Important: The boolean fields [Library.SkipRelease] and [Library.SkipGenerate] set in the containing config will always be applied to the Preview library as well, because previews are related to the stable library and should be managed identically. |
| `apis` | list of [API](#api-configuration) (optional) | API specifies which googleapis API to generate from (for generated libraries). |
| `copyright_year` | string | Is the copyright year for the library. |
| `title_override` | string | Overrides the title used in README generation. |
| `keep` | list of string | Lists files and directories to preserve during regeneration. These represent critical custom handwritten files (e.g., package.json, custom configs, and handwritten tests) and semi-handmade documentation files (README.md, CHANGELOG.md, .readme-partials.yaml) that are not natively generated from proto schemas but are strictly required by the post-processor's markdown generation and release tracking passes. |
| `output` | string | Is the directory where code is written. This overrides Default.Output. |
| `postprocess` | [Postprocess](#postprocess-configuration) (optional) | Contains post-processing operations executed after code generation. |
| `roots` | list of string | Specifies the source roots to use for generation. Defaults to googleapis. |
| `skip_generate` | bool | Disables code generation for this library. |
| `skip_release` | bool | Disables release for this library. |
| `specification_format` | string | Specifies the API specification format. Valid values are "protobuf" (default) or "discovery". |
| `cpp` | [CppLibrary](#cpplibrary-configuration) (optional) | Contains C++-specific library configuration. |
| `dart` | [DartPackage](#dartpackage-configuration) (optional) | Contains Dart-specific library configuration. |
| `dotnet` | [DotnetPackage](#dotnetpackage-configuration) (optional) | Contains .NET-specific library configuration. |
| `go` | [GoModule](#gomodule-configuration) (optional) | Contains Go-specific library configuration. |
| `java` | [JavaModule](#javamodule-configuration) (optional) | Contains Java-specific library configuration. |
| `nodejs` | [NodejsPackage](#nodejspackage-configuration) (optional) | Contains Node.js-specific library configuration. |
| `python` | [PythonPackage](#pythonpackage-configuration) (optional) | Contains Python-specific library configuration. |
| `ruby` | [RubyPackage](#rubypackage-configuration) (optional) | Contains Ruby-specific library configuration. |
| `rust` | [RustCrate](#rustcrate-configuration) (optional) | Contains Rust-specific library configuration. |
| `swift` | [SwiftPackage](#swiftpackage-configuration) (optional) | Contains Swift-specific library configuration. |

## Postprocess Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `replace` | list of [ReplaceConfig](#replaceconfig-configuration) | Contains literal string replacement rules. |
| `replace_regex` | list of [ReplaceRegexConfig](#replaceregexconfig-configuration) | Contains regular expression replacement rules. |
| `copy_file` | list of [CopyConfig](#copyconfig-configuration) | Contains file copy rules. |
| `remove_file` | list of string | Contains glob patterns of files to remove. |
| `method_operations` | list of [MethodOperation](#methodoperation-configuration) | Contains method-level operations (`delete`, `copy_and_rename`, `deprecate`). |

## MethodOperation Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `path` | string | Specifies the relative file path to modify. |
| `action` | string | Specifies the operation (`delete`, `copy_and_rename`, or `deprecate`). |
| `func_name` | string | Specifies the target method name. |
| `new_name` | string | Specifies the new method name for copy_and_rename operations. |
| `deprecation_message` | string | Specifies the deprecation message for deprecate operations. |

## ReplaceConfig Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `path` | string | Specifies the relative file path or glob pattern to modify. |
| `original` | string | Specifies the exact string to find. |
| `replacement` | string | Specifies the replacement string. |

## ReplaceRegexConfig Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `path` | string | Specifies the relative file path or glob pattern to modify. |
| `pattern` | string | Specifies the regular expression pattern to find. |
| `replacement` | string | Specifies the replacement string. |

## CopyConfig Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `src` | string | Specifies the source file path relative to the staging directory. |
| `dst` | string | Specifies the destination file path relative to the library root. |

## API Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `path` | string | Specifies which googleapis Path to generate from (for generated libraries). |
| `go` | [GoAPI](#goapi-configuration) (optional) | Contains Go-specific API configuration. |
| `java` | [JavaAPI](#javaapi-configuration) (optional) | Contains Java-specific API configuration. |
| `nodejs` | [NodejsAPI](#nodejsapi-configuration) (optional) | Contains Node.js-specific API configuration. |
| `php` | [PHPAPI](#phpapi-configuration) (optional) | Contains PHP-specific API configuration. |
| `ruby` | [RubyAPI](#rubyapi-configuration) (optional) | Contains Ruby-specific API configuration. |

## GoDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `toolchain` | string | Is the desired Go toolchain version (e.g., "go1.25.0"). |
| `default_enabled_generator_features` | list of string | Lists the generator features enabled by default for all APIs. These default features are appended AFTER any features explicitly declared in individual APIs. |

## AdditionalProto Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `path` | string | Is the path to the proto file, relative to the googleapis root. |
| `generate_proto_classes` | bool | Indicates whether to include this proto in standard Protocol Buffer Java classes generation. |
| `copy_to_output` | bool | Indicates whether to copy this proto to the output directory. |

## CommonDiscovery Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `operation_id` | string | Is the ID of the LRO operation type (e.g., ".google.cloud.compute.v1.Operation"). |
| `pollers` | list of [CommonPoller](#commonpoller-configuration) | Is a list of LRO polling configurations. |

## CommonPoller Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `prefix` | string | Is an acceptable prefix for the URL path (e.g., "compute/v1/projects/{project}/zones/{zone}"). |
| `method_id` | string | Is the corresponding method ID (e.g., ".google.cloud.compute.v1.zoneOperations.get"). |

## CppBespokeMethod Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the C++ method name. |
| `return_type` | string | Is the C++ return type of the method. |
| `parameters` | string | Is the C++ parameter list, including surrounding parentheses. |
| `comment` | string | Is the optional Doxygen comment text emitted above the method. |

## CppCommentSubstitution Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `target` | string | Is the exact substring to replace. |
| `replacement` | string | Is the text substituted for Target. |

## CppDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `discovery_proto_path` | string | Is the path to the root directory of protos generated from Discovery documents (e.g., "protos"). |
| `update_install_directories` | bool | Indicates whether to update ci/etc/expected_install_directories during full repository generation. |
| `generate_scaffold` | bool (optional) | Indicates whether to generate full library scaffold files (README.md, BUILD.bazel, CMakeLists.txt, doc/main.dox) without quickstart samples. |
| `clang_format_config` | string | Is an optional path to a clang-format configuration file. |
| `class_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines literal text replacements applied to generated class comments. |
| `method_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines literal text replacements applied to generated method comments. |
| `parameter_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines literal text replacements applied to generated method parameter comments. |

## CppHTTPOperationService Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `service` | string | Is the proto service name referenced by google.cloud.operation_service. |
| `include_header` | string | Is the protobuf header path defining the operation request messages. |
| `get_operation_request_type` | string | Is the fully qualified C++ type of the get-operation request message. |
| `cancel_operation_request_type` | string | Is the fully qualified C++ type of the cancel-operation request message. |
| `operation_path_template` | string | Is the REST URL path template used to poll and cancel operations. |
| `documentation_url` | string | Is the URL emitted for Long Running Operation links in generated Doxygen comments. Defaults to https://google.aip.dev/151. |

## CppIdempotencyOverride Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `rpc_name` | string | Is the service-qualified RPC name (e.g., "Service.Method"). |
| `idempotency` | string | Is either "IDEMPOTENT" or "NON_IDEMPOTENT". |

## CppLibrary Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `clang_format_config` | string | Overrides the default clang-format configuration file path for this library. |
| `local_proto_path` | string | Is the root directory for local proto files (for example, "." for golden integration tests or "googleapis/gapic-showcase/schema" for showcase). |
| `namespace_root` | string | Specifies an optional root path prefix relative to which C++ namespaces are derived from service product paths (for example, "generator/integration_tests"). When omitted, namespaces are derived relative to "google/cloud/". |
| `omit_doc_dir` | bool | Skips generating the library doc/*.dox files. |
| `omit_install_directories` | bool | Excludes this library's services from ci/etc/expected_install_directories. |
| `omit_mocks_install_directory` | bool | Excludes this library's ./lib64/cmake/google_cloud_cpp_<library>_mocks entry from ci/etc/expected_install_directories while keeping any include mock paths. |
| `generate_scaffold` | bool (optional) | Overrides CppDefault.GenerateScaffold to control whether library scaffold files (README.md, BUILD.bazel, CMakeLists.txt, doc/main.dox) are generated without quickstart samples. |
| `bazel_deps` | list of string | Overrides the auto-discovered googleapis_deps list in generated BUILD.bazel files. |
| `additional_bazel_deps` | list of string | Specifies additional_deps passed to cc_gapic_library in generated BUILD.bazel files. |
| `cross_lib_deps` | list of string | Specifies CROSS_LIB_DEPS passed to google_cloud_cpp_add_gapic_library in generated CMakeLists.txt files. |
| `class_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines library-level literal text replacements applied to generated class comments. |
| `method_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines library-level literal text replacements applied to generated method comments. |
| `parameter_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines library-level literal text replacements applied to generated method parameter comments. |
| `acronyms` | list of string | Lists CamelCase tokens treated as single words when converting service names to snake_case file prefixes and environment variables (e.g., "BigQuery"). |
| `http_operation_services` | list of [CppHTTPOperationService](#cpphttpoperationservice-configuration) (optional) | Configures polling and cancellation for custom HTTP long-running operation services referenced by google.cloud.operation_service. |
| `pagination_overrides` | list of [CppPaginationOverride](#cpppaginationoverride-configuration) (optional) | Configures non-AIP-4233 pagination targets for RPCs using max_results and page_token / next_page_token. |
| `services` | list of [CppService](#cppservice-configuration) (optional) | Lists the protobuf service targets generated for this library. |

## CppPaginationOverride Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `field_name` | string | Is the repeated response field containing paginated items. |
| `message_type` | string | Is the fully qualified protobuf message type of items in FieldName. |

## CppService Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `service_proto_path` | string | Is the path to the service proto file relative to its proto source root (e.g., "google/cloud/secretmanager/v1/service.proto"). |
| `product_path` | string | Is the output directory relative to the repository root (e.g., "google/cloud/secretmanager/v1"). |
| `copyright_year` | string | Is the initial copyright year emitted in generated file license headers. |
| `additional_proto_files` | list of string | Lists additional .proto files whose services are also generated alongside ServiceProtoPath. |
| `omitted_services` | list of string | Lists service names (short or fully qualified) in the proto file to skip during generation. |
| `omitted_rpcs` | list of string | Lists RPC names (bare, service-qualified, or signature-qualified) omitted from synchronous generation. |
| `gen_async_rpcs` | list of string | Lists RPC names for which asynchronous client methods are generated. |
| `retryable_status_codes` | list of string | Lists gRPC status codes (optionally service-qualified) treated as retryable transient errors. |
| `omit_retry_traits` | bool | Omits generating the *_retry_traits.h header when retry traits are provided by handwritten code. |
| `omit_client` | bool | Skips generating the *Client class, samples, and sources files. |
| `omit_connection` | bool | Skips generating the *Connection class and its supporting policies, mocks, options, and decorators. |
| `omit_stub_factory` | bool | Skips generating the default gRPC stub factory files. |
| `omit_streaming_updater` | bool | Omits the default streaming updater loop so a handwritten streaming implementation can be supplied. |
| `omit_repo_metadata` | bool | Skips generating .repo-metadata.json for this service. |
| `generate_round_robin_decorator` | bool | Generates the round-robin stub decorator pair. |
| `generate_rest_transport` | bool | Generates REST transport connection and stub files. |
| `generate_grpc_transport` | bool (optional) | Controls whether gRPC transport files are generated. Defaults to true when omitted. |
| `experimental` | bool | Adds an ExperimentalTag parameter to generated client and connection constructors. |
| `experimental_operation_context` | bool | Threads an OperationContext parameter through generated stub and long-running operation methods. |
| `preserve_proto_field_names_in_json` | bool | Preserves snake_case proto field names in REST JSON serialization instead of converting to camelCase. |
| `proto_file_source` | string | Identifies the root containing ServiceProtoPath: "googleapis" (default), "discovery_document", "local", or "showcase". |
| `endpoint_location_style` | string | Controls Make*Connection overloads: "LOCATION_INDEPENDENT" (default), "LOCATION_DEPENDENT", "LOCATION_DEPENDENT_COMPAT", or "LOCATION_OPTIONALLY_DEPENDENT". |
| `service_endpoint_env_var` | string | Overrides the environment variable name used to override the default service endpoint. |
| `emulator_endpoint_env_var` | string | Specifies the environment variable name used to configure an emulator endpoint. |
| `service_config_yaml` | string | Overrides the path to the service config YAML file. |
| `service_name_mapping` | map[string]string | Maps proto service names to generated C++ service names. |
| `service_name_to_comment` | map[string]string | Maps effective C++ service names to replacement class documentation comments. |
| `idempotency_overrides` | list of [CppIdempotencyOverride](#cppidempotencyoverride-configuration) (optional) | Overrides the default idempotency classification for specific RPCs. |
| `bespoke_methods` | list of [CppBespokeMethod](#cppbespokemethod-configuration) (optional) | Declares additional handwritten methods surfaced on generated client and connection classes. |
| `disable_opentelemetry_tracing` | bool | Sets OpenTelemetryTracingOption to false in generated option defaults. |
| `merge_options_fn` | string | Overrides the MergeOptions helper function called by generated client constructors (e.g., "bigtable_internal::MergeOptions"). |
| `merge_options_header` | string | Specifies an additional header included when MergeOptionsFn is customized (e.g., "google/cloud/bigtable/options.h"). |
| `class_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines service-level literal text replacements applied to generated class comments. |
| `method_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines service-level literal text replacements applied to generated method comments. |
| `parameter_comment_substitutions` | list of [CppCommentSubstitution](#cppcommentsubstitution-configuration) (optional) | Defines service-level literal text replacements applied to generated method parameter comments. |
| `acronyms` | list of string | Lists service-level CamelCase tokens treated as single words when converting service names to snake_case. |
| `http_operation_services` | list of [CppHTTPOperationService](#cpphttpoperationservice-configuration) (optional) | Lists service-level custom HTTP long-running operation service configurations. |
| `pagination_overrides` | list of [CppPaginationOverride](#cpppaginationoverride-configuration) (optional) | Lists service-level non-AIP-4233 pagination targets. |

## DartPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `api_keys_environment_variables` | string | Is a comma-separated list of environment variable names that can contain API keys (e.g., "GOOGLE_API_KEY,GEMINI_API_KEY"). |
| `dependencies` | string | Is a comma-separated list of dependencies. |
| `dev_dependencies` | string | Is a comma-separated list of development dependencies. |
| `extra_imports` | string | Is additional imports to include in the generated library. |
| `include_list` | list of string | Is a list of proto files to include (e.g., "date.proto", "expr.proto"). |
| `issue_tracker_url` | string | Is the URL for the issue tracker. |
| `library_path_override` | string | Overrides the library path. |
| `name_override` | string | Overrides the package name |
| `packages` | map[string]string | Maps Dart package names to version constraints. Keys are in the format "package:googleapis_auth" and values are version strings like "^2.0.0". These are merged with default settings, with library settings taking precedence. |
| `part_file` | string | Is the path to a part file to include in the generated library. |
| `prefixes` | map[string]string | Maps protobuf package names to Dart import prefixes. Keys are in the format "prefix:google.protobuf" and values are the prefix names. These are merged with default settings, with library settings taking precedence. |
| `protos` | map[string]string | Maps protobuf package names to Dart import paths. Keys are in the format "proto:google.api" and values are import paths like "package:google_cloud_api/api.dart". These are merged with default settings, with library settings taking precedence. |
| `readme_after_title_text` | string | Is text to insert in the README after the title. |
| `readme_quickstart_text` | string | Is text to use for the quickstart section in the README. |
| `repository_url` | string | Is the URL to the repository for this package. |
| `sdk_version` | string | Is the Dart SDK version constraint for the package (e.g., "^3.9.0" or ">=3.9.0 <5.0.0"). This must be set in the default configuration. |
| `skipped_ids` | list of string | Is a list of proto IDs to skip in generation. |
| `supports_sse` | bool | Indicates whether the target API supports Server-Sent Events (SSE) for methods where `ServerSideStreaming` is `true`. |
| `title_override` | string | Overrides the API title. |
| `version` | string | Is the version of the dart package. |

## DotnetCsproj Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `snippets` | [DotnetCsprojSnippets](#dotnetcsprojsnippets-configuration) (optional) | Contains XML fragments for .csproj files. |
| `integration_tests` | [DotnetCsprojSnippets](#dotnetcsprojsnippets-configuration) (optional) | Contains configuration for integration test projects. |

## DotnetCsprojSnippets Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `embedded_resources` | list of string | Is a list of glob patterns for embedded resources. |

## DotnetPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `additional_service_descriptors` | list of string | Is a list of extra service descriptors to include. |
| `csproj` | [DotnetCsproj](#dotnetcsproj-configuration) (optional) | Contains configuration for .csproj file generation and overrides. |
| `dependencies` | map[string]string | Maps NuGet package IDs to version strings. |
| `generator` | string | Overrides the default generator (e.g., "proto"). |
| `package_group` | list of string | Lists packages that must be released together. |
| `postgeneration` | list of [DotnetPostgeneration](#dotnetpostgeneration-configuration) (optional) | Contains post-generation shell commands or extra protos. |
| `pregeneration` | list of [DotnetPregeneration](#dotnetpregeneration-configuration) (optional) | Contains declarative proto mutations. |

## DotnetPostgeneration Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `run` | string | Is a shell command to execute. |
| `extra_proto` | string | Is an extra proto file to compile. |

## DotnetPregeneration Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `rename_message` | [DotnetRenameMessage](#dotnetrenamemessage-configuration) (optional) | Renames a message. |
| `remove_field` | [DotnetRemoveField](#dotnetremovefield-configuration) (optional) | Removes a field from a message. |
| `rename_rpc` | [DotnetRenameRPC](#dotnetrenamerpc-configuration) (optional) | Renames an RPC. |

## DotnetRemoveField Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `message` | string |  |
| `field` | string |  |

## DotnetRenameMessage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `from` | string |  |
| `to` | string |  |

## DotnetRenameRPC Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `from` | string |  |
| `to` | string |  |
| `wire_name` | string |  |

## GoAPI Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `client_package` | string | Is the package name of the generated client. |
| `diregapic` | bool | Indicates whether generation uses DIREGAPIC (Discovery REST GAPICs). This is typically false. Used for the GCE (compute) client. |
| `disabled_generator_features` | list of string | Provides a mechanism for disabling generator features at the API level. These features will be disabled if both specified in EnabledGeneratorFeatures and DisabledGeneratorFeatures. |
| `enabled_generator_features` | list of string | Provides a mechanism for enabling generator features at the API level. |
| `import_path` | string | Is the Go import path for the API. |
| `internal_copies` | list of [GoInternalCopy](#gointernalcopy-configuration) (optional) | Lists private copies of the API's messages to generate into internal Go packages, so that an additional protoc plugin can run on each copy without its output becoming part of the public API surface. Each copy is generated from the proto files in the API directory, without services, under a renamed proto package so that it can be linked beside the public package. Copies require the open protobuf API level. A copy directory holds generated code only and is removed entirely before regeneration, so handwritten code must live outside it. |
| `nested_protos` | list of string | Is a list of nested proto files. |
| `no_metadata` | bool | Indicates whether to skip generating gapic_metadata.json. This is typically false. |
| `no_snippets` | bool | Indicates whether to skip generating snippets. This is typically false. |
| `proto_api_level` | string | Allows direct control of protobuf plugin's code generation level. Values allowed are API_OPEN, API_HYBRID, and API_OPAQUE. The default is unset, which relies on proto file annotations. More info: https://protobuf.dev/reference/go/opaque-migration/ |
| `proto_only` | bool | Determines whether to generate a Proto-only client. A proto-only client does not define a service in the proto files. |
| `proto_package` | string | Is the proto package name. |

## GoInternalCopy Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `import_path` | string | Is the Go import path of the copy, relative to cloud.google.com/go, in canonical form and inside the library's own module. It must contain an "internal" path element so that the copy cannot be imported by users of the library, and must not overlap the directory of another copy or of a generated client. Existing symlinks below the library output directory are rejected before generation. |
| `plugin` | string | Is the required additional protoc plugin, without the "protoc-gen-" prefix, for example "go-vtproto". The binary is looked up in the Go tool bin directory, then on the PATH. Declare its Go module under tools.go. The name must contain only letters, digits, "-", or "_". |
| `plugin_options` | list of string | Are passed as `--<plugin>_opt` values. The plugin must write its output next to protoc-gen-go's, under the Go import path. Layout options `paths=`, `module=`, and `M<file>=` import mappings are rejected, including in comma-separated parameter lists. |
| `proto_package` | string | Is the proto package of the copy. It must be a valid proto package name that differs from the proto package of the API and of every other copy. |

## GoModule Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `delete_generation_output_paths` | list of string | Is a list of paths to delete before generation. |
| `module_path_version` | string | Is the version of the Go module path. |
| `nested_module` | string | Is the name of a nested module directory. |

## JavaAPI Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `monolithic` | bool | Indicates whether to merge all modules (proto, grpc, gapic) into a single directory. This is currently only used for the grafeas library to maintain its legacy code structure. |
| `additional_protos` | list of [AdditionalProto](#additionalproto-configuration) (optional) | Is a list of additional proto files to include in generation. By default, these files are used purely as compilation dependencies for the GAPIC generator. Note: google/cloud/common_resources.proto is included by default unless OmitCommonResources is set to true. |
| `omit_common_resources` | bool | Indicates whether to omit the default inclusion of google/cloud/common_resources.proto. |
| `excluded_protos` | list of string | Is a list of proto files to exclude from generation. It expects the full path starting from the root of the googleapis directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto"). |
| `gapic_artifact_id_override` | string | Overrides the artifact ID for the GAPIC module. It determines the module's directory name and is used to derive proto and gRPC artifact IDs if they are not explicitly overridden. |
| `grpc_artifact_id_override` | string | Overrides the artifact ID for the gRPC module. The artifact ID is also used as the name for the module's directory. |
| `proto_artifact_id_override` | string | Overrides the artifact ID for the proto module. The artifact ID is also used as the name for the module's directory. |
| `generate_gapic` | bool (optional) | Indicates whether to generate the GAPIC client surface. Defaults to true. |
| `generate_proto` | bool (optional) | Indicates whether to generate proto module. Defaults to true. If set to false, should also set generate_resource_names to false. |
| `generate_grpc` | bool (optional) | Indicates whether to generate grpc module. Defaults to true. TODO(https://github.com/googleapis/librarian/issues/6066): remove after this is resolved |
| `generate_resource_names` | bool (optional) | Indicates whether to extract resource names from the GAPIC phase. Defaults to true. |
| `copy_files` | list of [JavaFileCopy](#javafilecopy-configuration) (optional) | Is a list of file copies to perform after generation. It applies to files in the GAPIC module. |
| `samples` | bool (optional) | Determines whether to generate samples for the API, default is true when omitted. |

## JavaDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `custom_group_ids` | map[string]string | Maps API path prefixes (e.g., "google/shopping") to their corresponding Maven Group IDs (e.g., "com.google.shopping"). Use this to override the default "com.google.cloud" Group ID for specific API paths (e.g., maps, ads, shopping). |
| `libraries_bom_version` | string | Is the version of the libraries-bom to use for Java. This must be set in the default configuration. |
| `min_java_version` | int | Is the minimum Java version required, used only in README generation. Defaults to 8 if unspecified. |

## JavaFileCopy Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `source` | string | Is the source path relative to the generated GAPIC module directory (e.g., "src/main/java/com/google/storage/v2/gapic_metadata.json"). These paths are used before restructuring the output into Maven modules. |
| `destination` | string | Is the destination path relative to the generated GAPIC module directory. These paths are used before restructuring the output into Maven modules. |

## JavaModule Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `alternate_headers` | string | Is the path to a file containing alternate license header text. |
| `api_id_override` | string | Is the ID of the API (e.g., "pubsub.googleapis.com"), allows the "api_id" field in .repo-metadata.json to be overridden. Defaults to "{library.api_shortname}.googleapis.com". |
| `api_description_override` | string | Allows the "api_description" field in .repo-metadata.json to be overridden. |
| `api_shortname_override` | string | Allows the "api_shortname" field in .repo-metadata.json to be overridden. |
| `artifact_id` | string | Is the Maven artifact ID. |
| `client_documentation_override` | string | Allows the "client_documentation" field in .repo-metadata.json to be overridden. |
| `codeowner_team` | string | Is the GitHub team that owns the code. |
| `excluded_poms` | list of string | Is a list of artifact ids, whose module should be excluded when updating pom.xml and are omitted when counting new modules. |
| `group_id` | string | Is the Maven group ID, defaults to "com.google.cloud". |
| `issue_tracker_override` | string | Allows the "issue_tracker" field in .repo-metadata.json to be overridden. |
| `released_version` | string | Is the last released version of the library. If omitted, it will be derived from the library version. Note: It assumes a minor bump from the previous '.0' version (e.g., '1.2.0-SNAPSHOT' -> '1.1.0') and does not support deriving previous patch releases (e.g., '1.1.1'). |
| `library_type_override` | string | Allows the "library_type" field in .repo-metadata.json to be overridden. |
| `name_pretty_override` | string | Allows the "name_pretty" field in .repo-metadata.json to be overridden. |
| `product_documentation_override` | string | Allows the "product_documentation" field in .repo-metadata.json to be overridden. |
| `recommended_package` | string | Is the recommended package name. |
| `billing_not_required` | bool | Indicates whether the API does NOT require billing. This is typically false. |
| `rest_documentation` | string | Is the URL for the REST documentation. |
| `rpc_documentation` | string | Is the URL for the RPC documentation. |
| `transport_override` | string | Allows the "transport" field in .repo-metadata.json to be overridden. TODO(https://github.com/googleapis/librarian/issues/5561): investigate and determine if can remove |
| `skip_pom_updates` | bool | Indicates whether to skip updating pom.xml files. TODO(https://github.com/googleapis/librarian/issues/5277): re-evaluate together with ExcludedPOMs |
| `skip_api_id` | bool | Indicates whether to skip adding api_id to .repo-metadata.json. |

## NodejsAPI Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `additional_protos` | list of string | Is a list of additional proto files to include in generation. |
| `diregapic` | bool | Indicates whether generation uses DIREGAPIC (Discovery REST GAPICs). This is typically false. Used for the GCE (compute) client. |
| `exclude_protos` | list of string | Is a list of proto files to exclude from generation. It expects the full path starting from the root of the googleapis directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto"). |
| `mixins` | string | Controls mixin behavior for this API (e.g., "none" to disable). When set, this overrides the package-level mixins setting. |
| `omit_common_resources` | bool | Indicates whether to omit the default inclusion of google/cloud/common_resources.proto. |
| `path` | string | Is the source path. |

## NodejsDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `custom_package_prefixes` | map[string]string | Maps API path prefixes to their npm package prefixes. Values can be:<br>- An npm scope (e.g., "google/shopping/merchant": "@google-shopping"): the remainder path becomes the package name (e.g., "@google-shopping/accounts").<br>- An npm scope with a partial package name (e.g., "google/area120": "@google/area120"): the remainder path is appended with a hyphen (e.g., "@google/area120-tables").<br>- An npm scope with a full package name (e.g., "google/chat": "@google-apps/chat"): used as-is when there is no remainder path (e.g., "@google-apps/chat"). |

## NodejsPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `additional_protos` | list of string | Is a list of additional proto files to include in generation. This can be overridden at the API level. |
| `bundle_config` | string | Is the path to a GAPIC bundle config file. |
| `default_version` | string | Is the default version of the API to use. When omitted, the version in the first API path is used. |
| `dependencies` | map[string]string | Maps npm package names to version constraints. |
| `esm` | bool | Indicates that generation should produce ES Modules (ESM) outputs. |
| `extra_protoc_parameters` | list of string | Is a list of extra parameters to pass to protoc. |
| `handwritten_layer` | bool | Indicates the library has a handwritten layer on top of the generated code. |
| `main_service` | string | Is the name of the main service for libraries with a handwritten layer. |
| `package_name` | string | Is the npm package name (e.g., "@google-cloud/access-approval"). For standard Google Cloud libraries ("google-cloud-*"), it is automatically derived as "@google-cloud/<suffix>" if omitted. For non-cloud libraries, this is required and must be configured explicitly or populated during "librarian add". |
| `client_documentation_override` | string | Allows the client_documentation field in .repo-metadata.json to be overridden from the default that's inferred. |
| `metadata_name_override` | string | Allows the name field in .repo-metadata.json to be overridden. |
| `name_pretty_override` | string | Allows the name_pretty field in .repo-metadata.json to be overridden. |

## PHPAPI Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `additional_protos` | list of string | Is a list of additional proto files to include in generation. |
| `common_resources` | bool (optional) | Indicates whether to include common resources in generation. Must be configured either globally or per-API. |
| `excluded_protos` | list of string | Is a list of proto files to exclude from generation. It expects the full path starting from the root of the googleapis directory (e.g., "google/cloud/aiplatform/v1/schema/io_format.proto"). |
| `gapic_yaml` | string | Is the GAPIC YAML configuration file, if provided. It expects the path relative to the config root or the googleapis directory (e.g., "google/cloud/aiplatform/v1/aiplatform_gapic.yaml"). |
| `generate_gapic` | bool (optional) | Indicates whether to generate the GAPIC client surface. Defaults to true. |
| `proto_package` | string | Overrides the derived proto package for the API. |
| `samples` | bool (optional) | Determines whether to generate samples for the API. Default to true when omitted. |
| `staging_subdir` | string | Is the subdirectory in staging where the generated files should be placed. |

## PHPDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `common_resources` | bool (optional) | Indicates whether to include common resources in generation. Must be configured either globally or per-API. |

## PythonDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `allowed_namespaces` | list of string | Contains the list of allowed GAPIC namespaces. If empty, all namespaces are allowed. |
| `common_gapic_paths` | list of string | Contains paths which are generated for any package containing a GAPIC API. These are relative to the package's output directory, and the string "{neutral-source}" is replaced with the path to the version-neutral source code (e.g. "google/cloud/run"). If a library defines its own common_gapic_paths, they will be appended to the defaults. |
| `library_type` | string | Is the type to emit in .repo-metadata.json. |

## PythonPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| (embedded) | [PythonDefault](#pythondefault-configuration) |  |
| `opt_args_by_api` | map[string][]string | Contains additional options passed to the generator. In each entry, the key is the API path and the value is the list of options to pass when generating that API. Example: {"google/cloud/secrets/v1beta": ["python-gapic-name=secretmanager"]} |
| `proto_only_apis` | list of string | Contains the list of API paths which are proto-only, so should use regular protoc Python generation instead of GAPIC. |
| `client_documentation_override` | string | Allows the client_documentation field in .repo-metadata.json to be overridden from the default that's inferred. TODO(https://github.com/googleapis/librarian/issues/4175): reduce uses of this field to only cases where it's really needed. |
| `issue_tracker_override` | string | Allows the issue_tracker field in .repo-metadata.json to be overridden, to reduce diffs while migrating. TODO(https://github.com/googleapis/librarian/issues/4175): remove this field. |
| `metadata_name_override` | string | Allows the name in .repo-metadata.json (which is also used as part of the client documentation URI) to be overridden. By default, it's the package name, but older packages use the API short name instead. |
| `default_version` | string | Is the default version of the API to use. When omitted, the version in the first API path is used. |

## RubyAPI Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `additional_protos` | list of string | Is a list of additional proto files to include in generation. |
| `delete_generation_output_paths` | list of string | Is a list of directory paths relative to the output directory to delete after generation. |
| `ruby_cloud_opts` | [RubyCloudOpts](#rubycloudopts-configuration) (optional) | Contains options passed to the Ruby Cloud GAPIC generator as the `--ruby_cloud_opt` option. |

## RubyCloudOpts Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `ruby-cloud-env-prefix` | string | Is the environment variable prefix. |
| `ruby-cloud-extra-dependencies` | string | Contains extra runtime dependencies to the .gemspec file. |
| `ruby-cloud-factory-method-suffix` | string | Appends a suffix to client constructor helper methods. |
| `ruby-cloud-gem-name` | string | Overrides the gem name for multi-wrapper sub-gem generation. |
| `ruby-cloud-gem-namespace` | string | Is the root Ruby namespace. |
| `ruby-cloud-generic-endpoint` | bool | Specifies whether the client is for a generic endpoint service without a fixed default host or default credentials. |
| `ruby-cloud-migration-version` | string | Specifies the gem version milestone at which the library was migrated to GAPIC, generating a migration section in the README file. |
| `ruby-cloud-namespace-override` | string | Overrides token / segment replacements applied across all generated module & class paths. |
| `ruby-cloud-path-override` | string | Overrides file/directory paths under lib/ and proto_docs/. |
| `ruby-cloud-renamed-from` | string | Specifies the former gem name when a wrapper gem has been renamed (e.g. google-cloud-run for google-cloud-run-client). |
| `ruby-cloud-service-override` | string | Overrides generated service class names when proto package service names don't match desired Ruby conventions. |
| `ruby-cloud-title` | string | Overrides the gem title. |
| `ruby-cloud-wrapper-gem-override` | string | Overrides a versioned client gem to a custom non-standard main wrapper gem name. |
| `ruby-cloud-wrapper-of` | string | Overrides the wrapper-of option for multi-wrapper sub-gem generation. |
| `ruby-cloud-yard-strict` | string | Enables or disables strict YARD syntax checks during generation. |

## RubyPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `delete_generation_output_paths` | list of string | Is a list of paths relative to the output directory to delete after generation. |
| `toys_tasks` | list of string | Is a list of toys tasks to execute after generation. |
| `wrapper_of` | list of string | Contains the API versions (e.g. "v1:0.29") of versioned libraries that this library wraps. |

## RustCrate Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| (embedded) | [RustDefault](#rustdefault-configuration) |  |
| `modules` | list of [RustModule](#rustmodule-configuration) (optional) | Specifies generation targets for veneer crates. Each module defines a source proto path, output location, and template to use. |
| `per_service_features` | bool | Enables per-service feature flags. |
| `module_path` | string | Is the module path for the crate. |
| `template_override` | string | Overrides the default template. |
| `package_name_override` | string | Overrides the package name. |
| `root_name` | string | Is the root name for the crate. |
| `default_features` | list of string | Is a list of default features to enable. |
| `include_list` | list of string | Is a list of proto files to include (e.g., "date.proto", "expr.proto"). |
| `included_ids` | list of string | Is a list of IDs to include. |
| `skipped_ids` | list of string | Is a list of IDs to skip. |
| `disabled_clippy_warnings` | list of string | Is a list of clippy warnings to disable. |
| `handwritten_surface` | string | Indicates whether the crate or specific services have a handwritten surface. Accepts "true" for all services, or a comma-separated list of service IDs. |
| `extensible_builders` | list of string | Is a list of method IDs whose generated request builders expose pub(crate) internals. |
| `has_veneer` | bool | Indicates whether the crate has a veneer. |
| `routing_required` | bool | Indicates whether routing is required. |
| `include_grpc_only_methods` | bool | Indicates whether to include gRPC-only methods. |
| `idempotency_hook` | string | Configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch. |
| `include_streaming_methods` | bool | Indicates whether to include gRPC streaming methods. |
| `post_process_protos` | string | Indicates whether to post-process protos. |
| `documentation_overrides` | list of [RustDocumentationOverride](#rustdocumentationoverride-configuration) | Contains overrides for element documentation. |
| `pagination_overrides` | list of [RustPaginationOverride](#rustpaginationoverride-configuration) | Contains overrides for pagination configuration. |
| `message_module_name_overrides` | map[string]string | Contains codec-level overrides for message module names in model.rs. |
| `name_overrides` | string | Contains codec-level overrides for type and service names. |
| `discovery` | RustDiscovery (optional) | Contains discovery-specific configuration for LRO polling. |
| `quickstart_service_override` | string | Overrides the default heuristically selected service for the package-level quickstart. |
| `internal_modules` | list of string | Is a list of kept extra modules that should have pub(crate) visibility instead of pub. |

## RustDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `package_dependencies` | list of [RustPackageDependency](#rustpackagedependency-configuration) (optional) | Is a list of default package dependencies. These are inherited by all libraries. If a library defines its own package_dependencies, the library-specific ones take precedence over these defaults for dependencies with the same name. |
| `disabled_rustdoc_warnings` | list of string | Is a list of rustdoc warnings to disable. |
| `generate_setter_samples` | string | Indicates whether to generate setter samples. |
| `generate_rpc_samples` | string | Indicates whether to generate RPC samples. |
| `resource_name_heuristic` | bool (optional) | Indicates whether to apply heuristics to identify and generate resource names. |
| `allow_grpc_any_fields` | list of string | Is a list of protobuf field IDs with google.protobuf.Any permitted in gRPC/streaming RPCs (their fields will be dropped in prost conversion). |
| `grpc_client` | string | Is the Rust type used for the inner gRPC client in generated transports. Defaults to "gaxi::grpc::Client". |
| `default_transport` | string | Specifies the default transport protocol for unary methods ("grpc" or "http"). Defaults to "http". |

## RustDocumentationOverride Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `id` | string | Is the fully qualified element ID (e.g., .google.cloud.dialogflow.v2.Message.field). |
| `match` | string | Is the text to match in the documentation. |
| `replace` | string | Is the replacement text. |

## RustModule Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `grpc_client` | string | Is the Rust type used for the inner gRPC client in generated transports. This overrides the crate-level setting. Defaults to "gaxi::grpc::Client". |
| `disabled_rustdoc_warnings` | yaml.StringSlice | Specifies rustdoc lints to disable. An empty slice explicitly enables all warnings. |
| `default_transport` | string | Specifies the default transport protocol for unary methods ("grpc" or "http"). This overrides the crate-level setting. |
| `documentation_overrides` | list of [RustDocumentationOverride](#rustdocumentationoverride-configuration) | Contains overrides for element documentation. |
| `generate_setter_samples` | string | Indicates whether to generate setter samples. |
| `generate_rpc_samples` | string | Indicates whether to generate RPC samples. |
| `has_veneer` | bool | Indicates whether this module has a handwritten wrapper. |
| `included_ids` | list of string | Is a list of proto IDs to include in generation. |
| `include_grpc_only_methods` | bool | Indicates whether to include gRPC-only methods. |
| `idempotency_hook` | string | Configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch. |
| `include_list` | yaml.StringSlice | Is a list of proto files to include (e.g., "date.proto", "expr.proto"). |
| `include_streaming_methods` | bool | Indicates whether to include gRPC streaming methods. |
| `handwritten_surface` | string | Indicates whether the module or specific services have a handwritten surface. Accepts "true" for all services, or a comma-separated list of service IDs. |
| `internal_builders` | bool | Indicates whether generated builders should be internal to the crate. |
| `extensible_builders` | list of string | Is a list of method IDs whose generated request builders expose pub(crate) internals. |
| `module_path` | string | Is the Rust module path for converters (e.g., "crate::generated::gapic::model"). |
| `module_roots` | map[string]string |  |
| `message_module_name_overrides` | map[string]string | Contains codec-level overrides for message module names in model.rs. |
| `name_overrides` | string | Contains codec-level overrides for type and service names. |
| `output` | string | Is the directory where generated code is written (e.g., "src/storage/src/generated/gapic"). |
| `post_process_protos` | string | Contains code to post-process generated protos. |
| `resource_name_heuristic` | bool (optional) | Indicates whether to apply heuristics to identify and generate resource names. This overrides the crate-level setting. |
| `root_name` | string | Is the key for the root directory in the source map. It overrides the default root, googleapis, used by the rust+prost generator. |
| `routing_required` | bool | Indicates whether routing is required. |
| `service_config` | string | Is the path to the service config file. |
| `skipped_ids` | list of string | Is a list of proto IDs to skip in generation. |
| `specification_format` | string | Overrides the library-level specification format. |
| `api_path` | string | Is the proto path to generate from (e.g., "google/storage/v2"). |
| `template` | string | Specifies which generator template to use. Valid values: "grpc-client", "http-client", "prost", "convert-prost", "mod", "storage". |

## RustPackageDependency Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the dependency name. It is listed first so it appears at the top of each dependency entry in YAML. |
| `ignore` | bool | Prevents this package from being mapped to an external crate. When true, references to this package stay as `crate::` instead of being mapped to the external crate name. This is used for self-referencing packages like location and longrunning. |
| `package` | string | Is the package name. |
| `source` | string | Is the dependency source. |
| `feature` | string | Is the feature name for the dependency. |
| `force_used` | bool | Forces the dependency to be used even if not referenced. |
| `used_if` | string | Specifies a condition for when the dependency is used. |

## RustPaginationOverride Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `id` | string | Is the fully qualified method ID (e.g., .google.cloud.sql.v1.Service.Method). |
| `item_field` | string | Is the name of the field used for items. |

## SwiftDefault Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `dependencies` | list of [SwiftDependency](#swiftdependency-configuration) | Is a list of package dependencies. |
| `default_version` | string | The default version for new libraries. |

## SwiftDependency Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the module imported from the dependency.<br><br>Examples:<br>- to import `Logging` from the `swift-log` package, create a dependency: {name: "Logging", version: "1.14.0", url: "https://github.com/apple/swift-log"},<br>- to import `GoogleIamV1` from the `swift-google-iam-v1` package. {name: "GoogleIamV1", path: "generated/swift-google-iam-v1"} |
| `path` | string | Configures the path for local (to the monorepo) packages.<br><br>For example, the authentication package definition will set this to `packages/auth`, which would generate the following snippet in the `Package.swift` files:<br><br>``` .package(path: "../../packages/auth") ``` |
| `url` | string | Configures the `url:` parameter in the package definition.<br><br>For example, `https://github.com/apple/swift-protobuf` would generate the following snippet in the `Package.swift` files:<br><br>``` .package(url: "https://github.com/apple/swift-protobuf") ``` |
| `version` | string | Configures the minimum version for external package definitions.<br><br>For example, if the `swift-protobuf` package used `1.36.1`, then the codec would generate the following snippet in the `Package.swift` files:<br><br>``` .package(url: "https://github.com/apple/swift-protobuf", from: "1.36.1") ``` |
| `required_by_services` | bool | Is true if this dependency is required by packages with services.<br><br>This will be set for the `gax` library and the `auth` library. Maybe more if we split the HTTP and gRPC clients into separate libraries. |
| `api_package` | string | Is the name of the API package provided by this library.<br><br>In Swift a package contains at most one channel for one API. For packages that implement an API, this field contains the name of the package in the specification language of that API. At the moment this is only used by Protobuf-based APIs, as OpenAPI and discovery doc APIs are self-contained.<br><br>Note that some packages, for example `auth` and `gax`, do not implement APIs. This field is empty for such libraries.<br><br>Examples:<br>- The `GoogleWKT` package will set this to `google.cloud.protobuf`.<br>- The `GoogleCloudLocation` package will set this to `google.cloud.location`. |
| `spi` | string | If set, the dependency requires an `@_spi(...)` attribute. |

## SwiftModule Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `output` | string | Is the directory where generated code is written (e.g., "Tests/ProtoJSON/generated"). |
| `service_config` | string | Is the path to the service config file (e.g., "google/storage/control/v2/storage_v2.yaml"). |
| `api_path` | string | Is the proto path to generate from (e.g., "google/storage/v2"). |
| `module_type` | string | Is the type of module to generate (e.g., "swift-protobuf", "convert-swift", or empty/"default" for standard GAPIC). |
| `include_list` | list of string | Is a subset of proto files under the target API path to include. This is typically reserved for special cases to avoid generating unused/dead code. For example, in Storage we need Protobuf gencode for a subset of the protos in the google/type directory. This code is private to the package (google-cloud-storage in Rust, GoogleCloudStorage in Swift). All other files in google/type would be dead code. |
| `included_ids` | list of string | Is a list of proto IDs to include in generation for this module. If set, only these IDs and their dependencies are generated. |
| `skipped_ids` | list of string | Is a list of proto IDs to skip in generation for this module. |
| `module_path` | string | Is the module import path or target containing stubs (used by convert-swift and gRPC transports). |
| `name_overrides` | map[string]string | Contains codec-level overrides for service names for this module. |
| `idempotency_hook` | string | Configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch for this module. |

## SwiftPackage Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| (embedded) | [SwiftDefault](#swiftdefault-configuration) |  |
| `library_name_override` | string | Overrides the default library name.<br><br>In Swift, each GAPIC package consists of a single product (the library), which contains a single target and module name. For example, the package for the google/cloud/secretmanager/v1 API is called google-cloud-secretmanager-v1, and contains a single product: `GoogleCloudSecretManagerV1`, which in turn contains a single target and module of the same name.<br><br>To use the library applications use this import:<br><br>``` import GoogleCloudSecretManagerV1 ```<br><br>Normally the name is derived from:<br>- If the Protobuf namespace overrides for PHP, Ruby, and C# are consistent, sidekick uses this name.<br>- Otherwise, the name implied by the Protobuf package<br>- Or the package set in the service config yaml file |
| `include_list` | list of string | Is a subset of proto files under the target API path to include (e.g., ["date.proto", "expr.proto"]). |
| `included_ids` | list of string | Is a list of proto IDs to include in generation for the package. If set, only these IDs and their dependencies are generated. |
| `skipped_ids` | list of string | Is a list of proto IDs to skip in generation for the package. |
| `modules` | list of [SwiftModule](#swiftmodule-configuration) (optional) | Specifies generation targets for veneers and test packages.<br><br>Each module defines a source proto path, and output location. |
| `package_name_override` | string | Overrides the package name.<br><br>This may be useful if the protobuf package lacks the necessary prefixes, e.g. `grafeas.v1` may be published as `google-grafeas-v1` to match the other packages. |
| `name_overrides` | map[string]string | Contains codec-level overrides for service names (e.g., {".google.storage.v2.Storage": "StorageControl"}). |
| `per_service_traits` | bool | Enables per-service compile-time flags. |
| `default_traits` | list of string | Is a list of compile-time traits enabled by default. |
| `discovery` | SwiftDiscovery (optional) | Contains discovery-specific configuration for LRO polling. |
| `lro_any_converter` | string | Names the generated converter for the `Any` fields of `google.longrunning.Operation` (e.g. "StorageControlLROAnyConverter"), which converts long-running operation payloads by type URL. Cannot be combined with `per_service_traits`. |
| `quickstart_service_override` | string | Overrides the default heuristically selected service for the package-level quickstart. |
| `idempotency_hook` | string | Configures an opt-in method on the request struct to resolve and transform idempotency request options before dispatch. |

## SwiftTool Configuration

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | string | Is the tool name or binary name (e.g., "protoc-gen-swift", "protoc-gen-grpc-swift"). |
| `version` | string | Is the git tag or branch to install (e.g., "1.38.1", "1.23.0"). |
| `repo` | string | Is the git repository URL to fetch and build the tool from (e.g., "https://github.com/apple/swift-protobuf.git"). |
| `product` | string | Is the SwiftPM product name passed to `swift build --product <product>`. If omitted, `swift build -c release` builds default targets. |
| `local_path` | string | Is the path to a local Swift package directory.<br><br>When present, Version and Repo are ignored. This can be useful in tests, and to test tools under development. |
