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
	"slices"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

type storageAnnotations struct {
	Storage        *api.API
	Control        *api.API
	DefaultHost    string
	ServiceImports []string
	CopyrightYear  string
	PackageVersion string
	BoilerPlate    []string
}

// HasAutoPopulatedFields reports whether any generated method on either the
// Storage or StorageControl service has auto-populated fields.
func (ann *storageAnnotations) HasAutoPopulatedFields() bool {
	for _, model := range []*api.API{ann.Storage, ann.Control} {
		if model == nil {
			continue
		}
		for _, s := range model.Services() {
			if sa, ok := s.Codec().(*serviceAnnotations); ok && sa.HasAutoPopulatedFields() {
				return true
			}
		}
	}
	return false
}

// GenerateStorage generates Swift code for the unified StorageControlClient.
func GenerateStorage(
	ctx context.Context,
	outdir string,
	storageModel *api.API,
	storageModule *config.SwiftModule,
	controlModel *api.API,
	controlModule *config.SwiftModule,
	library *config.Library,
) error {
	storageCodec, err := newCodec(storageModel, library, storageModule, outdir)
	if err != nil {
		return err
	}
	if err := storageCodec.annotateModel(); err != nil {
		return err
	}

	controlCodec, err := newCodec(controlModel, library, controlModule, outdir)
	if err != nil {
		return err
	}
	if err := controlCodec.annotateModel(); err != nil {
		return err
	}

	storageServices := storageModel.Services()
	controlServices := controlModel.Services()

	defaultHost := "storage.googleapis.com"
	for _, s := range controlServices {
		if s.DefaultHost() != "" {
			defaultHost = s.DefaultHost()
			break
		}
	}
	if defaultHost == "storage.googleapis.com" {
		for _, s := range storageServices {
			if s.DefaultHost() != "" {
				defaultHost = s.DefaultHost()
				break
			}
		}
	}

	var serviceImports []string
	importSet := make(map[string]bool)
	for _, services := range [][]*api.Service{storageServices, controlServices} {
		for _, s := range services {
			if sa, ok := s.Codec().(*serviceAnnotations); ok {
				for _, imp := range sa.PublicServiceImports() {
					// StorageControl only defines unified methods for bucket, folder, and IAM operations,
					// none of which expose GoogleWKT types in their public signatures.
					if !importSet[imp] && imp != "GoogleGax" && imp != "GoogleAuth" && imp != "Foundation" && imp != "GoogleWKT" {
						importSet[imp] = true
						serviceImports = append(serviceImports, imp)
					}
				}
			}
		}
	}
	slices.Sort(serviceImports)

	var boilerPlate []string
	if ma, ok := controlModel.Codec().(*modelAnnotations); ok {
		boilerPlate = ma.BoilerPlate
	}

	var copyrightYear, packageVersion string
	if library != nil {
		copyrightYear = library.CopyrightYear
		packageVersion = library.Version
	}

	mergedModel := api.NewAnnotatedAPI(&storageAnnotations{
		Storage:        storageModel,
		Control:        controlModel,
		DefaultHost:    defaultHost,
		ServiceImports: serviceImports,
		CopyrightYear:  copyrightYear,
		PackageVersion: packageVersion,
		BoilerPlate:    boilerPlate,
	})

	generatedFiles := language.WalkTemplatesDir(templates, "templates/storage")
	generatedFiles = append(generatedFiles, language.GeneratedFile{
		TemplatePath: "templates/common/clients.swift.gotmpl",
		OutputPath:   "Clients.swift",
	})
	return parsedTemplates.GenerateFromModel(outdir, mergedModel, generatedFiles)
}
