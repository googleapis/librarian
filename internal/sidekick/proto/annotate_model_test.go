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

package proto

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateModelAndBuildExportFilesReadOnly(t *testing.T) {
	address := api.NewTestMessage("Address").WithFields(
		api.NewTestField("name").WithType(api.TypezString).WithOptional(),
	)
	getReq := api.NewTestMessage("getRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	getMethod := api.NewTestMethod("get").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("addresses").Build()).
		WithInput(getReq).
		WithOutput(address).
		WithSignatures(api.NewTestMethodSignature("project"))

	svc := api.NewTestService("addresses").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/compute").
		WithMethods(getMethod)

	model := api.NewTestAPI(
		[]*api.Message{address, getReq},
		nil,
		[]*api.Service{svc},
	).WithName("compute").WithVersion("v1").WithRevision("20261106")

	c := newCodec(&Config{
		CopyrightYear:        "2026",
		DiscoveryDocumentURL: "file:///workspace/generator/discovery/compute_public_google_rest_v1.json",
	})

	// buildExportFiles BEFORE annotateModel must leave model annotations nil.
	exportsBefore := c.buildExportFiles(model)
	if model.Codec() != nil {
		t.Fatal("buildExportFiles must not call SetAnnotations on model")
	}

	modelAnn, err := c.annotateModel(model, nil)
	if err != nil {
		t.Fatalf("annotateModel() error: %v", err)
	}
	if model.Codec() != modelAnn {
		t.Error("annotateModel() did not attach ModelAnnotation to model")
	}
	if len(modelAnn.CommonFiles) != 1 || len(modelAnn.ServiceFiles) != 1 {
		t.Fatalf("got %d common and %d service files, want 1 and 1", len(modelAnn.CommonFiles), len(modelAnn.ServiceFiles))
	}

	// buildExportFiles AFTER annotateModel must succeed without panicking and return identical output.
	exportsAfter := c.buildExportFiles(model)
	if diff := cmp.Diff(exportsBefore, exportsAfter); diff != "" {
		t.Errorf("buildExportFiles() before vs after annotateModel mismatch (-before +after):\n%s", diff)
	}
}
