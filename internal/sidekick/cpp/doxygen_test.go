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
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestFormatDoxygenLink(t *testing.T) {
	for _, test := range []struct {
		name     string
		fullName string
		file     string
		line     int
		want     string
	}{
		{
			name:     "message without leading dot",
			fullName: "google.cloud.test.v1.Response",
			file:     "google/cloud/test/v1/service.proto",
			line:     42,
			want:     "@googleapis_link{google::cloud::test::v1::Response,google/cloud/test/v1/service.proto#L42}",
		},
		{
			name:     "message with leading dot",
			fullName: ".google.cloud.test.v1.Response",
			file:     "google/cloud/test/v1/service.proto",
			line:     7,
			want:     "@googleapis_link{google::cloud::test::v1::Response,google/cloud/test/v1/service.proto#L7}",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatDoxygenLink(test.fullName, test.file, test.line)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestApplyCommentSubstitutions(t *testing.T) {
	subs := []*config.CppCommentSubstitution{
		nil,
		{Target: "", Replacement: "ignored"},
		{Target: "[groups](#google.monitoring.v3.Group)", Replacement: "[groups][google.monitoring.v3.Group]"},
		{Target: "foo", Replacement: "bar"},
		{Target: "bar", Replacement: "baz"},
	}
	got := applyCommentSubstitutions("See [groups](#google.monitoring.v3.Group) and foo.", subs)
	want := "See [groups][google.monitoring.v3.Group] and baz."
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestResolveCommentReferences(t *testing.T) {
	model := api.NewTestAPI(nil, nil, nil).
		WithSourceLocation("test.v1.Resource", "test/v1/service.proto", 10).
		WithSourceLocation("test.v1.Service.Other", "test/v1/service.proto", 25).
		WithSourceLocation("test.v1.State", "test/v1/service.proto", 30).
		WithSourceLocation("test.v1.Container.STATE_0", "test/v1/service.proto", 44)

	for _, test := range []struct {
		name        string
		comment     string
		model       *api.API
		isDiscovery bool
		want        []commentReference
	}{
		{
			name:    "nil model",
			comment: "[Resource][test.v1.Resource]",
			model:   nil,
			want:    nil,
		},
		{
			name:    "no references",
			comment: "Simple comment with [broken](link) only.",
			model:   model,
			want:    nil,
		},
		{
			name:    "multiple sorted and deduplicated references",
			comment: "Uses [Other][test.v1.Service.Other], [Resource][test.v1.Resource], [Missing][test.v1.Unknown], and [Resource][test.v1.Resource].",
			model:   model,
			want: []commentReference{
				{Symbol: "test.v1.Resource", File: "test/v1/service.proto", Line: 10},
				{Symbol: "test.v1.Service.Other", File: "test/v1/service.proto", Line: 25},
			},
		},
		{
			name:    "alternative nested enum value name fallback preserves original key",
			comment: "State [STATE_0][test.v1.Container.State.STATE_0] and [State][test.v1.State].",
			model:   model,
			want: []commentReference{
				{Symbol: "test.v1.Container.State.STATE_0", File: "test/v1/service.proto", Line: 44},
				{Symbol: "test.v1.State", File: "test/v1/service.proto", Line: 30},
			},
		},
		{
			name:        "discovery proto flag propagated without rewriting filename",
			comment:     "See [Resource][test.v1.Resource].",
			model:       model,
			isDiscovery: true,
			want: []commentReference{
				{Symbol: "test.v1.Resource", File: "test/v1/service.proto", Line: 10, IsDiscovery: true},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveCommentReferences(test.comment, test.model, test.isDiscovery)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatClassComments(t *testing.T) {
	model := api.NewTestAPI(nil, nil, nil).
		WithSourceLocation("test.v1.Request", "test/v1/common.proto", 9).
		WithSourceLocation("google.monitoring.v3.Group", "google/monitoring/v3/group.proto", 15)

	for _, test := range []struct {
		name               string
		svc                *api.Service
		effectiveName      string
		replacementComment string
		subs               []*config.CppCommentSubstitution
		want               classComments
	}{
		{
			name: "nil service",
			svc:  nil,
			want: classComments{},
		},
		{
			name:          "empty leading comment falls back to Client suffix",
			svc:           api.NewTestService("Service").WithPackage("test.v1"),
			effectiveName: "Service",
			want: classComments{
				Lines: []string{" ServiceClient"},
			},
		},
		{
			name: "multi-paragraph comment with references and api_version",
			svc: api.NewTestService("Disks").
				WithPackage("test.v1").
				WithRawDocumentation(" Service for disks.\n\n Uses [Request][test.v1.Request].\n").
				WithAPIVersion("2026-11-01"),
			effectiveName: "",
			want: classComments{
				Lines: []string{
					" Service for disks.",
					"",
					" Uses [Request][test.v1.Request].",
					"",
					" This client uses Disks version 2026-11-01.",
				},
				References: []commentReference{
					{Symbol: "test.v1.Request", File: "test/v1/common.proto", Line: 9},
				},
			},
		},
		{
			name: "declarative class substitution and service rename",
			svc: api.NewTestService("Publisher").
				WithPackage("google.monitoring.v3").
				WithRawDocumentation(" A brief description of Publisher.\n  Indented line.\n Use [groups](#google.monitoring.v3.Group).\n"),
			effectiveName: "TopicAdmin",
			subs: []*config.CppCommentSubstitution{
				{Target: "[groups](#google.monitoring.v3.Group)", Replacement: "[groups][google.monitoring.v3.Group]"},
			},
			want: classComments{
				Lines: []string{
					" A brief description of TopicAdmin.",
					"  Indented line.",
					" Use [groups][google.monitoring.v3.Group].",
				},
				References: []commentReference{
					{Symbol: "google.monitoring.v3.Group", File: "google/monitoring/v3/group.proto", Line: 15},
				},
			},
		},
		{
			name: "replacement comment overrides raw leading comment",
			svc: api.NewTestService("Publisher").
				WithPackage("google.pubsub.v1").
				WithRawDocumentation(" Original comment.\n"),
			effectiveName:      "TopicAdmin",
			replacementComment: " Custom replacement for Publisher.\n",
			want: classComments{
				Lines: []string{" Custom replacement for TopicAdmin."},
			},
		},
		{
			name: "triple newline and double-leading-space line 0",
			svc: api.NewTestService("Service").
				WithPackage("test.v1").
				WithRawDocumentation("  Line zero.\n\n\n Line three.\n"),
			effectiveName: "Service",
			want: classComments{
				Lines: []string{
					" Line zero.",
					"",
					" ",
					" Line three.",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatClassComments(test.svc, test.effectiveName, test.replacementComment, test.subs, model)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatParameterComment(t *testing.T) {
	reqMsg := api.NewTestMessage("CreateWidgetRequest").WithPackage("test.v1")
	longLines := make([]string, 25)
	for i := range longLines {
		longLines[i] = " Detail line."
	}
	longDoc := " Brief first paragraph.\n .\n\n" + strings.Join(longLines, "\n") + "\n"

	for _, test := range []struct {
		name  string
		field *api.Field
		subs  []*config.CppCommentSubstitution
		want  parameterComment
	}{
		{
			name:  "nil field",
			field: nil,
			want:  parameterComment{},
		},
		{
			name: "short parameter with keyword escaping and paragraph breaks",
			field: api.NewTestField("namespace").
				WithRawDocumentation(" Required. Resource namespace.\n\n Second paragraph.\n\n\n Third paragraph.\n .\n"),
			subs: []*config.CppCommentSubstitution{
				{Target: "Second paragraph.", Replacement: "Updated second paragraph."},
			},
			want: parameterComment{
				Name:      "namespace_",
				FirstLine: " Required. Resource namespace.",
				ContinuationLines: []string{
					" @n",
					" Updated second paragraph.",
					" @n",
					" Third paragraph.",
				},
				RawText: " Required. Resource namespace.\n @n\n Updated second paragraph.\n @n\n Third paragraph.",
			},
		},
		{
			name: "long parameter truncated after 20 newlines",
			field: api.NewTestField("widget").
				WithRawDocumentation(longDoc),
			want: parameterComment{
				Name:              "widget",
				FirstLine:         " Brief first paragraph.",
				Truncated:         true,
				InputTypeName:     "CreateWidgetRequest",
				InputTypeFullName: "test.v1.CreateWidgetRequest",
				RawText:           " Brief first paragraph.\nFor more information, see [CreateWidgetRequest][test.v1.CreateWidgetRequest].",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := formatParameterComment(test.field, reqMsg, test.subs)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveMethodReturn(t *testing.T) {
	emptyMsg := api.NewTestMessage("Empty").WithPackage("google.protobuf").
		WithSourceFile("google/protobuf/empty.proto").WithSourceLine(51)
	lroOpMsg := api.NewTestMessage("Operation").WithPackage("google.longrunning").
		WithSourceFile("google/longrunning/operations.proto").WithSourceLine(128)
	computeOpMsg := api.NewTestMessage("Operation").WithPackage("google.cloud.cpp.compute.v1").
		WithSourceFile("google/cloud/compute/v1/internal/common_016.proto").WithSourceLine(100)
	reqMsg := api.NewTestMessage("Request").WithPackage("test.v1").
		WithSourceFile("test/v1/common.proto").WithSourceLine(9)
	respMsg := api.NewTestMessage("Response").WithPackage("test.v1").
		WithSourceFile("test/v1/common.proto").WithSourceLine(11)
	metaMsg := api.NewTestMessage("Metadata").WithPackage("test.v1").
		WithSourceFile("test/v1/common.proto").WithSourceLine(13)
	itemMsg := api.NewTestMessage("Item").WithPackage("test.v1").
		WithSourceFile("test/v1/service.proto").WithSourceLine(20)

	listReq := api.NewTestMessage("ListItemsRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("page_size").WithType(api.TypezInt32),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	listResp := api.NewTestMessage("ListItemsResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("items").WithMessageType(itemMsg).WithRepeated().WithNumber(1),
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
	)
	listStringResp := api.NewTestMessage("ListNamesResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("names").WithType(api.TypezString).WithRepeated().WithNumber(1),
		api.NewTestField("next_page_token").WithType(api.TypezString).WithNumber(2),
	)
	altReq := api.NewTestMessage("AggregatedListRequest").WithPackage("test.v1").WithFields(
		api.NewTestField("max_results").WithType(api.TypezUint32),
		api.NewTestField("page_token").WithType(api.TypezString),
	)
	altMapType := api.NewMapBuilder().
		WithID(".test.v1.AggregatedListResponse.ItemsEntry").
		WithKey(api.NewTestField("key").WithType(api.TypezString)).
		WithValue(api.NewTestField("value").WithMessageType(itemMsg)).
		Build()
	altResp := api.NewTestMessage("AggregatedListResponse").WithPackage("test.v1").WithFields(
		api.NewTestField("items").WithMapType(altMapType),
		api.NewTestField("next_page_token").WithType(api.TypezString),
	)

	svc := api.NewTestService("Service").WithPackage("test.v1")
	model := api.NewTestAPI(
		[]*api.Message{emptyMsg, lroOpMsg, computeOpMsg, reqMsg, respMsg, metaMsg, itemMsg, listReq, listResp, listStringResp, altReq, altResp},
		nil,
		[]*api.Service{svc},
	).
		WithSourceLocation("test.v1.Response", "test/v1/common.proto", 11).
		WithSourceLocation("test.v1.Metadata", "test/v1/common.proto", 13).
		WithSourceLocation("test.v1.Item", "test/v1/service.proto", 20)

	for _, test := range []struct {
		name        string
		method      *api.Method
		isDiscovery bool
		want        *commentReference
	}{
		{
			name:   "nil method",
			method: nil,
			want:   nil,
		},
		{
			name: "empty response returns nil",
			method: api.NewTestMethod("Delete").
				WithInput(reqMsg).
				WithOutput(emptyMsg).
				WithService(svc),
			want: nil,
		},
		{
			name: "unary response returns output message",
			method: api.NewTestMethod("Get").
				WithInput(reqMsg).
				WithOutput(respMsg).
				WithService(svc),
			want: &commentReference{Symbol: "test.v1.Response", File: "test/v1/common.proto", Line: 11},
		},
		{
			name: "paginated message returns item message",
			method: api.NewTestMethod("ListItems").
				WithInput(listReq).
				WithOutput(listResp).
				WithService(svc),
			want: &commentReference{Symbol: "test.v1.Item", File: "test/v1/service.proto", Line: 20},
		},
		{
			name: "paginated string returns nil",
			method: api.NewTestMethod("ListNames").
				WithInput(listReq).
				WithOutput(listStringResp).
				WithService(svc),
			want: nil,
		},
		{
			name: "alternate map pagination returns value message",
			method: api.NewTestMethod("AggregatedList").
				WithInput(altReq).
				WithOutput(altResp).
				WithService(svc),
			want: &commentReference{Symbol: "test.v1.Item", File: "test/v1/service.proto", Line: 20},
		},
		{
			name: "gRPC LRO with response type",
			method: api.NewTestMethod("Create").
				WithInput(reqMsg).
				WithOutput(lroOpMsg).
				WithService(svc).
				WithOperationInfo(api.NewTestOperationInfo(".test.v1.Response", ".test.v1.Metadata")),
			want: &commentReference{Symbol: "test.v1.Response", File: "test/v1/common.proto", Line: 11},
		},
		{
			name: "gRPC LRO with Empty response uses unqualified metadata type",
			method: api.NewTestMethod("Remove").
				WithInput(reqMsg).
				WithOutput(lroOpMsg).
				WithService(svc).
				WithOperationInfo(api.NewTestOperationInfo("google.protobuf.Empty", "Metadata")),
			want: &commentReference{Symbol: "test.v1.Metadata", File: "test/v1/common.proto", Line: 13},
		},
		{
			name: "Compute HTTP LRO quirk returns nil when operation_info is absent",
			method: api.NewTestMethod("Insert").
				WithInput(reqMsg).
				WithOutput(computeOpMsg).
				WithService(svc).
				WithOperationService("ZoneOperations"),
			isDiscovery: true,
			want:        nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveMethodReturn(test.method, model, test.isDiscovery)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormatMethodComments(t *testing.T) {
	reqField := api.NewTestField("name").
		WithType(api.TypezString).
		WithRawDocumentation(" Resource name referencing [Extra][test.v1.Extra].\n")
	reqMsg := api.NewTestMessage("GetRequest").
		WithPackage("test.v1").
		WithFields(reqField)
	respMsg := api.NewTestMessage("Widget").WithPackage("test.v1")
	svc := api.NewTestService("WidgetService").WithPackage("test.v1")

	method := api.NewTestMethod("GetWidget").
		WithService(svc).
		WithInput(reqMsg).
		WithOutput(respMsg).
		WithDeprecated(true).
		WithRawDocumentation(" Gets a widget.. ---\\\n With [Metadata][test.v1.Metadata].\n")

	model := api.NewTestAPI([]*api.Message{reqMsg, respMsg}, nil, []*api.Service{svc}).
		WithSourceLocation("test.v1.GetRequest", "test/v1/service.proto", 10).
		WithSourceLocation("test.v1.Widget", "test/v1/service.proto", 20).
		WithSourceLocation("test.v1.Metadata", "test/v1/common.proto", 30).
		WithSourceLocation("test.v1.Extra", "test/v1/common.proto", 40)

	methodSubs := []*config.CppCommentSubstitution{
		{Target: "Gets a widget..", Replacement: "Gets a widget."},
	}
	got := formatMethodComments(method, []*api.Field{reqField}, methodSubs, nil, model, false)
	want := methodComments{
		Deprecated: true,
		Lines: []string{
			" Gets a widget. -",
			" With [Metadata][test.v1.Metadata].",
			"",
		},
		Parameters: []parameterComment{
			{
				Name:      "name",
				FirstLine: " Resource name referencing [Extra][test.v1.Extra].",
				RawText:   " Resource name referencing [Extra][test.v1.Extra].",
			},
		},
		References: []commentReference{
			{Symbol: "test.v1.Extra", File: "test/v1/common.proto", Line: 40},
			{Symbol: "test.v1.GetRequest", File: "test/v1/service.proto", Line: 10},
			{Symbol: "test.v1.Metadata", File: "test/v1/common.proto", Line: 30},
			{Symbol: "test.v1.Widget", File: "test/v1/service.proto", Line: 20},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
