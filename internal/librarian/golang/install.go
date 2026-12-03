// Copyright 2025 Google LLC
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

package golang

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/version"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
	"golang.org/x/mod/module"
)

const (
	envGoBin       = "GOBIN"
	envGoToolchain = "GOTOOLCHAIN"
	toolsDir       = "go_tools"
)

var (
	// errEmptyGoVersion indicates go env GOVERSION produced an empty value.
	errEmptyGoVersion = errors.New("empty go toolchain version")
	// errInvalidGoTool indicates a go tool configuration entry is malformed.
	errInvalidGoTool = errors.New("invalid go tool")
	// errInvalidGoVersion indicates go env GOVERSION produced an unsafe value.
	errInvalidGoVersion = errors.New("invalid go toolchain version")
	// errMissingToolVersion indicates a go tool entry is missing its version.
	errMissingToolVersion = errors.New("go tool missing version")
	// errNoToolsSpecified indicates no Go tools were provided in the configuration.
	errNoToolsSpecified = errors.New("no tools specified in configuration")

	goExperimentRe = regexp.MustCompile(`^[A-Za-z0-9_,.-]+$`)
	goVersionRe    = regexp.MustCompile(`^go[0-9][A-Za-z0-9._-]*$`)
)

// Install installs the tools required for Go library generation.
func Install(ctx context.Context, tools *config.Tools) error {
	if tools == nil || len(tools.Go) == 0 {
		return errNoToolsSpecified
	}
	return installGoTools(ctx, tools.Go, defaultRetryBackoff)
}

// InstallDir gets the base directory where Go tools are installed.
func InstallDir() (string, error) {
	dir, err := cache.BinDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(dir, toolsDir))
}

// ToolchainInstallDir gets the directory where Go tools for the active Go
// toolchain should be installed.
func ToolchainInstallDir(ctx context.Context) (string, error) {
	cacheKey, _, err := toolchainVersion(ctx)
	if err != nil {
		return "", err
	}
	return toolchainInstallDir(cacheKey)
}

func toolchainInstallDir(cacheKey string) (string, error) {
	dir, err := InstallDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, cacheKey), nil
}

func toolchainVersion(ctx context.Context) (cacheKey, toolchain string, err error) {
	out, err := command.Output(ctx, command.Go, "env", "GOVERSION")
	if err != nil {
		return "", "", err
	}
	return parseToolchainVersion(out)
}

func parseToolchainVersion(raw string) (cacheKey, toolchain string, err error) {
	ver := strings.TrimSpace(raw)
	if ver == "" {
		return "", "", errEmptyGoVersion
	}
	if strings.HasPrefix(ver, "devel ") {
		if strings.IndexFunc(ver, unicode.IsControl) >= 0 {
			return "", "", fmt.Errorf("%w: %q", errInvalidGoVersion, ver)
		}
		sum := sha256.Sum256([]byte(ver))
		return fmt.Sprintf("devel-%x", sum[:8]), "local", nil
	}
	if isStandardGoVersion(ver) {
		return ver, ver, nil
	}
	for _, sep := range []string{"-X:", " X:"} {
		if base, exp, ok := strings.Cut(ver, sep); ok {
			if isStandardGoVersion(base) && goExperimentRe.MatchString(exp) && !strings.Contains(exp, "..") && !strings.HasSuffix(exp, ".") {
				return base + "-X_" + exp, "local", nil
			}
			return "", "", fmt.Errorf("%w: %q", errInvalidGoVersion, ver)
		}
	}
	return "", "", fmt.Errorf("%w: %q", errInvalidGoVersion, ver)
}

func isStandardGoVersion(ver string) bool {
	return goVersionRe.MatchString(ver) &&
		version.IsValid(ver) &&
		!strings.Contains(ver, "..") &&
		!strings.HasSuffix(ver, ".")
}

func validateGoTool(tool *config.GoTool) error {
	if tool == nil {
		return fmt.Errorf("%w: entry is nil", errInvalidGoTool)
	}
	if tool.Name == "" {
		return fmt.Errorf("%w: name is empty", errInvalidGoTool)
	}
	if tool.Version == "" {
		return fmt.Errorf("%w: %s", errMissingToolVersion, tool.Name)
	}
	if err := module.CheckImportPath(tool.Name); err != nil {
		return fmt.Errorf("%w: invalid name %q: %w", errInvalidGoTool, tool.Name, err)
	}
	firstSegment, _, _ := strings.Cut(tool.Name, "/")
	if strings.HasPrefix(firstSegment, ".") || !strings.Contains(firstSegment, ".") {
		return fmt.Errorf("%w: invalid module path %q", errInvalidGoTool, tool.Name)
	}
	if strings.HasPrefix(tool.Version, "-") || strings.Contains(tool.Version, "@") || strings.IndexFunc(tool.Version, isSpaceOrControl) >= 0 {
		return fmt.Errorf("%w: invalid version %q for %s", errInvalidGoTool, tool.Version, tool.Name)
	}
	return nil
}

func isSpaceOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}

func installGoTools(ctx context.Context, goTools []*config.GoTool, initialBackoff time.Duration) error {
	for _, tool := range goTools {
		if err := validateGoTool(tool); err != nil {
			return err
		}
	}
	cacheKey, toolchain, err := toolchainVersion(ctx)
	if err != nil {
		return err
	}
	installDir, err := toolchainInstallDir(cacheKey)
	if err != nil {
		return err
	}
	// Pin GOTOOLCHAIN alongside GOBIN so `go install pkg@version` does not
	// switch to a newer toolchain required by pkg@version's own go.mod.
	env := map[string]string{
		envGoBin:       installDir,
		envGoToolchain: toolchain,
	}
	for _, tool := range goTools {
		toolStr := fmt.Sprintf("%s@%s", tool.Name, tool.Version)
		if err := runCommandWithEnvAndBackoff(ctx, "", env, initialBackoff, command.Go, "install", "--", toolStr); err != nil {
			return err
		}
	}
	return nil
}
