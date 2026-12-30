// Command naukri247-own-links explains a saved career list on stdin.
// URLs are parsing context only. No files, database or network clients.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
)

func run(args []string, in io.Reader, out io.Writer) error {
	var b platform.Board
	flags := flag.NewFlagSet("naukri247-own-links", flag.ContinueOnError)
	flags.StringVar(&b.Site, "site", "", "seed mode: page, json or links")
	flags.StringVar(&b.Token, "token", "", "seed list URL")
	flags.StringVar(&b.Tenant, "tenant", "", "JSON landing page URL")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || !b.Valid(platform.CareerPage) {
		return errors.New("expected careerpage seed flags and a saved list on stdin")
	}
	const limit = 32 << 20
	body, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return err
	}
	if len(body) > limit {
		return errors.New("saved list exceeds 32 MiB")
	}
	rows, err := careerpage.Diagnose(b, body)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
