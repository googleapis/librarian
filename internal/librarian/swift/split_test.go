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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/testhelper"
)

func setupMonorepoWithRootFiles(t *testing.T) string {
	t.Helper()
	repoDir := t.TempDir()
	testhelper.ContinueInNewGitRepository(t, repoDir)

	for _, f := range DefaultRootFiles {
		if err := os.WriteFile(f, []byte("contents of "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	authDir := filepath.Join("packages", "auth")
	testhelper.AddSwiftPackage(t, authDir, "GoogleAuth")
	storageDir := filepath.Join("packages", "storage")
	testhelper.AddSwiftPackage(t, storageDir, "GoogleCloudStorage")
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: initial commit with auth and storage")

	// Add a second commit to the package
	authFile := filepath.Join(authDir, "Sources", "GoogleAuth", "Auth.swift")
	if err := os.WriteFile(authFile, []byte("// new auth code"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: update auth logic")

	return repoDir
}

func TestSplitSuccess(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	setupMonorepoWithRootFiles(t)

	splitSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatalf("Split() failed: %v", err)
	}
	if len(splitSHA) != 40 {
		t.Fatalf("Split() = %q, want 40-character SHA", splitSHA)
	}

	// Verify root files exist in the split commit
	lsOut, err := command.Output(t.Context(), command.Git, "ls-tree", "--name-only", splitSHA)
	if err != nil {
		t.Fatal(err)
	}
	files := strings.Fields(lsOut)
	for _, expectedFile := range []string{"LICENSE", "CODE_OF_CONDUCT.md", "CONTRIBUTING.md", "Package.swift", "Sources"} {
		found := slices.Contains(files, expectedFile)
		if !found {
			t.Errorf("expected file %q in split tree, got files: %v", expectedFile, files)
		}
	}

	// Verify all commits in history contain root files
	revListOut, err := command.Output(t.Context(), command.Git, "rev-list", splitSHA)
	if err != nil {
		t.Fatal(err)
	}
	commits := strings.Fields(revListOut)
	if len(commits) < 2 {
		t.Errorf("expected at least 2 commits in split history, got %d", len(commits))
	}
	for _, c := range commits {
		tree, err := command.Output(t.Context(), command.Git, "ls-tree", "--name-only", c)
		if err != nil {
			t.Fatal(err)
		}
		cFiles := strings.Fields(tree)
		for _, rf := range DefaultRootFiles {
			found := slices.Contains(cFiles, rf)
			if !found {
				t.Errorf("commit %s missing root file %s; found: %v", c, rf, cFiles)
			}
		}
	}

	testhelper.RunGit(t, "fsck", "--full")
}

func TestSplitNoRootFiles(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	setupMonorepoWithRootFiles(t)

	splitSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
		RootFiles: []string{},
	})
	if err != nil {
		t.Fatalf("Split() failed: %v", err)
	}

	lsOut, err := command.Output(t.Context(), command.Git, "ls-tree", "--name-only", splitSHA)
	if err != nil {
		t.Fatal(err)
	}
	files := strings.Fields(lsOut)
	for _, unexpectedFile := range DefaultRootFiles {
		for _, f := range files {
			if f == unexpectedFile {
				t.Errorf("unexpected file %q in split tree when RootFiles is empty", unexpectedFile)
			}
		}
	}
}

func TestSplitEmptyTargetDir(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	setupMonorepoWithRootFiles(t)

	for _, dir := range []string{"", "."} {
		t.Run(dir, func(t *testing.T) {
			_, err := Split(t.Context(), SplitParams{
				TargetDir: dir,
			})
			if err == nil {
				t.Fatalf("expected error for target dir %q, got nil", dir)
			}
		})
	}
}

func TestSplitTracksHistoryAcrossDirectoryRename(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	repoDir := t.TempDir()
	testhelper.ContinueInNewGitRepository(t, repoDir)

	for _, f := range DefaultRootFiles {
		if err := os.WriteFile(f, []byte("contents of "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	oldDir := filepath.Join("packages", "swift-google-gax")
	testhelper.AddSwiftPackage(t, oldDir, "GoogleGax")
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: initial gax in packages/")

	gaxFile := filepath.Join(oldDir, "Sources", "GoogleGax", "Gax.swift")
	if err := os.WriteFile(gaxFile, []byte("// updated in packages/"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: update gax in packages/")

	if err := os.MkdirAll("pkgs", 0o755); err != nil {
		t.Fatal(err)
	}
	newDir := filepath.Join("pkgs", "swift-google-gax")
	testhelper.RunGit(t, "mv", oldDir, newDir)
	testhelper.RunGit(t, "commit", "-m", "refactor: rename packages/ to pkgs/")

	newGaxFile := filepath.Join(newDir, "Sources", "GoogleGax", "Gax.swift")
	if err := os.WriteFile(newGaxFile, []byte("// updated in pkgs/"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: update gax in pkgs/")

	splitSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "pkgs/swift-google-gax",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatalf("Split() failed: %v", err)
	}

	subjectsOut, err := command.Output(t.Context(), command.Git, "log", "--pretty=format:%s", splitSHA)
	if err != nil {
		t.Fatal(err)
	}
	subjects := strings.Split(strings.TrimSpace(subjectsOut), "\n")
	wantSubjects := []string{
		"feat: update gax in pkgs/",
		"feat: update gax in packages/",
		"feat: initial gax in packages/",
	}
	if !slices.Equal(subjects, wantSubjects) {
		t.Errorf("got commit subjects %v, want %v", subjects, wantSubjects)
	}

	testhelper.RunGit(t, "fsck", "--full")
}

func TestSplitPreservesHistoryWhenRootFileChanges(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	setupMonorepoWithRootFiles(t)

	beforeSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile("CONTRIBUTING.md", []byte("updated contributing guide"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", "CONTRIBUTING.md")
	testhelper.RunGit(t, "commit", "-m", "docs: update CONTRIBUTING.md")

	authFile := filepath.Join("packages", "auth", "Sources", "GoogleAuth", "Auth.swift")
	if err := os.WriteFile(authFile, []byte("// follow-up auth code"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", authFile)
	testhelper.RunGit(t, "commit", "-m", "feat: follow-up auth change")

	afterSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify the pre-update split commit is an exact ancestor (fast-forward safe).
	if err := command.Run(t.Context(), command.Git, "merge-base", "--is-ancestor", beforeSHA, afterSHA); err != nil {
		t.Fatalf("expected %s to be an ancestor of %s: %v", beforeSHA, afterSHA, err)
	}

	subjectsOut, err := command.Output(t.Context(), command.Git, "log", "--pretty=format:%s", afterSHA)
	if err != nil {
		t.Fatal(err)
	}
	gotSubjects := strings.Split(strings.TrimSpace(subjectsOut), "\n")
	wantSubjects := []string{
		"feat: follow-up auth change",
		"docs: update CONTRIBUTING.md",
		"feat: update auth logic",
		"feat: initial commit with auth and storage",
	}
	if diff := cmp.Diff(wantSubjects, gotSubjects); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	gotBefore, err := command.Output(t.Context(), command.Git, "show", beforeSHA+":CONTRIBUTING.md")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("contents of CONTRIBUTING.md", gotBefore); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	gotAfter, err := command.Output(t.Context(), command.Git, "show", afterSHA+":CONTRIBUTING.md")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("updated contributing guide", gotAfter); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	testhelper.RunGit(t, "fsck", "--full")
}

func TestSplitSkipsRootFileCommitsBeforePackageExists(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	repoDir := t.TempDir()
	testhelper.ContinueInNewGitRepository(t, repoDir)

	for _, f := range DefaultRootFiles {
		if err := os.WriteFile(f, []byte("v1 "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "chore: initial root files")

	if err := os.WriteFile("CODE_OF_CONDUCT.md", []byte("v2 CODE_OF_CONDUCT.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", "CODE_OF_CONDUCT.md")
	testhelper.RunGit(t, "commit", "-m", "docs: update code of conduct")

	authDir := filepath.Join("packages", "auth")
	testhelper.AddSwiftPackage(t, authDir, "GoogleAuth")
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: add auth package")

	splitSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatal(err)
	}

	subjectsOut, err := command.Output(t.Context(), command.Git, "log", "--pretty=format:%s", splitSHA)
	if err != nil {
		t.Fatal(err)
	}
	gotSubjects := strings.Split(strings.TrimSpace(subjectsOut), "\n")
	wantSubjects := []string{"feat: add auth package"}
	if diff := cmp.Diff(wantSubjects, gotSubjects); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	gotCOC, err := command.Output(t.Context(), command.Git, "show", splitSHA+":CODE_OF_CONDUCT.md")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("v2 CODE_OF_CONDUCT.md", gotCOC); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	testhelper.RunGit(t, "fsck", "--full")
}

func TestSplitMergeCommitPreservesResolvedRootFile(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	repoDir := t.TempDir()
	testhelper.ContinueInNewGitRepository(t, repoDir)

	for _, f := range DefaultRootFiles {
		if err := os.WriteFile(f, []byte("v1 "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	authDir := filepath.Join("packages", "auth")
	testhelper.AddSwiftPackage(t, authDir, "GoogleAuth")
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: initial auth")

	// Create a side branch that updates CODE_OF_CONDUCT.md and auth code.
	testhelper.RunGit(t, "checkout", "-b", "side")
	if err := os.WriteFile("CODE_OF_CONDUCT.md", []byte("v2 CODE_OF_CONDUCT.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	sideFile := filepath.Join(authDir, "Sources", "GoogleAuth", "Side.swift")
	if err := os.WriteFile(sideFile, []byte("// side branch"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "docs: update code of conduct on side branch")

	// Advance main without changing CODE_OF_CONDUCT.md so parent 1 still has v1.
	testhelper.RunGit(t, "checkout", "main")
	mainFile := filepath.Join(authDir, "Sources", "GoogleAuth", "Main.swift")
	if err := os.WriteFile(mainFile, []byte("// main branch"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: main branch change")

	// Merge side into main; merge commit has v2 (matching parent 2, differing from parent 1).
	testhelper.RunGit(t, "merge", "--no-ff", "side", "-m", "chore: merge side branch")

	// Follow-up single-parent commit on main should inherit v2 from the merge commit.
	followUpFile := filepath.Join(authDir, "Sources", "GoogleAuth", "FollowUp.swift")
	if err := os.WriteFile(followUpFile, []byte("// follow-up"), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: follow-up after merge")

	splitSHA, err := Split(t.Context(), SplitParams{
		TargetDir: "packages/auth",
		Origin:    "HEAD",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		ref  string
		want string
	}{
		{name: "follow-up commit", ref: splitSHA, want: "v2 CODE_OF_CONDUCT.md"},
		{name: "merge commit", ref: splitSHA + "^", want: "v2 CODE_OF_CONDUCT.md"},
		{name: "pre-merge main commit", ref: splitSHA + "^^1", want: "v1 CODE_OF_CONDUCT.md"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := command.Output(t.Context(), command.Git, "show", test.ref+":CODE_OF_CONDUCT.md")
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}

	testhelper.RunGit(t, "fsck", "--full")
}
