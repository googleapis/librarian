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

package cpp

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateEnumValue(t *testing.T) {
	value := api.NewTestEnumValue("ENABLED", 1)
	enum := api.NewTestEnum("State").WithValues(value)
	model := api.NewTestAPI(nil, []*api.Enum{enum}, nil)
	c := newTestCodec()
	if err := c.annotateModel(model); err != nil {
		t.Fatal(err)
	}
	got, ok := value.Codec().(*enumValueAnnotations)
	if !ok {
		t.Fatalf("expected *enumValueAnnotations, got %T", value.Codec())
	}
	want := &enumValueAnnotations{Name: "ENABLED"}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(enumValueAnnotations{}, "Enum")); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
