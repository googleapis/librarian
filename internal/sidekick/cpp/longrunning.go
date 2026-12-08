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
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

const defaultLRODocumentationURL = "https://google.aip.dev/151"

var (
	errUnknownOperationService = errors.New("unknown google.cloud.operation_service")
	errMixedLongrunningTypes   = errors.New("service mixes incompatible longrunning operation types")
)

type longrunningMethodInfo struct {
	IsGRPC                   bool
	MetadataUsedAsResponse   bool
	OperationCppType         string
	MetadataCppType          string
	ResponseCppType          string
	DeducedResponseProtoName string
}

func (l *longrunningMethodInfo) IsHTTP() bool {
	return l != nil && !l.IsGRPC
}

func (l *longrunningMethodInfo) DeducedResponseCppType() string {
	if l == nil {
		return ""
	}
	return protoNameToCppName(l.DeducedResponseProtoName)
}

type longrunningPathPieceKind int

const (
	lroPathLiteral longrunningPathPieceKind = iota
	lroPathAPIVersion
	lroPathRequestField
	lroPathMultiSegmentRequestField
)

type longrunningPathPiece struct {
	Kind  longrunningPathPieceKind
	Value string
}

type longrunningServiceInfo struct {
	IsGRPC                     bool
	IsHTTP                     bool
	OperationService           string
	IncludeHeader              string
	ResponseCppType            string
	GetOperationRequestType    string
	CancelOperationRequestType string
	OperationFieldNames        []string
	GetOperationPathPieces     []longrunningPathPiece
	GetOperationVerb           string
	CancelOperationPathPieces  []longrunningPathPiece
	CancelOperationVerb        string
	DocumentationURL           string
}

func isGRPCLongrunningOperation(method *api.Method) bool {
	return method != nil &&
		method.OutputType() != nil &&
		protoFullName(method.OutputType().ID()) == "google.longrunning.Operation" &&
		method.OperationInfo() != nil
}

func isHTTPLongrunningOperation(method *api.Method) bool {
	return method != nil && method.OperationService() != ""
}

func isLongrunningOperation(method *api.Method) bool {
	return isGRPCLongrunningOperation(method) || isHTTPLongrunningOperation(method)
}

func analyzeLongrunningMethod(method *api.Method, model *api.API) *longrunningMethodInfo {
	if !isLongrunningOperation(method) || method.OutputType() == nil {
		return nil
	}
	info := &longrunningMethodInfo{
		OperationCppType: protoNameToCppName(method.OutputType().ID()),
	}
	if isGRPCLongrunningOperation(method) {
		opInfo := method.OperationInfo()
		metaName := qualifyLongrunningMessage(method, model, opInfo.MetadataTypeID())
		respName := qualifyLongrunningMessage(method, model, opInfo.ResponseTypeID())
		info.IsGRPC = true
		info.MetadataUsedAsResponse = protoFullName(opInfo.ResponseTypeID()) == "google.protobuf.Empty"
		info.MetadataCppType = protoNameToCppName(metaName)
		info.ResponseCppType = protoNameToCppName(respName)

		deducedName := respName
		if info.MetadataUsedAsResponse {
			deducedName = metaName
		}
		info.DeducedResponseProtoName = deducedName
		return info
	}

	outMsg := method.OutputType()
	outFullName := protoFullName(outMsg.ID())
	info.ResponseCppType = protoNameToCppName(outFullName)
	info.DeducedResponseProtoName = outFullName
	return info
}

func analyzeLongrunningService(
	methods []*api.Method,
	model *api.API,
	httpOpServices map[string]*config.CppHTTPOperationService,
) (*longrunningServiceInfo, error) {
	var grpcLRO *api.Method
	var httpLRO *api.Method
	for _, method := range methods {
		if isGRPCLongrunningOperation(method) {
			if httpLRO != nil {
				return nil, errMixedLongrunningTypes
			}
			if grpcLRO == nil {
				grpcLRO = method
			}
			continue
		}
		if isHTTPLongrunningOperation(method) {
			if grpcLRO != nil {
				return nil, errMixedLongrunningTypes
			}
			if httpLRO == nil {
				httpLRO = method
			} else if method.OperationService() != httpLRO.OperationService() {
				return nil, fmt.Errorf("%w: %q vs %q", errMixedLongrunningTypes, httpLRO.OperationService(), method.OperationService())
			}
		}
	}
	if grpcLRO != nil {
		return buildGRPCLongrunningServiceInfo(grpcLRO, methods)
	}
	if httpLRO != nil {
		return buildHTTPLongrunningServiceInfo(httpLRO, model, httpOpServices)
	}
	return nil, nil
}

func buildGRPCLongrunningServiceInfo(lroMethod *api.Method, methods []*api.Method) (*longrunningServiceInfo, error) {
	var getPieces, cancelPieces []longrunningPathPiece
	var getVerb, cancelVerb string
	for _, m := range methods {
		if m == nil || protoFullName(m.SourceServiceID()) != mixinOperationsService {
			continue
		}
		rule := effectiveHTTPRule(m)
		if rule == nil {
			continue
		}
		switch m.Name() {
		case "GetOperation":
			pieces, verb, _, err := operationPathFromTemplate(rule.Path)
			if err != nil {
				return nil, err
			}
			getPieces, getVerb = pieces, verb
		case "CancelOperation":
			pieces, verb, _, err := operationPathFromTemplate(rule.Path)
			if err != nil {
				return nil, err
			}
			cancelPieces, cancelVerb = pieces, verb
		}
	}
	fallbackVer := "v1"
	if rule := effectiveHTTPRule(lroMethod); rule != nil {
		if ver := apiVersionFromURLPattern(rule.Path); ver != "" {
			fallbackVer = ver
		}
	}
	defaultPieces := []longrunningPathPiece{
		{Kind: lroPathAPIVersion, Value: fallbackVer},
		{Kind: lroPathMultiSegmentRequestField, Value: "name"},
	}
	if len(getPieces) == 0 {
		getPieces = defaultPieces
	}
	if len(cancelPieces) == 0 {
		cancelPieces = defaultPieces
		cancelVerb = "cancel"
	}
	return &longrunningServiceInfo{
		IsGRPC:                     true,
		IncludeHeader:              "google/longrunning/operations.pb.h",
		ResponseCppType:            "google::longrunning::Operation",
		GetOperationRequestType:    "google::longrunning::GetOperationRequest",
		CancelOperationRequestType: "google::longrunning::CancelOperationRequest",
		GetOperationPathPieces:     getPieces,
		GetOperationVerb:           getVerb,
		CancelOperationPathPieces:  cancelPieces,
		CancelOperationVerb:        cancelVerb,
		DocumentationURL:           defaultLRODocumentationURL,
	}, nil
}

func buildHTTPLongrunningServiceInfo(
	method *api.Method,
	model *api.API,
	httpOpServices map[string]*config.CppHTTPOperationService,
) (*longrunningServiceInfo, error) {
	respCpp := ""
	if method.OutputType() != nil {
		respCpp = protoNameToCppName(method.OutputType().ID())
	}
	opSvc := method.OperationService()
	if cfg, ok := lookupHTTPOperationService(httpOpServices, opSvc); ok {
		pieces, verb, fieldNames, err := operationPathFromTemplate(cfg.OperationPathTemplate)
		if err != nil {
			return nil, fmt.Errorf("operation service %q: %w", opSvc, err)
		}
		docURL := cfg.DocumentationURL
		if docURL == "" {
			docURL = defaultLRODocumentationURL
		}
		return &longrunningServiceInfo{
			IsHTTP:                     true,
			OperationService:           opSvc,
			IncludeHeader:              cfg.IncludeHeader,
			ResponseCppType:            respCpp,
			GetOperationRequestType:    cfg.GetOperationRequestType,
			CancelOperationRequestType: cfg.CancelOperationRequestType,
			OperationFieldNames:        fieldNames,
			GetOperationPathPieces:     pieces,
			GetOperationVerb:           verb,
			CancelOperationPathPieces:  slices.Clone(pieces),
			CancelOperationVerb:        verb,
			DocumentationURL:           docURL,
		}, nil
	}
	if info, ok, err := buildHTTPLROFromModel(opSvc, respCpp, model); err != nil {
		return nil, err
	} else if ok {
		return info, nil
	}
	return nil, fmt.Errorf("%w: %q", errUnknownOperationService, opSvc)
}

func lookupHTTPOperationService(m map[string]*config.CppHTTPOperationService, opSvc string) (*config.CppHTTPOperationService, bool) {
	if len(m) == 0 {
		return nil, false
	}
	if cfg, ok := m[opSvc]; ok && cfg != nil {
		return cfg, true
	}
	trimmed := protoFullName(opSvc)
	if cfg, ok := m[trimmed]; ok && cfg != nil {
		return cfg, true
	}
	return nil, false
}

func buildHTTPLROFromModel(opSvc, respCpp string, model *api.API) (*longrunningServiceInfo, bool, error) {
	if model == nil {
		return nil, false, nil
	}
	trimmed := protoFullName(opSvc)
	var targetSvc *api.Service
	for _, svc := range model.Services() {
		if svc != nil && (svc.Name() == trimmed || protoFullName(svc.ID()) == trimmed) {
			targetSvc = svc
			break
		}
	}
	if targetSvc == nil {
		return nil, false, nil
	}
	getMethod := findMethodByNames(targetSvc, "GetOperation", "Get")
	cancelMethod := findMethodByNames(targetSvc, "DeleteOperation", "CancelOperation", "Delete", "Cancel")
	if getMethod == nil || cancelMethod == nil || getMethod.InputType() == nil || cancelMethod.InputType() == nil {
		return nil, false, nil
	}
	getRule := effectiveHTTPRule(getMethod)
	if getRule == nil {
		return nil, false, nil
	}
	getPieces, getVerb, fieldNames, err := operationPathFromTemplate(getRule.Path)
	if err != nil {
		return nil, false, fmt.Errorf("operation service %q: %w", opSvc, err)
	}
	cancelPieces, cancelVerb := getPieces, getVerb
	if cancelRule := effectiveHTTPRule(cancelMethod); cancelRule != nil {
		var err error
		cancelPieces, cancelVerb, _, err = operationPathFromTemplate(cancelRule.Path)
		if err != nil {
			return nil, false, fmt.Errorf("operation service %q: %w", opSvc, err)
		}
	}
	protoFile := targetSvc.SourceFile()
	if protoFile == "" {
		protoFile = getMethod.InputType().SourceFile()
	}
	return &longrunningServiceInfo{
		IsHTTP:                     true,
		OperationService:           opSvc,
		IncludeHeader:              protoFileToHeaderPath(protoFile, false),
		ResponseCppType:            respCpp,
		GetOperationRequestType:    protoNameToCppName(getMethod.InputType().ID()),
		CancelOperationRequestType: protoNameToCppName(cancelMethod.InputType().ID()),
		OperationFieldNames:        fieldNames,
		GetOperationPathPieces:     getPieces,
		GetOperationVerb:           getVerb,
		CancelOperationPathPieces:  cancelPieces,
		CancelOperationVerb:        cancelVerb,
		DocumentationURL:           defaultLRODocumentationURL,
	}, true, nil
}

func findMethodByNames(svc *api.Service, names ...string) *api.Method {
	for _, name := range names {
		for _, m := range svc.Methods() {
			if m != nil && m.Name() == name {
				return m
			}
		}
	}
	return nil
}

func operationPathFromTemplate(rawPath string) ([]longrunningPathPiece, string, []string, error) {
	parsed, err := parsePathTemplate(rawPath)
	if err != nil {
		return nil, "", nil, err
	}
	apiVersion := apiVersionFromURLPattern(rawPath)
	pieces := make([]longrunningPathPiece, 0, len(parsed.Segments))
	var fieldNames []string
	for _, seg := range parsed.Segments {
		switch seg.Kind {
		case pathSegmentLiteral:
			kind := lroPathLiteral
			if apiVersion != "" && seg.Literal == apiVersion {
				kind = lroPathAPIVersion
			}
			pieces = append(pieces, longrunningPathPiece{
				Kind:  kind,
				Value: seg.Literal,
			})
		case pathSegmentVariable:
			kind := lroPathRequestField
			if isMultiSegmentVariable(seg) {
				kind = lroPathMultiSegmentRequestField
			}
			fieldName := fieldAccessorName(seg.FieldPath)
			pieces = append(pieces, longrunningPathPiece{
				Kind:  kind,
				Value: fieldName,
			})
			fieldNames = append(fieldNames, fieldName)
		}
	}
	return pieces, parsed.Verb, fieldNames, nil
}

func qualifyLongrunningMessage(method *api.Method, model *api.API, rawType string) string {
	name := protoFullName(rawType)
	if name == "" || model == nil {
		return name
	}
	if msg := model.Message("." + name); msg != nil {
		return protoFullName(msg.ID())
	}
	pkg := methodPackage(method)
	if pkg != "" && !strings.Contains(name, ".") {
		fq := pkg + "." + name
		if msg := model.Message("." + fq); msg != nil {
			return protoFullName(msg.ID())
		}
	}
	return name
}
