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
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

var (
	errInvalidRoutingTemplate = errors.New("invalid routing path template")

	explicitRoutingPattern  = regexp.MustCompile(`^(.*)\{(.*)=(.*)\}(.*)$`)
	routingWildcardReplacer = strings.NewReplacer(
		"**", ".*",
		"*):", "[^:]+):",
		"*:", "[^:]+:",
		"*", "[^/]+",
	)
)

type routingVariant struct {
	AccessorChain []string
	Pattern       string
}

type routingGroup struct {
	Key      string
	Variants []routingVariant
}

func parseExplicitRouting(method *api.Method) ([]routingGroup, error) {
	if method == nil {
		return nil, nil
	}
	rps := method.RawRoutingParameters()
	if len(rps) == 0 {
		return nil, nil
	}
	var keyOrder []string
	seenKey := make(map[string]bool)
	recordKey := func(key string) {
		if !seenKey[key] {
			seenKey[key] = true
			keyOrder = append(keyOrder, key)
		}
	}
	for _, rp := range rps {
		if rp == nil {
			continue
		}
		if rp.PathTemplate == "" {
			recordKey(rp.Field)
			continue
		}
		match := explicitRoutingPattern.FindStringSubmatch(rp.PathTemplate)
		if len(match) != 5 {
			return nil, fmt.Errorf("%w: %q", errInvalidRoutingTemplate, rp.PathTemplate)
		}
		recordKey(match[2])
	}

	grouped := make(map[string][]routingVariant, len(keyOrder))
	// Reverse iteration turns proto "last wins" semantics into "first wins".
	for _, rp := range slices.Backward(rps) {
		if rp == nil {
			continue
		}
		chain := resolveFieldAccessorChain(method.InputType(), rp.Field)
		if rp.PathTemplate == "" {
			grouped[rp.Field] = append(grouped[rp.Field], routingVariant{
				AccessorChain: chain,
				Pattern:       "(.*)",
			})
			continue
		}
		match := explicitRoutingPattern.FindStringSubmatch(rp.PathTemplate)
		rawPattern := match[1] + "(" + match[3] + ")" + match[4]
		pattern := routingWildcardReplacer.Replace(rawPattern)
		key := match[2]
		grouped[key] = append(grouped[key], routingVariant{
			AccessorChain: chain,
			Pattern:       pattern,
		})
	}
	if len(keyOrder) == 0 {
		return nil, nil
	}
	out := make([]routingGroup, 0, len(keyOrder))
	for _, key := range keyOrder {
		out = append(out, routingGroup{
			Key:      key,
			Variants: grouped[key],
		})
	}
	return out, nil
}

func extractImplicitRouting(method *api.Method) ([]httpFieldSubstitution, error) {
	if method == nil || len(method.RawRoutingParameters()) > 0 || method.RawHTTP() == nil {
		return nil, nil
	}
	info, err := parseHTTPExtension(method.RawHTTP(), method.InputType())
	if err != nil {
		return nil, err
	}
	if info == nil || len(info.FieldSubstitutions) == 0 {
		return nil, nil
	}
	return info.FieldSubstitutions, nil
}
