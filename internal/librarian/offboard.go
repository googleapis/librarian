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
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/ruby"
	"github.com/googleapis/librarian/internal/librarian/swift"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

var (
	errWrongLibraryCount = errors.New("must provide exactly one library name")
	errActivePreview     = errors.New("library has an active preview variant")
	errActiveRubyWrapper = errors.New("versioned Ruby library is still referenced by active wrapper")
)

func offboardCommand() *cli.Command {
	return &cli.Command{
		Name:      "offboard",
		Usage:     "offboard a decommissioned client library",
		UsageText: "librarian offboard <library>",
		Description: `offboard marks a library (or <library>-preview variant) as offboarded in
librarian.yaml and removes obsolete API, generation, and skip configuration.

In languages with explicit tombstone support (Rust and Swift), running
librarian generate after offboarding replaces the library with a minimal
tombstone package without reading upstream protos, and the next release
publishes that tombstone once. In all other languages, offboarded libraries
are skipped during generation and release.

Examples:

	librarian offboard google-cloud-beyondcorp-appconnections-v1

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

func runOffboard(ctx context.Context, cfg *config.Config, libraryName string) error {
	idx := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool {
		return lib.Name == libraryName
	})
	if idx >= 0 {
		updated, err := offboardLibrary(cfg, cfg.Libraries[idx])
		if err != nil {
			return err
		}
		cfg.Libraries[idx] = updated
		return RunTidyOnConfig(ctx, ".", cfg)
	}
	if isPreviewName(libraryName) {
		baseName := trimPreviewName(libraryName)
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
	return fmt.Errorf("%w: %q", ErrLibraryNotFound, libraryName)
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
