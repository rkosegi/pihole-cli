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

package common

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"text/template"
	"time"

	gcc "github.com/rkosegi/go-cli-commons/pkg/config"
	"github.com/rkosegi/go-cli-commons/pkg/output"
	"github.com/rkosegi/pihole-cli/pkg/api"
	"github.com/rkosegi/pihole-cli/pkg/internal"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	ExitCodeUnauthorized = 1
	ExitCodeInvalid      = 9
)

func ExitError(cause string, code int) error {
	return &KnownExitError{
		Msg:      cause,
		ExitCode: code,
	}
}

type KnownExitError struct {
	ExitCode int
	Msg      string
}

func (k KnownExitError) Error() string {
	return fmt.Sprintf("exit code: %d, cause: %v", k.ExitCode, k.Msg)
}

func (k KnownExitError) RuntimeError() { /* purposely noop */ }

func IsSlicePtrEmpty[T any](ptr *[]T) bool {
	return ptr == nil || len(*ptr) == 0
}

func AuthFileLocation(profile string) (string, error) {
	return gcc.GetRuntimeFilePath("phcli", fmt.Sprintf("auth-token-%s.txt", profile))
}

func NewClientWithResponses(url string, opts ...api.ClientOption) (api.ClientWithResponsesInterface, error) {
	opts = append(opts, api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", "Pi-Hole CLI/"+internal.Version)
		return nil
	}))
	return api.NewClientWithResponses(url, opts...)
}

func NewClient(url string, opts ...api.ClientOption) (*api.Client, error) {
	opts = append(opts, api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", "Pi-Hole CLI/"+internal.Version)
		return nil
	}))
	return api.NewClient(url, opts...)
}

func SafeStrPtrDerefOr(str *string, def string) string {
	if str == nil {
		return def
	}
	return *str
}

func EpochString(epoch int64) string {
	return time.Unix(epoch, 0).Format("2006-01-02 15:04:05")
}

func AgeFromEpochString(epoch int64) string {
	t := time.Since(time.Unix(epoch, 0))
	return t.Round(time.Minute).String()
}

func EpochAndAge(epoch int64) string {
	return fmt.Sprintf("%s (%s ago)", EpochString(epoch), AgeFromEpochString(epoch))
}

func HttpClientForProfile(prof *api.Profile) (*http.Client, error) {
	if prof.Url == "" {
		return nil, errors.New("url is empty")
	}

	// TODO template
	if prof.Token == "" {
		return nil, errors.New("token is empty")
	}

	if prof.Ca == "" {
		return http.DefaultClient, nil
	}
	certPool := x509.NewCertPool()
	ok := certPool.AppendCertsFromPEM([]byte(prof.Ca))
	if !ok {
		return nil, errors.New("could not append root certificate to pool")
	}
	hc := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:    certPool,
				MinVersion: tls.VersionTLS12,
			},
		},
	}
	return hc, nil
}

func LoadSid(filename string) (string, error) {
	sidBytes, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(sidBytes)), nil
}

func SIDAuthOpt(sid string) api.ClientOption {
	return api.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Add("X-FTL-SID", sid)
		return nil
	})
}

type CliData struct {
	Cfg              ConfigUtil
	Api              api.ClientWithResponsesInterface
	OtherApi         api.ClientWithResponsesInterface
	Client           *api.Client
	Dry              bool
	ProfileName      string
	ActiveProfile    *api.Profile
	OtherProfileName string
	ConfigFile       string
	Enabled          bool
	Comment          string
	Number           int
	Name             string
	Delete           bool
	GroupsIds        []int
}

// InitSyncData prepares state to perform sync of data, like initialize source and destination API client.
func (c *CliData) InitSyncData(cmd *cobra.Command) (err error) {
	if len(c.OtherProfileName) == 0 {
		return fmt.Errorf("--to-profile is required")
	}
	c.Cfg = NewConfigUtil(c.ConfigFile)
	if c.Api, _, _, _, err = c.Cfg.ClientForProfile(c.ProfileName, cmd.ErrOrStderr(), true); err != nil {
		return err
	}
	if c.OtherApi, _, _, _, err = c.Cfg.ClientForProfile(c.OtherProfileName, cmd.ErrOrStderr(), true); err != nil {
		return err
	}
	return nil
}

func (c *CliData) InitSimple(cmd *cobra.Command) (err error) {
	cu := NewConfigUtil(c.ConfigFile)
	c.Api, c.Client, c.ProfileName, c.ActiveProfile, err = cu.ClientForProfile(c.ProfileName, cmd.ErrOrStderr(), true)
	return err
}

func (c *CliData) AddCommentFlag(pf *pflag.FlagSet, usage string) {
	pf.StringVar(&c.Comment, "comment", c.Comment, usage)
}

func (c *CliData) AddEnabledFlag(pf *pflag.FlagSet, usage string) {
	pf.BoolVar(&c.Enabled, "enabled", c.Enabled, usage)
}

func (c *CliData) AddNameFlag(pf *pflag.FlagSet, name, usage string) {
	pf.StringVar(&c.Name, name, c.Name, usage)
}

func (c *CliData) AddPFlags(pf *pflag.FlagSet) {
	pf.StringVar(&c.ConfigFile, "config", "", "Path to the configuration file")
	pf.StringVar(&c.ProfileName, "profile", "", "Name of connection profile to use")
}

func (c *CliData) AddDryRunFlag(pf *pflag.FlagSet) {
	pf.BoolVar(&c.Dry, "dry-run", c.Dry, "Don't actually do anything, only print what would happen")
}

type StatusCodeGetter interface {
	StatusCode() int
	Status() string
}

type GetFnListFunc[L StatusCodeGetter] func(ctx context.Context, cl api.ClientWithResponsesInterface) (L, error)

func ListResultHandler[L StatusCodeGetter](cmd *cobra.Command, cl api.ClientWithResponsesInterface,
	getListFn GetFnListFunc[L], handlers map[int]func(lres L, cmd *cobra.Command) error) error {
	l, err := getListFn(cmd.Context(), cl)
	if err != nil {
		return err
	}
	handler, ok := handlers[l.StatusCode()]
	if !ok {
		return errors.New(l.Status())
	}
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return handler(l, cmd)
}

func DefaultTableOutput[T any](cmd *cobra.Command, items []T, opts ...any) (err error) {
	tbl := output.NewTable[T](cmd.OutOrStdout(), opts...)
	if err = tbl.Append(lo.Map(items, func(item T, _ int) *T {
		return &item
	})); err != nil {
		return err
	}
	return tbl.Render()
}

func textCap(inText string, cap int) string {
	if cap < 3 {
		return inText[0:cap]
	}
	if len(inText) > cap {
		return inText[0:cap-3] + " ..."
	}
	return inText
}

// try to template given text and data. In case of an error, message is logged but original text is returned
func tryTemplate(l *slog.Logger, inText string, data map[string]any) string {
	// best effort to quick check if this could possibly be go template
	sidx := strings.Index(inText, "{{")
	eidx := strings.Index(inText, "}}")
	if sidx > 0 && eidx > 0 && eidx > sidx {
		// only then try template it
		if data == nil {
			data = make(map[string]any)
		}
		t := template.New("tmpl").Option("missingkey=error")
		tp, err := t.Parse(inText)
		if err != nil {
			return inText
		}
		var x strings.Builder
		if err = tp.Execute(&x, data); err != nil {
			l.Debug("failed to execute template", "input", textCap(inText, 30), "error", err)
			return inText
		}
		return x.String()
	}
	return inText
}

func AreStrPtrSame(left, right *string) bool {
	if left == nil && right == nil {
		return true
	}
	if left != nil && right != nil {
		return *left == *right
	}
	return false
}

func DeleteAliases() []string {
	return []string{"del", "rm", "remove"}
}

func ListAliases() []string {
	return []string{"ls"}
}

func AddAliases() []string {
	return []string{"new", "create"}
}
