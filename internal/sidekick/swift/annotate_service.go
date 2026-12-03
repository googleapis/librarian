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
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type serviceAnnotations struct {
	Name             string
	ServiceName      string
	ClientName       string
	StubPrefix       string
	HostnameShort    string
	DocLines         []string
	Description      string
	Methods          []*api.Method
	LibraryName      string
	QuickstartMethod *api.Method
	Model            *modelAnnotations
	DependsOn        map[string]*Dependency
	PublicDependsOn  map[string]*Dependency
	StubDependsOn    map[string]*Dependency
	RoutingDependsOn map[string]*Dependency
	IsGated          bool
	ModulePath       string
	IsGrpc           bool
	HasData          bool

	// Any additional services required by this service.
	//
	// Typically this happens on discovery-based APIs where services with LROs
	// depend on request messages provided by the service that can poll the LRO.
	RequiredServices map[string]*api.Service

	// DiagnoseClientSnippet guards the sample function in the generated client
	// snippet, which creates the client and inlines the quickstart method's
	// body.
	//
	// A snippet is a standalone executable. Nothing in it is deprecated, so it
	// needs the attribute even when the service itself is. The name avoids
	// colliding with `methodAnnotations.DiagnoseSnippet`, which means
	// something different.
	DiagnoseClientSnippet bool

	// DiagnoseSnippetRunner guards `SnippetRunner.main()` in the generated
	// method snippet.
	//
	// The runner names the client type and nothing else deprecated: it calls
	// the snippet's own `sample`, which is never deprecated.
	DiagnoseSnippetRunner bool
}

func sortedServiceImports(depSets ...map[string]*Dependency) []string {
	total := 0
	for _, deps := range depSets {
		total += len(deps)
	}
	result := make([]string, 0, total)
	for _, deps := range depSets {
		for _, dep := range deps {
			if dep.RequiredByServices {
				// Skip dependencies configured in the librarian.yaml file.
				// These are needed in some files, but not others, and sometimes we
				// need to import just a specific type to minimize clashes.
				continue
			}
			result = append(result, dep.Name)
		}
	}
	slices.Sort(result)
	return slices.Compact(result)
}

// ServiceImports returns the list of dependencies for this service.
func (ann *serviceAnnotations) ServiceImports() []string {
	return sortedServiceImports(ann.DependsOn)
}

// PublicServiceImports returns the list of public dependencies for this service
// that are exposed in public signatures of the client.
func (ann *serviceAnnotations) PublicServiceImports() []string {
	return sortedServiceImports(ann.PublicDependsOn)
}

// StubImports returns the sorted list of dependencies needed by the generated
// stub, retry, and logging files for RPC request and response types.
func (ann *serviceAnnotations) StubImports() []string {
	return sortedServiceImports(ann.StubDependsOn)
}

// GrpcTransportImports returns the sorted list of dependencies needed by the
// generated gRPC transport file for RPC request and response types as well as
// any external packages traversed by gRPC routing parameters.
func (ann *serviceAnnotations) GrpcTransportImports() []string {
	return sortedServiceImports(ann.StubDependsOn, ann.RoutingDependsOn)
}

// SnippetImports returns the sorted list of dependencies for this service's
// snippets.
//
// Service snippets are generated examples that show how to initialize the
// service and call its key methods. They need imports beyond the package for
// mixins and other external packages. But they do not need the implementation
// dependencies, such as `GoogleAuth` or `GoogleGax`.
func (ann *serviceAnnotations) SnippetImports() []string {
	var result []string
	for _, dep := range ann.PublicDependsOn {
		// Only dependencies that map to some source-API package
		// (e.g. google.protobuf) are needed by the snippets.
		if dep.ApiPackage != "" {
			result = append(result, dep.Name)
		}
	}
	if ann.needsWktImport() && ann.Model != nil && ann.Model.WktPackage != "" {
		if !slices.Contains(result, ann.Model.WktPackage) {
			result = append(result, ann.Model.WktPackage)
		}
	}
	slices.Sort(result)
	return result
}

// needsWktImport determines whether the service snippets require importing
// the well-known types package (e.g. `GoogleWKT`).
//
// Currently, this checks if any method uses an update mask field
// (`GoogleWKT.WKTFieldMask`). This is intended to be expanded if snippets need
// well-known type imports for additional reasons in the future.
func (ann *serviceAnnotations) needsWktImport() bool {
	return ann.hasUpdateMask()
}

func (ann *serviceAnnotations) hasUpdateMask() bool {
	for _, m := range ann.Methods {
		if m.SampleInfo() != nil && m.SampleInfo().UpdateMaskField() != nil {
			return true
		}
	}
	if ann.QuickstartMethod != nil && ann.QuickstartMethod.SampleInfo() != nil && ann.QuickstartMethod.SampleInfo().UpdateMaskField() != nil {
		return true
	}
	return false
}

// HasLROs returns true if one of the methods is an LRO.
func (ann *serviceAnnotations) HasLROs() bool {
	return slices.ContainsFunc(ann.Methods, func(m *api.Method) bool {
		ma := m.Codec().(*methodAnnotations)
		return ma != nil && (ma.LRO != nil || ma.DiscoveryLRO != nil)
	})
}

// HasAutoPopulatedFields reports whether any generated method on this service
// has auto-populated fields (which require `Foundation.UUID`).
func (ann *serviceAnnotations) HasAutoPopulatedFields() bool {
	return slices.ContainsFunc(ann.Methods, func(m *api.Method) bool {
		return m.HasAutoPopulatedFields()
	})
}

// NeedsWktConvert reports whether the gRPC transport file must import
// `GoogleWKTConvert` because a generated method converts a `google.protobuf`
// request or non-empty response message.
func (ann *serviceAnnotations) NeedsWktConvert() bool {
	return slices.ContainsFunc(ann.Methods, func(m *api.Method) bool {
		if m.InputType() != nil && m.InputType().Package() == wellKnownProtobufPackage {
			return true
		}
		return !m.ReturnsEmpty() && m.OutputType() != nil &&
			m.OutputType().ID() != api.WktEmptyID &&
			m.OutputType().Package() == wellKnownProtobufPackage
	})
}

// NeedsSwiftProtobuf reports whether the gRPC transport file must import
// `SwiftProtobuf` for `SwiftProtobuf.Google_Protobuf_Empty` responses.
func (ann *serviceAnnotations) NeedsSwiftProtobuf() bool {
	return slices.ContainsFunc(ann.Methods, func(m *api.Method) bool {
		return m.ReturnsEmpty()
	})
}

func (c *codec) annotateService(service *api.Service, model *modelAnnotations) (*serviceAnnotations, error) {
	docLines, err := c.formatDocumentation(service.Documentation(), service.Scopes())
	if err != nil {
		return nil, err
	}
	requiredServices := make(map[string]*api.Service)
	var methods []*api.Method
	for _, method := range service.Methods() {
		if c.shouldGenerateMethod(method) {
			if err := c.annotateMethod(method, model); err != nil {
				return nil, err
			}
			methods = append(methods, method)
			if method.IsLroPoller() && method.SourceService() != nil && method.SourceService().Package() == service.Package() {
				requiredServices[method.SourceService().ID()] = method.SourceService()
			}
		}
	}
	var quickstartMethod *api.Method
	if service.QuickstartMethod() != nil && c.shouldGenerateMethod(service.QuickstartMethod()) {
		quickstartMethod = service.QuickstartMethod()
	}
	// The client snippet creates the client and then runs the body of the
	// quickstart method's snippet, so it names whatever either of them names.
	//
	// The quickstart method is normally one of `methods` and therefore already
	// annotated above. It need not be: `api.Service.QuickstartMethod` is a
	// separate field, and a service can name a method that is not in
	// `service.Methods`. In that case the client snippet falls back to the
	// service's own deprecation, which is all it can name anyway.
	diagnoseClientSnippet := service.Deprecated()
	if quickstartMethod != nil {
		if ann, ok := quickstartMethod.Codec().(*methodAnnotations); ok {
			diagnoseClientSnippet = diagnoseClientSnippet || ann.DiagnoseSnippet
		}
	}

	serviceName := c.ServiceName(service)
	desc := extractServiceDescription(service.Documentation(), serviceName)

	name := c.traitName(service)
	annotations := &serviceAnnotations{
		Name:                  name,
		ServiceName:           serviceName,
		ClientName:            pascalCase(serviceName + "Client"),
		StubPrefix:            pascalCaseNoMangling(serviceName),
		HostnameShort:         strings.TrimSuffix(service.DefaultHost(), ".googleapis.com"),
		DocLines:              docLines,
		Description:           desc,
		Methods:               methods,
		LibraryName:           c.LibraryName,
		QuickstartMethod:      quickstartMethod,
		Model:                 model,
		DependsOn:             map[string]*Dependency{},
		PublicDependsOn:       map[string]*Dependency{},
		StubDependsOn:         map[string]*Dependency{},
		RoutingDependsOn:      map[string]*Dependency{},
		ModulePath:            c.ModulePath,
		IsGrpc:                c.isGrpc(),
		DiagnoseClientSnippet: diagnoseClientSnippet,
		DiagnoseSnippetRunner: service.Deprecated(),
	}
	if c.PerServiceTraits {
		annotations.IsGated = true
		annotations.RequiredServices = requiredServices
	}

	// Iterate through the list of all dependencies declared in librarian.yaml
	// If the dependency is marked as "required_by_services", then we force it
	// as an import for the generated service files.
	for _, p := range c.Dependencies {
		if p.ApiPackage == c.Model.PackageName() || p.Name == c.LibraryName {
			continue
		}
		if p.RequiredByServices {
			if _, err := c.addDependency(p); err != nil {
				return nil, err
			}
			annotations.DependsOn[p.Name] = p
		}
	}

	// Ensure package-level dependency on well known types
	if _, err := c.addApiPackageDependency(wellKnownProtobufPackage); err != nil {
		return nil, err
	}

	for _, method := range methods {
		if method.InputType() != nil {
			if method.InputType().Package() != c.Model.PackageName() {
				dep, err := c.addApiPackageDependency(method.InputType().Package())
				if err != nil {
					return nil, err
				}
				if dep != nil {
					annotations.DependsOn[dep.Name] = dep
					annotations.PublicDependsOn[dep.Name] = dep
					annotations.StubDependsOn[dep.Name] = dep
				}
			}
		}
		if method.OutputType() != nil {
			if method.OutputType().Package() != c.Model.PackageName() {
				dep, err := c.addApiPackageDependency(method.OutputType().Package())
				if err != nil {
					return nil, err
				}
				if dep != nil {
					annotations.DependsOn[dep.Name] = dep
					if !method.ReturnsEmpty() && method.OutputType().ID() != api.WktEmptyID {
						annotations.PublicDependsOn[dep.Name] = dep
						annotations.StubDependsOn[dep.Name] = dep
					}
				}
			}
		}
		if method.Pagination() != nil && method.OutputType() != nil && method.OutputType().Pagination() != nil {
			if err := c.addPaginationDependencies(annotations, method); err != nil {
				return nil, err
			}
		}
		if method.IsLRO() && method.OperationInfo() != nil {
			if err := c.addLroDependencies(annotations, method); err != nil {
				return nil, err
			}
		}
		// When a wrapper request message in this package embeds a
		// google.api.HttpBody field, the generated transport reads body.data and
		// body.contentType directly. Swift's MemberImportVisibility requires
		// importing the defining module (GoogleApi) in the transport file even if
		// GoogleApi does not appear in the service's public signatures.
		if ma, ok := method.Codec().(*methodAnnotations); ok && ma.IsHTTPBodyRequest && c.Model.PackageName() != "google.api" {
			dep, err := c.addApiPackageDependency("google.api")
			if err != nil {
				return nil, err
			}
			if dep != nil {
				annotations.DependsOn[dep.Name] = dep
			}
		}
		if c.isGrpc() {
			if ma, ok := method.Codec().(*methodAnnotations); ok {
				for _, rp := range ma.RoutingParams {
					for _, v := range rp.Variants {
						for _, pkg := range v.RequiredPackages {
							dep, err := c.addApiPackageDependency(pkg)
							if err != nil {
								return nil, err
							}
							if dep != nil {
								annotations.DependsOn[dep.Name] = dep
								annotations.RoutingDependsOn[dep.Name] = dep
							}
						}
					}
				}
			}
		}
		for _, signature := range method.Signatures() {
			if err := c.addSignatureDependencies(annotations, signature); err != nil {
				return nil, err
			}
		}
	}

	service.SetAnnotations(annotations)
	if err := c.addFeatureAnnotations(service); err != nil {
		return nil, err
	}
	return annotations, nil
}

func (c *codec) addPaginationDependencies(annotations *serviceAnnotations, method *api.Method) error {
	itemsField := method.OutputType().Pagination().PageableItem()
	if itemsField == nil {
		return fmt.Errorf("inconsistent pagination info for method: %s", method.ID())
	}
	if itemsField.Repeated() {
		return c.addFieldDependencies(annotations, itemsField)
	}
	if itemsField.Typez() == api.TypezMap {
		mapType, err := lookupMap(c.Model, itemsField)
		if err != nil {
			return err
		}
		return c.addFieldDependencies(annotations, mapType.Value())
	}
	return nil
}

func (c *codec) addFieldDependencies(annotations *serviceAnnotations, field *api.Field) error {
	if field.Typez() == api.TypezMap {
		mapType, err := lookupMap(c.Model, field)
		if err != nil {
			return err
		}
		return c.addFieldDependencies(annotations, mapType.Value())
	}
	switch field.Typez() {
	case api.TypezMessage:
		item, err := lookupMessage(c.Model, field.TypezID())
		if err != nil {
			return err
		}
		if item.Package() != c.Model.PackageName() {
			dep, err := c.addApiPackageDependency(item.Package())
			if err != nil {
				return err
			}
			if dep != nil {
				annotations.DependsOn[dep.Name] = dep
				annotations.PublicDependsOn[dep.Name] = dep
			}
		}
		return nil
	case api.TypezEnum:
		item, err := lookupEnum(c.Model, field.TypezID())
		if err != nil {
			return err
		}
		if item.Package() != c.Model.PackageName() {
			dep, err := c.addApiPackageDependency(item.Package())
			if err != nil {
				return err
			}
			if dep != nil {
				annotations.DependsOn[dep.Name] = dep
				annotations.PublicDependsOn[dep.Name] = dep
			}
		}
		return nil
	case api.TypezBytes:
		annotations.HasData = true
		return nil
	default:
		return nil
	}
}

func (c *codec) addLroDependencies(annotations *serviceAnnotations, method *api.Method) error {
	// LROs depend on PollableOperation package
	lroDep, err := c.addPackageDependency(lroSwiftPackage)
	if err != nil {
		return err
	}
	if lroDep != nil {
		annotations.DependsOn[lroDep.Name] = lroDep
	}

	// LRO error mapping relies on GoogleRpc.Code, so we depend on GoogleRpc package
	rpcDep, err := c.addApiPackageDependency("google.rpc")
	if err != nil {
		return err
	}
	if rpcDep != nil {
		annotations.DependsOn[rpcDep.Name] = rpcDep
	}

	// Ensure we have the necessary dependencies for the LRO response and metadata types.
	respMsg, err := lookupMessage(c.Model, method.OperationInfo().ResponseTypeID())
	if err != nil {
		return err
	}
	if respMsg.Package() != c.Model.PackageName() {
		dep, err := c.addApiPackageDependency(respMsg.Package())
		if err != nil {
			return err
		}
		if dep != nil {
			annotations.DependsOn[dep.Name] = dep
			if respMsg.ID() != ".google.protobuf.Empty" {
				annotations.PublicDependsOn[dep.Name] = dep
			}
		}
	}
	metaMsg, err := lookupMessage(c.Model, method.OperationInfo().MetadataTypeID())
	if err != nil {
		return err
	}
	if metaMsg.Package() != c.Model.PackageName() {
		dep, err := c.addApiPackageDependency(metaMsg.Package())
		if err != nil {
			return err
		}
		if dep != nil {
			annotations.DependsOn[dep.Name] = dep
		}
	}
	return nil
}

func (c *codec) addSignatureDependencies(annotations *serviceAnnotations, signature *api.MethodSignature) error {
	for _, field := range signature.Fields() {
		if err := c.addFieldDependencies(annotations, field); err != nil {
			return err
		}
	}
	return nil
}

func (c *codec) shouldGenerateMethod(method *api.Method) bool {
	// Swift does not yet support streaming RPCs.
	// See https://github.com/googleapis/google-cloud-swift/issues/451
	if method.ClientSideStreaming() || method.ServerSideStreaming() {
		return false
	}
	if c.isGrpc() {
		return true
	}
	return method.PathInfo() != nil && len(method.PathInfo().Bindings()) != 0
}

func (c *codec) addFeatureAnnotations(
	service *api.Service) error {
	if !c.PerServiceTraits {
		return nil
	}
	traitName := c.traitName(service)
	deps := api.FindServiceDependencies(c.Model, service.ID())
	for _, id := range deps.Enums {
		enum := c.Model.Enum(id)
		// Some messages are not annotated (e.g. external messages).
		if enum == nil || enum.Codec() == nil {
			continue
		}
		annotation, ok := enum.Codec().(*enumAnnotations)
		if !ok {
			return fmt.Errorf("bad annotation type for %s", id)
		}
		annotation.GatedBy = insertGatingTrait(annotation.GatedBy, traitName)
		annotation.GatedOp = " || "
	}
	for _, id := range deps.Messages {
		msg := c.Model.Message(id)
		// Some messages are not annotated (e.g. external messages).
		if msg == nil || msg.Codec() == nil {
			continue
		}
		annotation, ok := msg.Codec().(*messageAnnotations)
		if !ok {
			return fmt.Errorf("bad annotation type for %s", id)
		}
		if !msg.ServicePlaceholder() {
			// Messages that are placeholders for services just get the same
			// gating traits as the service.
			annotation.GatedBy = insertGatingTrait(annotation.GatedBy, traitName)
			annotation.GatedOp = " || "
		}
	}
	return nil
}

func (c *codec) traitName(service *api.Service) string {
	return pascalCase(c.ServiceName(service))
}

func insertGatingTrait(gatedBy []string, traitName string) []string {
	if index, found := slices.BinarySearch(gatedBy, traitName); !found {
		gatedBy = slices.Insert(gatedBy, index, traitName)
	}
	return gatedBy
}
