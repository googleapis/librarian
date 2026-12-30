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

//go:generate go run -tags docgen ../../tool/cmd/docgen -cmd .

/*
Librarian manages Google Cloud client libraries. It runs a local workflow
that onboards new APIs, generates client code, bumps versions, publishes
releases, and tags release commits. Language-specific work, such as code
generation, building, and testing, is delegated to per-language tooling.

All behavior is driven by librarian.yaml at the root of the repository,
whose schema is documented at
https://github.com/googleapis/librarian/blob/main/doc/config-schema.md.

Usage:

	librarian <command> [arguments]

Global flags:

	--verbose, -v    enable verbose logging

# Read and write librarian.yaml configuration

Usage:

	librarian config [get|set] [path] [value]

# Get a configuration value

Usage:

	librarian config get [path] [value]

get retrieves configuration values from librarian.yaml.

Supported cases:

  - Librarian version:
    librarian config get version

  - Library name for a given API path:
    librarian config get libraries [api-path]

  - Source repository field (e.g., commit, version, sha256, dir, subpath):
    librarian config get sources.[source-name].[field-name]

# Set a configuration value

Usage:

	librarian config set [path] [value]

# Add a new client library

Usage:

	librarian add <api>

add registers a single API in librarian.yaml.

The <api> is a path within the configured googleapis source, such as
"google/cloud/secretmanager/v1". The library name and other defaults are
derived from the first API path using language-specific rules.

For Ruby, the library name is the gem name. A versioned API path, such as
"google/cloud/secretmanager/v1", gets its own library. Its name reuses the base
gem name of an existing version of the same service, or is otherwise derived
from the ruby_package option in the API's protos. An unversioned path, such as
"google/cloud/secretmanager", adds the wrapper library for an existing versioned
library.

If the API path should naturally be included in an existing library, and if the
language supports doing so, that library is modified. Otherwise, a new library
is created.

While release-please is responsible for library releases, the relevant
release-please configuration will be updated as necessary to onboard any new
library.

To add a preview client of an existing library, prefix the API path with
"preview/".

Examples:

	librarian add google/cloud/secretmanager/v1
	librarian add preview/google/cloud/secretmanager/v1beta

A typical librarian workflow for adding a new client library is:

	librarian add <api>            # onboard a new API into librarian.yaml
	librarian generate <library>   # generate the client library

# Offboard a decommissioned client library or API version

Usage:

	librarian offboard <library | api>

offboard decommissions an entire client library or removes a single
decommissioned API version from an existing library in librarian.yaml.

When given a library name (or <library>-preview), offboard marks that
library (or its preview variant) with offboarded: true and removes obsolete
API, generation, and skip configuration.

In languages with explicit tombstone support (Rust and Swift), running
librarian generate after offboarding replaces the library with a minimal
tombstone package without reading upstream protos, and the next release
publishes that tombstone once. In all other languages, offboarded libraries
are skipped during generation and release.

When given an API path (containing "/", or prefixed with "preview/"),
offboard removes that API path from any matching library (and its preview
variant). For libraries with other remaining APIs, only that API entry and
its per-API language settings (such as Python opt_args_by_api,
proto_only_apis, and Python or Node.js default_version) are updated. When
the removed API is the library's only configured API, the entire library is
marked offboarded: true.

Examples:

	librarian offboard google-cloud-beyondcorp-appconnections-v1
	librarian offboard google/shopping/merchant/accounts/v1beta
	librarian offboard preview/google/cloud/secretmanager/v1beta

A typical librarian workflow for offboarding a decommissioned library is:

	librarian offboard <library>   # mark library as offboarded in librarian.yaml
	librarian generate --all       # generate tombstone (Rust/Swift) or skip

# Generate a client library

Usage:

	librarian generate <library>

generate produces client library code from the APIs configured in
librarian.yaml.

The library name argument selects a single library to regenerate. Use the
--all flag to regenerate every library in the workspace instead. Exactly
one of <library> or --all must be provided.

Generation is delegated to the language-specific tooling configured in
librarian.yaml. Libraries marked with skip_generate are skipped.

Examples:

	librarian generate <library>   # regenerate one library
	librarian generate --all       # regenerate every library

Flags:

	--all       generate all libraries

A typical librarian workflow for regenerating every library against the
latest API definitions is:

	librarian update sources.googleapis
	librarian generate --all

# Install tool dependencies for a language

Usage:

	librarian install [language]

install installs the language-specific tools that librarian uses to
generate and build client libraries (for example, language SDKs and code
generators).

If [language] is omitted, the language is read from librarian.yaml in the
current directory.

Examples:

	librarian install              # use language from librarian.yaml
	librarian install go           # install Go-specific tools

# Tidy and validate librarian.yaml

Usage:

	librarian tidy

tidy reads librarian.yaml, validates its contents, applies any
language-specific defaults and normalization, and writes the file back
with a canonical formatting.

Run tidy after editing librarian.yaml by hand, or as a quick check that
the configuration is well-formed.

# Update sources or version to the latest version

Usage:

	librarian update <version | source>...

update refreshes the upstream source repositories declared in
librarian.yaml to their latest commits or releases and updates the recorded
commit SHAs or release versions in librarian.yaml accordingly. It also supports
updating the librarian version.

Supported targets:

  - sources.conformance: protocolbuffers/protobuf conformance tests
  - sources.discovery: googleapis/discovery-artifact-manager
  - sources.googleapis: googleapis/googleapis (the API definitions)
  - sources.protobuf: protocolbuffers/protobuf
  - sources.showcase: googleapis/gapic-showcase (release archive)
  - version: the librarian tool version

At least one target must be specified.

Examples:

	librarian update sources.googleapis
	librarian update sources.googleapis sources.protobuf
	librarian update version

A typical librarian workflow for regenerating every library against the
latest API definitions is:

	librarian update sources.googleapis
	librarian generate --all

# Print the binary version

Usage:

	librarian version

version prints the librarian binary version and exits. The version is
embedded at build time and follows the conventions described at
https://go.dev/ref/mod#versions.

# Various debugging commands

Usage:

	librarian debug [command]

# Print environment variables for the librarian command line interface.

Usage:

	librarian debug env

env prints the librarian interpretation of the environment it is run in.
This includes the resolved LIBRARIAN_CACHE and LIBRARIAN_BIN paths,
as well as the language-specific tool installation directories.
*/
package main
