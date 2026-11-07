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
	"errors"
	"fmt"
	"net/http"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	cd := clientData{}
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "Add a client",
		Aliases: []string{"create"},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cd.Name == "" {
				return errors.New("name is required (--name <name>)")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			req := api.ClientAddJSONRequestBody{
				Client: cd.Name,
			}
			if len(cd.groups) > 0 {
				req.Groups = new(cd.groups)
			}
			if cd.Comment != "" {
				req.Comment = &cd.Comment
			}
			caro, err := cl.ClientAddWithResponse(cmd.Context(), req)
			if err != nil {
				return err
			}
			switch caro.StatusCode() {
			case http.StatusCreated:
				if caro.JSON201.Processed != nil {
					if !IsSlicePtrEmpty(caro.JSON201.Processed.Errors) {
						return fmt.Errorf("%v", *caro.JSON201.Processed.Errors)
					}
				}
				if !IsSlicePtrEmpty(caro.JSON201.Clients) {
					return DefaultTableOutput[api.ClientDetail](cmd, *caro.JSON201.Clients, clDetailTblOpts...)
				}
			case http.StatusBadRequest:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *caro.JSON400.Error.Message)
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				fallthrough
			default:
				return errors.New(caro.Status())
			}
			return nil
		},
	}
	cd.AddNameFlag(cmd.Flags(), "client", "Client IP / MAC / hostname / interface. REQUIRED")
	cmd.Flags().StringVar(&cd.Comment, "comment", "", "User-provided free-text comment for this client")
	cmd.Flags().IntSliceVar(&cd.groups, "groups", cd.groups, "Group ID. Can be specified multiple times")
	cd.AddPFlags(cmd.Flags())
	return cmd
}
