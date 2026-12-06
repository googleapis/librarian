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

	"github.com/googleapis/librarian/internal/config"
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

type iamConcurrencyAnnotation struct {
	GetMethodName     string
	SetMethodName     string
	GetRequestCppType string
	SetRequestCppType string
	ResponseCppType   string
}

type lroOperationField struct {
	Name        string
	IsOperation bool
}

type longrunningServiceAnnotation struct {
	IsGRPC                     bool
	IsHTTP                     bool
	IncludeHeader              string
	ResponseCppType            string
	GetOperationRequestType    string
	CancelOperationRequestType string
	OperationFields            []lroOperationField
	GetOperationPath           restPathContext
	CancelOperationPath        restPathContext
	DocumentationURL           string
}

type bespokeMethodAnnotation struct {
	ConnectionClassName string
	Name                string
	ReturnType          string
	HeaderParams        string
	CcParams            string
	ClientHeaderParams  string
	ClientCcParams      string
	CommentLines        []string
	HasComment          bool
	ReturnIsFuture      bool
}

type serviceAnnotations struct {
	Model                            *modelAnnotations
	Name                             string
	OriginalName                     string
	FilePrefix                       string
	Omitted                          bool
	Deprecated                       bool
	IsDiscovery                      bool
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
	RestConnectionImplClassName      string
	RestStubClassName                string
	RestLoggingClassName             string
	RestMetadataClassName            string
	MergeOptionsFn                   string
	PreserveProtoFieldNamesInJSON    bool
	LongrunningService               *longrunningServiceAnnotation
	ClassComments                    classComments
	HasClassCommentReferences        bool
	IAMConcurrency                   *iamConcurrencyAnnotation
	HasBespokeMethods                bool
	GrpcServiceName                  string
	GrpcStubFQN                      string
	APIVersion                       string
	HasAPIVersion                    bool
	HasExperimentalOperationContext  bool
	ServiceEndpoint                  string
	ServiceEndpointEnvVar            string
	ServiceAuthorityEnvVar           string
	EmulatorEndpointEnvVar           string
	HasLocationEndpointParam         bool
	IsLocationDependent              bool
	IsLocationDependentCompat        bool
	IsLocationOptionallyDependent    bool
	HasLocationCompatOrOptional      bool
	IsExperimental                   bool
	OmitStreamingUpdater             bool
	GenerateGrpcTransport            bool
	DisableOpenTelemetryTracing      bool
	HasRetryableStatusCodes          bool
	RetryableStatusCodes             []string
	HasLongrunningMethod             bool
	HasGRPCLongrunningMethod         bool
	HasRequestID                     bool
	HasStreamingMethod               bool
	NonLROMixinStubs                 []mixinStubInfo
	Methods                          []*api.Method
	AsyncMethods                     []*api.Method
	BespokeMethods                   []bespokeMethodAnnotation
	serviceIncludes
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
	if c.isOmittedService(s) {
		s.SetAnnotations(&serviceAnnotations{Omitted: true})
		return nil
	}
	effectiveName := c.effectiveServiceName(s.Name())
	if !isValidCppIdentifier(effectiveName) {
		return fmt.Errorf("%w: %q", ErrInvalidServiceName, effectiveName)
	}
	svcRetryCodes := retryableStatusCodesForService(c.RetryableStatusCodes, effectiveName)
	if !c.OmitConnection && !c.OmitRetryTraits && len(svcRetryCodes) == 0 {
		return fmt.Errorf("%w: service %q", ErrMissingRetryableStatusCodes, effectiveName)
	}
	prefix := serviceNameToFilePath(effectiveName, c.Acronyms...)
	namespaces := buildNamespaces(c.ProductPath, c.NamespaceRoot)
	protoFile := s.SourceFile()
	if protoFile == "" {
		protoFile = mAnn.ProtoFileName
	}

	endpointEnvVar := c.ServiceEndpointEnvVar
	if endpointEnvVar == "" {
		endpointEnvVar = "GOOGLE_CLOUD_CPP_" + strings.ToUpper(camelCaseToSnakeCase(s.Name(), c.Acronyms...)) + "_ENDPOINT"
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
	allActiveMethods := uniqueActiveMethods(methods, asyncMethods)
	hasLongrunning := slices.ContainsFunc(methods, isLongrunningOperation)
	hasGRPCLongrunning := slices.ContainsFunc(methods, isGRPCLongrunningOperation)
	hasPaginated := slices.ContainsFunc(methods, func(m *api.Method) bool {
		return isPaginated(m, c.PaginationOverrides)
	})
	hasRequestID := slices.ContainsFunc(allActiveMethods, func(m *api.Method) bool {
		return requestIDFieldName(m) != ""
	})
	hasAsync := len(asyncMethods) > 0 || hasLongrunning
	hasStreamingRead := slices.ContainsFunc(methods, isStreamingRead)
	hasStreamingWrite := slices.ContainsFunc(methods, isStreamingWrite)
	hasBidirStreaming := slices.ContainsFunc(methods, isBidirStreaming)
	hasStreaming := hasStreamingRead || hasStreamingWrite || hasBidirStreaming
	hasAsyncStreamingRead := slices.ContainsFunc(asyncMethods, isStreamingRead)
	hasAsyncStreamingWrite := slices.ContainsFunc(asyncMethods, isStreamingWrite)
	hasExplicitRouting := slices.ContainsFunc(methods, func(m *api.Method) bool {
		return len(m.RawRoutingParameters()) > 0
	})

	var nonLROMixinStubs []mixinStubInfo
	for _, stub := range orderedMixinStubs(mixinMethods, hasLongrunning) {
		if !stub.IsLROOperations {
			nonLROMixinStubs = append(nonLROMixinStubs, stub)
		}
	}

	lroSvcInfo, err := analyzeLongrunningService(methods, model, c.HTTPOperationServices)
	if err != nil {
		return err
	}
	lroSvcAnn := buildLongrunningServiceAnnotation(lroSvcInfo)
	lroIncludeHeader := ""
	if lroSvcAnn != nil {
		lroIncludeHeader = lroSvcAnn.IncludeHeader
	}

	iamInfo := detectIAMOptimisticConcurrency(methods)
	var iamAnn *iamConcurrencyAnnotation
	if iamInfo != nil {
		iamAnn = &iamConcurrencyAnnotation{
			GetMethodName:     iamInfo.GetMethod.Name(),
			SetMethodName:     iamInfo.SetMethod.Name(),
			GetRequestCppType: protoNameToCppName(iamInfo.GetMethod.InputType().ID()),
			SetRequestCppType: protoNameToCppName(iamInfo.SetMethod.InputType().ID()),
			ResponseCppType:   protoNameToCppName(iamInfo.SetMethod.OutputType().ID()),
		}
	}
	hasIAM := iamAnn != nil

	mergeOptionsFn := c.MergeOptionsFn
	if mergeOptionsFn == "" {
		mergeOptionsFn = "internal::MergeOptions"
	}
	classComment := formatClassComments(
		s,
		effectiveName,
		c.ServiceNameToComment[effectiveName],
		c.ClassCommentSubstitutions,
		model,
	)
	bespokeMethods := buildBespokeMethods(effectiveName+"Connection", c.BespokeMethods)

	includes := buildServiceIncludes(serviceIncludeInput{
		codec:                  c,
		prefix:                 prefix,
		protoFile:              protoFile,
		methods:                methods,
		mixinMethods:           mixinMethods,
		asyncMethods:           asyncMethods,
		lroIncludeHeader:       lroIncludeHeader,
		hasLocationParam:       hasLocationParam,
		hasLongrunning:         hasLongrunning,
		hasGRPCLongrunning:     hasGRPCLongrunning,
		hasPaginated:           hasPaginated,
		hasRequestID:           hasRequestID,
		hasAsync:               hasAsync,
		hasStreamingRead:       hasStreamingRead,
		hasStreamingWrite:      hasStreamingWrite,
		hasBidirStreaming:      hasBidirStreaming,
		hasAsyncStreamingRead:  hasAsyncStreamingRead,
		hasAsyncStreamingWrite: hasAsyncStreamingWrite,
		hasExplicitRouting:     hasExplicitRouting,
		hasIAM:                 hasIAM,
	})

	guard := func(relPath string) string {
		return formatHeaderIncludeGuard(path.Join(c.ProductPath, relPath))
	}

	sAnn := &serviceAnnotations{
		Model:        mAnn,
		Name:         effectiveName,
		OriginalName: s.Name(),
		FilePrefix:   prefix,
		Deprecated:   s.Deprecated(),
		IsDiscovery:  c.ProtoFileSource == "discovery_document",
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
		RestConnectionImplClassName:      effectiveName + "RestConnectionImpl",
		RestStubClassName:                effectiveName + "RestStub",
		RestLoggingClassName:             effectiveName + "RestLogging",
		RestMetadataClassName:            effectiveName + "RestMetadata",
		MergeOptionsFn:                   mergeOptionsFn,
		PreserveProtoFieldNamesInJSON:    c.PreserveProtoFieldNamesInJSON,
		LongrunningService:               lroSvcAnn,
		ClassComments:                    classComment,
		HasClassCommentReferences:        len(classComment.References) > 0,
		IAMConcurrency:                   iamAnn,
		HasBespokeMethods:                len(bespokeMethods) > 0,
		GrpcServiceName:                  protoFullName(s.ID()),
		GrpcStubFQN:                      protoNameToCppName(s.ID()),
		APIVersion:                       s.APIVersion(),
		HasAPIVersion:                    s.APIVersion() != "",
		HasExperimentalOperationContext:  c.ExperimentalOperationContext,
		ServiceEndpoint:                  s.DefaultHost(),
		ServiceEndpointEnvVar:            endpointEnvVar,
		ServiceAuthorityEnvVar:           authorityEnvVar,
		EmulatorEndpointEnvVar:           c.EmulatorEndpointEnvVar,
		HasLocationEndpointParam:         hasLocationParam,
		IsLocationDependent:              isLocationDep,
		IsLocationDependentCompat:        isLocationDepCompat,
		IsLocationOptionallyDependent:    isLocationOptDep,
		HasLocationCompatOrOptional:      isLocationDepCompat || isLocationOptDep,
		IsExperimental:                   c.Experimental,
		OmitStreamingUpdater:             c.OmitStreamingUpdater,
		GenerateGrpcTransport:            c.GenerateGrpcTransport,
		DisableOpenTelemetryTracing:      c.DisableOpenTelemetryTracing,
		HasRetryableStatusCodes:          len(svcRetryCodes) > 0,
		RetryableStatusCodes:             svcRetryCodes,
		HasLongrunningMethod:             hasLongrunning,
		HasGRPCLongrunningMethod:         hasGRPCLongrunning,
		HasRequestID:                     hasRequestID,
		HasStreamingMethod:               hasStreaming,
		NonLROMixinStubs:                 nonLROMixinStubs,
		Methods:                          methods,
		AsyncMethods:                     asyncMethods,
		BespokeMethods:                   bespokeMethods,
		serviceIncludes:                  includes,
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
	usesDeprecatedSigField := false
	for _, m := range allActiveMethods {
		if err := c.annotateMethod(model, s, m, sAnn, iamInfo); err != nil {
			return err
		}
		if mAnn, ok := m.Codec().(*methodAnnotations); ok && mAnn.UsesDeprecatedSignatureField {
			usesDeprecatedSigField = true
		}
	}
	sAnn.ClientCcIncludes = buildClientCcIncludes(
		usesDeprecatedSigField,
		path.Join(c.ProductPath, prefix+"_client.h"),
		c.MergeOptionsHeader,
		hasIAM,
		path.Join(c.ProductPath, prefix+"_options.h"),
	)
	return nil
}

func buildLongrunningServiceAnnotation(info *longrunningServiceInfo) *longrunningServiceAnnotation {
	if info == nil {
		return nil
	}
	var opFields []lroOperationField
	for _, name := range info.OperationFieldNames {
		opFields = append(opFields, lroOperationField{
			Name:        name,
			IsOperation: name == "operation",
		})
	}
	return &longrunningServiceAnnotation{
		IsGRPC:                     info.IsGRPC,
		IsHTTP:                     info.IsHTTP,
		IncludeHeader:              info.IncludeHeader,
		ResponseCppType:            info.ResponseCppType,
		GetOperationRequestType:    info.GetOperationRequestType,
		CancelOperationRequestType: info.CancelOperationRequestType,
		OperationFields:            opFields,
		GetOperationPath:           buildLROPathContext(info.GetOperationPathPieces, info.GetOperationVerb),
		CancelOperationPath:        buildLROPathContext(info.CancelOperationPathPieces, info.CancelOperationVerb),
		DocumentationURL:           info.DocumentationURL,
	}
}

func buildLROPathContext(pieces []longrunningPathPiece, verb string) restPathContext {
	out := make([]restPathPieceAnnotation, len(pieces))
	for i, p := range pieces {
		ann := restPathPieceAnnotation{
			IsFirst: i == 0,
		}
		switch p.Kind {
		case lroPathLiteral:
			ann.IsLiteral = true
			ann.Literal = p.Value
		case lroPathAPIVersion:
			ann.IsAPIVersion = true
			ann.Literal = p.Value
		case lroPathRequestField:
			ann.AccessorChain = []string{p.Value}
		case lroPathMultiSegmentRequestField:
			ann.IsMultiSegment = true
			ann.AccessorChain = []string{p.Value}
		}
		out[i] = ann
	}
	return restPathContext{
		Pieces:  out,
		Verb:    verb,
		HasVerb: verb != "",
		IsAsync: true,
	}
}

func buildBespokeMethods(connectionClassName string, raw []*config.CppBespokeMethod) []bespokeMethodAnnotation {
	if len(raw) == 0 {
		return nil
	}
	out := make([]bespokeMethodAnnotation, 0, len(raw))
	for _, m := range raw {
		if m == nil {
			continue
		}
		var commentLines []string
		if m.Comment != "" {
			commentLines = strings.Split(strings.TrimSuffix(m.Comment, "\n"), "\n")
		}
		out = append(out, bespokeMethodAnnotation{
			ConnectionClassName: connectionClassName,
			Name:                m.Name,
			ReturnType:          m.ReturnType,
			HeaderParams:        strings.ReplaceAll(m.Parameters, ", Options opts = {}", ""),
			CcParams:            strings.ReplaceAll(m.Parameters, " request, Options opts = {}", ""),
			ClientHeaderParams:  m.Parameters,
			ClientCcParams:      strings.ReplaceAll(m.Parameters, " = {}", ""),
			CommentLines:        commentLines,
			HasComment:          len(commentLines) > 0,
			ReturnIsFuture:      strings.Contains(m.ReturnType, "future"),
		})
	}
	return out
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

func uniqueActiveMethods(methods, asyncMethods []*api.Method) []*api.Method {
	out := make([]*api.Method, 0, len(methods)+len(asyncMethods))
	seen := make(map[*api.Method]bool, len(methods)+len(asyncMethods))
	for _, m := range methods {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	for _, m := range asyncMethods {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}
