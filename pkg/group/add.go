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
	"fmt"
	"net/http"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	cd := CliData{}
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "Add new group",
		Aliases: AddAliases(),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cd.Name == "" {
				return errors.New("name is required (--group <name>)")
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := cd.Api.GroupAddWithResponse(cmd.Context(), api.GroupAddJSONRequestBody{
				Name: cd.Name,
			})
			if err != nil {
				return err
			}
			switch req.StatusCode() {
			case http.StatusCreated:
				if req.JSON201.Processed != nil {
					if !IsSlicePtrEmpty(req.JSON201.Processed.Errors) {
						return fmt.Errorf("%v", *req.JSON201.Processed.Errors)
					}
				}
			case http.StatusBadRequest:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *req.JSON400.Error.Message)
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				fallthrough
			default:
				return errors.New(req.Status())
			}
			return nil
		},
	}
	cd.AddNameFlag(cmd.Flags(), "group", "Name of group to create. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	return cmd
}
