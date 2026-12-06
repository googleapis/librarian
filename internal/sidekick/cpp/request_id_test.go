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

func TestMeetsRequestIDRequirements(t *testing.T) {
	for _, test := range []struct {
		name  string
		field *api.Field
		want  bool
	}{
		{
			name:  "nil field",
			field: nil,
			want:  false,
		},
		{
			name:  "valid UUID4 string without presence",
			field: api.NewTestField("treat_as_request_id").WithType(api.TypezString).WithFormatUUID4(true),
			want:  true,
		},
		{
			name: "required behavior still allowed per request_id.cc",
			field: api.NewTestField("request_id").
				WithType(api.TypezString).
				WithBehavior(api.FieldBehaviorRequired).
				WithFormatUUID4(true),
			want: true,
		},
		{
			name:  "non-string bytes rejected",
			field: api.NewTestField("request_id").WithType(api.TypezBytes).WithFormatUUID4(true),
			want:  false,
		},
		{
			name:  "repeated string rejected",
			field: api.NewTestField("request_id").WithType(api.TypezString).WithRepeated().WithFormatUUID4(true),
			want:  false,
		},
		{
			name:  "proto3 optional rejected",
			field: api.NewTestField("request_id").WithType(api.TypezString).WithOptional().WithFormatUUID4(true),
			want:  false,
		},
		{
			name:  "oneof rejected",
			field: api.NewTestField("request_id").WithType(api.TypezString).WithOneOf().WithFormatUUID4(true),
			want:  false,
		},
		{
			name:  "proto2 optional rejected",
			field: api.NewTestField("request_id").WithType(api.TypezString).WithProto2Optional().WithFormatUUID4(true),
			want:  false,
		},
		{
			name:  "missing UUID4 format rejected",
			field: api.NewTestField("request_id").WithType(api.TypezString),
			want:  false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := meetsRequestIDRequirements(test.field)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRequestIDFieldName(t *testing.T) {
	reqMsg := api.NewTestMessage("CreateRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("bad_format").WithType(api.TypezString),
		api.NewTestField("alternative_id").WithType(api.TypezString).WithFormatUUID4(true),
		api.NewTestField("second_id").WithType(api.TypezString).WithFormatUUID4(true),
		api.NewTestField("operator").WithType(api.TypezString).WithFormatUUID4(true),
	)

	for _, test := range []struct {
		name   string
		method *api.Method
		want   string
	}{
		{
			name:   "nil method",
			method: nil,
			want:   "",
		},
		{
			name:   "no configured auto_populated_fields returns empty even when UUID4 field exists",
			method: api.NewTestMethod("Create").WithInput(reqMsg),
			want:   "",
		},
		{
			name: "selects first qualifying configured field skipping missing and invalid entries",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithConfiguredAutoPopulatedFieldNames("missing", "bad_format", "alternative_id", "second_id"),
			want: "alternative_id",
		},
		{
			name: "returns empty when no configured field qualifies",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithConfiguredAutoPopulatedFieldNames("missing", "bad_format"),
			want: "",
		},
		{
			name: "escapes C++ keyword request ID accessor",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithConfiguredAutoPopulatedFieldNames("operator"),
			want: "operator_",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := requestIDFieldName(test.method)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
