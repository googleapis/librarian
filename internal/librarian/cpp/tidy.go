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
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/yaml"
)

// Tidy normalizes the C++-specific configuration for a library.
func Tidy(lib *config.Library) (*config.Library, error) {
	if lib == nil || lib.Cpp == nil {
		return lib, nil
	}
	var err error
	if lib.Cpp, err = yaml.ClearIfEmpty(lib.Cpp); err != nil {
		return nil, err
	}
	return lib, nil
}
