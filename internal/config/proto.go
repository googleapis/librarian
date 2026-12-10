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

// ProtoDefault defines Protobuf-specific default configuration.
type ProtoDefault struct {
	// DiscoveryDocumentURL is the default source URL comment written into
	// generated proto file headers.
	DiscoveryDocumentURL string `yaml:"discovery_document_url,omitempty"`

	// ExportOutput is the default output root directory for generated C++
	// IWYU proto export headers (*_proto_export.h). Empty disables generation.
	ExportOutput string `yaml:"export_output,omitempty"`

	// OperationServices lists PascalCase service names that implement
	// long-running operation polling (for example, GlobalOperations).
	OperationServices []string `yaml:"operation_services,omitempty"`
}

// ProtoPackage defines Protobuf-specific configuration for a library.
type ProtoPackage struct {
	// ProtoDefault embeds default Protobuf settings that may be overridden
	// per library.
	ProtoDefault `yaml:",inline"`
}
