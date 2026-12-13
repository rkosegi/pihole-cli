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

package blocking

import (
	"errors"
	"net/http"

	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/spf13/cobra"
)

func newGetCmd() *cobra.Command {
	cd := CliData{}
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get a DNS blocking status",
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			bro, err := cd.Api.BlockingGetWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			switch bro.StatusCode() {
			case http.StatusOK:
				return dom.DefaultYamlCodec().Encoder()(cmd.OutOrStdout(), *bro.JSON200)
			default:
				return errors.New(bro.Status())
			}
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func newSetCmd() *cobra.Command {
	cd := CliData{}
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Set a DNS blocking status",
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.DnsBlockingRequest{
				Blocking: cd.Enabled,
			}
			if cd.Number > 0 {
				req.Timer = new(float32(cd.Number))
			}
			bro, err := cd.Api.BlockingSetWithResponse(cmd.Context(), req)
			if err != nil {
				return err
			}
			switch bro.StatusCode() {
			case http.StatusOK:
				return dom.DefaultYamlCodec().Encoder()(cmd.OutOrStdout(), *bro.JSON200)
			default:
				return errors.New(bro.Status())
			}

		},
	}
	cmd.Flags().BoolVar(&cd.Enabled, "blocking", cd.Enabled, "Enable blocking mode")
	cmd.Flags().IntVar(&cd.Number, "timer", cd.Number, "Remaining seconds until blocking mode is automatically changed")
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "blocking",
		Short: "DNS blocking",
	}
	cmd.AddCommand(newGetCmd())
	cmd.AddCommand(newSetCmd())
	return cmd
}
