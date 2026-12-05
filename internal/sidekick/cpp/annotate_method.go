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

type methodAnnotations struct {
	Service            *serviceAnnotations
	Name               string
	NameSnake          string
	RequestCppType     string
	ResponseCppType    string
	IsResponseEmpty    bool
	IsStreaming        bool
	IsNonStreaming     bool
	IsStreamingRead    bool
	IsStreamingWrite   bool
	IsBidirStreaming   bool
	IsPaginated        bool
	Pagination         *paginationInfo
	IsLongrunning      bool
	Longrunning        *longrunningMethodInfo
	Idempotency        string
	IsSetIamPolicy     bool
	RequestIDFieldName string
	HasRequestID       bool
	Deprecated         bool
}

func (c *codec) annotateMethod(model *api.API, m *api.Method, sAnn *serviceAnnotations) error {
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
	isSetIam := m.InputType() != nil && m.OutputType() != nil &&
		protoFullName(m.InputType().ID()) == "google.iam.v1.SetIamPolicyRequest" &&
		protoFullName(m.OutputType().ID()) == "google.iam.v1.Policy"

	m.SetAnnotations(&methodAnnotations{
		Service:            sAnn,
		Name:               m.Name(),
		NameSnake:          camelCaseToSnakeCase(m.Name()),
		RequestCppType:     reqType,
		ResponseCppType:    respType,
		IsResponseEmpty:    isResponseTypeEmpty(m),
		IsStreaming:        streaming,
		IsNonStreaming:     !streaming,
		IsStreamingRead:    isStreamingRead(m),
		IsStreamingWrite:   isStreamingWrite(m),
		IsBidirStreaming:   isBidirStreaming(m),
		IsPaginated:        pageInfo != nil,
		Pagination:         pageInfo,
		IsLongrunning:      lroInfo != nil,
		Longrunning:        lroInfo,
		Idempotency:        idem,
		IsSetIamPolicy:     isSetIam,
		RequestIDFieldName: reqIDField,
		HasRequestID:       reqIDField != "",
		Deprecated:         m.Deprecated(),
	})
	return nil
}
