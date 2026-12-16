// Copyright 2025 Google LLC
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

// Package apitest provides helper functions for testing the api package.
package apitest

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

// IgnoreFieldNames returns a [cmp.Option] that ignores the named unexported
// fields on [api.Field].
func IgnoreFieldNames(names ...string) cmp.Option {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set["."+n] = true
	}
	fieldType := reflect.TypeFor[api.Field]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 {
			return false
		}
		if p.Index(-2).Type() != fieldType {
			return false
		}
		return set[p.Last().String()]
	}, cmp.Ignore())
}

// IgnoreMessageFields returns a [cmp.Option] that ignores the named unexported
// fields on [api.Message].
func IgnoreMessageFields(names ...string) cmp.Option {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set["."+n] = true
	}
	msgType := reflect.TypeFor[api.Message]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 {
			return false
		}
		if p.Index(-2).Type() != msgType {
			return false
		}
		return set[p.Last().String()]
	}, cmp.Ignore())
}

// IgnoreMethodFields returns a [cmp.Option] that ignores the named unexported
// fields on [api.Method].
func IgnoreMethodFields(names ...string) cmp.Option {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set["."+n] = true
	}
	methodType := reflect.TypeFor[api.Method]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 {
			return false
		}
		if p.Index(-2).Type() != methodType {
			return false
		}
		return set[p.Last().String()]
	}, cmp.Ignore())
}

// IgnoreServiceFields returns a [cmp.Option] that ignores the named unexported
// fields on [api.Service].
func IgnoreServiceFields(names ...string) cmp.Option {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set["."+n] = true
	}
	serviceType := reflect.TypeFor[api.Service]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 {
			return false
		}
		if p.Index(-2).Type() != serviceType {
			return false
		}
		return set[p.Last().String()]
	}, cmp.Ignore())
}

// IgnoreAPIFields returns a [cmp.Option] that ignores the named unexported
// fields on [api.API].
func IgnoreAPIFields(names ...string) cmp.Option {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set["."+n] = true
	}
	apiType := reflect.TypeFor[api.API]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 {
			return false
		}
		if p.Index(-2).Type() != apiType {
			return false
		}
		return set[p.Last().String()]
	}, cmp.Ignore())
}

// AllowUnexported returns a [cmp.Option] that permits comparing unexported
// fields on all read-only [api] AST and metadata structs.
func AllowUnexported() cmp.Option {
	return cmp.AllowUnexported(
		api.API{},
		api.DiscoveryLro{},
		api.Enum{},
		api.EnumValue{},
		api.Field{},
		api.Map{},
		api.Message{},
		api.Method{},
		api.MethodSignature{},
		api.OneOf{},
		api.OperationInfo{},
		api.PaginationInfo{},
		api.PathBinding{},
		api.PathInfo{},
		api.PathSegment{},
		api.PathTemplate{},
		api.PathVariable{},
		api.Resource{},
		api.ResourceNamePattern{},
		api.ResourceNameSegment{},
		api.ResourceReference{},
		api.RoutingInfo{},
		api.RoutingInfoCombo{},
		api.RoutingInfoComboItem{},
		api.RoutingInfoVariant{},
		api.RoutingPathSpec{},
		api.SampleInfo{},
		api.SampleValue{},
		api.Service{},
		api.TargetResource{},
	)
}

// CmpOptions returns standard comparison options for api types, including
// AllowUnexported() and EquateEmpty().
func CmpOptions() cmp.Option {
	return cmp.Options{
		AllowUnexported(),
		cmpopts.EquateEmpty(),
	}
}

// IgnoreModels returns a [cmp.Option] that ignores unexported `model` back-pointer
// fields across [api] AST types to prevent cyclic comparisons.
func IgnoreModels() cmp.Option {
	var (
		serviceType   = reflect.TypeFor[api.Service]()
		methodType    = reflect.TypeFor[api.Method]()
		messageType   = reflect.TypeFor[api.Message]()
		fieldType     = reflect.TypeFor[api.Field]()
		oneOfType     = reflect.TypeFor[api.OneOf]()
		enumType      = reflect.TypeFor[api.Enum]()
		enumValueType = reflect.TypeFor[api.EnumValue]()
	)
	return cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 || p.Last().String() != ".model" {
			return false
		}
		switch p.Index(-2).Type() {
		case serviceType, methodType, messageType, fieldType, oneOfType, enumType, enumValueType:
			return true
		}
		return false
	}, cmp.Ignore())
}

// IgnoreSourceLocations returns a [cmp.Option] that ignores source location
// fields on [api.API].
func IgnoreSourceLocations() cmp.Option {
	apiType := reflect.TypeFor[api.API]()
	return cmp.FilterPath(func(p cmp.Path) bool {
		return len(p) >= 2 && p.Index(-2).Type() == apiType && p.Last().String() == ".sourceLocations"
	}, cmp.Ignore())
}

// IgnoreProtoMetadata returns a [cmp.Option] that ignores protobuf source
// location and scalar proto option metadata fields across [api] AST types.
func IgnoreProtoMetadata() cmp.Option {
	var (
		serviceType = reflect.TypeFor[api.Service]()
		methodType  = reflect.TypeFor[api.Method]()
		fieldType   = reflect.TypeFor[api.Field]()
	)
	return cmp.Options{
		IgnoreSourceLocations(),
		cmp.FilterPath(func(p cmp.Path) bool {
			if len(p) < 2 {
				return false
			}
			field := p.Last().String()
			switch p.Index(-2).Type() {
			case serviceType:
				return field == ".apiVersion"
			case methodType:
				switch field {
				case ".operationService", ".configuredAutoPopulatedFieldNames":
					return true
				}
			case fieldType:
				switch field {
				case ".number", ".formatUUID4":
					return true
				}
			}
			return false
		}, cmp.Ignore()),
	}
}

// CheckMessage compares two `Message` instances ignoring the order of fields, and oneofs and ignoring child messages.
func CheckMessage(t *testing.T, got *api.Message, want *api.Message, opts ...cmp.Option) {
	t.Helper()
	// Checking Parent, Messages, Fields, and OneOfs requires special handling.
	ignoreMessageFields := cmp.FilterPath(func(p cmp.Path) bool {
		if len(p) < 2 || p.Index(-2).Type() != reflect.TypeFor[api.Message]() {
			return false
		}
		switch p.Last().String() {
		case ".fields", ".oneOfs", ".parent", ".messages", ".enums", ".resource", ".model":
			return true
		}
		return false
	}, cmp.Ignore())
	baseOpts := append([]cmp.Option{
		AllowUnexported(),
		ignoreMessageFields,
		IgnoreModels(),
		IgnoreFieldNames("parent"),
	}, opts...)
	if diff := cmp.Diff(want, got, baseOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	less := func(a, b *api.Field) bool { return a.Name() < b.Name() }
	fieldOpts := append([]cmp.Option{
		AllowUnexported(),
		cmpopts.SortSlices(less),
		IgnoreModels(),
		IgnoreFieldNames("parent"),
	}, opts...)
	if diff := cmp.Diff(want.Fields(), got.Fields(), fieldOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	// Ignore parent because types are cyclic
	oneOfOpts := append([]cmp.Option{
		AllowUnexported(),
		cmpopts.SortSlices(less),
		IgnoreModels(),
		IgnoreFieldNames("parent"),
	}, opts...)
	if diff := cmp.Diff(want.OneOfs(), got.OneOfs(), oneOfOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// CheckEnum compares two `Enum` instances ignoring the enum value order.
func CheckEnum(t *testing.T, got api.Enum, want api.Enum, opts ...cmp.Option) {
	t.Helper()
	ignoreEnumFields := cmp.FilterPath(func(p cmp.Path) bool {
		switch p.Last().String() {
		case ".values", ".uniqueNumberValues", ".parent", ".model":
			return true
		}
		return false
	}, cmp.Ignore())
	enumOpts := append([]cmp.Option{
		AllowUnexported(),
		ignoreEnumFields,
		IgnoreModels(),
	}, opts...)
	if diff := cmp.Diff(want, got, enumOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	less := func(a, b *api.EnumValue) bool { return a.Name() < b.Name() }
	valOpts := append([]cmp.Option{
		AllowUnexported(),
		cmpopts.SortSlices(less),
		IgnoreModels(),
		cmp.FilterPath(func(p cmp.Path) bool { return p.Last().String() == ".parent" }, cmp.Ignore()),
	}, opts...)
	if diff := cmp.Diff(want.Values(), got.Values(), valOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// CheckService compares two `Service` instances ignoring method order.
func CheckService(t *testing.T, got *api.Service, want *api.Service, opts ...cmp.Option) {
	t.Helper()
	svcOpts := append([]cmp.Option{
		AllowUnexported(),
		IgnoreServiceFields("methods"),
		IgnoreModels(),
	}, opts...)
	if diff := cmp.Diff(want, got, svcOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	less := func(a, b *api.Method) bool { return a.Name() < b.Name() }
	methodOpts := append([]cmp.Option{
		AllowUnexported(),
		cmpopts.SortSlices(less),
		IgnoreModels(),
		IgnoreFieldNames("parent"),
		IgnoreMethodFields("service"),
	}, opts...)
	if diff := cmp.Diff(want.Methods(), got.Methods(), methodOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// CheckMethod finds a `Method` in a `Service` and compares the values.
func CheckMethod(t *testing.T, service *api.Service, name string, want *api.Method, opts ...cmp.Option) {
	t.Helper()
	findMethod := func(name string) (*api.Method, bool) {
		for _, method := range service.Methods() {
			if method.Name() == name {
				return method, true
			}
		}
		return nil, false
	}
	got, ok := findMethod(name)
	if !ok {
		t.Errorf("missing method %s", name)
	}
	methodOpts := append([]cmp.Option{
		AllowUnexported(),
		IgnoreModels(),
		IgnoreFieldNames("parent"),
		IgnoreMethodFields("service"),
	}, opts...)
	if diff := cmp.Diff(want, got, methodOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// CheckMap compares two `Map` instances.
func CheckMap(t *testing.T, got *api.Map, want *api.Map, opts ...cmp.Option) {
	t.Helper()
	mapOpts := append([]cmp.Option{
		AllowUnexported(),
		IgnoreModels(),
		IgnoreFieldNames("parent"),
	}, opts...)
	if diff := cmp.Diff(want, got, mapOpts...); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
