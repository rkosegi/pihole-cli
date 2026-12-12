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
	"errors"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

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

Notes:

  - ℹ️  If specified profile does not exist, it will be created.

  - ⚠️  If CA file can't be read, error is reported and program exists with non-zero code.

  - ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.
`,
		Example: `
Update API token in default profile.

  🔹 phci config set --token Abcdefgh1234345346365312blahblah

Update URL and CA certificate in profile 'other'.

  🔹 phci config set --profile other --url https://pihole.local:8443/api --ca-file myCA.pem
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if token == "" && caFile == "" && url == "" {
				return errors.New("you must provide --profile <name> along with either --token, --url or --ca-file")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := NewConfigUtil(cfgFile)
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
