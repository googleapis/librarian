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
	"context"

	"github.com/googleapis/librarian/internal/config"
)

// Install installs the tools required for Protobuf generation.
//
// Note that protoc is installed centrally when tools.protoc is configured, and
// clang-format is expected on PATH when Format runs.
func Install(ctx context.Context, tools *config.Tools) error {
	return nil
}
