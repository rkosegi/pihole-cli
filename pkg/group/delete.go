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

	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	cd := &groupData{}
	cmd := &cobra.Command{
		Use:     "delete",
		Aliases: DeleteAliases(),
		Short:   "Delete group",
		Long: `Delete existing group from instance.

Notes

  - ℹ️ Successful removal of specified group is determined by status code 204 from instance.

  - ℹ️ If specified group is not defined on instance, program exists cleanly
       instead of reporting error. Any other status code is considered as error.
`,
		Example: `phcli groups delete --group my-group-1`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			if cd.Name == "" {
				return errors.New("name is required (--group <name>)")
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ddr, err := cd.Api.GroupDeleteWithResponse(cmd.Context(), cd.Name)
			if err != nil {
				return err
			}
			switch ddr.StatusCode() {
			case http.StatusNoContent:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Group deleted")
			case http.StatusNotFound:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Group not found")
			default:
				return errors.New(ddr.Status())
			}
			return nil
		},
	}

	cd.AddNameFlag(cmd.Flags(), "group", "Name of group to remove. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	return cmd
}
