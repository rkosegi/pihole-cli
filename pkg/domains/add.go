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
	"errors"
	"fmt"
	"net/http"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	cd := &domainData{
		Enabled: true,
	}
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "Add new domain",
		Aliases: AddAliases(),
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			if cd.Name == "" {
				return errors.New("name is required (--domain <name>)")
			}
			if err = cd.checkIsKindValid(true); err != nil {
				return err
			}
			if err = cd.checkIsTypeValid(true); err != nil {
				return err
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := cd.Api.DomainCreateWithResponse(cmd.Context(), api.Type(cd.DomainType), api.Kind(cd.DomainKind), api.DomainAddRequestBody{
				Domain:  cd.Name,
				Comment: &cd.Comment,
				Enabled: cd.Enabled,
				Type:    cd.DomainType,
				Kind:    cd.DomainKind,
				Groups:  cd.GroupsIds,
			})
			if err != nil {
				return err
			}
			switch req.StatusCode() {
			case http.StatusCreated:
				if req.JSON201.Processed != nil && !IsSlicePtrEmpty(req.JSON201.Processed.Errors) {
					cmd.SilenceUsage = true
					cmd.SilenceErrors = true
					return fmt.Errorf("%v", *req.JSON201.Processed.Errors)
				}
				return dom.DefaultJsonCodec().Encoder()(cmd.OutOrStdout(), (*req.JSON201.Domains)[0])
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
	cmd.Flags().IntSliceVar(&cd.GroupsIds, "group-id", cd.GroupsIds, "Group ID to assign new domain to")
	cd.addTypeKindFlags(cmd.Flags(), true)
	cd.AddCommentFlag(cmd.Flags(), "Comment to put on the domain")
	cd.AddEnabledFlag(cmd.Flags(), "Whether to mark the domain as enabled")
	cd.AddNameFlag(cmd.Flags(), "domain", "Name of domain to create. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	return cmd
}
