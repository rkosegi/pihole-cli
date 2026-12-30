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
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/rkosegi/pihole-cli/pkg/api"
	"github.com/samber/lo"
)

// GroupMapper translates group IDs of source instance into group IDs of target instance.
// Group IDs are assigned by each instance independently, so groups are matched by name.
type GroupMapper struct {
	// srcNames maps source group ID to its name
	srcNames map[int]string
	// dstIds maps group name to target group ID
	dstIds map[string]int
	// missing collects names (or IDs, when unknown) of source groups that can't be mapped
	missing map[string]struct{}
}

func fetchGroups(ctx context.Context, cl api.ClientWithResponsesInterface) ([]api.GroupDetail, error) {
	glr, err := cl.GroupListWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	if glr.StatusCode() != http.StatusOK {
		return nil, ExitError(glr.Status(), ExitCodeUnauthorized)
	}
	return lo.FromPtr(glr.JSON200.Groups), nil
}

// NewGroupMapper fetches groups from both instances and builds mapping between them.
func NewGroupMapper(ctx context.Context, src, dst api.ClientWithResponsesInterface) (*GroupMapper, error) {
	srcGroups, err := fetchGroups(ctx, src)
	if err != nil {
		return nil, fmt.Errorf("unable to list groups on source instance: %w", err)
	}
	dstGroups, err := fetchGroups(ctx, dst)
	if err != nil {
		return nil, fmt.Errorf("unable to list groups on target instance: %w", err)
	}
	return newGroupMapper(srcGroups, dstGroups), nil
}

func newGroupMapper(srcGroups, dstGroups []api.GroupDetail) *GroupMapper {
	m := &GroupMapper{
		srcNames: make(map[int]string, len(srcGroups)),
		dstIds:   make(map[string]int, len(dstGroups)),
		missing:  map[string]struct{}{},
	}
	for _, g := range srcGroups {
		if g.Id != nil && g.Name != nil {
			m.srcNames[*g.Id] = *g.Name
		}
	}
	for _, g := range dstGroups {
		if g.Id != nil && g.Name != nil {
			m.dstIds[*g.Name] = *g.Id
		}
	}
	return m
}

// Translate maps source group IDs into sorted target group IDs.
// Groups that can't be mapped are skipped and remembered, see Err.
func (m *GroupMapper) Translate(ids []int) []int {
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		name, ok := m.srcNames[id]
		if !ok {
			m.missing[fmt.Sprintf("<unknown source group ID %d>", id)] = struct{}{}
			continue
		}
		dstId, ok := m.dstIds[name]
		if !ok {
			m.missing[name] = struct{}{}
			continue
		}
		out = append(out, dstId)
	}
	return NormalizeGroupIds(out)
}

// Err returns error describing all groups that could not be mapped by Translate so far, or nil.
func (m *GroupMapper) Err(otherProfile string) error {
	if len(m.missing) == 0 {
		return nil
	}
	names := lo.Keys(m.missing)
	slices.Sort(names)
	return fmt.Errorf("following groups don't exist on target instance: %s\n"+
		"run 'phcli group sync --to-profile %s' first", strings.Join(names, ", "), otherProfile)
}

// NormalizeGroupIds returns sorted copy of group IDs without duplicates, so that they can be compared.
func NormalizeGroupIds(ids []int) []int {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
