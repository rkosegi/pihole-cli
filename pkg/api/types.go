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

package api

type Profile struct {
	// API endpoint URL
	Url string `json:"url" yaml:"url"`
	// API token used to obtain SID
	Token string `json:"token" yaml:"token"`
	// CA certificate content in PEM format
	Ca string `json:"ca" yaml:"ca"`
}

type Config struct {
	// Map of name-to-profiles
	Profiles map[string]*Profile `json:"profiles" yaml:"profiles"`
	// Name of default profile. Missing or empty value assumes value of "default".
	DefaultProfile string `json:"default_profile,omitempty" yaml:"default_profile,omitempty"`
}
