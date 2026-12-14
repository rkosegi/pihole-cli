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

package raw

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	. "github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/spf13/cobra"
)

type rawData struct {
	CliData
	method   string
	url      string
	fullUrl  string
	sendFile string
	fh       *os.File
}

var validHttpMethods = []string{
	http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete,
}

func NewCommand() *cobra.Command {
	cd := &rawData{
		method: http.MethodGet,
	}
	cmd := &cobra.Command{
		Use:   "raw",
		Short: "Send raw request to API",
		Long: `Send authenticated raw request to API.

This can be useful to trigger endpoints that are not implemented by this tool.
Also this command can use content of JSON file as a request body content.

Notes:

  - ℹ️ Only  methods GET, POST, PUT, DELETE are allowed.

  - ℹ️ File content is only considered when using POST or PUT method.

  - ⚠️ File format is assumed to be JSON and is send as-is without any change,
`,
		Example: `
# Create client from a json file
phcli raw --file client.json --method POST --url clients

# Delete client 192.168.1.10
phcli raw --method DELETE --url clients/192.168.1.10

# Pretty print all lists (using yq)
phcli raw --method GET --url lists | yq -ojson -P '.lists'
`,
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			if len(cd.url) == 0 {
				return fmt.Errorf("no URL provided (--url)")
			}
			cd.method = strings.ToUpper(cd.method)
			if !slices.Contains(validHttpMethods, cd.method) {
				return fmt.Errorf("invalid HTTP method: %s, valid methods are: %v", cd.method, validHttpMethods)
			}
			if cd.method == http.MethodPost || cd.method == http.MethodPut {
				if len(cd.sendFile) != 0 {
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Opening %s\n", cd.sendFile)
					cd.fh, err = os.Open(cd.sendFile)
					if err != nil {
						return err
					}
				}
			}
			return cd.InitSimple(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var body io.ReadCloser
			cd.url = strings.TrimPrefix(cd.url, "/")
			cd.fullUrl = cd.Client.Server + cd.url
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "%s %s\n", cd.method, cd.fullUrl)
			if cd.fh != nil {
				defer func(closeable *os.File) {
					_ = closeable.Close()
				}(cd.fh)
				body = cd.fh
			}
			req, err := http.NewRequestWithContext(cmd.Context(), cd.method, cd.fullUrl, body)
			if err != nil {
				return err
			}
			if cd.fh != nil {
				req.Header.Set("content-type", "application/json")
			}
			req.Header.Set("accept", "application/json")
			for _, r := range cd.Client.RequestEditors {
				if err := r(cmd.Context(), req); err != nil {
					return err
				}
			}
			resp, err := cd.Client.Client.Do(req)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "HTTP%s\n", resp.Status)
			defer func(Body io.ReadCloser) {
				_ = Body.Close()
			}(resp.Body)
			if resp.StatusCode > 199 && resp.StatusCode < 300 {
				_, err = io.Copy(cmd.OutOrStdout(), resp.Body)
				return err
			}
			return errors.New(resp.Status)
		},
	}
	cd.AddPFlags(cmd.Flags())
	cmd.Flags().StringVar(&cd.url, "url", "", "Request URL suffix. REQUIRED")
	cmd.Flags().StringVar(&cd.method, "method", cd.method, "HTTP method to use")
	cmd.Flags().StringVar(&cd.sendFile, "file", "", "File to send. Only valid when method is POST or PUT")
	return cmd
}
