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

// Package rust implements a native Rust code generator.
package rust

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

// errQuickstartServiceNotFound is returned when the requested quickstart service override is not found.
var errQuickstartServiceNotFound = errors.New("quickstart_service_override not found")

// ErrRedactedDebugFieldNotFound is returned when a configured
// redacted_debug_fields ID matches no generated field or oneof.
var ErrRedactedDebugFieldNotFound = errors.New("redacted_debug_fields target not found")

const (
	gaxiPackageName = "gaxi"
	// An internal-only feature to enable the discovery-based LRO code, which is
	// usually hand-crafted.
	//
	// Large APIs (such as compute) use feature-per-service. That is, the
	// application can decide what services, if any, are enabled. In these
	// services we also write a small amount of hand-crafted code to support LROs. This
	// hand-crafted code must be enabled **ONLY** when any of the services that have LROs are enabled.
	//
	// We create a secret feature (with this name) that is enabled when any of the
	// services with LROs is enabled.
	lroOperationFeature = "__enable-discovery-LRO"
)

type modelAnnotations struct {
	PackageName                string
	PackageModuleName          string
	PackageVersion             string
	ReleaseLevel               string
	PackageNamespace           string
	RequiredPackages           []string
	ExternPackages             []string
	HasLROs                    bool
	ProstPath                  string
	IncludeRpcStatusConversion bool
	CopyrightYear              string
	BoilerPlate                []string
	DefaultHost                string
	DefaultHostShort           string
	// Services without methods create a lot of warnings in Rust. The dead code
	// analysis is extremely good, and can determine that several types and
	// member variables are going unused if the service does not have any
	// generated methods. Filter out the services to the subset that will
	// produce at least one method.
	Services          []*api.Service
	NameToLower       string
	NotForPublication bool
	// A list of `#[allow(rustdoc::*)]` warnings to disable.
	DisabledRustdocWarnings []string
	// A list of `#[allow(clippy::*)]` warnings to disable.
	DisabledClippyWarnings []string
	// Sets the default system parameters.
	DefaultSystemParameters []systemParameter
	// Enables per-service features.
	PerServiceFeatures bool
	// The set of default features, only applicable if `PerServiceFeatures` is
	// true.
	DefaultFeatures []string
	// Additional features in this crate.
	//
	// At the moment this is used to define `__enableDiscoverLRO` but may grow to
	// include other features beyond the feature-per-service stuff.
	ExtraFeatures []string
	// A list of additional modules loaded by the `lib.rs` file.
	ExtraModules []string
	// A list of additional `pub(crate)` modules loaded by the `lib.rs` file.
	InternalModules []string
	// If true, at lease one service has a method we cannot wrap (yet).
	Incomplete bool
	// If true, the generator will produce reference documentation samples for message fields setters.
	GenerateSetterSamples bool
	// If true, the generator will produce reference documentation samples for functions that correspond to RPCs.
	GenerateRpcSamples bool
	// If true, the generated builders's visibility should be restricted to the crate.
	InternalBuilders bool
	// The Rust type used for the inner gRPC client in generated transports.
	GrpcClient string
	// The service to use for the package-level quickstart sample.
	// Rust generation may decide not to generate some services,
	// e.g. if the methods have no bindings. On occasion the service
	// selected at the model level will be skipped for Rust generation
	// so we need to choose a different one.
	QuickstartService *api.Service
}

// IsWktCrate returns true when bootstrapping the well-known types crate the templates add some
// ad-hoc code.
func (m *modelAnnotations) IsWktCrate() bool {
	return m.PackageName == "google-cloud-wkt"
}

// BuilderVisibility returns the visibility for client and request builders.
func (m *modelAnnotations) BuilderVisibility() string {
	if m.InternalBuilders {
		return "pub(crate)"
	}
	return "pub"
}

// HasServices returns true if there are any services in the model.
func (m *modelAnnotations) HasServices() bool {
	return len(m.Services) > 0
}

// HasGrpc returns true if any service in the model has at least one gRPC method.
func (m *modelAnnotations) HasGrpc() bool {
	return slices.ContainsFunc(m.Services, func(s *api.Service) bool {
		if ann, ok := s.Codec().(*serviceAnnotations); ok {
			return ann.HasGrpc()
		}
		return false
	})
}

// HasHttp returns true if any service in the model has at least one HTTP method.
func (m *modelAnnotations) HasHttp() bool {
	return slices.ContainsFunc(m.Services, func(s *api.Service) bool {
		if ann, ok := s.Codec().(*serviceAnnotations); ok {
			return ann.HasHttp()
		}
		return false
	})
}

// IsGaxiCrate returns true if we handle references to `gaxi` traits from within the `gaxi` crate, by
// injecting some ad-hoc code.
func (m *modelAnnotations) IsGaxiCrate() bool {
	return m.PackageName == "google-cloud-gax-internal"
}

// ReleaseLevelIsGA returns true if the ReleaseLevel attribute indicates this
// is a GA library.
func (m *modelAnnotations) ReleaseLevelIsGA() bool {
	return m.ReleaseLevel == "GA" || m.ReleaseLevel == "stable"
}

// GrpcServices returns the subset of services that have at least one gRPC method.
func (m *modelAnnotations) GrpcServices() []*api.Service {
	return language.FilterSlice(m.Services, func(s *api.Service) bool {
		if ann, ok := s.Codec().(*serviceAnnotations); ok {
			return ann.HasGrpc()
		}
		return false
	})
}

// GrpcRootTypeIDs returns the root message type IDs for all generated gRPC methods in the model.
func GrpcRootTypeIDs(model *api.API) []string {
	var rootTypeIDs []string
	for _, s := range model.Services {
		for _, m := range s.Methods() {
			if ann, ok := m.Codec().(*methodAnnotation); ok && ann.IsGrpc {
				if m.InputTypeID() != "" {
					rootTypeIDs = append(rootTypeIDs, m.InputTypeID())
				}
				if m.OutputTypeID() != "" {
					rootTypeIDs = append(rootTypeIDs, m.OutputTypeID())
				}
			}
		}
	}
	slices.Sort(rootTypeIDs)
	return slices.Compact(rootTypeIDs)
}

// annotateModel creates a struct used as input for Go templates.
// Fields and methods defined in this struct directly correspond to template
// actions. For example, the template action {{ range .Services }} uses the
// [modelAnnotations.Services] field.
func annotateModel(model *api.API, codec *codec) (*modelAnnotations, error) {
	codec.hasServices = len(model.Services) > 0

	resolveUsedPackages(model, codec.extraPackages, codec.hasGrpc(model))
	// Annotate enums and messages that we intend to generate. In the
	// process we discover the external dependencies and trim the list of
	// packages used by this API.
	// This API's enums and messages get full annotations.
	for _, e := range model.Enums {
		if err := codec.annotateEnum(e, model, true); err != nil {
			return nil, err
		}
	}
	for _, e := range model.ExternalEnums {
		if err := codec.annotateEnum(e, model, true); err != nil {
			return nil, err
		}
	}
	for _, m := range model.Messages {
		if err := codec.annotateMessage(m, model, true); err != nil {
			return nil, err
		}
	}
	for _, m := range model.ExternalMessages {
		if err := codec.annotateMessage(m, model, true); err != nil {
			return nil, err
		}
	}
	// External enums and messages get only basic annotations
	// used for sample generation.
	// External enums and messages are the ones that have yet
	// to be annotated.
	for e := range model.AllEnums() {
		if e.Codec() == nil {
			if err := codec.annotateEnum(e, model, false); err != nil {
				return nil, err
			}
		}
	}
	for m := range model.AllMessages() {
		if m.Codec() == nil {
			if err := codec.annotateMessage(m, model, false); err != nil {
				return nil, err
			}
		}
	}
	hasLROs := false
	hasDiscoveryLROs := false
	for _, s := range model.Services {
		for _, m := range s.Methods() {
			if !codec.generateMethod(m) {
				continue
			}
			if m.OperationInfo() != nil || m.DiscoveryLro() != nil || m.ID() == ".google.cloud.bigquery.v2.JobService.InsertJob" {
				hasLROs = true
			}
			if m.DiscoveryLro() != nil {
				hasDiscoveryLROs = true
			}
			if _, err := codec.annotateMethod(m); err != nil {
				return nil, err
			}
			if m := m.InputType(); m != nil {
				if err := codec.annotateMessage(m, model, true); err != nil {
					return nil, err
				}
			}
			if m := m.OutputType(); m != nil {
				if err := codec.annotateMessage(m, model, true); err != nil {
					return nil, err
				}
			}
			if si := m.SampleInfo(); si != nil {
				codec.annotateSampleInfo(si, m)
			}
		}
		if _, err := codec.annotateService(s); err != nil {
			return nil, err
		}
	}

	servicesSubset := language.FilterSlice(model.Services, func(s *api.Service) bool {
		return slices.ContainsFunc(s.Methods(), func(m *api.Method) bool { return codec.generateMethod(m) })
	})
	// The maximum (15) was chosen more or less arbitrarily circa 2025-06. At
	// the time, only a handful of services exceeded this number of services.
	if len(servicesSubset) > 15 && !codec.perServiceFeatures {
		slog.Warn("package has more than 15 services, consider enabling per-service features", "package", codec.packageName(model), "count", len(servicesSubset))
	}

	// Delay this until the Codec had a chance to compute what packages are
	// used.
	findUsedPackages(model, codec)
	defaultHost := func() string {
		if len(model.Services) > 0 {
			return model.Services[0].DefaultHost()
		}
		return ""
	}()
	defaultHostShort := func() string {
		before, _, ok := strings.Cut(defaultHost, ".")
		if !ok {
			return defaultHost
		}
		return before
	}()

	if err := validateRedactedDebugFields(model, codec); err != nil {
		return nil, err
	}

	var quickstartService *api.Service
	if codec.quickstartServiceOverride != "" {
		idx := slices.IndexFunc(servicesSubset, func(s *api.Service) bool {
			return strings.EqualFold(codec.ServiceName(s), codec.quickstartServiceOverride) || strings.EqualFold(s.Name(), codec.quickstartServiceOverride)
		})
		if idx != -1 {
			quickstartService = servicesSubset[idx]
		} else {
			return nil, fmt.Errorf("%w: %q not found in generated services for package %q", errQuickstartServiceNotFound, codec.quickstartServiceOverride, codec.packageName(model))
		}
	} else if model.QuickstartService != nil {
		if slices.ContainsFunc(servicesSubset, func(s *api.Service) bool { return s == model.QuickstartService }) {
			quickstartService = model.QuickstartService
		}
	}

	hasGrpc := slices.ContainsFunc(servicesSubset, func(s *api.Service) bool {
		if sAnn, ok := s.Codec().(*serviceAnnotations); ok {
			return sAnn.HasGrpc()
		}
		return false
	})
	if hasGrpc {
		for _, pkg := range codec.extraPackages {
			if pkg.name == gaxiPackageName {
				if !slices.Contains(pkg.features, "_internal-grpc-client") {
					pkg.features = append(pkg.features, "_internal-grpc-client")
				}
			}
		}
	}

	includeRpcStatusConversion := codec.includeRpcStatusConversion
	if codecMap, ok := model.Codec.(map[string]string); ok && codecMap["include-rpc-status-conversion"] == "true" {
		includeRpcStatusConversion = true
	}

	perServiceFeatures := codec.perServiceFeatures && len(servicesSubset) > 0
	var extraFeatures []string
	if hasDiscoveryLROs && perServiceFeatures {
		extraFeatures = []string{lroOperationFeature}
	}
	var extraModules []string
	for _, mod := range codec.extraModules {
		if !slices.Contains(codec.internalModules, mod) {
			extraModules = append(extraModules, mod)
		}
	}

	ann := &modelAnnotations{
		PackageName:                codec.packageName(model),
		PackageModuleName:          packageToModuleName(model.PackageName),
		PackageNamespace:           codec.rootModuleName(model),
		PackageVersion:             codec.version,
		ReleaseLevel:               codec.releaseLevel,
		RequiredPackages:           requiredPackages(codec.extraPackages),
		ExternPackages:             externPackages(codec.extraPackages),
		HasLROs:                    hasLROs,
		ProstPath:                  codec.prostPath,
		IncludeRpcStatusConversion: includeRpcStatusConversion,
		CopyrightYear:              codec.generationYear,
		BoilerPlate: append(license.HeaderBulk(),
			"",
			" Code generated by sidekick. DO NOT EDIT."),
		DefaultHost:             defaultHost,
		DefaultHostShort:        defaultHostShort,
		Services:                servicesSubset,
		NameToLower:             strings.ToLower(model.Name),
		NotForPublication:       codec.doNotPublish,
		DisabledRustdocWarnings: codec.disabledRustdocWarnings,
		DisabledClippyWarnings:  codec.disabledClippyWarnings,
		PerServiceFeatures:      perServiceFeatures,
		ExtraFeatures:           extraFeatures,
		ExtraModules:            extraModules,
		InternalModules:         codec.internalModules,
		Incomplete: slices.ContainsFunc(model.Services, func(s *api.Service) bool {
			return slices.ContainsFunc(s.Methods(), func(m *api.Method) bool { return !codec.generateMethod(m) })
		}),
		GenerateSetterSamples: codec.generateSetterSamples,
		GenerateRpcSamples:    codec.generateRpcSamples,
		InternalBuilders:      codec.internalBuilders,
		GrpcClient:            codec.grpcClient,
		QuickstartService:     quickstartService,
	}

	codec.addFeatureAnnotations(model, ann)

	model.Codec = ann
	return ann, nil
}

func (c *codec) addFeatureAnnotations(model *api.API, ann *modelAnnotations) {
	if !c.perServiceFeatures {
		return
	}
	var allFeatures []string
	for _, service := range ann.Services {
		svcAnn := service.Codec().(*serviceAnnotations)
		allFeatures = append(allFeatures, svcAnn.FeatureName())
		deps := api.FindServiceDependencies(model, service.ID())
		for _, id := range deps.Enums {
			enum := model.Enum(id)
			// Some messages are not annotated (e.g. external messages).
			if enum == nil || enum.Codec() == nil {
				continue
			}
			annotation := enum.Codec().(*enumAnnotation)
			annotation.FeatureGates = append(annotation.FeatureGates, svcAnn.FeatureName())
			slices.Sort(annotation.FeatureGates)
			annotation.FeatureGatesOp = "any"
		}
		for _, id := range deps.Messages {
			msg := model.Message(id)
			// Some messages are not annotated (e.g. external messages).
			if msg == nil || msg.Codec() == nil {
				continue
			}
			annotation := msg.Codec().(*messageAnnotation)
			annotation.FeatureGates = append(annotation.FeatureGates, svcAnn.FeatureName())
			slices.Sort(annotation.FeatureGates)
			annotation.FeatureGatesOp = "any"
			for _, one := range msg.OneOfs() {
				if one.Codec() == nil {
					continue
				}
				annotation := one.Codec().(*oneOfAnnotation)
				annotation.FeatureGates = append(annotation.FeatureGates, svcAnn.FeatureName())
				slices.Sort(annotation.FeatureGates)
				annotation.FeatureGatesOp = "any"
			}
		}
	}
	// Rarely, some messages and enums are not used by any service. These
	// will lack any feature gates, but may depend on messages that do.
	// Change them to work only if all features are enabled.
	slices.Sort(allFeatures)
	for msg := range model.AllMessages() {
		if msg.Codec() == nil {
			continue
		}
		annotation := msg.Codec().(*messageAnnotation)
		if len(annotation.FeatureGates) > 0 {
			continue
		}
		annotation.FeatureGatesOp = "all"
		annotation.FeatureGates = allFeatures
	}
	for enum := range model.AllEnums() {
		if enum.Codec() == nil {
			continue
		}
		annotation := enum.Codec().(*enumAnnotation)
		if len(annotation.FeatureGates) > 0 {
			continue
		}
		annotation.FeatureGatesOp = "all"
		annotation.FeatureGates = allFeatures
	}
	ann.DefaultFeatures = c.defaultFeatures
	if ann.DefaultFeatures == nil {
		ann.DefaultFeatures = allFeatures
	}
}

// packageToModuleName maps "google.foo.v1" to "google::foo::v1".
func packageToModuleName(p string) string {
	components := strings.Split(p, ".")
	for i, c := range components {
		components[i] = toSnake(c)
	}
	return strings.Join(components, "::")
}

// CollectDebugFieldIDs returns all non-placeholder field and oneof IDs in model.
func CollectDebugFieldIDs(model *api.API) map[string]bool {
	known := make(map[string]bool)
	if model == nil {
		return known
	}
	var collect func(m *api.Message)
	collect = func(m *api.Message) {
		if m == nil {
			return
		}
		if !m.ServicePlaceholder() {
			for _, f := range m.Fields() {
				known[f.ID()] = true
			}
			for _, o := range m.OneOfs() {
				known[o.ID()] = true
			}
		}
		for _, child := range m.Messages() {
			collect(child)
		}
	}
	for _, m := range model.Messages {
		collect(m)
	}
	return known
}

func validateRedactedDebugFields(model *api.API, codec *codec) error {
	if len(codec.redactedDebugFields) == 0 {
		return nil
	}
	switch codec.templateOverride {
	case "templates/convert-prost", "templates/grpc-mock":
		// Hybrid prost crates forward the crate codec into convert-prost with a
		// filtered model. Neither template generates Debug impls, and
		// librarian/rust already rejects explicit config on them.
		return nil
	case "templates/bigquery":
		return fmt.Errorf("redacted_debug_fields is not supported for template %q", codec.templateOverride)
	}
	known := CollectDebugFieldIDs(model)
	for _, id := range codec.redactedDebugFields {
		if !known[id] {
			return fmt.Errorf("%w: %q not found in package %q", ErrRedactedDebugFieldNotFound, id, model.PackageName)
		}
	}
	return nil
}
