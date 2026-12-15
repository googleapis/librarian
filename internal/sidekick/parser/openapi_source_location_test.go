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

package parser

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func assertOpenAPISourceLocation(t *testing.T, got api.SourceLocation, wantFile string, wantLine int, label string) {
	t.Helper()
	want := api.SourceLocation{File: wantFile, Line: wantLine}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s SourceLocation mismatch (-want +got):\n%s", label, diff)
	}
}

func TestOpenAPI_SourceLocations_SyntheticJSON(t *testing.T) {
	const docJSON = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Widgets API",
    "version": "v1"
  },
  "servers": [
    {
      "url": "https://widgets.googleapis.com"
    }
  ],
  "paths": {
    "/v1/parents/{parent}/widgets": {
      "get": {
        "operationId": "ListWidgets",
        "parameters": [
          {
            "name": "parent",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "$ref": "#/components/parameters/FilterParam"
          }
        ],
        "responses": {
          "default": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Widget"
                }
              }
            }
          }
        }
      },
      "post": {
        "operationId": "CreateWidget",
        "parameters": [
          {
            "name": "parent",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "widgetId",
            "in": "query",
            "required": false,
            "schema": {
              "type": "string"
            }
          }
        ],
        "requestBody": {
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/Widget"
              }
            }
          }
        },
        "responses": {
          "default": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Widget"
                }
              }
            }
          }
        }
      }
    }
  },
  "components": {
    "parameters": {
      "FilterParam": {
        "name": "filter",
        "in": "query",
        "schema": {
          "type": "string"
        }
      }
    },
    "schemas": {
      "Child": {
        "type": "object",
        "properties": {
          "value": {
            "type": "string"
          }
        }
      },
      "Widget": {
        "type": "object",
        "properties": {
          "name": {
            "type": "string"
          },
          "child": {
            "allOf": [
              {
                "$ref": "#/components/schemas/Child"
              }
            ]
          },
          "labels": {
            "type": "object",
            "additionalProperties": {
              "type": "string"
            }
          },
          "tags": {
            "type": "array",
            "items": {
              "type": "string"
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
			model, err := createDocModel([]byte(test.input))
			if err != nil {
				t.Fatalf("createDocModel() unexpected error: %v", err)
			}
			got, err := makeAPIForOpenAPI(nil, test.file, model)
			if err != nil {
				t.Fatalf("makeAPIForOpenAPI() unexpected error: %v", err)
			}

			for _, check := range []struct {
				label string
				got   api.SourceLocation
				line  int
			}{
				{"Service", got.Service("..Service").SourceLocation(), 12},
				{"Service placeholder message", got.Message("..Service").SourceLocation(), 12},
				{"Method ListWidgets", got.Method("..Service.ListWidgets").SourceLocation(), 14},
				{"Request ListWidgetsRequest", got.Message("..Service.ListWidgetsRequest").SourceLocation(), 14},
				{"Param ListWidgetsRequest.parent", got.SourceLocation("..Service.ListWidgetsRequest.parent"), 17},
				{"Ref Param ListWidgetsRequest.filter", got.SourceLocation("..Service.ListWidgetsRequest.filter"), 25},
				{"Method CreateWidget", got.Method("..Service.CreateWidget").SourceLocation(), 42},
				{"Request CreateWidgetRequest", got.Message("..Service.CreateWidgetRequest").SourceLocation(), 42},
				{"Param CreateWidgetRequest.parent", got.SourceLocation("..Service.CreateWidgetRequest.parent"), 45},
				{"Param CreateWidgetRequest.widgetId", got.SourceLocation("..Service.CreateWidgetRequest.widgetId"), 53},
				{"Body CreateWidgetRequest.body", got.SourceLocation("..Service.CreateWidgetRequest.body"), 62},
				{"Message Child", got.Message("..Child").SourceLocation(), 97},
				{"Message Widget", got.Message("..Widget").SourceLocation(), 105},
				{"Field Widget.name", got.SourceLocation("..Widget.name"), 108},
				{"Field Widget.child", got.SourceLocation("..Widget.child"), 111},
				{"Field Widget.labels", got.SourceLocation("..Widget.labels"), 118},
				{"Field Widget.tags", got.SourceLocation("..Widget.tags"), 124},
				{"Unknown symbol", got.SourceLocation("..Missing"), 0},
			} {
				wantFile := test.file
				wantLine := check.line
				if test.wantZero || check.line == 0 {
					wantFile = ""
					wantLine = 0
				}
				assertOpenAPISourceLocation(t, check.got, wantFile, wantLine, check.label)
			}
		})
	}
}

func TestOpenAPI_SourceLocations_YAML(t *testing.T) {
	const docYAML = `openapi: 3.0.3
info:
  title: Widgets API
  version: v1
servers:
  - url: https://widgets.googleapis.com
paths:
  /v1/parents/{parent}/widgets:
    post:
      operationId: CreateWidget
      parameters:
        - name: parent
          in: path
          required: true
          schema:
            type: string
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Widget'
      responses:
        default:
          description: OK
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Widget'
components:
  schemas:
    Widget:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
`
	model, err := createDocModel([]byte(docYAML))
	if err != nil {
		t.Fatalf("createDocModel() unexpected error: %v", err)
	}
	got, err := makeAPIForOpenAPI(sample.ServiceConfig(), "widgets.yaml", model)
	if err != nil {
		t.Fatalf("makeAPIForOpenAPI() unexpected error: %v", err)
	}

	const pkg = "google.cloud.secretmanager.v1"
	const svc = "." + pkg + ".SecretManagerService"
	for _, test := range []struct {
		name string
		got  api.SourceLocation
		line int
	}{
		{"Service", got.Service(svc).SourceLocation(), 7},
		{"Method CreateWidget", got.Method(svc + ".CreateWidget").SourceLocation(), 9},
		{"Request CreateWidgetRequest", got.Message(svc + ".CreateWidgetRequest").SourceLocation(), 9},
		{"Param CreateWidgetRequest.parent", got.SourceLocation(svc + ".CreateWidgetRequest.parent"), 12},
		{"Body CreateWidgetRequest.body", got.SourceLocation(svc + ".CreateWidgetRequest.body"), 17},
		{"Message Widget", got.Message("." + pkg + ".Widget").SourceLocation(), 31},
		{"Field Widget.id", got.SourceLocation("." + pkg + ".Widget.id"), 34},
		{"Field Widget.name", got.SourceLocation("." + pkg + ".Widget.name"), 36},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertOpenAPISourceLocation(t, test.got, "widgets.yaml", test.line, test.name)
		})
	}
}

func TestOpenAPI_SourceLocations_SecretManagerFixture(t *testing.T) {
	const relFile = "../../testdata/secretmanager_openapi_v1.json"
	cfg := &ModelConfig{
		SpecificationFormat: config.SpecOpenAPI,
		SpecificationSource: relFile,
		ServiceConfig:       secretManagerYamlFullPath,
	}
	got, err := CreateModel(cfg)
	if err != nil {
		t.Fatalf("CreateModel() unexpected error: %v", err)
	}

	const pkg = "google.cloud.secretmanager.v1"
	const svc = "." + pkg + ".SecretManagerService"
	for _, test := range []struct {
		name string
		got  api.SourceLocation
		line int
	}{
		{"Service", got.Service(svc).SourceLocation(), 89},
		{"Method ListLocations", got.Method(svc + ".ListLocations").SourceLocation(), 97},
		{"Request ListLocationsRequest", got.Message(svc + ".ListLocationsRequest").SourceLocation(), 97},
		{"Param ListLocationsRequest.project", got.SourceLocation(svc + ".ListLocationsRequest.project"), 117},
		{"Method CreateSecret", got.Method(svc + ".CreateSecret").SourceLocation(), 297},
		{"Request CreateSecretRequest", got.Message(svc + ".CreateSecretRequest").SourceLocation(), 297},
		{"Param CreateSecretRequest.project", got.SourceLocation(svc + ".CreateSecretRequest.project"), 317},
		{"Param CreateSecretRequest.secretId", got.SourceLocation(svc + ".CreateSecretRequest.secretId"), 325},
		{"Body CreateSecretRequest.body", got.SourceLocation(svc + ".CreateSecretRequest.body"), 335},
		{"Message Location", got.Message("." + pkg + ".Location").SourceLocation(), 2539},
		{"Field Location.name", got.SourceLocation("." + pkg + ".Location.name"), 2543},
		{"Field Location.locationId", got.SourceLocation("." + pkg + ".Location.locationId"), 2547},
		{"Field Location.labels", got.SourceLocation("." + pkg + ".Location.labels"), 2555},
		{"Field Location.metadata", got.SourceLocation("." + pkg + ".Location.metadata"), 2562},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertOpenAPISourceLocation(t, test.got, relFile, test.line, test.name)
		})
	}
}
