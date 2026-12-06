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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
)

var (
	// ErrInvalidAPIPath indicates that an API path is empty, absolute, or escapes bounds.
	ErrInvalidAPIPath = errors.New("invalid cpp api path")
	// ErrNoServiceProto indicates that an API directory contains no proto files declaring a service.
	ErrNoServiceProto = errors.New("no service proto files found")

	protoPackageRE = regexp.MustCompile(`(?m)^\s*package\s+([A-Za-z_][A-Za-z0-9_.]*)\s*;`)
	protoServiceRE = regexp.MustCompile(`(?m)^\s*service\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)
)

type grpcServiceConfigJSON struct {
	MethodConfig []struct {
		RetryPolicy *struct {
			RetryableStatusCodes []string `json:"retryableStatusCodes"`
		} `json:"retryPolicy"`
	} `json:"methodConfig"`
}

// DefaultLibraryName derives a C++ library name from an API path by checking
// publishing.api_short_name in the service config YAML and falling back to the
// normalized directory path without version suffixes.
func DefaultLibraryName(googleapisDir, apiPath string) (string, error) {
	cleaned, err := validateAPIPath(apiPath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(googleapisDir) != "" {
		apiDir := filepath.Join(googleapisDir, filepath.FromSlash(cleaned))
		meta, err := loadServiceYAMLMetadataInDir(apiDir)
		if err != nil {
			return "", err
		}
		if meta != nil {
			if short := strings.TrimSpace(meta.APIShortName); short != "" {
				return strings.ToLower(short), nil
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
	return strings.ToLower(strings.ReplaceAll(trimmed, "/", "_")), nil
}

// HasAPI reports whether lib already references apiPath in either its APIs
// list or its C++ service proto paths.
func HasAPI(lib *config.Library, apiPath string) bool {
	if lib == nil {
		return false
	}
	target := strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(apiPath))), "/")
	for _, api := range lib.APIs {
		if api == nil {
			continue
		}
		if strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(api.Path))), "/") == target {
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
// for any APIs in lib.APIs not yet represented in lib.Cpp.Services.
func Add(lib *config.Library, googleapisDir string) (*config.Library, error) {
	if lib == nil {
		return nil, ErrMissingLibrary
	}
	if strings.TrimSpace(lib.Output) == "" && strings.TrimSpace(lib.Name) != "" {
		if _, err := validateRelativePath(lib.Name); err != nil {
			return nil, fmt.Errorf("%w: %q", ErrInvalidLibraryName, lib.Name)
		}
		lib.Output = path.Join("google/cloud", strings.TrimSpace(lib.Name))
	}
	if lib.Cpp == nil {
		lib.Cpp = &config.CppLibrary{}
	}
	if len(lib.Cpp.Services) == 0 && lib.Cpp.GenerateScaffold == nil {
		lib.Cpp.GenerateScaffold = new(true)
	}

	existingDirs := make(map[string]bool, len(lib.Cpp.Services))
	for _, svc := range lib.Cpp.Services {
		if svc == nil {
			continue
		}
		if svc.ServiceProtoPath != "" {
			existingDirs[path.Dir(filepath.ToSlash(svc.ServiceProtoPath))] = true
		}
		for _, extra := range svc.AdditionalProtoFiles {
			if extra != "" {
				existingDirs[path.Dir(filepath.ToSlash(extra))] = true
			}
		}
	}

	for _, api := range lib.APIs {
		if api == nil || strings.TrimSpace(api.Path) == "" {
			continue
		}
		apiPath, err := validateAPIPath(api.Path)
		if err != nil {
			return nil, err
		}
		if existingDirs[apiPath] {
			continue
		}
		apiDir := filepath.Join(googleapisDir, filepath.FromSlash(apiPath))
		meta, err := loadServiceYAMLMetadataInDir(apiDir)
		if err != nil {
			return nil, fmt.Errorf("api %q: %w", apiPath, err)
		}
		protos, err := discoverServiceProtos(apiDir, meta)
		if err != nil {
			return nil, fmt.Errorf("api %q: %w", apiPath, err)
		}
		codes, err := loadRetryableStatusCodes(apiDir)
		if err != nil {
			return nil, fmt.Errorf("api %q: %w", apiPath, err)
		}
		experimental := isExperimentalAPI(apiPath, meta)
		productPath := deriveProductPath(lib.Output, lib.Name, apiPath)
		for _, protoFile := range protos {
			lib.Cpp.Services = append(lib.Cpp.Services, &config.CppService{
				ServiceProtoPath:     path.Join(apiPath, protoFile),
				ProductPath:          productPath,
				RetryableStatusCodes: slices.Clone(codes),
				Experimental:         experimental,
			})
		}
		existingDirs[apiPath] = true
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

func loadServiceYAMLMetadataInDir(dir string) (*serviceYAMLMetadata, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading directory %q: %w", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, "gapic.yaml") {
			continue
		}
		return loadServiceYAMLMetadata(filepath.Join(dir, name))
	}
	return nil, nil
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
			b.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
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

func loadRetryableStatusCodes(apiDir string) ([]string, error) {
	entries, err := os.ReadDir(apiDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading directory %q: %w", apiDir, err)
	}
	seen := make(map[string]bool)
	var codes []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_grpc_service_config.json") {
			continue
		}
		fullPath := filepath.Join(apiDir, entry.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", fullPath, err)
		}
		var cfg grpcServiceConfigJSON
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parsing %q: %w", fullPath, err)
		}
		for _, mc := range cfg.MethodConfig {
			if mc.RetryPolicy == nil {
				continue
			}
			for _, raw := range mc.RetryPolicy.RetryableStatusCodes {
				cppCode := grpcStatusCodeToCpp(raw)
				if cppCode == "" || seen[cppCode] {
					continue
				}
				seen[cppCode] = true
				codes = append(codes, cppCode)
			}
		}
	}
	slices.Sort(codes)
	return codes, nil
}

func grpcStatusCodeToCpp(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "k") && !strings.Contains(trimmed, "_") {
		return trimmed
	}
	var b strings.Builder
	b.WriteByte('k')
	for part := range strings.SplitSeq(trimmed, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(strings.ToLower(part[1:]))
	}
	return b.String()
}

func isExperimentalAPI(apiPath string, meta *serviceYAMLMetadata) bool {
	if meta != nil && len(meta.LibrarySettings) > 0 {
		dotted := strings.ReplaceAll(apiPath, "/", ".")
		for _, ls := range meta.LibrarySettings {
			if ls != nil && ls.Version == dotted && strings.TrimSpace(ls.LaunchStage) != "" {
				return !strings.EqualFold(strings.TrimSpace(ls.LaunchStage), "GA")
			}
		}
		if len(meta.LibrarySettings) == 1 && meta.LibrarySettings[0] != nil {
			if stage := strings.TrimSpace(meta.LibrarySettings[0].LaunchStage); stage != "" {
				return !strings.EqualFold(stage, "GA")
			}
		}
	}
	version := serviceconfig.ExtractVersion(apiPath)
	return strings.Contains(version, "alpha") || strings.Contains(version, "beta")
}

func deriveProductPath(libOutput, libName, apiPath string) string {
	out := strings.TrimSuffix(path.Clean(filepath.ToSlash(strings.TrimSpace(libOutput))), "/")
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
	if version := serviceconfig.ExtractVersion(apiPath); version != "" {
		return path.Join(out, version)
	}
	return out
}
