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

	"github.com/rkosegi/pihole-cli/pkg/api"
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

func newSetCmd() *cobra.Command {
	var (
		cfgFile string
		profile string
		token   string
		caFile  string
		url     string
	)
	cmd := &cobra.Command{
		Use:   "set",
		Short: "set profile attributes",
		Long: `Update profile attributes

Following attributes can be set using this command:

  🔹 url - API endpoint URL

  🔹 ca-file - CA file path, content will be read from given file and saved
     as a string into configuration file.

  🔹 token - API endpoint Token. Can contain Go template, which will be rendered
     during 'login' operation.

Examples:

  🔹 phci config set --token Abcdefgh1234345346365312blahblah

	   Update API token in default profile.

  🔹 phci config set --profile other --url https://pihole.local:8443/api --ca-file myCA.pem

       Update URL and CA certificate in profile 'other'.

Notes:

  ℹ️  If specified profile does not exists, it will be created.
  ⚠️  If CA file can't be read, error is reported and program exists with non-zero code.
  ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if token == "" && caFile == "" && url == "" {
				return errors.New("you must provide --profile <name> along with either --token, --url or --ca-file")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := common.NewConfigUtil(cfgFile)
			cfg, err := cu.Load()
			if err != nil {
				return err
			}
			var prof *api.Profile
			prof, profile, err = cu.GetProfile(profile)
			if err != nil {
				return err
			}
			if prof == nil {
				prof = &api.Profile{}
				cfg.Profiles[profile] = prof
			}
			if token != "" {
				prof.Token = token
			}
			if caFile != "" {
				prof.Ca, err = loadCa(caFile)
				if err != nil {
					return err
				}
			}
			if url != "" {
				prof.Url = url
			}
			return cu.Save(cfg)
		},
	}
	cmd.Flags().StringVar(&cfgFile, "config", "", "Path to the config file")
	cmd.Flags().StringVar(&profile, "profile", "", "Name of the profile to update")
	cmd.Flags().StringVar(&token, "token", "", "API token")
	cmd.Flags().StringVar(&caFile, "ca-file", "", "CA file")
	cmd.Flags().StringVar(&url, "url", "", "API endpoint URL")
	return cmd
}

func newDelProfileCmd() *cobra.Command {
	cfgFile := "config.yaml"
	cmd := &cobra.Command{
		Use:   "delete-profile",
		Short: "Delete a profile",
		Long: `Delete a profile from a configuration file.

Examples:

  🔹 phcli config delete-profile some-profile

	   This deletes profile from a configuration file at default location.

  🔹 phcli config delete-profile some-profile --config /path/to/config.yaml

	   This deletes profile from a configuration file explicitly mentioned as an argument.

  🔹PIHOLE_CFG=other.yaml phcli config delete-profile some-profile

	   This deletes profile from a configuration file whose location is stored in environment variable PIHOLE_CFG.

Notes:

  ℹ️  If profile does not exist, this operation is no-op, no error is reported and program exits cleanly.
  ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := common.NewConfigUtil(cfgFile)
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

   1. first, user-supplied location is used, if provided

   2. then, value of environment variable PIHOLE_CFG is checked

   3. lastly, search is delegated to XDG mechanism as described in https://wiki.archlinux.org/title/XDG_user_directories,
      with subdirectory phcli and filename "config.yaml"

   4. lastly, if none of mechanism above produces anything useful, file "config.yaml" in current directory is assumed

`,
	}
	cmd.AddCommand(newViewCmd())
	cmd.AddCommand(newSetDefProfileCmd())
	cmd.AddCommand(newDelProfileCmd())
	cmd.AddCommand(newSetCmd())
	return cmd
}
