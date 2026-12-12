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
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

func newExportCmd() *cobra.Command {
	cd := maintenanceData{
		Name:    "export.yaml",
		Clients: false,
		Domains: false,
		Groups:  false,
		All:     false,
	}
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export objects",
		Long: `Export specified objects from running instance into local file.
User can specify which objects to export.

Those might include following:

	- client - can be enabled with --clients
	- domain - can be enabled with --domains
	- group - can be enabled with --groups

Objects types are not included by default, each of them must be explicitly mentioned or
all object types can be enabled at once using --all flag.
`,
		Example: `
# Export all objects
phcli maintenance export --all

# Export only groups
phcli maintenance export --groups
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cd.All {
				cd.Clients = true
				cd.Domains = true
				cd.Groups = true
			}
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Exporting scope: clients=%v, domains=%v, groups=%v\n",
				cd.Clients, cd.Domains, cd.Groups)
			if cd.Clients == false && cd.Domains == false && cd.Groups == false {
				return errors.New("nothing was selected for export")
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			o := &backupContainer{}
			if cd.Clients {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Exporting clients ...")
				if !cd.Dry {
					clr, err := cd.Api.ClientListWithResponse(cmd.Context())
					if err != nil {
						return err
					}
					if clr.StatusCode() != http.StatusOK {
						return errors.New(clr.Status())
					}
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "👍 Got %d clients\n", len(*clr.JSON200.Clients))
					o.Clients = *clr.JSON200.Clients
				}
			}
			if cd.Domains {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Exporting domains ...")
				if !cd.Dry {
					clr, err := cd.Api.DomainsListWithResponse(cmd.Context())
					if err != nil {
						return err
					}
					if clr.StatusCode() != http.StatusOK {
						return errors.New(clr.Status())
					}
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "👍 Got %d domains\n", len(*clr.JSON200.Domains))
					o.Domains = *clr.JSON200.Domains
				}

			}
			if cd.Groups {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Exporting groups ...")
				if !cd.Dry {
					clr, err := cd.Api.GroupListWithResponse(cmd.Context())
					if err != nil {
						return err
					}
					if clr.StatusCode() != http.StatusOK {
						return errors.New(clr.Status())
					}
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "👍 Got %d groups\n", len(*clr.JSON200.Groups))
					o.Groups = *clr.JSON200.Groups
				}

			}
			if !cd.Dry {
				var x bytes.Buffer
				if err = dom.DefaultYamlEncoder(&x, o); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Exporting data to file %s ...\n", cd.Name)
				return os.WriteFile(cd.Name, x.Bytes(), os.FileMode(0o664))
			}
			return nil
		},
	}
	cd.AddDryRunFlag(cmd.Flags())
	cd.AddPFlags(cmd.Flags())
	cd.AddNameFlag(cmd.Flags(), "file", "Path to the target file, where export will be written into")
	cmd.Flags().BoolVar(&cd.Clients, "clients", cd.Clients, "Include clients in export")
	cmd.Flags().BoolVar(&cd.Domains, "domains", cd.Domains, "Include domains in export")
	cmd.Flags().BoolVar(&cd.Groups, "groups", cd.Groups, "Include groups in export")
	cmd.Flags().BoolVar(&cd.All, "all", cd.All, "Include all object types in export")
	return cmd
}
