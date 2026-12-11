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

package python

import (
	"path"
	"slices"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/yaml"
)

// OffboardAPI cleans up Python-specific configuration after apiPath is removed
// from lib.APIs, updating default_version when the removed API supplied it and
// returning the updated library.
func OffboardAPI(lib *config.Library, apiPath string) (*config.Library, error) {
	if lib == nil || lib.Python == nil {
		return lib, nil
	}
	py := lib.Python
	if py.OptArgsByAPI != nil {
		delete(py.OptArgsByAPI, apiPath)
		if len(py.OptArgsByAPI) == 0 {
			py.OptArgsByAPI = nil
		}
	}
	py.ProtoOnlyAPIs = slices.DeleteFunc(py.ProtoOnlyAPIs, func(p string) bool {
		return p == apiPath
	})
	if len(py.ProtoOnlyAPIs) == 0 {
		py.ProtoOnlyAPIs = nil
	}
	if py.DefaultVersion != "" && matchesAPIVersion(apiPath, py.DefaultVersion) {
		hasRemaining := slices.ContainsFunc(lib.APIs, func(api *config.API) bool {
			return matchesAPIVersion(api.Path, py.DefaultVersion)
		})
		if !hasRemaining {
			py.DefaultVersion = selectDefaultVersion(lib)
		}
	}
	var err error
	if lib.Python, err = yaml.ClearIfEmpty(py); err != nil {
		return nil, err
	}
	return lib, nil
}

func matchesAPIVersion(apiPath, version string) bool {
	return serviceconfig.ExtractVersion(apiPath) == version || path.Base(apiPath) == version
}

func selectDefaultVersion(lib *config.Library) string {
	var candidates []*config.API
	for _, api := range lib.APIs {
		if !isProtoOnly(api, lib) {
			candidates = append(candidates, api)
		}
	}
	if len(candidates) == 0 {
		candidates = slices.Clone(lib.APIs)
	}
	if len(candidates) == 0 {
		return ""
	}
	serviceconfig.SortAPIs(candidates)
	return serviceconfig.ExtractVersion(candidates[0].Path)
}
