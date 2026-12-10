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

package proto

import (
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

// OAuthScopeAnnotation holds a single OAuth scope entry for a service option.
type OAuthScopeAnnotation struct {
	Scope  string
	IsLast bool
}

// ServiceAnnotation holds the template view model for a Protobuf service block.
type ServiceAnnotation struct {
	Name        string
	DocLines    []string
	DefaultHost string
	APIVersion  string
	OAuthScopes []OAuthScopeAnnotation
	Methods     []*MethodAnnotation
}

type serviceResult struct {
	annotation      *ServiceAnnotation
	requestMessages []*MessageAnnotation
}

func (c *codec) annotateService(
	model *api.API,
	svc *api.Service,
	commonPkg string,
	descriptors *descriptorIndex,
) (*serviceResult, error) {
	if svc.DefaultHost() == "" {
		return nil, fmt.Errorf("service %q is missing default_host", svc.Name())
	}
	scopes := slices.Clone(svc.OAuthScopes())
	slices.Sort(scopes)
	scopes = slices.Compact(scopes)
	if len(scopes) == 0 {
		return nil, fmt.Errorf("service %q has no oauth_scopes", svc.Name())
	}
	oauthScopes := make([]OAuthScopeAnnotation, len(scopes))
	for i, s := range scopes {
		oauthScopes[i] = OAuthScopeAnnotation{
			Scope:  s,
			IsLast: i == len(scopes)-1,
		}
	}

	methods := svc.Methods()
	slices.SortFunc(methods, func(a, b *api.Method) int {
		return strings.Compare(a.Name(), b.Name())
	})

	apiVersion, err := serviceAPIVersion(svc.Name(), methods)
	if err != nil {
		return nil, err
	}

	resourcePkg := resourcePackageName(model.Name(), svc.Name(), model.Version())
	methodAnns := make([]*MethodAnnotation, 0, len(methods))
	var requestMessages []*MessageAnnotation
	for _, m := range methods {
		res, err := c.annotateMethod(model, svc, m, resourcePkg, commonPkg, descriptors)
		if err != nil {
			return nil, err
		}
		methodAnns = append(methodAnns, res.annotation)
		if res.requestMessage != nil {
			requestMessages = append(requestMessages, res.requestMessage)
		}
	}

	// Synthesized request messages are emitted in ASCII order of their formatted
	// message name (<FormattedMethodName>Request), independent of RPC ordering.
	slices.SortFunc(requestMessages, func(a, b *MessageAnnotation) int {
		return strings.Compare(a.Name, b.Name)
	})

	serviceDoc := fmt.Sprintf(
		"Service for the %s resource. https://cloud.google.com/%s/docs/reference/rest/%s/%s",
		svc.Name(), model.Name(), model.Version(), svc.Name(),
	)
	ann := &ServiceAnnotation{
		Name:        capitalizeFirstLetter(svc.Name()),
		DocLines:    formatCommentBlock(serviceDoc, 0),
		DefaultHost: svc.DefaultHost(),
		APIVersion:  apiVersion,
		OAuthScopes: oauthScopes,
		Methods:     methodAnns,
	}
	svc.SetAnnotations(ann)

	return &serviceResult{
		annotation:      ann,
		requestMessages: requestMessages,
	}, nil
}

func serviceAPIVersion(serviceName string, methods []*api.Method) (string, error) {
	if len(methods) == 0 {
		return "", nil
	}
	version := methods[0].APIVersion()
	for _, m := range methods[1:] {
		if m.APIVersion() != version {
			return "", fmt.Errorf(
				"service %q has conflicting api_version values: %q vs %q",
				serviceName, version, m.APIVersion(),
			)
		}
	}
	return version, nil
}
