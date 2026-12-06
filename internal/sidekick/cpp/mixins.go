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
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

const (
	mixinLocationsService  = "google.cloud.location.Locations"
	mixinIAMPolicyService  = "google.iam.v1.IAMPolicy"
	mixinOperationsService = "google.longrunning.Operations"
)

type mixinServiceSpec struct {
	protoPath string
	stubName  string
}

var knownMixinServices = map[string]mixinServiceSpec{
	mixinLocationsService: {
		protoPath: "google/cloud/location/locations.proto",
		stubName:  "locations_stub",
	},
	mixinIAMPolicyService: {
		protoPath: "google/iam/v1/iam_policy.proto",
		stubName:  "iampolicy_stub",
	},
	mixinOperationsService: {
		protoPath: "google/longrunning/operations.proto",
		stubName:  "operations_stub",
	},
}

type mixinStubInfo struct {
	StubName        string
	StubFQN         string
	IsLROOperations bool
}

type iamConcurrencyInfo struct {
	GetMethod *api.Method
	SetMethod *api.Method
}

func mixinStubInfoFromService(fullName string, spec mixinServiceSpec, isLRO bool) mixinStubInfo {
	return mixinStubInfo{
		StubName:        spec.stubName,
		StubFQN:         protoNameToCppName(fullName),
		IsLROOperations: isLRO,
	}
}

func isMixinMethod(svc *api.Service, method *api.Method) bool {
	if svc == nil || method == nil || !method.MixinFromHTTPRules() || !method.MixinInServiceConfigAPIs() {
		return false
	}
	srcID := method.SourceServiceID()
	if srcID == "" || srcID == svc.ID() {
		return false
	}
	_, ok := knownMixinServices[protoFullName(srcID)]
	return ok
}

func mixinStubForMethod(svc *api.Service, method *api.Method) (mixinStubInfo, bool) {
	if !isMixinMethod(svc, method) {
		return mixinStubInfo{}, false
	}
	fullName := protoFullName(method.SourceServiceID())
	spec := knownMixinServices[fullName]
	return mixinStubInfoFromService(fullName, spec, false), true
}

func activeServiceMethods(svc *api.Service, omittedRPCs []string) ([]*api.Method, []*api.Method) {
	if svc == nil {
		return nil, nil
	}
	var native []*api.Method
	var mixins []*api.Method
	for _, m := range svc.Methods() {
		if m.SourceServiceID() != "" && m.SourceServiceID() != svc.ID() {
			if isMixinMethod(svc, m) {
				mixins = append(mixins, m)
			}
			continue
		}
		if isOmittedRPC(omittedRPCs, svc.Name(), m.Name()) {
			continue
		}
		native = append(native, m)
	}
	return native, mixins
}

func orderedMixinStubs(mixinMethods []*api.Method, hasLongrunningMethod bool) []mixinStubInfo {
	present := make(map[string]bool)
	for _, m := range mixinMethods {
		if m == nil {
			continue
		}
		fullName := protoFullName(m.SourceServiceID())
		if _, ok := knownMixinServices[fullName]; ok {
			present[fullName] = true
		}
	}
	// Deterministic stub ordering matching google-cloud-cpp stub_generator.cc
	// and stub_factory_generator.cc:
	//   1. operations_stub (only when Operations mixin enabled and no LRO)
	//   2. iampolicy_stub (when IAMPolicy mixin enabled)
	//   3. locations_stub (when Locations mixin enabled)
	//   4. operations_stub (last when service has any LRO method)
	var stubs []mixinStubInfo
	if present[mixinOperationsService] && !hasLongrunningMethod {
		stubs = append(stubs, mixinStubInfoFromService(mixinOperationsService, knownMixinServices[mixinOperationsService], false))
	}
	if present[mixinIAMPolicyService] {
		stubs = append(stubs, mixinStubInfoFromService(mixinIAMPolicyService, knownMixinServices[mixinIAMPolicyService], false))
	}
	if present[mixinLocationsService] {
		stubs = append(stubs, mixinStubInfoFromService(mixinLocationsService, knownMixinServices[mixinLocationsService], false))
	}
	if hasLongrunningMethod {
		stubs = append(stubs, mixinStubInfoFromService(mixinOperationsService, knownMixinServices[mixinOperationsService], true))
	}
	return stubs
}

func mixinHeaderPaths(mixinMethods []*api.Method, grpc bool) []string {
	seen := make(map[string]bool)
	var headers []string
	for _, m := range mixinMethods {
		if m == nil {
			continue
		}
		spec, ok := knownMixinServices[protoFullName(m.SourceServiceID())]
		if !ok {
			continue
		}
		protoPath := m.SourceFile()
		if protoPath == "" {
			protoPath = spec.protoPath
		}
		hdr := protoFileToHeaderPath(protoPath, grpc)
		if !seen[hdr] {
			seen[hdr] = true
			headers = append(headers, hdr)
		}
	}
	slices.Sort(headers)
	return headers
}

func detectIAMOptimisticConcurrency(methods []*api.Method) *iamConcurrencyInfo {
	var getMethod, setMethod *api.Method
	for _, m := range methods {
		if m == nil || m.InputType() == nil || m.OutputType() == nil {
			continue
		}
		if protoFullName(m.OutputType().ID()) != "google.iam.v1.Policy" {
			continue
		}
		inName := protoFullName(m.InputType().ID())
		for _, sig := range m.RawMethodSignatures() {
			norm := normalizeMethodSignature(sig)
			if inName == "google.iam.v1.GetIamPolicyRequest" && norm == "resource" {
				getMethod = m
			}
			if inName == "google.iam.v1.SetIamPolicyRequest" && norm == "resource,policy" {
				setMethod = m
			}
		}
	}
	if getMethod == nil || setMethod == nil {
		return nil
	}
	return &iamConcurrencyInfo{
		GetMethod: getMethod,
		SetMethod: setMethod,
	}
}

func normalizeMethodSignature(sig string) string {
	var parts []string
	for part := range strings.SplitSeq(sig, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, ",")
}
