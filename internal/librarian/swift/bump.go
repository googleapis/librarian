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

package swift

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
)

var (
	errMissingVersion = errors.New("must provide version")
)

const (
	clientsManifest        = "Clients.swift"
	packageVersionManifest = "PackageVersion.swift"
)

// Bump checks if a version bump is required and performs it.
// It returns without error if no bump is needed (version already updated since lastTag).
func Bump(ctx context.Context, library *config.Library, output, version, gitExe, lastTag string) error {
	if version == "" {
		return errMissingVersion
	}
	packageDir := PackageDirectory(output)
	sourcesDir := filepath.Join(packageDir, "Sources")
	var versionFile string
	if _, err := os.Stat(sourcesDir); err == nil {
		err := filepath.WalkDir(sourcesDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			switch filepath.Base(path) {
			case clientsManifest:
				versionFile = path
			case packageVersionManifest:
				if versionFile == "" {
					versionFile = path
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if versionFile == "" {
		return fmt.Errorf("no version manifest (%s or %s) found in %s for library %s", clientsManifest, packageVersionManifest, sourcesDir, library.Name)
	}
	skip, err := versionAlreadyBumped(ctx, gitExe, lastTag, versionFile)
	if err != nil {
		return err
	}
	if skip {
		return nil
	}
	library.Version = version
	return nil
}

// versionAlreadyBumped checks if the version was bumped since the last release.
//
// `librarian bump` should be idempotent until the next release. That makes it
// safe to run the command multiple times until a release is out, and allows
// manual tweaks of the version if needed.
func versionAlreadyBumped(ctx context.Context, gitExe, lastTag, versionFile string) (bool, error) {
	delta := fmt.Sprintf("%s..HEAD", lastTag)
	contents, err := command.Output(ctx, gitExe, "log", "-p", delta, "--", versionFile)
	if err != nil {
		return false, err
	}
	return logHasVersionBump(contents), nil
}

type versionChange struct {
	oldVer string
	newVer string
}

// logHasVersionBump reports whether the version value in git log -p output
// actually changed between the baseline at lastTag (or the file's initial
// commit after lastTag) and HEAD.
func logHasVersionBump(logOutput string) bool {
	var (
		inHunk       bool
		current      versionChange
		hasChange    bool
		newestVer    string
		hasNewestVer bool
		oldestVer    string
	)
	flush := func() {
		if !hasChange {
			return
		}
		if !hasNewestVer {
			newestVer = current.newVer
			hasNewestVer = true
		}
		// git log -p emits commits newest-first, so each older commit overwrites
		// oldestVer. When the oldest commit modified a pre-existing file, its
		// removed version is the baseline; when it created the file, its added
		// version is the baseline.
		oldestVer = cmp.Or(current.oldVer, current.newVer)
		current = versionChange{}
		hasChange = false
	}
	for line := range strings.SplitSeq(logOutput, "\n") {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "commit ") {
			flush()
			inHunk = false
			continue
		}
		if strings.HasPrefix(line, "@@") {
			inHunk = true
			continue
		}
		if !inHunk || len(line) == 0 {
			continue
		}
		switch line[0] {
		case '-':
			if ver, ok := parseSwiftVersionLine(line[1:]); ok {
				current.oldVer = ver
				hasChange = true
			}
		case '+':
			if ver, ok := parseSwiftVersionLine(line[1:]); ok {
				current.newVer = ver
				hasChange = true
			}
		}
	}
	flush()
	return oldestVer != "" && newestVer != "" && oldestVer != newestVer
}

// parseSwiftVersionLine extracts the quoted version string from a Swift
// Clients.swift (`packageVersion: "..."`) or PackageVersion.swift
// (`static let version[: ...] = "..."`) line.
func parseSwiftVersionLine(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
		return "", false
	}
	if _, after, ok := strings.Cut(trimmed, "packageVersion:"); ok {
		return extractQuotedString(after)
	}
	if _, after, ok := strings.Cut(trimmed, "static let version"); ok {
		if len(after) == 0 || (after[0] != ':' && after[0] != '=' && after[0] != ' ' && after[0] != '\t') {
			return "", false
		}
		if _, rhs, ok := strings.Cut(after, "="); ok {
			return extractQuotedString(rhs)
		}
	}
	return "", false
}

func extractQuotedString(s string) (string, bool) {
	s = strings.TrimSpace(s)
	rest, ok := strings.CutPrefix(s, `"`)
	if !ok {
		return "", false
	}
	val, _, ok := strings.Cut(rest, `"`)
	if !ok {
		return "", false
	}
	return val, true
}
