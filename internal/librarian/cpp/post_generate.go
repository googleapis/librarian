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
// ci/etc/expected_install_directories after library generation.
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
	return nil
}

// UpdateFeatureLists keeps CMake (cmake/GoogleCloudCppFeatures.cmake) and
// Bazel (libraries.bzl) library lists synchronized with configured scaffold
// libraries, including graduating libraries from experimental to GA.
func UpdateFeatureLists(ctx context.Context, repoPath string, cfg *config.Config) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if cfg == nil {
		return ErrMissingConfig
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
			for _, extra := range svc.AdditionalProtoFiles {
				if strings.TrimSpace(extra) == "" {
					continue
				}
				extraPath, err := validateProtoPath(extra)
				if err != nil {
					return nil, fmt.Errorf("%w: library %q", err, lib.Name)
				}
				if extraDir := path.Dir(extraPath); extraDir != "." && extraDir != "" {
					dirs = append(dirs, parentPaths("./include/"+extraDir)...)
				}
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
	outputPrefix := "google/cloud"
	if strings.TrimSpace(defaultOut) != "" {
		cleanDefault, err := validateRelativePath(defaultOut)
		if err != nil {
			return nil, fmt.Errorf("default output: %w", err)
		}
		outputPrefix = cleanDefault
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
		if cleanOut != outputPrefix && !strings.HasPrefix(cleanOut, outputPrefix+"/") {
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

const (
	cmakeExperimentalVar = "GOOGLE_CLOUD_CPP_EXPERIMENTAL_LIBRARIES"
	cmakeTransitionVar   = "GOOGLE_CLOUD_CPP_TRANSITION_LIBRARIES"
	cmakeGAVar           = "GOOGLE_CLOUD_CPP_GA_LIBRARIES"
)

type featureBlockDelta struct {
	add    []string
	remove map[string]bool
}

func computeFeatureDeltas(candidates []featureCandidate, inBlock map[string][]string) map[string]featureBlockDelta {
	deltas := map[string]featureBlockDelta{
		cmakeExperimentalVar: {remove: make(map[string]bool)},
		cmakeGAVar:           {remove: make(map[string]bool)},
	}
	inExp := toBoolMap(inBlock[cmakeExperimentalVar])
	inTrans := toBoolMap(inBlock[cmakeTransitionVar])
	inGA := toBoolMap(inBlock[cmakeGAVar])
	seen := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		if seen[c.name] {
			continue
		}
		seen[c.name] = true
		if inTrans[c.name] {
			continue
		}
		if c.experimental {
			if inGA[c.name] {
				deltas[cmakeGAVar].remove[c.name] = true
			}
			if !inExp[c.name] {
				d := deltas[cmakeExperimentalVar]
				d.add = append(d.add, c.name)
				deltas[cmakeExperimentalVar] = d
			}
		} else {
			if inExp[c.name] {
				deltas[cmakeExperimentalVar].remove[c.name] = true
			}
			if !inGA[c.name] {
				d := deltas[cmakeGAVar]
				d.add = append(d.add, c.name)
				deltas[cmakeGAVar] = d
			}
		}
	}
	for k, d := range deltas {
		d.add = sortedUnique(d.add)
		deltas[k] = d
	}
	return deltas
}

func toBoolMap(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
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
		start int
		end   int
		items []string
	}
	blocks := make(map[string]cmakeBlock, 3)
	inBlock := make(map[string][]string, 3)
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
		inBlock[varName] = items
		blocks[varName] = cmakeBlock{
			start: m[0],
			end:   openIdx + len(body) + 1,
			items: items,
		}
	}

	deltas := computeFeatureDeltas(candidates, inBlock)
	var edits []textEdit
	for _, varName := range []string{cmakeExperimentalVar, cmakeGAVar} {
		delta := deltas[varName]
		if len(delta.add) == 0 && len(delta.remove) == 0 {
			continue
		}
		block, ok := blocks[varName]
		if !ok {
			return fmt.Errorf("missing %s in %q", varName, fullPath)
		}
		updatedBlock := editCMakeBlockPreservingComments(src[block.start:block.end], varName, delta)
		edits = append(edits, textEdit{start: block.start, end: block.end, replacement: updatedBlock})
	}
	if len(edits) == 0 {
		return nil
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

func editCMakeBlockPreservingComments(blockText, varName string, delta featureBlockDelta) string {
	lines := strings.Split(blockText, "\n")
	// Handle empty single-line/two-line block like `set(VAR # cmake-format: sort\n)`.
	if len(extractQuotedItems(blockText)) == 0 && len(delta.add) > 0 {
		var b strings.Builder
		b.WriteString("set(")
		b.WriteString(varName)
		b.WriteString("\n    # cmake-format: sort")
		for _, item := range delta.add {
			b.WriteString("\n    \"")
			b.WriteString(item)
			b.WriteByte('"')
		}
		b.WriteByte(')')
		return b.String()
	}

	var kept []string
	lastItemIdx := -1
	for i, line := range lines {
		if item, ok := lineSingleQuotedItem(line); ok && delta.remove[item] {
			if strings.HasSuffix(strings.TrimRight(line, " \t"), ")") && lastItemIdx >= 0 {
				kept[lastItemIdx] += ")"
			}
			continue
		}
		kept = append(kept, line)
		if i > 0 {
			if _, ok := lineSingleQuotedItem(line); ok {
				lastItemIdx = len(kept) - 1
			}
		}
	}

	if len(delta.add) == 0 && len(extractQuotedItems(strings.Join(kept, "\n"))) == 0 {
		hasCustomComment := false
		for _, line := range kept {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") && !strings.Contains(trimmed, "cmake-format: sort") {
				hasCustomComment = true
				break
			}
		}
		if !hasCustomComment {
			return "set(" + varName + " # cmake-format: sort\n)"
		}
		if last := len(kept) - 1; last >= 0 && !strings.HasSuffix(strings.TrimRight(kept[last], " \t"), ")") {
			kept = append(kept, ")")
		}
		return strings.Join(kept, "\n")
	}

	for _, item := range delta.add {
		newLine := "    \"" + item + "\""
		inserted := false
		lastItemIdx := -1
		for i, line := range kept {
			existingItem, ok := lineSingleQuotedItem(line)
			if !ok {
				continue
			}
			lastItemIdx = i
			if item < existingItem {
				kept = slices.Insert(kept, i, newLine)
				inserted = true
				break
			}
		}
		if !inserted {
			if lastItemIdx >= 0 {
				trimmed := strings.TrimSpace(kept[lastItemIdx])
				if strings.HasSuffix(trimmed, ")") {
					kept[lastItemIdx] = strings.TrimSuffix(kept[lastItemIdx], ")")
					newLine += ")"
				}
				kept = slices.Insert(kept, lastItemIdx+1, newLine)
			} else if len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == ")" {
				kept = slices.Insert(kept, len(kept)-1, newLine)
			} else {
				kept = append(kept, newLine)
			}
		}
	}
	return strings.Join(kept, "\n")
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
	}
	blocks := make(map[string]bzlBlock, 3)
	inBlock := make(map[string][]string, 3)
	for _, m := range bzlListRE.FindAllStringSubmatchIndex(src, -1) {
		varName := src[m[2]:m[3]]
		body := src[m[4]:m[5]]
		inBlock[varName] = extractQuotedItems(body)
		blocks[varName] = bzlBlock{
			start: m[0],
			end:   m[1],
		}
	}

	deltas := computeFeatureDeltas(candidates, inBlock)
	var edits []textEdit
	for _, varName := range []string{cmakeExperimentalVar, cmakeGAVar} {
		delta := deltas[varName]
		if len(delta.add) == 0 && len(delta.remove) == 0 {
			continue
		}
		block, ok := blocks[varName]
		if !ok {
			return fmt.Errorf("missing %s in %q", varName, fullPath)
		}
		updatedBlock := editBazelBlockPreservingComments(src[block.start:block.end], delta)
		edits = append(edits, textEdit{start: block.start, end: block.end, replacement: updatedBlock})
	}
	if len(edits) == 0 {
		return nil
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

func editBazelBlockPreservingComments(blockText string, delta featureBlockDelta) string {
	lines := strings.Split(blockText, "\n")
	var kept []string
	for _, line := range lines {
		if item, ok := lineSingleQuotedItem(line); ok && delta.remove[item] {
			continue
		}
		kept = append(kept, line)
	}
	for _, item := range delta.add {
		newLine := "    \"" + item + "\","
		inserted := false
		for i, line := range kept {
			existingItem, ok := lineSingleQuotedItem(line)
			if !ok {
				continue
			}
			if item < existingItem {
				kept = slices.Insert(kept, i, newLine)
				inserted = true
				break
			}
		}
		if !inserted {
			insertAt := len(kept)
			if insertAt > 0 && strings.HasPrefix(strings.TrimSpace(kept[insertAt-1]), "]") {
				insertAt--
			}
			kept = slices.Insert(kept, insertAt, newLine)
		}
	}
	return strings.Join(kept, "\n")
}

func lineSingleQuotedItem(line string) (string, bool) {
	cleaned := commentRE.ReplaceAllString(line, "")
	matches := quotedEntryRE.FindAllStringSubmatch(cleaned, -1)
	if len(matches) != 1 {
		return "", false
	}
	return matches[0][1], true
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
