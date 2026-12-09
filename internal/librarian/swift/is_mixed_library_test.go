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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestIsMixedLibrary(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want bool
	}{
		{"mixed library", &config.Library{Swift: &config.SwiftPackage{Modules: []*config.SwiftModule{{}}}}, true},
		{"nil swift", &config.Library{}, false},
		{"fully generated library", &config.Library{Swift: &config.SwiftPackage{}}, false},
		{
			name: "offboarded library with modules",
			lib: &config.Library{
				Offboarded: true,
				Output:     "generated/swift-google-cloud-timeseriesinsights-v1/Sources/GoogleCloudTimeseriesInsightsV1/version",
				Swift:      &config.SwiftPackage{Modules: []*config.SwiftModule{{}}},
			},
			want: false,
		},
		{
			name: "offboarded library with custom output",
			lib: &config.Library{
				Offboarded: true,
				Output:     "pkgs/custom",
			},
			want: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := IsMixedLibrary(test.lib)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
