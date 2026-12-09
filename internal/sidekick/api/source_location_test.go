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

func TestElementSourceLocationsAndZeroValues(t *testing.T) {
	var (
		nilAPI       *API
		nilSvc       *Service
		nilMethod    *Method
		nilMessage   *Message
		nilField     *Field
		nilOneOf     *OneOf
		nilEnum      *Enum
		nilEnumValue *EnumValue
	)
	if got := nilAPI.SourceLocation(".test.Widget"); got != (SourceLocation{}) {
		t.Errorf("nil API.SourceLocation = %+v, want zero", got)
	}
	for _, test := range []struct {
		name string
		got  SourceLocation
	}{
		{"nilService", nilSvc.SourceLocation()},
		{"nilMethod", nilMethod.SourceLocation()},
		{"nilMessage", nilMessage.SourceLocation()},
		{"nilField", nilField.SourceLocation()},
		{"nilOneOf", nilOneOf.SourceLocation()},
		{"nilEnum", nilEnum.SourceLocation()},
		{"nilEnumValue", nilEnumValue.SourceLocation()},
		{"detachedMsg", (&MessageBuilder{}).WithID(".test.Widget").Build().SourceLocation()},
		{"detachedSvc", (&ServiceBuilder{}).WithID(".test.Svc").Build().SourceLocation()},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.got != (SourceLocation{}) {
				t.Errorf("%s.SourceLocation() = %+v, want zero", test.name, test.got)
			}
		})
	}

	field := (&FieldBuilder{}).
		WithName("id").
		WithID(".test.Widget.id").
		WithTypez(TypezString).
		Build()
	oneof := (&OneOfBuilder{}).
		WithName("kind").
		WithID(".test.Widget.kind").
		Build()
	msg := (&MessageBuilder{}).
		WithName("Widget").
		WithID(".test.Widget").
		WithPackage("test").
		WithFields(field).
		WithOneOfs(oneof).
		Build()

	evEmptyID := (&EnumValueBuilder{}).
		WithName("ACTIVE").
		WithNumber(1).
		Build()
	evWithID := (&EnumValueBuilder{}).
		WithName("INACTIVE").
		WithID(".test.Status.INACTIVE").
		WithNumber(2).
		Build()
	enum := (&EnumBuilder{}).
		WithName("Status").
		WithID(".test.Status").
		WithPackage("test").
		WithValues(evEmptyID, evWithID).
		Build()

	directMethod := (&MethodBuilder{}).
		WithName("GetWidget").
		WithID(".test.WidgetService.GetWidget").
		WithInputTypeID(".test.Widget").
		WithOutputTypeID(".test.Widget").
		WithSourceServiceID(".test.WidgetService").
		Build()
	mixinMethod := (&MethodBuilder{}).
		WithName("GetLocation").
		WithID(".test.WidgetService.GetLocation").
		WithInputTypeID(".test.Widget").
		WithOutputTypeID(".test.Widget").
		WithSourceServiceID(".google.cloud.location.Locations").
		Build()
	service := (&ServiceBuilder{}).
		WithName("WidgetService").
		WithID(".test.WidgetService").
		WithPackage("test").
		WithMethods(directMethod, mixinMethod).
		Build()

	model, err := (&APIBuilder{}).
		WithName("widget").
		WithPackageName("test").
		WithMessages(msg).
		WithEnums(enum).
		WithServices(service).
		WithSourceLocations(map[string]SourceLocation{
			"test.Widget":                                 {File: "test/widget.spec", Line: 10},
			".test.Widget.id":                             {File: "test/widget.spec", Line: 12},
			".test.Widget.kind":                           {File: "test/widget.spec", Line: 14},
			"..GlobalItem":                                {File: "test/global.spec", Line: 3},
			"test.Status":                                 {File: "test/status.spec", Line: 20},
			".test.Status.ACTIVE":                         {File: "test/status.spec", Line: 21},
			".test.Status.INACTIVE":                       {File: "test/status.spec", Line: 22},
			"test.WidgetService":                          {File: "test/service.spec", Line: 30},
			".test.WidgetService.GetWidget":               {File: "test/service.spec", Line: 32},
			"google.cloud.location.Locations.GetLocation": {File: "locations.spec", Line: 45},
		}).
		AddSourceLocation(".test.Helper", SourceLocation{File: "test/helper.spec", Line: 50}).
		Build()
	if err != nil {
		t.Fatalf("APIBuilder.Build() unexpected error: %v", err)
	}

	checks := []struct {
		name string
		got  SourceLocation
		want SourceLocation
	}{
		{"Message", msg.SourceLocation(), SourceLocation{File: "test/widget.spec", Line: 10}},
		{"Field", field.SourceLocation(), SourceLocation{File: "test/widget.spec", Line: 12}},
		{"OneOf", oneof.SourceLocation(), SourceLocation{File: "test/widget.spec", Line: 14}},
		{"Enum", enum.SourceLocation(), SourceLocation{File: "test/status.spec", Line: 20}},
		{"EnumValue empty ID fallback", evEmptyID.SourceLocation(), SourceLocation{File: "test/status.spec", Line: 21}},
		{"EnumValue explicit ID", evWithID.SourceLocation(), SourceLocation{File: "test/status.spec", Line: 22}},
		{"Service", service.SourceLocation(), SourceLocation{File: "test/service.spec", Line: 30}},
		{"Direct Method", directMethod.SourceLocation(), SourceLocation{File: "test/service.spec", Line: 32}},
		{"Mixin Method fallback", mixinMethod.SourceLocation(), SourceLocation{File: "locations.spec", Line: 45}},
		{"API lookup without dot", model.SourceLocation("test.Widget"), SourceLocation{File: "test/widget.spec", Line: 10}},
		{"API lookup with dot", model.SourceLocation(".test.Widget"), SourceLocation{File: "test/widget.spec", Line: 10}},
		{"API lookup double dot", model.SourceLocation("..GlobalItem"), SourceLocation{File: "test/global.spec", Line: 3}},
		{"API lookup AddSourceLocation", model.SourceLocation(".test.Helper"), SourceLocation{File: "test/helper.spec", Line: 50}},
		{"API lookup missing", model.SourceLocation(".test.Missing"), SourceLocation{}},
	}
	for _, test := range checks {
		t.Run(test.name, func(t *testing.T) {
			if diff := cmp.Diff(test.want, test.got); diff != "" {
				t.Errorf("SourceLocation mismatch (-want +got):\n%s", diff)
			}
		})
	}

	clonedService := service.Clone()
	clonedMethod := clonedService.Methods()[0]
	if got := clonedService.SourceLocation(); got != service.SourceLocation() {
		t.Errorf("cloned service SourceLocation() = %+v, want %+v", got, service.SourceLocation())
	}
	if got := clonedMethod.SourceLocation(); got != directMethod.SourceLocation() {
		t.Errorf("cloned method SourceLocation() = %+v, want %+v", got, directMethod.SourceLocation())
	}

	filtered := model.Filter(func(id string) bool { return id == ".test.Widget" })
	if got := filtered.SourceLocation(".test.Helper"); got != (SourceLocation{File: "test/helper.spec", Line: 50}) {
		t.Errorf("filtered.SourceLocation(.test.Helper) = %+v, want test/helper.spec:50", got)
	}
	if got := filtered.Services()[0].SourceLocation(); got != service.SourceLocation() {
		t.Errorf("filtered service SourceLocation() = %+v, want %+v", got, service.SourceLocation())
	}
	if got := filtered.Services()[0].Methods()[1].SourceLocation(); got != mixinMethod.SourceLocation() {
		t.Errorf("filtered mixin method SourceLocation() = %+v, want %+v", got, mixinMethod.SourceLocation())
	}

	cleared, err := NewAPIBuilderFrom(model).WithSourceLocations(nil).Build()
	if err != nil {
		t.Fatalf("NewAPIBuilderFrom.Build() unexpected error: %v", err)
	}
	if got := cleared.SourceLocation(".test.Widget"); got != (SourceLocation{}) {
		t.Errorf("cleared.SourceLocation(.test.Widget) = %+v, want zero", got)
	}
	if got := msg.SourceLocation(); got != (SourceLocation{}) {
		t.Errorf("msg.SourceLocation() after cleared Build = %+v, want zero", got)
	}
}

func TestTestHelpersSourceLocation(t *testing.T) {
	msg := NewTestMessage("Widget")
	svc := NewTestService("Svc")
	model := NewTestAPI([]*Message{msg}, nil, []*Service{svc}).
		WithSourceLocation(".test.Widget", "a.spec", 5).
		WithSourceLocations(map[string]SourceLocation{
			"test.Svc":     {File: "b.spec", Line: 6},
			"..GlobalType": {File: "c.spec", Line: 7},
		})

	if got := msg.SourceLocation(); got != (SourceLocation{File: "a.spec", Line: 5}) {
		t.Errorf("msg.SourceLocation() = %+v, want a.spec:5", got)
	}
	if got := svc.SourceLocation(); got != (SourceLocation{File: "b.spec", Line: 6}) {
		t.Errorf("svc.SourceLocation() = %+v, want b.spec:6", got)
	}
	if got := model.SourceLocation("GlobalType"); got != (SourceLocation{File: "c.spec", Line: 7}) {
		t.Errorf("model.SourceLocation(GlobalType) = %+v, want c.spec:7", got)
	}
}
