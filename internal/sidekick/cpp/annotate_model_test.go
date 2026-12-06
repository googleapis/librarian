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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateModel(t *testing.T) {
	wantBulk := expectedBoilerPlate()
	for _, test := range []struct {
		name            string
		copyrightYear   string
		model           *api.API
		want            *modelAnnotations
		wantSourcesYear string
	}{
		{
			name:          "clamps pre-2024 sources copyright year",
			copyrightYear: "2021",
			model:         api.NewTestAPI(nil, nil, nil),
			want: &modelAnnotations{
				CopyrightYear: "2021",
				BoilerPlate:   wantBulk,
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantSourcesYear: "2024",
		},
		{
			name:          "preserves post-2024 sources copyright year and traverses elements",
			copyrightYear: "2026",
			model: api.NewTestAPI(
				[]*api.Message{api.NewTestMessage("Secret")},
				[]*api.Enum{api.NewTestEnum("State")},
				[]*api.Service{api.NewTestService("SecretManagerService")},
			),
			want: &modelAnnotations{
				CopyrightYear: "2026",
				BoilerPlate:   wantBulk,
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantSourcesYear: "2026",
		},
		{
			name:          "compares sources copyright year numerically past 9999",
			copyrightYear: "10000",
			model:         api.NewTestAPI(nil, nil, nil),
			want: &modelAnnotations{
				CopyrightYear: "10000",
				BoilerPlate:   wantBulk,
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantSourcesYear: "10000",
		},
		{
			name:          "clamps non-numeric copyright year to 2024",
			copyrightYear: "invalid",
			model:         api.NewTestAPI(nil, nil, nil),
			want: &modelAnnotations{
				CopyrightYear: "invalid",
				BoilerPlate:   wantBulk,
				ProtoFileName: "google/cloud/secretmanager/v1/service.proto",
			},
			wantSourcesYear: "2024",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := newTestCodec()
			c.CopyrightYear = test.copyrightYear
			if err := c.annotateModel(test.model); err != nil {
				t.Fatal(err)
			}
			got, ok := test.model.Codec().(*modelAnnotations)
			if !ok {
				t.Fatalf("expected *modelAnnotations, got %T", test.model.Codec())
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if got.SourcesCopyrightYear() != test.wantSourcesYear {
				t.Errorf("SourcesCopyrightYear() = %q, want %q", got.SourcesCopyrightYear(), test.wantSourcesYear)
			}
		})
	}
}

func expectedBoilerPlate() []string {
	bulk := license.HeaderBulk()
	lines := make([]string, len(bulk))
	for i, line := range bulk {
		if strings.HasPrefix(line, "     https://") {
			lines[i] = " " + line
			continue
		}
		lines[i] = line
	}
	return lines
}
