/*
Copyright 2026 Richard Kosegi

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package maintenance

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
)

// apiResult is common view on responses of create/replace/delete operations.
type apiResult interface {
	StatusCode() int
	Status() string
}

// opRunner performs operations against instance one by one and reports their outcome.
type opRunner struct {
	ctx    context.Context
	api    api.ClientWithResponsesInterface
	out    io.Writer
	dry    bool
	failed int
}

// processedErrors returns description of per-item errors that instance reported in otherwise successful response.
func processedErrors(p *api.ProcessedResult) string {
	if p == nil || IsSlicePtrEmpty(p.Errors) {
		return ""
	}
	return fmt.Sprintf("%v", lo.Map(*p.Errors, func(e api.ErrorItemInfo, _ int) string {
		return SafeStrPtrDerefOr(e.Item, "?") + ": " + SafeStrPtrDerefOr(e.Error, "?")
	}))
}

// do performs single operation (unless in dry-run mode) and reports its outcome.
// Operation is considered successful when response has one of expected status codes
// and instance didn't report any per-item error. Failed operations are counted,
// only transport errors are returned.
func (r *opRunner) do(action, kind, name string, expected []int, fn func() (apiResult, *api.ProcessedResult, error)) error {
	_, _ = fmt.Fprintf(r.out, "%s %s %s ...", action, kind, name)
	if r.dry {
		_, _ = fmt.Fprintln(r.out, "✅")
		return nil
	}
	res, processed, err := fn()
	if err != nil {
		_, _ = fmt.Fprintln(r.out, "❌")
		return err
	}
	if !slices.Contains(expected, res.StatusCode()) {
		r.failed++
		_, _ = fmt.Fprintln(r.out, "❌ "+res.Status())
		return nil
	}
	if pe := processedErrors(processed); pe != "" {
		r.failed++
		_, _ = fmt.Fprintln(r.out, "❌ "+pe)
		return nil
	}
	_, _ = fmt.Fprintln(r.out, "✅")
	return nil
}

// err returns error when any operation failed.
func (r *opRunner) err() error {
	if r.failed > 0 {
		return fmt.Errorf("%d operation(s) failed", r.failed)
	}
	return nil
}
