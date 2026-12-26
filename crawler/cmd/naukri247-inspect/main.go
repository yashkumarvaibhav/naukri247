// naukri247-inspect records bounded public endpoint research through the crawler's
// polite HTTP client. It never uses credentials or writes the database.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "careerpage" {
		if err := inspectCareer(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && enterprise.Supports(os.Args[1]) {
		if len(os.Args) != 4 || os.Args[2] != "--folder" {
			fmt.Fprintln(os.Stderr, "usage: naukri247-inspect oracle|successfactors|ripplehire|bamboohr|breezy|kula|radancy --folder DIRECTORY")
			os.Exit(2)
		}
		if err := enterprise.Inspect(os.Args[1], os.Args[3], os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: naukri247-inspect OUTPUT_DIRECTORY HTTPS_URL...")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	signer, err := cfg.CrawlerSigner()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir := os.Args[1]
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, GlobalConcurrency: 2, HostConcurrency: 1, HostRPS: 1, Timeout: 30 * time.Second, MaxRetries: 3, WebBotAuth: signer})
	for i, raw := range os.Args[2:] {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.User != nil || blocked(u.Hostname()) {
			fmt.Fprintln(os.Stderr, "invalid public URL")
			os.Exit(2)
		}
		res, err := c.Get(context.Background(), raw, nil)
		row := map[string]any{"url": raw, "status": res.Status, "bytes": len(res.Body), "etag": res.ETag, "robots": c.Findings()}
		if err != nil {
			row["error"] = err.Error()
		}
		data, _ := json.Marshal(row)
		fmt.Println(string(data))
		if len(res.Body) > 0 {
			name := filepath.Join(dir, fmt.Sprintf("%02d.body", i))
			if err := os.WriteFile(name, res.Body, 0600); err != nil {
				fmt.Fprintln(os.Stderr, "write failed")
				os.Exit(1)
			} // #nosec G703 -- explicit operator output directory.
		}
	}
}
func blocked(host string) bool {
	host = strings.ToLower(host)
	for _, banned := range []string{"linkedin.com", "indeed.com", "naukri.com"} {
		if host == banned || strings.HasSuffix(host, "."+banned) {
			return true
		}
	}
	return false
}
