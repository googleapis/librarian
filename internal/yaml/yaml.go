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

// Package yaml provides generic YAML read and write operations.
package yaml

import (
	"bytes"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/yamlfmt/formatters/basic"
	"github.com/googleapis/librarian/internal/license"
	"go.yaml.in/yaml/v3"
)

// StringSlice is a custom slice of strings that allows for fine-grained control
// over YAML marshaling when used with the 'omitempty' tag.
//
// By implementing the yaml.IsZeroer interface, it ensures that:
//  1. A nil slice is considered "zero" and is omitted from the output.
//  2. An empty but initialized slice (e.g., []string{}) is NOT considered "zero"
//     and is explicitly marshaled as an empty YAML sequence ([]).
type StringSlice []string

// IsZero implements the yaml.IsZeroer interface, which determines whether a
// field should be considered "empty" when the 'omitempty' struct tag is used.
func (s StringSlice) IsZero() bool {
	// return true ONLY if nil (omit field)
	// return false if empty slice (keep field)
	return s == nil
}

// Unmarshal parses YAML data into a value of type T.
func Unmarshal[T any](data []byte) (*T, error) {
	var v T
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// Marshal converts a value to formatted YAML.
func Marshal(v any) ([]byte, error) {
	// Encode with 2-space indentation before parsing into a yaml.Node.
	// (*yaml.Node).Encode uses yaml.v3's default 4-space indentation, which
	// emits invalid `|4-` block scalars inside sequences of mappings when a
	// string starts with a space or line break.
	var raw bytes.Buffer
	enc := yaml.NewEncoder(&raw)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(raw.Bytes(), &doc); err != nil {
		return nil, err
	}
	if quoteLeadingNewlineScalars(&doc) {
		raw.Reset()
		enc = yaml.NewEncoder(&raw)
		enc.SetIndent(2)
		if err := enc.Encode(&doc); err != nil {
			return nil, err
		}
		if err := enc.Close(); err != nil {
			return nil, err
		}
	}

	return format(raw.Bytes())
}

// quoteLeadingNewlineScalars forces double-quoted style on string scalars
// starting with a line break because yamlfmt's forked YAML emitter drops a
// leading newline on literal block scalars.
func quoteLeadingNewlineScalars(node *yaml.Node) bool {
	if node == nil {
		return false
	}
	updated := false
	if node.Kind == yaml.ScalarNode && node.Tag == "!!str" &&
		(strings.HasPrefix(node.Value, "\n") || strings.HasPrefix(node.Value, "\r")) &&
		node.Style != yaml.DoubleQuotedStyle {
		node.Style = yaml.DoubleQuotedStyle
		updated = true
	}
	for _, child := range node.Content {
		if quoteLeadingNewlineScalars(child) {
			updated = true
		}
	}
	return updated
}

// Read reads a YAML file and unmarshals it into a value of type T.
func Read[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Unmarshal[T](data)
}

// Write marshals a value to YAML, formats it with yamlfmt, adds a copyright header
// and writes it to a file.
func Write(path string, v any) error {
	data, err := Marshal(v)
	if err != nil {
		return err
	}

	// Add # comment prefix to each line of the license header.
	var b strings.Builder
	year := time.Now().Year()
	for _, line := range license.Header(strconv.Itoa(year)) {
		b.WriteString("#")
		b.WriteString(line)
		b.WriteString("\n")
	}
	header := b.String()

	data = append([]byte(header), data...)
	return os.WriteFile(path, data, 0o644)
}

// empty returns whether the given value serializes to an empty YAML object
// (i.e. "{}" with a line break).
func empty(v any) (bool, error) {
	data, err := Marshal(v)
	if err != nil {
		return false, err
	}
	return string(data) == "{}\n", nil
}

// ClearIfEmpty returns nil if v is nil or serializes to an empty YAML object.
// Otherwise it returns v.
func ClearIfEmpty[T any](v *T) (*T, error) {
	if v == nil {
		return nil, nil
	}
	empty, err := empty(v)
	if err != nil {
		return nil, err
	}
	if empty {
		return nil, nil
	}
	return v, nil
}

// format runs yamlfmt on the given YAML content and returns the formatted output.
func format(data []byte) ([]byte, error) {
	factory := &basic.BasicFormatterFactory{}
	formatter, err := factory.NewFormatter(nil)
	if err != nil {
		return nil, err
	}
	return formatter.Format(data)
}
