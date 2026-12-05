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

package api

// SourceLocation identifies the proto file and 1-based line number where a
// symbol is declared.
type SourceLocation struct {
	File string
	Line int
}

// RawHTTPRule preserves an unmodified google.api.HttpRule annotation or
// service config HTTP override rule.
type RawHTTPRule struct {
	Verb               string
	Path               string
	Body               string
	ResponseBody       string
	AdditionalBindings []*RawHTTPRule
}

// Clone returns a deep copy of the RawHTTPRule.
func (r *RawHTTPRule) Clone() *RawHTTPRule {
	if r == nil {
		return nil
	}
	c := &RawHTTPRule{
		Verb:         r.Verb,
		Path:         r.Path,
		Body:         r.Body,
		ResponseBody: r.ResponseBody,
	}
	if r.AdditionalBindings != nil {
		c.AdditionalBindings = make([]*RawHTTPRule, len(r.AdditionalBindings))
		for i, b := range r.AdditionalBindings {
			c.AdditionalBindings[i] = b.Clone()
		}
	}
	return c
}

// RawRoutingParameter preserves a single unmodified google.api.RoutingParameter
// entry in its original proto declaration order.
type RawRoutingParameter struct {
	Field        string
	PathTemplate string
}

// Clone returns a copy of the RawRoutingParameter.
func (p *RawRoutingParameter) Clone() *RawRoutingParameter {
	if p == nil {
		return nil
	}
	c := *p
	return &c
}

func cloneRawRoutingParameters(params []*RawRoutingParameter) []*RawRoutingParameter {
	if params == nil {
		return nil
	}
	out := make([]*RawRoutingParameter, len(params))
	for i, p := range params {
		out[i] = p.Clone()
	}
	return out
}
