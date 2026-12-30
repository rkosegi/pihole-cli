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

package domain

import (
	"fmt"
	"net/http"
	"slices"

	korek "github.com/rkosegi/go-korek"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

func newSyncCmd() *cobra.Command {
	dd := &domainData{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync domains",
		Long: `Sync domains between 2 instances.

Notes:

  - ℹ️  Group membership is synchronized as well. Since group IDs are instance-specific,
       groups are matched by name. All referenced groups must exist on target instance,
       use "phcli group sync" to synchronize them first.
  - ℹ️  If --type is omitted, all domain types are considered.
  - ℹ️  If --kind is omitted, all domain kinds are considered.
`,
		Example: `
# Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole"
phcli domains sync --to-profile another-pihole


# Copy all domains of type "deny" and kind "exact" from actual profile profile
       with name "another-pihole".

phcli domains sync --to-profile another-pihole --type deny --kind exact


# Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole". Domains that are not present in actual profile are deleted.

phcli domains sync --to-profile another-pihole --delete
`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return dd.InitSyncData(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			leftDomains, err := dd.Api.DomainListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if leftDomains.StatusCode() != http.StatusOK {
				return ExitError(leftDomains.Status(), ExitCodeUnauthorized)
			}
			rightDomains, err := dd.OtherApi.DomainListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if rightDomains.StatusCode() != http.StatusOK {
				return ExitError(rightDomains.Status(), ExitCodeUnauthorized)
			}
			// group IDs are instance-specific, translate them into IDs of target instance
			gm, err := NewGroupMapper(cmd.Context(), dd.Api, dd.OtherApi)
			if err != nil {
				return err
			}
			src := slices.Clone(lo.FromPtr(leftDomains.JSON200.Domains))
			for i := range src {
				src[i].Groups = gm.Translate(src[i].Groups)
			}
			if err = gm.Err(SyncGroupsHint(dd.OtherProfileName)); err != nil {
				cmd.SilenceUsage = true
				return err
			}

			same, changed, missing, extra := korek.ForHybridSlices(func(left, right api.DomainDetail) bool {
				// domain is externally visible identity key
				return left.Domain == right.Domain
			}, func(left api.DomainDetail, right api.DomainDetail) bool {
				return left.Enabled == right.Enabled && left.Domain == right.Domain &&
					left.Kind == right.Kind && left.Type == right.Type &&
					AreStrPtrSame(left.Comment, right.Comment) &&
					slices.Equal(left.Groups, NormalizeGroupIds(right.Groups))
			}).Diff(src, lo.FromPtr(rightDomains.JSON200.Domains))

			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Same    : %d\n", len(same))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Changed : %d\n", len(changed))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Missing : %d\n", len(missing))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Extra   : %d\n", len(extra))

			var res string
			for _, changeOne := range changed {
				res = "✅"
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Replacing domain %s ...", changeOne.Domain)
				if !dd.Dry {
					dur, err := dd.OtherApi.DomainReplaceWithResponse(cmd.Context(), api.Type(changeOne.Type),
						api.Kind(changeOne.Kind), changeOne.Domain, api.DomainReplaceRequestBody{
							Comment: changeOne.Comment,
							Enabled: &changeOne.Enabled,
							Groups:  &changeOne.Groups,
							Kind:    &changeOne.Kind,
							Type:    new(changeOne.Type),
						})
					if err != nil {
						return err
					}
					if dur.StatusCode() != http.StatusOK {
						res = "❌ " + dur.Status()
					}
				}
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), res)
			}
			if dd.Delete {
				for _, deleteOne := range extra {
					res = "✅"
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Deleting domain %s ...", deleteOne.Domain)
					if !dd.Dry {
						ddr, err := dd.OtherApi.DomainDeleteWithResponse(cmd.Context(),
							api.Type(deleteOne.Type), api.Kind(deleteOne.Kind), deleteOne.Domain)
						if err != nil {
							return err
						}
						if ddr.StatusCode() != http.StatusNoContent {
							res = "❌ " + ddr.Status()
						}
					}
					_, _ = fmt.Fprintln(cmd.ErrOrStderr(), res)
				}
			}
			for _, addOne := range missing {
				res = "✅"
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Adding domain %s ...", addOne.Domain)
				if !dd.Dry {
					dcr, err := dd.OtherApi.DomainCreateWithResponse(cmd.Context(), api.Type(addOne.Type),
						api.Kind(addOne.Kind), addOne)
					if err != nil {
						return err
					}
					if dcr.StatusCode() != http.StatusCreated {
						res = "❌ " + dcr.Status()
					}
				}
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), res)
			}

			return nil
		},
	}
	cmd.Flags().BoolVar(&dd.Delete, "delete", dd.Delete, "Delete domains not present in source instance")
	cmd.Flags().StringVar(&dd.OtherProfileName, "to-profile", "", "Other connection profile to sync domain into. REQUIRED")
	dd.addTypeKindFlags(cmd.Flags(), false)
	dd.AddPFlags(cmd.Flags())
	dd.AddDryRunFlag(cmd.Flags())
	return cmd
}
