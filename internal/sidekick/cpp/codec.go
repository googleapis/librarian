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
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/config"
)

var (
	// ErrMissingModel indicates that a nil API model was passed to Generate.
	ErrMissingModel = errors.New("cpp codec requires a non-nil API model")
	// ErrMissingServiceConfig indicates that a nil CppService config was passed.
	ErrMissingServiceConfig = errors.New("cpp codec requires a non-nil service configuration")
	// ErrMissingProductPath indicates that ProductPath was not set on CppService.
	ErrMissingProductPath = errors.New("cpp service configuration requires a non-empty product_path")
	// ErrInvalidProductPath indicates that ProductPath is absolute or escapes via "..".
	ErrInvalidProductPath = errors.New("cpp service product_path must be a clean relative path")
	// ErrOutputPathEscape indicates that a generated output path would escape outdir.
	ErrOutputPathEscape = errors.New("generated output path escapes output directory")
)

type codec struct {
	ServiceProtoPath            string
	ProductPath                 string
	CopyrightYear               string
	OmittedServices             map[string]bool
	ServiceNameMapping          map[string]string
	OmitClient                  bool
	OmitConnection              bool
	OmitStubFactory             bool
	GenerateGrpcTransport       bool
	GenerateRestTransport       bool
	GenerateRoundRobinDecorator bool
	HasRetryableStatusCodes     bool
}

func newCodec(svcCfg *config.CppService) (*codec, error) {
	if svcCfg == nil {
		return nil, ErrMissingServiceConfig
	}
	productPath, err := normalizeProductPath(svcCfg.ProductPath)
	if err != nil {
		return nil, err
	}
	copyrightYear := svcCfg.CopyrightYear
	if copyrightYear == "" {
		copyrightYear = strconv.Itoa(time.Now().UTC().Year())
	}
	generateGrpcTransport := true
	if svcCfg.GenerateGrpcTransport != nil {
		generateGrpcTransport = *svcCfg.GenerateGrpcTransport
	}
	omittedServices := make(map[string]bool, len(svcCfg.OmittedServices))
	for _, svc := range svcCfg.OmittedServices {
		omittedServices[svc] = true
	}
	return &codec{
		ServiceProtoPath:            svcCfg.ServiceProtoPath,
		ProductPath:                 productPath,
		CopyrightYear:               copyrightYear,
		OmittedServices:             omittedServices,
		ServiceNameMapping:          svcCfg.ServiceNameMapping,
		OmitClient:                  svcCfg.OmitClient,
		OmitConnection:              svcCfg.OmitConnection,
		OmitStubFactory:             svcCfg.OmitStubFactory,
		GenerateGrpcTransport:       generateGrpcTransport,
		GenerateRestTransport:       svcCfg.GenerateRestTransport,
		GenerateRoundRobinDecorator: svcCfg.GenerateRoundRobinDecorator,
		HasRetryableStatusCodes:     len(svcCfg.RetryableStatusCodes) > 0,
	}, nil
}

func normalizeProductPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", ErrMissingProductPath
	}
	if strings.HasPrefix(raw, "/") || filepath.IsAbs(raw) {
		return "", fmt.Errorf("%w: %q", ErrInvalidProductPath, raw)
	}
	cleaned := path.Clean(filepath.ToSlash(raw))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: %q", ErrInvalidProductPath, raw)
	}
	return strings.TrimSuffix(cleaned, "/"), nil
}
