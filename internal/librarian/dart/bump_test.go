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

package dart

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/git"
	"github.com/googleapis/librarian/internal/testhelper"
	"github.com/googleapis/librarian/internal/yaml"
)

func TestUpdateChangelog_New(t *testing.T) {
	tempDir := t.TempDir()

	err := updateChangelog(context.Background(), tempDir, "1.2.3", "", true)
	if err != nil {
		t.Fatalf("updateChangelog failed: %v", err)
	}

	changelogPath := filepath.Join(tempDir, "CHANGELOG.md")
	content, err := os.ReadFile(changelogPath)
	if err != nil {
		t.Fatal(err)
	}

	got := string(content)
	want := `# Changelog

## 1.2.3

- initial release

`
	if got != want {
		t.Errorf("CHANGELOG.md content mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpdateChangelog_UpdateWithCommits(t *testing.T) {
	tempDir := t.TempDir()

	testhelper.ContinueInNewGitRepository(t, tempDir)
	t.Chdir(tempDir)

	if err := os.WriteFile("file.txt", []byte("init"), 0644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "Initial release.")

	tagCommit, err := git.GetCommitHash(context.Background(), command.Git, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile("file.txt", []byte("feat 1"), 0644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: added support for something")

	if err := os.WriteFile("file.txt", []byte("fix 1"), 0644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "fix: resolved a bug")

	changelogPath := filepath.Join(tempDir, "CHANGELOG.md")
	initialContent := `# Changelog

## 1.2.2

- chore: release 1.2.2
`
	if err := os.WriteFile(changelogPath, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}

	err = updateChangelog(context.Background(), tempDir, "1.2.3", tagCommit, false)
	if err != nil {
		t.Fatalf("updateChangelog failed: %v", err)
	}

	content, err := os.ReadFile(changelogPath)
	if err != nil {
		t.Fatal(err)
	}

	got := string(content)
	want := `# Changelog

## 1.2.3

- fix: resolved a bug
- feat: added support for something

## 1.2.2

- chore: release 1.2.2
`
	if got != want {
		t.Errorf("CHANGELOG.md content mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpdateChangelog_UpdateWithDeps(t *testing.T) {
	tempDir := t.TempDir()

	testhelper.ContinueInNewGitRepository(t, tempDir)
	t.Chdir(tempDir)

	if err := os.WriteFile("file.txt", []byte("init"), 0644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "Initial release.")

	tagCommit, err := git.GetCommitHash(context.Background(), command.Git, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	changelogPath := filepath.Join(tempDir, "CHANGELOG.md")
	initialContent := `# Changelog

## 1.2.2

- chore: release 1.2.2
`
	if err := os.WriteFile(changelogPath, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}

	err = updateChangelog(context.Background(), tempDir, "1.2.3", tagCommit, true)
	if err != nil {
		t.Fatalf("updateChangelog failed: %v", err)
	}

	content, err := os.ReadFile(changelogPath)
	if err != nil {
		t.Fatal(err)
	}

	got := string(content)
	want := `# Changelog

## 1.2.3

- chore: update cloud dependencies

## 1.2.2

- chore: release 1.2.2
`
	if got != want {
		t.Errorf("CHANGELOG.md content mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestBump_NothingChanged(t *testing.T) {
	testhelper.RequireCommand(t, "dart")
	testhelper.RequireCommand(t, "git")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	goldenDir, err := filepath.Abs("testdata/bump/nothing_changed/golden_output")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	testhelper.RunGit(t, "tag", "c-v1.0.0")

	publishedVersions := map[string]string{"a": "1.0.0", "b": "1.0.0", "c": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
		"c": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}

	err = Bump(t.Context(), cfg, true, "", "")
	if err != nil {
		t.Fatalf("Bump failed: %v", err)
	}

	if err := yaml.Write("librarian.yaml", cfg, cfg.CopyrightYear); err != nil {
		t.Fatal(err)
	}

	compareDirWithGolden(t, goldenDir)
}

func TestBump_APIChange(t *testing.T) {
	testhelper.RequireCommand(t, "dart")
	testhelper.RequireCommand(t, "git")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	goldenDir, err := filepath.Abs("testdata/bump/api_change/golden_output")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	testhelper.RunGit(t, "tag", "c-v1.0.0")

	// Now make a commit with changes to package a.
	appendToFile(t, "generated/a/lib.dart", []byte("const a = 5;\n"))
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: added new value", ".")

	publishedVersions := map[string]string{"a": "1.0.0", "b": "1.0.0", "c": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	// Since the API surfaces didn't change, dart-apitool will report that the versions do not
	// need to be bumped.
	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.1.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
		"c": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}

	err = Bump(t.Context(), cfg, true, "", "")
	if err != nil {
		t.Fatalf("Bump failed: %v", err)
	}

	if err := yaml.Write("librarian.yaml", cfg, cfg.CopyrightYear); err != nil {
		t.Fatal(err)
	}

	compareDirWithGolden(t, goldenDir)
}

func TestBump_FileChanged_APIUnchanged(t *testing.T) {
	testhelper.RequireCommand(t, "dart")
	testhelper.RequireCommand(t, "git")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	goldenDir, err := filepath.Abs("testdata/bump/file_changed_api_unchanged/golden_output")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	testhelper.RunGit(t, "tag", "c-v1.0.0")

	// Now make a commit with changes to package a.
	appendToFile(t, "generated/a/lib.dart", []byte("// library a: new fix\n"))
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "fix: generator bug", ".")

	publishedVersions := map[string]string{"a": "1.0.0", "b": "1.0.0", "c": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	// Since the API surfaces didn't change, dart-apitool will report that the versions do not
	// need to be bumped.
	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
		"c": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}

	err = Bump(t.Context(), cfg, true, "", "")
	if err != nil {
		t.Fatalf("Bump failed: %v", err)
	}

	if err := yaml.Write("librarian.yaml", cfg, cfg.CopyrightYear); err != nil {
		t.Fatal(err)
	}

	compareDirWithGolden(t, goldenDir)
}

func TestBump_UnpublishedLibrary(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	testhelper.RequireCommand(t, "dart")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	goldenDir, err := filepath.Abs("testdata/bump/unpublished_c/golden_output")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")

	// Now make a commit with changes to package c.
	appendToFile(t, "generated/c/lib.dart", []byte("// library c: new changes\n"))
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: added support for c", ".")

	publishedVersions := map[string]string{"a": "1.0.0", "b": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	// responses map only has "a" and "b" but NOT "c"!
	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// The shared input gives c version 1.0.0, but c has never been released in this test.
	i := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool { return lib.Name == "c" })
	cfg.Libraries[i].Version = ""

	err = Bump(t.Context(), cfg, true, "", "")
	if err != nil {
		t.Fatalf("Bump failed: %v", err)
	}

	if err := yaml.Write("librarian.yaml", cfg, cfg.CopyrightYear); err != nil {
		t.Fatal(err)
	}

	compareDirWithGolden(t, goldenDir)
}

func TestBump_UnpublishedLibraryDefaultVersion(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	testhelper.RequireCommand(t, "dart")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	goldenDir, err := filepath.Abs("testdata/bump/unpublished_default_version/golden_output")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")

	// Now make a commit with changes to package c.
	appendToFile(t, "generated/c/lib.dart", []byte("// library c: new changes\n"))
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: added support for c", ".")

	publishedVersions := map[string]string{"a": "1.0.0", "b": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	// responses map only has "a" and "b" but NOT "c"!
	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// The shared input gives c version 1.0.0, but c has never been released in this test.
	i := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool { return lib.Name == "c" })
	cfg.Libraries[i].Version = ""
	cfg.Default.Dart.Version = "0.5.0"

	err = Bump(t.Context(), cfg, true, "", "")
	if err != nil {
		t.Fatalf("Bump failed: %v", err)
	}

	if err := yaml.Write("librarian.yaml", cfg, cfg.CopyrightYear); err != nil {
		t.Fatal(err)
	}

	compareDirWithGolden(t, goldenDir)
}

func TestBump_UnpublishedLibraryWithVersion(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	testhelper.RequireCommand(t, "dart")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	setupMockPubdevServer(t, map[string]string{"a": "1.0.0", "b": "1.0.0"})
	setupFakeApitool(t, map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
	})

	// c is not published, but librarian.yaml has version 1.0.0 for it.
	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := Bump(t.Context(), cfg, true, "", ""); !errors.Is(err, ErrUnpublishedVersion) {
		t.Errorf("Bump() error = %v, want %v", err, ErrUnpublishedVersion)
	}
}

func TestBump_PublishedLibraryWithoutVersion(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	testhelper.RequireCommand(t, "dart")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}
	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	setupMockPubdevServer(t, map[string]string{"a": "1.0.0", "b": "1.0.0", "c": "1.0.0"})
	setupFakeApitool(t, map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.0.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
	})

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// c is published, but librarian.yaml has no version for it.
	i := slices.IndexFunc(cfg.Libraries, func(lib *config.Library) bool { return lib.Name == "c" })
	cfg.Libraries[i].Version = ""

	err = Bump(t.Context(), cfg, true, "", "")
	wantErr := "pub.dev version 1.0.0 does not match librarian.yaml version"
	if err == nil || !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("Bump() error = %v, want error containing %q", err, wantErr)
	}
}

func TestBump_VersionMismatch(t *testing.T) {
	testhelper.RequireCommand(t, "dart")
	testhelper.RequireCommand(t, "git")

	inputDir, err := filepath.Abs("testdata/bump/input")
	if err != nil {
		t.Fatal(err)
	}

	setupRepoFromDir(t, inputDir)
	testhelper.RunGit(t, "tag", "a-v1.0.0")
	testhelper.RunGit(t, "tag", "b-v1.0.0")
	testhelper.RunGit(t, "tag", "c-v1.0.0")

	publishedVersions := map[string]string{"a": "1.1.0", "b": "1.0.0", "c": "1.0.0"}
	setupMockPubdevServer(t, publishedVersions)

	// Set up fake apitool but mock published version of 'a' as 1.1.0 on pubdev,
	// which mismatches the librarian config version (1.0.0).
	apiToolResponses := map[string]packageVersion{
		"a": {needed: "1.0.0", old: "1.1.0"},
		"b": {needed: "1.0.0", old: "1.0.0"},
		"c": {needed: "1.0.0", old: "1.0.0"},
	}
	setupFakeApitool(t, apiToolResponses)

	cfg, err := yaml.Read[config.Config]("librarian.yaml")
	if err != nil {
		t.Fatal(err)
	}

	err = Bump(t.Context(), cfg, true, "", "")
	wantErr := "pub.dev version 1.1.0 does not match librarian.yaml version 1.0.0"
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("expected error containing %q, got %q", wantErr, err.Error())
	}
}

func TestUpdateLibraryVersion(t *testing.T) {
	for _, test := range []struct {
		name       string
		initial    string
		newVersion string
		want       string
	}{
		{
			name: "prerelease",
			initial: `// Copyright 2026 Google LLC

/// The version of the a client library.
const packageVersion = '0.9.0';
`,
			newVersion: "0.9.1",
			want: `// Copyright 2026 Google LLC

/// The version of the a client library.
const packageVersion = '0.9.1';
`,
		},
		{
			name: "release",
			initial: `// Copyright 2026 Google LLC

/// The version of the a client library.
const packageVersion = '1.0.0';
`,
			newVersion: "1.1.0",
			want: `// Copyright 2026 Google LLC

/// The version of the a client library.
const packageVersion = '1.1.0';
`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			srcDir := filepath.Join(tempDir, "lib", "src")
			if err := os.MkdirAll(srcDir, 0755); err != nil {
				t.Fatal(err)
			}
			versionPath := filepath.Join(srcDir, "version.dart")
			if err := os.WriteFile(versionPath, []byte(test.initial), 0644); err != nil {
				t.Fatal(err)
			}

			if err := updateLibraryVersion(tempDir, test.newVersion); err != nil {
				t.Fatalf("updateLibraryVersion failed: %v", err)
			}

			content, err := os.ReadFile(versionPath)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(content); got != test.want {
				t.Errorf("version.dart content mismatch:\ngot:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestUpdateLibraryVersion_NoMatch(t *testing.T) {
	tempDir := t.TempDir()
	srcDir := filepath.Join(tempDir, "lib", "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionPath := filepath.Join(srcDir, "version.dart")
	if err := os.WriteFile(versionPath, []byte("// no version here\n"), 0644); err != nil {
		t.Fatal(err)
	}

	err := updateLibraryVersion(tempDir, "1.1.0")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMaybeBumpLibrary_Offboarded(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected pub.dev request: %s", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(ts.Close)
	oldPubdevAPIURL := pubdevAPIURL
	pubdevAPIURL = ts.URL + "/"
	t.Cleanup(func() {
		pubdevAPIURL = oldPubdevAPIURL
	})

	lib := &config.Library{
		Name:       "offboarded_pkg",
		Version:    "1.2.3",
		Offboarded: true,
	}
	got, err := maybeBumpLibrary(t.Context(), []string{"dep"}, map[string]string{"dep": "2.0.0"}, lib, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("1.2.3", got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestBump_OffboardedLibrary(t *testing.T) {
	testhelper.RequireCommand(t, "git")

	const offboardedPubspecContent = "name: b\nversion: 1.0.0\ndependencies:\n  a: ^1.0.0\n"

	for _, test := range []struct {
		name              string
		offboardedPubspec string
	}{
		{
			name:              "offboarded dependent is not bumped or mutated",
			offboardedPubspec: offboardedPubspecContent,
		},
		{
			name: "offboarded dependent with missing output directory does not fail",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempDir := t.TempDir()
			testhelper.ContinueInNewGitRepository(t, tempDir)
			t.Chdir(tempDir)

			for _, pkg := range []struct {
				name    string
				pubspec string
			}{
				{
					name:    "a",
					pubspec: "name: a\nversion: 1.0.0\n",
				},
				{
					name:    "d",
					pubspec: "name: d\nversion: 1.0.0\ndependencies:\n  a: ^1.0.0\n",
				},
			} {
				pkgDir := filepath.Join("generated", pkg.name)
				if err := os.MkdirAll(filepath.Join(pkgDir, "lib", "src"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(pkgDir, "pubspec.yaml"), []byte(pkg.pubspec), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(pkgDir, "lib", "src", "version.dart"), []byte("const packageVersion = '1.0.0';\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(pkgDir, "lib.dart"), []byte("// initial\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			if test.offboardedPubspec != "" {
				if err := os.MkdirAll(filepath.Join("generated", "b"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join("generated", "b", "pubspec.yaml"), []byte(test.offboardedPubspec), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			testhelper.RunGit(t, "add", ".")
			testhelper.RunGit(t, "commit", "-m", "chore: initial release")
			testhelper.RunGit(t, "tag", "a-v1.0.0")
			testhelper.RunGit(t, "tag", "d-v1.0.0")

			appendToFile(t, filepath.Join("generated", "a", "lib.dart"), []byte("const a = 5;\n"))
			testhelper.RunGit(t, "add", ".")
			testhelper.RunGit(t, "commit", "-m", "feat: add constant")

			setupMockPubdevServer(t, map[string]string{"a": "1.0.0", "d": "1.0.0"})
			setupFakeScript(t, "dart", `#!/bin/bash
if [ "$1" == "pub" ] && [ "$2" == "deps" ] && [ "$3" == "--json" ]; then
	echo '{"packages":[{"name":"a","version":"1.0.0","dependencies":[]},{"name":"b","version":"1.0.0","dependencies":["a"]},{"name":"d","version":"1.0.0","dependencies":["a"]}]}'
fi
`)
			setupFakeApitool(t, map[string]packageVersion{
				"a": {needed: "1.1.0", old: "1.0.0"},
				"d": {needed: "1.0.0", old: "1.0.0"},
			})

			cfg := &config.Config{
				Default: &config.Default{
					Output:    "generated",
					TagFormat: "{name}-v{version}",
					Dart: &config.DartPackage{
						Packages: map[string]string{
							"package:a": "^1.0.0",
						},
					},
				},
				Libraries: []*config.Library{
					{Name: "a", Version: "1.0.0"},
					{Name: "b", Version: "1.0.0", Offboarded: true},
					{Name: "c", Version: "1.0.0", Offboarded: true},
					{Name: "d", Version: "1.0.0"},
				},
			}

			if err := Bump(t.Context(), cfg, true, "", ""); err != nil {
				t.Fatal(err)
			}

			gotVersions := make(map[string]string, len(cfg.Libraries))
			for _, lib := range cfg.Libraries {
				gotVersions[lib.Name] = lib.Version
			}
			wantVersions := map[string]string{
				"a": "1.1.0",
				"b": "1.0.0",
				"c": "1.0.0",
				"d": "1.0.1",
			}
			if diff := cmp.Diff(wantVersions, gotVersions); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}

			gotDepPubspec, err := os.ReadFile(filepath.Join("generated", "d", "pubspec.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			wantDepPubspec := "name: d\nversion: 1.0.1\ndependencies:\n  a: ^1.1.0\n"
			if diff := cmp.Diff(wantDepPubspec, string(gotDepPubspec)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}

			if test.offboardedPubspec != "" {
				gotOffboardedPubspec, err := os.ReadFile(filepath.Join("generated", "b", "pubspec.yaml"))
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(test.offboardedPubspec, string(gotOffboardedPubspec)); diff != "" {
					t.Errorf("mismatch (-want +got):\n%s", diff)
				}
				if _, err := os.Stat(filepath.Join("generated", "b", "CHANGELOG.md")); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("expected no CHANGELOG.md for offboarded package b, got err = %v", err)
				}
			}
		})
	}
}

func setupRepoFromDir(t *testing.T, sourceDir string) {
	t.Helper()

	absSourceDir, err := filepath.Abs(sourceDir)
	if err != nil {
		t.Fatal(err)
	}

	remoteDir := testhelper.SetupRepoWithChange(t, "release-2001-02-03")
	if err := command.Run(t.Context(), command.Git, "-C", remoteDir, "config", "receive.denyCurrentBranch", "ignore"); err != nil {
		t.Fatal(err)
	}
	testhelper.CloneRepository(t, remoteDir)

	copyDir(t, absSourceDir, ".")

	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "feat: added files from template", ".")
	testhelper.RunGit(t, "push", config.RemoteUpstream, config.BranchMain)
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func compareDirWithGolden(t *testing.T, goldenDir string) {
	t.Helper()

	absGoldenDir, err := filepath.Abs(goldenDir)
	if err != nil {
		t.Fatal(err)
	}

	err = filepath.WalkDir(absGoldenDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".dart_tool" {
				return filepath.SkipDir
			}
			return nil
		}

		relPath, err := filepath.Rel(absGoldenDir, path)
		if err != nil {
			return err
		}

		gotBytes, err := os.ReadFile(relPath)
		if err != nil {
			t.Errorf("expected file %s is missing in output: %v", relPath, err)
			return nil
		}

		wantBytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if got, want := strings.TrimSpace(string(gotBytes)), strings.TrimSpace(string(wantBytes)); got != want {
			t.Errorf("file %s content mismatch:\ngot:\n%s\nwant:\n%s", relPath, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type packageVersion struct {
	needed string
	old    string
}

func setupFakeApitool(t *testing.T, responses map[string]packageVersion) {
	t.Helper()

	var script strings.Builder
	script.WriteString(`#!/bin/bash
report_file=""
pkg_name=""
while [ $# -gt 0 ]; do
  if [ "$1" == "--report-file-path" ]; then
    report_file="$2"
    shift
  elif [[ "$1" == pub://* ]]; then
    pkg_name="${1#pub://}"
  fi
  shift
done

if [ -n "$report_file" ]; then
`)

	first := true
	for pkg, res := range responses {
		if first {
			fmt.Fprintf(&script, "  if [ \"$pkg_name\" == %q ]; then\n", pkg)
			first = false
		} else {
			fmt.Fprintf(&script, "  elif [ \"$pkg_name\" == %q ]; then\n", pkg)
		}
		fmt.Fprintf(&script, "    echo '{\"version\": {\"needed\": %q, \"old\": %q}}' > \"$report_file\"\n", res.needed, res.old)
	}
	if !first {
		script.WriteString("  else\n")
		script.WriteString("    echo \"Package not available\" >&2\n")
		script.WriteString("    exit 1\n")
		script.WriteString("  fi\n")
	} else {
		script.WriteString("  echo \"Package not available\" >&2\n")
		script.WriteString("  exit 1\n")
	}
	script.WriteString("fi\n")

	setupFakeScript(t, "dart-apitool", script.String())
}

func appendToFile(t *testing.T, filename string, content []byte) {
	t.Helper()
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Write(content); err != nil {
		t.Fatal(err)
	}
}
