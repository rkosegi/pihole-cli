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

package config

import (
	"fmt"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

func newDelProfileCmd() *cobra.Command {
	cfgFile := "config.yaml"
	cmd := &cobra.Command{
		Use:   "delete-profile",
		Short: "Delete a profile",
		Long: `Delete a profile from a configuration file.
Notes:

  - ℹ️  If profile does not exist, this operation is no-op, no error is reported and program exits cleanly.

  - ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.
`,
		Example: `
This deletes profile from a configuration file at default location.

  🔹 phcli config delete-profile some-profile

This deletes profile from a configuration file explicitly mentioned as an argument.

  🔹 phcli config delete-profile some-profile --config /path/to/config.yaml

This deletes profile from a configuration file whose location is stored in environment variable PIHOLE_CFG.

  🔹PIHOLE_CFG=other.yaml phcli config delete-profile some-profile
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := NewConfigUtil(cfgFile)
			cfg, err := cu.Load()
			if err != nil {
				return err
			}
			if cfg.Profiles == nil {
				cfg.Profiles = make(map[string]*api.Profile)
			}
			delete(cfg.Profiles, args[0])
			return cu.Save(cfg)
		},
		PostRun: func(cmd *cobra.Command, args []string) {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Profile deleted")
		},
	}
	cmd.Flags().StringVar(&cfgFile, "config", cfgFile, "Path to the configuration file")
	return cmd
}
