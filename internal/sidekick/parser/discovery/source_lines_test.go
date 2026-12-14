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
)

func TestSourceLines_SyntheticDocument(t *testing.T) {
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
            },
            "delete": {
              "httpMethod": "DELETE",
              "path": "widgets/{parent}",
              "request": null
            }
          }
        }
      }
    }
  }
}`

	for _, test := range []struct {
		name  string
		input string
	}{
		{name: "LF input", input: docJSON},
		{name: "CRLF input", input: strings.ReplaceAll(docJSON, "\n", "\r\n")},
	} {
		t.Run(test.name, func(t *testing.T) {
			doc, err := newDiscoDocument([]byte(test.input))
			if err != nil {
				t.Fatalf("newDiscoDocument() unexpected error: %v", err)
			}
			widget := doc.Schemas["Widget"]
			if widget == nil {
				t.Fatal("missing schema Widget")
			}
			labels := findNamed(widget.Properties, "labels", func(p *property) string { return p.Name })
			meta := findNamed(widget.Properties, "meta", func(p *property) string { return p.Name })
			items := findNamed(widget.Properties, "items", func(p *property) string { return p.Name })
			state := findNamed(widget.Properties, "state", func(p *property) string { return p.Name })
			tags := findNamed(widget.Properties, "tags", func(p *property) string { return p.Name })
			nameProp := findNamed(widget.Properties, "name", func(p *property) string { return p.Name })
			ownerProp := findNamed(meta.Schema.Properties, "owner", func(p *property) string { return p.Name })
			codeProp := findNamed(items.Schema.ItemSchema.Properties, "code", func(p *property) string { return p.Name })

			parentRes := findNamed(doc.Resources, "parent", func(r *resource) string { return r.Name })
			widgetsRes := findNamed(parentRes.Resources, "widgets", func(r *resource) string { return r.Name })
			createMethod := findNamed(widgetsRes.Methods, "create", func(m *method) string { return m.Name })
			deleteMethod := findNamed(widgetsRes.Methods, "delete", func(m *method) string { return m.Name })
			parentParam := findNamed(createMethod.Parameters, "parent", func(p *parameter) string { return p.Name })
			modeParam := findNamed(createMethod.Parameters, "mode", func(p *parameter) string { return p.Name })

			for _, check := range []struct {
				name string
				got  int
				want int
			}{
				{"schema Widget", widget.line, 8},
				{"property Widget.name", nameProp.Schema.line, 13},
				{"property Widget.state", state.Schema.line, 16},
				{"property Widget.labels", labels.Schema.line, 27},
				{"property Widget.tags", tags.Schema.line, 41},
				{"property Widget.meta", meta.Schema.line, 53},
				{"property Widget.meta.owner", ownerProp.Schema.line, 56},
				{"property Widget.items", items.Schema.line, 61},
				{"property Widget.items.code", codeProp.Schema.line, 66},
				{"resource parent", parentRes.line, 77},
				{"resource widgets", widgetsRes.line, 79},
				{"method create", createMethod.line, 81},
				{"parameter parent", parentParam.line, 85},
				{"parameter mode", modeParam.line, 90},
				{"method create requestLine", createMethod.requestLine, 103},
				{"method delete", deleteMethod.line, 110},
				{"method delete null requestLine", deleteMethod.requestLine, 0},
			} {
				if check.got != check.want {
					t.Errorf("%s line = %d, want %d", check.name, check.got, check.want)
				}
			}

			for _, check := range []struct {
				name string
				got  []int
				want []int
			}{
				{"Widget.state enumLines", state.Schema.enumLines, []int{19, 20}},
				{"Widget.labels enumLines", labels.Schema.AdditionalProperties.enumLines, []int{32, 33}},
				{"Widget.tags enumLines", tags.Schema.ItemSchema.enumLines, []int{46}},
				{"create.mode enumLines", modeParam.enumLines, []int{94, 95}},
			} {
				if diff := cmp.Diff(check.want, check.got); diff != "" {
					t.Errorf("%s mismatch (-want +got):\n%s", check.name, diff)
				}
			}
		})
	}
}

func TestSourceLines_EdgeCases(t *testing.T) {
	t.Run("top-level null document", func(t *testing.T) {
		if _, err := newDiscoDocument([]byte("null")); err != nil {
			t.Fatalf("newDiscoDocument(null) unexpected error: %v", err)
		}
	})

	t.Run("duplicate keys keep last occurrence including null enum", func(t *testing.T) {
		docJSON := `{
  "schemas": {
    "Widget": {
      "id": "Widget",
      "type": "object",
      "properties": {
        "state": {
          "type": "string",
          "enum": [
            "OLD_A"
          ]
        },
        "state": {
          "type": "string",
          "enum": [
            "OLD_B"
          ],
          "enum": null,
          "enumDescriptions": []
        },
        "color": {
          "type": "string",
          "enum": [
            "FIRST"
          ],
          "enum": [
            "SECOND_A",
            "SECOND_B"
          ],
          "enumDescriptions": [
            "A",
            "B"
          ]
        }
      }
    }
  }
}`
		doc, err := newDiscoDocument([]byte(docJSON))
		if err != nil {
			t.Fatalf("newDiscoDocument() unexpected error: %v", err)
		}
		widget := doc.Schemas["Widget"]
		state := findNamed(widget.Properties, "state", func(p *property) string { return p.Name })
		if state.Schema.line != 13 {
			t.Errorf("Widget.state line = %d, want 13", state.Schema.line)
		}
		if diff := cmp.Diff([]int(nil), state.Schema.enumLines); diff != "" {
			t.Errorf("Widget.state enumLines mismatch (-want +got):\n%s", diff)
		}
		color := findNamed(widget.Properties, "color", func(p *property) string { return p.Name })
		if color.Schema.line != 21 {
			t.Errorf("Widget.color line = %d, want 21", color.Schema.line)
		}
		if diff := cmp.Diff([]int{27, 28}, color.Schema.enumLines); diff != "" {
			t.Errorf("Widget.color enumLines mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestSourceLines_SmallComputeFixture(t *testing.T) {
	const smallComputeFile = "../../../testdata/discovery/small-compute.v1.json"
	contents, err := os.ReadFile(smallComputeFile)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := newDiscoDocument(contents)
	if err != nil {
		t.Fatalf("newDiscoDocument() unexpected error: %v", err)
	}

	autoscaler := doc.Schemas["Autoscaler"]
	aggList := doc.Schemas["AutoscalerAggregatedList"]
	warning := findNamed(aggList.Properties, "warning", func(p *property) string { return p.Name })
	warningData := findNamed(warning.Schema.Properties, "data", func(p *property) string { return p.Name })
	warningDataKey := findNamed(warningData.Schema.ItemSchema.Properties, "key", func(p *property) string { return p.Name })
	autoscalers := findNamed(doc.Resources, "autoscalers", func(r *resource) string { return r.Name })
	insertMethod := findNamed(autoscalers.Methods, "insert", func(m *method) string { return m.Name })
	projectParam := findNamed(insertMethod.Parameters, "project", func(p *parameter) string { return p.Name })
	requestIDParam := findNamed(insertMethod.Parameters, "requestId", func(p *parameter) string { return p.Name })
	descProp := findNamed(autoscaler.Properties, "description", func(p *property) string { return p.Name })
	statusProp := findNamed(autoscaler.Properties, "status", func(p *property) string { return p.Name })

	for _, test := range []struct {
		name string
		got  int
		want int
	}{
		{"resource autoscalers", autoscalers.line, 72},
		{"method autoscalers.insert", insertMethod.line, 230},
		{"parameter project", projectParam.line, 240},
		{"parameter requestId", requestIDParam.line, 247},
		{"method insert requestLine", insertMethod.requestLine, 261},
		{"schema Autoscaler", autoscaler.line, 589},
		{"property Autoscaler.description", descProp.Schema.line, 597},
		{"property Autoscaler.status", statusProp.Schema.line, 634},
		{"property AutoscalerAggregatedList.warning", warning.Schema.line, 696},
		{"property warning.data", warningData.Schema.line, 796},
		{"property warning.data.key", warningDataKey.Schema.line, 800},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("%s line = %d, want %d", test.name, test.got, test.want)
			}
		})
	}
	if diff := cmp.Diff([]int{637, 638, 639, 640}, statusProp.Schema.enumLines); diff != "" {
		t.Errorf("Autoscaler.status enumLines mismatch (-want +got):\n%s", diff)
	}
}
