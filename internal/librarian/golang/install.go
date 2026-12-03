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
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
	"golang.org/x/mod/module"
)

const (
	envGoBin = "GOBIN"
	toolsDir = "go_tools"
)

var (
	// errInvalidGoTool indicates a go tool configuration entry is malformed.
	errInvalidGoTool = errors.New("invalid go tool")
	// errMissingToolVersion indicates a go tool entry is missing its version.
	errMissingToolVersion = errors.New("go tool missing version")
	// errNoToolsSpecified indicates no Go tools were provided in the configuration.
	errNoToolsSpecified = errors.New("no tools specified in configuration")
)

// Install installs the tools required for Go library generation.
func Install(ctx context.Context, tools *config.Tools) error {
	if tools == nil || len(tools.Go) == 0 {
		return errNoToolsSpecified
	}
	return installGoTools(ctx, tools.Go, defaultRetryBackoff)
}

// InstallDir gets the directory where tools should be installed.
func InstallDir() (string, error) {
	dir, err := cache.BinDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(dir, toolsDir))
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
	installDir, err := InstallDir()
	if err != nil {
		return err
	}
	env := map[string]string{envGoBin: installDir}
	for _, tool := range goTools {
		toolStr := fmt.Sprintf("%s@%s", tool.Name, tool.Version)
		if err := runCommandWithEnvAndBackoff(ctx, "", env, initialBackoff, command.Go, "install", "--", toolStr); err != nil {
			return err
		}
	}
	return nil
}
