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
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

const missingGroupsHint = "include groups in import file (phcli maintenance export --groups) or create them on target instance first"

// plannedGroupId is used as ID of groups that would be created during dry-run.
// Such IDs are only used to resolve references, they are never sent to instance.
const plannedGroupId = -1

// apiResult is common view on responses of create/replace operations.
type apiResult interface {
	StatusCode() int
	Status() string
}

type importer struct {
	ctx     context.Context
	api     api.ClientWithResponsesInterface
	out     io.Writer
	dry     bool
	replace bool
	failed  int
}

type importStats struct {
	created, replaced, skipped int
}

func (s importStats) String() string {
	return fmt.Sprintf("created=%d, replaced=%d, skipped=%d", s.created, s.replaced, s.skipped)
}

// processedErrors returns description of per-item errors that instance reported in otherwise successful response.
func processedErrors(p *api.ProcessedResult) string {
	if p == nil || IsSlicePtrEmpty(p.Errors) {
		return ""
	}
	return fmt.Sprintf("%v", lo.Map(*p.Errors, func(e api.ErrorItemInfo, _ int) string {
		return SafeStrPtrDerefOr(e.Item, "?") + ": " + SafeStrPtrDerefOr(e.Error, "?")
	}))
}

// do performs single create/replace operation (unless in dry-run mode) and reports its outcome.
func (im *importer) do(action, kind, name string, expected int, fn func() (apiResult, *api.ProcessedResult, error)) error {
	_, _ = fmt.Fprintf(im.out, "%s %s %s ...", action, kind, name)
	if im.dry {
		_, _ = fmt.Fprintln(im.out, "✅")
		return nil
	}
	res, processed, err := fn()
	if err != nil {
		_, _ = fmt.Fprintln(im.out, "❌")
		return err
	}
	if res.StatusCode() != expected {
		im.failed++
		_, _ = fmt.Fprintln(im.out, "❌ "+res.Status())
		return nil
	}
	if pe := processedErrors(processed); pe != "" {
		im.failed++
		_, _ = fmt.Fprintln(im.out, "❌ "+pe)
		return nil
	}
	_, _ = fmt.Fprintln(im.out, "✅")
	return nil
}

func (im *importer) listGroups() ([]api.GroupDetail, error) {
	glr, err := im.api.GroupListWithResponse(im.ctx)
	if err != nil {
		return nil, err
	}
	if glr.StatusCode() != http.StatusOK {
		return nil, ExitError(glr.Status(), ExitCodeUnauthorized)
	}
	return lo.FromPtr(glr.JSON200.Groups), nil
}

// importGroups imports groups and returns groups present on instance afterward.
func (im *importer) importGroups(groups []api.GroupDetail) ([]api.GroupDetail, error) {
	existing, err := im.listGroups()
	if err != nil {
		return nil, err
	}
	byName := lo.SliceToMap(existing, func(g api.GroupDetail) (string, struct{}) {
		return SafeStrPtrDerefOr(g.Name, ""), struct{}{}
	})
	var stats importStats
	for _, g := range groups {
		if g.Name == nil || *g.Name == "" {
			continue
		}
		name := *g.Name
		// Pi-hole defaults to enabled when not specified
		enabled := g.Enabled == nil || *g.Enabled
		if _, exists := byName[name]; exists {
			if !im.replace {
				stats.skipped++
				continue
			}
			stats.replaced++
			if err = im.do("Replacing", "group", name, http.StatusOK, func() (apiResult, *api.ProcessedResult, error) {
				r, err := im.api.GroupReplaceWithResponse(im.ctx, name, api.GroupDetailUpdatable{
					Name: name, Comment: g.Comment, Enabled: &enabled,
				})
				if err != nil || r.JSON200 == nil {
					return r, nil, err
				}
				return r, r.JSON200.Processed, nil
			}); err != nil {
				return nil, err
			}
			continue
		}
		stats.created++
		if err = im.do("Creating", "group", name, http.StatusCreated, func() (apiResult, *api.ProcessedResult, error) {
			r, err := im.api.GroupAddWithResponse(im.ctx, api.GroupAddRequest{
				Name: name, Comment: g.Comment, Enabled: &enabled,
			})
			if err != nil || r.JSON201 == nil {
				return r, nil, err
			}
			return r, r.JSON201.Processed, nil
		}); err != nil {
			return nil, err
		}
		if im.dry {
			existing = append(existing, api.GroupDetail{Id: new(plannedGroupId), Name: new(name)})
		}
		byName[name] = struct{}{}
	}
	_, _ = fmt.Fprintf(im.out, "Groups: %s\n", stats)
	if im.dry || stats.created+stats.replaced == 0 {
		return existing, nil
	}
	// re-read, to get IDs assigned to newly created groups
	return im.listGroups()
}

func (im *importer) importClients(clients []api.ClientDetail) error {
	clr, err := im.api.ClientListWithResponse(im.ctx)
	if err != nil {
		return err
	}
	if clr.StatusCode() != http.StatusOK {
		return ExitError(clr.Status(), ExitCodeUnauthorized)
	}
	existing := lo.SliceToMap(lo.FromPtr(clr.JSON200.Clients), func(c api.ClientDetail) (string, struct{}) {
		return c.Client, struct{}{}
	})
	var stats importStats
	for _, c := range clients {
		if _, exists := existing[c.Client]; exists {
			if !im.replace {
				stats.skipped++
				continue
			}
			stats.replaced++
			if err = im.do("Replacing", "client", c.Client, http.StatusOK, func() (apiResult, *api.ProcessedResult, error) {
				r, err := im.api.ClientReplaceWithResponse(im.ctx, c.Client, api.ClientDetailUpdatable{
					Comment: c.Comment, Groups: c.Groups,
				})
				return r, nil, err
			}); err != nil {
				return err
			}
			continue
		}
		stats.created++
		if err = im.do("Creating", "client", c.Client, http.StatusCreated, func() (apiResult, *api.ProcessedResult, error) {
			r, err := im.api.ClientAddWithResponse(im.ctx, api.ClientAddRequest{
				Client: c.Client, Comment: c.Comment, Groups: c.Groups,
			})
			if err != nil || r.JSON201 == nil {
				return r, nil, err
			}
			return r, r.JSON201.Processed, nil
		}); err != nil {
			return err
		}
		existing[c.Client] = struct{}{}
	}
	_, _ = fmt.Fprintf(im.out, "Clients: %s\n", stats)
	return nil
}

func domainKey(d api.DomainDetail) string {
	// same domain can be present in multiple lists, so type and kind are part of identity
	return d.Type + "/" + d.Kind + "/" + d.Domain
}

func (im *importer) importDomains(domains []api.DomainDetail) error {
	dlr, err := im.api.DomainListWithResponse(im.ctx)
	if err != nil {
		return err
	}
	if dlr.StatusCode() != http.StatusOK {
		return ExitError(dlr.Status(), ExitCodeUnauthorized)
	}
	existing := lo.SliceToMap(lo.FromPtr(dlr.JSON200.Domains), func(d api.DomainDetail) (string, struct{}) {
		return domainKey(d), struct{}{}
	})
	var stats importStats
	for _, d := range domains {
		key := domainKey(d)
		if _, exists := existing[key]; exists {
			if !im.replace {
				stats.skipped++
				continue
			}
			stats.replaced++
			if err = im.do("Replacing", "domain", key, http.StatusOK, func() (apiResult, *api.ProcessedResult, error) {
				r, err := im.api.DomainReplaceWithResponse(im.ctx, api.Type(d.Type), api.Kind(d.Kind), d.Domain,
					api.DomainReplaceRequestBody{
						Comment: d.Comment,
						Enabled: &d.Enabled,
						Groups:  &d.Groups,
						Kind:    &d.Kind,
						Type:    &d.Type,
					})
				if err != nil || r.JSON200 == nil {
					return r, nil, err
				}
				return r, r.JSON200.Processed, nil
			}); err != nil {
				return err
			}
			continue
		}
		stats.created++
		if err = im.do("Creating", "domain", key, http.StatusCreated, func() (apiResult, *api.ProcessedResult, error) {
			r, err := im.api.DomainCreateWithResponse(im.ctx, api.Type(d.Type), api.Kind(d.Kind), d)
			if err != nil || r.JSON201 == nil {
				return r, nil, err
			}
			return r, r.JSON201.Processed, nil
		}); err != nil {
			return err
		}
		existing[key] = struct{}{}
	}
	_, _ = fmt.Fprintf(im.out, "Domains: %s\n", stats)
	return nil
}

// run imports content of o into instance. fileGroups are all groups present in file,
// they are used to resolve group references of clients and domains.
func (im *importer) run(o *backupContainer, fileGroups []api.GroupDetail) error {
	dstGroups, err := im.importGroups(o.Groups)
	if err != nil {
		return err
	}
	if len(o.Clients) > 0 || len(o.Domains) > 0 {
		// translate group references before any client or domain is touched
		gm := NewGroupMapperFromGroups(fileGroups, dstGroups)
		for i := range o.Clients {
			if o.Clients[i].Groups != nil {
				o.Clients[i].Groups = new(gm.Translate(*o.Clients[i].Groups))
			}
		}
		for i := range o.Domains {
			o.Domains[i].Groups = gm.Translate(o.Domains[i].Groups)
		}
		if err = gm.Err(missingGroupsHint); err != nil {
			return err
		}
	}
	if len(o.Clients) > 0 {
		if err = im.importClients(o.Clients); err != nil {
			return err
		}
	}
	if len(o.Domains) > 0 {
		if err = im.importDomains(o.Domains); err != nil {
			return err
		}
	}
	if im.failed > 0 {
		return fmt.Errorf("%d operation(s) failed", im.failed)
	}
	return nil
}

func loadBackup(file string) (*backupContainer, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	o := &backupContainer{}
	if err = dom.DefaultYamlDecoder(f, o); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("unable to parse file %s: %w", file, err)
	}
	return o, nil
}

func newImportCmd() *cobra.Command {
	var replace bool
	cd := maintenanceData{
		Name: "export.yaml",
	}
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import objects",
		Long: `Import objects from local file (created by "export" command) into running instance.

By default, all object types present in file are imported. User can limit import to
specific object types using --clients, --domains and --groups flags.

Objects that don't exist on instance are created. Existing objects are left intact,
unless --replace flag is used, in which case they are replaced with content of the file.

Notes:

  - ℹ️  Groups are imported first, since clients and domains refer to them.
  - ℹ️  Group IDs are instance-specific, so references from clients and domains are resolved
       by group name. Groups listed in file are used for this, even when they are not imported.
  - ℹ️  Clients and domains are identified by their name, domains also by their type and kind.
  - ⚠️  If clients or domains refer to group that does not exist on instance,
       nothing but groups is imported.
`,
		Example: `
# Import all objects from export.yaml, keep existing objects intact
phcli maintenance import

# Import all objects from backup.yaml, replace existing objects
phcli maintenance import --file backup.yaml --replace

# Show what would be imported, without doing any change
phcli maintenance import --file backup.yaml --replace --dry-run

# Import only domains
phcli maintenance import --domains
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cd.All || (!cd.Clients && !cd.Domains && !cd.Groups) {
				cd.Clients, cd.Domains, cd.Groups = true, true, true
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			out := cmd.ErrOrStderr()
			o, err := loadBackup(cd.Name)
			if err != nil {
				return err
			}
			// groups from file are always needed to resolve group references, even when not imported
			fileGroups := o.Groups
			if !cd.Groups {
				o.Groups = nil
			}
			if !cd.Clients {
				o.Clients = nil
			}
			if !cd.Domains {
				o.Domains = nil
			}
			_, _ = fmt.Fprintf(out, "Importing from file %s: clients=%d, domains=%d, groups=%d, replace=%v\n",
				cd.Name, len(o.Clients), len(o.Domains), len(o.Groups), replace)

			im := &importer{ctx: cmd.Context(), api: cd.Api, out: out, dry: cd.Dry, replace: replace}
			return im.run(o, fileGroups)
		},
	}
	cd.AddDryRunFlag(cmd.Flags())
	cd.AddPFlags(cmd.Flags())
	cd.AddNameFlag(cmd.Flags(), "file", "Path to the file to import objects from")
	cmd.Flags().BoolVar(&replace, "replace", replace, "Replace objects that already exist on instance")
	cmd.Flags().BoolVar(&cd.Clients, "clients", cd.Clients, "Import clients")
	cmd.Flags().BoolVar(&cd.Domains, "domains", cd.Domains, "Import domains")
	cmd.Flags().BoolVar(&cd.Groups, "groups", cd.Groups, "Import groups")
	cmd.Flags().BoolVar(&cd.All, "all", cd.All, "Import all object types (default when no type is selected)")
	return cmd
}
