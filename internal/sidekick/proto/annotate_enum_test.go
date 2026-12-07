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

func TestAnnotateEnum(t *testing.T) {
	c := newCodec(&Config{})
	enum := api.NewTestEnum("views").WithValues(
		api.NewTestEnumValue("DEFAULT", 0),
		api.NewTestEnumValue("WITH_UTILIZATION", 1).WithDocumentation("Utilization data is included in the response."),
	)

	got := c.annotateEnum(enum)
	want := &EnumAnnotation{
		Values: []*EnumValueAnnotation{
			{Name: "DEFAULT", Description: ""},
			{Name: "WITH_UTILIZATION", Description: "Utilization data is included in the response."},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("annotateEnum() mismatch (-want +got):\n%s", diff)
	}

	wantLines := []string{
		"DEFAULT:",
		"WITH_UTILIZATION: Utilization data is included in the response.",
	}
	if diff := cmp.Diff(wantLines, got.commentLines(1)); diff != "" {
		t.Errorf("commentLines() mismatch (-want +got):\n%s", diff)
	}

	// Idempotent reuse check.
	if c.annotateEnum(enum) != got {
		t.Error("expected second annotateEnum call to reuse existing annotation")
	}
}
