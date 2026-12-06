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
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestDeterminePagination(t *testing.T) {
	itemMsg := api.NewTestMessage("Bar").WithPackage("test.v1").
		WithSourceFile("test/v1/service.proto").WithSourceLine(12)
	secondMsg := api.NewTestMessage("Baz").WithPackage("test.v1")
	uint32Val := api.NewTestMessage("UInt32Value").WithPackage("google.protobuf")
	int32Val := api.NewTestMessage("Int32Value").WithPackage("google.protobuf")
	bqJob := api.NewTestMessage("ListFormatJob").WithPackage("google.cloud.bigquery.v2").
		WithSourceFile("google/cloud/bigquery/v2/job.proto").WithSourceLine(50)
	bqStruct := api.NewTestMessage("Struct").WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/struct.proto").WithSourceLine(51)

	aipReq := api.NewTestMessage("ListBarsRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("page_size").WithType(api.TypezInt32),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	aipMsgResp := api.NewTestMessage("ListBarsResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
		api.NewTestField("bars").WithMessageType(itemMsg).WithRepeated().WithNumber(2),
		api.NewTestField("extras").WithMessageType(secondMsg).WithRepeated().WithNumber(5),
	)
	aipStringResp := api.NewTestMessage("ListNamesResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
		api.NewTestField("names").WithType(api.TypezString).WithRepeated().WithNumber(2),
	)
	aipMultiStringResp := api.NewTestMessage("ListMultiStringsResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
		api.NewTestField("names").WithType(api.TypezString).WithRepeated().WithNumber(2),
		api.NewTestField("aliases").WithType(api.TypezString).WithRepeated().WithNumber(3),
	)
	aipKeywordResp := api.NewTestMessage("ListNamespacesResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
		api.NewTestField("namespace").WithMessageType(itemMsg).WithRepeated().WithNumber(2),
	)

	altReq := api.NewTestMessage("ComputeListRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("max_results").WithType(api.TypezUint32),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	altRepeatedResp := api.NewTestMessage("ComputeListResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("items").WithMessageType(itemMsg).WithRepeated().WithNumber(1),
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
	)
	altMap := api.NewMapBuilder().
		WithID(".test.v1.AggregatedResponse.ItemsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithMessageType(itemMsg)).
		Build()
	altMapResp := api.NewTestMessage("AggregatedResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("items").WithMapType(altMap).WithNumber(1),
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
	)

	bqUInt32Req := api.NewTestMessage("ListJobsRequest").WithPackage("google.cloud.bigquery.v2").WithFields(
		api.NewTestField("max_results").WithMessageType(uint32Val),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	bqJobsResp := api.NewTestMessage("ListJobsResponse").WithPackage("google.cloud.bigquery.v2").WithFields(
		api.NewTestField("jobs").WithMessageType(bqJob).WithRepeated(),
		api.NewTestField("next_page_token").WithType(api.TypezString),
	)
	bqInt32Req := api.NewTestMessage("ListRowsRequest").WithPackage("google.cloud.bigquery.v2").WithFields(
		api.NewTestField("max_results").WithMessageType(int32Val),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	bqRowsResp := api.NewTestMessage("ListRowsResponse").WithPackage("google.cloud.bigquery.v2").WithFields(
		api.NewTestField("rows").WithMessageType(bqStruct).WithRepeated(),
		api.NewTestField("next_page_token").WithType(api.TypezString),
	)
	bqNonRepeatedResp := api.NewTestMessage("BadBQResponse").WithPackage("google.cloud.bigquery.v2").WithFields(
		api.NewTestField("jobs").WithMessageType(bqJob),
		api.NewTestField("next_page_token").WithType(api.TypezString),
	)

	bqOverrides := []*config.CppPaginationOverride{
		{FieldName: "jobs", MessageType: "google.cloud.bigquery.v2.ListFormatJob"},
		{FieldName: "rows", MessageType: "google.protobuf.Struct"},
	}

	for _, test := range []struct {
		name          string
		method        *api.Method
		overrides     []*config.CppPaginationOverride
		want          *paginationInfo
		wantPaginated bool
	}{
		{
			name:          "AIP-4233 repeated message with lowest tag number first",
			method:        api.NewTestMethod("ListBars").WithInput(aipReq).WithOutput(aipMsgResp),
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "bars",
				RangeOutputCppType: "test::v1::Bar",
			},
		},
		{
			name:          "AIP-4233 single repeated string exception",
			method:        api.NewTestMethod("ListNames").WithInput(aipReq).WithOutput(aipStringResp),
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "names",
				IsString:           true,
				RangeOutputCppType: "std::string",
			},
		},
		{
			name:          "AIP-4233 multiple repeated string fields not paginated",
			method:        api.NewTestMethod("ListMulti").WithInput(aipReq).WithOutput(aipMultiStringResp),
			wantPaginated: false,
			want:          nil,
		},
		{
			name:          "AIP-4233 escapes C++ keyword repeated field accessor",
			method:        api.NewTestMethod("ListNamespaces").WithInput(aipReq).WithOutput(aipKeywordResp),
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "namespace_",
				RangeOutputCppType: "test::v1::Bar",
			},
		},
		{
			name:          "streaming method is never paginated",
			method:        api.NewTestMethod("StreamBars").WithInput(aipReq).WithOutput(aipMsgResp).WithServerSideStreaming(),
			wantPaginated: false,
			want:          nil,
		},
		{
			name:          "Alternate Compute repeated message pagination",
			method:        api.NewTestMethod("List").WithInput(altReq).WithOutput(altRepeatedResp),
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "items",
				RangeOutputCppType: "test::v1::Bar",
			},
		},
		{
			name:          "Alternate Compute map items pagination",
			method:        api.NewTestMethod("AggregatedList").WithInput(altReq).WithOutput(altMapResp),
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "items",
				RangeOutputCppType: "std::pair<std::string, test::v1::Bar>",
			},
		},
		{
			name:          "Configured BigQuery pagination with UInt32Value max_results",
			method:        api.NewTestMethod("ListJobs").WithInput(bqUInt32Req).WithOutput(bqJobsResp),
			overrides:     bqOverrides,
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "jobs",
				RangeOutputCppType: "google::cloud::bigquery::v2::ListFormatJob",
			},
		},
		{
			name:          "Configured BigQuery pagination with Int32Value max_results and Struct rows",
			method:        api.NewTestMethod("ListRows").WithInput(bqInt32Req).WithOutput(bqRowsResp),
			overrides:     bqOverrides,
			wantPaginated: true,
			want: &paginationInfo{
				FieldName:          "rows",
				RangeOutputCppType: "google::protobuf::Struct",
			},
		},
		{
			name:          "Configured BigQuery targets ignored without overrides",
			method:        api.NewTestMethod("ListJobsWithoutOverride").WithInput(bqUInt32Req).WithOutput(bqJobsResp),
			wantPaginated: false,
			want:          nil,
		},
		{
			name:          "Configured BigQuery non-repeated items rejected",
			method:        api.NewTestMethod("BadBQ").WithInput(bqUInt32Req).WithOutput(bqNonRepeatedResp),
			overrides:     bqOverrides,
			wantPaginated: false,
			want:          nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if diff := cmp.Diff(test.wantPaginated, isPaginated(test.method, test.overrides)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			got, err := determinePagination(test.method, test.overrides)
			if err != nil {
				t.Fatal(err)
			}
			opts := []cmp.Option{cmpopts.IgnoreFields(paginationInfo{}, "ItemMessage")}
			if diff := cmp.Diff(test.want, got, opts...); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeterminePagination_Error(t *testing.T) {
	firstMsg := api.NewTestMessage("Foo").WithPackage("test.v1")
	secondMsg := api.NewTestMessage("Bar").WithPackage("test.v1")
	req := api.NewTestMessage("ListRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("page_size").WithType(api.TypezInt32),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	resp := api.NewTestMessage("ListResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(1),
		api.NewTestField("first_appearing").WithMessageType(firstMsg).WithRepeated().WithNumber(3),
		api.NewTestField("lower_number").WithMessageType(secondMsg).WithRepeated().WithNumber(2),
	)
	method := api.NewTestMethod("ListInvalid").WithInput(req).WithOutput(resp)

	_, gotErr := determinePagination(method, nil)
	if !errors.Is(gotErr, errInvalidPaginationOrder) {
		t.Errorf("determinePagination() error = %v, wantErr %v", gotErr, errInvalidPaginationOrder)
	}
	if isPaginated(method, nil) {
		t.Error("expected isPaginated to be false on invalid pagination order")
	}
}
