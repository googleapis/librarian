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
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

// errQuickstartServiceNotFound is returned when the requested quickstart service override is not found.
var errQuickstartServiceNotFound = errors.New("quickstart_service_override not found")

type modelAnnotations struct {
	CopyrightYear    string
	BoilerPlate      []string
	LibraryName      string
	PackageName      string
	PackageRepoName  string
	PackageVersion   string
	MonorepoRoot     string
	DependsOn        map[string]*Dependency
	WktPackage       string
	PerServiceTraits bool
	DefaultTraits    []string
	AllTraits        []*traitDefinition

	// ModulePath is the generated Protobuf module for this package, if the
	// package has one (e.g. "StorageControlProtos").
	ModulePath string

	// LROAnyTypes are the payload types that this package's long-running
	// operations can carry in an `Any`, sorted by type URL.
	//
	// The set is unioned across the services of the package, because the
	// package has a single converter for all of them.
	LROAnyTypes []*lroAnyType

	// LROAnyConverterName is the name of the generated converter for
	// `LROAnyTypes` (e.g. "StorageControlLROAnyConverter").
	LROAnyConverterName string

	// DocLines holds the package description formatted for DocC (`Index.md`),
	// including resolved cross-reference link definitions.
	DocLines []string

	// ReadmeDocLines holds the package description formatted for GitHub
	// Markdown (`README.md`), resolving proto cross-reference links to Swift
	// Package Index URLs and stripping unresolved links to their display text.
	ReadmeDocLines []string

	// QuickstartService is the service used to generate the package-level quickstart sample.
	QuickstartService *api.Service
}

// traitDefinition provides information about each package trait.
//
// In Swift, a library may be configured to generate a package trait
// per-service. Some services depend on request types that are only available if
// other services are enabled. In other words, if the trait for service A is
// defined, then the trait for service B may need to be defined because A uses
// types from B.
type traitDefinition struct {
	// The name of this trait.
	Name string
	// The name of the client class enabled by this trait.
	ClientName string
	// Whether this trait is enabled by default.
	IsDefault bool
	// The set of additional traits enabled by the service's trait.
	EnabledTraits []string
}

// HasDependencies returns true if the package has dependencies on other packages.
//
// The templates use this to omit code that goes unused when the package has no
// dependencies.
func (ann *modelAnnotations) HasDependencies() bool {
	return len(ann.DependsOn) != 0
}

// HasLocalOrRemoteDependencies returns true if any dependency is configured with both URL and Path.
func (ann *modelAnnotations) HasLocalOrRemoteDependencies() bool {
	for _, dep := range ann.DependsOn {
		if dep.IsLocalOrRemote() {
			return true
		}
	}
	return false
}

// EnablesOtherTraits returns true if this service's trait enables other traits too.
func (ann *traitDefinition) EnablesOtherTraits() bool {
	return len(ann.EnabledTraits) != 0
}

// Dependencies returns the list of dependencies for this package.
func (ann *modelAnnotations) Dependencies() []*Dependency {
	deps := slices.Collect(maps.Values(ann.DependsOn))
	slices.SortFunc(deps, func(a, b *Dependency) int { return cmp.Compare(a.Name, b.Name) })
	return deps
}

func (ann *modelAnnotations) HasTraits() bool {
	return len(ann.AllTraits) != 0
}

func (ann *modelAnnotations) HasDefaultTraits() bool {
	return len(ann.DefaultTraits) != 0
}

// HasLROAnyTypes returns true if the package has long-running operations whose
// payload types are generated in it.
func (ann *modelAnnotations) HasLROAnyTypes() bool {
	return len(ann.LROAnyTypes) != 0
}

// HasDocLines returns true if the package description has formatted DocC lines.
func (ann *modelAnnotations) HasDocLines() bool {
	return len(ann.DocLines) > 0
}

// HasReadmeDocLines returns true if the package description has formatted README lines.
func (ann *modelAnnotations) HasReadmeDocLines() bool {
	return len(ann.ReadmeDocLines) > 0
}

// PackageImports returns the list of dependencies for the package as a whole.
//
// This is the model-level counterpart of `serviceAnnotations.ServiceImports`,
// for files that are generated once per package rather than once per service.
// It applies the same filter, and for the same reason: dependencies configured
// in the librarian.yaml file are needed in some files but not others, and
// sometimes only a specific type is imported to minimize clashes.
func (ann *modelAnnotations) PackageImports() []string {
	result := make([]string, 0, len(ann.DependsOn))
	for _, dep := range ann.DependsOn {
		if dep.RequiredByServices {
			continue
		}
		result = append(result, dep.Name)
	}
	slices.Sort(result)
	return result
}

func (c *codec) annotateModel() error {
	annotations := &modelAnnotations{
		CopyrightYear:   c.GenerationYear,
		BoilerPlate:     license.HeaderBulk(),
		LibraryName:     c.LibraryName,
		PackageName:     c.PackageName,
		PackageRepoName: c.PackageRepoName,
		PackageVersion:  c.PackageVersion,
		MonorepoRoot:    c.MonorepoRoot,
		DependsOn:       map[string]*Dependency{},
		WktPackage:      wellKnownSwiftPackage,
		DefaultTraits:   c.DefaultTraits,
		ModulePath:      c.ModulePath,
	}
	if dep, ok := c.ApiPackages[wellKnownProtobufPackage]; ok {
		annotations.WktPackage = dep.Name
	}
	c.Model.SetAnnotations(annotations)
	for _, message := range c.Model.Messages() {
		if err := c.annotateMessage(message, annotations); err != nil {
			return err
		}
	}
	for _, enum := range c.Model.Enums() {
		if err := c.annotateEnum(enum, annotations); err != nil {
			return err
		}
	}
	c.annotateLROAnyFields()
	services := c.Model.Services()
	if c.QuickstartServiceOverride != "" {
		idx := slices.IndexFunc(services, func(s *api.Service) bool {
			clientName := pascalCase(c.ServiceName(s) + "Client")
			return strings.EqualFold(s.Name(), c.QuickstartServiceOverride) ||
				strings.EqualFold(c.ServiceName(s), c.QuickstartServiceOverride) ||
				strings.EqualFold(clientName, c.QuickstartServiceOverride)
		})
		if idx == -1 {
			return fmt.Errorf("%w: %q not found in services for package %q", errQuickstartServiceNotFound, c.QuickstartServiceOverride, c.PackageName)
		}
		annotations.QuickstartService = services[idx]
	} else if c.Model.QuickstartService() != nil {
		annotations.QuickstartService = c.Model.QuickstartService()
	} else if len(services) > 0 {
		annotations.QuickstartService = services[0]
	}
	// The services are annotated last because the annotation assumes messages
	// and enums are already annotated.
	allTraits := make([]*traitDefinition, 0, len(services))
	var generatedMethods []*api.Method
	for _, service := range services {
		ann, err := c.annotateService(service, annotations)
		if err != nil {
			return err
		}
		// Take the methods from the annotations: that list is already filtered
		// down to the methods this module generates.
		generatedMethods = append(generatedMethods, ann.Methods...)
		var enabledTraits []string
		for _, svc := range ann.RequiredServices {
			enabledTraits = append(enabledTraits, c.traitName(svc))
		}
		slices.Sort(enabledTraits)
		trait := &traitDefinition{
			Name:          c.traitName(service),
			ClientName:    ann.ClientName,
			IsDefault:     slices.Contains(c.DefaultTraits, c.traitName(service)),
			EnabledTraits: enabledTraits,
		}
		allTraits = append(allTraits, trait)
	}
	if err := c.annotateLROAnyConverter(annotations, generatedMethods); err != nil {
		return err
	}
	if !c.Module {
		var modelScopes []string
		if c.Model.PackageName() != "" {
			modelScopes = []string{c.Model.PackageName()}
		}
		docLines, err := c.formatDocumentation(c.Model.Description(), modelScopes)
		if err != nil {
			return err
		}
		readmeDocLines, err := c.formatReadmeDocumentation(c.Model.Description(), modelScopes)
		if err != nil {
			return err
		}
		annotations.DocLines = docLines
		annotations.ReadmeDocLines = readmeDocLines
	}
	if !c.PerServiceTraits {
		// The maximum (15) was chosen more or less arbitrarily circa 2026-05. At
		// the time, only a handful of packages exceeded this number of services.
		if len(services) > 15 {
			slog.Warn("package has more than 15 services, consider enabling per-service features", "package", c.LibraryName, "count", len(services))
		}
		return nil
	}
	// Rarely, some messages and enums are not used by any service. These
	// will lack any feature gates, but may depend on messages that do.
	// Change them to work only if all features are enabled.
	slices.SortFunc(allTraits, func(a, b *traitDefinition) int {
		return cmp.Compare(a.Name, b.Name)
	})
	annotations.AllTraits = allTraits
	allTraitNames := make([]string, 0, len(allTraits))
	for _, t := range allTraits {
		allTraitNames = append(allTraitNames, t.Name)
	}
	for msg := range c.Model.AllMessages() {
		if msg.Codec() == nil {
			continue
		}
		annotation := msg.Codec().(*messageAnnotations)
		if len(annotation.GatedBy) > 0 {
			continue
		}
		if msg.ServicePlaceholder() {
			// Messages that are placeholders for services just get the same
			// gating traits as the service.
			annotation.GatedOp = " || "
			annotation.GatedBy = []string{pascalCase(c.placeholderServiceName(msg))}
		} else {
			annotation.GatedOp = " && "
			annotation.GatedBy = allTraitNames
		}
	}
	for enum := range c.Model.AllEnums() {
		if enum.Codec() == nil {
			continue
		}
		annotation := enum.Codec().(*enumAnnotations)
		if len(annotation.GatedBy) > 0 {
			continue
		}
		annotation.GatedOp = " && "
		annotation.GatedBy = allTraitNames
	}
	return nil
}
