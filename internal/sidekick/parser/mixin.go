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
	"maps"
	"slices"
	"strings"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"

	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	locationpb "google.golang.org/genproto/googleapis/cloud/location"
	statuspb "google.golang.org/genproto/googleapis/rpc/status"
	exprpb "google.golang.org/genproto/googleapis/type/expr"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/pluginpb"
)

const (
	locationPackage    = "google.cloud.location"
	locationService    = locationPackage + ".Locations"
	iamPackage         = "google.iam.v1"
	iamService         = iamPackage + ".IAMPolicy"
	longrunningPackage = "google.longrunning"
	longrunningService = longrunningPackage + ".Operations"
)

var mixinServiceProtoPaths = map[string]string{
	locationService:    "google/cloud/location/locations.proto",
	iamService:         "google/iam/v1/iam_policy.proto",
	longrunningService: "google/longrunning/operations.proto",
}

type mixinMethods map[string]bool

// loadMixins loads file descriptors for configured mixins.
func loadMixins(serviceConfig *serviceconfig.Service, withLongrunning bool) (mixinMethods, []*descriptorpb.FileDescriptorProto) {
	enabled, _, files := loadMixinsWithOptions(serviceConfig, withLongrunning, false)
	return enabled, files
}

// loadMixinsForRequest loads file descriptors for configured mixins and also
// returns the subset of mixin methods explicitly matched by serviceConfig.Http.Rules.
func loadMixinsForRequest(serviceConfig *serviceconfig.Service, req *pluginpb.CodeGeneratorRequest, withLongrunning bool) (mixinMethods, mixinMethods, []*descriptorpb.FileDescriptorProto) {
	allowSingleAPI := false
	if apis := serviceConfig.GetApis(); len(apis) == 1 {
		name := apis[0].GetName()
		if protoPath, ok := mixinServiceProtoPaths[name]; ok {
			if hasProtoFile(req.GetProtoFile(), protoPath) && !hasSourceService(req.GetSourceFileDescriptors(), "."+name) {
				allowSingleAPI = true
			}
		}
	}
	return loadMixinsWithOptions(serviceConfig, withLongrunning, allowSingleAPI)
}

func loadMixinsWithOptions(serviceConfig *serviceconfig.Service, withLongrunning, allowSingleAPI bool) (mixinMethods, mixinMethods, []*descriptorpb.FileDescriptorProto) {
	var files []*descriptorpb.FileDescriptorProto
	var enabledMixinMethods mixinMethods = make(map[string]bool)
	var httpRuleMethods mixinMethods = make(map[string]bool)
	var apiNames []string
	hasLongrunning := false
	for _, api := range serviceConfig.GetApis() {
		// Only insert the service if needed. We want to preserve the order
		// to make the generated code reproducible, so we cannot use a map.
		if api.GetName() == longrunningService {
			hasLongrunning = true
		}
		apiNames = append(apiNames, api.GetName())
	}
	if withLongrunning && !hasLongrunning {
		apiNames = append(apiNames, longrunningService)
	}
	if len(apiNames) < 2 && !allowSingleAPI {
		return enabledMixinMethods, httpRuleMethods, files
	}
	known := map[string]bool{}
	appendIfNew := func(desc protoreflect.FileDescriptor) {
		file := protodesc.ToFileDescriptorProto(desc)
		if _, ok := known[file.GetName()]; ok {
			return
		}
		known[file.GetName()] = true
		files = append(files, file)
	}
	for _, apiName := range apiNames {
		switch apiName {
		case locationService:
			appendIfNew(anypb.File_google_protobuf_any_proto)
			appendIfNew(locationpb.File_google_cloud_location_locations_proto)
		case iamService:
			appendIfNew(fieldmaskpb.File_google_protobuf_field_mask_proto)
			appendIfNew(exprpb.File_google_type_expr_proto)
			appendIfNew(fileGoogleIamV1IamPolicyProto)
			appendIfNew(fileGoogleIamV1PolicyProto)
			appendIfNew(fileGoogleIamV1OptionsProto)
		case longrunningService:
			appendIfNew(anypb.File_google_protobuf_any_proto)
			appendIfNew(durationpb.File_google_protobuf_duration_proto)
			appendIfNew(emptypb.File_google_protobuf_empty_proto)
			appendIfNew(statuspb.File_google_rpc_status_proto)
			appendIfNew(longrunningpb.File_google_longrunning_operations_proto)
		}
	}
	httpRuleMethods = loadMixinMethods(serviceConfig)
	enabledMixinMethods = maps.Clone(httpRuleMethods)
	if withLongrunning {
		// We prefer using the `http.rules` section from the service config, but
		// if we must implement the longrunning mixin, we must also implement
		// the GetOperation method.
		enabledMixinMethods[".google.longrunning.Operations.GetOperation"] = true
	}
	return enabledMixinMethods, httpRuleMethods, files
}

func hasProtoFile(files []*descriptorpb.FileDescriptorProto, name string) bool {
	return slices.ContainsFunc(files, func(f *descriptorpb.FileDescriptorProto) bool {
		return f.GetName() == name
	})
}

func hasSourceService(files []*descriptorpb.FileDescriptorProto, serviceID string) bool {
	for _, f := range files {
		pkg := f.GetPackage()
		for _, s := range f.Service {
			id := "." + s.GetName()
			if pkg != "" {
				id = "." + pkg + "." + s.GetName()
			}
			if id == serviceID {
				return true
			}
		}
	}
	return false
}

// declaredServiceConfigAPIs returns the set of fully-qualified service IDs
// (prefixed with ".") explicitly listed under serviceConfig.Apis.
func declaredServiceConfigAPIs(serviceConfig *serviceconfig.Service) map[string]bool {
	out := make(map[string]bool, len(serviceConfig.GetApis()))
	for _, a := range serviceConfig.GetApis() {
		name := a.GetName()
		if name == "" {
			continue
		}
		if !strings.HasPrefix(name, ".") {
			name = "." + name
		}
		out[name] = true
	}
	return out
}

// loadMixinMethods determines which mixins methods should be generated.
func loadMixinMethods(serviceConfig *serviceconfig.Service) mixinMethods {
	var enabledMixinMethods mixinMethods = make(map[string]bool)
	for _, rule := range serviceConfig.GetHttp().GetRules() {
		selector := rule.GetSelector()
		if !strings.HasPrefix(selector, ".") {
			selector = "." + selector
		}
		enabledMixinMethods[selector] = true
	}
	return enabledMixinMethods
}

// serviceConfigMethodOverrides computes `serviceConfig` overrides for a mixin method.
//
// The service config file may include overrides to mixin method definitions.
// These overrides reference the original fully-qualified name of the method,
// but should be applied to each copy of the method.
func serviceConfigMethodOverrides(
	methodID, originalID, inputTypeID string,
	defaultPathInfo *api.PathInfo,
	defaultRawHTTP *api.RawHTTPRule,
	serviceConfig *serviceconfig.Service,
	model *api.APIBuilder,
	mixin *api.Service) (*api.PathInfo, *api.RawHTTPRule, string, error) {
	pathInfo := defaultPathInfo
	rawHTTP := defaultRawHTTP
	for _, rule := range serviceConfig.GetHttp().GetRules() {
		selector := rule.GetSelector()
		if !strings.HasPrefix(selector, ".") {
			selector = "." + selector
		}
		if selector != originalID {
			continue
		}
		var err error
		pathInfo, err = processRule(rule, model, inputTypeID)
		if err != nil {
			return nil, nil, "", fmt.Errorf("unsupported http rule %q in method %s", rule, methodID)
		}
		rawHTTP = parseRawHTTPRule(rule)
	}

	var documentation string
	for _, rule := range serviceConfig.GetDocumentation().GetRules() {
		selector := rule.GetSelector()
		if !strings.HasPrefix(selector, ".") {
			selector = "." + selector
		}
		if selector != originalID {
			continue
		}
		documentation = rule.GetDescription()
	}
	if documentation == "" {
		documentation = fmt.Sprintf("Provides the [%s][%s] service functionality in this service.", mixin.Name(), mixin.ID()[1:])
	}
	return pathInfo, rawHTTP, documentation, nil
}
