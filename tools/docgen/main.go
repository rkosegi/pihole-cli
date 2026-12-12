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
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rkosegi/pihole-cli/pkg/cmd/root"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// this tool generates documentation

func main() {
	out := flag.String("o", "docs/CLI.md", "output file")
	flag.Parse()
	r := root.Cmd()
	r.DisableAutoGenTag = true
	r.InitDefaultHelpCmd()
	byLink := map[string]*cobra.Command{}
	err := walk(r, func(c *cobra.Command) error {
		byLink[strings.ReplaceAll(c.CommandPath(), " ", "_")+".md"] = c
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	linkHandler := func(name string) string {
		if c, ok := byLink[name]; ok {
			return "#" + anchorID(c)
		}
		return name // not one of ours; leave unchanged
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# %s CLI reference\n\n", r.Name())

	// Table of contents
	err = walk(r, func(c *cobra.Command) error {
		fmt.Fprintf(&buf, "%s- [%s](#%s)\n",
			strings.Repeat("  ", depth(c)), c.CommandPath(), anchorID(c))
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	buf.WriteString("\n")

	// One section per command, each preceded by an explicit anchor
	if err := walk(r, func(c *cobra.Command) error {
		fmt.Fprintf(&buf, "<a id=\"%s\"></a>\n\n", anchorID(c))
		if err := doc.GenMarkdownCustom(c, &buf, linkHandler); err != nil {
			return err
		}
		buf.WriteString("\n---\n\n")
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, tidy(buf.Bytes()), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", *out)
}

var nonID = regexp.MustCompile(`[^a-z0-9]+`)

func anchorID(c *cobra.Command) string {
	return "cmd-" + strings.Trim(nonID.ReplaceAllString(strings.ToLower(c.CommandPath()), "-"), "-")
}

func walk(c *cobra.Command, fn func(*cobra.Command) error) error {
	if err := fn(c); err != nil {
		return err
	}
	for _, sub := range c.Commands() {
		if !sub.IsAvailableCommand() || sub.IsAdditionalHelpTopicCommand() {
			continue
		}
		if err := walk(sub, fn); err != nil {
			return err
		}
	}
	return nil
}

func depth(c *cobra.Command) int {
	d := 0
	for p := c.Parent(); p != nil; p = p.Parent() {
		d++
	}
	return d
}

func tidy(b []byte) []byte {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	return []byte(strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n")
}
