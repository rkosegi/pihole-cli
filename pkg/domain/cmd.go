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

package domain

import (
	"errors"
	"fmt"
	"slices"

	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var (
	knownDomainKinds = []string{
		"exact", "regex",
	}
	knownDomainTypes = []string{
		"allow", "deny",
	}
)

type domainData struct {
	CliData
	DomainType string
	DomainKind string
}

func (d *domainData) addTypeKindFlags(fs *pflag.FlagSet, required bool) {
	suffix := ""
	if required {
		suffix = "REQUIRED"
	}
	fs.StringVar(&d.DomainType, "type", "", "Type of domain."+suffix)
	fs.StringVar(&d.DomainKind, "kind", "", "Kind of domain."+suffix)
}

func (d *domainData) checkIsKindValid(required bool) error {
	if len(d.DomainKind) == 0 {
		if required {
			return errors.New("domain kind is required")
		}
		return nil
	}
	if !slices.Contains(knownDomainKinds, d.DomainKind) {
		return fmt.Errorf("unknown domain kind: %s, valid kinds are: %v", d.DomainKind, knownDomainKinds)
	}
	return nil
}

func (d *domainData) checkIsTypeValid(required bool) error {
	if len(d.DomainType) == 0 {
		if required {
			return errors.New("domain type is required")
		}
		return nil
	}
	if !slices.Contains(knownDomainTypes, d.DomainType) {
		return fmt.Errorf("unknown domain type: %s, valid types are: %v", d.DomainType, knownDomainTypes)
	}
	return nil
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "domain",
		Aliases: []string{"domains", "dom"},
		Short:   "Domains management",
	}
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newSyncCmd())
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newAddCommand())
	return cmd
}
