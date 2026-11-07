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

package version

import (
	"github.com/rkosegi/pihole-cli/pkg/internal"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

type versionInfo struct {
	Version   string `json:"version" yaml:"version"`
	Revision  string `json:"revision" yaml:"revision"`
	Branch    string `json:"branch" yaml:"branch"`
	BuildUser string `json:"build_user" yaml:"build_user"`
	BuildDate string `json:"build_date" yaml:"build_date"`
	GoVersion string `json:"go_version" yaml:"go_version"`
	GoOS      string `json:"go_os" yaml:"go_os"`
	GoArch    string `json:"go_arch" yaml:"go_arch"`
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the version of this tool",
		RunE: func(cmd *cobra.Command, args []string) error {
			return dom.DefaultJsonCodec().Encoder()(cmd.OutOrStdout(), &versionInfo{
				Version:   internal.Version,
				Revision:  internal.Revision,
				Branch:    internal.Branch,
				BuildUser: internal.BuildUser,
				BuildDate: internal.BuildDate,
				GoVersion: internal.GoVersion,
				GoOS:      internal.GoOS,
				GoArch:    internal.GoArch,
			})
		},
	}
	return cmd
}
