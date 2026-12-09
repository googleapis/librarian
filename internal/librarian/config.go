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
	"io"
	"slices"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/ruby"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

var (
	errPathRequired  = errors.New("path is required")
	errValueRequired = errors.New("value is required")
)

// configCommand returns the CLI command for reading and writing librarian configuration.
func configCommand() *cli.Command {
	return &cli.Command{
		Name:      "config",
		Usage:     "read and write librarian.yaml configuration",
		UsageText: "librarian config [get|set] [path] [value]",
		Commands: []*cli.Command{
			{
				Name:      "get",
				Usage:     "get a configuration value",
				UsageText: "librarian config get [path] [value]",
				Description: `get retrieves configuration values from librarian.yaml.

Supported cases:

  - Librarian version:
    librarian config get version

  - Library name for a given API path:
    librarian config get libraries [api-path]

  - Source repository field (e.g., commit, sha256, dir, subpath):
    librarian config get sources.[source-name].[field-name]`,
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runConfigGet(cmd.Root().Writer, cmd.Args().Get(0), cmd.Args().Get(1))
				},
			},
			{
				Name:      "set",
				Usage:     "set a configuration value",
				UsageText: "librarian config set [path] [value]",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runConfigSet(cmd.Args().Get(0), cmd.Args().Get(1))
				},
			},
		},
	}
}

func runConfigGet(w io.Writer, path, value string) error {
	if path == "" {
		return errPathRequired
	}
	cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
	if err != nil {
		return err
	}
	if path == "libraries" {
		if value == "" {
			return errValueRequired
		}
		name, err := libraryName(cfg, value)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, name)
		return err
	}
	val, err := getConfigValue(cfg, path)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, val)
	return err
}

func runConfigSet(path, value string) error {
	if path == "" {
		return errPathRequired
	}
	if value == "" {
		return errValueRequired
	}
	cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
	if err != nil {
		return err
	}
	updated, err := setConfigValue(cfg, path, value)
	if err != nil {
		return err
	}
	return yaml.Write(config.LibrarianYAML, updated)
}

// libraryName returns the name of the library in cfg that configures apiPath,
// or ErrLibraryNotFound. It only reads cfg; unlike librarian add, it does not
// derive a name for an API path that is not configured.
func libraryName(cfg *config.Config, apiPath string) (string, error) {
	library := findConfiguredLibrary(cfg, apiPath)
	if library == nil {
		return "", fmt.Errorf("%w for API: %s", ErrLibraryNotFound, apiPath)
	}
	return library.Name, nil
}

// findConfiguredLibrary returns the first library in cfg that configures
// apiPath, or nil if there is none.
func findConfiguredLibrary(cfg *config.Config, apiPath string) *config.Library {
	if cfg.Language == config.LanguageRuby {
		active := make([]*config.Library, 0, len(cfg.Libraries))
		for _, library := range cfg.Libraries {
			if !library.Offboarded {
				active = append(active, library)
			}
		}
		return ruby.FindConfiguredLibrary(active, apiPath)
	}
	for _, library := range cfg.Libraries {
		if library.Offboarded {
			continue
		}
		if slices.ContainsFunc(defaultAPIs(cfg.Language, library), func(api *config.API) bool {
			return api.Path != "" && api.Path == apiPath
		}) {
			return library
		}
	}
	// Fall back to non-embedded module API paths for Rust and Swift mixed
	// libraries, which configure APIs under modules instead of top-level apis.
	// Prefer releasable libraries over skip_release entries (such as internal
	// mock crates) that may sort earlier alphabetically.
	var fallback *config.Library
	for _, library := range cfg.Libraries {
		if library.Offboarded {
			continue
		}
		if slices.Contains(moduleAPIPaths(library), apiPath) {
			if !library.SkipRelease {
				return library
			}
			if fallback == nil {
				fallback = library
			}
		}
	}
	return fallback
}
