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
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
)

var (
	// ErrInvalidAPIPath indicates that an API path is empty, absolute, or escapes bounds.
	ErrInvalidAPIPath = errors.New("invalid cpp api path")
	// ErrNoServiceProto indicates that an API directory contains no proto files declaring a service.
	ErrNoServiceProto = errors.New("no service proto files found")

	protoPackageRE         = regexp.MustCompile(`(?m)^\s*package\s+([A-Za-z_][A-Za-z0-9_.]*)\s*;`)
	protoServiceRE         = regexp.MustCompile(`(?m)^\s*service\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)
	bazelTransportRestRE   = regexp.MustCompile(`\btransport\s*=\s*["']rest["']`)
	bazelRestNumericEnums  = regexp.MustCompile(`\brest_numeric_enums\s*=\s*True\b`)
	defaultRetryableStatus = []string{"kUnavailable"}
)

// DefaultLibraryName derives a C++ library name from an API path by checking
// publishing.api_short_name in the service config YAML and falling back to the
// normalized directory path without version suffixes.
func DefaultLibraryName(googleapisDir, apiPath string) (string, error) {
	cleaned, err := validateAPIPath(apiPath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(googleapisDir) != "" {
		meta, err := findServiceYAMLMetadata(googleapisDir, cleaned)
		if err != nil {
			return "", err
		}
		if meta != nil {
			if short := strings.TrimSpace(meta.APIShortName); short != "" {
				sanitized := sanitizeLibraryName(short)
				if !isValidCppIdentifier(sanitized) {
					return "", fmt.Errorf("%w: %q", ErrInvalidLibraryName, short)
				}
				return sanitized, nil
			}
		}
	}

	if cleaned == "google" || cleaned == "google/cloud" {
		return "", fmt.Errorf("%w: %q", ErrInvalidAPIPath, apiPath)
	}
	trimmed := strings.TrimPrefix(cleaned, "google/cloud/")
	trimmed = strings.TrimPrefix(trimmed, "google/")
	if serviceconfig.ExtractVersion(trimmed) != "" {
		trimmed = path.Dir(trimmed)
	}
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" || trimmed == "." {
		return "", fmt.Errorf("%w: %q", ErrInvalidAPIPath, apiPath)
	}
	sanitized := sanitizeLibraryName(trimmed)
	if !isValidCppIdentifier(sanitized) {
		return "", fmt.Errorf("%w: %q", ErrInvalidLibraryName, trimmed)
	}
	return sanitized, nil
}

// FindExistingLibrary returns the existing C++ library in libraries that owns
// apiPath by checking: (1) an exact API or proto directory match, (2) a
// sibling API version sharing the same versionless base path, or (3) a library
// whose Name equals DefaultLibraryName(googleapisDir, apiPath).
func FindExistingLibrary(libraries []*config.Library, googleapisDir, apiPath string) (*config.Library, error) {
	cleaned, err := validateAPIPath(apiPath)
	if err != nil {
		return nil, err
	}
	for _, lib := range libraries {
		if HasAPI(lib, cleaned) {
			return lib, nil
		}
	}
	if base := versionlessBase(cleaned); base != "" {
		for _, lib := range libraries {
			if hasVersionlessBase(lib, base) {
				return lib, nil
			}
		}
	}
	derivedName, err := DefaultLibraryName(googleapisDir, cleaned)
	if err != nil {
		return nil, err
	}
	for _, lib := range libraries {
		if lib != nil && lib.Name == derivedName {
			return lib, nil
		}
	}
	return nil, nil
}

func versionlessBase(apiPath string) string {
	clean := normalizeAPIPath(apiPath)
	if clean == "" || clean == "." {
		return ""
	}
	if serviceconfig.ExtractVersion(clean) == "" {
		return ""
	}
	dir := path.Dir(clean)
	if dir == "." || dir == "/" {
		return ""
	}
	return dir
}

func hasVersionlessBase(lib *config.Library, base string) bool {
	if lib == nil || base == "" {
		return false
	}
	for _, api := range lib.APIs {
		if api != nil && versionlessBase(api.Path) == base {
			return true
		}
	}
	if lib.Cpp == nil {
		return false
	}
	for _, svc := range lib.Cpp.Services {
		if svc == nil {
			continue
		}
		if svc.ServiceProtoPath != "" && versionlessBase(path.Dir(filepath.ToSlash(svc.ServiceProtoPath))) == base {
			return true
		}
		for _, extra := range svc.AdditionalProtoFiles {
			if extra != "" && versionlessBase(path.Dir(filepath.ToSlash(extra))) == base {
				return true
			}
		}
	}
	return false
}

func normalizeAPIPath(apiPath string) string {
	return strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(apiPath))), "/")
}

// HasAPI reports whether lib already references apiPath in either its APIs
// list or its C++ service proto paths.
func HasAPI(lib *config.Library, apiPath string) bool {
	if lib == nil {
		return false
	}
	target := normalizeAPIPath(apiPath)
	for _, api := range lib.APIs {
		if api == nil {
			continue
		}
		if normalizeAPIPath(api.Path) == target {
			return true
		}
	}
	if lib.Cpp == nil {
		return false
	}
	for _, svc := range lib.Cpp.Services {
		if svc == nil {
			continue
		}
		if svc.ServiceProtoPath != "" && path.Dir(filepath.ToSlash(svc.ServiceProtoPath)) == target {
			return true
		}
		for _, extra := range svc.AdditionalProtoFiles {
			if extra != "" && path.Dir(filepath.ToSlash(extra)) == target {
				return true
			}
		}
	}
	return false
}

// Add initializes C++-specific library fields and populates service entries
// for any APIs in lib.APIs whose service protos are not yet represented in
// lib.Cpp.Services.
func Add(lib *config.Library, googleapisDir, defaultOutput string) (*config.Library, error) {
	if lib == nil {
		return nil, ErrMissingLibrary
	}
	name := strings.TrimSpace(lib.Name)
	if !isValidCppIdentifier(name) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidLibraryName, lib.Name)
	}
	lib.Name = name
	if strings.TrimSpace(lib.Output) == "" {
		baseOut := strings.TrimSpace(defaultOutput)
		if baseOut == "" {
			baseOut = "google/cloud"
		}
		lib.Output = filepath.ToSlash(DefaultOutput(name, baseOut))
	}
	if lib.Cpp == nil {
		lib.Cpp = &config.CppLibrary{}
	}
	if len(lib.Cpp.Services) == 0 && lib.Cpp.GenerateScaffold == nil {
		lib.Cpp.GenerateScaffold = new(true)
	}

	existingProtos := make(map[string]bool, len(lib.Cpp.Services))
	productPathByDir := make(map[string]string, len(lib.Cpp.Services))
	usedProductPaths := make(map[string]string, len(lib.Cpp.Services))
	for _, svc := range lib.Cpp.Services {
		if svc == nil {
			continue
		}
		cleanProduct := normalizeAPIPath(svc.ProductPath)
		if svc.ServiceProtoPath != "" {
			protoSlash := strings.TrimPrefix(path.Clean(filepath.ToSlash(svc.ServiceProtoPath)), "./")
			existingProtos[protoSlash] = true
			apiDir := path.Dir(protoSlash)
			if cleanProduct != "" && cleanProduct != "." {
				productPathByDir[apiDir] = cleanProduct
				if _, seen := usedProductPaths[cleanProduct]; !seen {
					usedProductPaths[cleanProduct] = apiDir
				}
			}
		}
		for _, extra := range svc.AdditionalProtoFiles {
			if extra != "" {
				existingProtos[strings.TrimPrefix(path.Clean(filepath.ToSlash(extra)), "./")] = true
			}
		}
	}

	defaultCopyrightYear := ""
	if strings.TrimSpace(lib.CopyrightYear) == "" {
		defaultCopyrightYear = strconv.Itoa(time.Now().UTC().Year())
	}

	for _, api := range lib.APIs {
		if api == nil || strings.TrimSpace(api.Path) == "" {
			continue
		}
		apiPath, err := validateAPIPath(api.Path)
		if err != nil {
			return nil, err
		}
		apiDir := filepath.Join(googleapisDir, filepath.FromSlash(apiPath))
		meta, err := findServiceYAMLMetadata(googleapisDir, apiPath)
		if err != nil {
			return nil, fmt.Errorf("api %q: %w", apiPath, err)
		}
		protos, err := discoverServiceProtos(apiDir, meta)
		if err != nil {
			return nil, fmt.Errorf("api %q: %w", apiPath, err)
		}
		var newProtos []string
		for _, protoFile := range protos {
			fullProto := path.Join(apiPath, protoFile)
			if !existingProtos[fullProto] {
				newProtos = append(newProtos, protoFile)
			}
		}
		if len(newProtos) == 0 {
			continue
		}

		productPath, ok := productPathByDir[apiPath]
		if !ok {
			productPath = deriveProductPath(lib.Output, lib.Name, apiPath)
			if owner, taken := usedProductPaths[productPath]; taken && owner != apiPath {
				return nil, fmt.Errorf("%w: product path %q for %q collides with %q", ErrInvalidProductPath, productPath, apiPath, owner)
			}
			productPathByDir[apiPath] = productPath
			usedProductPaths[productPath] = apiPath
		}

		experimental := isExperimentalAPI(apiPath)
		restOnly := isRestOnlyAPI(apiDir)
		for _, protoFile := range newProtos {
			fullProto := path.Join(apiPath, protoFile)
			svc := &config.CppService{
				ServiceProtoPath:     fullProto,
				ProductPath:          productPath,
				CopyrightYear:        defaultCopyrightYear,
				RetryableStatusCodes: slices.Clone(defaultRetryableStatus),
				Experimental:         experimental,
			}
			if restOnly {
				svc.GenerateRestTransport = true
				svc.GenerateGrpcTransport = new(false)
			}
			lib.Cpp.Services = append(lib.Cpp.Services, svc)
			existingProtos[fullProto] = true
		}
	}
	return lib, nil
}

func validateAPIPath(p string) (string, error) {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty path", ErrInvalidAPIPath)
	}
	if strings.HasPrefix(trimmed, "/") || filepath.IsAbs(trimmed) || strings.Contains(trimmed, "\\") {
		return "", fmt.Errorf("%w: %q must be relative", ErrInvalidAPIPath, p)
	}
	cleaned := strings.TrimSuffix(path.Clean(filepath.ToSlash(trimmed)), "/")
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q escapes googleapis root", ErrInvalidAPIPath, p)
	}
	return cleaned, nil
}

func discoverServiceProtos(apiDir string, meta *serviceYAMLMetadata) ([]string, error) {
	entries, err := os.ReadDir(apiDir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %q: %w", apiDir, err)
	}
	var yamlAPIs map[string]bool
	if meta != nil && len(meta.APIs) > 0 {
		yamlAPIs = make(map[string]bool, len(meta.APIs))
		for _, a := range meta.APIs {
			yamlAPIs[a] = true
		}
	}

	var matched []string
	var fallback []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".proto") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(apiDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", entry.Name(), err)
		}
		pkg, services := parseProtoServices(string(data))
		if len(services) == 0 {
			continue
		}
		fallback = append(fallback, entry.Name())
		if yamlAPIs == nil {
			continue
		}
		for _, svc := range services {
			fullName := svc
			if pkg != "" {
				fullName = pkg + "." + svc
			}
			if yamlAPIs[fullName] {
				matched = append(matched, entry.Name())
				break
			}
		}
	}
	if len(matched) > 0 {
		return matched, nil
	}
	if len(fallback) > 0 {
		return fallback, nil
	}
	return nil, fmt.Errorf("%w in %q", ErrNoServiceProto, apiDir)
}

func parseProtoServices(src string) (string, []string) {
	cleaned := stripProtoComments(src)
	var pkg string
	if m := protoPackageRE.FindStringSubmatch(cleaned); m != nil {
		pkg = m[1]
	}
	var services []string
	for _, m := range protoServiceRE.FindAllStringSubmatch(cleaned, -1) {
		services = append(services, m[1])
	}
	return pkg, services
}

func stripProtoComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	var quote byte
	escaped := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if quote != 0 {
			if escaped {
				escaped = false
				writeMaskedProtoChar(&b, c)
				continue
			}
			if c == '\\' {
				escaped = true
				b.WriteByte(' ')
				continue
			}
			if c == quote {
				quote = 0
				b.WriteByte(c)
				continue
			}
			writeMaskedProtoChar(&b, c)
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				i += 2
				for i < len(src) && src[i] != '\n' {
					i++
				}
				if i < len(src) {
					b.WriteByte('\n')
				}
				continue
			}
			if src[i+1] == '*' {
				i += 2
				for i+1 < len(src) && (src[i] != '*' || src[i+1] != '/') {
					if src[i] == '\n' {
						b.WriteByte('\n')
					}
					i++
				}
				i++
				continue
			}
		}
		if c == '"' || c == '\'' {
			quote = c
		}
		b.WriteByte(c)
	}
	return b.String()
}

func writeMaskedProtoChar(b *strings.Builder, c byte) {
	if c == '\n' {
		b.WriteByte('\n')
		return
	}
	b.WriteByte(' ')
}

func isRestOnlyAPI(apiDir string) bool {
	data, err := os.ReadFile(filepath.Join(apiDir, "BUILD.bazel"))
	if err != nil {
		return false
	}
	content := string(data)
	hasCCProto := false
	hasGapicRule := false
	hasRestTransport := false
	for _, idx := range bazelRuleStartRE.FindAllStringSubmatchIndex(content, -1) {
		ruleName := content[idx[2]:idx[3]]
		argsBody, ok := extractParenBlock(content, idx[1])
		if !ok {
			continue
		}
		cleaned := stripHashComments(argsBody)
		if ruleName == "cc_grpc_library" {
			return false
		}
		if ruleName == "cc_gapic_library" && bazelTransportRestRE.MatchString(cleaned) {
			hasRestTransport = true
		}
		if ruleName == "cc_proto_library" {
			hasCCProto = true
		}
		if strings.HasSuffix(ruleName, "_gapic_library") || bazelRestNumericEnums.MatchString(cleaned) {
			hasGapicRule = true
		}
	}
	return hasRestTransport || (hasCCProto && hasGapicRule)
}

func isExperimentalAPI(apiPath string) bool {
	version := serviceconfig.ExtractVersion(apiPath)
	return strings.Contains(version, "alpha") || strings.Contains(version, "beta")
}

func deriveProductPath(libOutput, libName, apiPath string) string {
	out := normalizeAPIPath(libOutput)
	if out == "" || out == "." {
		out = path.Join("google/cloud", libName)
	}
	if apiPath == out || strings.HasPrefix(apiPath, out+"/") {
		return apiPath
	}
	if libName != "" {
		marker := "/" + libName + "/"
		if _, after, ok := strings.Cut(apiPath, marker); ok {
			return path.Join(out, after)
		}
	}
	trimmed := strings.TrimPrefix(apiPath, "google/cloud/")
	trimmed = strings.TrimPrefix(trimmed, "google/")
	if version := serviceconfig.ExtractVersion(trimmed); version != "" {
		parts := strings.Split(trimmed, "/")
		if len(parts) > 2 {
			if subAPI := parts[len(parts)-2]; subAPI != "" && subAPI != libName {
				return path.Join(out, subAPI, version)
			}
		}
		return path.Join(out, version)
	}
	return out
}
