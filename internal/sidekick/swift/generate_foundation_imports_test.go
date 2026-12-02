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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestGenerateService_FoundationImport(t *testing.T) {
	for _, test := range []struct {
		name         string
		buildModel   func() (*api.API, string)
		wantImport   string
		unwantImport string
	}{
		{
			name: "without bytes or auto-populated fields omits Foundation import",
			buildModel: func() (*api.API, string) {
				req := api.NewTestMessage("Request").WithPackage("google.cloud.test.v1")
				resp := api.NewTestMessage("Response").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("PlainService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("DoSomething").
							WithInput(req).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("action").Build()),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			unwantImport: "Foundation",
		},
		{
			name: "with auto-populated field uses internal import Foundation",
			buildModel: func() (*api.API, string) {
				autoField := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
				req := api.NewTestMessage("CreateThingRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(autoField)
				resp := api.NewTestMessage("CreateThingResponse").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("AutoPopulatedService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("CreateThing").
							WithInput(req).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("things").Build()).
							WithAutoPopulated(autoField),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			wantImport:   "\nimport Foundation\n",
			unwantImport: "\npublic import Foundation\n",
		},
		{
			name: "with bytes in method signature uses public import Foundation",
			buildModel: func() (*api.API, string) {
				payload := api.NewTestField("payload").WithType(api.TypezBytes)
				req := api.NewTestMessage("UploadRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(payload)
				resp := api.NewTestMessage("UploadResponse").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("DataService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("Upload").
							WithInput(req).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("upload").Build()).
							WithSignatures(api.NewTestMethodSignature().WithFields(payload)),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "with bytes and auto-populated field uses public import Foundation",
			buildModel: func() (*api.API, string) {
				autoField := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
				payload := api.NewTestField("payload").WithType(api.TypezBytes)
				req := api.NewTestMessage("UploadAutoRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(payload, autoField)
				resp := api.NewTestMessage("UploadAutoResponse").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("DataAutoService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("Upload").
							WithInput(req).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("upload").Build()).
							WithSignatures(api.NewTestMethodSignature().WithFields(payload)).
							WithAutoPopulated(autoField),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "with skipped streaming method carrying auto-populated and bytes omits Foundation",
			buildModel: func() (*api.API, string) {
				autoField := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
				payload := api.NewTestField("payload").WithType(api.TypezBytes)
				plainReq := api.NewTestMessage("PlainRequest").WithPackage("google.cloud.test.v1")
				streamReq := api.NewTestMessage("StreamRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(autoField, payload)
				resp := api.NewTestMessage("Response").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("MixedService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("Get").
							WithInput(plainReq).
							WithOutput(resp).
							WithVerb("GET").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("items").Build()),
						api.NewTestMethod("StreamUpload").
							WithInput(streamReq).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("stream").Build()).
							WithServerSideStreaming().
							WithAutoPopulated(autoField).
							WithSignatures(api.NewTestMethodSignature().WithFields(payload)),
					)
				return api.NewTestAPI([]*api.Message{plainReq, streamReq, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			unwantImport: "Foundation",
		},
		{
			name: "with map bytes in signature uses public import Foundation",
			buildModel: func() (*api.API, string) {
				keyField := api.NewTestField("key").WithType(api.TypezString)
				valField := api.NewTestField("value").WithType(api.TypezBytes)
				mapEntry := api.NewTestMapWithFields("BlobsEntry", keyField, valField)
				blobsField := api.NewTestField("blobs").WithMapType(mapEntry)
				req := api.NewTestMessage("PutBlobsRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(blobsField)
				resp := api.NewTestMessage("PutBlobsResponse").WithPackage("google.cloud.test.v1")
				svc := api.NewTestService("MapDataService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("PutBlobs").
							WithInput(req).
							WithOutput(resp).
							WithVerb("POST").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("blobs").Build()).
							WithSignatures(api.NewTestMethodSignature().WithFields(blobsField)),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1").
					WithMaps(mapEntry), svc.Name()
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "with paginated repeated bytes uses public import Foundation",
			buildModel: func() (*api.API, string) {
				pageSize := api.NewTestField("page_size").WithType(api.TypezInt32)
				pageToken := api.NewTestField("page_token").WithType(api.TypezString)
				req := api.NewTestMessage("ListChunksRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(pageSize, pageToken)
				chunksField := api.NewTestField("chunks").WithType(api.TypezBytes).WithRepeated()
				nextToken := api.NewTestField("next_page_token").WithType(api.TypezString)
				resp := api.NewTestMessage("ListChunksResponse").
					WithPackage("google.cloud.test.v1").
					WithFields(chunksField, nextToken).
					WithPagination(nextToken, chunksField)
				svc := api.NewTestService("PagedBytesService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("ListChunks").
							WithInput(req).
							WithOutput(resp).
							WithVerb("GET").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("chunks").Build()).
							WithPagination(pageToken),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1"), svc.Name()
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
		{
			name: "with paginated map bytes uses public import Foundation",
			buildModel: func() (*api.API, string) {
				pageSize := api.NewTestField("page_size").WithType(api.TypezInt32)
				pageToken := api.NewTestField("page_token").WithType(api.TypezString)
				req := api.NewTestMessage("ListNamedChunksRequest").
					WithPackage("google.cloud.test.v1").
					WithFields(pageSize, pageToken)
				keyField := api.NewTestField("key").WithType(api.TypezString)
				valField := api.NewTestField("value").WithType(api.TypezBytes)
				mapEntry := api.NewTestMapWithFields("ChunksEntry", keyField, valField)
				chunksField := api.NewTestField("chunks").WithMapType(mapEntry)
				nextToken := api.NewTestField("next_page_token").WithType(api.TypezString)
				resp := api.NewTestMessage("ListNamedChunksResponse").
					WithPackage("google.cloud.test.v1").
					WithFields(chunksField, nextToken).
					WithPagination(nextToken, chunksField)
				svc := api.NewTestService("PagedMapBytesService").
					WithPackage("google.cloud.test.v1").
					WithMethods(
						api.NewTestMethod("ListNamedChunks").
							WithInput(req).
							WithOutput(resp).
							WithVerb("GET").
							WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("namedChunks").Build()).
							WithPagination(pageToken),
					)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).
					WithPackageName("google.cloud.test.v1").
					WithMaps(mapEntry), svc.Name()
			},
			wantImport:   "\npublic import Foundation\n",
			unwantImport: "\nimport Foundation\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			model, svcName := test.buildModel()
			library := &config.Library{
				Swift: swiftConfig(t, []config.SwiftDependency{
					{Name: "GoogleGax", RequiredByServices: true},
				}),
			}
			if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
				t.Fatal(err)
			}
			filename := filepath.Join(outDir, "Sources", "GoogleCloudTestV1", svcName+".swift")
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			contentStr := string(content)
			if test.wantImport != "" && !strings.Contains(contentStr, test.wantImport) {
				t.Errorf("expected %q in %s, got:\n%s", test.wantImport, filename, contentStr)
			}
			if test.unwantImport != "" && strings.Contains(contentStr, test.unwantImport) {
				t.Errorf("unexpected %q in %s, got:\n%s", test.unwantImport, filename, contentStr)
			}
		})
	}
}

func TestGenerate_FoundationImports_PerServiceTraits(t *testing.T) {
	t.Run("enum message service and transport gating", func(t *testing.T) {
		outDir := t.TempDir()

		kind := api.NewTestEnum("Kind").
			WithPackage("google.cloud.test.v1").
			WithValues(api.NewTestEnumValue("KIND_UNSPECIFIED", 0))
		autoField := api.NewTestField("request_id").WithType(api.TypezString).WithAutoPopulated()
		payload := api.NewTestField("payload").WithType(api.TypezBytes)
		plainReq := api.NewTestMessage("PlainRequest").
			WithPackage("google.cloud.test.v1").
			WithFields(api.NewTestField("kind").WithEnumType(kind))
		autoReq := api.NewTestMessage("AutoRequest").
			WithPackage("google.cloud.test.v1").
			WithFields(autoField)
		dataReq := api.NewTestMessage("DataRequest").
			WithPackage("google.cloud.test.v1").
			WithFields(payload)
		resp := api.NewTestMessage("Response").WithPackage("google.cloud.test.v1")

		plainSvc := api.NewTestService("PlainService").
			WithPackage("google.cloud.test.v1").
			WithMethods(
				api.NewTestMethod("Get").
					WithInput(plainReq).
					WithOutput(resp).
					WithVerb("GET").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("plain").Build()),
			)
		autoSvc := api.NewTestService("AutoService").
			WithPackage("google.cloud.test.v1").
			WithMethods(
				api.NewTestMethod("Create").
					WithInput(autoReq).
					WithOutput(resp).
					WithVerb("POST").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("auto").Build()).
					WithAutoPopulated(autoField),
			)
		dataSvc := api.NewTestService("DataService").
			WithPackage("google.cloud.test.v1").
			WithMethods(
				api.NewTestMethod("Upload").
					WithInput(dataReq).
					WithOutput(resp).
					WithVerb("POST").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("data").Build()).
					WithSignatures(api.NewTestMethodSignature().WithFields(payload)),
			)
		emptySvc := api.NewTestService("EmptyService").
			WithPackage("google.cloud.test.v1").
			WithMethods(
				api.NewTestMethod("Unbound").
					WithInput(resp).
					WithOutput(resp).
					WithPathInfo(nil),
			)

		model := api.NewTestAPI(
			[]*api.Message{plainReq, autoReq, dataReq, resp},
			[]*api.Enum{kind},
			[]*api.Service{plainSvc, autoSvc, dataSvc, emptySvc},
		).WithPackageName("google.cloud.test.v1")
		if err := api.CrossReference(model); err != nil {
			t.Fatal(err)
		}

		swiftPkg := swiftConfig(t, nil)
		swiftPkg.PerServiceTraits = true
		library := &config.Library{Swift: swiftPkg}
		if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
			t.Fatal(err)
		}

		for _, check := range []struct {
			file           string
			wantPrefix     string
			wantFoundation bool
		}{
			{
				file:           "Kind.swift",
				wantPrefix:     "// limitations under the License.\n\n#if PlainService\n/// - Note:",
				wantFoundation: false,
			},
			{
				file:           "PlainRequest.swift",
				wantPrefix:     "// limitations under the License.\n\n#if PlainService\npublic import GoogleWKT\n\npublic struct PlainRequest:",
				wantFoundation: false,
			},
			{
				file:           "DataRequest.swift",
				wantPrefix:     "// limitations under the License.\n\n#if DataService\npublic import Foundation\npublic import GoogleWKT\n\npublic struct DataRequest:",
				wantFoundation: true,
			},
			{
				file:           "PlainService.swift",
				wantPrefix:     "// limitations under the License.\n\n#if PlainService\n@_spi(GoogleCloudInternal) public import GoogleGax",
				wantFoundation: false,
			},
			{
				file:           "AutoService.swift",
				wantPrefix:     "// limitations under the License.\n\n#if AutoService\nimport Foundation\n@_spi(GoogleCloudInternal) public import GoogleGax",
				wantFoundation: true,
			},
			{
				file:           "DataService.swift",
				wantPrefix:     "// limitations under the License.\n\n#if DataService\npublic import Foundation\n@_spi(GoogleCloudInternal) public import GoogleGax",
				wantFoundation: true,
			},
			{
				file:           "PlainService+Transport.swift",
				wantPrefix:     "// limitations under the License.\n\n#if PlainService\nimport Foundation\n@_spi(GoogleCloudInternal) import GoogleGax",
				wantFoundation: true,
			},
			{
				file:           "EmptyService+Transport.swift",
				wantPrefix:     "// limitations under the License.\n\n#if EmptyService\n@_spi(GoogleCloudInternal) import GoogleGax",
				wantFoundation: false,
			},
		} {
			path := filepath.Join(outDir, "Sources", "GoogleCloudTestV1", check.file)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			contentStr := string(content)
			if !strings.Contains(contentStr, check.wantPrefix) {
				t.Errorf("%s missing expected header block %q:\n%s", check.file, check.wantPrefix, contentStr)
			}
			if gotFoundation := strings.Contains(contentStr, "Foundation"); gotFoundation != check.wantFoundation {
				t.Errorf("%s contains Foundation = %v, want %v:\n%s", check.file, gotFoundation, check.wantFoundation, contentStr)
			}
		}
	})

	t.Run("gated message without imports omits extra blank line", func(t *testing.T) {
		outDir := t.TempDir()

		msg := api.NewTestMessage("EmptyWKT").WithPackage(wellKnownProtobufPackage)
		svc := api.NewTestService("WKTService").
			WithPackage(wellKnownProtobufPackage).
			WithMethods(
				api.NewTestMethod("Get").
					WithInput(msg).
					WithOutput(msg).
					WithVerb("GET").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("wkt").Build()),
			)
		model := api.NewTestAPI([]*api.Message{msg}, nil, []*api.Service{svc}).
			WithPackageName(wellKnownProtobufPackage)
		if err := api.CrossReference(model); err != nil {
			t.Fatal(err)
		}

		library := &config.Library{
			Swift: &config.SwiftPackage{
				LibraryNameOverride: wellKnownSwiftPackage,
				PerServiceTraits:    true,
			},
		}
		if err := Generate(t.Context(), model, outDir, library, nil); err != nil {
			t.Fatal(err)
		}

		content, err := os.ReadFile(filepath.Join(outDir, "Sources", "GoogleWKT", "WKTEmptyWKT.swift"))
		if err != nil {
			t.Fatal(err)
		}
		contentStr := string(content)
		want := "// limitations under the License.\n\n#if WKTService\npublic struct WKTEmptyWKT:"
		if !strings.Contains(contentStr, want) {
			t.Errorf("WKTEmptyWKT.swift missing expected header %q:\n%s", want, contentStr)
		}
		if strings.Contains(contentStr, "Foundation") {
			t.Errorf("WKTEmptyWKT.swift unexpectedly contains Foundation:\n%s", contentStr)
		}
	})
}
