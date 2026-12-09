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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateTombstone(t *testing.T) {
	currentYear := fmt.Sprintf("%04d", time.Now().Year())
	for _, test := range []struct {
		name            string
		dirName         string
		library         *config.Library
		wantLibraryName string
		wantPackageRepo string
		wantTitle       string
		wantVersion     string
		wantYear        string
	}{
		{
			name:    "standard library without overrides",
			dirName: "swift-google-cloud-tpu-v2",
			library: &config.Library{
				Name:          "google-cloud-tpu-v2",
				Version:       "0.7.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
			wantLibraryName: "GoogleCloudTpuV2",
			wantPackageRepo: "swift-google-cloud-tpu-v2",
			wantTitle:       "google-cloud-tpu-v2",
			wantVersion:     "0.7.0",
			wantYear:        "2026",
		},
		{
			name:    "with library name and title overrides",
			dirName: "swift-google-cloud-beyondcorp-appconnections-v1",
			library: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.8.0",
				CopyrightYear: "2025",
				TitleOverride: "BeyondCorp AppConnections API",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
				},
			},
			wantLibraryName: "GoogleCloudBeyondCorpAppConnectionsV1",
			wantPackageRepo: "swift-google-cloud-beyondcorp-appconnections-v1",
			wantTitle:       "BeyondCorp AppConnections API",
			wantVersion:     "0.8.0",
			wantYear:        "2025",
		},
		{
			name:    "with package name override",
			dirName: "swift-grafeas-v1",
			library: &config.Library{
				Name:          "grafeas-v1",
				Version:       "2.0.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleGrafeasV1",
					PackageNameOverride: "google-grafeas-v1",
				},
			},
			wantLibraryName: "GoogleGrafeasV1",
			wantPackageRepo: "swift-google-grafeas-v1",
			wantTitle:       "grafeas-v1",
			wantVersion:     "2.0.0",
			wantYear:        "2026",
		},
		{
			name:    "empty version and copyright year fallbacks",
			dirName: "custom-dir",
			library: &config.Library{
				Name:       "google-showcase-v1beta1",
				Offboarded: true,
			},
			wantLibraryName: "GoogleShowcaseV1Beta1",
			wantPackageRepo: "swift-google-showcase-v1beta1",
			wantTitle:       "google-showcase-v1beta1",
			wantVersion:     "0.0.0",
			wantYear:        currentYear,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := filepath.Join(t.TempDir(), test.dirName)
			if err := GenerateTombstone(t.Context(), outDir, test.library); err != nil {
				t.Fatal(err)
			}

			indexPath := fmt.Sprintf("Sources/%s/%s.docc/Index.md", test.wantLibraryName, test.wantLibraryName)
			versionPath := fmt.Sprintf("Sources/%s/PackageVersion.swift", test.wantLibraryName)
			wantPaths := []string{".spi.yml", "Package.swift", "README.md", indexPath, versionPath}
			slices.Sort(wantPaths)
			gotPaths := listRelativeFiles(t, outDir)
			if diff := cmp.Diff(wantPaths, gotPaths); diff != "" {
				t.Fatalf("generated file list mismatch (-want +got):\n%s", diff)
			}
			for _, rel := range wantPaths {
				stat, err := os.Stat(filepath.Join(outDir, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatal(err)
				}
				if stat.Mode().Perm()|0o666 != 0o666 {
					t.Errorf("generated file %s should be non-executable: %o", rel, stat.Mode())
				}
			}

			spiYML := testhelper.ReadFile(t, outDir, ".spi.yml")
			testhelper.CheckContains(t, ".spi.yml", spiYML,
				"# Copyright "+test.wantYear+" Google LLC",
				"- "+test.wantLibraryName,
			)

			pkgSwift := testhelper.ReadFile(t, outDir, "Package.swift")
			testhelper.CheckContains(t, "Package.swift", pkgSwift,
				"// Copyright "+test.wantYear+" Google LLC",
				fmt.Sprintf("name: %q", test.wantLibraryName),
			)
			testhelper.CheckNotContains(t, "Package.swift", pkgSwift, "dependencies:")

			readme := testhelper.ReadFile(t, outDir, "README.md")
			testhelper.CheckContains(t, "README.md", readme,
				test.wantTitle,
				test.wantPackageRepo,
				"This service is decommissioned.",
			)

			indexMD := testhelper.ReadFile(t, outDir, filepath.FromSlash(indexPath))
			testhelper.CheckContains(t, indexPath, indexMD,
				"``"+test.wantLibraryName+"``",
				"This service has been decommissioned.",
			)

			pkgVersion := testhelper.ReadFile(t, outDir, filepath.FromSlash(versionPath))
			testhelper.CheckContains(t, versionPath, pkgVersion,
				"// Copyright "+test.wantYear+" Google LLC",
				fmt.Sprintf("static let version: Swift.String = %q", test.wantVersion),
			)
		})
	}
}

func TestGenerateTombstone_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		library *config.Library
		wantErr error
	}{
		{
			name:    "nil library",
			library: nil,
			wantErr: errEmptyLibraryName,
		},
		{
			name:    "empty library name",
			library: &config.Library{Offboarded: true},
			wantErr: errEmptyLibraryName,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotErr := GenerateTombstone(t.Context(), t.TempDir(), test.library)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("GenerateTombstone() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestGenerateTombstone_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	library := &config.Library{Name: "google-cloud-tpu-v2", Offboarded: true}
	gotErr := GenerateTombstone(ctx, t.TempDir(), library)
	if !errors.Is(gotErr, context.Canceled) {
		t.Errorf("GenerateTombstone() error = %v, want %v", gotErr, context.Canceled)
	}
}

func TestGenerateTombstone_SwiftBuildAndFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("slow test: compiles swift tombstone package")
	}
	testhelper.RequireCommand(t, "swift")
	testhelper.RequireCommand(t, "swift-format")

	for _, test := range []struct {
		name    string
		library *config.Library
	}{
		{
			name: "standard library",
			library: &config.Library{
				Name:          "google-cloud-tpu-v2",
				Version:       "0.8.0",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
		},
		{
			name: "long library name requiring line wrapping",
			library: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "0.8.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := filepath.Join(t.TempDir(), "swift-"+test.library.Name)
			if err := GenerateTombstone(t.Context(), outDir, test.library); err != nil {
				t.Fatal(err)
			}

			formatCmd := exec.CommandContext(t.Context(), "swift-format", "format", "--in-place", "--recursive", outDir)
			if out, err := formatCmd.CombinedOutput(); err != nil {
				t.Fatalf("swift-format format failed: %v\n%s", err, out)
			}

			lintCmd := exec.CommandContext(t.Context(), "swift-format", "lint", "--strict", "-r", filepath.Join(outDir, "Sources"), filepath.Join(outDir, "Package.swift"))
			if out, err := lintCmd.CombinedOutput(); err != nil {
				t.Fatalf("swift-format lint --strict failed: %v\n%s", err, out)
			}

			buildArgs := []string{"build", "--package-path", outDir, "-Xswiftc", "-warnings-as-errors"}
			if _, err := os.Stat("/usr/bin/gcc"); err == nil {
				buildArgs = append(buildArgs, "-Xcc", "--gcc-toolchain=/usr", "-Xcxx", "--gcc-toolchain=/usr")
			}
			buildCmd := exec.CommandContext(t.Context(), "swift", buildArgs...)
			if out, err := buildCmd.CombinedOutput(); err != nil {
				t.Fatalf("swift %v failed: %v\n%s", buildArgs, err, out)
			}
		})
	}
}

func listRelativeFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}
