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
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"

	gcc "github.com/rkosegi/go-cli-commons/pkg/config"
	"github.com/rkosegi/pihole-cli/pkg/api"
	"github.com/rkosegi/pihole-cli/schemas"
	"github.com/rkosegi/yaml-toolkit/dom"
)

// ConfigLocation locates configuration based on defined precedence
// 1. first, user-supplied location is used, if provided
// 2. then, value of environment variable PIHOLE_CFG is checked
// 3. lastly, search is delegated to XDG mechanism as described https://wiki.archlinux.org/title/XDG_user_directories
// with subdirectory phcli and filename "config.yaml"
// 4. lastly, if none of mechanism above produces anything useful, file "config.yaml" in current directory is assumed
func ConfigLocation(userSupplied string) string {
	result := userSupplied
	// 1, check user supplied location
	if result == "" {
		result = os.Getenv("PIHOLE_CFG")
	}
	// 2, check env.
	if result == "" {
		// ignore errors on purpose here, will use fallback
		result, _ = gcc.GetConfigFilePath("phcli", "config.yaml")
	}
	// 3, xdg failed, fallback to local
	if result == "" {
		result = "config.yaml"
	}
	return result
}

type ConfigUtil interface {
	// Load loads a configuration using mechanism describe in ConfigLocation.
	// Configuration is cached until Save() is called, so subsequent call to Load() returns same value
	// without actually re-reading the file
	Load() (*api.Config, error)

	// GetProfile sets given profile from the configuration.
	// If configuration is not yet loaded internally, Load() is called first.
	GetProfile(string) (*api.Profile, string, error)

	// Save saves provided configuration to the file at location described in ConfigLocation.
	// Successful save will invalidate internal copy of configuration.
	Save(*api.Config) error

	ClientForProfile(name string, logSink io.Writer, readSID bool) (api.ClientWithResponsesInterface, *api.Client, string, *api.Profile, error)
}

func NewConfigUtil(userConfigLocation string) ConfigUtil {
	return &configUtilImpl{
		userConfigLocation: userConfigLocation,
	}
}

type configUtilImpl struct {
	ss                 *api.Config
	rwl                sync.RWMutex
	userConfigLocation string
}

func (c *configUtilImpl) ClientForProfile(name string, logSink io.Writer, readSID bool) (api.ClientWithResponsesInterface, *api.Client, string, *api.Profile, error) {
	var err error
	var prof *api.Profile
	prof, name, err = c.GetProfile(name)
	if err != nil {
		return nil, nil, "", nil, err
	}
	if prof == nil {
		return nil, nil, "", nil, fmt.Errorf("profile not found: %s", name)
	}
	hc, err := HttpClientForProfile(prof)
	if err != nil {
		return nil, nil, "", nil, err
	}
	var opts []api.ClientOption
	opts = append(opts, api.WithHTTPClient(hc))
	if readSID {
		var authFile string
		if authFile, err = AuthFileLocation(name); err != nil {
			return nil, nil, "", nil, err
		}
		if logSink != nil {
			_, _ = fmt.Fprintf(logSink, "Loading SID from %s\n", authFile)
		}
		sid := ""
		if sid, err = LoadSid(authFile); err != nil {
			return nil, nil, "", nil, err
		}
		opts = append(opts, SIDAuthOpt(sid))
	}
	cl, err := NewClient(prof.Url, opts...)
	if err != nil {
		return nil, nil, "", nil, err
	}
	clr, err := NewClientWithResponses(prof.Url, opts...)
	return clr, cl, name, prof, err
}

func (c *configUtilImpl) Load() (*api.Config, error) {
	c.rwl.Lock()
	defer c.rwl.Unlock()

	if c.ss == nil {
		var err error
		c.ss, err = gcc.LoadFromFile[api.Config](ConfigLocation(c.userConfigLocation),
			gcc.ValidateAgainstSchemaOpt[api.Config](
				gcc.MustSchemaSourceFromBytes(schemas.ConfigV1),
			),
		)
		return c.ss, err
	}
	return c.ss, nil
}

func (c *configUtilImpl) GetProfile(name string) (*api.Profile, string, error) {
	if c.ss == nil {
		if _, err := c.Load(); err != nil {
			return nil, "", err
		}
	}
	if name == "" {
		name = c.ss.DefaultProfile
	}
	if name == "" {
		name = "default"
	}
	return c.ss.Profiles[name], name, nil
}

func (c *configUtilImpl) Save(config *api.Config) error {
	c.rwl.Lock()
	defer c.rwl.Unlock()

	c.ss = config
	var out bytes.Buffer
	err := dom.DefaultYamlCodec().Encoder()(&out, c.ss)
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigLocation(c.userConfigLocation), out.Bytes(), 0o644)
}
