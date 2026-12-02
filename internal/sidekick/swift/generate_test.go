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

package swift

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
)

func TestFromProtobuf(t *testing.T) {
	testdataDir, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("protoc"); err != nil {
		t.Skip("skipping test because protoc is not installed")
	}
	outDir := t.TempDir()

	cfg := &parser.ModelConfig{
		SpecificationFormat: config.SpecProtobuf,
		ServiceConfig:       "google/type/type.yaml",
		SpecificationSource: "google/type",
		Source: &sources.SourceConfig{
			Sources: &sources.Sources{
				Googleapis: filepath.Join(testdataDir, "googleapis"),
			},
			ActiveRoots: []string{"googleapis"},
		},
		Codec: map[string]string{
			"copyright-year":      "2038",
			"not-for-publication": "true",
			"version":             "0.1.0",
			"skip-format":         "true",
		},
	}
	model, err := parser.CreateModel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	library := &config.Library{
		Version:             "0.1.0",
		SpecificationFormat: config.SpecProtobuf,
		Swift:               swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(outDir, "README.md")
	stat, err := os.Stat(filename)
	if errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing %s: %s", filename, err)
	}
	if stat.Mode().Perm()|0o666 != 0o666 {
		t.Errorf("generated files should just be read-write %s: %o", filename, stat.Mode())
	}
	packageVersionFile := filepath.Join(outDir, "Sources", "GoogleType", "PackageVersion.swift")
	content, err := os.ReadFile(packageVersionFile)
	if err != nil {
		t.Fatalf("missing PackageVersion.swift: %v", err)
	}
	if !bytes.Contains(content, []byte("enum PackageVersion {")) {
		t.Errorf("PackageVersion.swift missing enum PackageVersion, got:\n%s", string(content))
	}
	if !bytes.Contains(content, []byte(`static let version: Swift.String = "0.1.0"`)) {
		t.Errorf("PackageVersion.swift missing version 0.1.0, got:\n%s", string(content))
	}
	clientsFile := filepath.Join(outDir, "Sources", "GoogleType", "Clients.swift")
	if _, err := os.Stat(clientsFile); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected Clients.swift to not exist for type-only library, got err = %v", err)
	}
}

func TestValidateTemplates(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerate_NoFoundationNetworking(t *testing.T) {
	outDir := t.TempDir()
	request := api.NewTestMessage("Request").WithPackage("google.cloud.test.v1")
	response := api.NewTestMessage("Response").WithPackage("google.cloud.test.v1")
	service := api.NewTestService("TestService").
		WithPackage("google.cloud.test.v1").
		WithMethods(
			api.NewTestMethod("DoSomething").
				WithInput(request).
				WithOutput(response).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("action").Build()),
		)
	model := api.NewTestAPI([]*api.Message{request, response}, nil, []*api.Service{service}).
		WithPackageName("google.cloud.test.v1")
	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		file string
	}{
		{name: "clients", file: "Clients.swift"},
		{name: "service", file: "TestService.swift"},
		{name: "logging", file: "TestService+Logging.swift"},
		{name: "retry", file: "TestService+Retry.swift"},
		{name: "transport", file: "TestService+Transport.swift"},
	} {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(outDir, "Sources", "GoogleCloudTestV1", test.file)
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(content), "FoundationNetworking") {
				t.Errorf("unexpected FoundationNetworking import in %s:\n%s", test.file, string(content))
			}
		})
	}
}

func TestGenerate_FoundationImports(t *testing.T) {
	outDir := t.TempDir()
	request := api.NewTestMessage("Request").WithPackage("google.cloud.test.v1")
	response := api.NewTestMessage("Response").WithPackage("google.cloud.test.v1")
	httpService := api.NewTestService("HttpService").
		WithPackage("google.cloud.test.v1").
		WithMethods(
			api.NewTestMethod("DoSomething").
				WithInput(request).
				WithOutput(response).
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("action").Build()),
		)
	emptyService := api.NewTestService("EmptyService").
		WithPackage("google.cloud.test.v1").
		WithMethods(
			api.NewTestMethod("Unbound").
				WithInput(request).
				WithOutput(response).
				WithPathInfo(nil),
		)
	model := api.NewTestAPI([]*api.Message{request, response}, nil, []*api.Service{httpService, emptyService}).
		WithPackageName("google.cloud.test.v1")
	library := &config.Library{
		Swift: swiftConfig(t, nil),
	}
	if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name           string
		file           string
		wantFoundation bool
	}{
		{name: "clients", file: "Clients.swift", wantFoundation: false},
		{name: "stub", file: "HttpService+Stub.swift", wantFoundation: false},
		{name: "retry", file: "HttpService+Retry.swift", wantFoundation: false},
		{name: "logging", file: "HttpService+Logging.swift", wantFoundation: true},
		{name: "http transport with methods", file: "HttpService+Transport.swift", wantFoundation: true},
		{name: "http transport without methods", file: "EmptyService+Transport.swift", wantFoundation: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(outDir, "Sources", "GoogleCloudTestV1", test.file)
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			hasFoundation := strings.Contains(string(content), "Foundation")
			if hasFoundation != test.wantFoundation {
				t.Errorf("%s: contains Foundation = %v, want %v\n%s", test.file, hasFoundation, test.wantFoundation, string(content))
			}
		})
	}
}
