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

package discovery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// discardJSON is a no-op [json.Unmarshaler] passed to [json.Decoder.Decode] to
// skip an entire JSON value (scalar, array, or nested object) without
// allocating decoded Go values or copying raw bytes.
type discardJSON struct{}

func (discardJSON) UnmarshalJSON([]byte) error {
	return nil
}

// lineTracker walks a JSON document with [encoding/json.Decoder] while tracking
// 1-based line numbers. Because [json.Decoder] only reports byte offsets via
// InputOffset, lineTracker caches the last scanned offset and line number so
// newline counting stays O(N) across multi-megabyte discovery documents
// without constructing an auxiliary AST.
//
// Callers create a tracker with newLineTracker and walk the document using
// scanObject (or dec.Token directly for arrays), calling currentLine after
// reading a token to record its line and skipValue to discard any value
// whose line numbers are not needed.
type lineTracker struct {
	data       []byte
	dec        *json.Decoder
	lastOffset int64
	line       int
}

func newLineTracker(data []byte) *lineTracker {
	return &lineTracker{
		data: data,
		dec:  json.NewDecoder(bytes.NewReader(data)),
		line: 1,
	}
}

// currentLine returns the 1-based line number of the decoder's current
// InputOffset, counting newlines only across bytes read since the last call.
func (lt *lineTracker) currentLine() int {
	off := lt.dec.InputOffset()
	if off > lt.lastOffset {
		lt.line += bytes.Count(lt.data[lt.lastOffset:off], []byte{'\n'})
		lt.lastOffset = off
	}
	return lt.line
}

// skipValue consumes and discards the next JSON value from the decoder.
func (lt *lineTracker) skipValue() error {
	var discard discardJSON
	return lt.dec.Decode(&discard)
}

// scanObject reads a JSON object (or null) from the decoder and invokes fn
// for each key along with its 1-based line number. The callback must consume
// the key's value (for example by recursing or calling skipValue).
func (lt *lineTracker) scanObject(fn func(key string, line int) error) error {
	tok, err := lt.dec.Token()
	if err != nil {
		return err
	}
	if tok == nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("expected JSON object, got %T (%v)", tok, tok)
	}
	for lt.dec.More() {
		keyTok, err := lt.dec.Token()
		if err != nil {
			return err
		}
		key, ok := keyTok.(string)
		if !ok {
			return fmt.Errorf("expected JSON object key, got %T (%v)", keyTok, keyTok)
		}
		if err := fn(key, lt.currentLine()); err != nil {
			return err
		}
	}
	_, err = lt.dec.Token()
	return err
}

func populateSourceLines(contents []byte, doc *document) error {
	lt := newLineTracker(contents)
	return lt.scanObject(func(key string, _ int) error {
		switch key {
		case "schemas":
			return lt.scanObject(func(name string, line int) error {
				s := doc.Schemas[name]
				if s == nil {
					return lt.skipValue()
				}
				s.line = line
				return lt.scanSchema(s)
			})
		case "resources":
			return lt.scanResources(doc.Resources)
		default:
			return lt.skipValue()
		}
	})
}

func (lt *lineTracker) scanSchema(s *schema) error {
	if s == nil {
		return lt.skipValue()
	}
	return lt.scanObject(func(key string, _ int) error {
		switch key {
		case "properties":
			return lt.scanObject(func(name string, line int) error {
				p := findNamed(s.Properties, name, func(p *property) string { return p.Name })
				if p == nil || p.Schema == nil {
					return lt.skipValue()
				}
				p.Schema.line = line
				return lt.scanSchema(p.Schema)
			})
		case "items":
			return lt.scanSchema(s.ItemSchema)
		case "additionalProperties":
			return lt.scanSchema(s.AdditionalProperties)
		case "enum":
			return lt.scanEnumLines(s)
		default:
			return lt.skipValue()
		}
	})
}

func (lt *lineTracker) scanEnumLines(s *schema) error {
	tok, err := lt.dec.Token()
	if err != nil {
		return err
	}
	if tok == nil {
		s.enumLines = nil
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return fmt.Errorf("expected JSON array, got %T (%v)", tok, tok)
	}
	s.enumLines = nil
	for lt.dec.More() {
		if _, err := lt.dec.Token(); err != nil {
			return err
		}
		s.enumLines = append(s.enumLines, lt.currentLine())
	}
	_, err = lt.dec.Token()
	return err
}

func (lt *lineTracker) scanResources(resources resourceList) error {
	return lt.scanObject(func(name string, line int) error {
		r := findNamed(resources, name, func(r *resource) string { return r.Name })
		if r == nil {
			return lt.skipValue()
		}
		r.line = line
		return lt.scanResource(r)
	})
}

func (lt *lineTracker) scanResource(r *resource) error {
	return lt.scanObject(func(key string, _ int) error {
		switch key {
		case "methods":
			return lt.scanObject(func(name string, line int) error {
				m := findNamed(r.Methods, name, func(m *method) string { return m.Name })
				if m == nil {
					return lt.skipValue()
				}
				m.line = line
				return lt.scanMethod(m)
			})
		case "resources":
			return lt.scanResources(r.Resources)
		default:
			return lt.skipValue()
		}
	})
}

func (lt *lineTracker) scanMethod(m *method) error {
	return lt.scanObject(func(key string, line int) error {
		switch key {
		case "request":
			if m.Request != nil {
				m.requestLine = line
			}
			return lt.skipValue()
		case "parameters":
			return lt.scanObject(func(name string, line int) error {
				p := findNamed(m.Parameters, name, func(p *parameter) string { return p.Name })
				if p == nil {
					return lt.skipValue()
				}
				p.line = line
				return lt.scanSchema(&p.schema)
			})
		default:
			return lt.skipValue()
		}
	})
}

func findNamed[E any](items []*E, name string, getName func(*E) string) *E {
	if i, ok := slices.BinarySearchFunc(items, name, func(item *E, target string) int {
		return strings.Compare(getName(item), target)
	}); ok {
		return items[i]
	}
	return nil
}
