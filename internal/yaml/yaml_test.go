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

package yaml

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

type testConfig struct {
	Name    string `yaml:"name,omitempty"`
	Version string `yaml:"version,omitempty"`
}

func TestUnmarshal(t *testing.T) {
	got, err := Unmarshal[testConfig]([]byte("name: test\nversion: v1.0.0\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := &testConfig{Name: "test", Version: "v1.0.0"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestUnmarshalError(t *testing.T) {
	_, err := Unmarshal[testConfig]([]byte("name: [invalid"))
	if err == nil {
		t.Error("Unmarshal() expected error for invalid YAML")
	}
}

func TestMarshal(t *testing.T) {
	input := &testConfig{Name: "test", Version: "v1.0.0"}
	data, err := Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Unmarshal[testConfig](data)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(input, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestReadWrite(t *testing.T) {
	want := &testConfig{Name: "test", Version: "v1.0.0"}
	path := filepath.Join(t.TempDir(), "test.yaml")
	if err := Write(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read[testConfig](path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

const copyright = `# Copyright %s Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
`

func TestWrite(t *testing.T) {
	// Construct expected header
	header := fmt.Sprintf(copyright, strconv.Itoa(time.Now().Year()))
	want := header + `name: test
version: v1.0.0
`
	path := filepath.Join(t.TempDir(), "test.yaml")
	if err := Write(path, &testConfig{Name: "test", Version: "v1.0.0"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestReadError(t *testing.T) {
	_, err := Read[testConfig]("/nonexistent/path/file.yaml")
	if err == nil {
		t.Error("Read() expected error for nonexistent file")
	}
}

func TestWriteError(t *testing.T) {
	err := Write("/nonexistent/path/file.yaml", &testConfig{Name: "test"})
	if err == nil {
		t.Error("Write() expected error for invalid path")
	}
}

func TestStringSlice_EmptySlice(t *testing.T) {
	strSlice := StringSlice{}
	got := strSlice.IsZero()
	if diff := cmp.Diff(false, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestStringSlice_NilSlice(t *testing.T) {
	var strSlice StringSlice
	got := strSlice.IsZero()
	if diff := cmp.Diff(true, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestEmpty(t *testing.T) {
	for _, test := range []struct {
		name  string
		value testConfig
		want  bool
	}{
		{
			name: "empty",
			value: testConfig{
				Name: "",
			},
			want: true,
		},
		{
			name: "not empty",
			value: testConfig{
				Name: "name",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := empty(test.value)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestClearIfEmpty(t *testing.T) {
	for _, test := range []struct {
		name  string
		value *testConfig
		want  *testConfig
	}{
		{
			name:  "nil",
			value: nil,
			want:  nil,
		},
		{
			name:  "empty",
			value: &testConfig{},
			want:  nil,
		},
		{
			name:  "not empty",
			value: &testConfig{Name: "librarian"},
			want:  &testConfig{Name: "librarian"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ClearIfEmpty(test.value)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMarshal_LeadingNewlines(t *testing.T) {
	type substitution struct {
		Target      string `yaml:"target"`
		Replacement string `yaml:"replacement"`
	}
	type leadingNewlineConfig struct {
		SingleNewline    string            `yaml:"single_newline,omitempty"`
		DoubleNewline    string            `yaml:"double_newline,omitempty"`
		MultilinePrefix  string            `yaml:"multiline_prefix,omitempty"`
		EscapedBackslash string            `yaml:"escaped_backslash,omitempty"`
		TrailingNewline  string            `yaml:"trailing_newline,omitempty"`
		MidTab           string            `yaml:"mid_tab,omitempty"`
		Nested           map[string]string `yaml:"nested,omitempty"`
		Substitutions    []substitution    `yaml:"substitutions,omitempty"`
	}

	want := &leadingNewlineConfig{
		SingleNewline:    "\n",
		DoubleNewline:    "\n\n",
		MultilinePrefix:  "\n `create_time_epoch_microseconds >\n [first item]`",
		EscapedBackslash: "\\\n",
		TrailingNewline:  "foo\n\n",
		MidTab:           "foo\n\tbar",
		Nested: map[string]string{
			"inner": "\nbar",
		},
		Substitutions: []substitution{
			{
				Target:      "\n `create_time_epoch_microseconds >\n [first item's create_time of previous request]` and empty page_token.",
				Replacement: "\n `create_time_epoch_microseconds > [first item's create_time of previous request]`\n and empty page_token.",
			},
			{
				Target:      " The resource name of the link:\n\n   \"projects/[PROJECT_ID]\"",
				Replacement: " The resource name of the link:\n\n   \"projects/[PROJECT_ID]\"",
			},
		},
	}

	data, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(data), "---\n") {
		t.Errorf("Marshal() unexpectedly started with document separator:\n%s", string(data))
	}
	got, err := Unmarshal[leadingNewlineConfig](data)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
