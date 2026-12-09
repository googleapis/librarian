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

import "github.com/googleapis/librarian/internal/config"

// IsMixedLibrary reports whether the library has handwritten code wrapping
// generated code.
//
// Offboarded libraries are never treated as mixed libraries so tombstone
// generation can replace the entire package directory.
func IsMixedLibrary(lib *config.Library) bool {
	if lib.Offboarded {
		return false
	}
	return lib.Swift != nil && len(lib.Swift.Modules) > 0
}
