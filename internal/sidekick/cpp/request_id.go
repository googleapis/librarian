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

import "github.com/googleapis/librarian/internal/sidekick/api"

func meetsRequestIDRequirements(field *api.Field) bool {
	return field != nil &&
		field.Typez() == api.TypezString &&
		!field.Repeated() &&
		!field.Map() &&
		!field.Optional() &&
		!field.IsOneOf() &&
		!field.Proto2Optional() &&
		field.FormatUUID4()
}

func requestIDFieldName(method *api.Method) string {
	if method == nil || method.InputType() == nil {
		return ""
	}
	req := method.InputType()
	for _, configuredName := range method.ConfiguredAutoPopulatedFieldNames() {
		field := findFieldByName(req, configuredName)
		if meetsRequestIDRequirements(field) {
			return fieldAccessorName(field.Name())
		}
	}
	return ""
}
