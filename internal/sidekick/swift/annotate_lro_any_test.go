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

package swift

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

// lroAnyFieldsTestModel builds a model whose `Operation` carries the fields the
// real one does: the two `Any` payloads next to a scalar, a boolean, and a
// message that is not an `Any`. `Status` carries `Any` values of its own, and
// stands in for the messages that keep the generic conversion.
func lroAnyFieldsTestModel(t *testing.T) *api.API {
	t.Helper()
	anyMessage := api.NewTestMessage("Any").WithPackage("google.protobuf")
	detailsField := api.NewTestField("details").
		WithMessageType(anyMessage).
		WithRepeated()
	status := api.NewTestMessage("Status").
		WithPackage("google.rpc").
		WithFields(detailsField)

	metadata := api.NewTestMessage("RenameFolderMetadata").
		WithPackage("google.storage.control.v2")
	folder := api.NewTestMessage("Folder").
		WithPackage("google.storage.control.v2")

	nameField := api.NewTestField("name").WithType(api.TypezString)
	metadataField := api.NewTestField("metadata").
		WithMessageType(anyMessage).
		WithOptional()
	doneField := api.NewTestField("done").WithType(api.TypezBool)
	errorField := api.NewTestField("error").WithMessageType(status)
	responseField := api.NewTestField("response").WithMessageType(anyMessage)
	resultGroup := api.NewTestOneOf("result").WithFields(errorField, responseField)
	operation := api.NewTestMessage("Operation").
		WithPackage("google.longrunning").
		WithFields(nameField, metadataField, doneField).
		WithOneOfs(resultGroup)

	method := api.NewTestMethod("RenameFolder").
		WithInput(folder).
		WithOutput(operation).
		WithPathInfo(nil).
		WithOperationInfo(api.NewTestOperationInfo(folder.ID(), metadata.ID()))
	service := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(method)

	model := api.NewTestAPI(
		[]*api.Message{operation, status, metadata, folder, anyMessage},
		nil,
		[]*api.Service{service}).
		WithPackageName("google.storage.control.v2")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}
	return model
}

// Only the `Any` fields of `Operation` route through the converter. The rest of
// `Operation`, and the `Any` fields of every other message, keep the conversion
// they would have without the setting: their payload types are not declared
// anywhere the generator can see, so there is no table to dispatch on.
func TestAnnotateLROAnyFields_OnlyOperationAnyFields(t *testing.T) {
	model := lroAnyFieldsTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	c, err := newCodec(model, library, module, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.annotateModel(); err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, id := range []string{".google.longrunning.Operation", ".google.rpc.Status"} {
		message := model.Message(id)
		if message == nil {
			t.Fatalf("message %q not found in the test model", id)
		}
		for _, field := range message.Fields() {
			annotations, ok := field.Codec().(*fieldAnnotations)
			if !ok {
				t.Fatalf("field %q of %q is missing its Swift annotations", field.Name(), id)
			}
			if annotations.LROAnyConverter == "" {
				continue
			}
			if annotations.LROAnyConverter != "StorageControlLROAnyConverter" {
				t.Errorf("field %q of %q names converter %q, want %q",
					field.Name(), id, annotations.LROAnyConverter, "StorageControlLROAnyConverter")
			}
			got = append(got, fmt.Sprintf("%s.%s", message.Name(), field.Name()))
		}
	}
	want := []string{"Operation.metadata", "Operation.response"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("converted fields mismatch (-want +got):\n%s", diff)
	}
}

// A payload type that this module does not generate is left out of the table
// rather than generating a call to a type that does not exist. At runtime it
// takes the converter's generic path.
//
// The table is checked directly: the generator annotates every message a
// method refers to, so within a single model there is no way to shape an
// unannotated payload type.
func TestLROAnyTypes_PayloadTypeNotGenerated(t *testing.T) {
	model := lroAnyTestModel(t)
	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}
	library := lroAnyTestLibrary(t, "StorageControlLROAnyConverter")

	c, err := newCodec(model, library, module, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Annotate only Empty and RenameFolderMetadata, leaving Folder unannotated
	// to stand in for a payload type owned by another module.
	modelAnn := &modelAnnotations{ModulePath: c.ModulePath}
	for _, id := range []string{
		".google.protobuf.Empty",
		".google.storage.control.v2.RenameFolderMetadata",
	} {
		if err := c.annotateMessage(model.Message(id), modelAnn); err != nil {
			t.Fatal(err)
		}
	}

	types, _, err := c.lroAnyTypes(model.Services()[0].Methods())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, payload := range types {
		got = append(got, payload.TypeURL)
	}
	want := []string{
		"type.googleapis.com/google.protobuf.Empty",
		"type.googleapis.com/google.storage.control.v2.RenameFolderMetadata",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("payload types mismatch (-want +got):\n%s", diff)
	}
}

func TestAnnotateLROAnyConverter_Imports(t *testing.T) {
	deps := []config.SwiftDependency{
		{Name: "GoogleGax", RequiredByServices: true},
		{Name: "GoogleAuth", RequiredByServices: true},
		{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
		{Name: "GoogleWKT", ApiPackage: "google.protobuf"},
		{Name: "GoogleRpc", ApiPackage: "google.rpc"},
		{Name: "GoogleType", ApiPackage: "google.type"},
		{Name: "GoogleIAMV1", ApiPackage: "google.iam.v1"},
		{Name: "GoogleExt", ApiPackage: "example.ext"},
	}

	makeLibrary := func(converter string) *config.Library {
		swiftPkg := swiftConfig(t, deps)
		swiftPkg.PackageNameOverride = "GoogleCloudStorage"
		swiftPkg.LibraryNameOverride = "GoogleCloudStorage"
		swiftPkg.LROAnyConverter = converter
		return &config.Library{
			Name:          "google-cloud-storage",
			CopyrightYear: "2026",
			Swift:         swiftPkg,
		}
	}

	module := &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}

	for _, test := range []struct {
		name           string
		converter      string
		targetLibrary  string
		modulePath     string
		unannotatedIDs []string
		buildModel     func() (*api.API, []*api.Method)
		wantImports    []string
	}{
		{
			name:      "excludes unused package dependencies",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				model := lroAnyTestModel(t)
				return model, model.Services()[0].Methods()
			},
			wantImports: []string{"GoogleWKT"},
		},
		{
			name:      "local-only payloads still include WktPackage for WKTAny signatures",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				dateMsg := api.NewTestMessage("Date").WithPackage("google.type")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2").
					WithFields(api.NewTestField("date").WithMessageType(dateMsg))
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(folder.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(dateMsg)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleWKT"},
		},
		{
			name:      "includes external LRO payload module",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.ext")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(extPayload)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleExt", "GoogleWKT"},
		},
		{
			name:      "includes parent package for nested external LRO payload",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				nested := api.NewTestMessage("Inner")
				outer := api.NewTestMessage("Outer").WithPackage("example.ext").WithMessages(nested)
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(nested.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(outer)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleExt", "GoogleWKT"},
		},
		{
			name:           "omitted unannotated external payload adds no import",
			converter:      "StorageControlLROAnyConverter",
			unannotatedIDs: []string{".example.ext.ExtPayload"},
			buildModel: func() (*api.API, []*api.Method) {
				extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.ext")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(extPayload)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleWKT"},
		},
		{
			name:      "unions external imports across services",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.ext")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m1 := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(folder.ID(), meta.ID()))
				m2 := api.NewTestMethod("Import").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), meta.ID()))
				svc1 := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m1)
				svc2 := api.NewTestService("SecondService").
					WithPackage("google.storage.control.v2").
					WithMethods(m2)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc1, svc2}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(extPayload)
				return model, []*api.Method{m1, m2}
			},
			wantImports: []string{"GoogleExt", "GoogleWKT"},
		},
		{
			name:          "self-package WKT omits GoogleWKT import",
			converter:     "WKTLROAnyConverter",
			targetLibrary: wellKnownSwiftPackage,
			buildModel: func() (*api.API, []*api.Method) {
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				anyMsg := api.NewTestMessage("Any").WithPackage(wellKnownProtobufPackage)
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Run").
					WithInput(empty).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(empty.ID(), anyMsg.ID()))
				svc := api.NewTestService("WKTService").
					WithPackage(wellKnownProtobufPackage).
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{empty, anyMsg}, nil, []*api.Service{svc}).
					WithPackageName(wellKnownProtobufPackage).
					WithRegisteredMessages(op)
				return model, []*api.Method{m}
			},
			wantImports: nil,
		},
		{
			name:          "skips external payload matching TargetLibraryName",
			converter:     "StorageControlLROAnyConverter",
			targetLibrary: "GoogleExt",
			buildModel: func() (*api.API, []*api.Method) {
				extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.ext")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(extPayload)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleWKT"},
		},
		{
			name:       "skips external payload matching ModulePath",
			converter:  "StorageControlLROAnyConverter",
			modulePath: "GoogleExt",
			buildModel: func() (*api.API, []*api.Method) {
				extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.ext")
				meta := api.NewTestMessage("Meta").WithPackage("google.storage.control.v2")
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				m := api.NewTestMethod("Create").
					WithInput(folder).
					WithOutput(op).
					WithPathInfo(nil).
					WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), meta.ID()))
				svc := api.NewTestService("StorageControl").
					WithPackage("google.storage.control.v2").
					WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder, meta, op}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2").
					WithRegisteredMessages(extPayload)
				return model, []*api.Method{m}
			},
			wantImports: []string{"GoogleWKT"},
		},
		{
			name:      "unset converter leaves LROAnyImports nil",
			converter: "",
			buildModel: func() (*api.API, []*api.Method) {
				model := lroAnyTestModel(t)
				return model, model.Services()[0].Methods()
			},
			wantImports: nil,
		},
		{
			name:      "no LROs leaves LROAnyImports nil",
			converter: "StorageControlLROAnyConverter",
			buildModel: func() (*api.API, []*api.Method) {
				folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
				m := api.NewTestMethod("Get").WithInput(folder).WithOutput(folder).WithPathInfo(nil)
				svc := api.NewTestService("StorageControl").WithPackage("google.storage.control.v2").WithMethods(m)
				model := api.NewTestAPI([]*api.Message{folder}, nil, []*api.Service{svc}).
					WithPackageName("google.storage.control.v2")
				return model, []*api.Method{m}
			},
			wantImports: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, methods := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			mod := module
			if test.modulePath != "" {
				mod = &config.SwiftModule{
					ModuleType: "grpc-client",
					ModulePath: test.modulePath,
				}
			}
			c, err := newCodec(model, makeLibrary(test.converter), mod, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if test.targetLibrary != "" {
				c.TargetLibraryName = test.targetLibrary
			}
			ann := &modelAnnotations{
				DependsOn:  map[string]*Dependency{},
				WktPackage: wellKnownSwiftPackage,
				ModulePath: c.ModulePath,
			}
			skip := map[string]bool{}
			for _, id := range test.unannotatedIDs {
				skip[id] = true
			}
			for m := range model.AllMessages() {
				if skip[m.ID()] {
					continue
				}
				if err := c.annotateMessage(m, ann); err != nil {
					t.Fatal(err)
				}
			}
			if err := c.annotateLROAnyConverter(ann, methods); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantImports, ann.LROAnyImports); diff != "" {
				t.Errorf("LROAnyImports mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateLROAnyConverter_Error(t *testing.T) {
	extPayload := api.NewTestMessage("ExtPayload").WithPackage("example.unconfigured")
	folder := api.NewTestMessage("Folder").WithPackage("google.storage.control.v2")
	op := api.NewTestMessage("Operation").WithPackage("google.longrunning")
	m := api.NewTestMethod("Create").
		WithInput(folder).
		WithOutput(op).
		WithPathInfo(nil).
		WithOperationInfo(api.NewTestOperationInfo(extPayload.ID(), ""))
	svc := api.NewTestService("StorageControl").
		WithPackage("google.storage.control.v2").
		WithMethods(m)
	model := api.NewTestAPI([]*api.Message{folder, op}, nil, []*api.Service{svc}).
		WithPackageName("google.storage.control.v2").
		WithRegisteredMessages(extPayload)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	c, err := newCodec(model, lroAnyTestLibrary(t, "StorageControlLROAnyConverter"), &config.SwiftModule{
		ModuleType: "grpc-client",
		ModulePath: "StorageControlProtos",
	}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Mark extPayload annotated without configuring example.unconfigured in
	// ApiPackages so lroAnyImports fails in externalTypePrefix.
	extPayload.SetAnnotations(&messageAnnotations{TypeURL: "type.googleapis.com/example.unconfigured.ExtPayload"})
	ann := &modelAnnotations{
		DependsOn:  map[string]*Dependency{},
		WktPackage: wellKnownSwiftPackage,
		ModulePath: c.ModulePath,
	}
	if gotErr := c.annotateLROAnyConverter(ann, []*api.Method{m}); gotErr == nil {
		t.Fatal("annotateLROAnyConverter() expected error for unconfigured external payload package, got nil")
	}
}
