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

package testhelper

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ReadFile reads the file joined from pathParts and returns its contents as a
// string. It fails the test fatally if reading fails.
func ReadFile(t *testing.T, pathParts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pathParts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// CheckContains fails the test if content does not contain every string in want.
func CheckContains(t *testing.T, name, content string, want ...string) {
	t.Helper()
	for _, w := range want {
		if err := missingContentError(name, content, w); err != nil {
			t.Error(err)
		}
	}
}

func missingContentError(name, content, want string) error {
	if strings.Contains(content, want) {
		return nil
	}
	return fmt.Errorf("%s missing expected %q\ngot:\n%s", name, want, content)
}

// CheckNotContains fails the test if content contains any string in unwanted.
func CheckNotContains(t *testing.T, name, content string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if err := unexpectedContentError(name, content, u); err != nil {
			t.Error(err)
		}
	}
}

func unexpectedContentError(name, content, unwanted string) error {
	if !strings.Contains(content, unwanted) {
		return nil
	}
	return fmt.Errorf("%s unexpectedly contains %q\ngot:\n%s", name, unwanted, content)
}

// CheckFileNotExist fails the test if the file or directory joined from
// pathParts exists or cannot be inspected.
func CheckFileNotExist(t *testing.T, pathParts ...string) {
	t.Helper()
	if err := fileNotExistError(filepath.Join(pathParts...)); err != nil {
		t.Error(err)
	}
}

func fileNotExistError(path string) error {
	if path == "" {
		return errors.New("empty file path")
	}
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		return fmt.Errorf("unexpected file exists: %s", path)
	}
	return fmt.Errorf("stat %s: %w", path, err)
}

// ExtractBlock returns the substring of content from startStr through the
// first subsequent endStr, inclusive. It fails the test fatally if either
// delimiter is empty or not found.
func ExtractBlock(t *testing.T, content, startStr, endStr string) string {
	t.Helper()
	block, err := extractBlock(content, startStr, endStr)
	if err != nil {
		t.Fatal(err)
	}
	return block
}

func extractBlock(content, startStr, endStr string) (string, error) {
	if startStr == "" {
		return "", errors.New("empty block start delimiter")
	}
	if endStr == "" {
		return "", errors.New("empty block end delimiter")
	}
	startIdx := strings.Index(content, startStr)
	if startIdx == -1 {
		return "", fmt.Errorf("missing expected block start %q\n\n%s", startStr, content)
	}
	afterStart := startIdx + len(startStr)
	endIdx := strings.Index(content[afterStart:], endStr)
	if endIdx == -1 {
		return "", fmt.Errorf("missing expected block end %q\n\n%s", endStr, content)
	}
	return content[startIdx : afterStart+endIdx+len(endStr)], nil
}
