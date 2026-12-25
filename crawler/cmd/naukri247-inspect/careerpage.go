package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func inspectCareer(args []string, w io.Writer) error {
	flags := flag.NewFlagSet("careerpage", flag.ContinueOnError)
	var b platform.Board
	flags.StringVar(&b.Site, "mode", "", "links, page or json")
	flags.StringVar(&b.Token, "base", "", "public HTTPS base address")
	file := flags.String("file", "", "saved list")
	folder := flags.String("details", "", "directory containing index.json and details")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if b.Site == "json" {
		b.Tenant = b.Token
	}
	list, err := os.ReadFile(*file) // #nosec G304 G703 -- explicit operator-supplied input file.
	if err != nil {
		return err
	}
	var root *os.Root
	var index map[string]string
	if *folder != "" {
		root, err = os.OpenRoot(*folder)
		if err != nil {
			return err
		}
		defer root.Close()
		data, err := root.ReadFile("index.json")
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &index); err != nil {
			return err
		}
		for _, name := range index {
			if !filepath.IsLocal(name) || filepath.Base(name) != name {
				return fmt.Errorf("expected a detail file name")
			}
		}
	}
	r, readErr := careerpage.Read(b, func(u string) ([]byte, error) {
		if u == b.Token {
			return list, nil
		}
		if root == nil || index[u] == "" {
			return nil, careerpage.ErrMissingFile
		}
		return root.ReadFile(index[u])
	})
	enc := json.NewEncoder(w)
	for _, p := range r.Postings {
		var locations []string
		for _, loc := range p.Locations {
			locations = append(locations, platform.JoinFields(loc.Text, loc.City, loc.Region, loc.Country))
		}
		desc := []rune(p.DescriptionPlain)
		if err := enc.Encode(map[string]string{"title": p.Title, "url": p.ApplyURL, "location": strings.Join(locations, " | "), "description": string(desc[:min(200, len(desc))])}); err != nil {
			return err
		}
	}
	if err := enc.Encode(map[string]bool{"complete": readErr == nil && !r.Truncated}); err != nil {
		return err
	}
	return readErr
}
