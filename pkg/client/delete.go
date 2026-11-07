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

	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newDeleteCommand() *cobra.Command {
	cd := clientData{}
	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "Delete client by name",
		Aliases: DeleteAliases(),
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			cdr, err := cd.Api.ClientDeleteWithResponse(cmd.Context(), cd.Name)
			if err != nil {
				return err
			}
			switch cdr.StatusCode() {
			case http.StatusNoContent:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Client deleted")
			case http.StatusNotFound:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Client not found")
			default:
				return errors.New(cdr.Status())
			}
			return nil
		},
	}
	cd.AddPFlags(cmd.Flags())
	cd.AddNameFlag(cmd.Flags(), "client", "Client IP / MAC / hostname / interface. REQUIRED")
	return cmd
}
