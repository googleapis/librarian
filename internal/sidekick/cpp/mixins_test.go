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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestActiveServiceMethodsAndMixinStubs(t *testing.T) {
	nativeKeep := api.NewTestMethod("GetWidget").WithSourceServiceID(".test.v1.WidgetService")
	nativeOmit := api.NewTestMethod("DeprecatedRPC").WithSourceServiceID(".test.v1.WidgetService")
	locMixin := api.NewTestMethod("GetLocation").
		WithSourceServiceID(".google.cloud.location.Locations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	iamMixin := api.NewTestMethod("SetIamPolicy").
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	opsMixin := api.NewTestMethod("ListOperations").
		WithSourceServiceID(".google.longrunning.Operations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	unconfiguredMixin := api.NewTestMethod("GetIamPolicy").
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithMixinFromHTTPRules(false).
		WithMixinInServiceConfigAPIs(true)
	undeclaredAPIMixin := api.NewTestMethod("DeleteOperation").
		WithSourceServiceID(".google.longrunning.Operations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(false)
	unknownMixin := api.NewTestMethod("Custom").
		WithSourceServiceID(".google.other.Unknown").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)

	svc := api.NewTestService("WidgetService").WithPackage("test.v1").WithMethods(
		nativeKeep,
		nativeOmit,
		locMixin,
		iamMixin,
		opsMixin,
		unconfiguredMixin,
		undeclaredAPIMixin,
		unknownMixin,
	)

	native, mixins := activeServiceMethods(svc, []string{"DeprecatedRPC"})
	if len(native) != 1 || native[0].Name() != "GetWidget" {
		t.Fatalf("unexpected native methods: %v", native)
	}
	var gotMixinNames []string
	for _, m := range mixins {
		gotMixinNames = append(gotMixinNames, m.Name())
	}
	wantMixinNames := []string{"GetLocation", "SetIamPolicy", "ListOperations"}
	if diff := cmp.Diff(wantMixinNames, gotMixinNames); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	stub, ok := mixinStubForMethod(svc, locMixin)
	if !ok {
		t.Fatal("expected locMixin to resolve to a mixin stub")
	}
	wantLocStub := mixinStubInfo{
		StubName: "locations_stub",
		StubFQN:  "google::cloud::location::Locations",
	}
	if diff := cmp.Diff(wantLocStub, stub); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if _, ok := mixinStubForMethod(svc, unconfiguredMixin); ok {
		t.Error("expected unconfigured mixin without HTTP rules to be ignored")
	}
	if _, ok := mixinStubForMethod(svc, undeclaredAPIMixin); ok {
		t.Error("expected mixin omitted from serviceConfig.Apis to be ignored")
	}

	gotPbHeaders := mixinHeaderPaths(mixins, false)
	wantPbHeaders := []string{
		"google/cloud/location/locations.pb.h",
		"google/iam/v1/iam_policy.pb.h",
		"google/longrunning/operations.pb.h",
	}
	if diff := cmp.Diff(wantPbHeaders, gotPbHeaders); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	gotGrpcHeaders := mixinHeaderPaths(mixins, true)
	wantGrpcHeaders := []string{
		"google/cloud/location/locations.grpc.pb.h",
		"google/iam/v1/iam_policy.grpc.pb.h",
		"google/longrunning/operations.grpc.pb.h",
	}
	if diff := cmp.Diff(wantGrpcHeaders, gotGrpcHeaders); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestOrderedMixinStubs(t *testing.T) {
	locMixin := api.NewTestMethod("GetLocation").
		WithSourceServiceID(".google.cloud.location.Locations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	iamMixin := api.NewTestMethod("SetIamPolicy").
		WithSourceServiceID(".google.iam.v1.IAMPolicy").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)
	opsMixin := api.NewTestMethod("ListOperations").
		WithSourceServiceID(".google.longrunning.Operations").
		WithMixinFromHTTPRules(true).
		WithMixinInServiceConfigAPIs(true)

	for _, test := range []struct {
		name   string
		mixins []*api.Method
		hasLRO bool
		want   []mixinStubInfo
	}{
		{
			name:   "all three mixins without LRO puts operations first",
			mixins: []*api.Method{locMixin, iamMixin, opsMixin},
			hasLRO: false,
			want: []mixinStubInfo{
				{StubName: "operations_stub", StubFQN: "google::longrunning::Operations"},
				{StubName: "iampolicy_stub", StubFQN: "google::iam::v1::IAMPolicy"},
				{StubName: "locations_stub", StubFQN: "google::cloud::location::Locations"},
			},
		},
		{
			name:   "all three mixins with LRO puts operations last",
			mixins: []*api.Method{locMixin, iamMixin, opsMixin},
			hasLRO: true,
			want: []mixinStubInfo{
				{StubName: "iampolicy_stub", StubFQN: "google::iam::v1::IAMPolicy"},
				{StubName: "locations_stub", StubFQN: "google::cloud::location::Locations"},
				{StubName: "operations_stub", StubFQN: "google::longrunning::Operations", IsLROOperations: true},
			},
		},
		{
			name:   "no mixins with LRO still appends operations_stub",
			mixins: nil,
			hasLRO: true,
			want: []mixinStubInfo{
				{StubName: "operations_stub", StubFQN: "google::longrunning::Operations", IsLROOperations: true},
			},
		},
		{
			name:   "iam and locations only without LRO",
			mixins: []*api.Method{locMixin, iamMixin},
			hasLRO: false,
			want: []mixinStubInfo{
				{StubName: "iampolicy_stub", StubFQN: "google::iam::v1::IAMPolicy"},
				{StubName: "locations_stub", StubFQN: "google::cloud::location::Locations"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := orderedMixinStubs(test.mixins, test.hasLRO)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDetectIAMOptimisticConcurrency(t *testing.T) {
	getReq := api.NewTestMessage("GetIamPolicyRequest").WithPackage("google.iam.v1")
	setReq := api.NewTestMessage("SetIamPolicyRequest").WithPackage("google.iam.v1")
	policy := api.NewTestMessage("Policy").WithPackage("google.iam.v1")

	getIAM := api.NewTestMethod("GetIamPolicy").
		WithInput(getReq).WithOutput(policy).
		WithRawMethodSignatures("resource")
	setIAM := api.NewTestMethod("SetIamPolicy").
		WithInput(setReq).WithOutput(policy).
		WithRawMethodSignatures("resource,policy")
	setIAMSpaced := api.NewTestMethod("SetIamPolicy").
		WithInput(setReq).WithOutput(policy).
		WithRawMethodSignatures(" resource , policy ")
	setIAMWrongSig := api.NewTestMethod("SetIamPolicy").
		WithInput(setReq).WithOutput(policy).
		WithRawMethodSignatures("resource")

	for _, test := range []struct {
		name    string
		methods []*api.Method
		wantOK  bool
		wantGet string
		wantSet string
	}{
		{
			name:    "matching GetIamPolicy and SetIamPolicy signatures detected",
			methods: []*api.Method{getIAM, setIAM},
			wantOK:  true,
			wantGet: "GetIamPolicy",
			wantSet: "SetIamPolicy",
		},
		{
			name:    "whitespace around comma in resource, policy signature still matches",
			methods: []*api.Method{getIAM, setIAMSpaced},
			wantOK:  true,
			wantGet: "GetIamPolicy",
			wantSet: "SetIamPolicy",
		},
		{
			name:    "missing resource,policy signature returns nil",
			methods: []*api.Method{getIAM, setIAMWrongSig},
			wantOK:  false,
		},
		{
			name:    "only GetIamPolicy returns nil",
			methods: []*api.Method{getIAM},
			wantOK:  false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := detectIAMOptimisticConcurrency(test.methods)
			if !test.wantOK {
				if got != nil {
					t.Errorf("expected nil, got %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil iamConcurrencyInfo")
			}
			if diff := cmp.Diff(test.wantGet, got.GetMethod.Name()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(test.wantSet, got.SetMethod.Name()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
