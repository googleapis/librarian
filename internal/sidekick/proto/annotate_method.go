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

package proto

import (
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

// MethodAnnotation holds the template view model for a Protobuf RPC method.
type MethodAnnotation struct {
	Name             string
	DocLines         []string
	InputType        string
	OutputType       string
	HTTPVerb         string
	HTTPPath         string
	HTTPBody         string
	MethodSignature  string
	OperationService string
}

type methodResult struct {
	annotation     *MethodAnnotation
	requestMessage *MessageAnnotation
}

func (c *codec) annotateMethod(
	model *api.API,
	svc *api.Service,
	m *api.Method,
	resourcePkg string,
	commonPkg string,
	descriptors *descriptorIndex,
) (*methodResult, error) {
	if m.PathInfo() == nil || len(m.PathInfo().Bindings()) == 0 {
		return nil, fmt.Errorf("method %s.%s: missing HTTP path binding", svc.Name(), m.Name())
	}
	binding := m.PathInfo().Bindings()[0]
	verb := strings.ToLower(binding.Verb())
	if verb == "" {
		return nil, fmt.Errorf("method %s.%s: missing HTTP verb", svc.Name(), m.Name())
	}
	httpPath, err := formatURLPath(binding.PathTemplate())
	if err != nil {
		return nil, fmt.Errorf("method %s.%s: %w", svc.Name(), m.Name(), err)
	}

	formattedName := formatMethodName(model, svc, m.Name())
	hasParams := methodHasParameters(model, m)
	bodyField := methodBodyField(model, m)

	inputType := "google.protobuf.Empty"
	if hasParams {
		inputType = formattedName + "Request"
	}

	outputType := "google.protobuf.Empty"
	returnsOperation := false
	if !m.ReturnsEmpty() {
		outMsg := resolveMethodOutput(model, m)
		if outMsg == nil {
			return nil, fmt.Errorf("method %s.%s: unresolved output type %q", svc.Name(), m.Name(), m.OutputTypeID())
		}
		outputType = commonPkg + "." + outMsg.Name()
		returnsOperation = outMsg.Name() == "Operation"
	}

	var httpBody string
	var sigResourceFieldName string
	if hasParams && (verb == "post" || verb == "patch" || verb == "put") {
		if bodyField != nil {
			bodyMsg := resolveFieldMessageType(model, bodyField)
			if bodyMsg == nil {
				return nil, fmt.Errorf("method %s.%s: unresolved body type %q", svc.Name(), m.Name(), bodyField.TypezID())
			}
			resFieldName := formatRequestResourceFieldName(bodyMsg.Name())
			httpBody = resFieldName
			sigResourceFieldName = resFieldName
		} else {
			httpBody = "*"
		}
	}

	paramOrder := extractParameterOrder(m)
	var methodSignature string
	if len(paramOrder) > 0 {
		if verb == "patch" && !slices.Contains(paramOrder, "updateMask") && methodHasRawParam(model, m, "updateMask") {
			paramOrder = append(paramOrder, "updateMask")
		}
		if sigResourceFieldName != "" {
			paramOrder = append(paramOrder, sigResourceFieldName)
		}
		sigParts := make([]string, len(paramOrder))
		for i, p := range paramOrder {
			sigParts[i] = camelCaseToSnakeCase(strings.ReplaceAll(p, ".", "_"))
		}
		methodSignature = strings.Join(sigParts, ",")
	}

	var operationService string
	if returnsOperation && !slices.Contains(c.operationServices, capitalizeFirstLetter(svc.Name())) {
		operationService = resolveOperationService(paramOrder)
	}

	var docLines []string
	if m.Documentation() != "" {
		docLines = append(docLines, formatCommentBlock(rewriteRelativeLinks(m.Documentation()), 1)...)
	}
	docURL := fmt.Sprintf(
		"https://cloud.google.com/%s/docs/reference/rest/%s/%s/%s",
		model.Name(), model.Version(), svc.Name(), m.Name(),
	)
	docLines = append(docLines, formatCommentBlock(docURL, 1)...)

	ann := &MethodAnnotation{
		Name:             formattedName,
		DocLines:         docLines,
		InputType:        inputType,
		OutputType:       outputType,
		HTTPVerb:         verb,
		HTTPPath:         httpPath,
		HTTPBody:         httpBody,
		MethodSignature:  methodSignature,
		OperationService: operationService,
	}
	m.SetAnnotations(ann)

	var reqMsg *MessageAnnotation
	if hasParams {
		reqMsg, err = c.annotateRequestMessage(model, m, formattedName, resourcePkg, commonPkg, returnsOperation, descriptors)
		if err != nil {
			return nil, err
		}
	}

	return &methodResult{
		annotation:     ann,
		requestMessage: reqMsg,
	}, nil
}

func formatMethodName(model *api.API, svc *api.Service, rawMethodName string) string {
	capName := capitalizeFirstLetter(rawMethodName)
	switch capName {
	case "AggregatedList", "List":
		return capName + capitalizeFirstLetter(svc.Name())
	case "Delete", "Get", "Insert", "Patch", "Update":
		suffix := svc.Name()
		for _, other := range svc.Methods() {
			if other.Name() == "get" && !other.ReturnsEmpty() {
				if out := resolveMethodOutput(model, other); out != nil {
					suffix = out.Name()
				}
				break
			}
		}
		return capName + capitalizeFirstLetter(suffix)
	default:
		return capName
	}
}

func extractParameterOrder(m *api.Method) []string {
	sigs := m.Signatures()
	if len(sigs) == 0 {
		return nil
	}
	order := slices.Clone(sigs[0].Names())
	bodyFieldPath := ""
	if m.PathInfo() != nil {
		bodyFieldPath = m.PathInfo().BodyFieldPath()
	}
	if bodyFieldPath != "" && len(order) > 0 && order[len(order)-1] == bodyFieldPath {
		order = order[:len(order)-1]
	}
	return order
}

func methodHasRawParam(model *api.API, m *api.Method, rawName string) bool {
	input := resolveMethodInput(model, m)
	if input == nil {
		return false
	}
	bodyFieldPath := ""
	if m.PathInfo() != nil {
		bodyFieldPath = m.PathInfo().BodyFieldPath()
	}
	for _, f := range input.Fields() {
		if bodyFieldPath != "" && f.Name() == bodyFieldPath {
			continue
		}
		if f.Name() == rawName {
			return true
		}
	}
	return false
}

func resolveOperationService(paramOrder []string) string {
	switch {
	case slices.Contains(paramOrder, "zone"):
		return "ZoneOperations"
	case slices.Contains(paramOrder, "region"):
		return "RegionOperations"
	case slices.Contains(paramOrder, "project"):
		return "GlobalOperations"
	default:
		return "GlobalOrganizationOperations"
	}
}
