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

package rust

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
)

// ResolveDependencies automatically resolves Protobuf dependencies for a Rust library.
func ResolveDependencies(ctx context.Context, cfg *config.Config, lib *config.Library, sources *sources.Sources) (*config.Config, error) {
	if lib.Offboarded || len(lib.APIs) == 0 {
		return cfg, nil
	}
	var pc *config.Protoc
	if cfg != nil && cfg.Tools != nil {
		pc = cfg.Tools.Protoc
	}
	externalPackages, err := findExternalPackages(lib, sources, pc)
	if err != nil {
		return nil, err
	}
	return resolveExternalPackages(cfg, lib, externalPackages), nil
}

// findExternalPackages identifies Protobuf packages that are used by the library
// but not defined within it. It parses the library's APIs into a model,
// finds all transitive dependencies, and returns the set of external Protobuf packages.
func findExternalPackages(lib *config.Library, sources *sources.Sources, pc *config.Protoc) (map[string]bool, error) {
	// Only resolve dependencies for the first API in the library.
	// This is consistent with how the Rust generator works.
	modelConfig, err := libraryToModelConfig(lib, lib.APIs[0], sources, pc)
	if err != nil {
		return nil, fmt.Errorf("failed to create model config: %w", err)
	}
	model, err := parser.CreateModel(modelConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}
	// Identify the packages owned by the current library.
	ownedPackages := make(map[string]bool)
	for _, api := range lib.APIs {
		ownedPackages[toPackageName(api.Path)] = true
	}
	for _, s := range model.Services() {
		ownedPackages[s.Package()] = true
	}
	for _, m := range model.Messages() {
		ownedPackages[m.Package()] = true
	}
	for _, e := range model.Enums() {
		ownedPackages[e.Package()] = true
	}
	// Identify all dependencies.
	var targetIDs []string
	for _, s := range model.Services() {
		targetIDs = append(targetIDs, s.ID())
	}
	for _, m := range model.Messages() {
		targetIDs = append(targetIDs, m.ID())
	}
	for _, e := range model.Enums() {
		targetIDs = append(targetIDs, e.ID())
	}
	allDeps, err := api.FindDependencies(model, targetIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to find dependencies: %w", err)
	}
	// Map dependencies back to Protobuf packages.
	externalPackages := map[string]bool{}
	for id := range allDeps {
		var pkg string
		if s := model.Service(id); s != nil {
			pkg = s.Package()
		} else if m := model.Message(id); m != nil {
			pkg = m.Package()
		} else if e := model.Enum(id); e != nil {
			pkg = e.Package()
		}
		if pkg != "" && !ownedPackages[pkg] {
			externalPackages[pkg] = true
		}
	}

	return externalPackages, nil
}

// resolveExternalPackages maps external Protobuf packages to Rust crates by searching
// for matching libraries in the configuration. It adds any missing dependencies
// to the library's Rust package dependencies.
func resolveExternalPackages(cfg *config.Config, lib *config.Library, externalPackages map[string]bool) *config.Config {
	if len(externalPackages) == 0 {
		return cfg
	}
	crate := lib.Rust
	if crate == nil {
		crate = &config.RustCrate{}
	}
	// Map Protobuf packages to Rust crates.
	for pkg := range externalPackages {
		if isDependencyPresent(pkg, lib, cfg) {
			continue
		}
		// Check other libraries in the config.
		for _, other := range cfg.Libraries {
			if other == lib || other.Offboarded {
				continue
			}
			// Check if either the library name or the
			// first API path corresponds to the package.
			var apiPathMatches bool
			if len(other.APIs) > 0 {
				apiPathMatches = toPackageName(other.APIs[0].Path) == pkg
			}
			libNameMatches := toPackageName(DeriveAPIPath(other.Name)) == pkg
			if apiPathMatches || libNameMatches {
				crate.PackageDependencies = append(crate.PackageDependencies, &config.RustPackageDependency{
					Name:    other.Name,
					Package: other.Name,
					Source:  pkg,
				})
				break
			}
		}
	}
	// Only update the library Rust field if there are actually new dependencies
	// to add. This avoids adding an empty Rust field when there are no
	// dependencies.
	if len(crate.PackageDependencies) > 0 {
		lib.Rust = crate
	}
	return cfg
}

func isDependencyPresent(pkg string, lib *config.Library, cfg *config.Config) bool {
	check := func(deps []*config.RustPackageDependency) bool {
		return slices.ContainsFunc(deps, func(d *config.RustPackageDependency) bool {
			return d.Source == pkg
		})
	}
	if lib.Rust != nil && check(lib.Rust.PackageDependencies) {
		return true
	}
	if cfg.Default != nil && cfg.Default.Rust != nil && check(cfg.Default.Rust.PackageDependencies) {
		return true
	}
	return false
}

// toPackageName converts an API path to a Protobuf package name.
// For example: google/cloud/secretmanager/v1 -> google.cloud.secretmanager.v1.
func toPackageName(path string) string {
	return strings.ReplaceAll(path, "/", ".")
}
