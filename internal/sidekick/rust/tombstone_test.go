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

package rust

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/language"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestGenerateTombstone(t *testing.T) {
	for _, test := range []struct {
		name          string
		library       *config.Library
		wantTitle     string
		wantCargo     []string
		unwantedCargo []string
	}{
		{
			name: "default title",
			library: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "1.16.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
			wantTitle: "google-cloud-beyondcorp-appconnections-v1",
			wantCargo: []string{
				`name                   = "google-cloud-beyondcorp-appconnections-v1"`,
				`version                = "1.16.0"`,
				`(Decommissioned)`,
			},
			unwantedCargo: []string{"[dependencies]", "publish"},
		},
		{
			name: "title override",
			library: &config.Library{
				Name:          "google-cloud-timeseriesinsights-v1",
				Version:       "2.0.0",
				CopyrightYear: "2025",
				TitleOverride: "Timeseries Insights API",
				Offboarded:    true,
			},
			wantTitle: "Timeseries Insights API",
			wantCargo: []string{
				`name                   = "google-cloud-timeseriesinsights-v1"`,
				`version                = "2.0.0"`,
				`Timeseries Insights API (Decommissioned)`,
			},
			unwantedCargo: []string{"[dependencies]", "publish"},
		},
		{
			name: "skip release emits publish false",
			library: &config.Library{
				Name:          "google-cloud-showcase-v1beta1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				SkipRelease:   true,
			},
			wantTitle: "google-cloud-showcase-v1beta1",
			wantCargo: []string{
				`name                   = "google-cloud-showcase-v1beta1"`,
				`version                = "1.0.0"`,
				`(Decommissioned)`,
				`publish                = false`,
			},
			unwantedCargo: []string{"[dependencies]"},
		},
		{
			name: "empty version defaults to 0.0.0 and publish false",
			library: &config.Library{
				Name:          "google-cloud-unreleased-v1",
				CopyrightYear: "2026",
				Offboarded:    true,
			},
			wantTitle: "google-cloud-unreleased-v1",
			wantCargo: []string{
				`name                   = "google-cloud-unreleased-v1"`,
				`version                = "0.0.0"`,
				`(Decommissioned)`,
				`publish                = false`,
			},
			unwantedCargo: []string{"[dependencies]"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			if err := GenerateTombstone(t.Context(), outDir, test.library); err != nil {
				t.Fatal(err)
			}

			gotFiles := listFiles(t, outDir)
			wantFiles := []string{"Cargo.toml", "README.md", filepath.Join("src", "lib.rs")}
			if diff := cmp.Diff(wantFiles, gotFiles); diff != "" {
				t.Errorf("generated files mismatch (-want +got):\n%s", diff)
			}

			gotCargo := testhelper.ReadFile(t, outDir, "Cargo.toml")
			testhelper.CheckContains(t, "Cargo.toml", gotCargo, test.wantCargo...)
			testhelper.CheckNotContains(t, "Cargo.toml", gotCargo, test.unwantedCargo...)

			gotRead := testhelper.ReadFile(t, outDir, "README.md")
			testhelper.CheckContains(t, "README.md", gotRead, test.wantTitle, "This service is decommissioned.")

			gotLib := testhelper.ReadFile(t, outDir, "src", "lib.rs")
			testhelper.CheckContains(t, "src/lib.rs", gotLib, test.wantTitle, "This service has been decommissioned.")
		})
	}
}

func TestGenerateTombstone_EmptyCopyrightYearFallback(t *testing.T) {
	outDir := t.TempDir()
	lib := &config.Library{
		Name:       "google-cloud-legacy-v1",
		Version:    "1.0.0",
		Offboarded: true,
	}
	if err := GenerateTombstone(t.Context(), outDir, lib); err != nil {
		t.Fatal(err)
	}

	wantYear := fmt.Sprintf("%04d", time.Now().Year())
	gotCargo := testhelper.ReadFile(t, outDir, "Cargo.toml")
	testhelper.CheckContains(t, "Cargo.toml", gotCargo, "# Copyright "+wantYear+" Google LLC\n")

	gotLib := testhelper.ReadFile(t, outDir, "src", "lib.rs")
	testhelper.CheckContains(t, "src/lib.rs", gotLib, "// Copyright "+wantYear+" Google LLC\n")
}

func TestTombstoneTemplatesValidate(t *testing.T) {
	if err := parsedTemplates.Validate(); err != nil {
		t.Fatalf("parsedTemplates.Validate() failed: %v", err)
	}
	got := language.WalkTemplatesDir(templates, "templates/tombstone")
	var gotOutputs []string
	for _, gen := range got {
		gotOutputs = append(gotOutputs, filepath.ToSlash(strings.TrimPrefix(gen.OutputPath, string(filepath.Separator))))
	}
	slices.Sort(gotOutputs)
	wantOutputs := []string{"Cargo.toml", "README.md", "src/lib.rs"}
	if diff := cmp.Diff(wantOutputs, gotOutputs); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestGenerateTombstone_FormatIdempotency(t *testing.T) {
	testhelper.RequireCommand(t, "taplo")
	testhelper.RequireCommand(t, "rustfmt")

	// Matches google-cloud-rust/.taplo.toml formatting settings.
	const taploConfig = `[formatting]
align_entries  = true
column_width   = 120
reorder_arrays = true
`
	for _, test := range []struct {
		name    string
		library *config.Library
	}{
		{
			name: "publishable",
			library: &config.Library{
				Name:          "google-cloud-beyondcorp-appconnections-v1",
				Version:       "1.16.0",
				CopyrightYear: "2025",
				Offboarded:    true,
			},
		},
		{
			name: "not for publication",
			library: &config.Library{
				Name:          "google-cloud-showcase-v1beta1",
				Version:       "1.0.0",
				CopyrightYear: "2026",
				Offboarded:    true,
				SkipRelease:   true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			if err := GenerateTombstone(t.Context(), outDir, test.library); err != nil {
				t.Fatal(err)
			}

			taploCfgPath := filepath.Join(t.TempDir(), ".taplo.toml")
			if err := os.WriteFile(taploCfgPath, []byte(taploConfig), 0o644); err != nil {
				t.Fatal(err)
			}

			cargoPath := filepath.Join(outDir, "Cargo.toml")
			cmd := exec.CommandContext(t.Context(), "taplo", "fmt", "--check", "--config", taploCfgPath, cargoPath)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("taplo fmt --check failed on generated Cargo.toml: %v\n%s", err, out)
			}

			libPath := filepath.Join(outDir, "src", "lib.rs")
			cmd = exec.CommandContext(t.Context(), "rustfmt", "--check", "--edition", "2024", libPath)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("rustfmt --check failed on generated src/lib.rs: %v\n%s", err, out)
			}
		})
	}
}

func TestGenerateTombstone_Error(t *testing.T) {
	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		lib := &config.Library{
			Name:       "google-cloud-beyondcorp-appconnections-v1",
			Version:    "1.16.0",
			Offboarded: true,
		}
		gotErr := GenerateTombstone(ctx, t.TempDir(), lib)
		if !errors.Is(gotErr, context.Canceled) {
			t.Errorf("GenerateTombstone() error = %v, wantErr %v", gotErr, context.Canceled)
		}
	})

	t.Run("nil library", func(t *testing.T) {
		gotErr := GenerateTombstone(t.Context(), t.TempDir(), nil)
		if !errors.Is(gotErr, errNilLibrary) {
			t.Errorf("GenerateTombstone() error = %v, wantErr %v", gotErr, errNilLibrary)
		}
	})
}

func listFiles(t *testing.T, root string) []string {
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
		files = append(files, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}
