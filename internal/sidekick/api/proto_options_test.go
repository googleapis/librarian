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

package api

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestScalarProtoOptions_BuildersAndClones(t *testing.T) {
	field := NewFieldBuilder().
		WithName("request_id").
		WithID(".test.CreateRequest.request_id").
		WithNumber(7).
		WithFormatUUID4(true).
		Build()
	if field.Number() != 7 {
		t.Errorf("field.Number() = %d, want 7", field.Number())
	}
	if !field.FormatUUID4() {
		t.Error("field.FormatUUID4() = false, want true")
	}
	clonedField := NewFieldBuilderFrom(field).Build()
	if clonedField.Number() != 7 || !clonedField.FormatUUID4() {
		t.Errorf("cloned field lost metadata: number=%d formatUUID4=%v", clonedField.Number(), clonedField.FormatUUID4())
	}

	configured := []string{"request_id", "trace_id"}
	method := NewMethodBuilder().
		WithName("Insert").
		WithID(".test.Instances.Insert").
		WithOperationService("ZoneOperations").
		WithConfiguredAutoPopulatedFieldNames(configured...).
		Build()
	// Mutating the caller slice after Build must not mutate the method.
	configured[0] = "mutated"

	if method.OperationService() != "ZoneOperations" {
		t.Errorf("method.OperationService() = %q, want %q", method.OperationService(), "ZoneOperations")
	}
	gotNames := method.ConfiguredAutoPopulatedFieldNames()
	if diff := cmp.Diff([]string{"request_id", "trace_id"}, gotNames); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	// Mutating the returned slice must not mutate the method.
	gotNames[1] = "mutated"
	if diff := cmp.Diff([]string{"request_id", "trace_id"}, method.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	svc := NewServiceBuilder().
		WithName("Instances").
		WithID(".test.Instances").
		WithAPIVersion("v1_20260101").
		WithMethods(method).
		Build()
	if svc.APIVersion() != "v1_20260101" {
		t.Errorf("svc.APIVersion() = %q, want %q", svc.APIVersion(), "v1_20260101")
	}

	clonedSvc := svc.Clone()
	if clonedSvc.APIVersion() != "v1_20260101" {
		t.Errorf("clonedSvc.APIVersion() = %q, want %q", clonedSvc.APIVersion(), "v1_20260101")
	}
	clonedMethod := clonedSvc.Methods()[0]
	if clonedMethod.OperationService() != "ZoneOperations" {
		t.Errorf("clonedMethod.OperationService() = %q, want %q", clonedMethod.OperationService(), "ZoneOperations")
	}
	if diff := cmp.Diff([]string{"request_id", "trace_id"}, clonedMethod.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestResolveAutoPopulatedFields_ConfiguredNames(t *testing.T) {
	reqID := NewTestField("request_id").WithType(TypezString).WithAutoPopulated()
	reqMsg := NewTestMessage("CreateRequest").WithFields(reqID)
	unsetMethod := NewTestMethod("Create").WithInput(reqMsg)
	presetMethod := NewTestMethod("Update").
		WithInput(reqMsg).
		WithConfiguredAutoPopulatedFieldNames("existing_field")
	svc := NewTestService("Svc").WithMethods(unsetMethod, presetMethod)
	model := NewTestAPI([]*Message{reqMsg}, nil, []*Service{svc})

	input := map[string][]string{
		unsetMethod.ID():  {"request_id"},
		presetMethod.ID(): {"request_id"},
	}
	model.ResolveAutoPopulatedFields(input)
	input[unsetMethod.ID()][0] = "mutated"

	if diff := cmp.Diff([]string{"request_id"}, unsetMethod.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"existing_field"}, presetMethod.ConfiguredAutoPopulatedFieldNames()); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
