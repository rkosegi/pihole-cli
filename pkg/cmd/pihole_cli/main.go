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

package main

import (
	"errors"
	"os"

	"github.com/rkosegi/pihole-cli/pkg/auth"
	"github.com/rkosegi/pihole-cli/pkg/blocking"
	"github.com/rkosegi/pihole-cli/pkg/client"
	"github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/pihole-cli/pkg/config"
	"github.com/rkosegi/pihole-cli/pkg/domains"
	"github.com/rkosegi/pihole-cli/pkg/group"
	"github.com/rkosegi/pihole-cli/pkg/info"
	"github.com/rkosegi/pihole-cli/pkg/version"
	"github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
	root := &cobra.Command{}
	root.AddCommand(group.NewCommand())
	root.AddCommand(client.NewCommand())
	root.AddCommand(config.NewCommand())
	root.AddCommand(auth.NewCommand())
	root.AddCommand(blocking.NewCommand())
	root.AddCommand(domains.NewCommand())
	root.AddCommand(version.NewCommand())
	root.AddCommand(info.NewCommand())
	return root
}

func main() {
	root := RootCmd()
	if err := root.Execute(); err != nil {
		if ee, ok := errors.AsType[common.KnownExitError](err); ok {
			// exit with code, without panic
			os.Exit(ee.ExitCode)
			return
		}
		panic(err)
	}
}
