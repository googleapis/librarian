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
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateMessage(t *testing.T) {
	nestedMsg := api.NewTestMessage("Nested")
	nestedEnum := api.NewTestEnum("NestedState").WithValues(api.NewTestEnumValue("ACTIVE", 1))
	message := api.NewTestMessage("Secret").
		WithFields(api.NewTestField("name").WithType(api.TypezString)).
		WithOneOfs(api.NewTestOneOf("expiration").WithFields(api.NewTestField("ttl").WithType(api.TypezString))).
		WithMessages(nestedMsg).
		WithEnums(nestedEnum)
	model := api.NewTestAPI([]*api.Message{message}, nil, nil)
	c := newTestCodec()
	if err := c.annotateModel(model); err != nil {
		t.Fatal(err)
	}
	got, ok := message.Codec().(*messageAnnotations)
	if !ok {
		t.Fatalf("expected *messageAnnotations, got %T", message.Codec())
	}
	want := &messageAnnotations{Name: "Secret"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if _, ok := nestedMsg.Codec().(*messageAnnotations); !ok {
		t.Errorf("expected nested message to be annotated, got %T", nestedMsg.Codec())
	}
	if _, ok := nestedEnum.Codec().(*enumAnnotations); !ok {
		t.Errorf("expected nested enum to be annotated, got %T", nestedEnum.Codec())
	}
}
