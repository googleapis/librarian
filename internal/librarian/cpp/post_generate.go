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
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
)

// ErrMissingConfig indicates that a nil Config was provided to PostGenerate.
var ErrMissingConfig = errors.New("cpp post-generate requires a non-nil config")

// PostGenerate writes repository-level C++ CI metadata files such as
// ci/etc/expected_install_directories after full library generation.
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
