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

package group

import (
	"fmt"
	"net/http"

	korek "github.com/rkosegi/go-korek"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// defaultGroupId is ID of built-in group that exists on every instance and can't be deleted.
const defaultGroupId = 0

func isDefaultGroup(g api.GroupDetail) bool {
	return g.Id != nil && *g.Id == defaultGroupId
}

func groupName(g api.GroupDetail) string {
	return SafeStrPtrDerefOr(g.Name, "")
}

func groupEnabled(g api.GroupDetail) bool {
	// Pi-hole defaults to enabled when not specified
	return g.Enabled == nil || *g.Enabled
}

func groupComment(g api.GroupDetail) *string {
	// treat empty comment same as no comment
	if g.Comment != nil && *g.Comment == "" {
		return nil
	}
	return g.Comment
}

func newSyncCmd() *cobra.Command {
	cd := &groupData{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync groups",
		Long: `Sync groups between 2 instances.

Groups are matched by name. Group is considered changed when its comment or enabled flag differs.

Notes:

  - ℹ️  Group IDs are assigned by each instance independently, so they may differ between instances.
  - ℹ️  Built-in "Default" group (ID 0) is never deleted.
  - ⚠️  Deleting group on target instance also removes it from all clients, domains and lists there.
`,
		Example: `
# Copy all groups from actual profile into profile with name "another-pihole"
phcli groups sync --to-profile another-pihole

# Same as above, but also delete groups that are not present in actual profile
phcli groups sync --to-profile another-pihole --delete

# Only show what would be done
phcli groups sync --to-profile another-pihole --delete --dry-run
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return cd.InitSyncData(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			left, err := cd.Api.GroupListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if left.StatusCode() != http.StatusOK {
				return ExitError(left.Status(), ExitCodeUnauthorized)
			}
			right, err := cd.OtherApi.GroupListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if right.StatusCode() != http.StatusOK {
				return ExitError(right.Status(), ExitCodeUnauthorized)
			}

			same, changed, missing, extra := korek.ForHybridSlices(func(l, r api.GroupDetail) bool {
				// name is externally visible identity key, IDs are instance-specific
				return groupName(l) == groupName(r)
			}, func(l, r api.GroupDetail) bool {
				return groupEnabled(l) == groupEnabled(r) && AreStrPtrSame(groupComment(l), groupComment(r))
			}).Diff(lo.FromPtr(left.JSON200.Groups), lo.FromPtr(right.JSON200.Groups))

			extra = lo.Reject(extra, func(g api.GroupDetail, _ int) bool {
				return isDefaultGroup(g)
			})

			out := cmd.ErrOrStderr()
			_, _ = fmt.Fprintf(out, "Same    : %d\n", len(same))
			_, _ = fmt.Fprintf(out, "Changed : %d\n", len(changed))
			_, _ = fmt.Fprintf(out, "Missing : %d\n", len(missing))
			_, _ = fmt.Fprintf(out, "Extra   : %d\n", len(extra))

			failed := 0
			report := func(code, expected int, status string) {
				if code == expected {
					_, _ = fmt.Fprintln(out, "✅")
				} else {
					failed++
					_, _ = fmt.Fprintln(out, "❌ "+status)
				}
			}

			for _, changeOne := range changed {
				name := groupName(changeOne)
				_, _ = fmt.Fprintf(out, "Replacing group %s ...", name)
				if cd.Dry {
					_, _ = fmt.Fprintln(out, "✅")
					continue
				}
				gur, err := cd.OtherApi.GroupReplaceWithResponse(cmd.Context(), name, api.GroupDetailUpdatable{
					Name:    name,
					Comment: changeOne.Comment,
					Enabled: new(groupEnabled(changeOne)),
				})
				if err != nil {
					return err
				}
				report(gur.StatusCode(), http.StatusOK, gur.Status())
			}
			if cd.Delete {
				for _, deleteOne := range extra {
					name := groupName(deleteOne)
					_, _ = fmt.Fprintf(out, "Deleting group %s ...", name)
					if cd.Dry {
						_, _ = fmt.Fprintln(out, "✅")
						continue
					}
					gdr, err := cd.OtherApi.GroupDeleteWithResponse(cmd.Context(), name)
					if err != nil {
						return err
					}
					report(gdr.StatusCode(), http.StatusNoContent, gdr.Status())
				}
			}
			for _, addOne := range missing {
				name := groupName(addOne)
				_, _ = fmt.Fprintf(out, "Adding group %s ...", name)
				if cd.Dry {
					_, _ = fmt.Fprintln(out, "✅")
					continue
				}
				gar, err := cd.OtherApi.GroupAddWithResponse(cmd.Context(), api.GroupAddRequest{
					Name:    name,
					Comment: addOne.Comment,
					Enabled: new(groupEnabled(addOne)),
				})
				if err != nil {
					return err
				}
				code, status := gar.StatusCode(), gar.Status()
				if code == http.StatusCreated && gar.JSON201 != nil && gar.JSON201.Processed != nil &&
					!IsSlicePtrEmpty(gar.JSON201.Processed.Errors) {
					code, status = 0, fmt.Sprintf("%v", *gar.JSON201.Processed.Errors)
				}
				report(code, http.StatusCreated, status)
			}
			if failed > 0 {
				cmd.SilenceUsage = true
				return fmt.Errorf("%d operation(s) failed", failed)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&cd.Delete, "delete", cd.Delete, "Delete groups not present in source instance")
	cmd.Flags().StringVar(&cd.OtherProfileName, "to-profile", "", "Other connection profile to sync groups into. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	cd.AddDryRunFlag(cmd.Flags())
	return cmd
}
