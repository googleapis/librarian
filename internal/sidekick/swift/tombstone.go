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
	"path/filepath"
	"time"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

var errEmptyLibraryName = errors.New("swift tombstone requires a non-empty library name")

type tombstoneView struct {
	CopyrightYear   string
	BoilerPlate     []string
	LibraryName     string
	PackageRepoName string
	Version         string
	Title           string
}

// GenerateTombstone generates a minimal, zero-dependency tombstone Swift
// package for an offboarded library without reading upstream API
// specifications.
func GenerateTombstone(ctx context.Context, outdir string, library *config.Library) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	libraryName := ResolveLibraryName(library)
	if libraryName == "" {
		return errEmptyLibraryName
	}
	packageRepoName := PackageRepoName(outdir, library, cmp.Or(library.Name, libraryName))
	if library.Swift != nil && library.Swift.PackageNameOverride != "" {
		packageRepoName = PackageRepoName("", nil, library.Swift.PackageNameOverride)
	}
	view := &tombstoneView{
		CopyrightYear:   cmp.Or(library.CopyrightYear, fmt.Sprintf("%04d", time.Now().Year())),
		BoilerPlate:     license.HeaderBulk(),
		LibraryName:     libraryName,
		PackageRepoName: packageRepoName,
		Version:         cmp.Or(library.Version, "0.0.0"),
		Title:           cmp.Or(library.TitleOverride, library.Name, libraryName),
	}
	files := []language.GeneratedFile{
		{
			TemplatePath: "templates/tombstone/.spi.yml.gotmpl",
			OutputPath:   ".spi.yml",
		},
		{
			TemplatePath: "templates/tombstone/Package.swift.gotmpl",
			OutputPath:   "Package.swift",
		},
		{
			TemplatePath: "templates/tombstone/README.md.gotmpl",
			OutputPath:   "README.md",
		},
		{
			TemplatePath: "templates/tombstone/Index.md.gotmpl",
			OutputPath:   filepath.Join("Sources", libraryName, libraryName+".docc", "Index.md"),
		},
		{
			TemplatePath: "templates/version/version.swift.gotmpl",
			OutputPath:   filepath.Join("Sources", libraryName, "PackageVersion.swift"),
		},
	}
	for _, gen := range files {
		if err := parsedTemplates.GenerateElement(outdir, view, gen); err != nil {
			return err
		}
	}
	return nil
}
