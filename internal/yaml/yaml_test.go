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
	if err := Write(path, want, ""); err != nil {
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
	for _, test := range []struct {
		name     string
		year     string
		wantYear string
	}{
		{
			name:     "explicit year",
			year:     "2024",
			wantYear: "2024",
		},
		{
			name:     "empty year defaults to current year",
			year:     "",
			wantYear: strconv.Itoa(time.Now().Year()),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			want := fmt.Sprintf(copyright, test.wantYear) + `name: test
version: v1.0.0
`
			path := filepath.Join(t.TempDir(), "test.yaml")
			if err := Write(path, &testConfig{Name: "test", Version: "v1.0.0"}, test.year); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReadError(t *testing.T) {
	_, err := Read[testConfig]("/nonexistent/path/file.yaml")
	if err == nil {
		t.Error("Read() expected error for nonexistent file")
	}
}

func TestWriteError(t *testing.T) {
	err := Write("/nonexistent/path/file.yaml", &testConfig{Name: "test"}, "")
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
