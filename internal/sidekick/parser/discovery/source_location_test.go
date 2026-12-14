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

package discovery

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func assertSourceLocation(t *testing.T, got api.SourceLocation, wantFile string, wantLine int, label string) {
	t.Helper()
	want := api.SourceLocation{File: wantFile, Line: wantLine}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s SourceLocation mismatch (-want +got):\n%s", label, diff)
	}
}

func TestSourceLocations_SyntheticDocument(t *testing.T) {
	docJSON := `{
  "name": "widgets",
  "title": "Widgets API",
  "rootUrl": "https://widgets.googleapis.com/",
  "servicePath": "v1/",
  "auth": null,
  "schemas": {
    "Widget": {
      "id": "Widget",
      "type": "object",
      "description": "Line1\nLine2 with escaped newline",
      "properties": {
        "name": {
          "type": "string"
        },
        "state": {
          "type": "string",
          "enum": [
            "STATE_UNSPECIFIED",
            "ACTIVE"
          ],
          "enumDescriptions": [
            "Unspecified.",
            "Active."
          ]
        },
        "labels": {
          "type": "object",
          "additionalProperties": {
            "type": "string",
            "enum": [
              "LABEL_A",
              "LABEL_B"
            ],
            "enumDescriptions": [
              "Label A.",
              "Label B."
            ]
          }
        },
        "tags": {
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "TAG_ONE"
            ],
            "enumDescriptions": [
              "Tag one."
            ]
          }
        },
        "meta": {
          "type": "object",
          "properties": {
            "owner": {
              "type": "string"
            }
          }
        },
        "items": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "code": {
                "type": "integer",
                "format": "int32"
              }
            }
          }
        }
      }
    }
  },
  "resources": {
    "parent": {
      "resources": {
        "widgets": {
          "methods": {
            "create": {
              "httpMethod": "POST",
              "path": "widgets",
              "parameters": {
                "parent": {
                  "type": "string",
                  "location": "path",
                  "required": true
                },
                "mode": {
                  "type": "string",
                  "location": "query",
                  "enum": [
                    "FAST",
                    "SAFE"
                  ],
                  "enumDescriptions": [
                    "Fast mode.",
                    "Safe mode."
                  ]
                }
              },
              "request": {
                "$ref": "Widget"
              },
              "response": {
                "$ref": "Widget"
              }
            }
          }
        }
      }
    }
  }
}`

	for _, test := range []struct {
		name     string
		input    string
		file     string
		wantZero bool
	}{
		{name: "LF input", input: docJSON, file: "widgets.json"},
		{name: "CRLF input", input: strings.ReplaceAll(docJSON, "\n", "\r\n"), file: "widgets.json"},
		{name: "empty sourceFile yields zero locations", input: docJSON, file: "", wantZero: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewAPI(nil, test.file, []byte(test.input), nil)
			if err != nil {
				t.Fatalf("NewAPI() unexpected error: %v", err)
			}

			for _, check := range []struct {
				label string
				got   api.SourceLocation
				line  int
			}{
				{"Message Widget", got.Message("..Widget").SourceLocation(), 8},
				{"Field Widget.name", got.Message("..Widget").Fields()[3].SourceLocation(), 13},
				{"Field Widget.state", got.Message("..Widget").Fields()[4].SourceLocation(), 16},
				{"Enum Widget.state", got.Enum("..Widget.state").SourceLocation(), 16},
				{"EnumValue STATE_UNSPECIFIED", got.Enum("..Widget.state").Values()[0].SourceLocation(), 19},
				{"EnumValue ACTIVE", got.Enum("..Widget.state").Values()[1].SourceLocation(), 20},
				{"Field Widget.labels", got.Message("..Widget").Fields()[1].SourceLocation(), 27},
				{"Map Enum LABEL_A", got.Enum("..Widget.labels").Values()[0].SourceLocation(), 32},
				{"Map Enum LABEL_B", got.Enum("..Widget.labels").Values()[1].SourceLocation(), 33},
				{"Field Widget.tags", got.Message("..Widget").Fields()[5].SourceLocation(), 41},
				{"Array Enum TAG_ONE", got.Enum("..Widget.tags").Values()[0].SourceLocation(), 46},
				{"Inline Message Widget.meta", got.Message("..Widget.meta").SourceLocation(), 53},
				{"Inline Field Widget.meta.owner", got.Message("..Widget.meta").Fields()[0].SourceLocation(), 56},
				{"Array Inline Message Widget.items", got.Message("..Widget.items").SourceLocation(), 61},
				{"Array Inline Field Widget.items.code", got.Message("..Widget.items").Fields()[0].SourceLocation(), 66},
				{"Service widgets", got.Service("..widgets").SourceLocation(), 79},
				{"Method widgets.create", got.Method("..widgets.create").SourceLocation(), 81},
				{"Synthetic Request Message", got.Message("..widgets.createRequest").SourceLocation(), 81},
				{"Parameter parent", got.SourceLocation("..widgets.createRequest.parent"), 85},
				{"Parameter mode", got.SourceLocation("..widgets.createRequest.mode"), 90},
				{"Parameter enum SAFE", got.SourceLocation("..widgets.createRequest.mode.SAFE"), 95},
				{"Synthetic body field", got.SourceLocation("..widgets.createRequest.body"), 103},
			} {
				wantFile := test.file
				wantLine := check.line
				if test.wantZero {
					wantFile = ""
					wantLine = 0
				}
				assertSourceLocation(t, check.got, wantFile, wantLine, check.label)
			}
		})
	}
}

func TestSourceLocations_WithPackageName(t *testing.T) {
	docJSON := `{
  "name": "widgets",
  "schemas": {
    "Widget": {
      "id": "Widget",
      "type": "object",
      "properties": {
        "id": {"type": "string"}
      }
    }
  },
  "resources": {
    "widgets": {
      "methods": {
        "get": {
          "httpMethod": "GET",
          "path": "widgets/{id}",
          "parameters": {
            "id": {"type": "string", "location": "path"}
          }
        }
      }
    }
  }
}`
	sc := sample.ServiceConfig()
	got, err := NewAPI(sc, "widgets.json", []byte(docJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	const pkg = "google.cloud.secretmanager.v1"
	assertSourceLocation(t, got.Message("."+pkg+".Widget").SourceLocation(), "widgets.json", 4, "Widget")
	assertSourceLocation(t, got.SourceLocation(pkg+".Widget.id"), "widgets.json", 8, "Widget.id")
	assertSourceLocation(t, got.Service("."+pkg+".widgets").SourceLocation(), "widgets.json", 13, "widgets")
	assertSourceLocation(t, got.Method("."+pkg+".widgets.get").SourceLocation(), "widgets.json", 15, "widgets.get")
	assertSourceLocation(t, got.SourceLocation("."+pkg+".widgets.getRequest.id"), "widgets.json", 19, "widgets.getRequest.id")
	assertSourceLocation(t, got.SourceLocation("missing"), "", 0, "unknown")
}

func TestSourceLocations_SmallComputeFixture(t *testing.T) {
	const smallComputeFile = "../../../testdata/discovery/small-compute.v1.json"
	contents, err := os.ReadFile(smallComputeFile)
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewAPI(nil, smallComputeFile, contents, nil)
	if err != nil {
		t.Fatalf("NewAPI() unexpected error: %v", err)
	}

	for _, test := range []struct {
		name string
		got  api.SourceLocation
		line int
	}{
		{"Service autoscalers", got.Service("..autoscalers").SourceLocation(), 72},
		{"Method autoscalers.insert", got.Method("..autoscalers.insert").SourceLocation(), 230},
		{"Synthetic autoscalers.insertRequest", got.Message("..autoscalers.insertRequest").SourceLocation(), 230},
		{"Parameter autoscalers.insertRequest.project", got.SourceLocation("..autoscalers.insertRequest.project"), 240},
		{"Parameter autoscalers.insertRequest.requestId", got.SourceLocation("..autoscalers.insertRequest.requestId"), 247},
		{"Synthetic body autoscalers.insertRequest.body", got.SourceLocation("..autoscalers.insertRequest.body"), 261},
		{"Message Autoscaler", got.Message("..Autoscaler").SourceLocation(), 589},
		{"Field Autoscaler.description", got.SourceLocation("..Autoscaler.description"), 597},
		{"Enum Autoscaler.status", got.Enum("..Autoscaler.status").SourceLocation(), 634},
		{"EnumValue Autoscaler.status.ACTIVE", got.Enum("..Autoscaler.status").Values()[0].SourceLocation(), 637},
		{"EnumValue Autoscaler.status.PENDING", got.Enum("..Autoscaler.status").Values()[3].SourceLocation(), 640},
		{"Nested Message warning", got.Message("..AutoscalerAggregatedList.warning").SourceLocation(), 696},
		{"Nested Array Item Message data", got.Message("..AutoscalerAggregatedList.warning.data").SourceLocation(), 796},
		{"Nested Array Item Field key", got.SourceLocation("..AutoscalerAggregatedList.warning.data.key"), 800},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertSourceLocation(t, test.got, smallComputeFile, test.line, test.name)
		})
	}
}
