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

func TestAnnotateEnumValue(t *testing.T) {
	c := newCodec(&Config{})
	for _, test := range []struct {
		name string
		ev   *api.EnumValue
		want *EnumValueAnnotation
	}{
		{
			name: "empty description",
			ev:   api.NewTestEnumValue("DEFAULT", 0),
			want: &EnumValueAnnotation{Name: "DEFAULT", Description: ""},
		},
		{
			name: "rewrites relative documentation links",
			ev:   api.NewTestEnumValue("ACTIVE", 1).WithDocumentation("See [guide](/compute/docs/guide)."),
			want: &EnumValueAnnotation{
				Name:        "ACTIVE",
				Description: "See [guide](https://cloud.google.com/compute/docs/guide).",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := c.annotateEnumValue(test.ev)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("annotateEnumValue() mismatch (-want +got):\n%s", diff)
			}
			// Calling a second time must return the cached annotation without panicking.
			gotAgain := c.annotateEnumValue(test.ev)
			if gotAgain != got {
				t.Error("expected second annotateEnumValue call to reuse existing annotation")
			}
		})
	}
}
