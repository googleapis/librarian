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
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDefaultOutput(t *testing.T) {
	for _, test := range []struct {
		name       string
		libName    string
		defaultOut string
		want       string
	}{
		{
			name:       "with default output",
			libName:    "compute",
			defaultOut: "protos",
			want:       filepath.Join("protos", "compute"),
		},
		{
			name:       "empty default output",
			libName:    "compute",
			defaultOut: "",
			want:       "compute",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := DefaultOutput(test.libName, test.defaultOut)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("DefaultOutput(%q, %q) mismatch (-want +got):\n%s", test.libName, test.defaultOut, diff)
			}
		})
	}
}
