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

package domains

import (
	"context"
	"net/http"

	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

var (
	tblOpts = []any{
		output.TableOptHeader[api.DomainDetail]("id", "enabled", "domain", "type", "kind", "added", "updated"),
		output.TableOptRowMapFunc[api.DomainDetail](func(item *api.DomainDetail) []any {
			return []any{
				item.Id,
				output.Bool2Emoji(item.Enabled),
				item.Domain,
				item.Type,
				item.Kind,
				EpochAndAge(int64(item.DateAdded)),
				EpochAndAge(int64(item.DateModified)),
			}
		}),
	}
)

func newListCmd() *cobra.Command {
	dd := &domainData{}
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List domains",
		Aliases: ListAliases(),
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			if err = dd.checkIsKindValid(false); err != nil {
				return err
			}
			if err = dd.checkIsTypeValid(false); err != nil {
				return err
			}
			return dd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			return ListResultHandler[*api.DomainsListResponseDto](cmd, dd.Api,
				func(ctx context.Context, cl api.ClientWithResponsesInterface) (*api.DomainsListResponseDto, error) {
					return dd.Api.DomainsListWithResponse(cmd.Context())
				},
				map[int]func(lres *api.DomainsListResponseDto, cmd *cobra.Command) error{
					http.StatusOK: func(lres *api.DomainsListResponseDto, cmd *cobra.Command) error {
						return DefaultTableOutput[api.DomainDetail](cmd, *lres.JSON200.Domains, tblOpts...)
					},
					http.StatusUnauthorized: func(lres *api.DomainsListResponseDto, cmd *cobra.Command) error {
						return ExitError(*lres.JSON401.Error.Message, ExitCodeUnauthorized)
					},
				})
		},
	}
	dd.addTypeKindFlags(cmd.Flags(), false)
	dd.AddPFlags(cmd.Flags())
	return cmd
}
