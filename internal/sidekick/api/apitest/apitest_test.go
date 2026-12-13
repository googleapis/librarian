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

package apitest_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
)

func TestIgnoreSourceLocations(t *testing.T) {
	wantMsg := api.NewTestMessage("Widget").WithFields(
		api.NewTestField("id"),
	).WithOneOfs(
		api.NewTestOneOf("kind"),
	)
	gotMsg := api.NewTestMessage("Widget").WithFields(
		api.NewTestField("id"),
	).WithOneOfs(
		api.NewTestOneOf("kind"),
	)
	wantEnum := api.NewTestEnum("Status").WithValues(
		api.NewTestEnumValue("ACTIVE", 1),
	)
	gotEnum := api.NewTestEnum("Status").WithValues(
		api.NewTestEnumValue("ACTIVE", 1),
	)
	wantSvc := api.NewTestService("Svc").WithMethods(
		api.NewTestMethod("Get"),
	)
	gotSvc := api.NewTestService("Svc").WithMethods(
		api.NewTestMethod("Get"),
	)

	wantAPI := api.NewTestAPI([]*api.Message{wantMsg}, []*api.Enum{wantEnum}, []*api.Service{wantSvc})
	gotAPI := api.NewTestAPI([]*api.Message{gotMsg}, []*api.Enum{gotEnum}, []*api.Service{gotSvc}).
		WithSourceLocation(".test.Widget", "widget.spec", 10).
		WithSourceLocation(".test.Status", "status.spec", 20).
		WithSourceLocation(".test.Svc", "svc.spec", 30)

	if diff := cmp.Diff(wantAPI, gotAPI, apitest.CmpOptions(), apitest.IgnoreModels()); diff == "" {
		t.Fatal("expected diff without IgnoreSourceLocations()")
	}
	if diff := cmp.Diff(wantAPI, gotAPI, apitest.CmpOptions(), apitest.IgnoreModels(), apitest.IgnoreSourceLocations()); diff != "" {
		t.Errorf("unexpected API diff with IgnoreSourceLocations() (-want +got):\n%s", diff)
	}
}
