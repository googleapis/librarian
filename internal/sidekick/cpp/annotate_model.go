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
	"strconv"
	"strings"

	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

const (
	minSourcesCopyrightYear    = "2024"
	minSourcesCopyrightYearInt = 2024
)

type modelAnnotations struct {
	CopyrightYear        string
	SourcesCopyrightYear string
	BoilerPlate          []string
	ProtoFileName        string
}

func (c *codec) annotateModel(model *api.API) error {
	mAnn := &modelAnnotations{
		CopyrightYear:        c.CopyrightYear,
		SourcesCopyrightYear: sourcesCopyrightYear(c.CopyrightYear),
		BoilerPlate:          cppBoilerPlate(),
		ProtoFileName:        c.ServiceProtoPath,
	}
	model.SetAnnotations(mAnn)
	for _, m := range model.Messages() {
		if err := c.annotateMessage(m); err != nil {
			return err
		}
	}
	for _, e := range model.Enums() {
		if err := c.annotateEnum(e); err != nil {
			return err
		}
	}
	for _, s := range model.Services() {
		if err := c.annotateService(model, s, mAnn); err != nil {
			return err
		}
	}
	return nil
}

// cppBoilerPlate derives the C++ Apache 2.0 license text from license.HeaderBulk,
// adjusting the license URL line from five to six leading spaces to match the
// historical google-cloud-cpp C++ generator header format.
func cppBoilerPlate() []string {
	bulk := license.HeaderBulk()
	lines := make([]string, len(bulk))
	for i, line := range bulk {
		if strings.HasPrefix(line, "     https://") {
			lines[i] = " " + line
			continue
		}
		lines[i] = line
	}
	return lines
}

// sourcesCopyrightYear clamps the copyright year for generated *_sources.cc
// files to at least 2024, when the conglomerate sources generator was added.
func sourcesCopyrightYear(year string) string {
	n, err := strconv.Atoi(year)
	if err != nil || n < minSourcesCopyrightYearInt {
		return minSourcesCopyrightYear
	}
	return year
}
