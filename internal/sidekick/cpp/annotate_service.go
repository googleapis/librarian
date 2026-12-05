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
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

const (
	endpointLocationIndependent         = "LOCATION_INDEPENDENT"
	endpointLocationDependent           = "LOCATION_DEPENDENT"
	endpointLocationDependentCompat     = "LOCATION_DEPENDENT_COMPAT"
	endpointLocationOptionallyDependent = "LOCATION_OPTIONALLY_DEPENDENT"
)

type licenseAnnotations struct {
	CopyrightYear string
	BoilerPlate   []string
	ProtoFileName string
}

type includeSet struct {
	Local  []string
	System []string
}

type serviceAnnotations struct {
	Model                            *modelAnnotations
	Name                             string
	OriginalName                     string
	FilePrefix                       string
	Omitted                          bool
	Namespaces                       cppNamespaces
	License                          *licenseAnnotations
	SourcesLicense                   *licenseAnnotations
	RetryPolicyName                  string
	LimitedTimeRetryPolicyName       string
	LimitedErrorCountRetryPolicyName string
	RetryTraitsName                  string
	IdempotencyClassName             string
	ConnectionClassName              string
	ClientClassName                  string
	MockConnectionClassName          string
	TracingConnectionClassName       string
	StubClassName                    string
	AuthClassName                    string
	LoggingClassName                 string
	MetadataClassName                string
	TracingStubClassName             string
	RoundRobinClassName              string
	ConnectionHeaderPath             string
	IdempotencyPolicyHeaderPath      string
	OptionDefaultsHeaderPath         string
	OptionsHeaderPath                string
	RetryTraitsHeaderPath            string
	ProtoHeaderPath                  string
	ProtoGrpcHeaderPath              string
	ServiceEndpoint                  string
	ServiceEndpointEnvVar            string
	ServiceAuthorityEnvVar           string
	EmulatorEndpointEnvVar           string
	HasLocationEndpointParam         bool
	IsLocationDependent              bool
	IsLocationDependentCompat        bool
	IsLocationOptionallyDependent    bool
	DisableOpenTelemetryTracing      bool
	RetryableStatusCodes             []string
	HasLongrunningMethod             bool
	Methods                          []*api.Method
	MixinMethods                     []*api.Method
	AsyncMethods                     []*api.Method
	OptionsIncludes                  includeSet
	OptionDefaultsHeaderIncludes     includeSet
	OptionDefaultsCcIncludes         includeSet
	RetryTraitsIncludes              includeSet
	IdempotencyPolicyHeaderIncludes  includeSet
	IdempotencyPolicyCcIncludes      includeSet
	ClientHeaderGuard                string
	ConnectionHeaderGuard            string
	IdempotencyPolicyHeaderGuard     string
	MockConnectionHeaderGuard        string
	OptionDefaultsHeaderGuard        string
	OptionsHeaderGuard               string
	RetryTraitsHeaderGuard           string
	TracingConnectionHeaderGuard     string
	ConnectionImplHeaderGuard        string
	StubFactoryHeaderGuard           string
	AuthDecoratorHeaderGuard         string
	LoggingDecoratorHeaderGuard      string
	MetadataDecoratorHeaderGuard     string
	StubHeaderGuard                  string
	TracingStubHeaderGuard           string
	RoundRobinDecoratorHeaderGuard   string
	RestConnectionHeaderGuard        string
	RestConnectionImplHeaderGuard    string
	RestLoggingDecoratorHeaderGuard  string
	RestMetadataDecoratorHeaderGuard string
	RestStubFactoryHeaderGuard       string
	RestStubHeaderGuard              string
}

func (c *codec) annotateService(model *api.API, s *api.Service, mAnn *modelAnnotations) error {
	effectiveName := c.effectiveServiceName(s.Name())
	prefix := serviceNameToFilePath(effectiveName)
	namespaces := buildNamespaces(c.ProductPath)
	protoFile := s.SourceFile()
	if protoFile == "" {
		protoFile = mAnn.ProtoFileName
	}

	endpointEnvVar := c.ServiceEndpointEnvVar
	if endpointEnvVar == "" {
		endpointEnvVar = "GOOGLE_CLOUD_CPP_" + strings.ToUpper(camelCaseToSnakeCase(s.Name())) + "_ENDPOINT"
	}
	authorityPrefix, ok := strings.CutSuffix(endpointEnvVar, "_ENDPOINT")
	if !ok {
		return fmt.Errorf("%w: %q", ErrInvalidEndpointEnvVar, endpointEnvVar)
	}
	authorityEnvVar := authorityPrefix + "_AUTHORITY"

	locationStyle := c.EndpointLocationStyle
	if locationStyle == "" {
		locationStyle = endpointLocationIndependent
	}
	isLocationDep := locationStyle == endpointLocationDependent
	isLocationDepCompat := locationStyle == endpointLocationDependentCompat
	isLocationOptDep := locationStyle == endpointLocationOptionallyDependent
	hasLocationParam := isLocationDep || isLocationDepCompat || isLocationOptDep

	nativeMethods, mixinMethods := activeServiceMethods(s, c.OmittedRPCs)
	methods := slices.Concat(nativeMethods, mixinMethods)
	asyncMethods := activeAsyncMethods(s, c.GenAsyncRPCs)
	hasLongrunning := slices.ContainsFunc(methods, isLongrunningOperation)

	fullPath := func(relPath string) string {
		return path.Join(c.ProductPath, relPath)
	}
	guard := func(relPath string) string {
		return formatHeaderIncludeGuard(fullPath(relPath))
	}

	connectionHeaderPath := fullPath(prefix + "_connection.h")
	idempotencyHeaderPath := fullPath(prefix + "_connection_idempotency_policy.h")
	optionDefaultsHeaderPath := fullPath(path.Join("internal", prefix+"_option_defaults.h"))
	optionsHeaderPath := fullPath(prefix + "_options.h")
	retryTraitsHeaderPath := fullPath(path.Join("internal", prefix+"_retry_traits.h"))
	protoHeaderPath := protoFileToHeaderPath(protoFile, false)
	protoGrpcHeaderPath := protoFileToHeaderPath(protoFile, true)

	optionDefaultsHeaderSys := []string(nil)
	if hasLocationParam {
		optionDefaultsHeaderSys = []string{"string"}
	}

	optionDefaultsCcGroups := [][]string{{
		connectionHeaderPath,
		optionsHeaderPath,
		"google/cloud/internal/populate_common_options.h",
		"google/cloud/internal/populate_grpc_options.h",
	}}
	if hasLocationParam {
		optionDefaultsCcGroups = append(optionDefaultsCcGroups, []string{"absl/strings/str_cat.h"})
	}
	if c.DisableOpenTelemetryTracing {
		optionDefaultsCcGroups = append(optionDefaultsCcGroups, []string{"google/cloud/opentelemetry_options.h"})
	}

	pbIncludeByTransport := protoHeaderPath
	if c.GenerateGrpcTransport {
		pbIncludeByTransport = protoGrpcHeaderPath
	}
	idempotencyProtoHeaders := append(mixinHeaderPaths(mixinMethods, c.GenerateGrpcTransport), pbIncludeByTransport)

	sAnn := &serviceAnnotations{
		Model:        mAnn,
		Name:         effectiveName,
		OriginalName: s.Name(),
		FilePrefix:   prefix,
		Omitted:      c.isOmittedService(s),
		Namespaces:   namespaces,
		License: &licenseAnnotations{
			CopyrightYear: mAnn.CopyrightYear,
			BoilerPlate:   mAnn.BoilerPlate,
			ProtoFileName: protoFile,
		},
		SourcesLicense: &licenseAnnotations{
			CopyrightYear: mAnn.SourcesCopyrightYear,
			BoilerPlate:   mAnn.BoilerPlate,
			ProtoFileName: protoFile,
		},
		RetryPolicyName:                  effectiveName + "RetryPolicy",
		LimitedTimeRetryPolicyName:       effectiveName + "LimitedTimeRetryPolicy",
		LimitedErrorCountRetryPolicyName: effectiveName + "LimitedErrorCountRetryPolicy",
		RetryTraitsName:                  effectiveName + "RetryTraits",
		IdempotencyClassName:             effectiveName + "ConnectionIdempotencyPolicy",
		ConnectionClassName:              effectiveName + "Connection",
		ClientClassName:                  effectiveName + "Client",
		MockConnectionClassName:          "Mock" + effectiveName + "Connection",
		TracingConnectionClassName:       effectiveName + "TracingConnection",
		StubClassName:                    effectiveName + "Stub",
		AuthClassName:                    effectiveName + "Auth",
		LoggingClassName:                 effectiveName + "Logging",
		MetadataClassName:                effectiveName + "Metadata",
		TracingStubClassName:             effectiveName + "TracingStub",
		RoundRobinClassName:              effectiveName + "RoundRobin",
		ConnectionHeaderPath:             connectionHeaderPath,
		IdempotencyPolicyHeaderPath:      idempotencyHeaderPath,
		OptionDefaultsHeaderPath:         optionDefaultsHeaderPath,
		OptionsHeaderPath:                optionsHeaderPath,
		RetryTraitsHeaderPath:            retryTraitsHeaderPath,
		ProtoHeaderPath:                  protoHeaderPath,
		ProtoGrpcHeaderPath:              protoGrpcHeaderPath,
		ServiceEndpoint:                  s.DefaultHost(),
		ServiceEndpointEnvVar:            endpointEnvVar,
		ServiceAuthorityEnvVar:           authorityEnvVar,
		EmulatorEndpointEnvVar:           c.EmulatorEndpointEnvVar,
		HasLocationEndpointParam:         hasLocationParam,
		IsLocationDependent:              isLocationDep,
		IsLocationDependentCompat:        isLocationDepCompat,
		IsLocationOptionallyDependent:    isLocationOptDep,
		DisableOpenTelemetryTracing:      c.DisableOpenTelemetryTracing,
		RetryableStatusCodes:             retryableStatusCodesForService(c.RetryableStatusCodes, effectiveName),
		HasLongrunningMethod:             hasLongrunning,
		Methods:                          methods,
		MixinMethods:                     mixinMethods,
		AsyncMethods:                     asyncMethods,
		OptionsIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				connectionHeaderPath,
				idempotencyHeaderPath,
				"google/cloud/backoff_policy.h",
				"google/cloud/options.h",
				"google/cloud/version.h",
			}),
			System: []string{"memory"},
		},
		OptionDefaultsHeaderIncludes: includeSet{
			Local:  sortedHeaderIncludes([]string{"google/cloud/options.h", "google/cloud/version.h"}),
			System: optionDefaultsHeaderSys,
		},
		OptionDefaultsCcIncludes: includeSet{
			Local:  sortedCcIncludes(optionDefaultsHeaderPath, optionDefaultsCcGroups...),
			System: sortedHeaderIncludes([]string{"memory", "utility"}),
		},
		RetryTraitsIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{"google/cloud/status.h", "google/cloud/version.h"}),
		},
		IdempotencyPolicyHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{"google/cloud/idempotency.h", "google/cloud/version.h"},
				idempotencyProtoHeaders,
			),
			System: []string{"memory"},
		},
		IdempotencyPolicyCcIncludes: includeSet{
			Local:  sortedCcIncludes(idempotencyHeaderPath),
			System: []string{"memory"},
		},
		ClientHeaderGuard:                guard(prefix + "_client.h"),
		ConnectionHeaderGuard:            guard(prefix + "_connection.h"),
		IdempotencyPolicyHeaderGuard:     guard(prefix + "_connection_idempotency_policy.h"),
		MockConnectionHeaderGuard:        guard(path.Join("mocks", "mock_"+prefix+"_connection.h")),
		OptionDefaultsHeaderGuard:        guard(path.Join("internal", prefix+"_option_defaults.h")),
		OptionsHeaderGuard:               guard(prefix + "_options.h"),
		RetryTraitsHeaderGuard:           guard(path.Join("internal", prefix+"_retry_traits.h")),
		TracingConnectionHeaderGuard:     guard(path.Join("internal", prefix+"_tracing_connection.h")),
		ConnectionImplHeaderGuard:        guard(path.Join("internal", prefix+"_connection_impl.h")),
		StubFactoryHeaderGuard:           guard(path.Join("internal", prefix+"_stub_factory.h")),
		AuthDecoratorHeaderGuard:         guard(path.Join("internal", prefix+"_auth_decorator.h")),
		LoggingDecoratorHeaderGuard:      guard(path.Join("internal", prefix+"_logging_decorator.h")),
		MetadataDecoratorHeaderGuard:     guard(path.Join("internal", prefix+"_metadata_decorator.h")),
		StubHeaderGuard:                  guard(path.Join("internal", prefix+"_stub.h")),
		TracingStubHeaderGuard:           guard(path.Join("internal", prefix+"_tracing_stub.h")),
		RoundRobinDecoratorHeaderGuard:   guard(path.Join("internal", prefix+"_round_robin_decorator.h")),
		RestConnectionHeaderGuard:        guard(prefix + "_rest_connection.h"),
		RestConnectionImplHeaderGuard:    guard(path.Join("internal", prefix+"_rest_connection_impl.h")),
		RestLoggingDecoratorHeaderGuard:  guard(path.Join("internal", prefix+"_rest_logging_decorator.h")),
		RestMetadataDecoratorHeaderGuard: guard(path.Join("internal", prefix+"_rest_metadata_decorator.h")),
		RestStubFactoryHeaderGuard:       guard(path.Join("internal", prefix+"_rest_stub_factory.h")),
		RestStubHeaderGuard:              guard(path.Join("internal", prefix+"_rest_stub.h")),
	}
	s.SetAnnotations(sAnn)
	for _, m := range s.Methods() {
		if err := c.annotateMethod(model, m, sAnn); err != nil {
			return err
		}
	}
	return nil
}

func (c *codec) effectiveServiceName(name string) string {
	if mapped, ok := c.ServiceNameMapping[name]; ok && mapped != "" {
		return mapped
	}
	return name
}

func (c *codec) isOmittedService(s *api.Service) bool {
	if c.OmittedServices[s.Name()] {
		return true
	}
	return c.OmittedServices[strings.TrimPrefix(s.ID(), ".")]
}

func activeAsyncMethods(svc *api.Service, genAsyncRPCs []string) []*api.Method {
	if svc == nil || len(genAsyncRPCs) == 0 {
		return nil
	}
	var out []*api.Method
	for _, m := range svc.Methods() {
		if m.SourceServiceID() != "" && m.SourceServiceID() != svc.ID() {
			continue
		}
		if isOmittedRPC(genAsyncRPCs, svc.Name(), m.Name()) {
			out = append(out, m)
		}
	}
	return out
}

// sortedHeaderIncludes sorts each include group independently (removing empty
// entries) and concatenates them in group order, matching C++'s separate
// HeaderLocalIncludes / HeaderProtobufGenCodeIncludes calls.
func sortedHeaderIncludes(groups ...[]string) []string {
	var out []string
	for _, group := range groups {
		var cleaned []string
		for _, inc := range group {
			if inc != "" {
				cleaned = append(cleaned, inc)
			}
		}
		slices.Sort(cleaned)
		out = append(out, cleaned...)
	}
	return out
}

// sortedCcIncludes keeps first pinned at index 0 (matching C++'s
// CcLocalIncludes sorting from begin()+1) and sorts each remaining group
// independently in order.
func sortedCcIncludes(first string, groups ...[]string) []string {
	var out []string
	if first != "" {
		out = append(out, first)
	}
	return append(out, sortedHeaderIncludes(groups...)...)
}
