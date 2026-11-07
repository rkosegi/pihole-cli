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

package domains

import (
	"fmt"
	"net/http"

	korek "github.com/rkosegi/go-korek"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newSyncCmd() *cobra.Command {
	dd := &domainData{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync domains",
		Long: `Sync domains between 2 instances.

Examples:

  🔹 phcli domains sync --to-profile another-pihole

       Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole".

  🔹 phcli domains sync --to-profile another-pihole --type deny --kind exact

       Copy all domains of type "deny" and kind "exact" from actual profile profile
       with name "another-pihole".

  🔹 phcli domains sync --to-profile another-pihole --delete

       Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole". Domains that are not present in actual profile are deleted.

Notes:

  ⚠️  Synchronisation of groups is not supported yet.
  ℹ️  If --type is omitted, all domain types are considered.
  ℹ️  If --kind is omitted, all domain kinds are considered.
`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return dd.InitSyncData(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			leftDomains, err := dd.Api.DomainsListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if leftDomains.StatusCode() != http.StatusOK {
				return ExitError(leftDomains.Status(), ExitCodeUnauthorized)
			}
			rightDomains, err := dd.OtherApi.DomainsListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if rightDomains.StatusCode() != http.StatusOK {
				return ExitError(rightDomains.Status(), ExitCodeUnauthorized)
			}
			// TODO: fetch groups if necessary, to update group IDs as well
			// maybe only when there are non-zero group IDs references among all the domains

			same, changed, missing, extra := korek.ForHybridSlices(func(left, right api.DomainDetail) bool {
				// domain is externally visible identity key
				return left.Domain == right.Domain
			}, func(left api.DomainDetail, right api.DomainDetail) bool {
				return left.Enabled == right.Enabled && left.Domain == right.Domain &&
					left.Kind == right.Kind && left.Type == right.Type &&
					AreStrPtrSame(left.Comment, right.Comment)
			}).Diff(*leftDomains.JSON200.Domains, *rightDomains.JSON200.Domains)

			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Same    : %d\n", len(same))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Changed : %d\n", len(changed))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Missing : %d\n", len(missing))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Extra   : %d\n", len(extra))

			res := "✅"
			for _, changeOne := range changed {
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
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Adding domain %s ...", addOne.Domain)
				if !dd.Dry {
					res = "✅"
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
