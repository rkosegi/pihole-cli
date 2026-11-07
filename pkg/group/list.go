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
	"errors"
	"net/http"

	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	cd := &CliData{}
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List all groups",
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			glr, err := cl.GroupListWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			switch glr.StatusCode() {
			case http.StatusOK:
				tbl := output.NewTable[api.GroupDetail](cmd.OutOrStdout(), grDetailTblOpts...)
				if err = tbl.Append(lo.Map(*glr.JSON200.Groups, func(item api.GroupDetail, _ int) *api.GroupDetail {
					return &item
				})); err != nil {
					return err
				}
				return tbl.Render()
			case http.StatusUnauthorized:
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				fallthrough
			default:
				return errors.New(glr.Status())
			}
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}
