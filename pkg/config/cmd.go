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
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

func areCaDataValid(pemData []byte) bool {
	return x509.NewCertPool().AppendCertsFromPEM(pemData)
}

func loadCa(filename string) (string, error) {
	caBytes, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	if !areCaDataValid(caBytes) {
		return "", errors.New("CA certificate is not valid")
	}
	return string(caBytes), nil
}

func newSetDefProfileCmd() *cobra.Command {
	cfgFile := ""
	cmd := &cobra.Command{
		Use:   "set-default-profile",
		Short: "Sets the default profile name",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := common.NewConfigUtil(cfgFile)
			cfg, err := cu.Load()
			if err != nil {
				return err
			}
			cfg.DefaultProfile = args[0]
			return cu.Save(cfg)
		},
		PostRun: func(cmd *cobra.Command, args []string) {
			_, _ = fmt.Fprintln(cmd.OutOrStderr(), "Default profile set")
		},
	}
	cmd.Flags().StringVar(&cfgFile, "config", "", "Path to the config file")
	return cmd
}

func newViewCmd() *cobra.Command {
	cfgFile := ""
	cmd := &cobra.Command{
		Use:   "view",
		Short: "View full configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := common.NewConfigUtil(cfgFile)
			cfg, err := cu.Load()
			if err != nil {
				return err
			}
			for _, profile := range cfg.Profiles {
				profile.Token = strings.Repeat("⏺", 16)
			}
			return dom.DefaultYamlCodec().Encoder()(cmd.OutOrStdout(), cfg)
		},
	}
	cmd.Flags().StringVar(&cfgFile, "config", "", "Path to the config file")
	return cmd
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage or view configuration",
		Long: `Manage or view configuration.

Configuration is searched in following locations, in exactly this order:

   1. first, user-supplied location is used, if provided via flag --config <filename.yaml>

   2. then, value of environment variable "PIHOLE_CFG" is checked and if non-empty, it is used.

   3. next, search is delegated to XDG mechanism as described in https://wiki.archlinux.org/title/XDG_user_directories,
      with subdirectory "phcli" and filename "config.yaml"

   4. lastly, if none of mechanism above produces anything useful, file "config.yaml" in current directory is assumed
`,
	}
	cmd.AddCommand(newViewCmd())
	cmd.AddCommand(newSetDefProfileCmd())
	cmd.AddCommand(newDelProfileCmd())
	cmd.AddCommand(newSetCmd())
	return cmd
}
