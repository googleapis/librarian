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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/yaml"
)

const (
	cppMetadataRepo             = "googleapis/google-cloud-cpp"
	cppMetadataDistributionName = "google-cloud-cpp"
	cppMetadataLibraryType      = "GAPIC_AUTO"
	cppMetadataDocsURLPrefix    = "https://cloud.google.com/cpp/docs/reference/"
	cppMetadataDocsURLSuffix    = "/latest"
)

var issueTrackerRE = regexp.MustCompile(`^(https://issuetracker\.google\.com/issues).*[^a-z]component=([0-9]*).*$`)

type serviceConfigYAML struct {
	Name          string                    `yaml:"name"`
	Title         string                    `yaml:"title"`
	APIs          []*serviceAPIYAML         `yaml:"apis"`
	Documentation *serviceDocumentationYAML `yaml:"documentation"`
	Publishing    *servicePublishingYAML    `yaml:"publishing"`
}

type serviceAPIYAML struct {
	Name string `yaml:"name"`
}

type serviceDocumentationYAML struct {
	Summary string `yaml:"summary"`
}

type servicePublishingYAML struct {
	DocumentationURI string                       `yaml:"documentation_uri"`
	NewIssueURI      string                       `yaml:"new_issue_uri"`
	APIShortName     string                       `yaml:"api_short_name"`
	LibrarySettings  []*serviceLibrarySettingYAML `yaml:"library_settings"`
}

type serviceLibrarySettingYAML struct {
	Version     string `yaml:"version"`
	LaunchStage string `yaml:"launch_stage"`
}

type serviceYAMLMetadata struct {
	Title            string
	Name             string
	Description      string
	APIs             []string
	DocumentationURI string
	IssueTracker     string
	APIShortName     string
	LibrarySettings  []*serviceLibrarySettingYAML
}

// repoMetadata fields are ordered alphabetically by JSON key to match
// nlohmann::json::dump(4) output byte-for-byte.
type repoMetadata struct {
	APIID                string `json:"api_id"`
	APIShortname         string `json:"api_shortname"`
	ClientDocumentation  string `json:"client_documentation"`
	DistributionName     string `json:"distribution_name"`
	IssueTracker         string `json:"issue_tracker"`
	Language             string `json:"language"`
	LibraryType          string `json:"library_type"`
	NamePretty           string `json:"name_pretty"`
	ProductDocumentation string `json:"product_documentation"`
	ReleaseLevel         string `json:"release_level"`
	Repo                 string `json:"repo"`
	RequiresBilling      bool   `json:"requires_billing"`
}

func loadServiceYAMLMetadata(yamlPath string) (*serviceYAMLMetadata, error) {
	if strings.TrimSpace(yamlPath) == "" {
		return nil, nil
	}
	parsed, err := yaml.Read[serviceConfigYAML](yamlPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading service config YAML %q: %w", yamlPath, err)
	}
	meta := &serviceYAMLMetadata{
		Title: parsed.Title,
		Name:  parsed.Name,
	}
	for _, a := range parsed.APIs {
		if a != nil && a.Name != "" {
			meta.APIs = append(meta.APIs, a.Name)
		}
	}
	if parsed.Documentation != nil {
		meta.Description = parsed.Documentation.Summary
	}
	if parsed.Publishing != nil {
		meta.DocumentationURI = parsed.Publishing.DocumentationURI
		meta.APIShortName = parsed.Publishing.APIShortName
		meta.LibrarySettings = parsed.Publishing.LibrarySettings
		if parsed.Publishing.NewIssueURI != "" {
			meta.IssueTracker = rewriteIssueTrackerURI(parsed.Publishing.NewIssueURI)
		}
	}
	return meta, nil
}

func rewriteIssueTrackerURI(uri string) string {
	if match := issueTrackerRE.FindStringSubmatch(uri); match != nil {
		return match[1] + "?q=componentid:" + match[2] + "%20status=open"
	}
	return uri
}

func buildRepoMetadata(library *config.Library, svc *config.CppService, productPath string, meta *serviceYAMLMetadata) (*repoMetadata, bool, error) {
	if svc == nil || svc.OmitRepoMetadata || meta == nil {
		return nil, false, nil
	}
	if meta.DocumentationURI == "" || meta.IssueTracker == "" {
		return nil, false, nil
	}
	libDir, err := libraryBaseDir(library, productPath)
	if err != nil {
		return nil, false, err
	}
	releaseLevel := "stable"
	if svc.Experimental {
		releaseLevel = "preview"
	}
	apiShortname, _, _ := strings.Cut(meta.Name, ".")
	return &repoMetadata{
		APIID:                meta.Name,
		APIShortname:         apiShortname,
		ClientDocumentation:  cppMetadataDocsURLPrefix + path.Base(libDir) + cppMetadataDocsURLSuffix,
		DistributionName:     cppMetadataDistributionName,
		IssueTracker:         meta.IssueTracker,
		Language:             config.LanguageCpp,
		LibraryType:          cppMetadataLibraryType,
		NamePretty:           meta.Title,
		ProductDocumentation: meta.DocumentationURI,
		ReleaseLevel:         releaseLevel,
		Repo:                 cppMetadataRepo,
		RequiresBilling:      true,
	}, true, nil
}

func writeRepoMetadata(productPath string, meta *repoMetadata) error {
	if err := validatePathWithinRoot(".", path.Join(productPath, ".repo-metadata.json")); err != nil {
		return err
	}
	dir := filepath.FromSlash(productPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating metadata directory %q: %w", dir, err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(meta); err != nil {
		return fmt.Errorf("encoding repo metadata for %q: %w", productPath, err)
	}
	dest := filepath.Join(dir, ".repo-metadata.json")
	if err := os.WriteFile(dest, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("writing repo metadata %q: %w", dest, err)
	}
	return nil
}
