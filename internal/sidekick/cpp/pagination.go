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

	"github.com/googleapis/librarian/internal/sidekick/api"
)

var errInvalidPaginationOrder = errors.New("repeated field in paginated response must be first appearing and lowest field number")

type paginationStyle int

const (
	paginationAIP4233 paginationStyle = iota
	paginationAlternate
	paginationBigQuery
)

type paginationInfo struct {
	Style              paginationStyle
	FieldName          string
	ItemMessage        *api.Message
	MapKeyField        *api.Field
	IsString           bool
	RangeOutputCppType string
	DoxygenLink        string
}

type bigQueryPaginationTarget struct {
	fieldName   string
	messageName string
}

var bigQueryPaginationTargets = []bigQueryPaginationTarget{
	{fieldName: "jobs", messageName: "google.cloud.bigquery.v2.ListFormatJob"},
	{fieldName: "datasets", messageName: "google.cloud.bigquery.v2.ListFormatDataset"},
	{fieldName: "models", messageName: "google.cloud.bigquery.v2.Model"},
	{fieldName: "rows", messageName: "google.protobuf.Struct"},
	{fieldName: "tables", messageName: "google.cloud.bigquery.v2.ListFormatTable"},
}

func isPaginated(method *api.Method) bool {
	info, err := determinePagination(method, nil)
	return err == nil && info != nil
}

func determinePagination(method *api.Method, model *api.API) (*paginationInfo, error) {
	if method == nil || method.InputType() == nil || method.OutputType() == nil || isStreaming(method) {
		return nil, nil
	}
	info, err := determineAIP4233Pagination(method, model)
	if err != nil || info != nil {
		return info, err
	}
	if info := determineAlternatePagination(method, model); info != nil {
		return info, nil
	}
	return determineBigQueryPagination(method, model), nil
}

func determineAIP4233Pagination(method *api.Method, model *api.API) (*paginationInfo, error) {
	req := method.InputType()
	resp := method.OutputType()
	if !hasFieldOfType(req, "page_size", api.TypezInt32) ||
		!hasFieldOfType(req, "page_token", api.TypezString) ||
		!hasFieldOfType(resp, "next_page_token", api.TypezString) {
		return nil, nil
	}
	var repeatedMessages []*api.Field
	var repeatedStrings []*api.Field
	for _, f := range resp.Fields() {
		if f.Repeated() && f.Typez() == api.TypezMessage && f.MessageType() != nil {
			repeatedMessages = append(repeatedMessages, f)
		}
		if f.Repeated() && f.Typez() == api.TypezString {
			repeatedStrings = append(repeatedStrings, f)
		}
	}
	if len(repeatedMessages) == 0 {
		if len(repeatedStrings) != 1 {
			return nil, nil
		}
		return &paginationInfo{
			Style:              paginationAIP4233,
			FieldName:          repeatedStrings[0].Name(),
			IsString:           true,
			RangeOutputCppType: "std::string",
			DoxygenLink:        "std::string",
		}, nil
	}
	first := repeatedMessages[0]
	for _, f := range repeatedMessages[1:] {
		if f.Number() < first.Number() {
			return nil, fmt.Errorf("%w: %s", errInvalidPaginationOrder, protoFullName(method.ID()))
		}
	}
	return buildMessagePaginationInfo(paginationAIP4233, first.Name(), first.MessageType(), nil, model), nil
}

func determineAlternatePagination(method *api.Method, model *api.API) *paginationInfo {
	req := method.InputType()
	resp := method.OutputType()
	if !hasFieldOfType(req, "max_results", api.TypezUint32) ||
		!hasFieldOfType(req, "page_token", api.TypezString) ||
		!hasFieldOfType(resp, "next_page_token", api.TypezString) {
		return nil
	}
	items := findFieldByName(resp, "items")
	if items == nil {
		return nil
	}
	if items.Map() && items.MapType() != nil && items.MapType().Value() != nil && items.MapType().Value().MessageType() != nil {
		return buildMessagePaginationInfo(
			paginationAlternate,
			items.Name(),
			items.MapType().Value().MessageType(),
			items.MapType().Key(),
			model,
		)
	}
	if items.Repeated() && items.Typez() == api.TypezMessage && items.MessageType() != nil {
		return buildMessagePaginationInfo(paginationAlternate, items.Name(), items.MessageType(), nil, model)
	}
	return nil
}

func determineBigQueryPagination(method *api.Method, model *api.API) *paginationInfo {
	req := method.InputType()
	resp := method.OutputType()
	hasMaxResults := hasFieldOfType(req, "max_results", api.TypezUint32) ||
		hasFieldOfMessage(req, "max_results", "google.protobuf.UInt32Value", "google.protobuf.Int32Value")
	if !hasMaxResults ||
		!hasFieldOfType(req, "page_token", api.TypezString) ||
		!hasFieldOfType(resp, "next_page_token", api.TypezString) {
		return nil
	}
	for _, target := range bigQueryPaginationTargets {
		if !hasFieldOfMessage(resp, target.fieldName, target.messageName) {
			continue
		}
		items := findFieldByName(resp, target.fieldName)
		if items == nil || !items.Repeated() {
			return nil
		}
		return buildMessagePaginationInfo(paginationBigQuery, items.Name(), items.MessageType(), nil, model)
	}
	return nil
}

func hasFieldOfMessage(msg *api.Message, fieldName string, messageNames ...string) bool {
	f := findFieldByName(msg, fieldName)
	if f == nil || f.Typez() != api.TypezMessage || f.MessageType() == nil {
		return false
	}
	return slices.Contains(messageNames, protoFullName(f.MessageType().ID()))
}

func buildMessagePaginationInfo(
	style paginationStyle,
	fieldName string,
	itemMsg *api.Message,
	mapKey *api.Field,
	model *api.API,
) *paginationInfo {
	itemCpp := protoNameToCppName(itemMsg.ID())
	rangeCpp := itemCpp
	if mapKey != nil {
		rangeCpp = "std::pair<" + cppTypeToString(mapKey) + ", " + itemCpp + ">"
	}
	link := itemCpp
	if file, line, ok := sourceLocationForMessage(model, itemMsg); ok {
		link = formatDoxygenLink(itemMsg.ID(), file, line)
	}
	return &paginationInfo{
		Style:              style,
		FieldName:          fieldName,
		ItemMessage:        itemMsg,
		MapKeyField:        mapKey,
		RangeOutputCppType: rangeCpp,
		DoxygenLink:        link,
	}
}
