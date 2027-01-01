// Copyright © 2019 Onyedikachi Solomon Okwa <onyedikachi.okwa@gmail.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package app

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"

	go_version "github.com/hashicorp/go-version"

	"github.com/dikaeinstein/godl/internal/godlutil"
	"github.com/dikaeinstein/godl/internal/version"
)

// List lists the downloaded go versions
type List struct {
	out io.Writer
}

// NewList returns a new instance of List
func NewList(out io.Writer) *List {
	return &List{out: out}
}

func (l List) Run(downloadDir, sortDirection string, limit int) error {
	// Create download directory and its parent
	godlutil.Must(os.MkdirAll(downloadDir, os.ModePerm))

	files, err := os.ReadDir(downloadDir)
	if err != nil {
		return err
	}

	versions := mapToVersion(files)
	// sort in-place comparing version numbers
	sort.Slice(versions, func(i, j int) bool {
		return version.CompareVersions(versions[i], versions[j], sortDirection)
	})

	// Apply limit if specified
	if limit > 0 && len(versions) > limit {
		versions = versions[:limit]
	}

	for _, v := range versions {
		_, err = fmt.Fprintln(l.out, v.Original())
		if err != nil {
			return err
		}
	}

	return nil
}

func mapToVersion(entries []fs.DirEntry) []*go_version.Version {
	versions := []*go_version.Version{}

	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "go") &&
			strings.Contains(name, "darwin") &&
			strings.HasSuffix(name, ".tar.gz") {
			versions = append(versions, version.GetVersion(name))
		}
	}

	return versions
}
