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
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	cd := &domainData{}
	cmd := &cobra.Command{
		Use:     "delete",
		Aliases: DeleteAliases(),
		Short:   "Delete a domain",
		Long: `Delete existing domain from instance.
Notes:

  - ⚠️ Caller must supply domain name, domain kind and domain type.

  - ℹ️ Successful removal of specified domain is determined by status code 204 from instance.

  - ℹ️ If specified domain is not defined on instance, program exists cleanly
     instead of reporting error. Any other status code is considered as error.
`,
		Example: `
# Delete a domain of type "deny", kind "exact" with name "acme.tld"

phcli domains delete --type deny --kind exact --domain acme.tld
`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			if err = cd.checkIsKindValid(true); err != nil {
				return err
			}
			if err = cd.checkIsTypeValid(true); err != nil {
				return err
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ddr, err := cd.Api.DomainDeleteWithResponse(cmd.Context(),
				api.Type(cd.DomainType),
				api.Kind(cd.DomainKind), cd.Name)
			if err != nil {
				return err
			}
			switch ddr.StatusCode() {
			case http.StatusNoContent:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Domain deleted")
			case http.StatusNotFound:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Domain not found")
			default:
				return errors.New(ddr.Status())
			}
			return nil
		},
	}

	cd.addTypeKindFlags(cmd.Flags(), true)
	cd.AddNameFlag(cmd.Flags(), "domain", "Name of domain to remove. REQUIRED")
	cd.AddPFlags(cmd.Flags())
	return cmd
}
