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

package parser

import (
	"github.com/googleapis/librarian/internal/serviceconfig"
)

// autoPopulatedFields extracts configured auto-populated field names per
// method selector from the service config for [api.APIBuilder.WithAutoPopulatedFields].
func autoPopulatedFields(serviceConfig *serviceconfig.Service) map[string][]string {
	if serviceConfig == nil {
		return nil
	}
	methodFields := make(map[string][]string)
	for _, m := range serviceConfig.GetPublishing().GetMethodSettings() {
		if fields := m.GetAutoPopulatedFields(); len(fields) > 0 {
			selector := "." + m.GetSelector()
			methodFields[selector] = append(methodFields[selector], fields...)
		}
	}
	return methodFields
}
