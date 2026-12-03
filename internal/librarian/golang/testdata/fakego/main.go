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

// Command fakego implements a fake go binary for unit tests.
package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) >= 3 && os.Args[1] == "env" && os.Args[2] == "GOVERSION" {
		if logPath := os.Getenv("FAKE_GOVERSION_LOG"); logPath != "" {
			f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
			if err != nil {
				os.Exit(2)
			}
			_, _ = fmt.Fprintln(f, "env GOVERSION")
			_ = f.Close()
		}
		if os.Getenv("FAKE_GOVERSION_FAIL") != "" {
			os.Exit(1)
		}
		fmt.Println(os.Getenv("FAKE_GOVERSION"))
		return
	}
	if len(os.Args) >= 4 && os.Args[1] == "install" && os.Args[2] == "--" {
		if attemptsPath := os.Getenv("FAKE_ATTEMPTS_FILE"); attemptsPath != "" {
			f, err := os.OpenFile(attemptsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
			if err != nil {
				os.Exit(2)
			}
			_, _ = fmt.Fprintln(f, "attempt")
			_ = f.Close()
			data, err := os.ReadFile(attemptsPath)
			if err != nil {
				os.Exit(2)
			}
			count := len(strings.Split(strings.TrimSpace(string(data)), "\n"))
			succeedOn, _ := strconv.Atoi(os.Getenv("FAKE_SUCCEED_ATTEMPT"))
			if count < succeedOn {
				os.Exit(1)
			}
		}
		gobin := os.Getenv("GOBIN")
		toolchain := os.Getenv("GOTOOLCHAIN")
		pkg := os.Args[3]
		if logPath := os.Getenv("FAKE_INSTALL_LOG"); logPath != "" {
			f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
			if err != nil {
				os.Exit(2)
			}
			_, _ = fmt.Fprintf(f, "%s|%s|%s\n", gobin, toolchain, pkg)
			_ = f.Close()
		}
		if pathLog := os.Getenv("FAKE_INSTALL_PATH_LOG"); pathLog != "" {
			f, err := os.OpenFile(pathLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
			if err != nil {
				os.Exit(2)
			}
			_, _ = fmt.Fprintln(f, os.Getenv("PATH"))
			_ = f.Close()
		}
		if gobin != "" {
			if err := os.MkdirAll(gobin, 0o755); err != nil {
				os.Exit(3)
			}
			pkgPath, _, _ := strings.Cut(pkg, "@")
			binName := path.Base(pkgPath)
			if runtime.GOOS == "windows" {
				binName += ".exe"
			}
			if err := os.WriteFile(filepath.Join(gobin, binName), []byte("stub"), 0o755); err != nil {
				os.Exit(4)
			}
		}
		return
	}
	os.Exit(1)
}
