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
	"maps"
	"path/filepath"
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
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

var (
	errDuplicateLibraryName  = errors.New("duplicate library name")
	errDuplicateAPIPath      = errors.New("duplicate api path")
	errNoGoogleapiSourceInfo = errors.New("googleapis source not configured in librarian.yaml")
)

func tidyCommand() *cli.Command {
	return &cli.Command{
		Name:      "tidy",
		Usage:     "tidy and validate librarian.yaml",
		UsageText: "librarian tidy",
		Description: `tidy reads librarian.yaml, validates its contents, applies any
language-specific defaults and normalization, and writes the file back
with a canonical formatting.

Run tidy after editing librarian.yaml by hand, or as a quick check that
the configuration is well-formed.`,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				return err
			}
			return RunTidyOnConfig(ctx, ".", cfg)
		},
	}
}

// RunTidyOnConfig formats and validates the provided librarian configuration
// and writes it to disk, relative to the specified repository root directory.
func RunTidyOnConfig(ctx context.Context, repoDir string, cfg *config.Config) error {
	if err := validateTools(cfg); err != nil {
		return err
	}
	if err := validateLibraries(cfg); err != nil {
		return err
	}
	if err := validateSources(cfg); err != nil {
		return err
	}
	var err error
	if cfg.Libraries, err = tidyLibraries(cfg); err != nil {
		return err
	}
	if cfg, err = tidyConfig(cfg); err != nil {
		return err
	}
	return writeConfig(filepath.Join(repoDir, config.LibrarianYAML), formatConfig(cfg))
}

func tidyLibraries(cfg *config.Config) ([]*config.Library, error) {
	for i, lib := range cfg.Libraries {
		var err error
		if cfg.Libraries[i], err = tidyLibrary(cfg, lib); err != nil {
			return nil, err
		}
	}
	return cfg.Libraries, nil
}

func tidyLibrary(cfg *config.Config, lib *config.Library) (*config.Library, error) {
	if lib.Output != "" && isDerivableOutput(cfg, lib) {
		lib.Output = ""
	}
	if len(lib.Roots) == 1 && lib.Roots[0] == "googleapis" {
		lib.Roots = nil
	}
	if lib.SpecificationFormat == config.SpecProtobuf {
		lib.SpecificationFormat = ""
	}
	// Only remove derivable API paths when there's exactly one API.
	// When there are multiple APIs, preserve all of them.
	if len(lib.APIs) == 1 && canDeriveAPIPath(cfg.Language) {
		if lib.APIs[0].Path == deriveAPIPath(cfg.Language, lib.Name) {
			lib.APIs[0].Path = ""
		}
	}
	lib.APIs = slices.DeleteFunc(lib.APIs, func(ch *config.API) bool {
		return ch.Path == ""
	})
	return tidyLanguageConfig(lib, cfg)
}

func isDerivableOutput(cfg *config.Config, lib *config.Library) bool {
	var defaultOut string
	if cfg.Default != nil {
		defaultOut = cfg.Default.Output
	}
	var apiPath string
	switch {
	case len(lib.APIs) == 1:
		apiPath = lib.APIs[0].Path
	case lib.Offboarded && len(lib.APIs) == 0 && canDeriveAPIPath(cfg.Language):
		apiPath = deriveAPIPath(cfg.Language, lib.Name)
	default:
		return false
	}
	derivedOutput := defaultOutput(cfg.Language, lib.Name, apiPath, defaultOut)
	return normalizeOutputPath(lib.Output) == normalizeOutputPath(derivedOutput)
}

func validateSources(cfg *config.Config) error {
	if cfg.Sources == nil || cfg.Sources.Googleapis == nil {
		return errNoGoogleapiSourceInfo
	}
	var errs []error
	for _, target := range slices.Sorted(maps.Keys(sourceRepos)) {
		src := getSource(cfg, strings.TrimPrefix(target, "sources."))
		if src == nil {
			continue
		}
		if src.Commit != "" && src.Version != "" {
			errs = append(errs, fmt.Errorf("%w: %s", errConflictingSourceRef, target))
		}
		if src.Version != "" && sourceRepos[target].Release == nil {
			errs = append(errs, fmt.Errorf("%w: %s", errUnsupportedSourceVersion, target))
		}
	}
	return errors.Join(errs...)
}

func validateTools(cfg *config.Config) error {
	if cfg.Tools == nil {
		return nil
	}
	for _, tool := range cfg.Tools.Cargo {
		if tool.Version == "" {
			return fmt.Errorf("%w: %s", rust.ErrMissingToolVersion, tool.Name)
		}
	}
	return nil
}

func validateLibraries(cfg *config.Config) error {
	var (
		errs      []error
		nameCount = make(map[string]int)
		pathCount = make(map[string]int)
	)
	for _, lib := range cfg.Libraries {
		if lib.Name != "" {
			nameCount[lib.Name]++
		}
		for _, ch := range lib.APIs {
			if ch.Path != "" {
				pathCount[ch.Path]++
			}
		}
	}
	for name, count := range nameCount {
		if count > 1 {
			errs = append(errs, fmt.Errorf("%w: %s (appears %d times)", errDuplicateLibraryName, name, count))
		}
	}
	for path, count := range pathCount {
		// Relax unique API path validation for Ruby because wrapper libraries share
		// API paths with the versioned libraries they wrap.
		// Relax unique API path validation for Java here and validate in Java
		// language validation because some specific paths are intentionally duplicated.
		if count > 1 && cfg.Language != config.LanguageRuby && cfg.Language != config.LanguageJava {
			errs = append(errs, fmt.Errorf("%w: %s (appears %d times)", errDuplicateAPIPath, path, count))
		}
	}
	if err := validateLanguageConfig(cfg); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// languageValidators maps a language to a function that validates the language-specific
// configuration.
var languageValidators = map[string]func(*config.Config) error{
	config.LanguageDart: dart.Validate,
	config.LanguageJava: java.Validate,
	config.LanguagePhp:  php.Validate,
}

// validateLanguageConfig finds and executes the language-specific validator for a library.
func validateLanguageConfig(cfg *config.Config) error {
	if validator, ok := languageValidators[cfg.Language]; ok {
		return validator(cfg)
	}
	return nil
}

// languageTidiers maps a language to a function that tidies the language-specific
// configuration.
var languageTidiers = map[string]func(*config.Library) (*config.Library, error){
	config.LanguageJava:   java.Tidy,
	config.LanguageNodejs: nodejs.Tidy,
	config.LanguagePhp:    php.Tidy,
	config.LanguagePython: python.Tidy,
	config.LanguageRuby:   ruby.Tidy,
	config.LanguageRust:   rust.Tidy,
}

// tidyLanguageConfig finds and executes the language-specific tidier for a library.
func tidyLanguageConfig(lib *config.Library, cfg *config.Config) (*config.Library, error) {
	if cfg.Language == config.LanguageGo {
		var defOut string
		if cfg.Default != nil {
			defOut = cfg.Default.Output
		}
		return golang.Tidy(lib, defOut), nil
	}

	if tidier, ok := languageTidiers[cfg.Language]; ok {
		return tidier(lib)
	}
	return lib, nil
}

// tidyConfig removes unused sections from the configuration.
func tidyConfig(cfg *config.Config) (*config.Config, error) {
	var err error
	if cfg.Tools, err = yaml.ClearIfEmpty(cfg.Tools); err != nil {
		return nil, err
	}
	if cfg.Default, err = yaml.ClearIfEmpty(cfg.Default); err != nil {
		return nil, err
	}
	return cfg, nil
}

func formatConfig(cfg *config.Config) *config.Config {
	if cfg.Tools != nil {
		slices.SortFunc(cfg.Tools.Cargo, func(a, b *config.CargoTool) int {
			return strings.Compare(a.Name, b.Name)
		})
		slices.SortFunc(cfg.Tools.Composer, func(a, b *config.ComposerTool) int {
			return strings.Compare(a.Name, b.Name)
		})
		slices.SortFunc(cfg.Tools.PNPM, func(a, b *config.PNPMTool) int {
			return strings.Compare(a.Name, b.Name)
		})
		slices.SortFunc(cfg.Tools.Pip, func(a, b *config.PipTool) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	if cfg.Default != nil && cfg.Default.Rust != nil {
		slices.SortFunc(cfg.Default.Rust.PackageDependencies, func(a, b *config.RustPackageDependency) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	if cfg.Default != nil && cfg.Default.Swift != nil {
		slices.SortFunc(cfg.Default.Swift.Dependencies, func(a, b config.SwiftDependency) int {
			return strings.Compare(a.Name, b.Name)
		})
	}

	slices.SortFunc(cfg.Libraries, func(a, b *config.Library) int {
		return strings.Compare(a.Name, b.Name)
	})
	for _, lib := range cfg.Libraries {
		serviceconfig.SortAPIs(lib.APIs)
		if lib.Rust != nil {
			slices.SortFunc(lib.Rust.PackageDependencies, func(a, b *config.RustPackageDependency) int {
				return strings.Compare(a.Name, b.Name)
			})
		}
		if lib.Swift != nil {
			slices.SortFunc(lib.Swift.Dependencies, func(a, b config.SwiftDependency) int {
				return strings.Compare(a.Name, b.Name)
			})
		}
	}
	return cfg
}

func normalizeOutputPath(p string) string {
	if p == "" {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(p))
}
