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

package librarian

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/dart"
	"github.com/googleapis/librarian/internal/librarian/golang"
	"github.com/googleapis/librarian/internal/librarian/java"
	"github.com/googleapis/librarian/internal/librarian/nodejs"
	"github.com/googleapis/librarian/internal/librarian/php"
	"github.com/googleapis/librarian/internal/librarian/python"
	"github.com/googleapis/librarian/internal/librarian/ruby"
	"github.com/googleapis/librarian/internal/librarian/rust"
	"github.com/googleapis/librarian/internal/librarian/swift"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

var (
	errMissingLibraryOrAllFlag = errors.New("must specify library name or use --all flag")
	errBothLibraryAndAllFlag   = errors.New("cannot specify both library name and --all flag")
	errSkipGenerate            = errors.New("library has skip_generate set, remove it to generate")
	errNoPreviewVariant        = errors.New("library does not have a preview variant")
	errUnsupportedLanguage     = errors.New("language does not support generation")
)

func generateCommand() *cli.Command {
	return &cli.Command{
		Name:      "generate",
		Usage:     "generate a client library",
		UsageText: "librarian generate <library>",
		Description: `generate produces client library code from the APIs configured in
librarian.yaml.

The library name argument selects a single library to regenerate. Use the
--all flag to regenerate every library in the workspace instead. Exactly
one of <library> or --all must be provided.

Generation is delegated to the language-specific tooling configured in
librarian.yaml. Libraries marked with skip_generate are skipped.

Examples:

	librarian generate <library>   # regenerate one library
	librarian generate --all       # regenerate every library

[after-flags]
A typical librarian workflow for regenerating every library against the
latest API definitions is:

	librarian update googleapis
	librarian generate --all`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "all",
				Usage: "generate all libraries",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			all := cmd.Bool("all")
			libraryName := cmd.Args().First()
			if !all && libraryName == "" {
				return errMissingLibraryOrAllFlag
			}
			if all && libraryName != "" {
				return errBothLibraryAndAllFlag
			}
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				return err
			}
			return runGenerate(ctx, cfg, all, libraryName)
		},
	}
}

func runGenerate(ctx context.Context, cfg *config.Config, all bool, libraryName string) error {
	isPreview := isPreviewName(libraryName)
	baseName := trimPreviewName(libraryName)

	// Prepare the libraries to generate by skipping as specified and applying
	// defaults.
	var libraries []*config.Library
	for _, lib := range cfg.Libraries {
		if !all && isPreview && lib.Name == baseName && lib.Preview == nil {
			return fmt.Errorf("%w: %q", errNoPreviewVariant, baseName)
		}
		if !shouldGenerate(cfg.Language, lib, all, libraryName) {
			continue
		}
		prepared, err := applyDefaults(cfg.Language, lib, cfg.Default)
		if err != nil {
			return err
		}
		if !all && isPreview {
			prepared = resolvePreview(prepared, cfg.Language)
			if prepared.Offboarded {
				prepared.APIs = nil
				prepared.Keep = nil
			}
		} else if all && lib.Preview != nil && !lib.Preview.SkipGenerate && (supportsTombstone(cfg.Language) || !lib.Preview.Offboarded) {
			// Generate both stable and preview libraries by first appending the
			// resolved library config for the preview variant.
			preview := resolvePreview(prepared, cfg.Language)
			if preview.Offboarded {
				preview.APIs = nil
				preview.Keep = nil
			}
			libraries = append(libraries, preview)
		}
		libraries = append(libraries, prepared)
	}
	if len(libraries) == 0 {
		if all {
			if !supportsTombstone(cfg.Language) && len(cfg.Libraries) > 0 && !slices.ContainsFunc(cfg.Libraries, func(lib *config.Library) bool {
				return lib.SkipGenerate || !lib.Offboarded
			}) {
				slog.Info("skipping all libraries: all libraries are offboarded")
				return nil
			}
			return errors.New("no libraries to generate: all libraries have skip_generate set")
		}
		for _, lib := range cfg.Libraries {
			if lib.Name != baseName {
				continue
			}
			if isPreview && lib.Preview != nil && lib.Preview.SkipGenerate {
				return fmt.Errorf("%w: %q", errSkipGenerate, libraryName)
			}
			if !isPreview && lib.SkipGenerate {
				return fmt.Errorf("%w: %q", errSkipGenerate, libraryName)
			}
			slog.Info("skipping offboarded library", "library", libraryName)
			return nil
		}
		return fmt.Errorf("%w: %q", ErrLibraryNotFound, libraryName)
	}

	srcs, err := loadGenerateSources(ctx, cfg, libraries)
	if err != nil {
		return err
	}
	if err := cleanLibraries(cfg.Language, libraries); err != nil {
		return err
	}
	return generateLibraries(ctx, cfg, libraries, srcs)
}

func loadGenerateSources(ctx context.Context, cfg *config.Config, libraries []*config.Library) (*sources.Sources, error) {
	if slices.ContainsFunc(libraries, func(lib *config.Library) bool {
		return !lib.Offboarded
	}) {
		return LoadSources(ctx, cfg.Sources)
	}
	srcs := &sources.Sources{}
	if !needsDocIndexGoogleapis(cfg) {
		return srcs, nil
	}
	if cfg.Sources == nil || cfg.Sources.Googleapis == nil {
		return nil, ErrMissingGoogleapisSource
	}
	dir, err := fetchSource(ctx, cfg.Sources.Googleapis, googleapisRepo)
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, ErrMissingGoogleapisSource
	}
	srcs.Googleapis = dir
	return srcs, nil
}

func needsDocIndexGoogleapis(cfg *config.Config) bool {
	if !supportsTombstone(cfg.Language) || cfg.Default == nil || cfg.Default.Output == "" {
		return false
	}
	return slices.ContainsFunc(cfg.Libraries, func(lib *config.Library) bool {
		return !lib.Offboarded && !lib.SkipRelease
	})
}

// supportsTombstone reports whether language has explicit offboarding support
// that generates and releases a tombstone version of offboarded libraries.
func supportsTombstone(language string) bool {
	return language == config.LanguageRust || language == config.LanguageSwift
}

// cleanLibraries iterates over all the given libraries sequentially,
// delegating to language-specific code to clean each library.
func cleanLibraries(language string, libraries []*config.Library) error {
	var err error
	for _, library := range libraries {
		switch language {
		case config.LanguageDart:
			keep, keepErr := dart.Keep(library)
			if keepErr != nil {
				return fmt.Errorf("generating keep list: %w", keepErr)
			}
			err = checkAndClean(library.Output, keep)
		case config.LanguageFake:
			err = fakeClean(library)
		case config.LanguageGo:
			err = golang.Clean(library)
		case config.LanguageJava:
			err = java.Clean(library)
		case config.LanguageNodejs:
			err = nodejs.Clean(library)
		case config.LanguagePhp:
			err = php.Clean(library)
		case config.LanguagePython:
			err = python.Clean(library)
		case config.LanguageRuby:
			err = ruby.Clean(library)
		case config.LanguageRust:
			keep, keepErr := rust.Keep(library)
			if keepErr != nil {
				return fmt.Errorf("generating keep list: %w", keepErr)
			}
			err = checkAndClean(library.Output, keep)
		case config.LanguageSwift:
			err = checkAndClean(library.Output, library.Keep)
		default:
			err = fmt.Errorf("language %q does not support cleaning", language)
		}
		if err != nil {
			return fmt.Errorf("clean library %q (%s): %w", library.Name, language, err)
		}
	}
	return nil
}

// generateLibraries generates and formats all the given libraries,
// delegating to language-specific code. Each language chooses its own
// concurrency strategy for these two steps.
func generateLibraries(ctx context.Context, cfg *config.Config, libraries []*config.Library, src *sources.Sources) error {
	switch cfg.Language {
	case config.LanguageDart:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := dart.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				if err := dart.Format(gctx, library); err != nil {
					return fmt.Errorf("format library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		return g.Wait()
	case config.LanguageFake:
		for _, library := range libraries {
			if err := fakeGenerate(library); err != nil {
				return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
			}
			if err := fakeFormat(library); err != nil {
				return fmt.Errorf("format library %q (%s): %w", library.Name, cfg.Language, err)
			}
		}
		return fakePostGenerate()
	case config.LanguageGo:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := golang.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return err
		}
		g, gctx = errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := golang.Format(gctx, library); err != nil {
					return fmt.Errorf("format library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		return g.Wait()
	case config.LanguageJava:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := java.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return err
		}
		if err := java.Format(ctx, libraries...); err != nil {
			return fmt.Errorf("format java libraries (%s): %w", cfg.Language, err)
		}
		return java.PostGenerate(ctx, ".", cfg)
	case config.LanguageNodejs:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := nodejs.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		return g.Wait()
	case config.LanguagePhp:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := php.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				if err := php.Format(gctx, library); err != nil {
					return fmt.Errorf("format library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		return g.Wait()
	case config.LanguagePython:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				// TODO(https://github.com/googleapis/librarian/issues/3730):
				// separate generation and formatting for Python.
				if err := python.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		return g.Wait()
	case config.LanguageRuby:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := ruby.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return err
		}
		if err := ruby.Format(ctx, cfg.Tools, libraries...); err != nil {
			return fmt.Errorf("format ruby libraries (%s): %w", cfg.Language, err)
		}
		return nil
	case config.LanguageRust:
		// Run the generation in parallel.
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := rust.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return err
		}
		if err := rust.Format(ctx, libraries...); err != nil {
			return fmt.Errorf("format rust libraries (%s): %w", cfg.Language, err)
		}
		if err := writeDocIndex(cfg, src.Googleapis); err != nil {
			return err
		}
		return rust.UpdateWorkspace(ctx)
	case config.LanguageSwift:
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(runtime.GOMAXPROCS(0))
		for _, library := range libraries {
			g.Go(func() error {
				if err := swift.Generate(gctx, cfg, library, src); err != nil {
					return fmt.Errorf("generate library %q (%s): %w", library.Name, cfg.Language, err)
				}
				if err := swift.Format(gctx, library); err != nil {
					return fmt.Errorf("format library %q (%s): %w", library.Name, cfg.Language, err)
				}
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return err
		}
		return writeDocIndex(cfg, src.Googleapis)
	default:
		return fmt.Errorf("%w: %q", errUnsupportedLanguage, cfg.Language)
	}
}

func defaultOutput(language string, name, api, defaultOut string) string {
	switch language {
	case config.LanguageDart:
		return dart.DefaultOutput(name, defaultOut)
	case config.LanguageGo:
		return golang.DefaultOutput(name, defaultOut)
	case config.LanguageJava:
		return java.DefaultOutput(name, defaultOut)
	case config.LanguageNodejs:
		return nodejs.DefaultOutput(name, defaultOut)
	case config.LanguagePhp:
		return php.DefaultOutput(name, defaultOut)
	case config.LanguagePython:
		return python.DefaultOutput(name, defaultOut)
	case config.LanguageRuby:
		return ruby.DefaultOutput(name, defaultOut)
	case config.LanguageRust:
		return rust.DefaultOutput(api, defaultOut)
	case config.LanguageSwift:
		return swift.DefaultOutput(api, defaultOut)
	default:
		return defaultOut
	}
}

func deriveAPIPath(language string, name string) string {
	switch language {
	case config.LanguageDart:
		return dart.DeriveAPIPath(name)
	case config.LanguageRust:
		return rust.DeriveAPIPath(name)
	default:
		return strings.ReplaceAll(name, "-", "/")
	}
}

func shouldGenerate(language string, lib *config.Library, all bool, libraryName string) bool {
	isPreview := isPreviewName(libraryName)
	if !all && lib.Name != trimPreviewName(libraryName) {
		return false
	}
	if isPreview {
		if lib.Preview != nil && lib.Preview.SkipGenerate {
			return false
		}
		if !supportsTombstone(language) && (lib.Offboarded || (lib.Preview != nil && lib.Preview.Offboarded)) {
			return false
		}
		return true
	}
	if lib.SkipGenerate {
		return false
	}
	if !supportsTombstone(language) && lib.Offboarded {
		return false
	}
	return true
}

func isPreviewName(libraryName string) bool {
	return strings.HasSuffix(libraryName, "-preview")
}

func trimPreviewName(libraryName string) string {
	return strings.TrimSuffix(libraryName, "-preview")
}
