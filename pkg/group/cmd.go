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

package group

import (
	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

var grDetailTblOpts = []any{
	output.TableOptHeader[api.GroupDetail]("id", "enabled", "name", "comment", "date added", "date modified"),
	output.TableOptRowMapFunc[api.GroupDetail](func(grp *api.GroupDetail) []any {
		return []any{
			*grp.Id,
			output.Bool2Emoji(*grp.Enabled),
			SafeStrPtrDerefOr(grp.Name, "N/A"),
			SafeStrPtrDerefOr(grp.Comment, "N/A"),
			EpochAndAge(int64(*grp.DateAdded)),
			EpochAndAge(int64(*grp.DateModified)),
		}
	}),
}

type groupData struct {
	CliData
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "group",
		Aliases: []string{"groups"},
		Short:   "Group management",
	}
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newAddCommand())
	cmd.AddCommand(newSyncCmd())
	return cmd
}
