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
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

var errUnknownOperationService = errors.New("unknown google.cloud.operation_service")

type longrunningMethodInfo struct {
	IsGRPC                     bool
	IsHTTP                     bool
	MetadataUsedAsResponse     bool
	OperationCppType           string
	MetadataCppType            string
	ResponseCppType            string
	DeducedResponseProtoName   string
	DeducedResponseCppType     string
	DeducedResponseDoxygenLink string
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
	ClangFormatOffSetFields    bool
	GetOperationPathPieces     []longrunningPathPiece
	GetOperationVerb           string
	CancelOperationPathPieces  []longrunningPathPiece
	CancelOperationVerb        string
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

func isLongrunningMetadataTypeUsedAsResponse(method *api.Method) bool {
	return isGRPCLongrunningOperation(method) &&
		protoFullName(method.OperationInfo().ResponseTypeID()) == "google.protobuf.Empty"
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
		metaName, metaMsg := qualifyLongrunningMessage(method, model, opInfo.MetadataTypeID())
		respName, respMsg := qualifyLongrunningMessage(method, model, opInfo.ResponseTypeID())
		info.IsGRPC = true
		info.MetadataUsedAsResponse = protoFullName(opInfo.ResponseTypeID()) == "google.protobuf.Empty"
		info.MetadataCppType = protoNameToCppName(metaName)
		info.ResponseCppType = protoNameToCppName(respName)

		deducedName, deducedMsg := respName, respMsg
		if info.MetadataUsedAsResponse {
			deducedName, deducedMsg = metaName, metaMsg
		}
		info.DeducedResponseProtoName = deducedName
		info.DeducedResponseCppType = protoNameToCppName(deducedName)
		info.DeducedResponseDoxygenLink = longrunningDoxygenLink(model, deducedName, deducedMsg)
		return info
	}

	outMsg := method.OutputType()
	outFullName := protoFullName(outMsg.ID())
	info.IsHTTP = true
	info.ResponseCppType = protoNameToCppName(outFullName)
	info.DeducedResponseProtoName = outFullName
	info.DeducedResponseCppType = protoNameToCppName(outFullName)
	info.DeducedResponseDoxygenLink = longrunningDoxygenLink(model, outFullName, outMsg)
	return info
}

func analyzeLongrunningService(methods []*api.Method) (*longrunningServiceInfo, error) {
	for _, method := range methods {
		if isGRPCLongrunningOperation(method) {
			pieces := []longrunningPathPiece{
				{Kind: lroPathAPIVersion, Value: "v1"},
				{Kind: lroPathMultiSegmentRequestField, Value: "name"},
			}
			return &longrunningServiceInfo{
				IsGRPC:                     true,
				IncludeHeader:              "google/longrunning/operations.pb.h",
				ResponseCppType:            "google::longrunning::Operation",
				GetOperationRequestType:    "google::longrunning::GetOperationRequest",
				CancelOperationRequestType: "google::longrunning::CancelOperationRequest",
				GetOperationPathPieces:     pieces,
				CancelOperationPathPieces:  pieces,
				CancelOperationVerb:        "cancel",
			}, nil
		}
		if isHTTPLongrunningOperation(method) {
			return buildHTTPLongrunningServiceInfo(method)
		}
	}
	return nil, nil
}

func buildHTTPLongrunningServiceInfo(method *api.Method) (*longrunningServiceInfo, error) {
	respCpp := ""
	if method.OutputType() != nil {
		respCpp = protoNameToCppName(method.OutputType().ID())
	}
	opSvc := method.OperationService()
	switch opSvc {
	case "GlobalOperations":
		pieces := []longrunningPathPiece{
			{Kind: lroPathLiteral, Value: "compute"},
			{Kind: lroPathAPIVersion, Value: "v1"},
			{Kind: lroPathLiteral, Value: "projects"},
			{Kind: lroPathRequestField, Value: "project"},
			{Kind: lroPathLiteral, Value: "global"},
			{Kind: lroPathLiteral, Value: "operations"},
			{Kind: lroPathRequestField, Value: "operation"},
		}
		return &longrunningServiceInfo{
			IsHTTP:                     true,
			OperationService:           opSvc,
			IncludeHeader:              "google/cloud/compute/global_operations/v1/global_operations.pb.h",
			ResponseCppType:            respCpp,
			GetOperationRequestType:    "google::cloud::cpp::compute::global_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::global_operations::v1::DeleteOperationRequest",
			OperationFieldNames:        []string{"project", "operation"},
			GetOperationPathPieces:     pieces,
			CancelOperationPathPieces:  pieces,
		}, nil
	case "GlobalOrganizationOperations":
		pieces := []longrunningPathPiece{
			{Kind: lroPathLiteral, Value: "compute"},
			{Kind: lroPathAPIVersion, Value: "v1"},
			{Kind: lroPathLiteral, Value: "locations"},
			{Kind: lroPathLiteral, Value: "global"},
			{Kind: lroPathLiteral, Value: "operations"},
			{Kind: lroPathRequestField, Value: "operation"},
		}
		return &longrunningServiceInfo{
			IsHTTP:                     true,
			OperationService:           opSvc,
			IncludeHeader:              "google/cloud/compute/global_organization_operations/v1/global_organization_operations.pb.h",
			ResponseCppType:            respCpp,
			GetOperationRequestType:    "google::cloud::cpp::compute::global_organization_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::global_organization_operations::v1::DeleteOperationRequest",
			OperationFieldNames:        []string{"operation"},
			ClangFormatOffSetFields:    true,
			GetOperationPathPieces:     pieces,
			CancelOperationPathPieces:  pieces,
		}, nil
	case "RegionOperations":
		pieces := []longrunningPathPiece{
			{Kind: lroPathLiteral, Value: "compute"},
			{Kind: lroPathAPIVersion, Value: "v1"},
			{Kind: lroPathLiteral, Value: "projects"},
			{Kind: lroPathRequestField, Value: "project"},
			{Kind: lroPathLiteral, Value: "regions"},
			{Kind: lroPathRequestField, Value: "region"},
			{Kind: lroPathLiteral, Value: "operations"},
			{Kind: lroPathRequestField, Value: "operation"},
		}
		return &longrunningServiceInfo{
			IsHTTP:                     true,
			OperationService:           opSvc,
			IncludeHeader:              "google/cloud/compute/region_operations/v1/region_operations.pb.h",
			ResponseCppType:            respCpp,
			GetOperationRequestType:    "google::cloud::cpp::compute::region_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::region_operations::v1::DeleteOperationRequest",
			OperationFieldNames:        []string{"project", "region", "operation"},
			GetOperationPathPieces:     pieces,
			CancelOperationPathPieces:  pieces,
		}, nil
	case "ZoneOperations":
		pieces := []longrunningPathPiece{
			{Kind: lroPathLiteral, Value: "compute"},
			{Kind: lroPathAPIVersion, Value: "v1"},
			{Kind: lroPathLiteral, Value: "projects"},
			{Kind: lroPathRequestField, Value: "project"},
			{Kind: lroPathLiteral, Value: "zones"},
			{Kind: lroPathRequestField, Value: "zone"},
			{Kind: lroPathLiteral, Value: "operations"},
			{Kind: lroPathRequestField, Value: "operation"},
		}
		return &longrunningServiceInfo{
			IsHTTP:                     true,
			OperationService:           opSvc,
			IncludeHeader:              "google/cloud/compute/zone_operations/v1/zone_operations.pb.h",
			ResponseCppType:            respCpp,
			GetOperationRequestType:    "google::cloud::cpp::compute::zone_operations::v1::GetOperationRequest",
			CancelOperationRequestType: "google::cloud::cpp::compute::zone_operations::v1::DeleteOperationRequest",
			OperationFieldNames:        []string{"project", "zone", "operation"},
			GetOperationPathPieces:     pieces,
			CancelOperationPathPieces:  pieces,
		}, nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnknownOperationService, opSvc)
	}
}

func qualifyLongrunningMessage(method *api.Method, model *api.API, rawType string) (string, *api.Message) {
	name := protoFullName(rawType)
	if name == "" || model == nil {
		return name, nil
	}
	if msg := model.Message("." + name); msg != nil {
		return protoFullName(msg.ID()), msg
	}
	pkg := methodPackage(method)
	if pkg != "" && !strings.Contains(name, ".") {
		fq := pkg + "." + name
		if msg := model.Message("." + fq); msg != nil {
			return protoFullName(msg.ID()), msg
		}
	}
	return name, nil
}

func longrunningDoxygenLink(model *api.API, fullName string, msg *api.Message) string {
	if msg != nil {
		if file, line, ok := sourceLocationForMessage(model, msg); ok {
			return formatDoxygenLink(msg.ID(), file, line)
		}
	}
	if model != nil && fullName != "" {
		if file, line, ok := model.SourceLocation(fullName); ok {
			return formatDoxygenLink(fullName, file, line)
		}
	}
	return protoNameToCppName(fullName)
}
