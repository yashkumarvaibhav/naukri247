package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func harvest(register, source, output string) error {
	if source != "jobfound.org" && source != "hirastra.com" {
		return fmt.Errorf("unsupported link-sample source %q", source)
	}
	if err := requirePermission(register, source, "allow_small_link_sample"); err != nil {
		return err
	}
	client := httpclient.New(httpclient.Options{
		UserAgent: version.UserAgent, GlobalConcurrency: 1, HostConcurrency: 1, HostRPS: 0.5,
		Timeout: 18 * time.Second, MaxRetries: 0, RetryAfterMax: 30 * time.Second,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	base := &url.URL{Scheme: "https", Host: source, Path: "/"}
	home, err := client.Get(ctx, base.String(), nil)
	if err != nil {
		return err
	}
	if home.Status != 200 {
		return fmt.Errorf("%s home returned HTTP %d", source, home.Status)
	}
	links := outboundLinks(bytes.NewReader(home.Body), base)
	var pages []string
	for link, kind := range links {
		if kind == "page" {
			pages = append(pages, link)
			delete(links, link)
		}
	}
	sort.Slice(pages, func(i, j int) bool {
		a := strings.Contains(pages[i], "india")
		b := strings.Contains(pages[j], "india")
		if a != b {
			return a
		}
		return pages[i] < pages[j]
	})
	var fetched int
	for _, page := range pages[:min(24, len(pages))] {
		res, err := client.Get(ctx, page, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s stopped after %d pages: %v\n", source, fetched, err)
			break
		}
		if res.Status != 200 {
			continue
		}
		fetched++
		for link, kind := range outboundLinks(bytes.NewReader(res.Body), base) {
			if kind != "page" {
				links[link] = kind
			}
		}
	}
	fmt.Fprintf(os.Stderr, "%s job_pages=%d distinct_links=%d http=%v\n", source, fetched, len(links), client.Metrics())
	f, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600) // #nosec G304 G703 -- operator-selected link receipt.
	if err != nil {
		return err
	}
	defer f.Close()
	for _, link := range sortedKeys(links) {
		if _, err := fmt.Fprintf(f, "%s\t%s\n", links[link], link); err != nil {
			return err
		}
	}
	return nil
}

func requirePermission(register, source, decision string) error {
	f, err := os.Open(register) // #nosec G304 G703 -- operator-selected source register.
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if len(row) == 7 && row[0] == source && row[6] == decision {
			return nil
		}
	}
	return fmt.Errorf("%s lacks a registered %s decision", source, decision)
}
