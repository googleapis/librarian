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

	var insertOrder []string
	grouped := make(map[string][]routingVariant)
	// Reverse iteration turns proto "last wins" semantics into "first wins"
	// and matches google-cloud-cpp's ParseExplicitRoutingHeader insertion order.
	for _, rp := range slices.Backward(rps) {
		if rp == nil {
			continue
		}
		chain := resolveFieldAccessorChain(method.InputType(), rp.Field)
		var key, pattern string
		if rp.PathTemplate == "" {
			key = rp.Field
			pattern = "(.*)"
		} else {
			match := explicitRoutingPattern.FindStringSubmatch(rp.PathTemplate)
			if len(match) != 5 {
				return nil, fmt.Errorf("%w: %q", errInvalidRoutingTemplate, rp.PathTemplate)
			}
			key = match[2]
			rawPattern := match[1] + "(" + match[3] + ")" + match[4]
			pattern = routingWildcardReplacer.Replace(rawPattern)
		}
		if _, exists := grouped[key]; !exists {
			insertOrder = append(insertOrder, key)
		}
		grouped[key] = append(grouped[key], routingVariant{
			AccessorChain: chain,
			Pattern:       pattern,
		})
	}
	if len(insertOrder) == 0 {
		return nil, nil
	}
	orderedKeys := slices.Clone(insertOrder)
	slices.Sort(orderedKeys)
	out := make([]routingGroup, 0, len(orderedKeys))
	for _, key := range orderedKeys {
		out = append(out, routingGroup{
			Key:      key,
			Variants: grouped[key],
		})
	}
	return out, nil
}

func methodProtoRawHTTP(svc *api.Service, method *api.Method) *api.RawHTTPRule {
	if method == nil {
		return nil
	}
	if protoRule := method.ProtoRawHTTP(); protoRule != nil {
		return protoRule
	}
	if isMixinMethod(svc, method) {
		return nil
	}
	return method.RawHTTP()
}

func resolveImplicitRouting(
	svc *api.Service,
	method *api.Method,
	effectiveRule *api.RawHTTPRule,
	effectiveInfo *httpExtensionInfo,
) ([]httpFieldSubstitution, bool, error) {
	if method == nil || len(method.RawRoutingParameters()) > 0 {
		return nil, false, nil
	}
	var implicit []httpFieldSubstitution
	if effectiveInfo != nil && len(effectiveInfo.FieldSubstitutions) > 0 {
		implicit = effectiveInfo.FieldSubstitutions
	}
	protoRule := methodProtoRawHTTP(svc, method)
	if protoRule == nil {
		return implicit, false, nil
	}
	if protoRule == effectiveRule {
		return implicit, len(implicit) > 0, nil
	}
	protoInfo, err := parseHTTPExtension(protoRule, method.InputType())
	if err != nil {
		return nil, false, err
	}
	return implicit, protoInfo != nil && len(protoInfo.FieldSubstitutions) > 0, nil
}
