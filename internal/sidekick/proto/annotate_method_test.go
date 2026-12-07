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

package proto

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateMethod(t *testing.T) {
	operation := api.NewTestMessage("Operation")
	disk := api.NewTestMessage("Disk")
	diskList := api.NewTestMessage("DiskList")

	getReq := api.NewTestMessage("getRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("zone").WithType(api.TypezString),
		api.NewTestField("disk").WithType(api.TypezString),
	)
	getMethod := api.NewTestMethod("get").
		WithDocumentation("Returns the specified disk.").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("zones").WithVariableNamed("zone").
			WithLiteral("disks").WithVariableNamed("disk").Build()).
		WithInput(getReq).
		WithOutput(disk).
		WithSignatures(api.NewTestMethodSignature("project", "zone", "disk"))

	patchReq := api.NewTestMessage("patchRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("zone").WithType(api.TypezString),
		api.NewTestField("disk").WithType(api.TypezString),
		api.NewTestField("updateMask").WithType(api.TypezMessage).WithTypezID(api.WktFieldMaskID).WithOptional(),
		api.NewTestField("body").WithMessageType(disk).WithOptional(),
	)
	patchMethod := api.NewTestMethod("patch").
		WithDocumentation("Patches the specified disk. See [guide](/compute/docs/disks).").
		WithVerb("PATCH").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("zones").WithVariableNamed("zone").
			WithLiteral("disks").WithVariableNamed("disk").Build()).
		WithInput(patchReq).
		WithBodyFieldPath("body").
		WithOutput(operation).
		WithSignatures(api.NewTestMethodSignature("project", "zone", "disk", "body"))

	insertEmptyOrderReq := api.NewTestMessage("insertRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("parentId").WithType(api.TypezString).WithOptional(),
		api.NewTestField("body").WithMessageType(disk).WithOptional(),
	)
	insertEmptyOrder := api.NewTestMethod("insert").
		WithDocumentation("Creates a disk with empty parameterOrder.").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("locations").
			WithLiteral("global").WithLiteral("disks").Build()).
		WithInput(insertEmptyOrderReq).
		WithBodyFieldPath("body").
		WithOutput(operation)

	emptyReq := api.NewTestMessage("pingRequest").WithSyntheticRequest()
	emptyReqMethod := api.NewTestMethod("ping").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("compute").WithLiteral("v1").WithLiteral("ping").Build()).
		WithInput(emptyReq).
		ReturnEmpty()

	postStarReq := api.NewTestMessage("cloneRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	postStarMethod := api.NewTestMethod("clone").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("clone").Build()).
		WithInput(postStarReq).
		WithOutput(operation).
		WithSignatures(api.NewTestMethodSignature("project"))

	listReq := api.NewTestMessage("listRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	listMethod := api.NewTestMethod("list").
		WithVerb("GET").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("disks").Build()).
		WithInput(listReq).
		WithOutput(diskList).
		WithSignatures(api.NewTestMethodSignature("project"))

	svc := api.NewTestService("disks").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/compute").
		WithMethods(getMethod, patchMethod, insertEmptyOrder, emptyReqMethod, postStarMethod, listMethod)

	model := api.NewTestAPI(
		[]*api.Message{operation, disk, diskList, getReq, patchReq, insertEmptyOrderReq, emptyReq, postStarReq, listReq},
		nil,
		[]*api.Service{svc},
	).WithName("compute").WithVersion("v1")

	c := newCodec(&Config{})
	const resourcePkg = "google.cloud.cpp.compute.disks.v1"
	const commonPkg = "google.cloud.cpp.compute.v1"

	for _, test := range []struct {
		name           string
		method         *api.Method
		want           *MethodAnnotation
		wantHasReqMsg  bool
		wantReqMsgName string
	}{
		{
			name:   "get uses response message name suffix",
			method: getMethod,
			want: &MethodAnnotation{
				Name: "GetDisk",
				DocLines: []string{
					"Returns the specified disk.",
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/get",
				},
				InputType:       "GetDiskRequest",
				OutputType:      "google.cloud.cpp.compute.v1.Disk",
				HTTPVerb:        "get",
				HTTPPath:        "/compute/v1/projects/{project}/zones/{zone}/disks/{disk}",
				MethodSignature: "project,zone,disk",
			},
			wantHasReqMsg:  true,
			wantReqMsgName: "GetDiskRequest",
		},
		{
			name:   "PATCH inserts update_mask before resource field and sets ZoneOperations",
			method: patchMethod,
			want: &MethodAnnotation{
				Name: "PatchDisk",
				DocLines: []string{
					"Patches the specified disk. See",
					"[guide](https://cloud.google.com/compute/docs/disks).",
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/patch",
				},
				InputType:        "PatchDiskRequest",
				OutputType:       "google.cloud.cpp.compute.v1.Operation",
				HTTPVerb:         "patch",
				HTTPPath:         "/compute/v1/projects/{project}/zones/{zone}/disks/{disk}",
				HTTPBody:         "disk_resource",
				MethodSignature:  "project,zone,disk,update_mask,disk_resource",
				OperationService: "ZoneOperations",
			},
			wantHasReqMsg:  true,
			wantReqMsgName: "PatchDiskRequest",
		},
		{
			name:   "empty parameterOrder omits method_signature and uses GlobalOrganizationOperations",
			method: insertEmptyOrder,
			want: &MethodAnnotation{
				Name: "InsertDisk",
				DocLines: []string{
					"Creates a disk with empty parameterOrder.",
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/insert",
				},
				InputType:        "InsertDiskRequest",
				OutputType:       "google.cloud.cpp.compute.v1.Operation",
				HTTPVerb:         "post",
				HTTPPath:         "/compute/v1/locations/global/disks",
				HTTPBody:         "disk_resource",
				OperationService: "GlobalOrganizationOperations",
			},
			wantHasReqMsg:  true,
			wantReqMsgName: "InsertDiskRequest",
		},
		{
			name:   "empty parameters uses google.protobuf.Empty input and omits body and request message",
			method: emptyReqMethod,
			want: &MethodAnnotation{
				Name: "Ping",
				DocLines: []string{
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/ping",
				},
				InputType:  "google.protobuf.Empty",
				OutputType: "google.protobuf.Empty",
				HTTPVerb:   "post",
				HTTPPath:   "/compute/v1/ping",
			},
			wantHasReqMsg: false,
		},
		{
			name:   "POST without request body sets body * and GlobalOperations",
			method: postStarMethod,
			want: &MethodAnnotation{
				Name: "Clone",
				DocLines: []string{
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/clone",
				},
				InputType:        "CloneRequest",
				OutputType:       "google.cloud.cpp.compute.v1.Operation",
				HTTPVerb:         "post",
				HTTPPath:         "/compute/v1/projects/{project}/clone",
				HTTPBody:         "*",
				MethodSignature:  "project",
				OperationService: "GlobalOperations",
			},
			wantHasReqMsg:  true,
			wantReqMsgName: "CloneRequest",
		},
		{
			name:   "list uses service name suffix",
			method: listMethod,
			want: &MethodAnnotation{
				Name: "ListDisks",
				DocLines: []string{
					"https://cloud.google.com/compute/docs/reference/rest/v1/disks/list",
				},
				InputType:       "ListDisksRequest",
				OutputType:      "google.cloud.cpp.compute.v1.DiskList",
				HTTPVerb:        "get",
				HTTPPath:        "/compute/v1/projects/{project}/disks",
				MethodSignature: "project",
			},
			wantHasReqMsg:  true,
			wantReqMsgName: "ListDisksRequest",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			res, err := c.annotateMethod(model, svc, test.method, resourcePkg, commonPkg, nil)
			if err != nil {
				t.Fatalf("annotateMethod() error: %v", err)
			}
			if diff := cmp.Diff(test.want, res.annotation); diff != "" {
				t.Errorf("MethodAnnotation mismatch (-want +got):\n%s", diff)
			}
			if (res.requestMessage != nil) != test.wantHasReqMsg {
				t.Fatalf("requestMessage != nil is %v, want %v", res.requestMessage != nil, test.wantHasReqMsg)
			}
			if test.wantHasReqMsg && res.requestMessage.Name != test.wantReqMsgName {
				t.Errorf("requestMessage.Name = %q, want %q", res.requestMessage.Name, test.wantReqMsgName)
			}
		})
	}
}

func TestAnnotateMethod_OperationServiceSuppressionAndRequestFields(t *testing.T) {
	operation := api.NewTestMessage("Operation")
	waitReq := api.NewTestMessage("waitRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("operation").WithType(api.TypezString),
		api.NewTestField("project").WithType(api.TypezString),
	)
	waitMethod := api.NewTestMethod("wait").
		WithVerb("POST").
		WithPathTemplate(api.NewPathTemplateBuilder().
			WithLiteral("compute").WithLiteral("v1").WithLiteral("projects").
			WithVariableNamed("project").WithLiteral("global").WithLiteral("operations").
			WithVariableNamed("operation").WithLiteral("wait").Build()).
		WithInput(waitReq).
		WithOutput(operation).
		WithSignatures(api.NewTestMethodSignature("project", "operation"))

	svc := api.NewTestService("globalOperations").
		WithDefaultHost("compute.googleapis.com").
		WithOAuthScopes("https://www.googleapis.com/auth/compute").
		WithMethods(waitMethod)
	model := api.NewTestAPI([]*api.Message{operation, waitReq}, nil, []*api.Service{svc}).
		WithName("compute").WithVersion("v1")

	c := newCodec(&Config{OperationServices: []string{"GlobalOperations"}})
	res, err := c.annotateMethod(model, svc, waitMethod, "google.cloud.cpp.compute.global_operations.v1", "google.cloud.cpp.compute.v1", nil)
	if err != nil {
		t.Fatalf("annotateMethod() error: %v", err)
	}
	if res.annotation.OperationService != "" {
		t.Errorf("OperationService = %q, want empty for operation service", res.annotation.OperationService)
	}
	// Operation services MUST still emit operation_request_field on project/zone/region!
	var gotOpReqField string
	for _, f := range res.requestMessage.Fields {
		if f.Name == "project" {
			gotOpReqField = f.OperationRequestField
		}
	}
	if gotOpReqField != "project" {
		t.Errorf("WaitRequest.project OperationRequestField = %q, want %q", gotOpReqField, "project")
	}
}

func TestAnnotateMethod_Error(t *testing.T) {
	c := newCodec(&Config{})
	svc := api.NewTestService("disks")
	model := api.NewTestAPI(nil, nil, []*api.Service{svc}).WithName("compute").WithVersion("v1")

	for _, test := range []struct {
		name   string
		method *api.Method
	}{
		{
			name:   "missing bindings",
			method: api.NewTestMethod("broken").WithBindings(),
		},
		{
			name:   "missing HTTP verb",
			method: api.NewTestMethod("broken").WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").Build()),
		},
		{
			name:   "missing path template",
			method: api.NewTestMethod("broken").WithVerb("GET"),
		},
		{
			name: "unresolved output type",
			method: api.NewTestMethod("broken").
				WithVerb("GET").
				WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").Build()).
				WithOutputTypeID(".missing.Type"),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := c.annotateMethod(model, svc, test.method, "pkg.res.v1", "pkg.v1", nil); err == nil {
				t.Error("annotateMethod() expected error, got nil")
			}
		})
	}
}
