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

package config_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/yaml"
)

func TestProtoConfigYAML(t *testing.T) {
	for _, test := range []struct {
		name     string
		input    string
		want     *config.Config
		wantOmit string
	}{
		{
			name: "proto defaults and library overrides with skip_clean true",
			input: `language: proto
default:
  proto:
    discovery_document_url: https://example.com/default.json
    export_output: default/exports
    operation_services:
      - GlobalOperations
libraries:
  - name: compute
    output: .
    skip_clean: true
    specification_format: discovery
    proto:
      discovery_document_url: file:///workspace/generator/discovery/compute_public_google_rest_v1.json
      export_output: ..
      operation_services:
        - GlobalOperations
        - ZoneOperations
`,
			want: &config.Config{
				Language: config.LanguageProto,
				Default: &config.Default{
					Proto: &config.ProtoDefault{
						DiscoveryDocumentURL: "https://example.com/default.json",
						ExportOutput:         "default/exports",
						OperationServices:    []string{"GlobalOperations"},
					},
				},
				Libraries: []*config.Library{
					{
						Name:                "compute",
						Output:              ".",
						SkipClean:           true,
						SpecificationFormat: config.SpecDiscovery,
						Proto: &config.ProtoPackage{
							DiscoveryDocumentURL: "file:///workspace/generator/discovery/compute_public_google_rest_v1.json",
							ExportOutput:         "..",
							OperationServices:    []string{"GlobalOperations", "ZoneOperations"},
						},
					},
				},
			},
		},
		{
			name: "skip_clean defaults to false and is omitted on marshal",
			input: `language: proto
libraries:
  - name: compute
    output: .
`,
			want: &config.Config{
				Language: config.LanguageProto,
				Libraries: []*config.Library{
					{
						Name:      "compute",
						Output:    ".",
						SkipClean: false,
					},
				},
			},
			wantOmit: "skip_clean",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := yaml.Unmarshal[config.Config]([]byte(test.input))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("Unmarshal mismatch (-want +got):\n%s", diff)
			}
			data, err := yaml.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if test.wantOmit != "" && strings.Contains(string(data), test.wantOmit) {
				t.Errorf("Marshal output unexpectedly contains %q:\n%s", test.wantOmit, data)
			}
			roundTrip, err := yaml.Unmarshal[config.Config](data)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, roundTrip); diff != "" {
				t.Errorf("round-trip mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
