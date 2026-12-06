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
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/config"
)

var (
	// ErrMissingModel indicates that a nil API model was passed to Generate.
	ErrMissingModel = errors.New("cpp codec requires a non-nil API model")
	// ErrMissingServiceConfig indicates that a nil CppService config was passed.
	ErrMissingServiceConfig = errors.New("cpp codec requires a non-nil service configuration")
	// ErrMissingProductPath indicates that ProductPath was not set on CppService.
	ErrMissingProductPath = errors.New("cpp service configuration requires a non-empty product_path")
	// ErrInvalidProductPath indicates that ProductPath is absolute or escapes via "..".
	ErrInvalidProductPath = errors.New("cpp service product_path must be a clean relative path")
	// ErrOutputPathEscape indicates that a generated output path would escape outdir.
	ErrOutputPathEscape = errors.New("generated output path escapes output directory")
	// ErrInvalidEndpointEnvVar indicates that service_endpoint_env_var does not end with _ENDPOINT.
	ErrInvalidEndpointEnvVar = errors.New("cpp service endpoint env var must end with _ENDPOINT")
	// ErrInvalidServiceName indicates that a service name or mapping is not a valid C++ identifier.
	ErrInvalidServiceName = errors.New("cpp service name must be a valid C++ identifier")
	// ErrInvalidIdempotency indicates that an idempotency override value is unrecognized.
	ErrInvalidIdempotency = errors.New("cpp idempotency override must be IDEMPOTENT or NON_IDEMPOTENT")
	// ErrMissingRetryableStatusCodes indicates that retryable_status_codes is empty when connection/retry traits are enabled.
	ErrMissingRetryableStatusCodes = errors.New("cpp service configuration requires non-empty retryable_status_codes unless omit_connection or omit_retry_traits is set")
	// ErrInvalidEndpointLocationStyle indicates an unrecognized endpoint_location_style value.
	ErrInvalidEndpointLocationStyle = errors.New("cpp service endpoint_location_style is invalid")
	// ErrDuplicateOutputPath indicates multiple services in one model map to the same output file path.
	ErrDuplicateOutputPath = errors.New("multiple services write to the same generated output path")
)

type codec struct {
	ServiceProtoPath              string
	ProductPath                   string
	NamespaceRoot                 string
	CopyrightYear                 string
	AdditionalProtoFiles          []string
	OmittedServices               map[string]bool
	OmittedRPCs                   []string
	GenAsyncRPCs                  []string
	RetryableStatusCodes          []string
	ServiceNameMapping            map[string]string
	ServiceNameToComment          map[string]string
	IdempotencyOverrides          map[string]string
	BespokeMethods                []*config.CppBespokeMethod
	OmitClient                    bool
	OmitConnection                bool
	OmitStubFactory               bool
	OmitStreamingUpdater          bool
	OmitRetryTraits               bool
	GenerateGrpcTransport         bool
	GenerateRestTransport         bool
	GenerateRoundRobinDecorator   bool
	HasRetryableStatusCodes       bool
	Experimental                  bool
	ExperimentalOperationContext  bool
	PreserveProtoFieldNamesInJSON bool
	ProtoFileSource               string
	EndpointLocationStyle         string
	ServiceEndpointEnvVar         string
	EmulatorEndpointEnvVar        string
	DisableOpenTelemetryTracing   bool
	MergeOptionsFn                string
	MergeOptionsHeader            string
	Acronyms                      []string
	HTTPOperationServices         map[string]*config.CppHTTPOperationService
	PaginationOverrides           []*config.CppPaginationOverride
	ClassCommentSubstitutions     []*config.CppCommentSubstitution
	MethodCommentSubstitutions    []*config.CppCommentSubstitution
	ParameterCommentSubstitutions []*config.CppCommentSubstitution
}

func newCodec(libCfg *config.CppLibrary, svcCfg *config.CppService) (*codec, error) {
	if svcCfg == nil {
		return nil, ErrMissingServiceConfig
	}
	productPath, err := normalizeProductPath(svcCfg.ProductPath)
	if err != nil {
		return nil, err
	}
	var namespaceRoot string
	if libCfg != nil {
		namespaceRoot = normalizeNamespaceRoot(libCfg.NamespaceRoot)
	}
	for _, orig := range slices.Sorted(maps.Keys(svcCfg.ServiceNameMapping)) {
		mapped := svcCfg.ServiceNameMapping[orig]
		if !isValidCppIdentifier(mapped) {
			return nil, fmt.Errorf("%w: %q mapped to %q", ErrInvalidServiceName, orig, mapped)
		}
	}
	if !svcCfg.OmitConnection && !svcCfg.OmitRetryTraits && len(svcCfg.RetryableStatusCodes) == 0 {
		return nil, ErrMissingRetryableStatusCodes
	}
	switch svcCfg.EndpointLocationStyle {
	case "", endpointLocationIndependent, endpointLocationDependent, endpointLocationDependentCompat, endpointLocationOptionallyDependent:
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidEndpointLocationStyle, svcCfg.EndpointLocationStyle)
	}
	copyrightYear := svcCfg.CopyrightYear
	if copyrightYear == "" {
		copyrightYear = strconv.Itoa(time.Now().UTC().Year())
	}
	generateGrpcTransport := true
	if svcCfg.GenerateGrpcTransport != nil {
		generateGrpcTransport = *svcCfg.GenerateGrpcTransport
	}
	omittedServices := make(map[string]bool, len(svcCfg.OmittedServices))
	for _, svc := range svcCfg.OmittedServices {
		omittedServices[svc] = true
	}
	var idempotencyOverrides map[string]string
	if len(svcCfg.IdempotencyOverrides) > 0 {
		idempotencyOverrides = make(map[string]string, len(svcCfg.IdempotencyOverrides))
		for _, o := range svcCfg.IdempotencyOverrides {
			if o == nil || o.RPCName == "" {
				continue
			}
			switch o.Idempotency {
			case "IDEMPOTENT":
				idempotencyOverrides[o.RPCName] = "kIdempotent"
			case "NON_IDEMPOTENT":
				idempotencyOverrides[o.RPCName] = "kNonIdempotent"
			default:
				return nil, fmt.Errorf("%w: %q for RPC %q", ErrInvalidIdempotency, o.Idempotency, o.RPCName)
			}
		}
	}
	var acronyms []string
	if libCfg != nil {
		acronyms = append(acronyms, libCfg.Acronyms...)
	}
	acronyms = append(acronyms, svcCfg.Acronyms...)
	var httpOpServices map[string]*config.CppHTTPOperationService
	addHTTPOpServices := func(entries []*config.CppHTTPOperationService) {
		for _, entry := range entries {
			if entry == nil || entry.Service == "" {
				continue
			}
			if httpOpServices == nil {
				httpOpServices = make(map[string]*config.CppHTTPOperationService)
			}
			httpOpServices[entry.Service] = entry
		}
	}
	if libCfg != nil {
		addHTTPOpServices(libCfg.HTTPOperationServices)
	}
	addHTTPOpServices(svcCfg.HTTPOperationServices)
	var paginationOverrides []*config.CppPaginationOverride
	if libCfg != nil {
		paginationOverrides = append(paginationOverrides, libCfg.PaginationOverrides...)
	}
	paginationOverrides = append(paginationOverrides, svcCfg.PaginationOverrides...)
	return &codec{
		ServiceProtoPath:              svcCfg.ServiceProtoPath,
		ProductPath:                   productPath,
		NamespaceRoot:                 namespaceRoot,
		CopyrightYear:                 copyrightYear,
		AdditionalProtoFiles:          svcCfg.AdditionalProtoFiles,
		OmittedServices:               omittedServices,
		OmittedRPCs:                   svcCfg.OmittedRPCs,
		GenAsyncRPCs:                  svcCfg.GenAsyncRPCs,
		RetryableStatusCodes:          svcCfg.RetryableStatusCodes,
		ServiceNameMapping:            svcCfg.ServiceNameMapping,
		ServiceNameToComment:          svcCfg.ServiceNameToComment,
		IdempotencyOverrides:          idempotencyOverrides,
		BespokeMethods:                svcCfg.BespokeMethods,
		OmitClient:                    svcCfg.OmitClient,
		OmitConnection:                svcCfg.OmitConnection,
		OmitStubFactory:               svcCfg.OmitStubFactory,
		OmitStreamingUpdater:          svcCfg.OmitStreamingUpdater,
		OmitRetryTraits:               svcCfg.OmitRetryTraits,
		GenerateGrpcTransport:         generateGrpcTransport,
		GenerateRestTransport:         svcCfg.GenerateRestTransport,
		GenerateRoundRobinDecorator:   svcCfg.GenerateRoundRobinDecorator,
		HasRetryableStatusCodes:       len(svcCfg.RetryableStatusCodes) > 0,
		Experimental:                  svcCfg.Experimental,
		ExperimentalOperationContext:  svcCfg.ExperimentalOperationContext,
		PreserveProtoFieldNamesInJSON: svcCfg.PreserveProtoFieldNamesInJSON,
		ProtoFileSource:               svcCfg.ProtoFileSource,
		EndpointLocationStyle:         svcCfg.EndpointLocationStyle,
		ServiceEndpointEnvVar:         svcCfg.ServiceEndpointEnvVar,
		EmulatorEndpointEnvVar:        svcCfg.EmulatorEndpointEnvVar,
		DisableOpenTelemetryTracing:   svcCfg.DisableOpenTelemetryTracing,
		MergeOptionsFn:                svcCfg.MergeOptionsFn,
		MergeOptionsHeader:            svcCfg.MergeOptionsHeader,
		Acronyms:                      acronyms,
		HTTPOperationServices:         httpOpServices,
		PaginationOverrides:           paginationOverrides,
		ClassCommentSubstitutions:     svcCfg.ClassCommentSubstitutions,
		MethodCommentSubstitutions:    svcCfg.MethodCommentSubstitutions,
		ParameterCommentSubstitutions: svcCfg.ParameterCommentSubstitutions,
	}, nil
}

func normalizeProductPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", ErrMissingProductPath
	}
	if strings.HasPrefix(raw, "/") || filepath.IsAbs(raw) {
		return "", fmt.Errorf("%w: %q", ErrInvalidProductPath, raw)
	}
	cleaned := path.Clean(filepath.ToSlash(raw))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q", ErrInvalidProductPath, raw)
	}
	cleaned = strings.TrimSuffix(cleaned, "/")
	for seg := range strings.SplitSeq(cleaned, "/") {
		if !isValidCppIdentifier(seg) {
			return "", fmt.Errorf("%w: %q", ErrInvalidProductPath, raw)
		}
	}
	return cleaned, nil
}

func normalizeNamespaceRoot(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	cleaned := strings.Trim(path.Clean(filepath.ToSlash(trimmed)), "/")
	if cleaned == "." {
		return ""
	}
	return cleaned
}

func isValidCppIdentifier(name string) bool {
	if name == "" {
		return false
	}
	first := name[0]
	if !isUpperASCII(first) && !isLowerASCII(first) && first != '_' {
		return false
	}
	for i := 1; i < len(name); i++ {
		ch := name[i]
		if !isUpperASCII(ch) && !isLowerASCII(ch) && !isDigitASCII(ch) && ch != '_' {
			return false
		}
	}
	return true
}
