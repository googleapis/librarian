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

func TestIgnoreProtoMetadata(t *testing.T) {
	wantMsg := api.NewTestMessage("Widget").WithFields(api.NewTestField("id"))
	gotMsg := api.NewTestMessage("Widget").WithFields(api.NewTestField("id"))

	wantAPI := api.NewTestAPI([]*api.Message{wantMsg}, nil, nil)
	gotAPI := api.NewTestAPI([]*api.Message{gotMsg}, nil, nil).
		WithSourceLocation(".test.Widget", "widget.proto", 12)

	if diff := cmp.Diff(wantAPI, gotAPI, apitest.AllowUnexported(), apitest.IgnoreModels()); diff == "" {
		t.Fatal("expected diff without IgnoreProtoMetadata()")
	}
	if diff := cmp.Diff(wantAPI, gotAPI, apitest.AllowUnexported(), apitest.IgnoreProtoMetadata(), apitest.IgnoreModels()); diff != "" {
		t.Errorf("unexpected API diff with IgnoreProtoMetadata() (-want +got):\n%s", diff)
	}
}

func TestCheckHelpers_ExtraOptions(t *testing.T) {
	ignoreDocumentation := cmp.FilterPath(func(p cmp.Path) bool {
		return p.Last().String() == ".documentation"
	}, cmp.Ignore())

	gotMsg := api.NewTestMessage("Book").
		WithDocumentation("got doc").
		WithFields(api.NewTestField("name").WithType(api.TypezString).WithDocumentation("got field")).
		WithOneOfs(api.NewTestOneOf("payload").WithDocumentation("got oneof"))
	wantMsg := api.NewTestMessage("Book").
		WithFields(api.NewTestField("name").WithType(api.TypezString)).
		WithOneOfs(api.NewTestOneOf("payload"))
	apitest.CheckMessage(t, gotMsg, wantMsg, ignoreDocumentation)

	gotMap := api.NewTestMapWithFields(
		".test.Book.LabelsEntry",
		api.NewTestField("key").WithType(api.TypezString).WithDocumentation("got key"),
		api.NewTestField("value").WithType(api.TypezString).WithDocumentation("got val"),
	)
	wantMap := api.NewTestMapWithFields(
		".test.Book.LabelsEntry",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithType(api.TypezString),
	)
	apitest.CheckMap(t, gotMap, wantMap, ignoreDocumentation)

	gotEnum := api.NewTestEnum("State").
		WithDocumentation("got enum").
		WithValues(api.NewTestEnumValue("ACTIVE", 1).WithDocumentation("got val"))
	wantEnum := api.NewTestEnum("State").
		WithValues(api.NewTestEnumValue("ACTIVE", 1))
	apitest.CheckEnum(t, *gotEnum, *wantEnum, ignoreDocumentation)

	gotMethod := api.NewTestMethod("GetBook").WithDocumentation("got method")
	wantMethod := api.NewTestMethod("GetBook")
	gotSvc := api.NewTestService("BookService").
		WithDocumentation("got svc").
		WithMethods(gotMethod)
	wantSvc := api.NewTestService("BookService").
		WithMethods(wantMethod)

	apitest.CheckService(t, gotSvc, wantSvc, ignoreDocumentation)
	apitest.CheckMethod(t, gotSvc, "GetBook", wantMethod, ignoreDocumentation)
}
