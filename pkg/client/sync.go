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

	korek "github.com/rkosegi/go-korek"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newSyncCommand() *cobra.Command {
	cd := clientData{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync clients",
		Long:  `Sync clients between 2 instances.`,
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
			// TODO group membership is ignored for now
			same, changed, missing, extra := korek.ForHybridSlices(func(l, r api.ClientDetail) bool {
				return l.Client == r.Client
			}, func(l api.ClientDetail, r api.ClientDetail) bool {
				return AreStrPtrSame(l.Name, r.Name) && AreStrPtrSame(l.Comment, r.Comment)
			}).Diff(*left.JSON200.Clients, *right.JSON200.Clients)

			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Same    : %d\n", len(same))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Changed : %d\n", len(changed))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Missing : %d\n", len(missing))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Extra   : %d\n", len(extra))

			res := "✅"
			for _, changeOne := range changed {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Replacing client %s ...", changeOne.Client)
				if !cd.Dry {
					dur, err := cd.OtherApi.ClientReplaceWithResponse(cmd.Context(), changeOne.Client, api.ClientDetailUpdatable{
						Comment: changeOne.Comment,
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
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Adding client %s ...", addOne.Client)
				if !cd.Dry {
					res = "✅"
					dcr, err := cd.OtherApi.ClientAddWithResponse(cmd.Context(), api.ClientAddRequest{
						Client:  addOne.Client,
						Comment: addOne.Comment,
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
