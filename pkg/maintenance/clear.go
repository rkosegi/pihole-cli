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

package maintenance

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// deleted object is fine, as well as object that is already gone
var deleteOkCodes = []int{http.StatusNoContent, http.StatusNotFound}

type clearer struct {
	opRunner
}

func (c *clearer) clearClients() error {
	clr, err := c.api.ClientListWithResponse(c.ctx)
	if err != nil {
		return err
	}
	if clr.StatusCode() != http.StatusOK {
		return ExitError(clr.Status(), ExitCodeUnauthorized)
	}
	clients := lo.FromPtr(clr.JSON200.Clients)
	for _, cl := range clients {
		if err = c.do("Deleting", "client", cl.Client, deleteOkCodes, func() (apiResult, *api.ProcessedResult, error) {
			r, err := c.api.ClientDeleteWithResponse(c.ctx, cl.Client)
			return r, nil, err
		}); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(c.out, "Clients: %d\n", len(clients))
	return nil
}

func (c *clearer) clearDomains() error {
	dlr, err := c.api.DomainListWithResponse(c.ctx)
	if err != nil {
		return err
	}
	if dlr.StatusCode() != http.StatusOK {
		return ExitError(dlr.Status(), ExitCodeUnauthorized)
	}
	domains := lo.FromPtr(dlr.JSON200.Domains)
	for _, d := range domains {
		if err = c.do("Deleting", "domain", domainKey(d), deleteOkCodes, func() (apiResult, *api.ProcessedResult, error) {
			r, err := c.api.DomainDeleteWithResponse(c.ctx, api.Type(d.Type), api.Kind(d.Kind), d.Domain)
			return r, nil, err
		}); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(c.out, "Domains: %d\n", len(domains))
	return nil
}

func (c *clearer) clearGroups() error {
	glr, err := c.api.GroupListWithResponse(c.ctx)
	if err != nil {
		return err
	}
	if glr.StatusCode() != http.StatusOK {
		return ExitError(glr.Status(), ExitCodeUnauthorized)
	}
	groups := lo.Reject(lo.FromPtr(glr.JSON200.Groups), func(g api.GroupDetail, _ int) bool {
		// built-in default group can't be deleted
		return g.Name == nil || (g.Id != nil && *g.Id == DefaultGroupId)
	})
	for _, g := range groups {
		if err = c.do("Deleting", "group", *g.Name, deleteOkCodes, func() (apiResult, *api.ProcessedResult, error) {
			r, err := c.api.GroupDeleteWithResponse(c.ctx, *g.Name)
			return r, nil, err
		}); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(c.out, "Groups: %d\n", len(groups))
	return nil
}

// run deletes selected object types. Groups are deleted last, after objects that refer to them.
func (c *clearer) run(clients, domains, groups bool) error {
	if clients {
		if err := c.clearClients(); err != nil {
			return err
		}
	}
	if domains {
		if err := c.clearDomains(); err != nil {
			return err
		}
	}
	if groups {
		if err := c.clearGroups(); err != nil {
			return err
		}
	}
	return c.err()
}

func newClearCmd() *cobra.Command {
	cd := maintenanceData{}
	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Delete all objects",
		Long: `Delete all objects of specified types from running instance.

Those might include following:

	- client - can be enabled with --clients
	- domain - can be enabled with --domains
	- group - can be enabled with --groups

Objects types are not included by default, each of them must be explicitly mentioned or
all object types can be enabled at once using --all flag.

Notes:

  - ⚠️  This operation can't be undone, consider taking backup first using "phcli maintenance export --all".
  - ℹ️  Built-in "Default" group (ID 0) is never deleted.
  - ℹ️  Groups are deleted last, after clients and domains.
  - ℹ️  Object that is already gone (status code 404) is not considered as error.
`,
		Example: `
# Show what would be deleted, without doing any change
phcli maintenance clear --all --dry-run

# Delete all clients, domains and groups (except for "Default")
phcli maintenance clear --all

# Delete only domains
phcli maintenance clear --domains
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cd.All {
				cd.Clients, cd.Domains, cd.Groups = true, true, true
			}
			if !cd.Clients && !cd.Domains && !cd.Groups {
				return errors.New("nothing was selected to clear, use --clients, --domains, --groups or --all")
			}
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Clearing scope: clients=%v, domains=%v, groups=%v\n",
				cd.Clients, cd.Domains, cd.Groups)
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			c := &clearer{opRunner{ctx: cmd.Context(), api: cd.Api, out: cmd.ErrOrStderr(), dry: cd.Dry}}
			return c.run(cd.Clients, cd.Domains, cd.Groups)
		},
	}
	cd.AddDryRunFlag(cmd.Flags())
	cd.AddPFlags(cmd.Flags())
	cmd.Flags().BoolVar(&cd.Clients, "clients", cd.Clients, "Delete all clients")
	cmd.Flags().BoolVar(&cd.Domains, "domains", cd.Domains, "Delete all domains")
	cmd.Flags().BoolVar(&cd.Groups, "groups", cd.Groups, "Delete all groups, except for default one")
	cmd.Flags().BoolVar(&cd.All, "all", cd.All, "Delete objects of all types")
	return cmd
}
