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
	"bytes"
	"context"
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
)

const (
	cmakeFeaturesRelPath = "cmake/GoogleCloudCppFeatures.cmake"
	bazelLibrariesPath   = "libraries.bzl"
)

var (
	// ErrMissingConfig indicates that a nil Config was provided to PostGenerate.
	ErrMissingConfig = errors.New("cpp post-generate requires a non-nil config")

	cmakeSetStartRE = regexp.MustCompile(`(?m)^set\((GOOGLE_CLOUD_CPP_(?:EXPERIMENTAL|TRANSITION|GA)_LIBRARIES)\b`)
	bzlListRE       = regexp.MustCompile(`(?ms)^(GOOGLE_CLOUD_CPP_(?:EXPERIMENTAL|TRANSITION|GA)_LIBRARIES) = \[(.*?)\]`)
	commentRE       = regexp.MustCompile(`(?m)#.*$`)
	quotedEntryRE   = regexp.MustCompile(`"([^"]+)"`)
)

// PostGenerate writes repository-level C++ CI metadata files such as
// ci/etc/expected_install_directories and updates CMake/Bazel feature lists
// after library generation.
func PostGenerate(ctx context.Context, repoPath string, cfg *config.Config) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if cfg == nil {
		return ErrMissingConfig
	}
	dirs, err := expectedInstallDirectories(cfg)
	if err != nil {
		return err
	}
	const installDirsRelPath = "ci/etc/expected_install_directories"
	if err := validatePathWithinRoot(repoPath, installDirsRelPath); err != nil {
		return err
	}
	dest := filepath.Join(repoPath, filepath.FromSlash(installDirsRelPath))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("creating install directories parent %q: %w", filepath.Dir(dest), err)
	}
	content := strings.Join(dirs, "\n") + "\n"
	if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
		return fmt.Errorf("writing %q: %w", dest, err)
	}
	return updateFeatureLists(repoPath, cfg)
}

func expectedInstallDirectories(cfg *config.Config) ([]string, error) {
	dirs := []string{".", "./lib64", "./lib64/cmake"}
	for _, lib := range cfg.Libraries {
		if lib == nil || lib.Cpp == nil || lib.Cpp.OmitInstallDirectories {
			continue
		}
		for _, svc := range lib.Cpp.Services {
			if svc == nil {
				continue
			}
			productPath, err := validateServiceProductPath(lib.Output, svc.ProductPath)
			if err != nil {
				return nil, fmt.Errorf("library %q: %w", lib.Name, err)
			}
			protoPath, err := validateProtoPath(svc.ServiceProtoPath)
			if err != nil {
				return nil, fmt.Errorf("%w: library %q", err, lib.Name)
			}

			dirs = append(dirs, parentPaths("./include/"+productPath)...)
			dirs = append(dirs, "./include/"+productPath+"/internal")
			if protoDir := path.Dir(protoPath); protoDir != "." && protoDir != "" {
				dirs = append(dirs, parentPaths("./include/"+protoDir)...)
			}
			if !svc.OmitConnection {
				dirs = append(dirs, "./include/"+productPath+"/mocks")
			}

			libName, err := installLibraryName(lib, productPath)
			if err != nil {
				return nil, fmt.Errorf("library %q: %w", lib.Name, err)
			}
			dirs = append(dirs, "./lib64/cmake/google_cloud_cpp_"+libName)
			if !svc.OmitConnection && !lib.Cpp.OmitMocksInstallDirectory {
				dirs = append(dirs, "./lib64/cmake/google_cloud_cpp_"+libName+"_mocks")
			}
		}
	}
	slices.Sort(dirs)
	return slices.Compact(dirs), nil
}

func installLibraryName(lib *config.Library, productPath string) (string, error) {
	if lib != nil && strings.TrimSpace(lib.Output) != "" {
		dir, err := validateRelativePath(lib.Output)
		if err != nil {
			return "", err
		}
		return path.Base(dir), nil
	}
	if lib != nil && strings.TrimSpace(lib.Name) != "" {
		name := strings.TrimSpace(lib.Name)
		if name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
			return "", fmt.Errorf("%w: %q", ErrInvalidLibraryName, lib.Name)
		}
		return name, nil
	}
	return path.Base(productPath), nil
}

func parentPaths(p string) []string {
	parents := []string{p}
	for {
		idx := strings.LastIndexByte(p, '/')
		if idx < 0 {
			break
		}
		p = p[:idx]
		parents = append(parents, p)
	}
	return parents
}

type featureCandidate struct {
	name         string
	experimental bool
}

func updateFeatureLists(repoPath string, cfg *config.Config) error {
	candidates, err := collectFeatureCandidates(cfg)
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		return nil
	}
	if err := updateCMakeFeaturesFile(repoPath, candidates); err != nil {
		return err
	}
	return updateBazelLibrariesFile(repoPath, candidates)
}

func collectFeatureCandidates(cfg *config.Config) ([]featureCandidate, error) {
	var defaultOut string
	if cfg.Default != nil {
		defaultOut = cfg.Default.Output
	}
	var candidates []featureCandidate
	for _, lib := range cfg.Libraries {
		if lib == nil || lib.Cpp == nil || lib.Cpp.OmitInstallDirectories {
			continue
		}
		if !effectiveGenerateScaffold(cfg, lib) {
			continue
		}
		out := strings.TrimSpace(lib.Output)
		if out == "" && defaultOut != "" && strings.TrimSpace(lib.Name) != "" {
			out = filepath.ToSlash(DefaultOutput(lib.Name, defaultOut))
		}
		if out == "" && len(lib.Cpp.Services) > 0 && lib.Cpp.Services[0] != nil {
			out = lib.Cpp.Services[0].ProductPath
		}
		cleanOut, err := validateRelativePath(out)
		if err != nil {
			return nil, fmt.Errorf("library %q: %w", lib.Name, err)
		}
		if !strings.HasPrefix(cleanOut, "google/cloud/") {
			continue
		}
		libName, err := installLibraryName(lib, cleanOut)
		if err != nil {
			return nil, fmt.Errorf("library %q: %w", lib.Name, err)
		}
		candidates = append(candidates, featureCandidate{
			name:         libName,
			experimental: isLibraryExperimental(lib),
		})
	}
	return candidates, nil
}

func effectiveGenerateScaffold(cfg *config.Config, lib *config.Library) bool {
	if lib != nil && lib.Cpp != nil && lib.Cpp.GenerateScaffold != nil {
		return *lib.Cpp.GenerateScaffold
	}
	if cfg != nil && cfg.Default != nil && cfg.Default.Cpp != nil && cfg.Default.Cpp.GenerateScaffold != nil {
		return *cfg.Default.Cpp.GenerateScaffold
	}
	return false
}

func isLibraryExperimental(lib *config.Library) bool {
	if lib == nil || lib.Cpp == nil || len(lib.Cpp.Services) == 0 {
		return false
	}
	hasService := false
	for _, svc := range lib.Cpp.Services {
		if svc == nil {
			continue
		}
		hasService = true
		if !svc.Experimental {
			return false
		}
	}
	return hasService
}

func updateCMakeFeaturesFile(repoPath string, candidates []featureCandidate) error {
	if err := validatePathWithinRoot(repoPath, cmakeFeaturesRelPath); err != nil {
		return err
	}
	fullPath := filepath.Join(repoPath, filepath.FromSlash(cmakeFeaturesRelPath))
	info, err := os.Lstat(fullPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspecting %q: %w", fullPath, err)
	}
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("reading %q: %w", fullPath, err)
	}
	src := string(raw)

	type cmakeBlock struct {
		name  string
		start int
		end   int
		items []string
	}
	blocks := make(map[string]cmakeBlock, 3)
	existing := make(map[string]bool)
	for _, m := range cmakeSetStartRE.FindAllStringSubmatchIndex(src, -1) {
		varName := src[m[2]:m[3]]
		parenIdx := strings.IndexByte(src[m[0]:], '(')
		if parenIdx < 0 {
			continue
		}
		openIdx := m[0] + parenIdx + 1
		body, ok := extractParenBlock(src, openIdx)
		if !ok {
			continue
		}
		items := extractQuotedItems(body)
		for _, item := range items {
			existing[item] = true
		}
		blocks[varName] = cmakeBlock{
			name:  varName,
			start: m[0],
			end:   openIdx + len(body) + 1,
			items: items,
		}
	}

	additions := missingFeaturesByStage(candidates, existing)
	if len(additions["GOOGLE_CLOUD_CPP_GA_LIBRARIES"]) == 0 && len(additions["GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES"]) == 0 {
		return nil
	}

	var edits []textEdit
	for _, varName := range []string{"GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES", "GOOGLE_CLOUD_CPP_GA_LIBRARIES"} {
		extra := additions[varName]
		if len(extra) == 0 {
			continue
		}
		block, ok := blocks[varName]
		if !ok {
			return fmt.Errorf("missing %s in %q", varName, fullPath)
		}
		merged := sortedUnique(slices.Concat(block.items, extra))
		var b strings.Builder
		b.WriteString("set(")
		b.WriteString(varName)
		b.WriteString("\n    # cmake-format: sort")
		for _, item := range merged {
			b.WriteString("\n    \"")
			b.WriteString(item)
			b.WriteByte('"')
		}
		b.WriteByte(')')
		edits = append(edits, textEdit{start: block.start, end: block.end, replacement: b.String()})
	}
	updated := applyTextEdits(src, edits)
	if bytes.Equal(raw, []byte(updated)) {
		return nil
	}
	if err := os.WriteFile(fullPath, []byte(updated), info.Mode().Perm()); err != nil {
		return fmt.Errorf("writing %q: %w", fullPath, err)
	}
	return nil
}

func updateBazelLibrariesFile(repoPath string, candidates []featureCandidate) error {
	if err := validatePathWithinRoot(repoPath, bazelLibrariesPath); err != nil {
		return err
	}
	fullPath := filepath.Join(repoPath, filepath.FromSlash(bazelLibrariesPath))
	info, err := os.Lstat(fullPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspecting %q: %w", fullPath, err)
	}
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("reading %q: %w", fullPath, err)
	}
	src := string(raw)

	type bzlBlock struct {
		start int
		end   int
		items []string
	}
	blocks := make(map[string]bzlBlock, 3)
	existing := make(map[string]bool)
	for _, m := range bzlListRE.FindAllStringSubmatchIndex(src, -1) {
		varName := src[m[2]:m[3]]
		body := src[m[4]:m[5]]
		items := extractQuotedItems(body)
		for _, item := range items {
			existing[item] = true
		}
		blocks[varName] = bzlBlock{
			start: m[0],
			end:   m[1],
			items: items,
		}
	}

	additions := missingFeaturesByStage(candidates, existing)
	if len(additions["GOOGLE_CLOUD_CPP_GA_LIBRARIES"]) == 0 && len(additions["GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES"]) == 0 {
		return nil
	}

	var edits []textEdit
	for _, varName := range []string{"GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES", "GOOGLE_CLOUD_CPP_GA_LIBRARIES"} {
		extra := additions[varName]
		if len(extra) == 0 {
			continue
		}
		block, ok := blocks[varName]
		if !ok {
			return fmt.Errorf("missing %s in %q", varName, fullPath)
		}
		merged := sortedUnique(slices.Concat(block.items, extra))
		var b strings.Builder
		b.WriteString(varName)
		b.WriteString(" = [\n")
		for _, item := range merged {
			b.WriteString("    \"")
			b.WriteString(item)
			b.WriteString("\",\n")
		}
		b.WriteByte(']')
		edits = append(edits, textEdit{start: block.start, end: block.end, replacement: b.String()})
	}
	updated := applyTextEdits(src, edits)
	if bytes.Equal(raw, []byte(updated)) {
		return nil
	}
	if err := os.WriteFile(fullPath, []byte(updated), info.Mode().Perm()); err != nil {
		return fmt.Errorf("writing %q: %w", fullPath, err)
	}
	return nil
}

func missingFeaturesByStage(candidates []featureCandidate, existing map[string]bool) map[string][]string {
	additions := map[string][]string{
		"GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES": nil,
		"GOOGLE_CLOUD_CPP_GA_LIBRARIES":           nil,
	}
	for _, c := range candidates {
		if existing[c.name] {
			continue
		}
		existing[c.name] = true
		if c.experimental {
			additions["GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES"] = append(additions["GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES"], c.name)
		} else {
			additions["GOOGLE_CLOUD_CPP_GA_LIBRARIES"] = append(additions["GOOGLE_CLOUD_CPP_GA_LIBRARIES"], c.name)
		}
	}
	return additions
}

func extractQuotedItems(s string) []string {
	cleaned := commentRE.ReplaceAllString(s, "")
	matches := quotedEntryRE.FindAllStringSubmatch(cleaned, -1)
	items := make([]string, 0, len(matches))
	for _, m := range matches {
		items = append(items, m[1])
	}
	return items
}

type textEdit struct {
	start       int
	end         int
	replacement string
}

func applyTextEdits(src string, edits []textEdit) string {
	slices.SortFunc(edits, func(a, b textEdit) int {
		return b.start - a.start
	})
	out := src
	for _, e := range edits {
		out = out[:e.start] + e.replacement + out[e.end:]
	}
	return out
}
