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
	"maps"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type schemaNode struct {
	msg               *api.Message
	needsType         map[string]bool
	needsProtobufType map[string]bool
	neededByResource  map[string]bool
}

type commonPartition struct {
	relPath     string
	resourceKey string
	messages    []*api.Message
	imports     []string
}

type servicePartition struct {
	service        *api.Service
	relPath        string
	imports        []string
	exportRelPath  string
	exportIncludes []string
}

type modelPartition struct {
	commonFiles       []*commonPartition
	serviceFiles      []*servicePartition
	fileByMessageName map[string]*commonPartition
}

// partitionModel builds the schema dependency graph, assigns top-level schema
// messages to common_%03d.proto files by resource usage signature, and computes
// imports for all common protos, service protos, and C++ export headers.
func partitionModel(model *api.API) *modelPartition {
	topLevel := topLevelSchemaMessages(model)
	topLevelByName := make(map[string]*api.Message, len(topLevel))
	nodes := make(map[string]*schemaNode, len(topLevel))
	for _, m := range topLevel {
		topLevelByName[m.Name()] = m
		nodes[m.Name()] = &schemaNode{
			msg:               m,
			needsType:         make(map[string]bool),
			needsProtobufType: make(map[string]bool),
			neededByResource:  make(map[string]bool),
		}
	}

	for _, m := range topLevel {
		visited := make(map[*api.Message]bool)
		collectMessageDeps(model, m, nodes[m.Name()], visited)
	}

	applyResourceLabels(model, nodes)

	commonByKey := make(map[string]*commonPartition)
	fileByMessageName := make(map[string]*commonPartition, len(topLevel))
	var commonFiles []*commonPartition
	nextIndex := 0
	for _, m := range topLevel {
		resourceKey := strings.Join(sortedBoolMapKeys(nodes[m.Name()].neededByResource), ":")
		cf, ok := commonByKey[resourceKey]
		if !ok {
			cf = &commonPartition{
				relPath:     commonProtoRelPath(model.Name(), model.Version(), nextIndex),
				resourceKey: resourceKey,
			}
			nextIndex++
			commonByKey[resourceKey] = cf
			commonFiles = append(commonFiles, cf)
		}
		cf.messages = append(cf.messages, m)
		fileByMessageName[m.Name()] = cf
	}

	for _, cf := range commonFiles {
		impSet := make(map[string]bool)
		for _, m := range cf.messages {
			node := nodes[m.Name()]
			for dep := range node.needsType {
				if depFile := fileByMessageName[dep]; depFile != nil && depFile.relPath != cf.relPath {
					impSet[depFile.relPath] = true
				}
			}
			for wkt := range node.needsProtobufType {
				if imp, ok := protobufWKTImport(wkt); ok {
					impSet[imp] = true
				}
			}
		}
		cf.imports = sortedBoolMapKeys(impSet)
	}

	services := model.Services()
	serviceFiles := make([]*servicePartition, 0, len(services))
	for _, svc := range services {
		impSet := map[string]bool{
			"google/api/annotations.proto":    true,
			"google/api/client.proto":         true,
			"google/api/field_behavior.proto": true,
		}
		for _, m := range svc.Methods() {
			hasParams := methodHasParameters(model, m)
			if !hasParams || m.ReturnsEmpty() {
				impSet["google/protobuf/empty.proto"] = true
			}
			if hasParams {
				if bodyField := methodBodyField(model, m); bodyField != nil {
					if refMsg := resolveFieldMessageType(model, bodyField); refMsg != nil {
						if cf := fileByMessageName[refMsg.Name()]; cf != nil {
							impSet[cf.relPath] = true
						}
					}
				}
			}
			if !m.ReturnsEmpty() {
				if outMsg := resolveMethodOutput(model, m); outMsg != nil {
					if outMsg.Name() == "Operation" {
						impSet["google/cloud/extended_operations.proto"] = true
					}
					if cf := fileByMessageName[outMsg.Name()]; cf != nil {
						impSet[cf.relPath] = true
					}
				}
			}
		}

		// Preserve C++ discovery_to_proto substring matching on resourceKey
		// (for example, "networks" matches "subnetworks") for 0-diff parity.
		resourceName := svc.Name()
		var exportIncludes []string
		for _, cf := range commonFiles {
			if strings.Contains(cf.resourceKey, resourceName) {
				exportIncludes = append(exportIncludes, strings.TrimSuffix(cf.relPath, ".proto")+".pb.h")
			}
		}
		slices.Sort(exportIncludes)

		serviceFiles = append(serviceFiles, &servicePartition{
			service:        svc,
			relPath:        serviceProtoRelPath(model.Name(), svc.Name(), model.Version()),
			imports:        sortedBoolMapKeys(impSet),
			exportRelPath:  exportHeaderRelPath(model.Name(), svc.Name(), model.Version()),
			exportIncludes: exportIncludes,
		})
	}

	return &modelPartition{
		commonFiles:       commonFiles,
		serviceFiles:      serviceFiles,
		fileByMessageName: fileByMessageName,
	}
}

func topLevelSchemaMessages(model *api.API) []*api.Message {
	var result []*api.Message
	for _, m := range model.Messages() {
		if isTopLevelSchema(m) {
			result = append(result, m)
		}
	}
	slices.SortFunc(result, func(a, b *api.Message) int {
		return strings.Compare(a.Name(), b.Name())
	})
	return result
}

func isTopLevelSchema(m *api.Message) bool {
	return m != nil && !m.ServicePlaceholder() && !m.SyntheticRequest() && m.Parent() == nil
}

func collectMessageDeps(model *api.API, msg *api.Message, node *schemaNode, visited map[*api.Message]bool) {
	if msg == nil || visited[msg] {
		return
	}
	visited[msg] = true
	for _, f := range msg.Fields() {
		target := f
		if f.Map() {
			mapType := resolveMapType(model, f)
			if mapType == nil || mapType.Value() == nil {
				continue
			}
			target = mapType.Value()
		}
		if target.Typez() != api.TypezMessage {
			continue
		}
		if wktName, ok := supportedProtobufWKT(target.TypezID()); ok {
			node.needsProtobufType[wktName] = true
			continue
		}
		if isStringBackedWKT(target.TypezID()) {
			continue
		}
		refMsg := resolveFieldMessageType(model, target)
		if refMsg == nil {
			continue
		}
		if isTopLevelSchema(refMsg) {
			node.needsType[refMsg.Name()] = true
		} else {
			collectMessageDeps(model, refMsg, node, visited)
		}
	}
}

func applyResourceLabels(model *api.API, nodes map[string]*schemaNode) {
	for _, svc := range model.Services() {
		resourceName := svc.Name()
		for _, m := range svc.Methods() {
			if bodyField := methodBodyField(model, m); bodyField != nil {
				if refMsg := resolveFieldMessageType(model, bodyField); isTopLevelSchema(refMsg) {
					labelReachable(refMsg.Name(), resourceName, nodes)
				}
			}
			if !m.ReturnsEmpty() {
				if outMsg := resolveMethodOutput(model, m); isTopLevelSchema(outMsg) {
					labelReachable(outMsg.Name(), resourceName, nodes)
				}
			}
		}
	}
}

func labelReachable(typeName, resourceName string, nodes map[string]*schemaNode) {
	node := nodes[typeName]
	if node == nil || node.neededByResource[resourceName] {
		return
	}
	node.neededByResource[resourceName] = true
	for dep := range node.needsType {
		labelReachable(dep, resourceName, nodes)
	}
}

// methodHasParameters reports whether m has at least one non-body request parameter.
func methodHasParameters(model *api.API, m *api.Method) bool {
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
		return true
	}
	return false
}

func methodBodyField(model *api.API, m *api.Method) *api.Field {
	input := resolveMethodInput(model, m)
	if input == nil || m.PathInfo() == nil {
		return nil
	}
	bodyFieldPath := m.PathInfo().BodyFieldPath()
	if bodyFieldPath == "" || bodyFieldPath == "*" {
		return nil
	}
	for _, f := range input.Fields() {
		if f.Name() == bodyFieldPath {
			return f
		}
	}
	return nil
}

func resolveMethodInput(model *api.API, m *api.Method) *api.Message {
	if m.InputType() != nil {
		return m.InputType()
	}
	if model != nil && m.InputTypeID() != "" {
		return model.Message(m.InputTypeID())
	}
	return nil
}

func resolveMethodOutput(model *api.API, m *api.Method) *api.Message {
	if m.ReturnsEmpty() {
		return nil
	}
	if m.OutputType() != nil {
		return m.OutputType()
	}
	if model != nil && m.OutputTypeID() != "" {
		return model.Message(m.OutputTypeID())
	}
	return nil
}

func resolveFieldMessageType(model *api.API, f *api.Field) *api.Message {
	if f.MessageType() != nil {
		return f.MessageType()
	}
	if model != nil && f.TypezID() != "" {
		return model.Message(f.TypezID())
	}
	return nil
}

func resolveMapType(model *api.API, f *api.Field) *api.Map {
	if f.MapType() != nil {
		return f.MapType()
	}
	if model != nil && f.TypezID() != "" {
		return model.Map(f.TypezID())
	}
	return nil
}

func supportedProtobufWKT(typezID string) (string, bool) {
	switch typezID {
	case api.WktAnyID:
		return "google.protobuf.Any", true
	case api.WktStructID:
		return "google.protobuf.Struct", true
	case api.WktValueID:
		return "google.protobuf.Value", true
	case api.WktListValueID:
		return "google.protobuf.ListValue", true
	default:
		return "", false
	}
}

func isStringBackedWKT(typezID string) bool {
	switch typezID {
	case api.WktTimestampID, api.WktDurationID, api.WktFieldMaskID:
		return true
	default:
		return false
	}
}

func protobufWKTImport(wktName string) (string, bool) {
	switch wktName {
	case "google.protobuf.Any":
		return "google/protobuf/any.proto", true
	case "google.protobuf.Struct", "google.protobuf.Value", "google.protobuf.ListValue":
		return "google/protobuf/struct.proto", true
	default:
		return "", false
	}
}

func sortedBoolMapKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	keys := slices.Collect(maps.Keys(m))
	slices.Sort(keys)
	return keys
}
