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

func TestAnnotateOneOf(t *testing.T) {
	c := newCodec(&Config{})
	oneof := api.NewTestOneOf("targetChoice")
	got := c.annotateOneOf(oneof)
	want := &OneOfAnnotation{Name: "target_choice"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("annotateOneOf() mismatch (-want +got):\n%s", diff)
	}
	if c.annotateOneOf(oneof) != got {
		t.Error("expected second annotateOneOf call to reuse existing annotation")
	}
}
