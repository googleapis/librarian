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

package api

import (
	"cmp"
	"fmt"
	"slices"
)

// isWellKnownMixinPackage reports whether pkg is one of the well-known
// mixin packages allowed alongside a service's primary package.
func isWellKnownMixinPackage(pkg string) bool {
	return pkg == "google.cloud.location" ||
		pkg == "google.iam.v1" ||
		pkg == "google.longrunning"
}

// Validate verifies the model satisfies the requires to be used by Codecs.
func Validate(model *API) error {
	pkgName := model.PackageName()
	validatePkg := func(newPackage, elementName string) error {
		if pkgName == newPackage {
			return nil
		}
		if isWellKnownMixinPackage(newPackage) {
			return nil
		}
		return fmt.Errorf("sidekick requires all top-level elements to be in the same package want=%q, got=%q for %q",
			pkgName, newPackage, elementName)
	}

	for _, s := range model.Services() {
		if err := validatePkg(s.Package(), s.ID()); err != nil {
			return err
		}
	}
	for _, m := range model.Messages() {
		if err := validatePkg(m.Package(), m.ID()); err != nil {
			return err
		}
	}
	for _, e := range model.Enums() {
		if err := validatePkg(e.Package(), e.ID()); err != nil {
			return err
		}
	}
	mapsList := slices.Collect(model.AllMaps())
	slices.SortFunc(mapsList, func(a, b *Map) int {
		return cmp.Compare(a.ID(), b.ID())
	})
	for _, m := range mapsList {
		if m.Key() == nil || m.Value() == nil {
			return fmt.Errorf("map %q must have non-nil key and value fields", m.ID())
		}
		if m.Key().Typez() == TypezMap || m.Key().Map() || m.Key().Repeated() {
			return fmt.Errorf("map %q key cannot be a map or repeated field", m.ID())
		}
		if m.Value().Typez() == TypezMap || m.Value().Map() || m.Value().Repeated() {
			return fmt.Errorf("map %q value cannot be a map or repeated field", m.ID())
		}
	}
	return nil
}
