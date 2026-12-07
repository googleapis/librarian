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

package rust

import (
	"testing"

	libconfig "github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateModel_ReservedRawIdentifiers(t *testing.T) {
	primaryDataSource := api.NewTestMessage("PrimaryProductDataSource").
		WithPackage("google.shopping.merchant.datasources.v1").
		WithFields(
			api.NewTestField("self").WithType(api.TypezBool),
			api.NewTestField("crate").WithType(api.TypezString),
			api.NewTestField("super").WithType(api.TypezInt32),
		).
		WithOneOfs(
			api.NewTestOneOf("default_rule").WithFields(
				api.NewTestField("self").WithType(api.TypezBool),
				api.NewTestField("crate").WithType(api.TypezString),
				api.NewTestField("super").WithType(api.TypezInt32),
			),
		)

	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{primaryDataSource}, nil, nil).
		WithPackageName("google.shopping.merchant.datasources.v1")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
			"template-override": "templates/nosvc",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	modelRs := testhelper.ReadFile(t, outDir, "src", "model.rs")

	// Verify model.rs doesn't contain invalid raw identifiers.
	testhelper.CheckNotContains(t, "src/model.rs", modelRs, "r#self", "r#Self", "r#crate", "r#super")

	// Verify oneof enum variant, branch accessors, setters, and struct field definitions.
	testhelper.CheckContains(t, "src/model.rs", modelRs,
		"Self_(bool)",
		"pub fn self_(&self) -> std::option::Option<&bool>",
		"pub fn crate_(&self) -> std::option::Option<&std::string::String>",
		"pub fn super_(&self) -> std::option::Option<&i32>",
		"pub fn set_self<",
		"pub fn set_crate<",
		"pub fn set_super<",
		"pub self_: bool",
		"pub crate_: std::string::String",
		"pub super_: i32",
	)
}
