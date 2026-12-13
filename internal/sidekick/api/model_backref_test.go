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
	"fmt"
	"sync"
	"testing"
)

func TestBindModel_BuildAndCrossReference(t *testing.T) {
	ev := NewEnumValueBuilder().WithName("OK").WithNumber(0).Build()
	nestedEnum := NewEnumBuilder().
		WithName("Status").
		WithID(".test.Outer.Status").
		WithPackage("test").
		WithValues(ev).
		Build()
	topEnum := NewEnumBuilder().
		WithName("TopEnum").
		WithID(".test.TopEnum").
		WithPackage("test").
		WithValues(NewEnumValueBuilder().WithName("UNKNOWN").WithNumber(0).Build()).
		Build()

	keyField := NewFieldBuilder().WithName("key").WithID(".test.Outer.LabelsEntry.key").WithTypez(TypezString).Build()
	valField := NewFieldBuilder().WithName("value").WithID(".test.Outer.LabelsEntry.value").WithTypez(TypezString).Build()
	mapType := NewMapBuilder().WithID(".test.Outer.LabelsEntry").WithKey(keyField).WithValue(valField).Build()

	oneofField := NewFieldBuilder().WithName("choice_a").WithID(".test.Outer.choice_a").WithTypez(TypezString).WithIsOneOf(true).Build()
	oneof := NewOneOfBuilder().WithName("choice").WithID(".test.Outer.choice").WithFields(oneofField).Build()
	skippedField := NewFieldBuilder().WithName("skipped").WithID(".test.Outer.skipped").WithTypez(TypezString).Build()
	nestedField := NewFieldBuilder().WithName("name").WithID(".test.Outer.Inner.name").WithTypez(TypezString).Build()
	nestedMsg := NewMessageBuilder().
		WithName("Inner").
		WithID(".test.Outer.Inner").
		WithPackage("test").
		WithFields(nestedField).
		Build()
	outerMsg := NewMessageBuilder().
		WithName("Outer").
		WithID(".test.Outer").
		WithPackage("test").
		WithFields(oneofField).
		WithSkippedFields(skippedField).
		WithOneOfs(oneof).
		WithEnums(nestedEnum).
		WithMessages(nestedMsg).
		Build()

	method := NewMethodBuilder().
		WithName("Get").
		WithID(".test.Svc.Get").
		WithInputTypeID(outerMsg.ID()).
		WithOutputTypeID(outerMsg.ID()).
		Build()
	svc := NewServiceBuilder().
		WithName("Svc").
		WithID(".test.Svc").
		WithPackage("test").
		WithMethods(method).
		Build()

	// Construct via BuildWithoutValidations first so we also verify rebinding
	// happens against the newly returned *API from BuildWithoutValidations/Build.
	intermediate := NewAPIBuilder().
		WithName("test").
		WithPackageName("test").
		WithMessages(outerMsg).
		WithEnums(topEnum).
		WithServices(svc).
		AddMessage(outerMsg).
		AddMessage(nestedMsg).
		AddEnum(topEnum).
		AddEnum(nestedEnum).
		AddService(svc).
		AddMethod(method).
		AddMap(mapType).
		BuildWithoutValidations()

	for _, got := range []*API{intermediate.Services()[0].Model()} {
		if got != intermediate {
			t.Errorf("service.Model() = %p, want intermediate %p", got, intermediate)
		}
	}
	if outerMsg.model != intermediate || nestedMsg.model != intermediate || nestedField.model != intermediate ||
		oneof.model != intermediate || oneofField.model != intermediate || skippedField.model != intermediate ||
		topEnum.model != intermediate || nestedEnum.model != intermediate || ev.model != intermediate ||
		keyField.model != intermediate || valField.model != intermediate || method.model != intermediate {
		t.Errorf("expected BuildWithoutValidations to bind all reachable elements to %p", intermediate)
	}

	built, err := NewAPIBuilderFrom(intermediate).Build()
	if err != nil {
		t.Fatalf("Build() unexpected error: %v", err)
	}
	if built == intermediate {
		t.Fatal("expected NewAPIBuilderFrom.Build() to allocate a new *API")
	}

	checks := []struct {
		name string
		got  *API
	}{
		{"service", svc.model},
		{"method", method.model},
		{"outerMsg", outerMsg.model},
		{"nestedMsg", nestedMsg.model},
		{"nestedField", nestedField.model},
		{"skippedField", skippedField.model},
		{"oneof", oneof.model},
		{"oneofField", oneofField.model},
		{"topEnum", topEnum.model},
		{"nestedEnum", nestedEnum.model},
		{"nestedEnumValue", ev.model},
		{"mapKey", keyField.model},
		{"mapValue", valField.model},
	}
	for _, tc := range checks {
		if tc.got != built {
			t.Errorf("%s.model = %p, want %p", tc.name, tc.got, built)
		}
	}

	// Filter clones services/methods onto filtered without mutating shared message pointers.
	filtered := built.Filter(nil)
	if filtered.Services()[0].model != filtered {
		t.Errorf("filtered service model = %p, want %p", filtered.Services()[0].model, filtered)
	}
	if filtered.Services()[0].Methods()[0].model != filtered {
		t.Errorf("filtered method model = %p, want %p", filtered.Services()[0].Methods()[0].model, filtered)
	}
	if outerMsg.model != built {
		t.Errorf("Filter mutated shared outerMsg.model = %p, want %p", outerMsg.model, built)
	}
}

func TestBindModel_NewTestAPIAndWellKnownTypesConcurrent(t *testing.T) {
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Go(func() {
			msg := NewTestMessage("Item")
			en := NewTestEnum("Kind").WithValues(NewTestEnumValue("NONE", 0))
			meth := NewTestMethod("Get").WithService(NewTestService("Svc"))
			model := NewTestAPI([]*Message{msg}, []*Enum{en}, []*Service{NewTestService("Svc").WithMethods(meth)})

			anyMsg := model.Message(WktAnyID)
			maskMsg := model.Message(WktFieldMaskID)
			if anyMsg == nil || anyMsg.model != model {
				errs <- fmt.Errorf("anyMsg.model = %p, want %p", anyMsg.model, model)
				return
			}
			if maskMsg == nil || maskMsg.model != model || maskMsg.Fields()[0].model != model {
				errs <- fmt.Errorf("FieldMask or its field not bound to %p", model)
				return
			}
			if msg.model != model || en.model != model || en.Values()[0].model != model {
				errs <- fmt.Errorf("test elements not bound to %p", model)
				return
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
