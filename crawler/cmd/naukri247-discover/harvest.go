package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func harvest(register, source, output string) error {
	if source != "jobfound.org" && source != "hirastra.com" && source != "engineerhub.in" {
		return fmt.Errorf("unsupported link-sample source %q", source)
	}
	if err := requirePermission(register, source, "allow_small_link_sample"); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	signer, err := cfg.CrawlerSigner()
	if err != nil {
		return err
	}
	client := httpclient.New(httpclient.Options{
		UserAgent: version.UserAgent, GlobalConcurrency: 1, HostConcurrency: 1, HostRPS: 0.5,
		Timeout: 18 * time.Second, MaxRetries: 0, RetryAfterMax: 30 * time.Second, WebBotAuth: signer,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	if source == "engineerhub.in" {
		links, err := harvestEngineerHub(ctx, client)
		fmt.Fprintf(os.Stderr, "%s distinct_links=%d http=%v\n", source, len(links), client.Metrics())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return writeLinks(output, links)
	}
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
	return writeLinks(output, links)
}

func writeLinks(output string, links map[string]string) error {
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

// The signed-out listings view uses this endpoint for jobs and internships.
// Decode only the employer application links. No response body is stored.
func harvestEngineerHub(ctx context.Context, client *httpclient.Client) (map[string]string, error) {
	out := make(map[string]string)
	base := &url.URL{Scheme: "https", Host: "backend.engineerhub.in",
		Path: "/api/v1/getHiringByOpportunityType/"}
	for _, kind := range []string{"Job", "Internship"} {
		for page := 1; page <= 4; page++ {
			u := *base
			u.RawQuery = url.Values{"opportunityType": {kind}, "pageNo": {strconv.Itoa(page)}, "limit": {"24"}}.Encode()
			res, err := client.Get(ctx, u.String(), nil)
			if err != nil {
				return out, err
			}
			if res.Status != 200 {
				return out, fmt.Errorf("engineerhub.in public feed returned HTTP %d", res.Status)
			}
			var payload any
			if err := json.Unmarshal(res.Body, &payload); err != nil {
				return out, fmt.Errorf("engineerhub.in public feed did not return valid JSON")
			}
			feedLinks(payload, base, out)
		}
	}
	return out, nil
}

func feedLinks(body any, base *url.URL, out map[string]string) {
	switch body := body.(type) {
	case map[string]any:
		for key, value := range body {
			if key == "applyLink" {
				if raw, ok := value.(string); ok {
					collectLink(out, base, raw, true)
				}
				continue
			}
			feedLinks(value, base, out)
		}
	case []any:
		for _, value := range body {
			feedLinks(value, base, out)
		}
	}
}
