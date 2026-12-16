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

package parser

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/tool/protoc"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestParseProtobufDescriptors(t *testing.T) {
	requireProtoc(t)
	files, protoPaths := writeDescriptorFixture(t)
	// Include empty and duplicate proto path entries to verify filtering.
	got, err := ParseProtobufDescriptors(files, append(protoPaths, "", protoPaths[0]), nil)
	if err != nil {
		t.Fatal(err)
	}
	verifyDescriptorFixture(t, got)
}

func TestParseProtobufDescriptors_ProtocConfig(t *testing.T) {
	pc := &config.Protoc{Version: "33.2"}
	binPath, err := protoc.BinaryPath(pc.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(binPath); err != nil {
		t.Skipf("skipping test because cached protoc %s is not installed: %v", pc.Version, err)
	}
	files, protoPaths := writeDescriptorFixture(t)
	got, err := ParseProtobufDescriptors(files, protoPaths, pc)
	if err != nil {
		t.Fatal(err)
	}
	verifyDescriptorFixture(t, got)
}

func TestParseProtobufDescriptors_Error(t *testing.T) {
	t.Run("empty files", func(t *testing.T) {
		_, gotErr := ParseProtobufDescriptors(nil, nil, nil)
		if !errors.Is(gotErr, ErrNoProtoFiles) {
			t.Errorf("ParseProtobufDescriptors(nil, nil, nil) error = %v, wantErr %v", gotErr, ErrNoProtoFiles)
		}
	})

	t.Run("nonexistent protoc version", func(t *testing.T) {
		files, protoPaths := writeDescriptorFixture(t)
		pc := &config.Protoc{Version: "0.0.0-nonexistent"}
		if _, gotErr := ParseProtobufDescriptors(files, protoPaths, pc); gotErr == nil {
			t.Fatal("ParseProtobufDescriptors() with nonexistent protoc expected error, got nil")
		}
	})

	t.Run("missing proto file", func(t *testing.T) {
		pc := availableTestProtocConfig(t)
		tmpDir := t.TempDir()
		missing := filepath.Join(tmpDir, "does_not_exist.proto")
		if _, gotErr := ParseProtobufDescriptors([]string{missing}, []string{tmpDir}, pc); gotErr == nil {
			t.Fatal("ParseProtobufDescriptors() with missing file expected error, got nil")
		}
	})

	t.Run("corrupted proto syntax", func(t *testing.T) {
		pc := availableTestProtocConfig(t)
		tmpDir := t.TempDir()
		broken := filepath.Join(tmpDir, "broken.proto")
		if err := os.WriteFile(broken, []byte("syntax = \"proto3\";\nmessage Broken { invalid syntax\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, gotErr := ParseProtobufDescriptors([]string{broken}, []string{tmpDir}, pc); gotErr == nil {
			t.Fatal("ParseProtobufDescriptors() with corrupted proto expected error, got nil")
		}
	})
}

func availableTestProtocConfig(t *testing.T) *config.Protoc {
	t.Helper()
	if _, err := exec.LookPath("protoc"); err == nil {
		return nil
	}
	pc := &config.Protoc{Version: "33.2"}
	if binPath, err := protoc.BinaryPath(pc.Version); err == nil {
		if _, err := os.Stat(binPath); err == nil {
			return pc
		}
	}
	t.Skip("skipping test because protoc is not installed")
	return nil
}

func writeDescriptorFixture(t *testing.T) (files, protoPaths []string) {
	t.Helper()
	rootA := t.TempDir()
	rootB := t.TempDir()

	depPath := filepath.Join(rootB, "dep", "common.proto")
	if err := os.MkdirAll(filepath.Dir(depPath), 0o755); err != nil {
		t.Fatal(err)
	}
	depProto := `syntax = "proto3";

package test.dep;

message Shared {
  optional string id = 1;
}
`
	if err := os.WriteFile(depPath, []byte(depProto), 0o644); err != nil {
		t.Fatal(err)
	}

	svcPath := filepath.Join(rootA, "sample", "service.proto")
	if err := os.MkdirAll(filepath.Dir(svcPath), 0o755); err != nil {
		t.Fatal(err)
	}
	svcProto := `syntax = "proto3";

package test.sample;

import "dep/common.proto";
import "google/protobuf/any.proto";

message Outer {
  reserved 2, 4, 10 to 12;

  message Inner {
    reserved 3;
    optional int32 code = 1;
    string tag = 2;
  }

  optional string name = 1;
  test.dep.Shared shared = 3;
  google.protobuf.Any payload = 5;
  map<string, string> labels = 6;
  optional Inner inner = 7;
}
`
	if err := os.WriteFile(svcPath, []byte(svcProto), 0o644); err != nil {
		t.Fatal(err)
	}
	return []string{svcPath}, []string{rootA, rootB}
}

func verifyDescriptorFixture(t *testing.T, fds *descriptorpb.FileDescriptorSet) {
	t.Helper()
	filesByName := make(map[string]*descriptorpb.FileDescriptorProto, len(fds.GetFile()))
	for _, f := range fds.GetFile() {
		filesByName[f.GetName()] = f
	}
	for _, wantFile := range []string{"sample/service.proto", "dep/common.proto", "google/protobuf/any.proto"} {
		if filesByName[wantFile] == nil {
			t.Fatalf("missing expected file descriptor %q in set", wantFile)
		}
	}

	svcFile := filesByName["sample/service.proto"]
	if got, want := svcFile.GetPackage(), "test.sample"; got != want {
		t.Fatalf("package = %q, want %q", got, want)
	}
	if len(svcFile.GetMessageType()) != 1 {
		t.Fatalf("len(MessageType) = %d, want 1", len(svcFile.GetMessageType()))
	}

	outer := svcFile.GetMessageType()[0]
	if outer.GetName() != "Outer" {
		t.Fatalf("message name = %q, want %q", outer.GetName(), "Outer")
	}

	type reservedSpan struct {
		start int32
		end   int32
	}
	var gotReserved []reservedSpan
	for _, r := range outer.GetReservedRange() {
		gotReserved = append(gotReserved, reservedSpan{start: r.GetStart(), end: r.GetEnd()})
	}
	wantReserved := []reservedSpan{
		{start: 2, end: 3},
		{start: 4, end: 5},
		{start: 10, end: 13},
	}
	if diff := cmp.Diff(wantReserved, gotReserved, cmp.AllowUnexported(reservedSpan{})); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	outerFields := make(map[string]*descriptorpb.FieldDescriptorProto, len(outer.GetField()))
	for _, f := range outer.GetField() {
		outerFields[f.GetName()] = f
	}
	if f := outerFields["name"]; f == nil || f.GetNumber() != 1 || !f.GetProto3Optional() {
		t.Errorf("unexpected Outer.name field descriptor: %v", f)
	}
	if f := outerFields["shared"]; f == nil || f.GetNumber() != 3 || f.GetTypeName() != ".test.dep.Shared" {
		t.Errorf("unexpected Outer.shared field descriptor: %v", f)
	}
	if f := outerFields["payload"]; f == nil || f.GetNumber() != 5 || f.GetTypeName() != ".google.protobuf.Any" {
		t.Errorf("unexpected Outer.payload field descriptor: %v", f)
	}
	if f := outerFields["labels"]; f == nil || f.GetNumber() != 6 || f.GetLabel() != descriptorpb.FieldDescriptorProto_LABEL_REPEATED || f.GetTypeName() != ".test.sample.Outer.LabelsEntry" {
		t.Errorf("unexpected Outer.labels field descriptor: %v", f)
	}
	if f := outerFields["inner"]; f == nil || f.GetNumber() != 7 || !f.GetProto3Optional() || f.GetTypeName() != ".test.sample.Outer.Inner" {
		t.Errorf("unexpected Outer.inner field descriptor: %v", f)
	}

	nested := make(map[string]*descriptorpb.DescriptorProto, len(outer.GetNestedType()))
	for _, nm := range outer.GetNestedType() {
		nested[nm.GetName()] = nm
	}
	inner := nested["Inner"]
	if inner == nil {
		t.Fatal("missing nested message Outer.Inner")
	}
	var gotInnerReserved []reservedSpan
	for _, r := range inner.GetReservedRange() {
		gotInnerReserved = append(gotInnerReserved, reservedSpan{start: r.GetStart(), end: r.GetEnd()})
	}
	if diff := cmp.Diff([]reservedSpan{{start: 3, end: 4}}, gotInnerReserved, cmp.AllowUnexported(reservedSpan{})); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	innerFields := make(map[string]*descriptorpb.FieldDescriptorProto, len(inner.GetField()))
	for _, f := range inner.GetField() {
		innerFields[f.GetName()] = f
	}
	if f := innerFields["code"]; f == nil || f.GetNumber() != 1 || !f.GetProto3Optional() {
		t.Errorf("unexpected Outer.Inner.code field descriptor: %v", f)
	}
	if f := innerFields["tag"]; f == nil || f.GetNumber() != 2 || f.GetProto3Optional() {
		t.Errorf("unexpected Outer.Inner.tag field descriptor: %v", f)
	}

	labelsEntry := nested["LabelsEntry"]
	if labelsEntry == nil || !labelsEntry.GetOptions().GetMapEntry() {
		t.Errorf("expected synthetic map entry Outer.LabelsEntry with map_entry=true, got %v", labelsEntry)
	}
}
