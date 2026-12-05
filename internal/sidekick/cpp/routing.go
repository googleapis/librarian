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
	orderedKeys := libstdcxxUnorderedKeyOrder(insertOrder)
	out := make([]routingGroup, 0, len(orderedKeys))
	for _, key := range orderedKeys {
		out = append(out, routingGroup{
			Key:      key,
			Variants: grouped[key],
		})
	}
	return out, nil
}

// libstdcxxPrimeBuckets holds the prime bucket counts used by GCC libstdc++'s
// _Prime_rehash_policy starting from its initial allocation of 13 buckets.
var libstdcxxPrimeBuckets = []int{13, 29, 59, 127, 257, 541, 1109, 2357, 5087}

type libstdcxxNode struct {
	key  string
	hash uint64
	next *libstdcxxNode
}

// libstdcxxUnorderedKeyOrder returns the iteration order of unique string keys
// inserted into a 64-bit GCC libstdc++ std::unordered_map<std::string, T> in
// the given insertion order. google-cloud-cpp stores ExplicitRoutingInfo in a
// std::unordered_map and iterates it directly when emitting metadata decorator
// matchers, so reproducing its deterministic MurmurHash2 bucket chaining yields
// byte-for-byte identical output.
func libstdcxxUnorderedKeyOrder(insertOrder []string) []string {
	if len(insertOrder) <= 1 {
		return slices.Clone(insertOrder)
	}
	var beforeBegin libstdcxxNode
	buckets := make([]*libstdcxxNode, libstdcxxPrimeBuckets[0])

	insertBucketBegin := func(bkts []*libstdcxxNode, bkt uint64, node *libstdcxxNode) {
		if prev := bkts[bkt]; prev != nil {
			node.next = prev.next
			prev.next = node
			return
		}
		node.next = beforeBegin.next
		beforeBegin.next = node
		if node.next != nil {
			bkts[node.next.hash%uint64(len(bkts))] = node
		}
		bkts[bkt] = &beforeBegin
	}

	rehash := func(newCount int) {
		newBuckets := make([]*libstdcxxNode, newCount)
		p := beforeBegin.next
		beforeBegin.next = nil
		for p != nil {
			next := p.next
			insertBucketBegin(newBuckets, p.hash%uint64(newCount), p)
			p = next
		}
		buckets = newBuckets
	}

	for count, key := range insertOrder {
		if count+1 > len(buckets) {
			rehash(nextLibstdcxxBucketCount(len(buckets), count+1))
		}
		h := murmurHash2Libstdcxx64(key)
		insertBucketBegin(buckets, h%uint64(len(buckets)), &libstdcxxNode{
			key:  key,
			hash: h,
		})
	}

	out := make([]string, 0, len(insertOrder))
	for p := beforeBegin.next; p != nil; p = p.next {
		out = append(out, p.key)
	}
	return out
}

func nextLibstdcxxBucketCount(current, needed int) int {
	minBuckets := max(needed, current*2+1)
	for _, prime := range libstdcxxPrimeBuckets {
		if prime >= minBuckets {
			return prime
		}
	}
	return minBuckets
}

// murmurHash2Libstdcxx64 computes the 64-bit MurmurHashUnaligned2 digest used
// by GCC libstdc++'s std::hash<std::string> with seed 0xc70f6907.
func murmurHash2Libstdcxx64(s string) uint64 {
	const (
		seed uint64 = 0xc70f6907
		mul  uint64 = 0xc6a4a7935bd1e995
	)
	shiftMix := func(v uint64) uint64 { return v ^ (v >> 47) }
	n := len(s)
	hash := seed ^ (uint64(n) * mul)
	i := 0
	for ; i+8 <= n; i += 8 {
		k := uint64(s[i]) |
			uint64(s[i+1])<<8 |
			uint64(s[i+2])<<16 |
			uint64(s[i+3])<<24 |
			uint64(s[i+4])<<32 |
			uint64(s[i+5])<<40 |
			uint64(s[i+6])<<48 |
			uint64(s[i+7])<<56
		k = shiftMix(k*mul) * mul
		hash ^= k
		hash *= mul
	}
	if rem := n - i; rem > 0 {
		var data uint64
		for j := range rem {
			data |= uint64(s[i+j]) << (8 * j)
		}
		hash ^= data
		hash *= mul
	}
	hash = shiftMix(hash) * mul
	return shiftMix(hash)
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

func hasProtoHTTPRoutingHeader(svc *api.Service, method *api.Method) (bool, error) {
	if method == nil || len(method.RawRoutingParameters()) > 0 {
		return false, nil
	}
	protoRule := methodProtoRawHTTP(svc, method)
	if protoRule == nil {
		return false, nil
	}
	info, err := parseHTTPExtension(protoRule, method.InputType())
	if err != nil {
		return false, err
	}
	return info != nil && len(info.FieldSubstitutions) > 0, nil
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
