package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

func runWebBotAuth(args []string) int {
	if len(args) == 0 || (args[0] != "public-key" && args[0] != "probe") {
		usage()
		return 2
	}
	fs := flag.NewFlagSet("web-bot-auth "+args[0], flag.ContinueOnError)
	keyFile := fs.String("key-file", "", "PKCS#8 Ed25519 PEM (defaults to NAUKRI247_WBA_KEY_FILE)")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 {
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *keyFile != "" {
		cfg.WebBotAuthKeyFile = *keyFile
	}
	if cfg.WebBotAuthKeyFile == "" {
		fmt.Fprintln(os.Stderr, "set NAUKRI247_WBA_KEY_FILE or pass --key-file")
		return 1
	}
	signer, err := httpclient.LoadWebBotAuth(cfg.WebBotAuthKeyFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if args[0] == "public-key" {
		if err := json.NewEncoder(os.Stdout).Encode(signer.PublicKey()); err != nil {
			return 1
		}
		return 0
	}
	goStatus, curlStatus, err := newClient(cfg, signer).ProbeWebBotAuth(context.Background())
	fmt.Printf("crawltest go=%d curl=%d\n", goStatus, curlStatus)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if goStatus != curlStatus || (goStatus != http.StatusUnauthorized && goStatus != http.StatusOK) {
		return 1
	}
	return 0
}
