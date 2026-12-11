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
	"path/filepath"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/git"
	"github.com/googleapis/librarian/internal/librarian/dart"
	"github.com/googleapis/librarian/internal/librarian/golang"
	"github.com/googleapis/librarian/internal/librarian/python"
	"github.com/googleapis/librarian/internal/librarian/rust"
	"github.com/googleapis/librarian/internal/librarian/swift"
	"github.com/googleapis/librarian/internal/semver"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/urfave/cli/v3"
)

const (
	defaultVersion = "0.1.0"
)

var (
	errBothVersionAndAllFlag = errors.New("cannot specify both --version and --all")
	errReleaseCommitNotFound = errors.New("no release commit found")
	// languageVersioningOptions contains language-specific SemVer versioning
	// options. Over time, languages should align on versioning semantics and
	// this should be removed. If a language does not have specific needs, a
	// default [semver.DeriveNextOptions] is returned for default semantics.
	languageVersioningOptions = map[string]semver.DeriveNextOptions{
		config.LanguageRust: {
			BumpVersionCore:       true,
			DowngradePreGAChanges: true,
		},
		config.LanguageSwift: {
			BumpVersionCore: true,
		},
	}
	// IgnoredChanges defines the list of the files that are
	// to be ignored as changes during the bump and publish commands.
	// It is norm that a repository does not have all the files listed here.
	IgnoredChanges = []string{
		".repo-metadata.json",
		"docs/README.rst",
	}
)

func bumpCommand() *cli.Command {
	return &cli.Command{
		Name:      "bump",
		Hidden:    true,
		Usage:     "bump version numbers and prepare release artifacts",
		UsageText: "librarian bump <library>",
		Description: `bump updates version numbers and prepares the files needed for a new release.

If a library name is given, only that library is updated. The --all flag updates every
library in the workspace. When a library is specified explicitly, the --version flag can
be used to override the new version.

Examples:

	librarian bump <library>           # update version for one library
	librarian bump --all               # update versions for all libraries`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "all",
				Usage: "update all libraries in the workspace",
			},
			&cli.StringFlag{
				Name:  "version",
				Usage: "specific version to update to; not valid with --all",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			all := cmd.Bool("all")
			libraryName := cmd.Args().First()
			versionOverride := cmd.String("version")
			if !all && libraryName == "" {
				return errMissingLibraryOrAllFlag
			}
			if all && libraryName != "" {
				return errBothLibraryAndAllFlag
			}
			if all && versionOverride != "" {
				return errBothVersionAndAllFlag
			}
			cfg, err := yaml.Read[config.Config](config.LibrarianYAML)
			if err != nil {
				return err
			}
			return runBump(ctx, cfg, all, libraryName, versionOverride)
		},
	}
}

// runBump performs the actual work of the bump command, after all the command
// lines arguments have been validated and the configuration loaded.
func runBump(ctx context.Context, cfg *config.Config, all bool, libraryName, versionOverride string) error {
	if err := git.AssertGitStatusClean(ctx, command.Git); err != nil {
		return err
	}
	if cfg.Language == config.LanguageRust {
		return legacySidekickBump(ctx, cfg, all, libraryName, versionOverride)
	}
	if cfg.Language == config.LanguageSwift {
		return legacySidekickBump(ctx, cfg, all, libraryName, versionOverride)
	}
	if cfg.Language == config.LanguageDart {
		if err := dart.Bump(ctx, cfg, all, libraryName, versionOverride); err != nil {
			return err
		}
		return RunTidyOnConfig(ctx, ".", cfg)
	}

	librariesToBump, err := findLibrariesToBump(ctx, cfg, all, libraryName)
	if err != nil {
		return err
	}
	// If there's nothing to bump, we're done - we don't need to perform any
	// post-bump maintenance.
	if len(librariesToBump) == 0 {
		return nil
	}

	for _, lib := range librariesToBump {
		if err := bumpLibrary(cfg, lib, versionOverride); err != nil {
			return err
		}
	}

	if err := postBump(ctx, cfg); err != nil {
		return err
	}

	return RunTidyOnConfig(ctx, ".", cfg)
}

// findLibrariesToBump determines which versions should be bumped based on
// command line options.
func findLibrariesToBump(ctx context.Context, cfg *config.Config, all bool, libraryName string) ([]*config.Library, error) {
	if !all {
		library, err := FindLibrary(cfg, libraryName)
		if err != nil {
			return nil, err
		}
		if library.Offboarded {
			return nil, nil
		}
		return []*config.Library{library}, nil
	}

	var librariesToBump []*config.Library
	for _, lib := range cfg.Libraries {
		if lib.SkipRelease || lib.Offboarded || lib.Version == "" {
			continue
		}
		lastReleaseTagName := git.FormatTagName(cfg.Default.TagFormat, lib.Name, lib.Version)
		lastReleaseTagCommit, err := git.GetCommitHash(ctx, command.Git, lastReleaseTagName)
		if err != nil {
			return nil, fmt.Errorf("error retrieving commit for tag %s (from library %s version %s): %w", lastReleaseTagName, lib.Name, lib.Version, err)
		}
		filesChanged, err := git.FilesChangedSince(ctx, command.Git, lastReleaseTagCommit, IgnoredChanges)
		if err != nil {
			return nil, err
		}
		if !libraryChanged(cfg, lib, filesChanged) {
			continue
		}
		librariesToBump = append(librariesToBump, lib)
	}
	return librariesToBump, nil
}

func libraryChanged(cfg *config.Config, library *config.Library, filesChanged []string) bool {
	output := bumpLibraryOutput(cfg, library)
	var exclusion string
	if cfg.Language == config.LanguageGo && library.Go != nil && library.Go.NestedModule != "" {
		exclusion = filepath.Clean(filepath.Join(output, library.Go.NestedModule)) + "/"
	}
	return git.HasChangesIn(output, exclusion, filesChanged)
}

// bumpLibraryOutput returns the output path used for checking changes and bumping.
// For Swift, it resolves the root directory of the package containing the library output.
func bumpLibraryOutput(cfg *config.Config, lib *config.Library) string {
	output := libraryOutput(cfg.Language, lib, cfg.Default)
	if cfg.Language == config.LanguageSwift {
		return swift.PackageDirectory(output)
	}
	return output
}

// bumpLibrary determines the next version of a library (using versionOverride
// if that is non-empty), and applies the language-specific version bump logic
// to update manifests, version files etc.
func bumpLibrary(cfg *config.Config, lib *config.Library, versionOverride string) error {
	opts := languageVersioningOptions[cfg.Language]
	version, err := deriveNextVersion(lib, opts, versionOverride)
	if err != nil {
		return err
	}
	output := libraryOutput(cfg.Language, lib, cfg.Default)
	lib.Version = version

	switch cfg.Language {
	case config.LanguageFake:
		return fakeBumpLibrary(output, version)
	case config.LanguageGo:
		return golang.Bump(lib, output, version)
	case config.LanguagePython:
		return python.Bump(output, version)
	default:
		return fmt.Errorf("%q does not support bump", cfg.Language)
	}
}

// postBump performs post version bump cleanup and maintenance tasks after libraries have been processed.
func postBump(ctx context.Context, cfg *config.Config) error {
	switch cfg.Language {
	case config.LanguageRust:
		if err := command.Run(ctx, command.Cargo, "update", "--workspace"); err != nil {
			return err
		}
	}
	return nil
}

func deriveNextVersion(library *config.Library, opts semver.DeriveNextOptions, versionOverride string) (string, error) {
	// If a version override has been specified, use it - but
	// check that it's not a regression or a no-op.
	if versionOverride != "" {
		if err := semver.ValidateNext(library.Version, versionOverride); err != nil {
			return "", err
		}
		return versionOverride, nil
	}

	// First release, use the appropriate default starting version. Many languages
	// have their own default starting version, set at add time. This is a
	// fallback for the case where it wasn't.
	if library.Version == "" {
		return defaultVersion, nil
	}

	changeLevel := semver.Minor
	if library.Offboarded {
		changeLevel = semver.Major
	}
	return semver.DeriveNext(changeLevel, library.Version, opts)
}

// findReleasedLibraries determines which libraries are released by the
// change in config from cfgBefore to cfgAfter. This includes libraries
// which exist (with a version) in cfgAfter but either didn't exist or
// didn't have a version in cfgBefore. An error is returned if any version
// transition is a regression (e.g. 1.2.0 to 1.1.0, or 1.2.0 to "").
func findReleasedLibraries(cfgBefore, cfgAfter *config.Config) ([]string, error) {
	results := []string{}
	for _, candidate := range cfgAfter.Libraries {
		candidateBefore, err := FindLibrary(cfgBefore, candidate.Name)
		if err != nil {
			// Any error other than "not found" is effectively fatal.
			if !errors.Is(err, ErrLibraryNotFound) {
				return nil, err
			}
			if candidate.Version != "" {
				if err := semver.ValidateNext("", candidate.Version); err != nil {
					return nil, err
				}
				results = append(results, candidate.Name)
			}
			continue
		}
		if candidate.Version == "" {
			if candidateBefore.Version != "" {
				return nil, fmt.Errorf("library %q has no version; was at version %q", candidate.Name, candidateBefore.Version)
			}
			continue
		}
		if candidate.Version == candidateBefore.Version {
			continue
		}
		if err := semver.ValidateNext(candidateBefore.Version, candidate.Version); err != nil {
			return nil, err
		}
		results = append(results, candidate.Name)
	}
	return results, nil
}

// findLatestReleaseCommitHash finds the latest (most recent) commit hash
// which released any libraries. (See findReleasedLibraries for the definition
// of what it means for a commit to release a library.) Importantly, it does
// this *without* using tags, as it's used in circumstances where the full
// release process has not yet been completed (e.g. to find which commit
// *should* be tagged).
func findLatestReleaseCommitHash(ctx context.Context) (string, error) {
	commits, err := git.FindCommitsForPath(ctx, command.Git, config.LibrarianYAML)
	if err != nil {
		return "", err
	}
	// We're working backwards from HEAD, so we need to keep track of the commit
	// *before* (in iteration order; after in chronological order) the one where
	// we actually spot it's done a release.
	var candidateConfig *config.Config
	candidateCommit := ""
	for _, commit := range commits {
		commitCfgContent, err := git.ShowFileAtRevision(ctx, command.Git, commit, config.LibrarianYAML)
		if err != nil {
			return "", err
		}
		commitCfg, err := yaml.Unmarshal[config.Config]([]byte(commitCfgContent))
		if err != nil {
			return "", err
		}
		// On the first iteration, we just use the loaded configuration
		// as the candidate to check against in later iterations. For everything
		// else, we see whether the candidate performed a release - and if so,
		// we return that commit.
		if candidateConfig != nil {
			released, err := findReleasedLibraries(commitCfg, candidateConfig)
			if err != nil {
				return "", err
			}
			if len(released) > 0 {
				return candidateCommit, nil
			}
		}
		candidateConfig = commitCfg
		candidateCommit = commit
	}
	return "", errReleaseCommitNotFound
}

// legacySidekickBump applies the legacy (but still in use) Sidekick logic for
// releasing.
//
// This is separated from the main logic to allow non-Rust languages to work on
// the newer "tag-per-library" logic without interrupting Rust and Swift
// releases. The "fake" language is still valid here, for testing purposes.
func legacySidekickBump(ctx context.Context, cfg *config.Config, all bool, libraryName, versionOverride string) error {
	lastTag, err := git.GetLastTag(ctx, command.Git, config.RemoteUpstream, config.BranchMain)
	if err != nil {
		return err
	}

	if all {
		if err := legacySidekickBumpAll(ctx, cfg, lastTag); err != nil {
			return err
		}
	} else {
		lib, err := FindLibrary(cfg, libraryName)
		if err != nil {
			return err
		}
		if lib.Offboarded && lib.Version == "" && versionOverride == "" {
			return nil
		}
		if err := legacySidekickBumpLibrary(ctx, cfg, lib, lastTag, versionOverride); err != nil {
			return err
		}
	}

	if err := postBump(ctx, cfg); err != nil {
		return err
	}
	return RunTidyOnConfig(ctx, ".", cfg)
}

// legacySidekickBumpAll applies the legacy (but still in use) sidekick logic to
// bump all.
//
// Sidekick (for Rust and Swift) assumes a single tag in the monorepo for the
// latest release, and finds any changes since that tag. Compare this with
// findLibrariesToBump, which expects each library to have its own tag for its
// last release.
func legacySidekickBumpAll(ctx context.Context, cfg *config.Config, lastTag string) error {
	filesChanged, err := git.FilesChangedSince(ctx, command.Git, lastTag, IgnoredChanges)
	if err != nil {
		return err
	}
	for _, lib := range cfg.Libraries {
		if lib.SkipRelease || (lib.Offboarded && lib.Version == "") {
			continue
		}
		output := bumpLibraryOutput(cfg, lib)
		if !git.HasChangesIn(output, "", filesChanged) {
			continue
		}
		if err := legacySidekickBumpLibrary(ctx, cfg, lib, lastTag, ""); err != nil {
			return err
		}
	}
	return nil
}

// legacySidekickBumpLibrary applies the legacy (but still in use) approach of
// assuming a single tag for the latest release, and passing that tag into the
// rust.Bump or swift.Bump code.
//
// Compare this with bumpLibrary, which only uses git to derive the next version.
func legacySidekickBumpLibrary(ctx context.Context, cfg *config.Config, lib *config.Library, lastTag, versionOverride string) error {
	opts := languageVersioningOptions[cfg.Language]
	version, err := deriveNextVersion(lib, opts, versionOverride)
	if err != nil {
		return err
	}
	output := bumpLibraryOutput(cfg, lib)
	switch cfg.Language {
	case config.LanguageRust:
		return rust.Bump(ctx, lib, output, version, command.Git, lastTag)
	case config.LanguageSwift:
		return swift.Bump(ctx, lib, output, version, command.Git, lastTag)
	case config.LanguageFake:
		lib.Version = version
		return fakeBumpLibrary(output, version)
	default:
		return fmt.Errorf("%q should not be using legacySidekickBumpLibrary", cfg.Language)
	}
}
