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

package client

import (
	"context"
	"net/http"

	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

var (
	clDetailTblOpts = []any{
		output.TableOptHeader[api.ClientDetail]("id", "name", "client", "comment"),
		output.TableOptRowMapFunc[api.ClientDetail](func(item *api.ClientDetail) []any {
			return []any{
				item.Id,
				*item.Name,
				item.Client,
				*item.Comment,
			}
		}),
	}
)

func newListCmd() *cobra.Command {
	cd := CliData{}
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all clients",
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(cd.ConfigFile)
			cd.Api, _, _, err = cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			return ListResultHandler[*api.ClientListResponseDto](cmd, cd.Api,
				func(ctx context.Context, cl api.ClientWithResponsesInterface) (*api.ClientListResponseDto, error) {
					return cl.ClientListWithResponse(ctx)
				}, map[int]func(lres *api.ClientListResponseDto, cmd *cobra.Command) error{
					http.StatusOK: func(lres *api.ClientListResponseDto, cmd *cobra.Command) error {
						return DefaultTableOutput[api.ClientDetail](cmd, *lres.JSON200.Clients, clDetailTblOpts...)
					},
					http.StatusUnauthorized: func(lres *api.ClientListResponseDto, cmd *cobra.Command) error {
						return ExitError(*lres.JSON401.Error.Message, ExitCodeUnauthorized)
					},
				})
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}
