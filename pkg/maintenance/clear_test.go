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
	"strings"
	"testing"

	"github.com/rkosegi/pihole-cli/pkg/api"
)

func newClearFixture() *fakePihole {
	return &fakePihole{
		groups: []api.GroupDetail{grp(0, "Default"), grp(3, "iot"), grp(4, "kids")},
		clients: []api.ClientDetail{
			{Id: 1, Client: "10.0.0.1"},
			{Id: 2, Client: "aa:bb:cc:dd:ee:ff"},
		},
		domains: []api.DomainDetail{
			{Id: 1, Domain: "a.com", Type: "allow", Kind: "exact"},
			{Id: 2, Domain: `(\.|^)b\.com$`, Type: "deny", Kind: "regex"},
		},
	}
}

func TestClearAll(t *testing.T) {
	f := newClearFixture()
	c := &clearer{newRunner(t, f, false)}
	if err := c.run(true, true, true); err != nil {
		t.Fatal(err)
	}
	// groups go last, Default is kept
	assertWrites(t, f.writes,
		`DELETE /clients/10.0.0.1 `,
		`DELETE /clients/aa:bb:cc:dd:ee:ff `,
		`DELETE /domains/allow/exact/a.com `,
		`DELETE /domains/deny/regex/(\.|^)b\.com$ `,
		`DELETE /groups/iot `,
		`DELETE /groups/kids `,
	)
	if len(f.clients) != 0 || len(f.domains) != 0 || len(f.groups) != 1 || *f.groups[0].Name != "Default" {
		t.Fatalf("unexpected state: clients=%v, domains=%v, groups=%v", f.clients, f.domains, f.groups)
	}
}

func TestClearOnlySelected(t *testing.T) {
	f := newClearFixture()
	c := &clearer{newRunner(t, f, false)}
	if err := c.run(false, true, false); err != nil {
		t.Fatal(err)
	}
	assertWrites(t, f.writes,
		`DELETE /domains/allow/exact/a.com `,
		`DELETE /domains/deny/regex/(\.|^)b\.com$ `,
	)
}

func TestClearDryRun(t *testing.T) {
	f := newClearFixture()
	c := &clearer{newRunner(t, f, true)}
	if err := c.run(true, true, true); err != nil {
		t.Fatal(err)
	}
	assertWrites(t, f.writes)
}

func TestClearReportsFailureAndContinues(t *testing.T) {
	f := newClearFixture()
	f.failDelete = "iot"
	c := &clearer{newRunner(t, f, false)}
	err := c.run(false, false, true)
	if err == nil || !strings.Contains(err.Error(), "1 operation(s) failed") {
		t.Fatalf("expected failure, got %v", err)
	}
	// failure of one group doesn't stop others
	assertWrites(t, f.writes, `DELETE /groups/iot `, `DELETE /groups/kids `)
}
