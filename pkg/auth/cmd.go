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

package auth

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	cd := &CliData{}
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Login to API with a token",
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, profName, prof, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), false)
			if err != nil {
				return err
			}

			aro, err := cl.AuthAddWithResponse(cmd.Context(), api.PasswordRequest{
				Password: &prof.Token,
			})
			if err != nil {
				return fmt.Errorf("can't create session: %w", err)
			}
			if aro.StatusCode() == http.StatusOK {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *aro.JSON200.Session.Message)
				sid := *aro.JSON200.Session.Sid
				var authFile string
				if authFile, err = AuthFileLocation(profName); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Saving SID to %s\n", authFile)
				if err = os.WriteFile(authFile, []byte(sid), 0644); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func newLogoutCmd() *cobra.Command {
	cd := &CliData{}
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Logout from API by invalidating SID",
		Long: `This command invalidates current SID by calling API.

If session is not valid, message is logged, but program exits cleanly.
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			adr, err := cl.AuthDeleteWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			switch adr.StatusCode() {
			case http.StatusNoContent:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Logged out")
			case http.StatusUnauthorized:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), adr.JSON401.Error.Message)
			case http.StatusNotFound:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Not logged in")
			default:
				return fmt.Errorf("unexpected status code: %d", adr.StatusCode())
			}
			return nil
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func newStatusCmd() *cobra.Command {
	cd := &CliData{}
	cmd := &cobra.Command{
		Use: "status",
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			agr, err := cl.AuthGetWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			switch agr.StatusCode() {
			case http.StatusOK:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *agr.JSON200.Session.Message)
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Validity: %d seconds\n", agr.JSON200.Session.Validity)
				return nil
			case http.StatusUnauthorized:
				if agr.JSON401.Session.Message != nil {
					_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *agr.JSON401.Session.Message)
				}
				if agr.JSON401.Hint != nil {
					_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *agr.JSON401.Hint)
				}
				return nil
			default:
				return errors.New(agr.Status())
			}
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func newListCmd() *cobra.Command {
	cd := &CliData{}
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List all sessions",
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			l, err := cl.AuthListSessionsWithResponse(cmd.Context())
			if err != nil {
				return err
			}
			switch l.StatusCode() {
			case http.StatusOK:
				tbl := output.NewTable[api.AuthSessionInfo](cmd.OutOrStdout(),
					output.TableOptHeader[api.AuthSessionInfo](
						"id", "valid", "app", "cli", "login_at",
						"last_active", "remote address", "user agent",
					),
					output.TableOptRowMapFunc[api.AuthSessionInfo](func(item *api.AuthSessionInfo) []any {
						return []any{
							item.Id,
							output.Bool2Emoji(item.Valid),
							output.Bool2Emoji(item.App),
							output.Bool2Emoji(item.Cli),
							EpochAndAge(int64(item.LoginAt)),
							EpochAndAge(int64(item.LastActive)),
							item.RemoteAddr,
							output.CompressText(SafeStrPtrDerefOr(item.UserAgent, "N/A"), 40),
						}
					}),
				)
				if err = tbl.Append(lo.Map(*l.JSON200.Sessions, func(item api.AuthSessionInfo, _ int) *api.AuthSessionInfo {
					return &item
				})); err != nil {
					return err
				}
				return tbl.Render()
			case http.StatusUnauthorized:
				if l.JSON401.Error.Message != nil {
					_, _ = fmt.Fprintln(cmd.ErrOrStderr(), *l.JSON401.Error.Message)
				}
			default:
				return errors.New(l.Status())
			}
			return nil
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func newDeleteCmd() *cobra.Command {
	cd := CliData{}
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete authenticated session by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			cu := NewConfigUtil(cd.ConfigFile)
			cl, _, _, err := cu.ClientForProfile(cd.ProfileName, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			sessionId, err := strconv.ParseUint(args[0], 10, 32)
			if err != nil {
				return err
			}
			l, err := cl.AuthDeleteSessionWithResponse(cmd.Context(), api.Id(sessionId))
			if err != nil {
				return err
			}
			switch l.StatusCode() {
			case http.StatusNoContent:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Session deleted")
			default:
				return errors.New(l.Status())
			}

			return nil
		},
	}
	cd.AddPFlags(cmd.Flags())
	return cmd
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
		Long: `Manage authentication.

Authentication depends on active configuration profile. Check more details with "phcli config --help"
`,
	}
	cmd.AddCommand(newLoginCmd())
	cmd.AddCommand(newLogoutCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newDeleteCmd())
	return cmd
}
