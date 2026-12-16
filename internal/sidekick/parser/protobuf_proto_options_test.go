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

package parser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestProtobuf_FieldNumberAndUUID4(t *testing.T) {
	requireProtoc(t)

	t.Run("proto2 field numbers", func(t *testing.T) {
		got, err := makeAPIForProtobuf(nil, newTestCodeGeneratorRequest(t, "proto2.proto"))
		if err != nil {
			t.Fatal(err)
		}
		msg := got.Message(".test.Fake")
		if msg == nil {
			t.Fatal("missing .test.Fake")
		}
		gotNumbers := map[string]int32{}
		for _, f := range msg.Fields() {
			gotNumbers[f.Name()] = f.Number()
		}
		if diff := cmp.Diff(int32(1), gotNumbers["f_int32"]); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff(int32(6), gotNumbers["f_repeated"]); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("format UUID4 and configured auto_populated_fields", func(t *testing.T) {
		wantConfigured := []string{
			"request_id",
			"request_id_optional",
			"not_request_id_required",
		}
		sc := &serviceconfig.Service{
			Name:  "test.googleapis.com",
			Title: "Test API",
			Publishing: &annotations.Publishing{
				MethodSettings: []*annotations.MethodSettings{
					{
						Selector:            "test.TestService.CreateFoo",
						AutoPopulatedFields: wantConfigured,
					},
				},
			},
		}
		got, err := makeAPIForProtobuf(sc, newTestCodeGeneratorRequest(t, "auto_populated.proto"))
		if err != nil {
			t.Fatal(err)
		}

		method := got.Method(".test.TestService.CreateFoo")
		if method == nil {
			t.Fatal("missing .test.TestService.CreateFoo")
		}
		if diff := cmp.Diff(wantConfigured, method.ConfiguredAutoPopulatedFieldNames()); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}

		fields := map[string]*api.Field{}
		for _, f := range got.Message(".test.CreateFooRequest").Fields() {
			fields[f.Name()] = f
		}
		for _, test := range []struct {
			name      string
			wantUUID4 bool
		}{
			{"request_id", true},
			{"request_id_optional", true},
			{"not_request_id_bad_type", true},
			{"not_request_id_required", true},
			{"not_request_id_missing_field_info", false},
			{"not_request_id_bad_field_info_format", false},
		} {
			t.Run(test.name, func(t *testing.T) {
				f := fields[test.name]
				if f == nil {
					t.Fatalf("missing field %q", test.name)
				}
				if f.FormatUUID4() != test.wantUUID4 {
					t.Errorf("field %q FormatUUID4() = %v, want %v", test.name, f.FormatUUID4(), test.wantUUID4)
				}
			})
		}
	})
}

func TestProtobuf_OperationServiceAndServiceAPIVersion(t *testing.T) {
	insertOpts := &descriptorpb.MethodOptions{}
	proto.SetExtension(insertOpts, eOperationService, "ZoneOperations")
	proto.SetExtension(insertOpts, eHttp, &httpRule{
		Pattern: &httpRulePost{
			Post: "/compute/v1/projects/{project}/zones/{zone}/instances",
		},
	})
	getOpts := &descriptorpb.MethodOptions{}
	proto.SetExtension(getOpts, eHttp, &httpRule{
		Pattern: &httpRuleGet{
			Get: "/compute/v1/projects/{project}/zones/{zone}/instances/{instance}",
		},
	})

	svcOpts := &descriptorpb.ServiceOptions{}
	proto.SetExtension(svcOpts, eDefaultHost, "compute.googleapis.com")
	proto.SetExtension(svcOpts, eApiVersion, "v1_20260101")

	fileDesc := &descriptorpb.FileDescriptorProto{
		Name:    new("compute/v1/instances.proto"),
		Package: new("google.cloud.compute.v1"),
		Syntax:  new("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: new("InsertInstanceRequest")},
			{Name: new("GetInstanceRequest")},
			{Name: new("Instance")},
			{Name: new("Operation")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name:    new("Instances"),
				Options: svcOpts,
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       new("Insert"),
						InputType:  new(".google.cloud.compute.v1.InsertInstanceRequest"),
						OutputType: new(".google.cloud.compute.v1.Operation"),
						Options:    insertOpts,
					},
					{
						Name:       new("Get"),
						InputType:  new(".google.cloud.compute.v1.GetInstanceRequest"),
						OutputType: new(".google.cloud.compute.v1.Instance"),
						Options:    getOpts,
					},
				},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"compute/v1/instances.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{fileDesc},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{fileDesc},
	}
	got, err := makeAPIForProtobuf(nil, req)
	if err != nil {
		t.Fatal(err)
	}

	svc := got.Service(".google.cloud.compute.v1.Instances")
	if svc == nil {
		t.Fatal("missing Instances service")
	}
	if diff := cmp.Diff("v1_20260101", svc.APIVersion()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	insert := got.Method(".google.cloud.compute.v1.Instances.Insert")
	if insert == nil {
		t.Fatal("missing Insert method")
	}
	if diff := cmp.Diff("ZoneOperations", insert.OperationService()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	get := got.Method(".google.cloud.compute.v1.Instances.Get")
	if get == nil {
		t.Fatal("missing Get method")
	}
	if gotOp := get.OperationService(); gotOp != "" {
		t.Errorf("Get.OperationService() = %q, want empty", gotOp)
	}
}

func TestProtobuf_MixinConfiguredAutoPopulatedFieldNames(t *testing.T) {
	fileDesc := &descriptorpb.FileDescriptorProto{
		Name:    new("test/v1/widget.proto"),
		Package: new("test.v1"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("Widgets")},
		},
	}
	sc := &serviceconfig.Service{
		Name:  "widget.googleapis.com",
		Title: "Widget API",
		Apis: []*apipb.Api{
			{Name: "test.v1.Widgets"},
			{Name: "google.cloud.location.Locations"},
		},
		Http: &annotations.Http{
			Rules: []*annotations.HttpRule{
				{
					Selector: "google.cloud.location.Locations.GetLocation",
					Pattern: &annotations.HttpRule_Get{
						Get: "/v1/{name=projects/*/locations/*}",
					},
				},
				{
					Selector: "google.cloud.location.Locations.ListLocations",
					Pattern: &annotations.HttpRule_Get{
						Get: "/v1/{name=projects/*}/locations",
					},
				},
			},
		},
		Publishing: &annotations.Publishing{
			MethodSettings: []*annotations.MethodSettings{
				{
					Selector:            "google.cloud.location.Locations.GetLocation",
					AutoPopulatedFields: []string{"original_field"},
				},
				{
					Selector:            "test.v1.Widgets.ListLocations",
					AutoPopulatedFields: []string{"service_scoped_field"},
				},
			},
		},
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"test/v1/widget.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{fileDesc},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{fileDesc},
	}
	got, err := makeAPIForProtobuf(sc, req)
	if err != nil {
		t.Fatal(err)
	}

	getLoc := got.Method(".test.v1.Widgets.GetLocation")
	if getLoc == nil {
		t.Fatal("missing .test.v1.Widgets.GetLocation")
	}
	if diff := cmp.Diff([]string{"original_field"}, getLoc.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	listLoc := got.Method(".test.v1.Widgets.ListLocations")
	if listLoc == nil {
		t.Fatal("missing .test.v1.Widgets.ListLocations")
	}
	if diff := cmp.Diff([]string{"service_scoped_field"}, listLoc.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
