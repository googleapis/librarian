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

package ruby

import (
	"path"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
)

// FilterOutAPI returns the entries in lib.APIs that remain after removing
// apiPath under Ruby's versioned and wrapper gem rules.
func FilterOutAPI(lib *config.Library, apiPath string) []*config.API {
	if lib == nil {
		return nil
	}
	remaining := make([]*config.API, 0, len(lib.APIs))
	for _, api := range lib.APIs {
		if !matchesConfiguredAPI(lib, api, apiPath) {
			remaining = append(remaining, api)
		}
	}
	return remaining
}

// ActiveWrappers returns the sorted names of active (non-offboarded) Ruby
// wrapper libraries in libraries that still reference target via their
// apis list or wrapper_of configuration.
func ActiveWrappers(libraries []*config.Library, target *config.Library) []string {
	if target == nil || isWrapperLibrary(target) {
		return nil
	}
	var out []string
	for _, wrapper := range libraries {
		if wrapper == nil || wrapper.Offboarded || !isWrapperLibrary(wrapper) {
			continue
		}
		if wrapperReferencesLibrary(wrapper, target) {
			out = append(out, wrapper.Name)
		}
	}
	slices.Sort(out)
	return out
}

// wrapperReferencesLibrary reports whether wrapper still references target.
// Ruby wrapper gems typically list one primary API path and reference sibling
// versions under the same service directory via "version:requirement" entries
// in wrapper_of, so both exact API path matches and same-directory wrapper_of
// version matches are checked.
func wrapperReferencesLibrary(wrapper, target *config.Library) bool {
	for _, targetAPI := range target.APIs {
		if targetAPI.Path == "" {
			continue
		}
		targetDir := path.Dir(targetAPI.Path)
		targetVer := serviceconfig.ExtractVersion(targetAPI.Path)
		for _, wAPI := range wrapper.APIs {
			if wAPI.Path == "" {
				continue
			}
			if wAPI.Path == targetAPI.Path {
				return true
			}
			if targetVer != "" && path.Dir(wAPI.Path) == targetDir && wrapperAPIReferencesVersion(wrapper, wAPI, targetVer) {
				return true
			}
		}
	}
	return false
}

func wrapperAPIReferencesVersion(wrapper *config.Library, api *config.API, version string) bool {
	for _, spec := range wrapperOfSpecs(wrapper, api) {
		for entry := range strings.SplitSeq(spec, ";") {
			ver, _, _ := strings.Cut(strings.TrimSpace(entry), ":")
			if ver == version {
				return true
			}
		}
	}
	return false
}
