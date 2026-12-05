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

type includeSet struct {
	Local  []string
	System []string
}

type includeEntry struct {
	Path     string
	IsSystem bool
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
	ClangFormatOffSetFields    bool
	GetOperationPath           restPathContext
	CancelOperationPath        restPathContext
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
	ClientHeaderPath                 string
	ConnectionHeaderPath             string
	RestConnectionHeaderPath         string
	ConnectionImplHeaderPath         string
	RestConnectionImplHeaderPath     string
	TracingConnectionHeaderPath      string
	IdempotencyPolicyHeaderPath      string
	OptionDefaultsHeaderPath         string
	OptionsHeaderPath                string
	RetryTraitsHeaderPath            string
	StubHeaderPath                   string
	StubFactoryHeaderPath            string
	AuthHeaderPath                   string
	LoggingHeaderPath                string
	MetadataHeaderPath               string
	TracingStubHeaderPath            string
	RoundRobinHeaderPath             string
	RestStubHeaderPath               string
	RestStubFactoryHeaderPath        string
	RestLoggingHeaderPath            string
	RestMetadataHeaderPath           string
	ProtoHeaderPath                  string
	ProtoGrpcHeaderPath              string
	MergeOptionsFn                   string
	PreserveProtoFieldNamesInJSON    bool
	LongrunningService               *longrunningServiceAnnotation
	ClassComments                    classComments
	HasClassCommentReferences        bool
	IAMConcurrency                   *iamConcurrencyAnnotation
	HasIAMConcurrency                bool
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
	HasPaginatedMethod               bool
	HasRequestID                     bool
	HasAsyncMethod                   bool
	HasStreamingReadMethod           bool
	HasStreamingWriteMethod          bool
	HasBidirStreamingMethod          bool
	HasStreamingMethod               bool
	HasAsyncStreamingReadMethod      bool
	HasAsyncStreamingWriteMethod     bool
	HasExplicitRoutingMethod         bool
	NonLROMixinStubs                 []mixinStubInfo
	Methods                          []*api.Method
	MixinMethods                     []*api.Method
	AsyncMethods                     []*api.Method
	BespokeMethods                   []bespokeMethodAnnotation
	ClientHeaderIncludes             includeSet
	ClientCcIncludes                 []includeEntry
	SamplesIncludes                  includeSet
	SourcesIncludes                  []string
	OptionsIncludes                  includeSet
	OptionDefaultsHeaderIncludes     includeSet
	OptionDefaultsCcIncludes         includeSet
	RetryTraitsIncludes              includeSet
	IdempotencyPolicyHeaderIncludes  includeSet
	IdempotencyPolicyCcIncludes      includeSet
	ConnectionHeaderIncludes         includeSet
	ConnectionCcIncludes             includeSet
	ConnectionImplHeaderIncludes     includeSet
	ConnectionImplCcIncludes         includeSet
	TracingConnectionHeaderIncludes  includeSet
	TracingConnectionCcIncludes      includeSet
	MockConnectionHeaderIncludes     includeSet
	StubHeaderIncludes               includeSet
	StubCcIncludes                   includeSet
	StubFactoryHeaderIncludes        includeSet
	StubFactoryCcIncludes            includeSet
	AuthHeaderIncludes               includeSet
	AuthCcIncludes                   includeSet
	LoggingHeaderIncludes            includeSet
	LoggingCcIncludes                includeSet
	MetadataHeaderIncludes           includeSet
	MetadataCcIncludes               includeSet
	TracingStubHeaderIncludes        includeSet
	TracingStubCcIncludes            includeSet
	RoundRobinHeaderIncludes         includeSet
	RoundRobinCcIncludes             includeSet
	RestConnectionHeaderIncludes     includeSet
	RestConnectionCcIncludes         includeSet
	RestConnectionImplHeaderIncludes includeSet
	RestConnectionImplCcIncludes     includeSet
	RestLoggingHeaderIncludes        includeSet
	RestLoggingCcIncludes            includeSet
	RestMetadataHeaderIncludes       includeSet
	RestMetadataCcIncludes           includeSet
	RestStubFactoryHeaderIncludes    includeSet
	RestStubFactoryCcIncludes        includeSet
	RestStubHeaderIncludes           includeSet
	RestStubCcIncludes               includeSet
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
	hasGRPCLongrunning := slices.ContainsFunc(methods, isGRPCLongrunningOperation)
	hasPaginated := slices.ContainsFunc(methods, isPaginated)
	hasRequestID := slices.ContainsFunc(s.Methods(), func(m *api.Method) bool {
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

	fullPath := func(relPath string) string {
		return path.Join(c.ProductPath, relPath)
	}
	guard := func(relPath string) string {
		return formatHeaderIncludeGuard(fullPath(relPath))
	}

	clientHeaderPath := fullPath(prefix + "_client.h")
	connectionHeaderPath := fullPath(prefix + "_connection.h")
	restConnectionHeaderPath := fullPath(prefix + "_rest_connection.h")
	connectionImplHeaderPath := fullPath(path.Join("internal", prefix+"_connection_impl.h"))
	restConnectionImplHeaderPath := fullPath(path.Join("internal", prefix+"_rest_connection_impl.h"))
	tracingConnectionHeaderPath := fullPath(path.Join("internal", prefix+"_tracing_connection.h"))
	idempotencyHeaderPath := fullPath(prefix + "_connection_idempotency_policy.h")
	optionDefaultsHeaderPath := fullPath(path.Join("internal", prefix+"_option_defaults.h"))
	optionsHeaderPath := fullPath(prefix + "_options.h")
	retryTraitsHeaderPath := fullPath(path.Join("internal", prefix+"_retry_traits.h"))
	stubHeaderPath := fullPath(path.Join("internal", prefix+"_stub.h"))
	stubFactoryHeaderPath := fullPath(path.Join("internal", prefix+"_stub_factory.h"))
	authHeaderPath := fullPath(path.Join("internal", prefix+"_auth_decorator.h"))
	loggingHeaderPath := fullPath(path.Join("internal", prefix+"_logging_decorator.h"))
	metadataHeaderPath := fullPath(path.Join("internal", prefix+"_metadata_decorator.h"))
	tracingStubHeaderPath := fullPath(path.Join("internal", prefix+"_tracing_stub.h"))
	roundRobinHeaderPath := fullPath(path.Join("internal", prefix+"_round_robin_decorator.h"))
	restStubHeaderPath := fullPath(path.Join("internal", prefix+"_rest_stub.h"))
	restStubFactoryHeaderPath := fullPath(path.Join("internal", prefix+"_rest_stub_factory.h"))
	restLoggingHeaderPath := fullPath(path.Join("internal", prefix+"_rest_logging_decorator.h"))
	restMetadataHeaderPath := fullPath(path.Join("internal", prefix+"_rest_metadata_decorator.h"))
	protoHeaderPath := protoFileToHeaderPath(protoFile, false)
	protoGrpcHeaderPath := protoFileToHeaderPath(protoFile, true)

	lroSvcInfo, err := analyzeLongrunningService(methods)
	if err != nil {
		return err
	}
	lroSvcAnn := buildLongrunningServiceAnnotation(lroSvcInfo)
	lroIncludeHeader := ""
	if lroSvcAnn != nil {
		lroIncludeHeader = lroSvcAnn.IncludeHeader
	}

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

	additionalPbHeaders := make([]string, 0, len(c.AdditionalProtoFiles))
	for _, f := range c.AdditionalProtoFiles {
		if hdr := protoFileToHeaderPath(f, false); hdr != "" {
			additionalPbHeaders = append(additionalPbHeaders, hdr)
		}
	}
	mixinGrpcHeaders := mixinHeaderPaths(mixinMethods, true)
	stubProtoGroup := []string{protoGrpcHeaderPath}
	if hasLongrunning && !slices.Contains(mixinGrpcHeaders, "google/longrunning/operations.grpc.pb.h") {
		stubProtoGroup = append(stubProtoGroup, "google/longrunning/operations.grpc.pb.h")
	}
	var stubOpCtxGroup []string
	if c.ExperimentalOperationContext {
		stubOpCtxGroup = []string{fullPath("internal/operation_context.h")}
	}
	stubHeaderLocal := sortedHeaderIncludes(
		[]string{
			ifStr(hasBidirStreaming, "google/cloud/async_streaming_read_write_rpc.h"),
			ifStr(hasAsync || hasBidirStreaming, "google/cloud/completion_queue.h"),
			ifStr(hasAsync, "google/cloud/future.h"),
			ifStr(hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc.h"),
			ifStr(hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc.h"),
			ifStr(hasStreamingRead, "google/cloud/internal/streaming_read_rpc.h"),
			ifStr(hasStreamingWrite, "google/cloud/internal/streaming_write_rpc.h"),
			"google/cloud/options.h",
			"google/cloud/status_or.h",
			"google/cloud/version.h",
		},
		additionalPbHeaders,
		mixinGrpcHeaders,
		stubProtoGroup,
		stubOpCtxGroup,
	)

	stubCcLocal := sortedCcIncludes(stubHeaderPath, []string{
		ifStr(hasBidirStreaming, "google/cloud/internal/async_read_write_stream_impl.h"),
		ifStr(hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_impl.h"),
		ifStr(hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_impl.h"),
		ifStr(hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_impl.h"),
		"google/cloud/grpc_error_delegate.h",
		"google/cloud/status_or.h",
	})
	stubCcLocal = append(stubCcLocal, sortedCcIncludes(protoGrpcHeaderPath, []string{
		ifStr(hasLongrunning, "google/longrunning/operations.grpc.pb.h"),
	})...)

	stubFactoryProtoHeaders := mixinHeaderPathsLIFO(mixinMethods, true)
	stubFactoryProtoHeaders = append(stubFactoryProtoHeaders, protoGrpcHeaderPath)
	stubFactoryCcLocal := sortedCcIncludes(stubFactoryHeaderPath, []string{
		authHeaderPath,
		loggingHeaderPath,
		metadataHeaderPath,
		stubHeaderPath,
		tracingStubHeaderPath,
		"google/cloud/common_options.h",
		"google/cloud/grpc_options.h",
		"google/cloud/internal/algorithm.h",
		"google/cloud/internal/opentelemetry.h",
		"google/cloud/options.h",
		"google/cloud/log.h",
	})
	if len(stubFactoryProtoHeaders) > 0 {
		stubFactoryCcLocal = append(stubFactoryCcLocal, sortedCcIncludes(stubFactoryProtoHeaders[0], stubFactoryProtoHeaders[1:])...)
	}

	lroGrpcHeaderGroup := []string{ifStr(hasLongrunning, "google/longrunning/operations.grpc.pb.h")}
	connectionHeaderSys := []string{"memory"}
	if c.GenerateGrpcTransport && hasLocationParam {
		connectionHeaderSys = []string{"memory", "string"}
	}
	tracingStubHeaderSys := []string{"memory"}
	tracingStubCcSys := []string{"memory", "utility"}
	if c.ExperimentalOperationContext {
		tracingStubHeaderSys = []string{"functional", "memory"}
		tracingStubCcSys = []string{"functional", "memory", "utility"}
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

	clientConnHeader := restConnectionHeaderPath
	if c.GenerateGrpcTransport {
		clientConnHeader = connectionHeaderPath
	}
	clientHeaderIncludes := includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				clientConnHeader,
				ifStr(hasLongrunning, "google/cloud/no_await_tag.h"),
				ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
				"google/cloud/future.h",
				"google/cloud/options.h",
				"google/cloud/polling_policy.h",
				ifStr(hasIAM, "google/cloud/internal/make_status.h"),
				"google/cloud/status_or.h",
				"google/cloud/version.h",
			},
			[]string{ifStr(hasIAM, "google/cloud/iam_updater.h")},
			methodSignatureWKTIncludes(methods),
			[]string{ifStr(hasGRPCLongrunning, "google/longrunning/operations.grpc.pb.h")},
		),
		System: sortedHeaderIncludes([]string{
			ifStr(hasMessageWithMapField(methods), "map"),
			"memory",
			"string",
		}),
	}
	samplesIncludes := includeSet{
		Local: sortedHeaderIncludes([]string{
			clientHeaderPath,
			optionsHeaderPath,
			idempotencyHeaderPath,
			"google/cloud/common_options.h",
			"google/cloud/credentials.h",
			"google/cloud/universe_domain.h",
			ifStr(hasLongrunning, "google/cloud/polling_policy.h"),
			"google/cloud/internal/getenv.h",
			"google/cloud/testing_util/example_driver.h",
			ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
		}),
		System: []string{"fstream", "iostream", "string", "vector"},
	}
	sourcesIncludes := buildSourcesIncludes(c, fullPath, prefix)
	bespokeMethods := buildBespokeMethods(effectiveName+"Connection", c.BespokeMethods)

	restConnectionHeaderSys := []string{"memory"}
	if hasLocationParam {
		restConnectionHeaderSys = []string{"memory", "string"}
	}
	mixinPbHeaders := mixinHeaderPaths(mixinMethods, false)
	restStubLROHeader := ""
	if hasLongrunning && lroIncludeHeader != "" && !slices.Contains(mixinPbHeaders, lroIncludeHeader) {
		restStubLROHeader = lroIncludeHeader
	}
	restConnImplCcLROExtract := ""
	restConnImplCcLROOp := ""
	restConnImplCcLROHelper := ""
	if hasLongrunning {
		restConnImplCcLROExtract = "google/cloud/internal/extract_long_running_result.h"
		if hasGRPCLongrunning {
			restConnImplCcLROOp = "google/cloud/internal/async_rest_long_running_operation.h"
		} else {
			restConnImplCcLROOp = "google/cloud/internal/async_rest_long_running_operation_custom.h"
			restConnImplCcLROHelper = "google/cloud/internal/rest_lro_helpers.h"
		}
	}
	restStubCcLocal := sortedCcIncludes(restStubHeaderPath, []string{
		"google/cloud/common_options.h",
		"google/cloud/internal/rest_stub_helpers.h",
		"google/cloud/status_or.h",
	})
	restStubCcLocal = append(restStubCcLocal, sortedCcIncludes(protoHeaderPath, []string{
		ifStr(hasLongrunning, lroIncludeHeader),
	})...)

	sAnn := &serviceAnnotations{
		Model:        mAnn,
		Name:         effectiveName,
		OriginalName: s.Name(),
		FilePrefix:   prefix,
		Omitted:      c.isOmittedService(s),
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
		ClientHeaderPath:                 clientHeaderPath,
		ConnectionHeaderPath:             connectionHeaderPath,
		RestConnectionHeaderPath:         restConnectionHeaderPath,
		ConnectionImplHeaderPath:         connectionImplHeaderPath,
		RestConnectionImplHeaderPath:     restConnectionImplHeaderPath,
		TracingConnectionHeaderPath:      tracingConnectionHeaderPath,
		IdempotencyPolicyHeaderPath:      idempotencyHeaderPath,
		OptionDefaultsHeaderPath:         optionDefaultsHeaderPath,
		OptionsHeaderPath:                optionsHeaderPath,
		RetryTraitsHeaderPath:            retryTraitsHeaderPath,
		StubHeaderPath:                   stubHeaderPath,
		StubFactoryHeaderPath:            stubFactoryHeaderPath,
		AuthHeaderPath:                   authHeaderPath,
		LoggingHeaderPath:                loggingHeaderPath,
		MetadataHeaderPath:               metadataHeaderPath,
		TracingStubHeaderPath:            tracingStubHeaderPath,
		RoundRobinHeaderPath:             roundRobinHeaderPath,
		RestStubHeaderPath:               restStubHeaderPath,
		RestStubFactoryHeaderPath:        restStubFactoryHeaderPath,
		RestLoggingHeaderPath:            restLoggingHeaderPath,
		RestMetadataHeaderPath:           restMetadataHeaderPath,
		ProtoHeaderPath:                  protoHeaderPath,
		ProtoGrpcHeaderPath:              protoGrpcHeaderPath,
		MergeOptionsFn:                   mergeOptionsFn,
		PreserveProtoFieldNamesInJSON:    c.PreserveProtoFieldNamesInJSON,
		LongrunningService:               lroSvcAnn,
		ClassComments:                    classComment,
		HasClassCommentReferences:        len(classComment.References) > 0,
		IAMConcurrency:                   iamAnn,
		HasIAMConcurrency:                hasIAM,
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
		HasRetryableStatusCodes:          c.HasRetryableStatusCodes,
		RetryableStatusCodes:             retryableStatusCodesForService(c.RetryableStatusCodes, effectiveName),
		HasLongrunningMethod:             hasLongrunning,
		HasGRPCLongrunningMethod:         hasGRPCLongrunning,
		HasPaginatedMethod:               hasPaginated,
		HasRequestID:                     hasRequestID,
		HasAsyncMethod:                   hasAsync,
		HasStreamingReadMethod:           hasStreamingRead,
		HasStreamingWriteMethod:          hasStreamingWrite,
		HasBidirStreamingMethod:          hasBidirStreaming,
		HasStreamingMethod:               hasStreaming,
		HasAsyncStreamingReadMethod:      hasAsyncStreamingRead,
		HasAsyncStreamingWriteMethod:     hasAsyncStreamingWrite,
		HasExplicitRoutingMethod:         hasExplicitRouting,
		NonLROMixinStubs:                 nonLROMixinStubs,
		Methods:                          methods,
		MixinMethods:                     mixinMethods,
		AsyncMethods:                     asyncMethods,
		BespokeMethods:                   bespokeMethods,
		ClientHeaderIncludes:             clientHeaderIncludes,
		SamplesIncludes:                  samplesIncludes,
		SourcesIncludes:                  sourcesIncludes,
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
		ConnectionHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					idempotencyHeaderPath,
					retryTraitsHeaderPath,
					ifStr(hasLongrunning, "google/cloud/no_await_tag.h"),
					ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
					"google/cloud/backoff_policy.h",
					ifStr(hasAsync, "google/cloud/future.h"),
					"google/cloud/internal/retry_policy_impl.h",
					"google/cloud/options.h",
					ifStr(hasLongrunning, "google/cloud/polling_policy.h"),
					"google/cloud/status_or.h",
					ifStr(hasStreamingRead || hasPaginated, "google/cloud/stream_range.h"),
					ifStr(hasBidirStreaming, "google/cloud/internal/async_read_write_stream_impl.h"),
					"google/cloud/version.h",
				},
				additionalPbHeaders,
				[]string{protoHeaderPath},
				[]string{ifStr(hasGRPCLongrunning, "google/longrunning/operations.grpc.pb.h")},
			),
			System: connectionHeaderSys,
		},
		ConnectionCcIncludes: includeSet{
			Local: sortedCcIncludes(connectionHeaderPath, []string{
				optionsHeaderPath,
				ifStr(c.GenerateGrpcTransport, connectionImplHeaderPath),
				optionDefaultsHeaderPath,
				tracingConnectionHeaderPath,
				ifStr(c.GenerateGrpcTransport, stubFactoryHeaderPath),
				"google/cloud/background_threads.h",
				"google/cloud/common_options.h",
				"google/cloud/credentials.h",
				"google/cloud/grpc_options.h",
				"google/cloud/internal/unified_grpc_credentials.h",
				ifStr(hasStreamingRead, "google/cloud/internal/make_stream_range.h"),
				ifStr(hasPaginated, "google/cloud/internal/pagination_range.h"),
			}),
			System: []string{"memory", "utility"},
		},
		ConnectionImplHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					idempotencyHeaderPath,
					optionsHeaderPath,
					stubHeaderPath,
					connectionHeaderPath,
					retryTraitsHeaderPath,
					ifStr(hasBidirStreaming, "google/cloud/async_streaming_read_write_rpc.h"),
					"google/cloud/background_threads.h",
					"google/cloud/backoff_policy.h",
					ifStr(hasLongrunning, "google/cloud/future.h"),
					ifStr(hasRequestID, "google/cloud/internal/invocation_id_generator.h"),
					"google/cloud/options.h",
					ifStr(hasLongrunning, "google/cloud/polling_policy.h"),
					"google/cloud/status_or.h",
					ifStr(hasStreamingRead || hasPaginated, "google/cloud/stream_range.h"),
					"google/cloud/version.h",
				},
				lroGrpcHeaderGroup,
			),
			System: []string{"memory"},
		},
		ConnectionImplCcIncludes: includeSet{
			Local: sortedCcIncludes(connectionImplHeaderPath, []string{
				optionDefaultsHeaderPath,
				"google/cloud/background_threads.h",
				"google/cloud/common_options.h",
				"google/cloud/grpc_options.h",
				ifStr(hasPaginated, "google/cloud/internal/pagination_range.h"),
				ifStr(hasLongrunning, "google/cloud/internal/async_long_running_operation.h"),
				ifStr(len(asyncMethods) > 0, "google/cloud/internal/async_retry_loop.h"),
				ifStr(hasStreamingRead, "google/cloud/internal/resumable_streaming_read_rpc.h"),
				"google/cloud/internal/retry_loop.h",
				ifStr(hasStreamingRead, "google/cloud/internal/streaming_read_rpc_logging.h"),
			}),
			System: []string{"memory", "utility"},
		},
		TracingConnectionHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				connectionHeaderPath,
				"google/cloud/version.h",
			}),
			System: []string{"memory"},
		},
		TracingConnectionCcIncludes: includeSet{
			Local: sortedCcIncludes(tracingConnectionHeaderPath, []string{
				"google/cloud/internal/opentelemetry.h",
				ifStr(hasPaginated || hasStreamingRead, "google/cloud/internal/traced_stream_range.h"),
			}),
			System: []string{"memory", "utility"},
		},
		MockConnectionHeaderIncludes: includeSet{
			Local:  []string{connectionHeaderPath},
			System: []string{"gmock/gmock.h"},
		},
		StubHeaderIncludes: includeSet{
			Local:  stubHeaderLocal,
			System: []string{"memory", "utility"},
		},
		StubCcIncludes: includeSet{
			Local:  stubCcLocal,
			System: []string{"memory", "utility"},
		},
		StubFactoryHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				stubHeaderPath,
				"google/cloud/internal/unified_grpc_credentials.h",
				"google/cloud/options.h",
				"google/cloud/version.h",
			}),
			System: []string{"memory"},
		},
		StubFactoryCcIncludes: includeSet{
			Local:  stubFactoryCcLocal,
			System: []string{"memory", "utility"},
		},
		AuthHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					stubHeaderPath,
					"google/cloud/internal/unified_grpc_credentials.h",
					"google/cloud/version.h",
				},
				lroGrpcHeaderGroup,
			),
			System: []string{"memory", "set", "string"},
		},
		AuthCcIncludes: includeSet{
			Local: sortedCcIncludes(authHeaderPath,
				[]string{
					ifStr(hasBidirStreaming, "google/cloud/internal/async_read_write_stream_auth.h"),
					ifStr(hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_auth.h"),
					ifStr(hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_auth.h"),
					ifStr(hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_impl.h"),
				},
				[]string{protoGrpcHeaderPath},
			),
			System: []string{"memory", "utility"},
		},
		LoggingHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					stubHeaderPath,
					"google/cloud/tracing_options.h",
					"google/cloud/version.h",
				},
				lroGrpcHeaderGroup,
			),
			System: []string{"memory", "set", "string"},
		},
		LoggingCcIncludes: includeSet{
			Local: sortedCcIncludes(loggingHeaderPath,
				[]string{
					"google/cloud/internal/log_wrapper.h",
					ifStr(hasStreamingRead, "google/cloud/internal/streaming_read_rpc_logging.h"),
					ifStr(hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_logging.h"),
					ifStr(hasBidirStreaming, "google/cloud/internal/async_read_write_stream_logging.h"),
					ifStr(hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_logging.h"),
					ifStr(hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_logging.h"),
					"google/cloud/status_or.h",
				},
				[]string{protoGrpcHeaderPath},
			),
			System: []string{"memory", "set", "string", "utility"},
		},
		MetadataHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					stubHeaderPath,
					"google/cloud/options.h",
					"google/cloud/version.h",
				},
				lroGrpcHeaderGroup,
			),
			System: []string{"map", "memory", "string"},
		},
		MetadataCcIncludes: includeSet{
			Local: sortedCcIncludes(metadataHeaderPath,
				[]string{
					"absl/strings/str_cat.h",
					"absl/strings/str_join.h",
					"google/cloud/internal/api_client_header.h",
					"google/cloud/grpc_options.h",
					ifStr(hasExplicitRouting, "google/cloud/internal/routing_matcher.h"),
					"google/cloud/status_or.h",
					"google/cloud/internal/url_encode.h",
				},
				[]string{protoGrpcHeaderPath},
			),
			System: []string{"memory", "string", "utility", "vector"},
		},
		TracingStubHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				stubHeaderPath,
				ifStr(c.ExperimentalOperationContext, "google/cloud/internal/opentelemetry.h"),
				"google/cloud/internal/trace_propagator.h",
				"google/cloud/options.h",
				"google/cloud/version.h",
			}),
			System: tracingStubHeaderSys,
		},
		TracingStubCcIncludes: includeSet{
			Local: sortedCcIncludes(tracingStubHeaderPath, []string{
				ifStr(hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_tracing.h"),
				ifStr(hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_tracing.h"),
				ifStr(hasBidirStreaming, "google/cloud/internal/async_read_write_stream_tracing.h"),
				ifStr(hasStreamingRead, "google/cloud/internal/streaming_read_rpc_tracing.h"),
				ifStr(hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_tracing.h"),
				"google/cloud/internal/grpc_opentelemetry.h",
			}),
			System: tracingStubCcSys,
		},
		RoundRobinHeaderIncludes: includeSet{
			Local:  sortedHeaderIncludes([]string{stubHeaderPath, "google/cloud/version.h"}),
			System: []string{"memory", "mutex", "vector"},
		},
		RoundRobinCcIncludes: includeSet{
			Local:  sortedCcIncludes(roundRobinHeaderPath),
			System: []string{"memory", "mutex", "vector"},
		},
		RestConnectionHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				connectionHeaderPath,
				"google/cloud/options.h",
				"google/cloud/version.h",
			}),
			System: restConnectionHeaderSys,
		},
		RestConnectionCcIncludes: includeSet{
			Local: sortedCcIncludes(restConnectionHeaderPath, []string{
				optionsHeaderPath,
				restConnectionImplHeaderPath,
				optionDefaultsHeaderPath,
				restStubFactoryHeaderPath,
				tracingConnectionHeaderPath,
				"google/cloud/common_options.h",
				"google/cloud/internal/rest_options.h",
				"google/cloud/credentials.h",
				"google/cloud/internal/rest_background_threads_impl.h",
			}),
			System: []string{"memory", "utility"},
		},
		RestConnectionImplHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					idempotencyHeaderPath,
					optionsHeaderPath,
					restStubHeaderPath,
					connectionHeaderPath,
					retryTraitsHeaderPath,
					"google/cloud/backoff_policy.h",
					"google/cloud/background_threads.h",
					"google/cloud/options.h",
					"google/cloud/status_or.h",
					ifStr(hasPaginated, "google/cloud/stream_range.h"),
					"google/cloud/version.h",
				},
				[]string{ifStr(hasLongrunning, lroIncludeHeader)},
			),
			System: []string{"memory"},
		},
		RestConnectionImplCcIncludes: includeSet{
			Local: sortedCcIncludes(restConnectionImplHeaderPath, []string{
				restStubFactoryHeaderPath,
				"google/cloud/common_options.h",
				"google/cloud/credentials.h",
				"google/cloud/rest_options.h",
				ifStr(hasPaginated, "google/cloud/internal/pagination_range.h"),
				restConnImplCcLROExtract,
				restConnImplCcLROOp,
				restConnImplCcLROHelper,
				ifStr(len(asyncMethods) > 0, "google/cloud/internal/async_rest_retry_loop.h"),
				"google/cloud/internal/rest_retry_loop.h",
			}),
			System: []string{"memory", "utility"},
		},
		RestLoggingHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					restStubHeaderPath,
					"google/cloud/internal/rest_context.h",
					"google/cloud/future.h",
					"google/cloud/tracing_options.h",
					"google/cloud/version.h",
				},
				[]string{
					protoHeaderPath,
					ifStr(hasLongrunning, lroIncludeHeader),
				},
			),
			System: []string{"memory", "set", "string"},
		},
		RestLoggingCcIncludes: includeSet{
			Local: sortedCcIncludes(restLoggingHeaderPath, []string{
				"google/cloud/internal/log_wrapper.h",
				"google/cloud/status_or.h",
			}),
			System: []string{"memory", "utility"},
		},
		RestMetadataHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					restStubHeaderPath,
					"google/cloud/future.h",
					"google/cloud/rest_options.h",
					"google/cloud/version.h",
				},
				[]string{
					protoHeaderPath,
					ifStr(hasLongrunning, lroIncludeHeader),
				},
			),
			System: []string{"memory", "string"},
		},
		RestMetadataCcIncludes: includeSet{
			Local: sortedCcIncludes(restMetadataHeaderPath, []string{
				"google/cloud/internal/api_client_header.h",
				ifStr(hasExplicitRouting, "google/cloud/internal/routing_matcher.h"),
				"google/cloud/status_or.h",
				"absl/strings/str_cat.h",
				"google/cloud/internal/rest_set_metadata.h",
				"absl/strings/str_format.h",
			}),
			System: []string{"memory", "utility"},
		},
		RestStubFactoryHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes([]string{
				restStubHeaderPath,
				"google/cloud/options.h",
				"google/cloud/version.h",
			}),
			System: []string{"memory"},
		},
		RestStubFactoryCcIncludes: includeSet{
			Local: sortedCcIncludes(restStubFactoryHeaderPath, []string{
				restLoggingHeaderPath,
				restMetadataHeaderPath,
				restStubHeaderPath,
				"google/cloud/common_options.h",
				"google/cloud/internal/populate_rest_options.h",
				"google/cloud/rest_options.h",
				"google/cloud/internal/algorithm.h",
				"google/cloud/options.h",
				"google/cloud/log.h",
				"absl/strings/match.h",
			}),
			System: []string{"memory", "utility"},
		},
		RestStubHeaderIncludes: includeSet{
			Local: sortedHeaderIncludes(
				[]string{
					"google/cloud/internal/rest_client.h",
					"google/cloud/completion_queue.h",
					"google/cloud/internal/rest_context.h",
					"google/cloud/status_or.h",
					"google/cloud/version.h",
				},
				additionalPbHeaders,
				mixinPbHeaders,
				[]string{
					protoHeaderPath,
					restStubLROHeader,
				},
			),
			System: []string{"memory"},
		},
		RestStubCcIncludes: includeSet{
			Local:  restStubCcLocal,
			System: []string{"memory", "utility"},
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
	usesDeprecatedSigField := false
	for _, m := range s.Methods() {
		if err := c.annotateMethod(model, s, m, sAnn, iamInfo); err != nil {
			return err
		}
		if mAnn, ok := m.Codec().(*methodAnnotations); ok && mAnn.UsesDeprecatedSignatureField {
			usesDeprecatedSigField = true
		}
	}
	sAnn.ClientCcIncludes = buildClientCcIncludes(
		usesDeprecatedSigField,
		clientHeaderPath,
		c.MergeOptionsHeader,
		hasIAM,
		optionsHeaderPath,
	)
	return nil
}

func buildClientCcIncludes(
	usesDeprecatedSigField bool,
	clientHeaderPath string,
	mergeOptionsHeader string,
	hasIAM bool,
	optionsHeaderPath string,
) []includeEntry {
	var out []includeEntry
	if usesDeprecatedSigField {
		out = append(out, includeEntry{Path: "google/cloud/internal/disable_deprecation_warnings.inc"})
	}
	for _, hdr := range sortedCcIncludes(clientHeaderPath, []string{mergeOptionsHeader}) {
		out = append(out, includeEntry{Path: hdr})
	}
	out = append(out, includeEntry{Path: "memory", IsSystem: true})
	if hasIAM {
		out = append(out,
			includeEntry{Path: optionsHeaderPath},
			includeEntry{Path: "thread", IsSystem: true},
		)
	}
	out = append(out, includeEntry{Path: "utility", IsSystem: true})
	return out
}

func buildSourcesIncludes(c *codec, fullPath func(string) string, prefix string) []string {
	sources := []string{
		fullPath(prefix + "_client.cc"),
		fullPath(prefix + "_connection.cc"),
		fullPath(prefix + "_connection_idempotency_policy.cc"),
		fullPath(path.Join("internal", prefix+"_option_defaults.cc")),
		fullPath(path.Join("internal", prefix+"_tracing_connection.cc")),
	}
	if c.GenerateRoundRobinDecorator {
		sources = append(sources, fullPath(path.Join("internal", prefix+"_round_robin_decorator.cc")))
	}
	if c.GenerateGrpcTransport {
		sources = append(sources,
			fullPath(path.Join("internal", prefix+"_connection_impl.cc")),
			fullPath(path.Join("internal", prefix+"_stub_factory.cc")),
			fullPath(path.Join("internal", prefix+"_auth_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_logging_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_metadata_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_stub.cc")),
			fullPath(path.Join("internal", prefix+"_tracing_stub.cc")),
		)
		if c.OmitStreamingUpdater {
			sources = append(sources, fullPath(path.Join("internal", prefix+"_streaming.cc")))
		}
	}
	if c.GenerateRestTransport {
		sources = append(sources,
			fullPath(prefix+"_rest_connection.cc"),
			fullPath(path.Join("internal", prefix+"_rest_connection_impl.cc")),
			fullPath(path.Join("internal", prefix+"_rest_logging_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_rest_metadata_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_rest_stub_factory.cc")),
			fullPath(path.Join("internal", prefix+"_rest_stub.cc")),
		)
	}
	slices.Sort(sources)
	return sources
}

func methodSignatureWKTIncludes(methods []*api.Method) []string {
	var includes []string
	for _, m := range methods {
		if m == nil || m.InputType() == nil {
			continue
		}
		for _, sig := range m.RawMethodSignatures() {
			for rawParam := range strings.SplitSeq(sig, ",") {
				paramName := strings.TrimSpace(rawParam)
				if paramName == "" {
					continue
				}
				field := findFieldByName(m.InputType(), paramName)
				if field == nil || field.Typez() != api.TypezMessage || field.MessageType() == nil {
					continue
				}
				if protoFullName(field.MessageType().ID()) == "google.protobuf.Duration" {
					includes = append(includes, "google/protobuf/duration.pb.h")
				}
			}
		}
	}
	return includes
}

func hasMessageWithMapField(methods []*api.Method) bool {
	for _, m := range methods {
		if m == nil {
			continue
		}
		if messageHasMapField(m.InputType()) || messageHasMapField(m.OutputType()) {
			return true
		}
	}
	return false
}

func messageHasMapField(msg *api.Message) bool {
	if msg == nil {
		return false
	}
	for _, f := range msg.Fields() {
		if f.Map() {
			return true
		}
	}
	return false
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
		ClangFormatOffSetFields:    info.ClangFormatOffSetFields,
		GetOperationPath:           buildLROPathContext(info.GetOperationPathPieces, info.GetOperationVerb),
		CancelOperationPath:        buildLROPathContext(info.CancelOperationPathPieces, info.CancelOperationVerb),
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
			ann.IsSingleSegment = true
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

func ifStr(cond bool, val string) string {
	if cond {
		return val
	}
	return ""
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

// mixinHeaderPathsLIFO returns unique mixin protobuf headers in reverse
// first-appearance order, matching libstdc++ std::unordered_set iteration in
// google-cloud-cpp's FormatMixinPbHeaderPaths for raw (unformatted) stub
// factory files.
func mixinHeaderPathsLIFO(mixinMethods []*api.Method, grpc bool) []string {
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
		hdr := protoFileToHeaderPath(spec.protoPath, grpc)
		if !seen[hdr] {
			seen[hdr] = true
			headers = append(headers, hdr)
		}
	}
	slices.Reverse(headers)
	return headers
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
