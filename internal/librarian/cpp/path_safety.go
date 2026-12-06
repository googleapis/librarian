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
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// ErrInvalidServiceProtoPath indicates that a service_proto_path is
	// absolute or contains parent-directory traversal segments.
	ErrInvalidServiceProtoPath = errors.New("invalid cpp service_proto_path")
	// ErrInvalidLibraryName indicates that a library name contains path
	// separators or traversal segments.
	ErrInvalidLibraryName = errors.New("invalid cpp library name")

	cppIdentifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func isValidCppIdentifier(s string) bool {
	return cppIdentifierRE.MatchString(s)
}

func sanitizeLibraryName(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	b.Grow(len(lower))
	for i := 0; i < len(lower); i++ {
		c := lower[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_':
			b.WriteByte(c)
		case c == '-', c == '/':
			b.WriteByte('_')
		}
	}
	return b.String()
}

func validateRelativePath(p string) (string, error) {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty path", ErrInvalidProductPath)
	}
	if strings.HasPrefix(trimmed, "/") || filepath.IsAbs(trimmed) || strings.Contains(trimmed, "\\") {
		return "", fmt.Errorf("%w: %q must be relative", ErrInvalidProductPath, p)
	}
	cleaned := strings.TrimSuffix(path.Clean(filepath.ToSlash(trimmed)), "/")
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q escapes workspace root", ErrInvalidProductPath, p)
	}
	return cleaned, nil
}

func validateProtoPath(p string) (string, error) {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return "", ErrMissingServiceProtoPath
	}
	if strings.HasPrefix(trimmed, "/") || filepath.IsAbs(trimmed) || strings.Contains(trimmed, "\\") {
		return "", fmt.Errorf("%w: %q must be relative", ErrInvalidServiceProtoPath, p)
	}
	cleaned := strings.TrimPrefix(path.Clean(filepath.ToSlash(trimmed)), "./")
	if cleaned == "" || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q escapes proto root", ErrInvalidServiceProtoPath, p)
	}
	return cleaned, nil
}

func validateServiceProductPath(libraryOutput, productPath string) (string, error) {
	cleaned, err := validateRelativePath(productPath)
	if err != nil {
		return "", err
	}
	if libraryOutput != "" {
		cleanOut, err := validateRelativePath(libraryOutput)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(filepath.FromSlash(cleanOut), filepath.FromSlash(cleaned))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			return "", fmt.Errorf("%w: %q is outside library output %q", ErrInvalidProductPath, productPath, libraryOutput)
		}
	}
	return cleaned, nil
}

// validatePathWithinRoot verifies that every existing component of relPath
// beneath rootDir is not a symlink and resolves strictly inside rootDir.
func validatePathWithinRoot(rootDir, relPath string) error {
	cleanRel, err := validateRelativePath(relPath)
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return fmt.Errorf("resolving root directory %q: %w", rootDir, err)
	}
	rootInfo, err := os.Lstat(absRoot)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspecting root directory %q: %w", rootDir, err)
	}
	if rootInfo.Mode()&os.ModeSymlink == 0 && !rootInfo.IsDir() {
		return fmt.Errorf("%w: root %q is not a directory", ErrInvalidProductPath, rootDir)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return fmt.Errorf("resolving root directory %q: %w", rootDir, err)
	}

	cur := absRoot
	for comp := range strings.SplitSeq(cleanRel, "/") {
		cur = filepath.Join(cur, comp)
		info, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("inspecting path %q: %w", relPath, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %q traverses symlink %q", ErrInvalidProductPath, relPath, cur)
		}
		resolved, err := filepath.EvalSymlinks(cur)
		if err != nil {
			return fmt.Errorf("%w: resolving %q: %w", ErrInvalidProductPath, relPath, err)
		}
		resolvedRel, err := filepath.Rel(realRoot, resolved)
		if err != nil || resolvedRel == ".." || strings.HasPrefix(resolvedRel, ".."+string(filepath.Separator)) || filepath.IsAbs(resolvedRel) {
			return fmt.Errorf("%w: %q resolves outside %q", ErrInvalidProductPath, relPath, rootDir)
		}
	}
	return nil
}
