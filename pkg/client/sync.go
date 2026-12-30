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

package client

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

func newSyncCommand() *cobra.Command {
	cd := clientData{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync clients",
		Long: `Sync clients between 2 instances.

Notes:

  - ℹ️  Group membership is synchronized as well. Since group IDs are instance-specific,
       groups are matched by name. All referenced groups must exist on target instance,
       use "phcli group sync" to synchronize them first.
`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return cd.InitSyncData(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {

			left, err := cd.Api.ClientListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if left.StatusCode() != http.StatusOK {
				return ExitError(left.Status(), ExitCodeUnauthorized)
			}
			right, err := cd.OtherApi.ClientListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if right.StatusCode() != http.StatusOK {
				return ExitError(right.Status(), ExitCodeUnauthorized)
			}
			// group IDs are instance-specific, translate them into IDs of target instance
			gm, err := NewGroupMapper(cmd.Context(), cd.Api, cd.OtherApi)
			if err != nil {
				return err
			}
			src := slices.Clone(lo.FromPtr(left.JSON200.Clients))
			for i := range src {
				if src[i].Groups != nil {
					src[i].Groups = new(gm.Translate(*src[i].Groups))
				}
			}
			if err = gm.Err(SyncGroupsHint(cd.OtherProfileName)); err != nil {
				cmd.SilenceUsage = true
				return err
			}

			same, changed, missing, extra := korek.ForHybridSlices(func(l, r api.ClientDetail) bool {
				return l.Client == r.Client
			}, func(l api.ClientDetail, r api.ClientDetail) bool {
				return AreStrPtrSame(l.Name, r.Name) && AreStrPtrSame(l.Comment, r.Comment) &&
					// source without group info (nil) is not considered as change
					(l.Groups == nil || slices.Equal(*l.Groups, NormalizeGroupIds(lo.FromPtr(r.Groups))))
			}).Diff(src, lo.FromPtr(right.JSON200.Clients))

			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Same    : %d\n", len(same))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Changed : %d\n", len(changed))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Missing : %d\n", len(missing))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Extra   : %d\n", len(extra))

			var res string
			for _, changeOne := range changed {
				res = "✅"
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Replacing client %s ...", changeOne.Client)
				if !cd.Dry {
					dur, err := cd.OtherApi.ClientReplaceWithResponse(cmd.Context(), changeOne.Client, api.ClientDetailUpdatable{
						Comment: changeOne.Comment,
						Groups:  changeOne.Groups,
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
			if cd.Delete {
				for _, deleteOne := range extra {
					res = "✅"
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Deleting client %s ...", deleteOne.Client)
					if !cd.Dry {
						ddr, err := cd.OtherApi.ClientDeleteWithResponse(cmd.Context(), deleteOne.Client)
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
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Adding client %s ...", addOne.Client)
				if !cd.Dry {
					dcr, err := cd.OtherApi.ClientAddWithResponse(cmd.Context(), api.ClientAddRequest{
						Client:  addOne.Client,
						Comment: addOne.Comment,
						Groups:  addOne.Groups,
					})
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
	cmd.Flags().BoolVar(&cd.Delete, "delete", cd.Delete, "Delete clients not present in source instance")
	cmd.Flags().StringVar(&cd.OtherProfileName, "to-profile", "", "Other connection profile to sync clients to. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	cd.AddDryRunFlag(cmd.Flags())
	return cmd
}
