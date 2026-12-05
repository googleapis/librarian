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

func TestIgnoreProtoMetadata(t *testing.T) {
	gotMsg := api.NewTestMessage("Book").
		WithSourceFile("books.proto").
		WithSourceLine(10).
		WithRawDocumentation(" Book.\n").
		WithFields(
			api.NewTestField("name").
				WithType(api.TypezString).
				WithNumber(1).
				WithHasPresence(true).
				WithFormatUUID4(true).
				WithSourceFile("books.proto").
				WithSourceLine(12).
				WithRawDocumentation(" Name.\n"),
		).
		WithOneOfs(
			api.NewTestOneOf("payload").
				WithSourceFile("books.proto").
				WithSourceLine(14).
				WithRawDocumentation(" Payload oneof.\n").
				WithFields(
					api.NewTestField("text").
						WithType(api.TypezString).
						WithNumber(2).
						WithHasPresence(true).
						WithSourceFile("books.proto").
						WithSourceLine(15).
						WithRawDocumentation(" Text payload.\n"),
				),
		)
	wantMsg := api.NewTestMessage("Book").
		WithFields(api.NewTestField("name").WithType(api.TypezString)).
		WithOneOfs(
			api.NewTestOneOf("payload").
				WithFields(api.NewTestField("text").WithType(api.TypezString)),
		)

	apitest.CheckMessage(t, gotMsg, wantMsg, apitest.IgnoreProtoMetadata())

	gotMap := api.NewTestMapWithFields(
		".test.Book.LabelsEntry",
		api.NewTestField("key").
			WithType(api.TypezString).
			WithNumber(1).
			WithSourceFile("books.proto").
			WithSourceLine(18).
			WithRawDocumentation(" Key.\n"),
		api.NewTestField("value").
			WithType(api.TypezString).
			WithNumber(2).
			WithSourceFile("books.proto").
			WithSourceLine(18).
			WithRawDocumentation(" Value.\n"),
	)
	wantMap := api.NewTestMapWithFields(
		".test.Book.LabelsEntry",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithType(api.TypezString),
	)
	apitest.CheckMap(t, gotMap, wantMap, apitest.IgnoreProtoMetadata())

	gotEnum := api.NewTestEnum("State").
		WithSourceFile("books.proto").
		WithSourceLine(20).
		WithRawDocumentation(" State.\n").
		WithValues(
			api.NewTestEnumValue("ACTIVE", 1).
				WithSourceFile("books.proto").
				WithSourceLine(21).
				WithRawDocumentation(" Active.\n"),
		)
	wantEnum := api.NewTestEnum("State").
		WithValues(api.NewTestEnumValue("ACTIVE", 1))

	apitest.CheckEnum(t, *gotEnum, *wantEnum, apitest.IgnoreProtoMetadata())

	gotMethod := api.NewTestMethod("GetBook").
		WithSourceFile("books.proto").
		WithSourceLine(31).
		WithRawDocumentation(" GetBook.\n").
		WithOperationService("GlobalOperations").
		WithRawMethodSignatures("", "name").
		WithRawHTTP(&api.RawHTTPRule{Verb: "GET", Path: "/v1/{name=books/*}"}).
		WithProtoRawHTTP(&api.RawHTTPRule{Verb: "GET", Path: "/v1/{name=books/*}"}).
		WithRawRoutingParameters(&api.RawRoutingParameter{Field: "name"}).
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true).
		WithConfiguredAutoPopulatedFieldNames("request_id").
		WithIdempotencyLevel(1)
	wantMethod := api.NewTestMethod("GetBook")

	gotSvc := api.NewTestService("BookService").
		WithSourceFile("books.proto").
		WithSourceLine(30).
		WithRawDocumentation(" Service.\n").
		WithOAuthScopes("scope").
		WithAPIVersion("v1").
		WithMethods(gotMethod)
	wantSvc := api.NewTestService("BookService").
		WithMethods(wantMethod)

	apitest.CheckService(t, gotSvc, wantSvc, apitest.IgnoreProtoMetadata())
	apitest.CheckMethod(t, gotSvc, "GetBook", wantMethod, apitest.IgnoreProtoMetadata())

	gotAPI := api.NewTestAPI(nil, nil, nil).
		WithSourceLocation("test.Book", "books.proto", 10).
		WithFileDependencies("books.proto", "google/protobuf/empty.proto").
		WithServiceProtoFiles("books.proto")
	wantAPI := api.NewTestAPI(nil, nil, nil)
	if diff := cmp.Diff(wantAPI, gotAPI, apitest.AllowUnexported(), apitest.IgnoreProtoMetadata()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
