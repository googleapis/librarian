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
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/googleapis/librarian/internal/semver"

	"github.com/googleapis/librarian/internal/testhelper"
)

func TestShouldBumpManifestVersionSuccess(t *testing.T) {
	const tag = "manifest-version-update-success"
	testhelper.RequireCommand(t, "git")
	testhelper.SetupForVersionBump(t, tag)

	name := path.Join("src", "storage", "Cargo.toml")
	contents, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(contents), "\n")
	idx := slices.IndexFunc(lines, func(a string) bool { return strings.HasPrefix(a, "version ") })
	if idx == -1 {
		t.Fatalf("expected a line starting with `version ` in %v", lines)
	}
	lines[idx] = `version = "2.3.4"`
	if err := os.WriteFile(name, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "commit", "-m", "updated version", ".")

	needsBump, err := shouldBumpManifestVersion(t.Context(), "git", tag, name)
	if err != nil {
		t.Fatal(err)
	}
	if needsBump {
		t.Errorf("expected no need for a bump for %s", name)
	}
}

func TestShouldBumpManifestVersionNewCrate(t *testing.T) {
	const tag = "manifest-version-update-new-crate"
	testhelper.RequireCommand(t, "git")
	testhelper.SetupForVersionBump(t, tag)

	testhelper.AddCrate(t, path.Join("src", "new"), "google-cloud-new")
	testhelper.RunGit(t, "add", ".")
	testhelper.RunGit(t, "commit", "-m", "new crate", ".")
	name := path.Join("src", "new", "Cargo.toml")

	needsBump, err := shouldBumpManifestVersion(t.Context(), "git", tag, name)
	if err != nil {
		t.Fatal(err)
	}
	if needsBump {
		t.Errorf("no changes for new crates")
	}
}

func TestShouldBumpManifestVersionNoChange(t *testing.T) {
	const tag = "manifest-version-update-no-change"
	testhelper.RequireCommand(t, "git")
	testhelper.SetupForVersionBump(t, tag)
	name := path.Join("src", "storage", "Cargo.toml")
	needsBump, err := shouldBumpManifestVersion(t.Context(), "git", tag, name)
	if err != nil {
		t.Fatal(err)
	}
	if !needsBump {
		t.Errorf("expected no change for %s", name)
	}
}

func TestShouldBumpManifestVersionBadDiff(t *testing.T) {
	const tag = "manifest-version-update-success"
	testhelper.RequireCommand(t, "git")
	testhelper.SetupForVersionBump(t, tag)
	name := path.Join("src", "storage", "Cargo.toml")
	if updated, err := shouldBumpManifestVersion(t.Context(), "git", "not-a-valid-tag", name); err == nil {
		t.Errorf("expected an error with an invalid tag, got=%v", updated)
	}
}

func TestShouldBumpManifestVersionWhitespaceOnly(t *testing.T) {
	const tag = "manifest-version-whitespace-only"
	testhelper.RequireCommand(t, "git")
	testhelper.SetupForVersionBump(t, tag)

	name := path.Join("src", "storage", "Cargo.toml")
	contents, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	// Re-align the version line without changing the version value.
	updated := strings.Replace(string(contents), `version = "1.0.0"`, `version                = "1.0.0"`, 1)
	if updated == string(contents) {
		t.Fatalf("expected initial Cargo.toml to contain version = \"1.0.0\", got:\n%s", contents)
	}
	if err := os.WriteFile(name, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	testhelper.RunGit(t, "commit", "-m", "reformat version alignment", ".")

	needsBump, err := shouldBumpManifestVersion(t.Context(), "git", tag, name)
	if err != nil {
		t.Fatal(err)
	}
	if !needsBump {
		t.Errorf("shouldBumpManifestVersion() = false, want true for whitespace-only version change")
	}
}

func TestShouldBumpManifestVersionMultiSection(t *testing.T) {
	testhelper.RequireCommand(t, "git")
	for _, test := range []struct {
		name     string
		initial  string
		modified string
		wantBump bool
	}{
		{
			name: "package version reformatted and dependency version changed",
			initial: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.foo]
version = "0.1.0"
`,
			modified: `[package]
name                   = "google-cloud-storage"
version                = "1.0.0"
edition                = "2021"

[dependencies.foo]
version = "0.2.0"
`,
			wantBump: true,
		},
		{
			name: "package version untouched and dependency version changed",
			initial: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.foo]
version = "0.1.0"
`,
			modified: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.foo]
version = "0.2.0"
`,
			wantBump: true,
		},
		{
			name: "package version untouched and dependency section added",
			initial: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"
`,
			modified: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.bar]
version = "0.2.0"
`,
			wantBump: true,
		},
		{
			name: "package version bumped and dependency version changed",
			initial: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.foo]
version = "0.1.0"
`,
			modified: `[package]
name                   = "google-cloud-storage"
version                = "2.0.0"
edition                = "2021"

[dependencies.foo]
version = "0.2.0"
`,
			wantBump: false,
		},
		{
			name: "tombstone removes dependencies and reformats package without version bump",
			initial: `[package]
name    = "google-cloud-storage"
version = "1.0.0"
edition = "2021"

[dependencies.foo]
version = "0.1.0"
`,
			modified: `[package]
name                   = "google-cloud-storage"
version                = "1.0.0"
description            = "Google Cloud Client Libraries for Rust - google-cloud-storage (Decommissioned)"
edition.workspace      = true

[lints]
workspace = true
`,
			wantBump: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			const tag = "v1.0.0"
			dir := t.TempDir()
			testhelper.ContinueInNewGitRepository(t, dir)
			manifest := path.Join("src", "storage", "Cargo.toml")
			if err := os.MkdirAll(path.Dir(manifest), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(manifest, []byte(test.initial), 0o644); err != nil {
				t.Fatal(err)
			}
			testhelper.RunGit(t, "add", ".")
			testhelper.RunGit(t, "commit", "-m", "initial")
			testhelper.RunGit(t, "tag", tag)

			if err := os.WriteFile(manifest, []byte(test.modified), 0o644); err != nil {
				t.Fatal(err)
			}
			testhelper.RunGit(t, "commit", "-am", "update manifest")

			got, err := shouldBumpManifestVersion(t.Context(), "git", tag, manifest)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.wantBump {
				t.Errorf("shouldBumpManifestVersion() = %v, want %v", got, test.wantBump)
			}
		})
	}
}

func TestUpdateCargoVersion(t *testing.T) {
	content := "[package]\nname = \"test-crate\"\nversion = \"1.0.0\"\n"
	filePath := setupTestCargoFile(t, content)
	newVersion, err := semver.Parse("2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := updateCargoVersion(filePath, newVersion); err != nil {
		t.Fatal(err)
	}
	updatedContent, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}
	expected := "[package]\nname = \"test-crate\"\nversion                = \"2.0.0\"\n"
	if diff := cmp.Diff(expected, string(updatedContent)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestUpdateCargoVersion_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		content string
		wantErr error
	}{
		{
			name:    "no version field",
			content: "[package]\nname = \"test-crate\"\n",
			wantErr: ErrNoVersionField,
		},
		{
			name:    "file not found",
			content: "",
			wantErr: fs.ErrNotExist,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			filePath := setupTestCargoFile(t, test.content)
			newVersion, _ := semver.Parse("2.0.0")
			err := updateCargoVersion(filePath, newVersion)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("updateCargoVersion() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestUpdateWorkspaceVersion(t *testing.T) {
	for _, test := range []struct {
		name      string
		content   string
		crateName string
		want      string
	}{
		{
			name:      "success",
			content:   "[workspace.dependencies]\ntest-crate = { version = \"1.0.0\", path = \"src/test-crate\" }\n",
			crateName: "test-crate",
			want:      "[workspace.dependencies]\ntest-crate = { version = \"2.0.0\", path = \"src/test-crate\" }\n",
		},
		{
			name:      "no-op",
			content:   "[workspace.dependencies]\nother-crate = { version = \"1.0.0\", path = \"src/other-crate\" }\n",
			crateName: "test-crate",
			want:      "[workspace.dependencies]\nother-crate = { version = \"1.0.0\", path = \"src/other-crate\" }\n",
		},
		{
			name:      "renamed dependency",
			content:   "[workspace.dependencies]\nwkt = { version = \"1.0.0\", package = \"google-cloud-wkt\" }\n",
			crateName: "google-cloud-wkt",
			want:      "[workspace.dependencies]\nwkt = { version = \"2.0.0\", package = \"google-cloud-wkt\" }\n",
		},
		{
			name:      "renamed dependency reverse order",
			content:   "[workspace.dependencies]\nwkt = { package = \"google-cloud-wkt\", version = \"1.0.0\" }\n",
			crateName: "google-cloud-wkt",
			want:      "[workspace.dependencies]\nwkt = { package = \"google-cloud-wkt\", version = \"2.0.0\" }\n",
		},
		{
			name:      "prefix crate name no-op",
			content:   "[workspace.dependencies]\nwkt-types = { version = \"1.0.0\" }\n",
			crateName: "wkt",
			want:      "[workspace.dependencies]\nwkt-types = { version = \"1.0.0\" }\n",
		},
		{
			name:      "prefix package name no-op",
			content:   "[workspace.dependencies]\nfoo = { version = \"1.0.0\", package = \"google-cloud-wkt-types\" }\n",
			crateName: "google-cloud-wkt",
			want:      "[workspace.dependencies]\nfoo = { version = \"1.0.0\", package = \"google-cloud-wkt-types\" }\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			filePath := setupTestCargoFile(t, test.content)
			newVersion, _ := semver.Parse("2.0.0")
			if err := updateWorkspaceVersion(filePath, test.crateName, newVersion); err != nil {
				t.Fatal(err)
			}
			updatedContent, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(updatedContent)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUpdateWorkspaceVersion_Error(t *testing.T) {
	newVersion, _ := semver.Parse("2.0.0")
	err := updateWorkspaceVersion("non-existent-file", "test-crate", newVersion)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("updateWorkspaceVersion() error = %v, wantErr %v", err, fs.ErrNotExist)
	}
}

func setupTestCargoFile(t *testing.T, content string) string {
	t.Helper()
	if content == "" {
		return "non-existent-file"
	}
	dir := t.TempDir()
	filePath := path.Join(dir, "Cargo.toml")
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return filePath
}
