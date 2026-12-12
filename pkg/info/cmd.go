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

package info

import (
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	dd := &CliData{}
	cmd := &cobra.Command{
		Use:        "version",
		Short:      "Print the version of remote instance",
		SuggestFor: []string{"version"},
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(dd.ConfigFile)
			dd.Api, _, _, err = cu.ClientForProfile(dd.ProfileName, cmd.ErrOrStderr(), true)
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			vi, err := dd.Api.InfoGetVersionWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			if vi.StatusCode() != 200 {
				return ExitError(vi.Status(), ExitCodeInvalid)
			}
			return dom.DefaultJsonCodec().Encoder()(cmd.OutOrStdout(), vi.JSON200.Version)
		},
	}
	return cmd
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info",
		Short: "Print info about remote instance",
	}
	cmd.AddCommand(newVersionCmd())
	return cmd
}
