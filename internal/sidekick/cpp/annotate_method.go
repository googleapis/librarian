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
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type routingVariantAnnotation struct {
	Key            string
	RequestCppType string
	AccessorChain  []string
	Pattern        string
	IsFirst        bool
	IsMatchAll     bool
}

type routingGroupAnnotation struct {
	Key            string
	VarName        string
	EncodedKey     string
	RequestCppType string
	AllMatchAll    bool
	Variants       []routingVariantAnnotation
}

type implicitRoutingParam struct {
	IsFirst          bool
	EncodedFieldPath string
	AccessorChain    []string
}

type metadataCallContext struct {
	Method       *methodAnnotations
	ContextIsPtr bool
	OptionsIsPtr bool
}

type restPathPieceAnnotation struct {
	IsFirst        bool
	IsLiteral      bool
	IsAPIVersion   bool
	IsMultiSegment bool
	Literal        string
	AccessorChain  []string
}

type restPathContext struct {
	Pieces  []restPathPieceAnnotation
	Verb    string
	HasVerb bool
	IsAsync bool
}

type restQueryParamAnnotation struct {
	Name          string
	AccessorName  string
	IsString      bool
	IsBool        bool
	CheckPresence bool
	IsWrapper     bool
}

type clientMethodCommentContext struct {
	Method            *methodAnnotations
	Comments          methodComments
	IsProtobufRequest bool
}

type methodSignatureParam struct {
	Name         string
	CppType      string
	MapKeyType   string
	MapValType   string
	IsMap        bool
	IsRepeated   bool
	IsMessage    bool
	IsByConstRef bool
}

type methodSignatureAnnotation struct {
	Method    *methodAnnotations
	Params    []methodSignatureParam
	HasParams bool
	Comments  methodComments
}

func (s methodSignatureAnnotation) CommentContext() clientMethodCommentContext {
	return clientMethodCommentContext{
		Method:            s.Method,
		Comments:          s.Comments,
		IsProtobufRequest: false,
	}
}

type methodAnnotations struct {
	Service                      *serviceAnnotations
	Name                         string
	GrpcStubMember               string
	RequestCppType               string
	ResponseCppType              string
	RequestProtoFullName         string
	ResponseProtoFullName        string
	PaginationItemProtoFullName  string
	IsResponseEmpty              bool
	IsNonStreaming               bool
	IsStreamingRead              bool
	IsStreamingWrite             bool
	IsBidirStreaming             bool
	IsAlwaysAsync                bool
	IsPaginated                  bool
	Pagination                   *paginationInfo
	IsLongrunning                bool
	Longrunning                  *longrunningMethodInfo
	IsPlainUnary                 bool
	IsAsyncImplMethod            bool
	Idempotency                  string
	IsSetIamPolicy               bool
	IsIAMConcurrencySetMethod    bool
	RequestIDFieldName           string
	HasRequestID                 bool
	ExplicitRouting              []routingGroupAnnotation
	HasExplicitRouting           bool
	ExplicitRoutingCount         int
	ImplicitRouting              []implicitRoutingParam
	HasImplicitRouting           bool
	IsRestMethod                 bool
	IsRestAsyncMethod            bool
	RestHTTPVerb                 string
	RequestResourceField         string
	RestPathPieces               []restPathPieceAnnotation
	RestPathVerb                 string
	HasRestPathVerb              bool
	RestQueryParams              []restQueryParamAnnotation
	HasRestQueryParams           bool
	Deprecated                   bool
	Signatures                   []methodSignatureAnnotation
	UsesDeprecatedSignatureField bool
	ProtobufRequestComments      methodComments
}

func (m *methodAnnotations) RestPathSync() restPathContext {
	return restPathContext{
		Pieces:  m.RestPathPieces,
		Verb:    m.RestPathVerb,
		HasVerb: m.HasRestPathVerb,
		IsAsync: false,
	}
}

func (m *methodAnnotations) RestPathAsync() restPathContext {
	return restPathContext{
		Pieces:  m.RestPathPieces,
		Verb:    m.RestPathVerb,
		HasVerb: m.HasRestPathVerb,
		IsAsync: true,
	}
}

func (m *methodAnnotations) MetadataPtrRef() metadataCallContext {
	return metadataCallContext{Method: m, ContextIsPtr: true, OptionsIsPtr: false}
}

func (m *methodAnnotations) MetadataPtrPtr() metadataCallContext {
	return metadataCallContext{Method: m, ContextIsPtr: true, OptionsIsPtr: true}
}

func (m *methodAnnotations) MetadataRefRef() metadataCallContext {
	return metadataCallContext{Method: m, ContextIsPtr: false, OptionsIsPtr: false}
}

func (m *methodAnnotations) ProtobufRequestCommentContext() clientMethodCommentContext {
	return clientMethodCommentContext{
		Method:            m,
		Comments:          m.ProtobufRequestComments,
		IsProtobufRequest: true,
	}
}

func (m *methodAnnotations) BidirCommentContext() clientMethodCommentContext {
	return clientMethodCommentContext{
		Method:            m,
		Comments:          m.ProtobufRequestComments,
		IsProtobufRequest: false,
	}
}

func (c *codec) annotateMethod(model *api.API, s *api.Service, m *api.Method, sAnn *serviceAnnotations, iamInfo *iamConcurrencyInfo) error {
	reqType := ""
	reqProtoFullName := ""
	if m.InputType() != nil {
		reqProtoFullName = protoFullName(m.InputType().ID())
		reqType = protoNameToCppName(m.InputType().ID())
	}
	respType := ""
	respProtoFullName := ""
	if m.OutputType() != nil {
		respProtoFullName = protoFullName(m.OutputType().ID())
		respType = protoNameToCppName(m.OutputType().ID())
	}
	pageInfo, err := determinePagination(m, c.PaginationOverrides)
	if err != nil {
		return err
	}
	pageItemProto := ""
	if pageInfo != nil && pageInfo.ItemMessage != nil {
		pageItemProto = protoFullName(pageInfo.ItemMessage.ID())
	}
	lroInfo := analyzeLongrunningMethod(m, model)
	idem := defaultIdempotency(m)
	if override, ok := c.IdempotencyOverrides[sAnn.OriginalName+"."+m.Name()]; ok {
		idem = override
	}
	reqIDField := requestIDFieldName(m)
	streaming := isStreaming(m)
	streamingRead := isStreamingRead(m)
	streamingWrite := isStreamingWrite(m)
	bidir := isBidirStreaming(m)
	isSetIam := m.InputType() != nil && m.OutputType() != nil &&
		reqProtoFullName == "google.iam.v1.SetIamPolicyRequest" &&
		respProtoFullName == "google.iam.v1.Policy"

	stubMember := "grpc_stub_"
	if mixinStub, ok := mixinStubForMethod(s, m); ok {
		stubMember = mixinStub.StubName + "_"
	}

	rawExplicit, err := parseExplicitRouting(m)
	if err != nil {
		return err
	}
	explicitGroups := buildRoutingGroupAnnotations(rawExplicit, reqType)

	effectiveHTTP := effectiveHTTPRule(m)
	httpInfo, err := parseHTTPExtension(effectiveHTTP, m.InputType())
	if err != nil {
		return err
	}
	var restHTTPVerb string
	var requestResourceField string
	var restPathPieces []restPathPieceAnnotation
	var restPathVerb string
	var restQueryParams []restQueryParamAnnotation
	if httpInfo != nil {
		restHTTPVerb = httpInfo.Verb
		requestResourceField = determineRequestResource(m.InputType(), httpInfo.Body)
		restPathPieces = buildRestPathPieceAnnotations(httpInfo.RestPathPieces)
		restPathVerb = httpInfo.RestPathVerb
		restQueryParams = buildRestQueryParamAnnotations(determineQueryParameters(m, httpInfo))
	}

	rawImplicit, hasImplicitRouting, err := resolveImplicitRouting(s, m, effectiveHTTP, httpInfo)
	if err != nil {
		return err
	}
	var implicitParams []implicitRoutingParam
	if len(rawImplicit) > 0 {
		implicitParams = make([]implicitRoutingParam, len(rawImplicit))
		for i, sub := range rawImplicit {
			implicitParams[i] = implicitRoutingParam{
				IsFirst:          i == 0,
				EncodedFieldPath: sub.EncodedFieldPath,
				AccessorChain:    sub.AccessorChain,
			}
		}
	}

	hasHTTP := httpInfo != nil && methodProtoRawHTTP(s, m) != nil
	mAnn := &methodAnnotations{
		Service:                     sAnn,
		Name:                        m.Name(),
		GrpcStubMember:              stubMember,
		RequestCppType:              reqType,
		ResponseCppType:             respType,
		RequestProtoFullName:        reqProtoFullName,
		ResponseProtoFullName:       respProtoFullName,
		PaginationItemProtoFullName: pageItemProto,
		IsResponseEmpty:             isResponseTypeEmpty(m),
		IsNonStreaming:              !streaming,
		IsStreamingRead:             streamingRead,
		IsStreamingWrite:            streamingWrite,
		IsBidirStreaming:            bidir,
		IsAlwaysAsync:               bidir || lroInfo != nil,
		IsPaginated:                 pageInfo != nil,
		Pagination:                  pageInfo,
		IsLongrunning:               lroInfo != nil,
		Longrunning:                 lroInfo,
		IsPlainUnary:                !streaming && lroInfo == nil && pageInfo == nil,
		IsAsyncImplMethod:           !streamingRead && !streamingWrite,
		Idempotency:                 idem,
		IsSetIamPolicy:              isSetIam,
		IsIAMConcurrencySetMethod:   iamInfo != nil && iamInfo.SetMethod == m,
		RequestIDFieldName:          reqIDField,
		HasRequestID:                reqIDField != "",
		ExplicitRouting:             explicitGroups,
		HasExplicitRouting:          len(explicitGroups) > 0,
		ExplicitRoutingCount:        len(explicitGroups),
		ImplicitRouting:             implicitParams,
		HasImplicitRouting:          hasImplicitRouting,
		IsRestMethod:                !streaming && hasHTTP,
		IsRestAsyncMethod:           !streaming && lroInfo == nil && hasHTTP,
		RestHTTPVerb:                restHTTPVerb,
		RequestResourceField:        requestResourceField,
		RestPathPieces:              restPathPieces,
		RestPathVerb:                restPathVerb,
		HasRestPathVerb:             restPathVerb != "",
		RestQueryParams:             restQueryParams,
		HasRestQueryParams:          len(restQueryParams) > 0,
		Deprecated:                  m.Deprecated(),
		ProtobufRequestComments: formatMethodComments(
			m,
			nil,
			c.MethodCommentSubstitutions,
			c.ParameterCommentSubstitutions,
			model,
			sAnn.IsDiscovery,
			c.PaginationOverrides,
		),
	}
	mAnn.Signatures, mAnn.UsesDeprecatedSignatureField = buildMethodSignatures(model, s, m, mAnn, c)
	m.SetAnnotations(mAnn)
	return nil
}

func buildMethodSignatures(
	model *api.API,
	s *api.Service,
	m *api.Method,
	mAnn *methodAnnotations,
	c *codec,
) ([]methodSignatureAnnotation, bool) {
	rawSigs := m.RawMethodSignatures()
	if len(rawSigs) == 0 || m.InputType() == nil {
		return nil, false
	}
	seenUIDs := make(map[string]bool, len(rawSigs))
	var out []methodSignatureAnnotation
	usesDeprecated := false

	for _, rawSig := range rawSigs {
		var fields []*api.Field
		var params []methodSignatureParam
		var paramTypes []string
		fieldDeprecated := false
		valid := true

		for rawParam := range strings.SplitSeq(rawSig, ",") {
			name := strings.TrimSpace(rawParam)
			if name == "" {
				continue
			}
			field := findFieldByName(m.InputType(), name)
			if field == nil {
				valid = false
				break
			}
			if field.Deprecated() {
				fieldDeprecated = true
			}
			fields = append(fields, field)
			params = append(params, buildSignatureParam(field))
			paramTypes = append(paramTypes, cppSignatureParamType(field))
		}
		if !valid {
			continue
		}
		uid := strings.Join(paramTypes, ", ")
		if seenUIDs[uid] {
			continue
		}
		seenUIDs[uid] = true
		if isOmittedMethodSignature(c.OmittedRPCs, s.Name(), m.Name(), paramTypes) {
			continue
		}
		if fieldDeprecated {
			usesDeprecated = true
		}
		comments := formatMethodComments(
			m,
			fields,
			c.MethodCommentSubstitutions,
			c.ParameterCommentSubstitutions,
			model,
			mAnn.Service.IsDiscovery,
			c.PaginationOverrides,
		)
		out = append(out, methodSignatureAnnotation{
			Method:    mAnn,
			Params:    params,
			HasParams: len(params) > 0,
			Comments:  comments,
		})
	}
	return out, usesDeprecated
}

func buildSignatureParam(field *api.Field) methodSignatureParam {
	p := methodSignatureParam{
		Name: fieldAccessorName(field.Name()),
	}
	if field.Map() && field.MapType() != nil {
		p.IsMap = true
		p.IsByConstRef = true
		p.MapKeyType = cppTypeToString(field.MapType().Key())
		p.MapValType = cppTypeToString(field.MapType().Value())
		return p
	}
	if field.Repeated() {
		p.IsRepeated = true
		p.IsByConstRef = true
		p.CppType = cppTypeToString(field)
		return p
	}
	switch field.Typez() {
	case api.TypezMessage, api.TypezGroup:
		p.IsMessage = true
		p.IsByConstRef = true
		p.CppType = cppTypeToString(field)
	case api.TypezString, api.TypezBytes:
		p.IsByConstRef = true
		p.CppType = cppTypeToString(field)
	default:
		p.CppType = cppTypeToString(field)
	}
	return p
}

func buildRestPathPieceAnnotations(pieces []restPathPiece) []restPathPieceAnnotation {
	if len(pieces) == 0 {
		return nil
	}
	out := make([]restPathPieceAnnotation, len(pieces))
	for i, p := range pieces {
		ann := restPathPieceAnnotation{
			IsFirst:       i == 0,
			Literal:       p.Literal,
			AccessorChain: p.AccessorChain,
		}
		switch p.Kind {
		case restPathLiteral:
			ann.IsLiteral = true
		case restPathAPIVersion:
			ann.IsAPIVersion = true
		case restPathMultiSegmentVar:
			ann.IsMultiSegment = true
		}
		out[i] = ann
	}
	return out
}

func buildRestQueryParamAnnotations(params []queryParameter) []restQueryParamAnnotation {
	if len(params) == 0 {
		return nil
	}
	out := make([]restQueryParamAnnotation, len(params))
	for i, p := range params {
		out[i] = restQueryParamAnnotation{
			Name:          p.Name,
			AccessorName:  p.AccessorName,
			IsString:      p.Kind == queryParamString,
			IsBool:        p.Kind == queryParamBool,
			CheckPresence: p.CheckPresence,
			IsWrapper:     p.IsWrapper,
		}
	}
	return out
}

func buildRoutingGroupAnnotations(groups []routingGroup, reqType string) []routingGroupAnnotation {
	if len(groups) == 0 {
		return nil
	}
	out := make([]routingGroupAnnotation, len(groups))
	usedVars := make(map[string]int, len(groups))
	for i, g := range groups {
		allMatchAll := true
		variants := make([]routingVariantAnnotation, len(g.Variants))
		for j, v := range g.Variants {
			isMatchAll := v.Pattern == "(.*)"
			if !isMatchAll {
				allMatchAll = false
			}
			variants[j] = routingVariantAnnotation{
				Key:            g.Key,
				RequestCppType: reqType,
				AccessorChain:  v.AccessorChain,
				Pattern:        v.Pattern,
				IsFirst:        j == 0,
				IsMatchAll:     isMatchAll,
			}
		}
		out[i] = routingGroupAnnotation{
			Key:            g.Key,
			VarName:        sanitizeRoutingVarName(g.Key, usedVars),
			EncodedKey:     urlEncode(g.Key),
			RequestCppType: reqType,
			AllMatchAll:    allMatchAll,
			Variants:       variants,
		}
	}
	return out
}

func sanitizeRoutingVarName(key string, used map[string]int) string {
	var b strings.Builder
	b.Grow(len(key))
	for i := range len(key) {
		ch := key[i]
		if isUpperASCII(ch) || isLowerASCII(ch) || isDigitASCII(ch) || ch == '_' {
			b.WriteByte(ch)
		} else {
			b.WriteByte('_')
		}
	}
	base := b.String()
	if base == "" || isDigitASCII(base[0]) {
		base = "_" + base
	}
	candidate := base
	for n := 2; used[candidate] > 0; n++ {
		candidate = fmt.Sprintf("%s_%d", base, n)
	}
	used[candidate] = 1
	return candidate
}
