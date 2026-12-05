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

import "github.com/googleapis/librarian/internal/sidekick/api"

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

type methodAnnotations struct {
	Service              *serviceAnnotations
	Name                 string
	NameSnake            string
	GrpcStubMember       string
	RequestCppType       string
	ResponseCppType      string
	IsResponseEmpty      bool
	IsStreaming          bool
	IsNonStreaming       bool
	IsStreamingRead      bool
	IsStreamingWrite     bool
	IsBidirStreaming     bool
	IsAlwaysAsync        bool
	IsPaginated          bool
	Pagination           *paginationInfo
	IsLongrunning        bool
	Longrunning          *longrunningMethodInfo
	IsPlainUnary         bool
	IsAsyncImplMethod    bool
	Idempotency          string
	IsSetIamPolicy       bool
	RequestIDFieldName   string
	HasRequestID         bool
	ExplicitRouting      []routingGroupAnnotation
	HasExplicitRouting   bool
	ExplicitRoutingCount int
	ImplicitRouting      []implicitRoutingParam
	HasImplicitRouting   bool
	Deprecated           bool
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

func (c *codec) annotateMethod(model *api.API, s *api.Service, m *api.Method, sAnn *serviceAnnotations) error {
	reqType := ""
	if m.InputType() != nil {
		reqType = protoNameToCppName(m.InputType().ID())
	}
	respType := ""
	if m.OutputType() != nil {
		respType = protoNameToCppName(m.OutputType().ID())
	}
	pageInfo, err := determinePagination(m, model)
	if err != nil {
		return err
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
		protoFullName(m.InputType().ID()) == "google.iam.v1.SetIamPolicyRequest" &&
		protoFullName(m.OutputType().ID()) == "google.iam.v1.Policy"

	stubMember := "grpc_stub_"
	if mixinStub, ok := mixinStubForMethod(s, m); ok {
		stubMember = mixinStub.StubName + "_"
	}

	rawExplicit, err := parseExplicitRouting(m)
	if err != nil {
		return err
	}
	explicitGroups := buildRoutingGroupAnnotations(rawExplicit, reqType)

	rawImplicit, err := extractImplicitRouting(m)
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

	m.SetAnnotations(&methodAnnotations{
		Service:              sAnn,
		Name:                 m.Name(),
		NameSnake:            camelCaseToSnakeCase(m.Name()),
		GrpcStubMember:       stubMember,
		RequestCppType:       reqType,
		ResponseCppType:      respType,
		IsResponseEmpty:      isResponseTypeEmpty(m),
		IsStreaming:          streaming,
		IsNonStreaming:       !streaming,
		IsStreamingRead:      streamingRead,
		IsStreamingWrite:     streamingWrite,
		IsBidirStreaming:     bidir,
		IsAlwaysAsync:        bidir || lroInfo != nil,
		IsPaginated:          pageInfo != nil,
		Pagination:           pageInfo,
		IsLongrunning:        lroInfo != nil,
		Longrunning:          lroInfo,
		IsPlainUnary:         !streaming && lroInfo == nil && pageInfo == nil,
		IsAsyncImplMethod:    !streamingRead && !streamingWrite,
		Idempotency:          idem,
		IsSetIamPolicy:       isSetIam,
		RequestIDFieldName:   reqIDField,
		HasRequestID:         reqIDField != "",
		ExplicitRouting:      explicitGroups,
		HasExplicitRouting:   len(explicitGroups) > 0,
		ExplicitRoutingCount: len(explicitGroups),
		ImplicitRouting:      implicitParams,
		HasImplicitRouting:   len(implicitParams) > 0,
		Deprecated:           m.Deprecated(),
	})
	return nil
}

func buildRoutingGroupAnnotations(groups []routingGroup, reqType string) []routingGroupAnnotation {
	if len(groups) == 0 {
		return nil
	}
	out := make([]routingGroupAnnotation, len(groups))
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
			EncodedKey:     urlEncode(g.Key),
			RequestCppType: reqType,
			AllMatchAll:    allMatchAll,
			Variants:       variants,
		}
	}
	return out
}
