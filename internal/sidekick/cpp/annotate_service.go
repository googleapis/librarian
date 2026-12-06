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
	Name string
}

func (f lroOperationField) IsOperation() bool {
	return f.Name == "operation"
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
	Name               string
	ReturnType         string
	ClientHeaderParams string
	CommentLines       []string
}

func (b bespokeMethodAnnotation) HeaderParams() string {
	return strings.ReplaceAll(b.ClientHeaderParams, ", Options opts = {}", "")
}

func (b bespokeMethodAnnotation) CcParams() string {
	return strings.ReplaceAll(b.ClientHeaderParams, " request, Options opts = {}", "")
}

func (b bespokeMethodAnnotation) ClientCcParams() string {
	return strings.ReplaceAll(b.ClientHeaderParams, " = {}", "")
}

func (b bespokeMethodAnnotation) HasComment() bool {
	return len(b.CommentLines) > 0
}

func (b bespokeMethodAnnotation) ReturnIsFuture() bool {
	return strings.Contains(b.ReturnType, "future")
}

type serviceAnnotations struct {
	codec              *codec
	Model              *modelAnnotations
	Name               string
	OriginalName       string
	Omitted            bool
	Deprecated         bool
	Namespaces         cppNamespaces
	ProtoFileName      string
	LongrunningService *longrunningServiceAnnotation
	ClassComments      classComments
	IAMConcurrency     *iamConcurrencyAnnotation
	GrpcServiceName    string
	APIVersion         string
	ServiceEndpoint    string
	NonLROMixinStubs   []mixinStubInfo
	Methods            []*api.Method
	AsyncMethods       []*api.Method
	BespokeMethods     []bespokeMethodAnnotation
	serviceIncludes
}

func (s *serviceAnnotations) FilePrefix() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return serviceNameToFilePath(s.Name, s.codec.Acronyms...)
}

func (s *serviceAnnotations) headerGuard(relPath string) string {
	if s == nil || s.codec == nil {
		return ""
	}
	return formatHeaderIncludeGuard(path.Join(s.codec.ProductPath, relPath))
}

func (s *serviceAnnotations) PublicHeaderGuardPrefix() string {
	return s.headerGuard(s.FilePrefix())
}

func (s *serviceAnnotations) InternalHeaderGuardPrefix() string {
	return s.headerGuard(path.Join("internal", s.FilePrefix()))
}

func (s *serviceAnnotations) MockHeaderGuardPrefix() string {
	return s.headerGuard(path.Join("mocks", "mock_"+s.FilePrefix()))
}

func (s *serviceAnnotations) License() *licenseAnnotations {
	if s == nil || s.Model == nil {
		return nil
	}
	return &licenseAnnotations{
		CopyrightYear: s.Model.CopyrightYear,
		BoilerPlate:   s.Model.BoilerPlate,
		ProtoFileName: s.ProtoFileName,
	}
}

func (s *serviceAnnotations) SourcesLicense() *licenseAnnotations {
	if s == nil || s.Model == nil {
		return nil
	}
	return &licenseAnnotations{
		CopyrightYear: s.Model.SourcesCopyrightYear(),
		BoilerPlate:   s.Model.BoilerPlate,
		ProtoFileName: s.ProtoFileName,
	}
}

func (s *serviceAnnotations) RetryPolicyName() string {
	return s.Name + "RetryPolicy"
}

func (s *serviceAnnotations) LimitedTimeRetryPolicyName() string {
	return s.Name + "LimitedTimeRetryPolicy"
}

func (s *serviceAnnotations) LimitedErrorCountRetryPolicyName() string {
	return s.Name + "LimitedErrorCountRetryPolicy"
}

func (s *serviceAnnotations) RetryTraitsName() string {
	return s.Name + "RetryTraits"
}

func (s *serviceAnnotations) IdempotencyClassName() string {
	return s.Name + "ConnectionIdempotencyPolicy"
}

func (s *serviceAnnotations) ConnectionClassName() string {
	return s.Name + "Connection"
}

func (s *serviceAnnotations) ClientClassName() string {
	return s.Name + "Client"
}

func (s *serviceAnnotations) MockConnectionClassName() string {
	return "Mock" + s.Name + "Connection"
}

func (s *serviceAnnotations) TracingConnectionClassName() string {
	return s.Name + "TracingConnection"
}

func (s *serviceAnnotations) StubClassName() string {
	return s.Name + "Stub"
}

func (s *serviceAnnotations) AuthClassName() string {
	return s.Name + "Auth"
}

func (s *serviceAnnotations) LoggingClassName() string {
	return s.Name + "Logging"
}

func (s *serviceAnnotations) MetadataClassName() string {
	return s.Name + "Metadata"
}

func (s *serviceAnnotations) TracingStubClassName() string {
	return s.Name + "TracingStub"
}

func (s *serviceAnnotations) RoundRobinClassName() string {
	return s.Name + "RoundRobin"
}

func (s *serviceAnnotations) RestConnectionImplClassName() string {
	return s.Name + "RestConnectionImpl"
}

func (s *serviceAnnotations) RestStubClassName() string {
	return s.Name + "RestStub"
}

func (s *serviceAnnotations) RestLoggingClassName() string {
	return s.Name + "RestLogging"
}

func (s *serviceAnnotations) RestMetadataClassName() string {
	return s.Name + "RestMetadata"
}

func (s *serviceAnnotations) GrpcStubFQN() string {
	return protoNameToCppName(s.GrpcServiceName)
}

func (s *serviceAnnotations) ServiceEndpointEnvVar() string {
	if s == nil || s.codec == nil {
		return ""
	}
	if s.codec.ServiceEndpointEnvVar != "" {
		return s.codec.ServiceEndpointEnvVar
	}
	return "GOOGLE_CLOUD_CPP_" + strings.ToUpper(camelCaseToSnakeCase(s.OriginalName, s.codec.Acronyms...)) + "_ENDPOINT"
}

func (s *serviceAnnotations) ServiceAuthorityEnvVar() string {
	prefix, _ := strings.CutSuffix(s.ServiceEndpointEnvVar(), "_ENDPOINT")
	return prefix + "_AUTHORITY"
}

func (s *serviceAnnotations) EmulatorEndpointEnvVar() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return s.codec.EmulatorEndpointEnvVar
}

func (s *serviceAnnotations) MergeOptionsFn() string {
	if s == nil || s.codec == nil || s.codec.MergeOptionsFn == "" {
		return "internal::MergeOptions"
	}
	return s.codec.MergeOptionsFn
}

func (s *serviceAnnotations) MergeOptionsHeader() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return s.codec.MergeOptionsHeader
}

func (s *serviceAnnotations) IsDiscovery() bool {
	return s != nil && s.codec != nil && s.codec.ProtoFileSource == "discovery_document"
}

func (s *serviceAnnotations) IsExperimental() bool {
	return s != nil && s.codec != nil && s.codec.Experimental
}

func (s *serviceAnnotations) Experimental() bool {
	return s.IsExperimental()
}

func (s *serviceAnnotations) HasExperimentalOperationContext() bool {
	return s != nil && s.codec != nil && s.codec.ExperimentalOperationContext
}

func (s *serviceAnnotations) ExperimentalOperationContext() bool {
	return s.HasExperimentalOperationContext()
}

func (s *serviceAnnotations) OmitRetryTraits() bool {
	return s != nil && s.codec != nil && s.codec.OmitRetryTraits
}

func (s *serviceAnnotations) OmitStreamingUpdater() bool {
	return s != nil && s.codec != nil && s.codec.OmitStreamingUpdater
}

func (s *serviceAnnotations) GenerateGrpcTransport() bool {
	return s != nil && s.codec != nil && s.codec.GenerateGrpcTransport
}

func (s *serviceAnnotations) GenerateRestTransport() bool {
	return s != nil && s.codec != nil && s.codec.GenerateRestTransport
}

func (s *serviceAnnotations) GenerateRoundRobinDecorator() bool {
	return s != nil && s.codec != nil && s.codec.GenerateRoundRobinDecorator
}

func (s *serviceAnnotations) DisableOpenTelemetryTracing() bool {
	return s != nil && s.codec != nil && s.codec.DisableOpenTelemetryTracing
}

func (s *serviceAnnotations) PreserveProtoFieldNamesInJSON() bool {
	return s != nil && s.codec != nil && s.codec.PreserveProtoFieldNamesInJSON
}

func (s *serviceAnnotations) RetryableStatusCodes() []string {
	if s == nil || s.codec == nil {
		return nil
	}
	return retryableStatusCodesForService(s.codec.RetryableStatusCodes, s.Name)
}

func (s *serviceAnnotations) HasRetryableStatusCodes() bool {
	return len(s.RetryableStatusCodes()) > 0
}

func (s *serviceAnnotations) HasClassCommentReferences() bool {
	return len(s.ClassComments.References) > 0
}

func (s *serviceAnnotations) HasBespokeMethods() bool {
	return len(s.BespokeMethods) > 0
}

func (s *serviceAnnotations) HasAPIVersion() bool {
	return s.APIVersion != ""
}

func (s *serviceAnnotations) HasLongrunningMethod() bool {
	return s.LongrunningService != nil
}

func (s *serviceAnnotations) HasGRPCLongrunningMethod() bool {
	return s.LongrunningService != nil && s.LongrunningService.IsGRPC
}

func (s *serviceAnnotations) HasStreamingMethod() bool {
	return slices.ContainsFunc(s.Methods, isStreaming)
}

func (s *serviceAnnotations) HasRequestID() bool {
	hasReqID := func(m *api.Method) bool { return requestIDFieldName(m) != "" }
	return slices.ContainsFunc(s.Methods, hasReqID) || slices.ContainsFunc(s.AsyncMethods, hasReqID)
}

func (s *serviceAnnotations) locationStyle() string {
	if s == nil || s.codec == nil || s.codec.EndpointLocationStyle == "" {
		return endpointLocationIndependent
	}
	return s.codec.EndpointLocationStyle
}

func (s *serviceAnnotations) IsLocationDependent() bool {
	return s.locationStyle() == endpointLocationDependent
}

func (s *serviceAnnotations) IsLocationDependentCompat() bool {
	return s.locationStyle() == endpointLocationDependentCompat
}

func (s *serviceAnnotations) IsLocationOptionallyDependent() bool {
	return s.locationStyle() == endpointLocationOptionallyDependent
}

func (s *serviceAnnotations) HasLocationCompatOrOptional() bool {
	return s.IsLocationDependentCompat() || s.IsLocationOptionallyDependent()
}

func (s *serviceAnnotations) HasLocationEndpointParam() bool {
	return s.IsLocationDependent() || s.HasLocationCompatOrOptional()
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
	if !c.OmitConnection && !c.OmitRetryTraits && len(retryableStatusCodesForService(c.RetryableStatusCodes, effectiveName)) == 0 {
		return fmt.Errorf("%w: service %q", ErrMissingRetryableStatusCodes, effectiveName)
	}
	namespaces := buildNamespaces(c.ProductPath, c.NamespaceRoot)
	protoFile := s.SourceFile()
	if protoFile == "" {
		protoFile = mAnn.ProtoFileName
	}

	nativeMethods, mixinMethods := activeServiceMethods(s, c.OmittedRPCs)
	methods := slices.Concat(nativeMethods, mixinMethods)
	asyncMethods := activeAsyncMethods(s, c.GenAsyncRPCs)
	hasLongrunning := slices.ContainsFunc(methods, isLongrunningOperation)
	hasPaginated := slices.ContainsFunc(methods, func(m *api.Method) bool {
		return isPaginated(m, c.PaginationOverrides)
	})
	hasAsync := len(asyncMethods) > 0 || hasLongrunning
	hasStreamingRead := slices.ContainsFunc(methods, isStreamingRead)
	hasStreamingWrite := slices.ContainsFunc(methods, isStreamingWrite)
	hasBidirStreaming := slices.ContainsFunc(methods, isBidirStreaming)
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

	classComment := formatClassComments(
		s,
		effectiveName,
		c.ServiceNameToComment[effectiveName],
		c.ClassCommentSubstitutions,
		model,
	)
	bespokeMethods := buildBespokeMethods(c.BespokeMethods)

	sAnn := &serviceAnnotations{
		codec:              c,
		Model:              mAnn,
		Name:               effectiveName,
		OriginalName:       s.Name(),
		Deprecated:         s.Deprecated(),
		Namespaces:         namespaces,
		ProtoFileName:      protoFile,
		LongrunningService: lroSvcAnn,
		ClassComments:      classComment,
		IAMConcurrency:     iamAnn,
		GrpcServiceName:    protoFullName(s.ID()),
		APIVersion:         s.APIVersion(),
		ServiceEndpoint:    s.DefaultHost(),
		NonLROMixinStubs:   nonLROMixinStubs,
		Methods:            methods,
		AsyncMethods:       asyncMethods,
		BespokeMethods:     bespokeMethods,
	}
	if !strings.HasSuffix(sAnn.ServiceEndpointEnvVar(), "_ENDPOINT") {
		return fmt.Errorf("%w: %q", ErrInvalidEndpointEnvVar, sAnn.ServiceEndpointEnvVar())
	}
	sAnn.serviceIncludes = buildServiceIncludes(serviceIncludeInput{
		codec:                  c,
		prefix:                 sAnn.FilePrefix(),
		protoFile:              protoFile,
		methods:                methods,
		mixinMethods:           mixinMethods,
		asyncMethods:           asyncMethods,
		lroIncludeHeader:       lroIncludeHeader,
		hasLocationParam:       sAnn.HasLocationEndpointParam(),
		hasLongrunning:         sAnn.HasLongrunningMethod(),
		hasGRPCLongrunning:     sAnn.HasGRPCLongrunningMethod(),
		hasPaginated:           hasPaginated,
		hasRequestID:           sAnn.HasRequestID(),
		hasAsync:               hasAsync,
		hasStreamingRead:       hasStreamingRead,
		hasStreamingWrite:      hasStreamingWrite,
		hasBidirStreaming:      hasBidirStreaming,
		hasAsyncStreamingRead:  hasAsyncStreamingRead,
		hasAsyncStreamingWrite: hasAsyncStreamingWrite,
		hasExplicitRouting:     hasExplicitRouting,
		hasIAM:                 iamAnn != nil,
	})
	s.SetAnnotations(sAnn)
	usesDeprecatedSigField := false
	for _, m := range uniqueActiveMethods(methods, asyncMethods) {
		if err := c.annotateMethod(model, s, m, sAnn, iamInfo); err != nil {
			return err
		}
		if mAnn, ok := m.Codec().(*methodAnnotations); ok && mAnn.UsesDeprecatedSignatureField {
			usesDeprecatedSigField = true
		}
	}
	prefix := sAnn.FilePrefix()
	sAnn.ClientCcIncludes = buildClientCcIncludes(
		usesDeprecatedSigField,
		path.Join(c.ProductPath, prefix+"_client.h"),
		c.MergeOptionsHeader,
		iamAnn != nil,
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
			Name: name,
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
		var ann restPathPieceAnnotation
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
		IsAsync: true,
	}
}

func buildBespokeMethods(raw []*config.CppBespokeMethod) []bespokeMethodAnnotation {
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
			Name:               m.Name,
			ReturnType:         m.ReturnType,
			ClientHeaderParams: m.Parameters,
			CommentLines:       commentLines,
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
