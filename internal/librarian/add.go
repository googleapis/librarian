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
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/librarian/cpp"
	"github.com/googleapis/librarian/internal/librarian/dart"
	"github.com/googleapis/librarian/internal/librarian/golang"
	"github.com/googleapis/librarian/internal/librarian/java"
	"github.com/googleapis/librarian/internal/librarian/nodejs"
	"github.com/googleapis/librarian/internal/librarian/php"
	"github.com/googleapis/librarian/internal/librarian/python"
	"github.com/googleapis/librarian/internal/librarian/ruby"
	"github.com/googleapis/librarian/internal/librarian/rust"
	"github.com/googleapis/librarian/internal/librarian/swift"
	"github.com/googleapis/librarian/internal/semver"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

var (
	errAPIAlreadyExists       = errors.New("api already exists in library")
	errAPINotFound            = errors.New("api path not found in googleapis source")
	errLibraryAlreadyExists   = errors.New("library already exists in config")
	errPreviewAlreadyExists   = errors.New("preview library config already exists")
	errPreviewRequiresLibrary = errors.New("only APIs with an existing Library can have a Preview")
	errWrongAPICount          = errors.New("must provide exactly one API path")
)

func addCommand() *cli.Command {
	return &cli.Command{
		Name:      "add",
		Usage:     "add a new client library",
		UsageText: "librarian add <api>",
		Description: `add registers a single API in librarian.yaml.

The <api> is a path within the configured googleapis source, such as
"google/cloud/secretmanager/v1". The library name and other defaults are
derived from the first API path using language-specific rules.

For Ruby, the library name is the gem name. A versioned API path, such as
"google/cloud/secretmanager/v1", gets its own library. Its name reuses the base
gem name of an existing version of the same service, or is otherwise derived
from the ruby_package option in the API's protos. An unversioned path, such as
"google/cloud/secretmanager", adds the wrapper library for an existing versioned
library.

If the API path should naturally be included in an existing library, and if the
language supports doing so, that library is modified. Otherwise, a new library
is created.

While release-please is responsible for library releases, the relevant
release-please configuration will be updated as necessary to onboard any new
library.

To add a preview client of an existing library, prefix the API path with
"preview/".

Examples:

	librarian add google/cloud/secretmanager/v1
	librarian add preview/google/cloud/secretmanager/v1beta

A typical librarian workflow for adding a new client library is:

	librarian add <api>            # onboard a new API into librarian.yaml
	librarian generate <library>   # generate the client library`,
		Action: func(ctx context.Context, c *cli.Command) error {
			apis := c.Args().Slice()
			if len(apis) != 1 {
				return errWrongAPICount
			}
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				return err
			}
			return runAdd(ctx, cfg, apis[0])
		},
	}
}

func runAdd(ctx context.Context, cfg *config.Config, api string) error {
	googleapisDir, err := fetchSource(ctx, cfg.Sources.Googleapis, googleapisRepo)
	if err != nil {
		return err
	}
	if err := validateAPIPathExistence(googleapisDir, api); err != nil {
		return err
	}
	name, cfg, err := addLibrary(cfg, googleapisDir, api)
	if err != nil {
		return err
	}
	cfg, err = resolveDependencies(ctx, cfg, name)
	if err != nil {
		return err
	}
	if cfg.Language == config.LanguageGo ||
		cfg.Language == config.LanguageNodejs ||
		cfg.Language == config.LanguagePython ||
		cfg.Language == config.LanguageRuby {
		if hasReleasePleaseConfigs(".", cfg) {
			if err := syncToReleasePlease(".", cfg, name); err != nil {
				return err
			}
		}
	}
	return RunTidyOnConfig(ctx, ".", cfg)
}

// validateAPIPathExistence verifies that the given API path exists as a directory
// in the googleapis source directory.
func validateAPIPathExistence(googleapisDir, api string) error {
	if api == "" {
		return fmt.Errorf("%w: %s", errAPINotFound, api)
	}
	fullPath := filepath.Join(googleapisDir, api)
	// Ensure the path does not escape the source root and is not the root itself.
	rel, err := filepath.Rel(googleapisDir, fullPath)
	if err != nil || strings.HasPrefix(rel, "..") || rel == "." {
		return fmt.Errorf("%w: %s", errAPINotFound, api)
	}
	stat, err := os.Stat(fullPath)
	if err != nil || !stat.IsDir() {
		return fmt.Errorf("%w: %s", errAPINotFound, api)
	}
	return nil
}

func resolveDependencies(ctx context.Context, cfg *config.Config, name string) (*config.Config, error) {
	switch cfg.Language {
	case config.LanguageJava:
		lib, sources, err := setupResolve(ctx, cfg, name)
		if err != nil {
			return nil, err
		}
		return java.ResolveMixinDependencies(cfg, lib, sources)
	case config.LanguagePhp:
		lib, sources, err := setupResolve(ctx, cfg, name)
		if err != nil {
			return nil, err
		}
		return php.ResolveMixinDependencies(cfg, lib, sources)
	case config.LanguageRust:
		lib, sources, err := setupResolve(ctx, cfg, name)
		if err != nil {
			return nil, err
		}
		return rust.ResolveDependencies(ctx, cfg, lib, sources)
	default:
		return cfg, nil
	}
}

func setupResolve(ctx context.Context, cfg *config.Config, name string) (*config.Library, *sources.Sources, error) {
	lib, err := FindLibrary(cfg, name)
	if err != nil {
		return nil, nil, err
	}
	sources, err := LoadSources(ctx, cfg.Sources)
	if err != nil {
		return nil, nil, err
	}
	return lib, sources, nil
}

// deriveLibraryName derives a library name from an API path.
// The derivation is language-specific.
func deriveLibraryName(cfg *config.Config, googleapisDir, api string) (string, error) {
	switch cfg.Language {
	case config.LanguageCpp:
		return cpp.DefaultLibraryName(googleapisDir, api)
	case config.LanguageDart:
		return dart.DefaultLibraryName(api), nil
	case config.LanguageFake:
		return fakeDefaultLibraryName(api), nil
	case config.LanguageGo:
		return golang.DefaultLibraryName(googleapisDir, api)
	case config.LanguageJava:
		return java.DefaultLibraryName(api), nil
	case config.LanguageNodejs:
		return nodejs.DefaultLibraryName(api), nil
	case config.LanguagePython:
		return python.DefaultLibraryName(api), nil
	case config.LanguageRust:
		return rust.DefaultLibraryName(api), nil
	case config.LanguageSwift:
		return swift.DefaultLibraryName(api), nil
	case config.LanguagePhp:
		return php.DefaultLibraryName(api), nil
	case config.LanguageRuby:
		// Ruby also uses the existing libraries, to reuse an existing service's gem name.
		return ruby.DefaultLibraryName(cfg.Libraries, googleapisDir, api)
	default:
		return strings.ReplaceAll(api, "/", "-"), nil
	}
}

// addLibrary adds a new library to the config based on the provided API.
// It returns the name of the new or updated library, the updated config, and an
// error if the API cannot be added (e.g. because it already exists, or the new
// API is a preview and there is no corresponding stable library).
func addLibrary(cfg *config.Config, googleapisDir, apiPath string) (string, *config.Config, error) {
	stablePath, isPreview := strings.CutPrefix(apiPath, "preview/")
	api := &config.API{Path: stablePath}
	existingLib, err := findExistingLibraryForAPI(cfg, googleapisDir, stablePath)
	if err != nil {
		return "", nil, err
	}
	if isPreview {
		if existingLib == nil {
			return "", nil, fmt.Errorf("%w: API path %s", errPreviewRequiresLibrary, apiPath)
		}
		return addPreviewLibrary(cfg, existingLib, api, googleapisDir)
	}
	if existingLib != nil {
		return updateExistingLibrary(cfg, existingLib, api, googleapisDir)
	}
	return addNewLibrary(cfg, api, googleapisDir)
}

// findExistingLibraryForAPI determines if an existing library in cfg is
// the natural library to contain apiPath, and returns it if so. If no existing
// library is found, nil is returned. In most languages this check is performed
// by checking if any library already lists apiPath in its APIs, or otherwise
// deriving the library name from the API path and seeing if that library
// already exists. In Python and Node.js the mapping from API path to library
// name isn't always as simple for historical reasons.
func findExistingLibraryForAPI(cfg *config.Config, googleapisDir, apiPath string) (*config.Library, error) {
	switch cfg.Language {
	case config.LanguageCpp:
		return cpp.FindExistingLibrary(cfg.Libraries, googleapisDir, apiPath)
	case config.LanguageNodejs:
		return nodejs.FindExistingLibraryForNewAPI(cfg.Libraries, apiPath), nil
	case config.LanguagePython:
		return python.FindExistingLibraryForNewAPI(cfg.Libraries, apiPath), nil
	default:
		for _, library := range cfg.Libraries {
			if slices.ContainsFunc(library.APIs, func(api *config.API) bool { return api.Path == apiPath }) {
				return library, nil
			}
		}
		name, err := deriveLibraryName(cfg, googleapisDir, apiPath)
		if err != nil {
			return nil, err
		}
		// Not using FindLibrary as the error handling becomes awkward.
		for _, library := range cfg.Libraries {
			if library.Name == name {
				return library, nil
			}
		}
		return nil, nil
	}
}

func defaultOutputForConfig(cfg *config.Config) string {
	if cfg == nil || cfg.Default == nil {
		return ""
	}
	return cfg.Default.Output
}

// addPreviewLibrary adds a new preview library to the config.
func addPreviewLibrary(cfg *config.Config, lib *config.Library, api *config.API, googleapisDir string) (string, *config.Config, error) {
	if lib.Preview != nil {
		return "", nil, fmt.Errorf("%w: %s", errPreviewAlreadyExists, lib.Name)
	}
	// Derive an initial version for the preview client, starting from the
	// containing stable client's version as if it were a preview, then
	// determining the actual preview version relative from the current stable
	// version. For example, if the stable was 1.0.0, the initial preview would
	// be 1.1.0-preview.1.
	v, err := semver.DeriveNextPreview(lib.Version+"-preview.1", lib.Version, languageVersioningOptions[cfg.Language])
	if err != nil {
		return "", nil, err
	}
	lib.Preview = &config.Library{
		Version: v,
		APIs:    []*config.API{api},
	}
	if cfg.Language == config.LanguageCpp {
		seed := &config.Library{
			Name:          lib.Name,
			Output:        lib.Output,
			CopyrightYear: lib.CopyrightYear,
			APIs:          []*config.API{api},
		}
		populated, err := cpp.Add(seed, googleapisDir, defaultOutputForConfig(cfg))
		if err != nil {
			return "", nil, err
		}
		lib.Preview.Cpp = populated.Cpp
	}
	return lib.Name, cfg, nil
}

// addNewLibrary adds a new library to the config.
func addNewLibrary(cfg *config.Config, api *config.API, googleapisDir string) (string, *config.Config, error) {
	name, err := deriveLibraryName(cfg, googleapisDir, api.Path)
	if err != nil {
		return "", nil, err
	}
	lib := &config.Library{
		Name:          name,
		CopyrightYear: strconv.Itoa(time.Now().Year()),
		APIs:          []*config.API{api},
	}
	switch cfg.Language {
	case config.LanguageCpp:
		var err error
		lib, err = cpp.Add(lib, googleapisDir, defaultOutputForConfig(cfg))
		if err != nil {
			return "", nil, err
		}
	case config.LanguageGo:
		var err error
		lib, err = golang.Add(lib, googleapisDir)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageJava:
		var err error
		lib, err = java.Add(cfg, lib, nil)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageNodejs:
		lib = nodejs.Add(cfg, lib)
	case config.LanguagePython:
		var err error
		lib, err = python.Add(cfg, lib)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageRust:
		lib = rust.Add(lib)
	case config.LanguageSwift:
		lib = swift.Add(lib, cfg)
	case config.LanguagePhp:
		var err error
		lib, err = php.Add(lib, googleapisDir)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageRuby:
		var err error
		lib, err = ruby.Add(cfg, lib)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageFake:
		lib = fakeAdd(lib, defaultVersion)
	}
	cfg.Libraries = append(cfg.Libraries, lib)
	sort.Slice(cfg.Libraries, func(i, j int) bool {
		return cfg.Libraries[i].Name < cfg.Libraries[j].Name
	})
	return name, cfg, nil
}

func updateExistingLibrary(cfg *config.Config, existingLib *config.Library, api *config.API, googleapisDir string) (string, *config.Config, error) {
	if cfg.Language != config.LanguageCpp && slices.ContainsFunc(existingLib.APIs, func(a *config.API) bool { return api.Path == a.Path }) {
		return "", nil, fmt.Errorf("%w: %s in library %s", errAPIAlreadyExists, api.Path, existingLib.Name)
	}
	switch cfg.Language {
	case config.LanguageCpp:
		hadAPI := cpp.HasAPI(existingLib, api.Path)
		hadListed := slices.ContainsFunc(existingLib.APIs, func(a *config.API) bool { return api.Path == a.Path })
		beforeServices := 0
		if existingLib.Cpp != nil {
			beforeServices = len(existingLib.Cpp.Services)
		}
		if !hadListed {
			existingLib.APIs = append(existingLib.APIs, api)
		}
		var err error
		existingLib, err = cpp.Add(existingLib, googleapisDir, defaultOutputForConfig(cfg))
		if err != nil {
			return "", nil, err
		}
		if hadAPI && (existingLib.Cpp == nil || len(existingLib.Cpp.Services) == beforeServices) {
			return "", nil, fmt.Errorf("%w: %s in library %s", errAPIAlreadyExists, api.Path, existingLib.Name)
		}
	case config.LanguagePython:
		if err := python.UpdateExistingLibrary(existingLib, api); err != nil {
			return "", nil, err
		}
	case config.LanguageGo:
		existingLib.APIs = append(existingLib.APIs, api)
		var err error
		existingLib, err = golang.Add(existingLib, googleapisDir)
		if err != nil {
			return "", nil, err
		}
	case config.LanguageNodejs:
		existingLib.APIs = append(existingLib.APIs, api)
	case config.LanguageJava:
		existingLib.APIs = append(existingLib.APIs, api)
		var err error
		existingLib, err = java.Add(cfg, existingLib, api)
		if err != nil {
			return "", nil, err
		}
	case config.LanguagePhp:
		existingLib.APIs = append(existingLib.APIs, api)
		var err error
		existingLib, err = php.Add(existingLib, googleapisDir)
		if err != nil {
			return "", nil, err
		}
	default:
		return "", nil, fmt.Errorf("%w: %s", errLibraryAlreadyExists, existingLib.Name)
	}
	return existingLib.Name, cfg, nil
}
