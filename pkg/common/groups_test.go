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

package common

import (
	"slices"
	"strings"
	"testing"

	"github.com/rkosegi/pihole-cli/pkg/api"
)

func grp(id int, name string) api.GroupDetail {
	return api.GroupDetail{Id: new(id), Name: new(name)}
}

func TestGroupMapperTranslate(t *testing.T) {
	m := NewGroupMapperFromGroups(
		[]api.GroupDetail{grp(0, "Default"), grp(1, "kids"), grp(2, "iot"), grp(3, "guests")},
		[]api.GroupDetail{grp(0, "Default"), grp(5, "iot"), grp(7, "kids")},
	)

	if got := m.Translate([]int{2, 0, 1, 1}); !slices.Equal(got, []int{0, 5, 7}) {
		t.Fatalf("unexpected translation: %v", got)
	}
	if got := m.Translate([]int{}); got == nil || len(got) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", got)
	}
	if err := m.Err("other"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := m.Translate([]int{3, 9, 1}); !slices.Equal(got, []int{7}) {
		t.Fatalf("unexpected translation: %v", got)
	}
	err := m.Err(SyncGroupsHint("other"))
	if err == nil {
		t.Fatal("expected error for missing groups")
	}
	for _, s := range []string{"guests", "<unknown source group ID 9>", "--to-profile other"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error %q does not mention %q", err, s)
		}
	}
}

func TestGroupMapperDefaultGroupWithoutSourceGroups(t *testing.T) {
	m := NewGroupMapperFromGroups(nil, []api.GroupDetail{grp(0, "Default"), grp(4, "iot")})
	if got := m.Translate([]int{0}); !slices.Equal(got, []int{0}) {
		t.Fatalf("unexpected translation: %v", got)
	}
	if err := m.Err("other"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m.Translate([]int{4})
	if m.Err("other") == nil {
		t.Fatal("expected error for unknown source group")
	}
}
