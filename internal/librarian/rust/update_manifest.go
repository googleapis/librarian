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

package rust

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/semver"
)

// ErrNoVersionField indicates that the version field was not found in Cargo.toml.
var ErrNoVersionField = errors.New("no version field found")

// CrateInfo contains the package information.
type CrateInfo struct {
	Name    string `toml:"name"`
	Version string `toml:"version"`
	Publish bool   `toml:"publish"`
}

// CargoLib contains the library target configuration.
type CargoLib struct {
	ProcMacro bool `toml:"proc-macro"`
}

// Cargo is a wrapper for CrateInfo for parsing Cargo.toml files.
type Cargo struct {
	Package *CrateInfo `toml:"package"`
	Lib     *CargoLib  `toml:"lib"`
}

// updateCargoVersion updates the version in a Cargo.toml file. It uses a
// line-based approach to preserve comments and formatting, which is important
// because some Cargo.toml files are hand-crafted and contain comments that
// must be preserved.
func updateCargoVersion(path string, newVersion semver.Version) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(contents), "\n")
	idx := slices.IndexFunc(lines, func(a string) bool { return strings.HasPrefix(a, "version ") })
	if idx == -1 {
		return fmt.Errorf("%w in %q", ErrNoVersionField, path)
	}
	// The number of spaces may seem weird. They match the number of spaces in
	// the Go template (Cargo.toml.gotmpl).
	lines[idx] = fmt.Sprintf(`version                = "%s"`, newVersion.String())
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

var versionRegex = regexp.MustCompile(`version\s*=\s*"[^"]*"`)

// updateWorkspaceVersion updates the version of a dependency in a workspace Cargo.toml.
func updateWorkspaceVersion(path, crateName string, newVersion semver.Version) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(contents), "\n")
	updated := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		isDirect := isDirectDependency(trimmed, crateName)
		isRenamed := isRenamedDependency(line, crateName)
		if (isDirect || isRenamed) && versionRegex.MatchString(line) {
			lines[i] = versionRegex.ReplaceAllString(line, fmt.Sprintf(`version = "%s"`, newVersion.String()))
			updated = true
		}
	}
	if !updated {
		return nil
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

// isDirectDependency checks if the line describes a dependency named directly as the crate.
// Example: crateName = "...".
func isDirectDependency(trimmed, crateName string) bool {
	if !strings.HasPrefix(trimmed, crateName) {
		return false
	}
	after := strings.TrimSpace(trimmed[len(crateName):])
	return strings.HasPrefix(after, "=")
}

// isRenamedDependency checks if the line describes a renamed dependency that uses the crate.
// Example: custom_name = { package = "crateName", ... }.
func isRenamedDependency(line, crateName string) bool {
	pattern := `package = "` + crateName + `"`
	return strings.Contains(line, pattern)
}

// fullDiffContext requests the full file as context from git diff so TOML
// section headers (such as [package] vs [dependencies.*]) are always visible.
const fullDiffContext = "-U1000000"

// shouldBumpManifestVersion checks if the manifest version needs to be bumped.
// It returns false if the version has already been updated since the last tag,
// or if the manifest is for a newly added crate.
func shouldBumpManifestVersion(ctx context.Context, gitExe, lastTag, manifest string) (bool, error) {
	delta := fmt.Sprintf("%s..HEAD", lastTag)
	contents, err := command.Output(ctx, gitExe, "diff", fullDiffContext, delta, "--", manifest)
	if err != nil {
		return false, err
	}
	if len(contents) == 0 {
		return true, nil
	}
	return diffNeedsVersionBump(contents), nil
}

func diffNeedsVersionBump(diff string) bool {
	var (
		inHunk       bool
		inOldPackage bool
		inNewPackage bool
		oldVer       string
		newVer       string
		hasOld       bool
		hasNew       bool
	)
	for line := range strings.SplitSeq(diff, "\n") {
		if strings.HasPrefix(line, "@@") {
			inHunk = true
			continue
		}
		if !inHunk || len(line) == 0 {
			continue
		}
		marker := line[0]
		body := strings.TrimSpace(line[1:])
		if header, ok := parseTableHeader(body); ok {
			isPkg := isPackageHeader(header)
			switch marker {
			case ' ':
				inOldPackage = isPkg
				inNewPackage = isPkg
			case '-':
				inOldPackage = isPkg
			case '+':
				inNewPackage = isPkg
			}
			continue
		}
		switch marker {
		case '-':
			if inOldPackage && !hasOld {
				oldVer, hasOld = parseManifestVersion(body)
			}
		case '+':
			if inNewPackage && !hasNew {
				newVer, hasNew = parseManifestVersion(body)
			}
		}
	}
	if !hasNew {
		return true
	}
	if !hasOld {
		return false
	}
	return oldVer == newVer
}

func parseTableHeader(line string) (string, bool) {
	if !strings.HasPrefix(line, "[") {
		return "", false
	}
	if before, _, ok := strings.Cut(line, "#"); ok {
		line = strings.TrimSpace(before)
	}
	if strings.HasSuffix(line, "]") {
		return line, true
	}
	return "", false
}

func isPackageHeader(header string) bool {
	inner, ok := strings.CutPrefix(header, "[")
	if !ok {
		return false
	}
	inner, ok = strings.CutSuffix(inner, "]")
	if !ok {
		return false
	}
	return strings.TrimSpace(inner) == "package"
}

// parseManifestVersion extracts the quoted version value from a TOML version
// assignment line (e.g., `version = "1.0.0"`).
func parseManifestVersion(line string) (string, bool) {
	rest, ok := strings.CutPrefix(line, "version")
	if !ok || len(rest) == 0 || (rest[0] != ' ' && rest[0] != '\t' && rest[0] != '=') {
		return "", false
	}
	rest = strings.TrimSpace(rest)
	rest, ok = strings.CutPrefix(rest, "=")
	if !ok {
		return "", false
	}
	rest = strings.TrimSpace(rest)
	if len(rest) < 2 || (rest[0] != '"' && rest[0] != '\'') {
		return "", false
	}
	quote := rest[0]
	end := strings.IndexByte(rest[1:], quote)
	if end == -1 {
		return "", false
	}
	return rest[1 : 1+end], true
}
