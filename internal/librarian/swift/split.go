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
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/command"
)

var (
	// DefaultRootFiles are the root files preserved on every commit in the split repository.
	DefaultRootFiles = []string{"LICENSE", "CODE_OF_CONDUCT.md", "CONTRIBUTING.md"}
)

// SplitParams holds parameters for splitting a subdirectory out of the monorepo.
type SplitParams struct {
	// TargetDir is the directory path relative to the monorepo root (e.g. packages/auth, generated/google-rpc).
	TargetDir string
	// Origin is the source commit or branch to split from (default: HEAD).
	Origin string
	// RootFiles is the list of root files to preserve across every commit.
	RootFiles []string
	// GitExe is the path to the git binary (default: command.Git).
	GitExe string
}

// Split splits a subdirectory from the repository into a standalone commit history,
// placing the subtree contents at the root and preserving specified root files on every commit.
// It tracks history across directory renames (such as packages/ to pkgs/) and returns
// the resulting 40-character commit hash.
func Split(ctx context.Context, params SplitParams) (string, error) {
	gitExe := params.GitExe
	if gitExe == "" {
		gitExe = command.Git
	}
	origin := params.Origin
	if origin == "" {
		origin = "HEAD"
	}
	targetDir := strings.Trim(params.TargetDir, "/")
	if targetDir == "" {
		return "", errors.New("target directory cannot be empty")
	}

	dirs := discoverPackageDirs(ctx, gitExe, origin, targetDir)
	if len(dirs) == 0 {
		return "", fmt.Errorf("invalid target directory: %s", targetDir)
	}

	rootFiles := params.RootFiles
	if rootFiles == nil {
		rootFiles = DefaultRootFiles
	}

	return splitDirs(ctx, gitExe, origin, dirs, rootFiles)
}

func discoverPackageDirs(ctx context.Context, gitExe, origin, targetDir string) []string {
	var dirs []string
	addDir := func(d string) {
		d = strings.Trim(filepath.ToSlash(d), "/")
		if d == "" || d == "." {
			return
		}
		if !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
	}

	addDir(targetDir)
	if after, ok := strings.CutPrefix(targetDir, "pkgs/"); ok {
		addDir("packages/" + after)
	} else if after, ok := strings.CutPrefix(targetDir, "packages/"); ok {
		addDir("pkgs/" + after)
	}

	pkgSwift := filepath.ToSlash(filepath.Join(targetDir, "Package.swift"))
	out, err := command.Output(ctx, gitExe, "-c", "gc.auto=0", "log", "--follow", "--name-status", "--pretty=format:", origin, "--", pkgSwift)
	if err == nil {
		for line := range strings.SplitSeq(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Split(line, "\t")
			if len(fields) < 2 {
				continue
			}
			status := fields[0]
			switch {
			case strings.HasPrefix(status, "R") && len(fields) >= 3:
				addDir(filepath.Dir(fields[2]))
				addDir(filepath.Dir(fields[1]))
			case strings.HasPrefix(status, "C") && len(fields) >= 3:
				addDir(filepath.Dir(fields[2]))
				return dirs
			default:
				addDir(filepath.Dir(fields[1]))
			}
		}
	}
	return dirs
}

func splitDirs(ctx context.Context, gitExe, origin string, dirs, rootFiles []string) (string, error) {
	// Include rootFiles in rev-list so edits to preserved root files (such as
	// CONTRIBUTING.md) appear as normal commits in the split history instead of
	// rewriting prior commit hashes. Commits before the package directory existed
	// are skipped below when treeOut is empty.
	revArgs := []string{"-c", "gc.auto=0", "rev-list", "--parents", "--reverse", "--topo-order", origin, "--"}
	revArgs = append(revArgs, dirs...)
	revArgs = append(revArgs, rootFiles...)
	revOutput, err := command.Output(ctx, gitExe, revArgs...)
	if err != nil {
		return "", fmt.Errorf("failed to get commit list for %v: %w", dirs, err)
	}

	var rootCommits map[string]bool
	var commitRootEntries map[string][]string
	if len(rootFiles) > 0 {
		var err error
		rootCommits, err = getRootCommits(ctx, gitExe, origin, rootFiles)
		if err != nil {
			return "", err
		}
		commitRootEntries = make(map[string][]string)
	}

	commitMap := make(map[string]string)
	commitTree := make(map[string]string)
	var lastNewCommit string

	for line := range strings.SplitSeq(revOutput, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		c := fields[0]
		parents := fields[1:]

		var treeOut string
		for _, d := range dirs {
			out, err := command.Output(ctx, gitExe, "-c", "gc.auto=0", "ls-tree", fmt.Sprintf("%s:%s", c, d))
			if err == nil && strings.TrimSpace(out) != "" {
				treeOut = out
				break
			}
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
		}
		if treeOut == "" {
			for _, p := range parents {
				if mapped, ok := commitMap[p]; ok {
					commitMap[c] = mapped
					break
				}
			}
			continue
		}

		var rootEntries []string
		var rootEntryNames map[string]bool
		if len(rootFiles) > 0 {
			var ok bool
			// Because rootFiles are in the rev-list pathspec, any single-parent edge
			// (parents[0] -> c) whose target is not in rootCommits has identical root-file
			// blobs on both ends, so we can reuse the parent's cached entries. Root commits,
			// merge commits (whose resolved root files may differ from parents[0]), commits
			// whose parent was skipped before the package existed, and commits in
			// rootCommits query git directly. Check ok rather than nil so commits before
			// any root file existed still cache their empty slice.
			if len(parents) == 1 && !rootCommits[c] {
				rootEntries, ok = commitRootEntries[parents[0]]
			}
			if !ok {
				var err error
				rootEntries, err = getRootEntries(ctx, gitExe, c, rootFiles)
				if err != nil {
					return "", err
				}
			}
			commitRootEntries[c] = rootEntries
			rootEntryNames = make(map[string]bool, len(rootEntries))
			for _, entry := range rootEntries {
				if _, filename, ok := strings.Cut(entry, "\t"); ok {
					rootEntryNames[filename] = true
				}
			}
		}

		// Drop package-local files that collide with root files present at this commit
		// so mktree does not receive duplicate entries.
		var currentEntries []string
		for entry := range strings.SplitSeq(treeOut, "\n") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			if _, filename, ok := strings.Cut(entry, "\t"); ok && rootEntryNames[filename] {
				continue
			}
			currentEntries = append(currentEntries, entry)
		}

		// Git tree objects require entries to be sorted alphabetically, with tree
		// objects sorted as if they have a trailing slash. Unsorted entries cause git fsck to fail.
		combined := append(currentEntries, rootEntries...)
		slices.SortFunc(combined, func(a, b string) int {
			partsA := strings.SplitN(a, "\t", 2)
			partsB := strings.SplitN(b, "\t", 2)
			if len(partsA) < 2 || len(partsB) < 2 {
				return strings.Compare(a, b)
			}
			nameA, nameB := partsA[1], partsB[1]
			if strings.Contains(partsA[0], " tree ") {
				nameA += "/"
			}
			if strings.Contains(partsB[0], " tree ") {
				nameB += "/"
			}
			return strings.Compare(nameA, nameB)
		})
		mktreeInput := strings.Join(combined, "\n") + "\n"

		newTree, err := command.OutputWithStdin(ctx, strings.NewReader(mktreeInput), gitExe, "-c", "gc.auto=0", "mktree")
		if err != nil {
			return "", fmt.Errorf("git mktree failed for %s: %w", c, err)
		}
		newTree = strings.TrimSpace(newTree)

		var mappedParents []string
		for _, p := range parents {
			if mapped, ok := commitMap[p]; ok && !slices.Contains(mappedParents, mapped) {
				mappedParents = append(mappedParents, mapped)
			}
		}

		if len(mappedParents) == 1 && commitTree[mappedParents[0]] == newTree {
			commitMap[c] = mappedParents[0]
			continue
		}

		var parentArgs []string
		for _, mp := range mappedParents {
			parentArgs = append(parentArgs, "-p", mp)
		}

		metaOut, err := command.Output(ctx, gitExe, "-c", "gc.auto=0", "log", "-n", "1", "--pretty=format:%an%x00%ae%x00%ad%x00%cn%x00%ce%x00%cd%x00%B", c)
		if err != nil {
			return "", err
		}
		parts := strings.SplitN(metaOut, "\x00", 7)
		if len(parts) < 7 {
			return "", fmt.Errorf("failed to parse metadata for commit %s", c)
		}
		authorName, authorEmail, authorDate := parts[0], parts[1], parts[2]
		committerName, committerEmail, committerDate := parts[3], parts[4], parts[5]
		commitMsg := parts[6]

		env := map[string]string{
			"GIT_AUTHOR_NAME":     authorName,
			"GIT_AUTHOR_EMAIL":    authorEmail,
			"GIT_AUTHOR_DATE":     authorDate,
			"GIT_COMMITTER_NAME":  committerName,
			"GIT_COMMITTER_EMAIL": committerEmail,
			"GIT_COMMITTER_DATE":  committerDate,
		}
		args := []string{"-c", "gc.auto=0", "-c", "commit.gpgsign=false", "commit-tree", newTree}
		args = append(args, parentArgs...)

		newCommit, err := command.OutputWithStdinAndEnv(ctx, strings.NewReader(commitMsg), env, gitExe, args...)
		if err != nil {
			return "", fmt.Errorf("git commit-tree failed for %s: %w", c, err)
		}
		newCommit = strings.TrimSpace(newCommit)
		commitMap[c] = newCommit
		commitTree[newCommit] = newTree
		lastNewCommit = newCommit
	}

	if lastNewCommit == "" {
		return "", fmt.Errorf("no commits found for directory %s", dirs[0])
	}
	return lastNewCommit, nil
}

// getRootCommits returns the set of commits reachable from origin that modified
// any of rootFiles.
func getRootCommits(ctx context.Context, gitExe, origin string, rootFiles []string) (map[string]bool, error) {
	// Use --full-history so merges that modified root files relative to any
	// parent are not pruned by default TREESAME simplification.
	args := append([]string{"-c", "gc.auto=0", "rev-list", "--full-history", origin, "--"}, rootFiles...)
	out, err := command.Output(ctx, gitExe, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list root file commits at %s: %w", origin, err)
	}
	commits := make(map[string]bool)
	for line := range strings.SplitSeq(out, "\n") {
		if sha := strings.TrimSpace(line); sha != "" {
			commits[sha] = true
		}
	}
	return commits, nil
}

// getRootEntries returns git tree entries for any rootFiles present at commit.
// Missing files are omitted without error so commits predating a root file
// still split cleanly.
func getRootEntries(ctx context.Context, gitExe, commit string, rootFiles []string) ([]string, error) {
	args := append([]string{"-c", "gc.auto=0", "ls-tree", commit, "--"}, rootFiles...)
	out, err := command.Output(ctx, gitExe, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to ls-tree root files at %s: %w", commit, err)
	}
	var entries []string
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			entries = append(entries, line)
		}
	}
	return entries, nil
}
