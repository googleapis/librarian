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

package nodejs

import (
	"cmp"
	"path"
	"slices"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
)

// OffboardAPI updates Node.js-specific configuration after apiPath is removed
// from lib.APIs, updating default_version when the removed API supplied it and
// returning the updated library.
func OffboardAPI(lib *config.Library, apiPath string) *config.Library {
	if lib == nil || lib.Nodejs == nil || lib.Nodejs.DefaultVersion == "" {
		return lib
	}
	if !matchesAPIVersion(apiPath, lib.Nodejs.DefaultVersion) {
		return lib
	}
	hasRemaining := slices.ContainsFunc(lib.APIs, func(api *config.API) bool {
		return matchesAPIVersion(api.Path, lib.Nodejs.DefaultVersion)
	})
	if hasRemaining {
		return lib
	}
	if len(lib.APIs) == 0 {
		lib.Nodejs.DefaultVersion = ""
		return lib
	}
	candidates := slices.Clone(lib.APIs)
	serviceconfig.SortAPIs(candidates)
	best := candidates[0].Path
	lib.Nodejs.DefaultVersion = cmp.Or(serviceconfig.ExtractVersion(best), path.Base(best))
	return lib
}

func matchesAPIVersion(apiPath, version string) bool {
	return serviceconfig.ExtractVersion(apiPath) == version || path.Base(apiPath) == version
}
