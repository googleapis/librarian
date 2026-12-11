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

package librarian

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/nodejs"
	"github.com/googleapis/librarian/internal/librarian/python"
	"github.com/googleapis/librarian/internal/librarian/ruby"
	"github.com/googleapis/librarian/internal/librarian/swift"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

var (
	errWrongLibraryCount = errors.New("must provide exactly one library name or API path")
	errActivePreview     = errors.New("library has an active preview variant")
	errActiveRubyWrapper = errors.New("versioned Ruby library is still referenced by active wrapper")
	errMixedLibraryAPI   = errors.New("cannot offboard individual API from a mixed library")
)

func offboardCommand() *cli.Command {
	return &cli.Command{
		Name:      "offboard",
		Usage:     "offboard a decommissioned client library or API version",
		UsageText: "librarian offboard <library | api>",
		Description: `offboard decommissions an entire client library or removes a single
decommissioned API version from an existing library in librarian.yaml.

When given a library name (or <library>-preview), offboard marks that
library (or its preview variant) with offboarded: true and removes obsolete
API, generation, and skip configuration.

In languages with explicit tombstone support (Rust and Swift), running
librarian generate after offboarding replaces the library with a minimal
tombstone package without reading upstream protos, and the next release
publishes that tombstone once. In all other languages, offboarded libraries
are skipped during generation and release.

When given an API path (containing "/", or prefixed with "preview/"),
offboard removes that API path from any matching library (and its preview
variant). For libraries with other remaining APIs, only that API entry and
its per-API language settings (such as Python opt_args_by_api,
proto_only_apis, and Python or Node.js default_version) are updated. When
the removed API is the library's only configured API, the entire library is
marked offboarded: true.

Examples:

	librarian offboard google-cloud-beyondcorp-appconnections-v1
	librarian offboard google/shopping/merchant/accounts/v1beta
	librarian offboard preview/google/cloud/secretmanager/v1beta

A typical librarian workflow for offboarding a decommissioned library is:

	librarian offboard <library>   # mark library as offboarded in librarian.yaml
	librarian generate --all       # generate tombstone (Rust/Swift) or skip`,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args().Slice()
			if len(args) != 1 {
				return errWrongLibraryCount
			}
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				return err
			}
			return runOffboard(ctx, cfg, args[0])
		},
	}
}

func runOffboard(ctx context.Context, cfg *config.Config, target string) error {
	idx := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool {
		return lib.Name == target
	})
	if idx >= 0 {
		updated, err := offboardLibrary(cfg, cfg.Libraries[idx])
		if err != nil {
			return err
		}
		cfg.Libraries[idx] = updated
		return RunTidyOnConfig(ctx, ".", cfg)
	}
	if isPreviewName(target) {
		baseName := trimPreviewName(target)
		idx = slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool {
			return lib.Name == baseName
		})
		if idx >= 0 {
			if cfg.Libraries[idx].Preview == nil {
				return fmt.Errorf("%w: %q", errNoPreviewVariant, baseName)
			}
			cfg.Libraries[idx].Preview = offboardPreviewLibrary(cfg, cfg.Libraries[idx], cfg.Libraries[idx].Preview)
			return RunTidyOnConfig(ctx, ".", cfg)
		}
	}
	if !strings.Contains(target, "/") {
		return fmt.Errorf("%w: %q", ErrLibraryNotFound, target)
	}
	if err := offboardAPI(cfg, target); err != nil {
		return err
	}
	return RunTidyOnConfig(ctx, ".", cfg)
}

func offboardAPI(cfg *config.Config, target string) error {
	if stablePath, isPreview := strings.CutPrefix(target, "preview/"); isPreview {
		return offboardPreviewAPI(cfg, target, stablePath)
	}
	if cfg.Language == config.LanguageRuby {
		return offboardRubyAPI(cfg, target)
	}
	matched := false
	for i, lib := range cfg.Libraries {
		if lib.Offboarded {
			continue
		}
		if hasConfiguredAPI(cfg.Language, lib, target) {
			if lib.Preview != nil && !lib.Preview.Offboarded && hasExplicitAPI(lib.Preview, target) {
				if err := removePreviewAPI(cfg, lib, target); err != nil {
					return err
				}
			}
			updated, err := removeLibraryAPI(cfg, lib, target)
			if err != nil {
				return err
			}
			cfg.Libraries[i] = updated
			matched = true
			continue
		}
		if lib.Preview != nil && !lib.Preview.Offboarded && hasExplicitAPI(lib.Preview, target) {
			if err := removePreviewAPI(cfg, lib, target); err != nil {
				return err
			}
			matched = true
		}
	}
	if matched {
		return nil
	}
	for _, lib := range cfg.Libraries {
		if lib.Offboarded {
			continue
		}
		if slices.Contains(moduleAPIPaths(lib), target) {
			return fmt.Errorf("%w: %s (in library %q)", errMixedLibraryAPI, target, lib.Name)
		}
	}
	return fmt.Errorf("%w for API: %s", ErrLibraryNotFound, target)
}

func offboardPreviewAPI(cfg *config.Config, target, stablePath string) error {
	if stablePath == "" {
		return fmt.Errorf("%w for API: %s", ErrLibraryNotFound, target)
	}
	matched := false
	for _, lib := range cfg.Libraries {
		if lib.Offboarded || lib.Preview == nil || lib.Preview.Offboarded {
			continue
		}
		if hasExplicitAPI(lib.Preview, stablePath) {
			if err := removePreviewAPI(cfg, lib, stablePath); err != nil {
				return err
			}
			matched = true
		}
	}
	if !matched {
		return fmt.Errorf("%w for API: %s", ErrLibraryNotFound, target)
	}
	return nil
}

func offboardRubyAPI(cfg *config.Config, apiPath string) error {
	matched := ruby.FindConfiguredLibrary(cfg.Libraries, apiPath)
	if matched == nil {
		return fmt.Errorf("%w for API: %s", ErrLibraryNotFound, apiPath)
	}
	idx := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool {
		return lib == matched
	})
	if serviceconfig.ExtractVersion(apiPath) != "" {
		updated, err := removeLibraryAPI(cfg, matched, apiPath)
		if err != nil {
			return err
		}
		cfg.Libraries[idx] = updated
		return nil
	}
	remaining := make([]*config.API, 0, len(matched.APIs))
	for _, api := range matched.APIs {
		if api.Path == "" || path.Dir(api.Path) != apiPath {
			remaining = append(remaining, api)
		}
	}
	if len(remaining) == 0 {
		updated, err := offboardLibrary(cfg, matched)
		if err != nil {
			return err
		}
		cfg.Libraries[idx] = updated
		return nil
	}
	matched.APIs = remaining
	return nil
}

func hasConfiguredAPI(language string, lib *config.Library, apiPath string) bool {
	return slices.ContainsFunc(defaultAPIs(language, lib), func(api *config.API) bool {
		return api.Path != "" && api.Path == apiPath
	})
}

func hasExplicitAPI(lib *config.Library, apiPath string) bool {
	return slices.ContainsFunc(lib.APIs, func(api *config.API) bool {
		return api.Path == apiPath
	})
}

func removeLibraryAPI(cfg *config.Config, lib *config.Library, apiPath string) (*config.Library, error) {
	remaining := filterOutAPI(cfg.Language, lib, apiPath)
	if len(remaining) == 0 {
		return offboardLibrary(cfg, lib)
	}
	lib.APIs = remaining
	return cleanupRemovedAPI(cfg.Language, lib, apiPath)
}

func removePreviewAPI(cfg *config.Config, lib *config.Library, apiPath string) error {
	remaining := make([]*config.API, 0, len(lib.Preview.APIs))
	for _, api := range lib.Preview.APIs {
		if api.Path != apiPath {
			remaining = append(remaining, api)
		}
	}
	if len(remaining) == 0 {
		lib.Preview = offboardPreviewLibrary(cfg, lib, lib.Preview)
		return nil
	}
	lib.Preview.APIs = remaining
	updated, err := cleanupRemovedAPI(cfg.Language, lib.Preview, apiPath)
	if err != nil {
		return err
	}
	lib.Preview = updated
	return nil
}

func filterOutAPI(language string, lib *config.Library, apiPath string) []*config.API {
	remaining := make([]*config.API, 0, len(lib.APIs))
	for _, api := range lib.APIs {
		resolved := api.Path
		if resolved == "" && canDeriveAPIPath(language) {
			resolved = deriveAPIPath(language, lib.Name)
		}
		if resolved != apiPath {
			remaining = append(remaining, api)
		}
	}
	return remaining
}

func cleanupRemovedAPI(language string, lib *config.Library, apiPath string) (*config.Library, error) {
	switch language {
	case config.LanguagePython:
		return python.OffboardAPI(lib, apiPath)
	case config.LanguageNodejs:
		return nodejs.OffboardAPI(lib, apiPath), nil
	}
	return lib, nil
}

// offboardLibrary returns the minimal offboarded configuration for lib.
func offboardLibrary(cfg *config.Config, lib *config.Library) (*config.Library, error) {
	if lib.Preview != nil && !lib.Preview.Offboarded {
		return nil, fmt.Errorf("%w: offboard %s-preview first", errActivePreview, lib.Name)
	}
	if cfg.Language == config.LanguageRuby {
		if wrappers := ruby.ActiveWrappers(cfg.Libraries, lib); len(wrappers) > 0 {
			return nil, fmt.Errorf("%w: %s (referenced by %s)", errActiveRubyWrapper, lib.Name, strings.Join(wrappers, ", "))
		}
	}
	offboarded := &config.Library{
		Name:          lib.Name,
		Version:       lib.Version,
		CopyrightYear: lib.CopyrightYear,
		TitleOverride: lib.TitleOverride,
		Offboarded:    true,
	}
	if lib.Preview != nil {
		offboarded.Preview = offboardPreviewLibrary(cfg, lib, lib.Preview)
	}
	if !supportsTombstone(cfg.Language) {
		return offboarded, nil
	}
	resolved := libraryOutput(cfg.Language, lib, cfg.Default)
	if cfg.Language == config.LanguageSwift {
		resolved = swift.PackageDirectory(resolved)
		offboarded.Swift = swift.Offboard(lib)
	}
	var defaultOut string
	if cfg.Default != nil {
		defaultOut = cfg.Default.Output
	}
	derived := defaultOutput(cfg.Language, lib.Name, deriveAPIPath(cfg.Language, lib.Name), defaultOut)
	if normalized := normalizeOutputPath(resolved); normalized != "" && normalized != normalizeOutputPath(derived) {
		offboarded.Output = normalized
	}
	return offboarded, nil
}

func offboardPreviewLibrary(cfg *config.Config, lib, p *config.Library) *config.Library {
	offboarded := &config.Library{
		Name:          p.Name,
		Version:       p.Version,
		CopyrightYear: p.CopyrightYear,
		TitleOverride: p.TitleOverride,
		Offboarded:    true,
	}
	if !supportsTombstone(cfg.Language) {
		return offboarded
	}
	out := p.Output
	if cfg.Language == config.LanguageSwift {
		out = swift.PackageDirectory(out)
		swiftLib := *p
		if swiftLib.Name == "" && lib != nil {
			swiftLib.Name = lib.Name
		}
		offboarded.Swift = swift.Offboard(&swiftLib)
	}
	offboarded.Output = normalizeOutputPath(out)
	return offboarded
}
