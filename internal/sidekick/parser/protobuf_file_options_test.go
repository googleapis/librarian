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
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestProtobuf_FileOptions(t *testing.T) {
	requireProtoc(t)

	serviceConfig := &serviceconfig.Service{
		Name:  "testdata.googleapis.com",
		Title: "A test-only API",
	}
	got, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, "file_options.proto"))
	if err != nil {
		t.Fatal(err)
	}
	want := api.NewTestAPI(nil, nil, nil).
		WithName("testdata").
		WithTitle("A test-only API").
		WithCsharpNamespace("Google.Cloud.TestData.V1").
		WithGoPackage("cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb").
		WithPhpNamespace("Google\\Cloud\\TestData\\V1").
		WithRubyPackage("Google::Cloud::TestData::V1")
	if diff := cmp.Diff(want, got, apitest.AllowUnexported(), apitest.IgnoreAPIFields("services", "messages", "enums", "serviceByID", "methodByID", "messageByID", "enumByID", "resourceByType", "mapByID"), apitest.IgnoreSourceLocations()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestProtobuf_FileOptionsFromRequest(t *testing.T) {
	serviceConfig := &serviceconfig.Service{
		Name:  "testdata.googleapis.com",
		Title: "A test-only API",
	}
	for _, test := range []struct {
		name  string
		files []*descriptorpb.FileDescriptorProto
	}{
		{
			name: "single file",
			files: []*descriptorpb.FileDescriptorProto{
				{
					Name:    new("file_options.proto"),
					Package: new("testdata"),
					Syntax:  new("proto3"),
					Options: &descriptorpb.FileOptions{
						CsharpNamespace: new("Google.Cloud.TestData.V1"),
						GoPackage:       new("cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb"),
						PhpNamespace:    new("Google\\Cloud\\TestData\\V1"),
						RubyPackage:     new("Google::Cloud::TestData::V1"),
					},
				},
			},
		},
		{
			name: "multi-file ignored prefix before canonical",
			files: []*descriptorpb.FileDescriptorProto{
				{
					Name:    new("ignored.proto"),
					Package: new("testdata"),
					Syntax:  new("proto3"),
					Options: &descriptorpb.FileOptions{
						CsharpNamespace: new("Google.Protobuf.WellKnownTypes"),
						GoPackage:       new("google.golang.org/genproto/googleapis/api/annotations;annotations"),
						PhpNamespace:    new("Google\\Cloud\\TestData\\V1"),
						RubyPackage:     new("Google::Cloud::TestData::V1"),
					},
				},
				{
					Name:    new("canonical.proto"),
					Package: new("testdata"),
					Syntax:  new("proto3"),
					Options: &descriptorpb.FileOptions{
						CsharpNamespace: new("Google.Cloud.TestData.V1"),
						GoPackage:       new("cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb"),
						PhpNamespace:    new("Google\\Cloud\\TestData\\V1"),
						RubyPackage:     new("Google::Cloud::TestData::V1"),
					},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var fileNames []string
			for _, f := range test.files {
				fileNames = append(fileNames, f.GetName())
			}
			req := &pluginpb.CodeGeneratorRequest{
				FileToGenerate:        fileNames,
				SourceFileDescriptors: test.files,
				ProtoFile:             test.files,
			}
			got, err := makeAPIForProtobuf(serviceConfig, req)
			if err != nil {
				t.Fatal(err)
			}
			want := api.NewTestAPI(nil, nil, nil).
				WithName("testdata").
				WithTitle("A test-only API").
				WithCsharpNamespace("Google.Cloud.TestData.V1").
				WithGoPackage("cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb").
				WithPhpNamespace("Google\\Cloud\\TestData\\V1").
				WithRubyPackage("Google::Cloud::TestData::V1")
			if diff := cmp.Diff(want, got, apitest.AllowUnexported(), apitest.IgnoreAPIFields("services", "messages", "enums", "serviceByID", "methodByID", "messageByID", "enumByID", "resourceByType", "mapByID"), apitest.IgnoreSourceLocations()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtobuf_InconsistentFileOptionsFromRequest(t *testing.T) {
	serviceConfig := &serviceconfig.Service{
		Name:  "testdata.googleapis.com",
		Title: "A test-only API",
	}
	base := &descriptorpb.FileDescriptorProto{
		Name:    new("file_options.proto"),
		Package: new("testdata"),
		Syntax:  new("proto3"),
		Options: &descriptorpb.FileOptions{
			CsharpNamespace: new("Google.Cloud.TestData.V1"),
			GoPackage:       new("cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb"),
			PhpNamespace:    new("Google\\Cloud\\TestData\\V1"),
		},
	}
	badGo := &descriptorpb.FileDescriptorProto{
		Name:    new("file_options_bad_go.proto"),
		Package: new("testdata"),
		Syntax:  new("proto3"),
		Options: &descriptorpb.FileOptions{
			CsharpNamespace: new("Google.Cloud.TestData.V1"),
			GoPackage:       new("cloud.google.com/go/other/apiv1/otherpb;otherpb"),
			PhpNamespace:    new("Google\\Cloud\\TestData\\V1"),
		},
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{"file_options.proto", "file_options_bad_go.proto"},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{base, badGo},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{base, badGo},
	}
	if model, err := makeAPIForProtobuf(serviceConfig, req); err == nil {
		t.Errorf("makeAPIForProtobuf() error = nil, got = %+v", model)
	}
}

func TestProtobuf_InconsistentFileOptions(t *testing.T) {
	requireProtoc(t)

	for _, test := range []struct {
		name      string
		filenames []string
	}{
		{
			name:      "C#",
			filenames: []string{"file_options.proto", "file_options_bad_csharp.proto"},
		},
		{
			name:      "PHP",
			filenames: []string{"file_options.proto", "file_options_bad_php.proto"},
		},
		{
			name:      "Go",
			filenames: []string{"file_options.proto", "file_options_bad_go.proto"},
		},
		// TODO(https://github.com/googleapis/librarian/issues/7091) - enable this
		// {
		// 	name:      "Ruby",
		// 	filenames: []string{"file_options.proto", "file_options_bad_ruby.proto"},
		// },
	} {
		t.Run(test.name, func(t *testing.T) {
			serviceConfig := &serviceconfig.Service{
				Name:  "testdata.googleapis.com",
				Title: "A test-only API",
			}
			model, err := makeAPIForProtobuf(serviceConfig, newTestCodeGeneratorRequest(t, test.filenames...))
			if err == nil {
				t.Errorf("expected an error, got=%+v", model)
			}
		})
	}
}

func TestProtobuf_UpdateFileOption(t *testing.T) {
	for _, test := range []struct {
		name    string
		current string
		update  string
		want    string
	}{
		{
			name:    "initial",
			current: "",
			update:  "Value",
			want:    "Value",
		},
		{
			name:    "no update",
			current: "Value",
			update:  "",
			want:    "Value",
		},
		{
			name:    "matches",
			current: "Value",
			update:  "Value",
			want:    "Value",
		},
		{
			name:    "canonical followed by Google.Protobuf",
			current: "Google.Cloud.TestData.V1",
			update:  "Google.Protobuf.WellKnownTypes",
			want:    "Google.Cloud.TestData.V1",
		},
		{
			name:    "Google.Protobuf followed by canonical",
			current: "Google.Protobuf.WellKnownTypes",
			update:  "Google.Cloud.TestData.V1",
			want:    "Google.Cloud.TestData.V1",
		},
		{
			name:    "canonical followed by google.golang.org/protobuf",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "google.golang.org/protobuf/types/known/emptypb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "google.golang.org/protobuf followed by canonical",
			current: "google.golang.org/protobuf/types/known/emptypb",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "canonical followed by genproto api/",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "google.golang.org/genproto/googleapis/api/annotations;annotations",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "genproto api/ followed by canonical",
			current: "google.golang.org/genproto/googleapis/api/annotations;annotations",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "canonical followed by genproto api;",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "google.golang.org/genproto/googleapis/api;api",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "genproto api; followed by canonical",
			current: "google.golang.org/genproto/googleapis/api;api",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "canonical followed by genproto rpc/",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "google.golang.org/genproto/googleapis/rpc/status;status",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "genproto rpc/ followed by canonical",
			current: "google.golang.org/genproto/googleapis/rpc/status;status",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "canonical followed by genproto type/",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "google.golang.org/genproto/googleapis/type/money;money",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "genproto type/ followed by canonical",
			current: "google.golang.org/genproto/googleapis/type/money;money",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			want:    "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "empty current with Google.Protobuf preserves ignored",
			current: "",
			update:  "Google.Protobuf.WellKnownTypes",
			want:    "Google.Protobuf.WellKnownTypes",
		},
		{
			name:    "empty current with google.golang.org/protobuf preserves ignored",
			current: "",
			update:  "google.golang.org/protobuf/types/known/emptypb",
			want:    "google.golang.org/protobuf/types/known/emptypb",
		},
		{
			name:    "empty current with genproto preserves genproto",
			current: "",
			update:  "google.golang.org/genproto/googleapis/type/money;money",
			want:    "google.golang.org/genproto/googleapis/type/money;money",
		},
		{
			name:    "two distinct Google.Protobuf values keep current",
			current: "Google.Protobuf.WellKnownTypes",
			update:  "Google.Protobuf.Collections",
			want:    "Google.Protobuf.WellKnownTypes",
		},
		{
			name:    "two distinct google.golang.org/protobuf values keep current",
			current: "google.golang.org/protobuf/types/known/emptypb",
			update:  "google.golang.org/protobuf/types/known/timestamppb",
			want:    "google.golang.org/protobuf/types/known/emptypb",
		},
		{
			name:    "two distinct genproto values keep current",
			current: "google.golang.org/genproto/googleapis/type/money;money",
			update:  "google.golang.org/genproto/googleapis/type/latlng;latlng",
			want:    "google.golang.org/genproto/googleapis/type/money;money",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := protobufUpdateFileOption(test.current, test.update)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProtobuf_UpdateFileOptionError(t *testing.T) {
	for _, test := range []struct {
		name    string
		current string
		update  string
	}{
		{
			name:    "mismatched values",
			current: "Value",
			update:  "InconsistentValue",
		},
		{
			name:    "conflicting canonical go packages",
			current: "cloud.google.com/go/foo/apiv1/foopb;foopb",
			update:  "cloud.google.com/go/bar/apiv1/barpb;barpb",
		},
		{
			name:    "non-prefix google.golang.org/protobuf substring in update is not ignored",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "example.com/google.golang.org/protobuf/foo",
		},
		{
			name:    "non-prefix google.golang.org/protobuf substring in current is not ignored",
			current: "example.com/google.golang.org/protobuf/foo",
			update:  "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
		},
		{
			name:    "non-prefix genproto substring is not ignored",
			current: "cloud.google.com/go/testdata/apiv1/testdatapb;testdatapb",
			update:  "example.com/google.golang.org/genproto/googleapis/foo",
		},
		{
			name:    "non-prefix Google.Protobuf substring is not ignored",
			current: "Google.Cloud.TestData.V1",
			update:  "Custom.Google.Protobuf.Type",
		},
		{
			name:    "single-package genproto API followed by canonical is not ignored",
			current: "google.golang.org/genproto/googleapis/cloud/audit;audit",
			update:  "cloud.google.com/go/audit/apiv1/auditpb;auditpb",
		},
		{
			name:    "canonical followed by single-package genproto API is not ignored",
			current: "cloud.google.com/go/audit/apiv1/auditpb;auditpb",
			update:  "google.golang.org/genproto/googleapis/cloud/audit;audit",
		},
		{
			name:    "conflicting single-package genproto APIs",
			current: "google.golang.org/genproto/googleapis/ads/admob/v1;admob",
			update:  "google.golang.org/genproto/googleapis/ads/googleads/v1;googleads",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, gotErr := protobufUpdateFileOption(test.current, test.update)
			if gotErr == nil {
				t.Errorf("protobufUpdateFileOption(%q, %q) = %q, want error", test.current, test.update, got)
			}
		})
	}
}

func TestProtobuf_PreferSourcePackageForExplicitProtoFiles(t *testing.T) {
	serviceConfig := &serviceconfig.Service{
		Name:  "containeranalysis.googleapis.com",
		Title: "Container Analysis API",
		Apis: []*apipb.Api{
			{Name: "google.devtools.containeranalysis.v1.ContainerAnalysis"},
		},
	}
	grafeasFile := &descriptorpb.FileDescriptorProto{
		Name:    new("grafeas/v1/grafeas.proto"),
		Package: new("grafeas.v1"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("Grafeas")},
		},
	}
	emptyFile := &descriptorpb.FileDescriptorProto{
		Name:    new("grafeas/v1/empty.proto"),
		Package: new("grafeas.v1"),
		Syntax:  new("proto3"),
	}
	locationFile := &descriptorpb.FileDescriptorProto{
		Name:    new("google/cloud/location/locations.proto"),
		Package: new("google.cloud.location"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("Locations")},
		},
	}
	messageOnlyFile := &descriptorpb.FileDescriptorProto{
		Name:    new("grafeas/v1/note.proto"),
		Package: new("grafeas.v1"),
		Syntax:  new("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: new("Note")},
		},
	}
	longrunningFile := &descriptorpb.FileDescriptorProto{
		Name:    new("google/longrunning/operations.proto"),
		Package: new("google.longrunning"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("Operations")},
		},
	}

	for _, test := range []struct {
		name            string
		files           []*descriptorpb.FileDescriptorProto
		wantPackageName string
	}{
		{
			name:            "explicit proto uses source package and passes validation",
			files:           []*descriptorpb.FileDescriptorProto{grafeasFile},
			wantPackageName: "grafeas.v1",
		},
		{
			name:            "empty explicit proto falls back to service config package",
			files:           []*descriptorpb.FileDescriptorProto{emptyFile},
			wantPackageName: "google.devtools.containeranalysis.v1",
		},
		{
			name:            "mixin proto before primary service proto skips mixin package",
			files:           []*descriptorpb.FileDescriptorProto{locationFile, grafeasFile},
			wantPackageName: "grafeas.v1",
		},
		{
			name:            "mixin proto with message-only primary proto uses message package",
			files:           []*descriptorpb.FileDescriptorProto{locationFile, messageOnlyFile},
			wantPackageName: "grafeas.v1",
		},
		{
			name:            "standalone mixin proto falls back to mixin package",
			files:           []*descriptorpb.FileDescriptorProto{longrunningFile},
			wantPackageName: "google.longrunning",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var fileNames []string
			for _, f := range test.files {
				fileNames = append(fileNames, f.GetName())
			}
			req := &pluginpb.CodeGeneratorRequest{
				FileToGenerate:        fileNames,
				SourceFileDescriptors: test.files,
				ProtoFile:             test.files,
			}
			got, err := makeAPIForProtobufWithOptions(serviceConfig, req, true)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantPackageName, got.PackageName()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if err := api.Validate(got); err != nil {
				t.Errorf("api.Validate() = %v, want nil", err)
			}
		})
	}
}

func TestProtobuf_PreferSourcePackageForExplicitProtoFiles_Error(t *testing.T) {
	serviceConfig := &serviceconfig.Service{
		Name:  "containeranalysis.googleapis.com",
		Title: "Container Analysis API",
		Apis: []*apipb.Api{
			{Name: "google.devtools.containeranalysis.v1.ContainerAnalysis"},
		},
	}
	grafeasFile := &descriptorpb.FileDescriptorProto{
		Name:    new("grafeas/v1/grafeas.proto"),
		Package: new("grafeas.v1"),
		Syntax:  new("proto3"),
		Service: []*descriptorpb.ServiceDescriptorProto{
			{Name: new("Grafeas")},
		},
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        []string{grafeasFile.GetName()},
		SourceFileDescriptors: []*descriptorpb.FileDescriptorProto{grafeasFile},
		ProtoFile:             []*descriptorpb.FileDescriptorProto{grafeasFile},
	}
	got, err := makeAPIForProtobufWithOptions(serviceConfig, req, false)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("google.devtools.containeranalysis.v1", got.PackageName()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if gotErr := api.Validate(got); gotErr == nil {
		t.Errorf("api.Validate() = nil, want error")
	}
}
