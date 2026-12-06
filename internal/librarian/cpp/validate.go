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

	"github.com/googleapis/librarian/internal/config"
)

var (
	validProtoFileSources = map[string]bool{
		"":                           true,
		protoSourceGoogleapis:        true,
		protoSourceDiscoveryDocument: true,
		protoSourceLocal:             true,
		protoSourceShowcase:          true,
	}
	validEndpointLocationStyles = map[string]bool{
		"":                              true,
		"LOCATION_INDEPENDENT":          true,
		"LOCATION_DEPENDENT":            true,
		"LOCATION_DEPENDENT_COMPAT":     true,
		"LOCATION_OPTIONALLY_DEPENDENT": true,
	}
	validIdempotencyValues = map[string]bool{
		"IDEMPOTENT":     true,
		"NON_IDEMPOTENT": true,
	}
)

// Validate checks C++-specific configuration across all C++ libraries in cfg.
func Validate(cfg *config.Config) error {
	if cfg == nil {
		return nil
	}
	var errs []error
	for _, lib := range cfg.Libraries {
		if lib == nil || lib.Cpp == nil {
			continue
		}
		if !isValidCppIdentifier(lib.Name) {
			errs = append(errs, fmt.Errorf("%w: %q", ErrInvalidLibraryName, lib.Name))
		}
		if strings.TrimSpace(lib.Output) != "" {
			if _, err := validateRelativePath(lib.Output); err != nil {
				errs = append(errs, fmt.Errorf("library %q output: %w", lib.Name, err))
			}
		}
		errs = append(errs, validateHTTPOperationServices(lib.Name, "", lib.Cpp.HTTPOperationServices)...)
		errs = append(errs, validatePaginationOverrides(lib.Name, "", lib.Cpp.PaginationOverrides)...)
		for _, svc := range lib.Cpp.Services {
			if svc == nil {
				continue
			}
			errs = append(errs, validateService(lib, svc)...)
		}
	}
	return errors.Join(errs...)
}

func validateService(lib *config.Library, svc *config.CppService) []error {
	var errs []error
	if _, err := validateProtoPath(svc.ServiceProtoPath); err != nil {
		errs = append(errs, fmt.Errorf("library %q: %w", lib.Name, err))
	}
	cleanedProduct, err := validateServiceProductPath(lib.Output, svc.ProductPath)
	if err != nil {
		errs = append(errs, fmt.Errorf("library %q service %q: %w", lib.Name, svc.ServiceProtoPath, err))
	} else {
		for seg := range strings.SplitSeq(cleanedProduct, "/") {
			if !isValidCppIdentifier(seg) {
				errs = append(errs, fmt.Errorf("library %q service %q: %w: invalid path segment %q in %q", lib.Name, svc.ServiceProtoPath, ErrInvalidProductPath, seg, svc.ProductPath))
			}
		}
	}
	if !validProtoFileSources[svc.ProtoFileSource] {
		errs = append(errs, fmt.Errorf("library %q service %q: %w: %q", lib.Name, svc.ServiceProtoPath, ErrUnsupportedProtoFileSource, svc.ProtoFileSource))
	}
	if !validEndpointLocationStyles[svc.EndpointLocationStyle] {
		errs = append(errs, fmt.Errorf("library %q service %q: invalid endpoint_location_style %q", lib.Name, svc.ServiceProtoPath, svc.EndpointLocationStyle))
	}
	for _, ov := range svc.IdempotencyOverrides {
		if ov == nil || strings.TrimSpace(ov.RPCName) == "" || !validIdempotencyValues[ov.Idempotency] {
			errs = append(errs, fmt.Errorf("library %q service %q: invalid idempotency override %+v", lib.Name, svc.ServiceProtoPath, ov))
		}
	}
	if len(svc.RetryableStatusCodes) == 0 && !svc.OmitConnection && !svc.OmitRetryTraits {
		errs = append(errs, fmt.Errorf("library %q service %q: retryable_status_codes must not be empty", lib.Name, svc.ServiceProtoPath))
	}
	for _, code := range svc.RetryableStatusCodes {
		if strings.TrimSpace(code) == "" {
			errs = append(errs, fmt.Errorf("library %q service %q: retryable_status_codes contains empty entry", lib.Name, svc.ServiceProtoPath))
		}
	}
	if strings.TrimSpace(svc.CopyrightYear) == "" && strings.TrimSpace(lib.CopyrightYear) == "" {
		errs = append(errs, fmt.Errorf("library %q service %q: copyright_year is required", lib.Name, svc.ServiceProtoPath))
	}
	for orig, mapped := range svc.ServiceNameMapping {
		if !isValidCppIdentifier(mapped) {
			errs = append(errs, fmt.Errorf("library %q service %q: invalid service_name_mapping target %q -> %q", lib.Name, svc.ServiceProtoPath, orig, mapped))
		}
	}
	errs = append(errs, validateHTTPOperationServices(lib.Name, svc.ServiceProtoPath, svc.HTTPOperationServices)...)
	errs = append(errs, validatePaginationOverrides(lib.Name, svc.ServiceProtoPath, svc.PaginationOverrides)...)
	return errs
}

func validateHTTPOperationServices(libName, svcPath string, entries []*config.CppHTTPOperationService) []error {
	var errs []error
	scope := "library " + fmt.Sprintf("%q", libName)
	if svcPath != "" {
		scope = fmt.Sprintf("library %q service %q", libName, svcPath)
	}
	for i, op := range entries {
		if op == nil {
			errs = append(errs, fmt.Errorf("%s: nil http_operation_services entry at index %d", scope, i))
			continue
		}
		if strings.TrimSpace(op.Service) == "" ||
			strings.TrimSpace(op.IncludeHeader) == "" ||
			strings.TrimSpace(op.GetOperationRequestType) == "" ||
			strings.TrimSpace(op.CancelOperationRequestType) == "" ||
			strings.TrimSpace(op.OperationPathTemplate) == "" {
			errs = append(errs, fmt.Errorf("%s: incomplete http_operation_services entry %q", scope, op.Service))
		}
	}
	return errs
}

func validatePaginationOverrides(libName, svcPath string, entries []*config.CppPaginationOverride) []error {
	var errs []error
	scope := fmt.Sprintf("library %q", libName)
	if svcPath != "" {
		scope = fmt.Sprintf("library %q service %q", libName, svcPath)
	}
	for i, ov := range entries {
		if ov == nil {
			errs = append(errs, fmt.Errorf("%s: nil pagination_overrides entry at index %d", scope, i))
			continue
		}
		if strings.TrimSpace(ov.FieldName) == "" || strings.TrimSpace(ov.MessageType) == "" {
			errs = append(errs, fmt.Errorf("%s: incomplete pagination_overrides entry %+v", scope, ov))
		}
	}
	return errs
}
