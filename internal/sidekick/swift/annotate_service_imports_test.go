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
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateService_StubImports(t *testing.T) {
	deps := []config.SwiftDependency{
		{Name: "GoogleExtIn", ApiPackage: "example.extin"},
		{Name: "GoogleExtOut", ApiPackage: "example.extout"},
		{Name: "GoogleGax", RequiredByServices: true},
		{Name: "GoogleLroMeta", ApiPackage: "example.lrometa"},
		{Name: "GoogleLroResp", ApiPackage: "example.lroresp"},
		{Name: "GoogleLongRunning", ApiPackage: "google.longrunning"},
		{Name: "GooglePaged", ApiPackage: "example.paged"},
		{Name: "GoogleRpc", ApiPackage: "google.rpc"},
		{Name: "GoogleSig", ApiPackage: "example.sig"},
		{Name: "GoogleApi", ApiPackage: "google.api"},
		{Name: "GoogleSkip", ApiPackage: "example.skip"},
	}

	for _, test := range []struct {
		name           string
		buildModel     func() (*api.API, *api.Service)
		wantStub       []string
		wantMinService []string
	}{
		{
			name: "includes external input and non-empty output only",
			buildModel: func() (*api.API, *api.Service) {
				extIn := api.NewTestMessage("ExtReq").WithPackage("example.extin")
				extOut := api.NewTestMessage("ExtResp").WithPackage("example.extout")
				localReq := api.NewTestMessage("LocalReq").WithPackage("test")
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m1 := api.NewTestMethod("CallExt").WithInput(extIn).WithOutput(extOut).WithVerb("POST").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("ext").Build())
				m2 := api.NewTestMethod("Delete").WithInput(localReq).WithOutput(empty).ReturnEmpty().WithVerb("DELETE").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("del").Build())
				svc := api.NewTestService("TestService").WithPackage("test").WithMethods(m1, m2)
				model := api.NewTestAPI([]*api.Message{localReq}, nil, []*api.Service{svc}).
					WithPackageName("test").
					WithRegisteredMessages(extIn, extOut, empty)
				return model, svc
			},
			wantStub: []string{"GoogleExtIn", "GoogleExtOut"},
		},
		{
			name: "excludes LRO, pagination, signature, HttpBody wrapper, and skipped streaming deps",
			buildModel: func() (*api.API, *api.Service) {
				sigExt := api.NewTestMessage("SigExt").WithPackage("example.sig")
				sigField := api.NewTestField("sig").WithMessageType(sigExt)
				httpBody := api.NewTestMessage("HttpBody").WithPackage("google.api")
				pagedItem := api.NewTestMessage("PagedItem").WithPackage("example.paged")
				itemsField := api.NewTestField("items").WithMessageType(pagedItem).WithRepeated()
				nextToken := api.NewTestField("next_page_token").WithType(api.TypezString)
				pageToken := api.NewTestField("page_token").WithType(api.TypezString)
				lroResp := api.NewTestMessage("LroResp").WithPackage("example.lroresp")
				lroMeta := api.NewTestMessage("LroMeta").WithPackage("example.lrometa")
				lroOp := api.NewTestMessage("Operation").WithPackage("google.longrunning")
				skipIn := api.NewTestMessage("SkipIn").WithPackage("example.skip")

				req := api.NewTestMessage("Req").WithPackage("test").WithFields(
					sigField,
					api.NewTestField("body").WithMessageType(httpBody).WithOptional(),
					pageToken,
				)
				pagedResp := api.NewTestMessage("PagedResp").WithPackage("test").
					WithFields(itemsField, nextToken).WithPagination(nextToken, itemsField)

				lroMethod := api.NewTestMethod("Start").WithInput(req).WithOutput(lroOp).WithVerb("POST").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("start").Build()).
					WithBodyFieldPath("body").
					WithOperationInfo(api.NewTestOperationInfo(lroResp.ID(), lroMeta.ID())).
					WithSignatures(api.NewTestMethodSignature().WithFields(sigField))
				listMethod := api.NewTestMethod("List").WithInput(req).WithOutput(pagedResp).WithVerb("GET").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("list").Build()).
					WithPagination(pageToken)
				streamMethod := api.NewTestMethod("Stream").WithInput(skipIn).WithOutput(pagedResp).WithVerb("POST").
					WithPathTemplate(api.NewPathTemplateBuilder().WithLiteral("v1").WithLiteral("stream").Build()).
					WithServerSideStreaming()

				svc := api.NewTestService("TestService").WithPackage("test").WithMethods(lroMethod, listMethod, streamMethod)
				model := api.NewTestAPI([]*api.Message{req, pagedResp}, nil, []*api.Service{svc}).
					WithPackageName("test").
					WithRegisteredMessages(sigExt, httpBody, pagedItem, lroResp, lroMeta, lroOp, skipIn)
				return model, svc
			},
			wantStub:       []string{"GoogleLongRunning"},
			wantMinService: []string{"GoogleApi", "GoogleLongRunning", "GoogleLroMeta", "GoogleLroResp", "GooglePaged", "GoogleRpc", "GoogleSig"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, svc := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			c := newTestCodec(t, model, nil)
			c.withExtraDependencies(t, deps)
			if err := c.annotateModel(); err != nil {
				t.Fatal(err)
			}
			ann := svc.Codec().(*serviceAnnotations)
			if diff := cmp.Diff(test.wantStub, ann.StubImports()); diff != "" {
				t.Errorf("StubImports() mismatch (-want +got):\n%s", diff)
			}
			gotSvc := ann.ServiceImports()
			for _, wantSvc := range test.wantMinService {
				if !slices.Contains(gotSvc, wantSvc) {
					t.Errorf("expected %q in ServiceImports() %v", wantSvc, gotSvc)
				}
			}
		})
	}
}

func TestAnnotateService_GrpcTransportImports(t *testing.T) {
	for _, test := range []struct {
		name              string
		buildModel        func() (*api.API, *api.Service)
		wantWktConvert    bool
		wantSwiftProtobuf bool
	}{
		{
			name: "plain local methods need neither",
			buildModel: func() (*api.API, *api.Service) {
				req := api.NewTestMessage("Req").WithPackage("test")
				resp := api.NewTestMessage("Resp").WithPackage("test")
				m := api.NewTestMethod("Get").WithInput(req).WithOutput(resp).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).WithPackageName("test"), svc
			},
		},
		{
			name: "empty return needs SwiftProtobuf only",
			buildModel: func() (*api.API, *api.Service) {
				req := api.NewTestMessage("Req").WithPackage("test")
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Delete").WithInput(req).WithOutput(empty).ReturnEmpty().WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(empty), svc
			},
			wantSwiftProtobuf: true,
		},
		{
			name: "wkt input needs GoogleWKTConvert only",
			buildModel: func() (*api.API, *api.Service) {
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				resp := api.NewTestMessage("Resp").WithPackage("test")
				m := api.NewTestMethod("Send").WithInput(wktIn).WithOutput(resp).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{resp}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn), svc
			},
			wantWktConvert: true,
		},
		{
			name: "non-empty wkt output needs GoogleWKTConvert only",
			buildModel: func() (*api.API, *api.Service) {
				req := api.NewTestMessage("Req").WithPackage("test")
				wktOut := api.NewTestMessage("Duration").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Fetch").WithInput(req).WithOutput(wktOut).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktOut), svc
			},
			wantWktConvert: true,
		},
		{
			name: "wkt input with empty return needs both",
			buildModel: func() (*api.API, *api.Service) {
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("Clear").WithInput(wktIn).WithOutput(empty).ReturnEmpty().WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI(nil, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn, empty), svc
			},
			wantWktConvert:    true,
			wantSwiftProtobuf: true,
		},
		{
			name: "unmarked Empty output needs neither",
			buildModel: func() (*api.API, *api.Service) {
				req := api.NewTestMessage("Req").WithPackage("test")
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				m := api.NewTestMethod("UnmarkedDelete").WithInput(req).WithOutput(empty).WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				return api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(empty), svc
			},
		},
		{
			name: "skipped streaming wkt and empty methods are ignored",
			buildModel: func() (*api.API, *api.Service) {
				req := api.NewTestMessage("Req").WithPackage("test")
				resp := api.NewTestMessage("Resp").WithPackage("test")
				wktIn := api.NewTestMessage("Timestamp").WithPackage(wellKnownProtobufPackage)
				empty := api.NewTestMessage("Empty").WithPackage(wellKnownProtobufPackage)
				unary := api.NewTestMethod("Get").WithInput(req).WithOutput(resp).WithPathInfo(nil)
				stream := api.NewTestMethod("Stream").WithInput(wktIn).WithOutput(empty).ReturnEmpty().WithServerSideStreaming().WithPathInfo(nil)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(unary, stream)
				return api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc}).WithPackageName("test").WithRegisteredMessages(wktIn, empty), svc
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, svc := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			library := &config.Library{
				Swift: swiftConfig(t, nil),
			}
			module := &config.SwiftModule{
				ModuleType: "grpc-client",
				ModulePath: "TestProtos",
			}
			c, err := newCodec(model, library, module, ".")
			if err != nil {
				t.Fatal(err)
			}
			if err := c.annotateModel(); err != nil {
				t.Fatal(err)
			}
			ann := svc.Codec().(*serviceAnnotations)
			if got := ann.NeedsWktConvert(); got != test.wantWktConvert {
				t.Errorf("NeedsWktConvert() = %v, want %v", got, test.wantWktConvert)
			}
			if got := ann.NeedsSwiftProtobuf(); got != test.wantSwiftProtobuf {
				t.Errorf("NeedsSwiftProtobuf() = %v, want %v", got, test.wantSwiftProtobuf)
			}
		})
	}
}

func TestAnnotateService_GrpcTransportRoutingImports(t *testing.T) {
	deps := []config.SwiftDependency{
		{Name: "GoogleExtIn", ApiPackage: "example.extin"},
		{Name: "GoogleType", ApiPackage: "google.type"},
		{Name: "GoogleGax", RequiredByServices: true},
	}

	for _, test := range []struct {
		name              string
		buildModel        func() (*api.API, *api.Service)
		wantStub          []string
		wantGrpcTransport []string
	}{
		{
			name: "routing package added to GrpcTransportImports only",
			buildModel: func() (*api.API, *api.Service) {
				extTypeMsg := api.NewTestMessage("ExtDetail").
					WithPackage("google.type").
					WithFields(api.NewTestField("code").WithType(api.TypezInt32))
				localReq := api.NewTestMessage("LocalReq").
					WithPackage("test").
					WithFields(api.NewTestField("ext_detail").WithMessageType(extTypeMsg).WithOptional())
				localResp := api.NewTestMessage("LocalResp").WithPackage("test")
				m := api.NewTestMethod("Get").
					WithInput(localReq).
					WithOutput(localResp).
					WithRouting(api.NewTestRoutingInfo("code", api.NewRoutingInfoVariantBuilder().
						WithFieldPath("ext_detail", "code").
						WithMatchingSegments(api.MultiSegmentWildcard).
						Build()))
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				model := api.NewTestAPI([]*api.Message{localReq, localResp}, nil, []*api.Service{svc}).
					WithPackageName("test").
					WithRegisteredMessages(extTypeMsg)
				return model, svc
			},
			wantStub:          []string{},
			wantGrpcTransport: []string{"GoogleType"},
		},
		{
			name: "deduplicates overlapping stub and routing packages",
			buildModel: func() (*api.API, *api.Service) {
				extTypeMsg := api.NewTestMessage("ExtDetail").
					WithPackage("google.type").
					WithFields(api.NewTestField("code").WithType(api.TypezInt32))
				extInMsg := api.NewTestMessage("ExtReq").
					WithPackage("example.extin").
					WithFields(api.NewTestField("detail").WithMessageType(extTypeMsg).WithOptional())
				localResp := api.NewTestMessage("LocalResp").WithPackage("test")
				m := api.NewTestMethod("Call").
					WithInput(extInMsg).
					WithOutput(localResp).
					WithRouting(
						api.NewTestRoutingInfo("ext_code", api.NewRoutingInfoVariantBuilder().
							WithFieldPath("detail", "code").
							WithMatchingSegments(api.MultiSegmentWildcard).
							Build()),
						api.NewTestRoutingInfo("detail_code", api.NewRoutingInfoVariantBuilder().
							WithFieldPath("detail", "code").
							WithMatchingSegments(api.MultiSegmentWildcard).
							Build()),
					)
				svc := api.NewTestService("Svc").WithPackage("test").WithMethods(m)
				model := api.NewTestAPI([]*api.Message{localResp}, nil, []*api.Service{svc}).
					WithPackageName("test").
					WithRegisteredMessages(extInMsg, extTypeMsg)
				return model, svc
			},
			wantStub:          []string{"GoogleExtIn"},
			wantGrpcTransport: []string{"GoogleExtIn", "GoogleType"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			model, svc := test.buildModel()
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			library := &config.Library{
				Swift: swiftConfig(t, deps),
			}
			module := &config.SwiftModule{
				ModuleType: "grpc-client",
				ModulePath: "TestProtos",
			}
			c, err := newCodec(model, library, module, ".")
			if err != nil {
				t.Fatal(err)
			}
			if err := c.annotateModel(); err != nil {
				t.Fatal(err)
			}
			ann := svc.Codec().(*serviceAnnotations)
			if diff := cmp.Diff(test.wantStub, ann.StubImports()); diff != "" {
				t.Errorf("StubImports() mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantGrpcTransport, ann.GrpcTransportImports()); diff != "" {
				t.Errorf("GrpcTransportImports() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
