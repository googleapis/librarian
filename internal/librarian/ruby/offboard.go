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

// ActiveWrappers returns the sorted names of active (non-offboarded) Ruby
// wrapper libraries in libraries that still reference target via their
// apis list or wrapper_of configuration.
func ActiveWrappers(libraries []*config.Library, target *config.Library) []string {
	if target == nil || isWrapperLibrary(target) {
		return nil
	}
	var out []string
	for _, wrapper := range libraries {
		if wrapper == nil || wrapper == target || wrapper.Offboarded || !isWrapperLibrary(wrapper) {
			continue
		}
		if wrapperReferencesLibrary(wrapper, target) {
			out = append(out, wrapper.Name)
		}
	}
	slices.Sort(out)
	return out
}

func wrapperReferencesLibrary(wrapper, target *config.Library) bool {
	if wrapper.Ruby != nil && hasNamedWrapperOf(wrapper.Ruby.WrapperOf, target.Name) {
		return true
	}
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

func hasNamedWrapperOf(specs []string, targetName string) bool {
	if targetName == "" {
		return false
	}
	for _, spec := range specs {
		for entry := range strings.SplitSeq(spec, ";") {
			if strings.TrimSpace(entry) == targetName {
				return true
			}
		}
	}
	return false
}

func wrapperAPIReferencesVersion(wrapper *config.Library, wAPI *config.API, targetVer string) bool {
	var specs []string
	if wAPI.Ruby != nil && wAPI.Ruby.RubyCloudOpts != nil && wAPI.Ruby.RubyCloudOpts.WrapperOf != "" {
		specs = []string{wAPI.Ruby.RubyCloudOpts.WrapperOf}
	} else if wrapper.Ruby != nil {
		specs = wrapper.Ruby.WrapperOf
	}
	for _, spec := range specs {
		for entry := range strings.SplitSeq(spec, ";") {
			ver, _, _ := strings.Cut(strings.TrimSpace(entry), ":")
			if ver == targetVer {
				return true
			}
		}
	}
	return false
}
