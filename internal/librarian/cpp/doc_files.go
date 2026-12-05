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

package cpp

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/googleapis/librarian/internal/config"
)

var (
	//go:embed templates/*.dox.gotmpl
	docTemplatesFS embed.FS

	docTemplates = template.Must(template.New("").ParseFS(docTemplatesFS, "templates/*.dox.gotmpl"))

	docTemplateFiles = []struct {
		templateName string
		outputName   string
	}{
		{"environment-variables.dox.gotmpl", "environment-variables.dox"},
		{"override-authentication.dox.gotmpl", "override-authentication.dox"},
		{"override-endpoint.dox.gotmpl", "override-endpoint.dox"},
		{"override-universe-domain.dox.gotmpl", "override-universe-domain.dox"},
		{"override-retry-policies.dox.gotmpl", "override-retry-policies.dox"},
		{"options.dox.gotmpl", "options.dox"},
	}
)

type docTemplateData struct {
	Library      string
	OptionsGroup string
	Title        string
}

func writeDocFiles(library *config.Library, productPath string, meta *serviceYAMLMetadata) error {
	libDir, err := libraryBaseDir(library, productPath)
	if err != nil {
		return err
	}
	title := ""
	if meta != nil {
		title = meta.Title
	}
	data := docTemplateData{
		Library:      path.Base(libDir),
		OptionsGroup: strings.ReplaceAll(libDir, "/", "-") + "-options",
		Title:        title,
	}

	docDirSlash := path.Join(libDir, "doc")
	if err := validatePathWithinRoot(".", docDirSlash); err != nil {
		return err
	}
	for _, spec := range docTemplateFiles {
		if err := validatePathWithinRoot(".", path.Join(docDirSlash, spec.outputName)); err != nil {
			return err
		}
	}

	docDir := filepath.FromSlash(docDirSlash)
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		return fmt.Errorf("creating doc directory %q: %w", docDir, err)
	}
	for _, spec := range docTemplateFiles {
		var buf bytes.Buffer
		if err := docTemplates.ExecuteTemplate(&buf, spec.templateName, data); err != nil {
			return fmt.Errorf("rendering doc template %q: %w", spec.templateName, err)
		}
		dest := filepath.Join(docDir, spec.outputName)
		if err := os.WriteFile(dest, buf.Bytes(), 0o644); err != nil {
			return fmt.Errorf("writing doc file %q: %w", dest, err)
		}
	}
	return nil
}

// libraryBaseDir returns the cleaned relative slash path for the library root
// directory, falling back to productPath when library.Output is empty.
func libraryBaseDir(library *config.Library, productPath string) (string, error) {
	if library != nil && strings.TrimSpace(library.Output) != "" {
		return validateRelativePath(library.Output)
	}
	return validateRelativePath(productPath)
}
