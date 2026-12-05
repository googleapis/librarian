// Copyright 2024 Google LLC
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

package parser

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser/httprule"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

var (
	suppressedAip127Warnings = map[string]struct{}{
		".google.devtools.cloudbuild.v1.RunBuildTriggerRequest": {},
	}
)

// normalizeTypeID normalizes the types in LRO annotations.
// The types in LRO annotations sometimes (always?) are missing the leading `.`.
// We need to add them so they are useful when searching in
// `state.MessageByID[]`.
func normalizeTypeID(packagez, id string) string {
	if strings.HasPrefix(id, ".") {
		return id
	}
	if strings.Contains(id, ".") {
		// Already has a package, return the string.
		return "." + id
	}
	return fmt.Sprintf(".%s.%s", packagez, id)
}

func parseOperationInfo(packagez string, m *descriptorpb.MethodDescriptorProto) *api.OperationInfo {
	extensionId := longrunningpb.E_OperationInfo
	if !proto.HasExtension(m.GetOptions(), extensionId) {
		return nil
	}
	protobufInfo := proto.GetExtension(m.GetOptions(), extensionId).(*longrunningpb.OperationInfo)
	return api.NewOperationInfoBuilder().
		WithMetadataTypeID(normalizeTypeID(packagez, protobufInfo.GetMetadataType())).
		WithResponseTypeID(normalizeTypeID(packagez, protobufInfo.GetResponseType())).
		Build()
}

func parseOperationService(m *descriptorpb.MethodDescriptorProto) string {
	if !proto.HasExtension(m.GetOptions(), eOperationService) {
		return ""
	}
	if svc, ok := proto.GetExtension(m.GetOptions(), eOperationService).(string); ok {
		return svc
	}
	return ""
}

func parseMethodRawHTTP(m *descriptorpb.MethodDescriptorProto) *api.RawHTTPRule {
	if !proto.HasExtension(m.GetOptions(), eHttp) {
		return nil
	}
	r, ok := proto.GetExtension(m.GetOptions(), eHttp).(*httpRule)
	if !ok || r == nil {
		return nil
	}
	return parseRawHTTPRule(r)
}

func parseRawHTTPRule(r *httpRule) *api.RawHTTPRule {
	if r == nil {
		return nil
	}
	var verb, path string
	switch r.GetPattern().(type) {
	case *httpRuleGet:
		verb = "GET"
		path = r.GetGet()
	case *httpRulePost:
		verb = "POST"
		path = r.GetPost()
	case *httpRulePut:
		verb = "PUT"
		path = r.GetPut()
	case *httpRuleDelete:
		verb = "DELETE"
		path = r.GetDelete()
	case *httpRulePatch:
		verb = "PATCH"
		path = r.GetPatch()
	default:
		if custom := r.GetCustom(); custom != nil {
			verb = custom.GetKind()
			path = custom.GetPath()
		}
	}
	var additional []*api.RawHTTPRule
	for _, ab := range r.GetAdditionalBindings() {
		if parsed := parseRawHTTPRule(ab); parsed != nil {
			additional = append(additional, parsed)
		}
	}
	if verb == "" && path == "" && r.GetBody() == "" && r.GetResponseBody() == "" && len(additional) == 0 {
		return nil
	}
	return &api.RawHTTPRule{
		Verb:               verb,
		Path:               path,
		Body:               r.GetBody(),
		ResponseBody:       r.GetResponseBody(),
		AdditionalBindings: additional,
	}
}

func parsePathInfo(m *descriptorpb.MethodDescriptorProto, model *api.APIBuilder) (*api.PathInfo, error) {
	eHTTP := proto.GetExtension(m.GetOptions(), eHttp)
	httpRule := eHTTP.(*httpRule)
	return processRule(httpRule, model, m.GetInputType())
}

func processRule(httpRule *httpRule, model *api.APIBuilder, mID string) (*api.PathInfo, error) {
	binding, body, err := processRuleShallow(httpRule, model, mID)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return api.NewPathInfoBuilder().Build(), nil
	}
	pathInfoBuilder := api.NewPathInfoBuilder().
		WithBodyFieldPath(body).
		WithBindings(binding)

	for _, additionalRule := range httpRule.GetAdditionalBindings() {
		additionalBinding, additionalBody, err := processRuleShallow(additionalRule, model, mID)
		if err != nil {
			return nil, err
		}
		if body != "" && additionalBody != "" && additionalBody != body {
			if _, ok := suppressedAip127Warnings[mID]; !ok {
				// Deviations from AIP-127 can result in bad generated code, but we know it is safe for some specific messages.
				// Generate a warning if this happens when unexpecfted.
				slog.Warn("mismatched body in additional binding (see AIP-127)", "message", mID, "topLevelBody", body, "additionalBindingBody", additionalBody)
			}
		}
		if additionalBinding != nil {
			pathInfoBuilder.WithBinding(additionalBinding)
		} else {
			slog.Warn("additional binding without a pattern", "message", mID)
		}
	}
	return pathInfoBuilder.Build(), nil
}

func processRuleShallow(httpRule *httpRule, model *api.APIBuilder, mID string) (*api.PathBinding, string, error) {
	var verb string
	var rawPath string
	switch httpRule.GetPattern().(type) {
	case *httpRuleGet:
		verb = "GET"
		rawPath = httpRule.GetGet()
	case *httpRulePost:
		verb = "POST"
		rawPath = httpRule.GetPost()
	case *httpRulePut:
		verb = "PUT"
		rawPath = httpRule.GetPut()
	case *httpRuleDelete:
		verb = "DELETE"
		rawPath = httpRule.GetDelete()
	case *httpRulePatch:
		verb = "PATCH"
		rawPath = httpRule.GetPatch()
	default:
		// Most often this happens with streaming RPCs. Also some
		// services (e.g. `storagecontrol`) have RPCs without any HTTP
		// annotations.
		return nil, "", nil
	}
	pathTemplate, err := httprule.ParseSegments(rawPath)
	if err != nil {
		return nil, "", err
	}
	body := resolveBodyFieldPath(mID, httpRule.GetBody(), model)
	queryParameters, err := queryParameters(mID, pathTemplate, body, model)
	if err != nil {
		return nil, "", err
	}

	return api.NewPathBindingBuilder().
		WithVerb(verb).
		WithPathTemplate(pathTemplate).
		WithQueryParameterMap(queryParameters).
		Build(), body, nil
}

// resolveBodyFieldPath rewrites wildcard body mappings ("*") to the name of the
// top-level google.api.HttpBody field when the request message wraps an
// HttpBody field. The HttpBody field is sent as the HTTP request body: its
// data field is the raw payload, and its content_type field is set as the
// Content-Type header of the request. Any remaining non-path fields are mapped
// to query parameters.
//
// When the request message is google.api.HttpBody itself, the whole request is
// always the body, regardless of the body field in the annotation.
func resolveBodyFieldPath(msgID, body string, model *api.APIBuilder) string {
	if msgID == ".google.api.HttpBody" {
		return "*"
	}
	if body != "*" {
		return body
	}
	msg := model.Message(msgID)
	if msg == nil {
		return body
	}
	fields := msg.Fields()
	idx := slices.IndexFunc(fields, func(f *api.Field) bool {
		return f.Typez() == api.TypezMessage && f.TypezID() == ".google.api.HttpBody"
	})
	if idx != -1 {
		return fields[idx].Name()
	}
	return body
}

func queryParameters(msgID string, pathTemplate *api.PathTemplate, body string, model *api.APIBuilder) (map[string]bool, error) {
	msg := model.Message(msgID)
	if msg == nil {
		return nil, fmt.Errorf("unable to lookup type %s", msgID)
	}
	params := map[string]bool{}
	if body == "*" {
		// All parameters are body parameters.
		return params, nil
	}
	// Start with all the fields marked as query parameters.
	for _, field := range msg.Fields() {
		params[field.Name()] = true
	}
	for _, s := range pathTemplate.Segments() {
		if s.Variable() != nil {
			// TODO(#2508) - Note that nested fields are not excluded
			delete(params, strings.Join(s.Variable().FieldPath(), "."))
		}
	}
	if body != "" {
		delete(params, body)
	}
	return params, nil
}

func parseDefaultHost(m proto.Message) string {
	eDefaultHost := proto.GetExtension(m, eDefaultHost)
	defaultHost := eDefaultHost.(string)
	if defaultHost == "" {
		slog.Warn("missing default host for service", "service", m.ProtoReflect().Descriptor().FullName())
	}
	return defaultHost
}

func parseOAuthScopes(m proto.Message) []string {
	if !proto.HasExtension(m, eOauthScopes) {
		return nil
	}
	raw, ok := proto.GetExtension(m, eOauthScopes).(string)
	if !ok || raw == "" {
		return nil
	}
	var scopes []string
	for s := range strings.SplitSeq(raw, ",") {
		if s = strings.TrimSpace(s); s != "" {
			scopes = append(scopes, s)
		}
	}
	return scopes
}

func parseAPIVersion(serviceID string, m proto.Message) string {
	apiVersion := proto.GetExtension(m, eApiVersion)
	if version, ok := apiVersion.(string); ok {
		return version
	}
	panic(fmt.Sprintf("bad api_version type, this is unexpected as protoc validates the `google.api.api_version` type. serviceID=%s, apiVersion=%q", serviceID, apiVersion))
}

func protobufFieldFormatUUID4(field *descriptorpb.FieldDescriptorProto) bool {
	if !proto.HasExtension(field.GetOptions(), eFieldInfo) {
		return false
	}
	info, ok := proto.GetExtension(field.GetOptions(), eFieldInfo).(*fieldInfo)
	return ok && info.GetFormat() == fieldInfoUUID4
}

func protobufIsAutoPopulated(field *descriptorpb.FieldDescriptorProto) bool {
	if field.GetType() != descriptorpb.FieldDescriptorProto_TYPE_STRING {

		return false
	}
	extensionId := eFieldInfo
	if !proto.HasExtension(field.GetOptions(), extensionId) {
		return false
	}
	fieldInfo := proto.GetExtension(field.GetOptions(), extensionId).(*fieldInfo)
	if fieldInfo.GetFormat() != fieldInfoUUID4 {
		return false
	}
	extensionId = eFieldBehavior
	if !proto.HasExtension(field.GetOptions(), extensionId) {
		return true
	}
	fieldBehavior := proto.GetExtension(field.GetOptions(), extensionId).([]fieldBehavior)
	return !slices.Contains(fieldBehavior, fieldBehaviorRequired)
}
