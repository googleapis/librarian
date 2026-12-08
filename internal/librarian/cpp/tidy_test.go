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
	"github.com/googleapis/librarian/internal/config"
)

func TestTidy(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.Library
	}{
		{
			name: "nil library",
			lib:  nil,
			want: nil,
		},
		{
			name: "clears empty cpp block",
			lib: &config.Library{
				Name: "empty",
				Cpp:  &config.CppLibrary{},
			},
			want: &config.Library{
				Name: "empty",
			},
		},
		{
			name: "preserves non-empty cpp block",
			lib: &config.Library{
				Name: "modelarmor",
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
				},
			},
			want: &config.Library{
				Name: "modelarmor",
				Cpp: &config.CppLibrary{
					GenerateScaffold: new(true),
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Tidy(test.lib)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
